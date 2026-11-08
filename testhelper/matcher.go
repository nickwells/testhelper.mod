package testhelper

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// matcher holds parameters controlling the behaviour of the directory/file
// comparison operations. It is also used to cache the results.
type matcher struct {
	// If ignorePermDiffs is set to true then the matcher will not report
	// any permission differences
	ignorePermDiffs bool
	// If ignorePermDiffsOnceOnly is set then the matcher will force the
	// ignorePermDiffs flag to false once the first permission checks
	// have been skipped
	ignorePermDiffsOnceOnly bool

	// If ensureFileType is set to true then the file type bits will be
	// checked for equality with the fileTypeMustBe value below.
	ensureFileType bool
	// if ensureFileTypeOnceOnly is set then the matcher will force the
	// ensureFileType flag to false once the first file type has been
	// checked.
	ensureFileTypeOnceOnly bool
	// fileTypeMustBe should be a slice of values each set to the file
	// mode bits which determine the file type; only these bits are
	// checked. Use the consts from the fs package. Note that a regular
	// file has a file type of 0 (no bits set). A empty list will match
	// no entries so the FileType checks will always faile.
	fileTypeMustBe []fs.FileMode

	differences []fileDiff
}

// addDiff adds the supplied fileDiff to the collection of differences. It
// panics if the fileDiff.kind is not allowed.
func (m *matcher) addDiff(fd fileDiff) {
	if fd.kind == noDiff {
		panic("bad fileDiff kind: noDiff")
	}

	if !fd.hasValidKind() {
		panic(fmt.Sprintf("invalid fileDiff kind: %d", fd.kind))
	}

	m.differences = append(m.differences, fd)
}

// cmpFileType compares those bits from the mode that encode the type of the
// file system object. If they differ the supplied fileDiff object is filled
// in with the appropriate details and the matcher is updated with the newly
// populated fileDiff.
//
//nolint:cyclop
func (m *matcher) cmpFileType(act, exp string, actMode, expMode fs.FileMode) {
	actFileType := actMode & fs.ModeType
	expFileType := expMode & fs.ModeType

	if actFileType != expFileType {
		m.addDiff(fileDiff{
			act:     act,
			exp:     exp,
			actMode: actFileType,
			expMode: expFileType,
			kind:    fileTypeDiff,
		})
	}

	if m.ensureFileType {
		if m.ensureFileTypeOnceOnly {
			m.ensureFileType = false
		}

		actOK, expOK := false, false

		for _, ensureFileType := range m.fileTypeMustBe {
			ensureFileType &= fs.ModeType

			if actFileType == ensureFileType {
				actOK = true
			}

			if expFileType == ensureFileType {
				expOK = true
			}
		}

		if actOK && expOK {
			return
		}

		fd := fileDiff{
			extraInfo: fileTypeListToString(m.fileTypeMustBe),
			kind:      badFileType,
		}

		if !actOK {
			fd.act = act
			fd.actMode = actFileType
		}

		if !expOK {
			fd.exp = exp
			fd.expMode = expFileType
		}

		m.addDiff(fd)
	}
}

// fileTypeListToString returns a string representing the file types in the
// suplied slice.
func fileTypeListToString(fts []fs.FileMode) string {
	names := []string{}

	for _, ft := range fts {
		names = append(names, fileTypeToString(ft))
	}

	if len(names) == 0 {
		return "no allowed file types"
	}

	if len(names) == 1 {
		return "file type must be " + names[0]
	}

	return "file type must be one of " + strings.Join(names, ", ")
}

// cmpPerms compares those bits from the mode that encode the permissions of
// the file system object. If they differ the supplied fileDiff object is
// filled in with the appropriate details and the matcher is updated with the
// newly populated fileDiff. Note that this applies the ignorePermDiffs flag
// from the fsCompareOptions.
func (m *matcher) cmpPerms(act, exp string, actMode, expMode fs.FileMode) {
	if m.ignorePermDiffs {
		if m.ignorePermDiffsOnceOnly {
			m.ignorePermDiffs = false
		}

		return
	}

	actPerms := actMode & fs.ModePerm
	expPerms := expMode & fs.ModePerm

	if actPerms != expPerms {
		m.addDiff(fileDiff{
			act:     act,
			exp:     exp,
			actMode: actPerms,
			expMode: expPerms,
			kind:    permDiff,
		})
	}
}

// cmpOtherMode compares those bits from the mode that record the attributes
// of the file system object that are not the filetype and not the
// permissions. If they differ a fileDiff object is generated with the
// appropriate details and the matcher is updated.
func (m *matcher) cmpOtherMode(act, exp string, actMode, expMode fs.FileMode) {
	actOtherMode := actMode &^ (fs.ModeType | fs.ModePerm)
	expOtherMode := expMode &^ (fs.ModeType | fs.ModePerm)

	if actOtherMode != expOtherMode {
		m.addDiff(fileDiff{
			act:     act,
			exp:     exp,
			actMode: actOtherMode,
			expMode: expOtherMode,
			kind:    modeDiff,
		})
	}
}

// cmpMode compares the FileInfo.Mode for the two entries. It compares
// the mode data in parts, first the file type, then the permissions and
// lastly any remaining flags. Any differences are recorded separately. If
// any differences were found it returns true, false otherwise.
func (m *matcher) cmpMode(act, exp string, actFI, expFI fs.FileInfo) {
	m.cmpFileType(act, exp, actFI.Mode(), expFI.Mode())
	m.cmpPerms(act, exp, actFI.Mode(), expFI.Mode())
	m.cmpOtherMode(act, exp, actFI.Mode(), expFI.Mode())
}

// fileTypesUnequal returns true if the file types differ. False otherwise.
func (m matcher) fileTypesUnequal(actFI, expFI fs.FileInfo) bool {
	return (actFI.Mode() & fs.ModeType) !=
		(expFI.Mode() & fs.ModeType)
}

// sizesDiffer compares the sizes and if they differ it will update the matcher
// with the difference and return true, otherwise it will return false.
func (m *matcher) sizesDiffer(act, exp string, actSize, expSize int64) bool {
	if actSize != expSize {
		m.addDiff(
			fileDiff{
				act:     act,
				exp:     exp,
				actSize: actSize,
				expSize: expSize,
				kind:    sizeDiff,
			})

		return true
	}

	return false
}

// open returns the open file and a cleanup function. If any error is found
// it will be recorded in differences.
func (m *matcher) open(name string, setName nameSetter) (*os.File, func()) {
	f, err := os.Open(name) //nolint:gosec
	if err != nil {
		fd := fileDiff{
			err:  err,
			kind: openErr,
		}

		setName(&fd, name)
		m.addDiff(fd)

		return nil, func() {}
	}

	return f, func() { f.Close() }
}

// getDirEntry gets an fs.DirEntry from the supplied open directory and
// returns it with a flag indicating if EOF has been reached. If any errors
// are detected they are recorded in the differences log and a nil
// fs.DirEntry will be returned.
func (m *matcher) getDirEntry(name string, dir *os.File, setName nameSetter,
) (fs.DirEntry, bool) {
	de, err := dir.ReadDir(1)
	if err == io.EOF {
		return nil, true
	}

	fd := fileDiff{
		err:  err,
		kind: readDirErr,
	}

	setName(&fd, name)

	if err != nil {
		m.addDiff(fd)

		return nil, false
	}

	if len(de) != 1 {
		fd.err = fmt.Errorf("expected 1 DirEntry value, got %d", len(de))
		m.addDiff(fd)

		return nil, false
	}

	return de[0], false
}

// getFileInfo returns the FileInfo for the given entry. If any problems are
// found the FileInfo returned will be nil and the problems will have been
// added to the set of differences.
func (m *matcher) getFileInfo(name string, setName nameSetter) fs.FileInfo {
	fi, err := os.Stat(name)
	if err != nil {
		fi = nil

		fd := fileDiff{
			err:  err,
			kind: statErr,
		}

		setName(&fd, name)

		if errors.Is(err, fs.ErrNotExist) {
			fd.kind = entryMissing
		}

		m.addDiff(fd)
	}

	return fi
}

// cmpDirEntries compares the two directory entries and updates the matcher
// with any differences between them.
func (m *matcher) cmpDirEntries(act, exp string) {
	actFI := m.getFileInfo(act, setActName)
	expFI := m.getFileInfo(exp, setExpName)

	if actFI == nil || expFI == nil {
		return
	}

	m.cmpMode(act, exp, actFI, expFI)

	if m.fileTypesUnequal(actFI, expFI) {
		return
	}

	if actFI.IsDir() {
		m.cmpDir(act, exp)

		return
	}

	if m.sizesDiffer(act, exp, actFI.Size(), expFI.Size()) {
		return
	}

	if actFI.Mode().IsRegular() {
		m.cmpFileContents(act, exp)
	}
}

// cmpFileContents compares the contents of the two files and updates the
// list of differences accordingly
func (m *matcher) cmpFileContents(act, exp string) {
	actReader, actCleanup := m.open(act, setActName)
	expReader, expCleanup := m.open(exp, setExpName)

	defer actCleanup()
	defer expCleanup()

	if actReader == nil || expReader == nil {
		return
	}

	const buffSize = 1024

	actBuff := make([]byte, buffSize)
	expBuff := make([]byte, buffSize)

	var pos int64

	for {
		actN, _ := actReader.Read(actBuff)
		expN, _ := expReader.Read(expBuff)

		if actN != expN {
			m.addDiff(fileDiff{
				act: act,
				exp: exp,
				extraInfo: fmt.Sprintf(
					"read %d from actual, %d from expected; after %d",
					actN, expN, pos),
				kind: contentsDiff,
			})

			return
		}

		for i, b := range actBuff[:actN] {
			if expBuff[i] != b {
				m.addDiff(fileDiff{
					act: act,
					exp: exp,
					extraInfo: fmt.Sprintf(
						"diff at byte: %d",
						pos+int64(i)),
					kind: contentsDiff,
				})

				return
			}
		}

		if actN == 0 {
			break
		}

		pos += int64(actN)
	}
}

// cmpDir compares the two directories. The parameters each represent the
// name of directories.
func (m *matcher) cmpDir(act, exp string) {
	actDir, actCleanup := m.open(act, setActName)
	expDir, expCleanup := m.open(exp, setExpName)

	defer actCleanup()
	defer expCleanup()

	if actDir == nil || expDir == nil {
		return
	}

	m.cmpDirectoryContents(act, exp, actDir, expDir)
}

// cmpDirectoryContents compares the contents of the two directories and
// updates the set of differences found.
func (m *matcher) cmpDirectoryContents(
	act, exp string,
	actDir, expDir *os.File,
) {
	checked := map[string]bool{}

	for {
		de, atEOF := m.getDirEntry(act, actDir, setActName)
		if atEOF {
			break
		}

		if de == nil {
			return
		}

		checked[de.Name()] = true

		m.cmpDirEntries(
			filepath.Join(act, de.Name()),
			filepath.Join(exp, de.Name()))
	}

	for {
		de, atEOF := m.getDirEntry(exp, expDir, setExpName)
		if atEOF {
			break
		}

		if de == nil {
			return
		}

		if !checked[de.Name()] {
			m.addDiff(fileDiff{
				act:  filepath.Join(act, de.Name()),
				kind: entryMissing,
			})
		}
	}
}
