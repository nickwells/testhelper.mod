package testhelper

import (
	"io/fs"
	"strings"
)

// reportPermDiff reports the differences between the actual and expected
// permission values.
func reportPermDiff(t TI, act, exp fs.FileMode) {
	t.Helper()

	t.Log("\t: the permissions differ")
	t.Logf("\t\t: permissions of expected: %04o", exp)
	t.Logf("\t\t:   permissions of actual: %04o", act)
}

// fileTypeToString translates the file type to a name
func fileTypeToString(ft fs.FileMode) string {
	if ft&fs.ModeDir != 0 {
		return "directory"
	}

	if ft&fs.ModeSymlink != 0 {
		return "symlink"
	}

	if ft&fs.ModeNamedPipe != 0 {
		return "named pipe"
	}

	if ft&fs.ModeSocket != 0 {
		return "socket"
	}

	if ft&fs.ModeDevice != 0 {
		if ft&fs.ModeCharDevice != 0 {
			return "char device"
		}

		return "device"
	}

	if ft&fs.ModeIrregular != 0 {
		return "irregular"
	}

	return "regular file"
}

// reportFileTypeDiff reports the differences between the actual and
// expected file types.
func reportFileTypeDiff(t TI, act, exp fs.FileMode) {
	t.Helper()

	t.Log("\t: the file types differ")
	t.Logf("\t\t: type of expected: %s", fileTypeToString(exp))
	t.Logf("\t\t:   type of actual: %s", fileTypeToString(act))
}

// reportBadFileType reports that the file type was not as required.
func reportBadFileType(t TI, fd fileDiff) {
	t.Helper()

	t.Log("\t: file type is not as required")

	if fd.act != "" {
		t.Logf("\t\t: type of actual: %s", fileTypeToString(fd.actMode))
	}

	if fd.exp != "" {
		t.Logf("\t\t: type of expected: %s", fileTypeToString(fd.expMode))
	}
}

// otherModeBitsToString translates the other (non-filetype and
// non-permission) FileMode bits to a name
func otherModeBitsToString(ft fs.FileMode) string {
	flagsSet := []string{}
	if ft&fs.ModeAppend != 0 {
		flagsSet = append(flagsSet, "append-only")
	}

	if ft&fs.ModeExclusive != 0 {
		flagsSet = append(flagsSet, "exclusive")
	}

	if ft&fs.ModeTemporary != 0 {
		flagsSet = append(flagsSet, "temporary")
	}

	if ft&fs.ModeSetuid != 0 {
		flagsSet = append(flagsSet, "setuid")
	}

	if ft&fs.ModeSetgid != 0 {
		flagsSet = append(flagsSet, "setgid")
	}

	if ft&fs.ModeSticky != 0 {
		flagsSet = append(flagsSet, "sticky")
	}

	return strings.Join(flagsSet, ", ")
}

// reportOtherModeDiff reports the differences between the actual and
// expected non-type and non-permission bits.
func reportOtherModeDiff(t TI, act, exp fs.FileMode) {
	t.Helper()

	t.Log("\t: the non-file-type/non-permission modes differ")
	t.Logf("\t\t: mode of expected: %s", otherModeBitsToString(exp))
	t.Logf("\t\t:   mode of actual: %s", otherModeBitsToString(act))

	inActNotInExp := (act ^ exp) & act
	inExpNotInAct := (act ^ exp) & exp

	if inExpNotInAct != 0 && inExpNotInAct != exp {
		t.Logf("\t\t:  expected has extra: %s",
			otherModeBitsToString(inExpNotInAct))
	}

	if inActNotInExp != 0 && inActNotInExp != act {
		t.Logf("\t\t:    actual has extra: %s",
			otherModeBitsToString(inActNotInExp))
	}
}

// reportFileDiffNames generates test log entries for the file names from the
// fileDiff. If the names are the same as for the previous log entry they are
// not printed
func reportFileDiffNames(t TI, fd, prevFd fileDiff) {
	t.Helper()

	if (fd.act == prevFd.act &&
		fd.exp == prevFd.exp) ||
		(fd.act == "" && fd.exp == "") {
		return
	}

	if fd.act == "" || fd.exp == "" {
		t.Log("\t: ---------- path name:")
	} else {
		t.Log("\t: ---------- path names:")
	}

	if fd.exp != "" {
		t.Logf("\t: expected: %s", fd.exp)
	}

	if fd.act != "" {
		t.Logf("\t:   actual: %s", fd.act)
	}
}

// reportFileDiffInfo generates test log entries for the extraInfo for the
// given fileDiff if it is not empty
func reportFileDiffExtraInfo(t TI, fd fileDiff) {
	t.Helper()

	if fd.extraInfo != "" {
		t.Logf("\t\t: %s", fd.extraInfo)
	}
}

// reportMissingEntry generates test log entries for the missing entry
// fileDiff kind.
func reportMissingEntry(t TI, fd fileDiff) {
	t.Helper()

	presentIn := "actual"
	if fd.exp == "" {
		presentIn = "expected"
	}

	t.Logf("\t: this entry is missing (it is present in %s)", presentIn)
}

// reportFileDiff generates test log entries for the given fileDiff
func reportFileDiff(t TI, fd, prevFd fileDiff) { //nolint:cyclop
	t.Helper()

	reportFileDiffNames(t, fd, prevFd)

	switch fd.kind {
	case noDiff:
		t.Log("\t: UNEXPECTED difference kind - noDiff")
	case openErr:
		t.Log("\t: error detected while opening the entry")
		t.Logf("\t\t: error: %s", fd.err)
	case readDirErr:
		t.Log("\t: error detected while calling ReadDir")
		t.Logf("\t\t: error: %s", fd.err)
	case statErr:
		t.Log("\t: error detected while collecting FileInfo")
		t.Logf("\t\t: error: %s", fd.err)
	case modeDiff:
		reportOtherModeDiff(t, fd.actMode, fd.expMode)
	case permDiff:
		reportPermDiff(t, fd.actMode, fd.expMode)
	case fileTypeDiff:
		reportFileTypeDiff(t, fd.actMode, fd.expMode)
	case badFileType:
		reportBadFileType(t, fd)
	case entryMissing:
		reportMissingEntry(t, fd)
	case sizeDiff:
		t.Log("\t: the file sizes differ")
		reportIntDiff(t, "size", fd.actSize, fd.expSize)
	case contentsDiff:
		t.Log("\t: contents differ")
	default:
		t.Logf("\t: UNKNOWN difference kind: %d", fd.kind)
	}

	reportFileDiffExtraInfo(t, fd)
}

// reportDirEntryDiffs takes a slice of differences and generates test log
// entries for them.
func reportDirEntryDiffs(t TI, differences []fileDiff) {
	t.Helper()

	if len(differences) == 0 {
		t.Log("\t: No differences")
		return
	}

	logFmt := "\t: %d differences found"
	if len(differences) == 1 {
		logFmt = "\t: %d difference found"
	}

	t.Logf(logFmt, len(differences))

	const maxDiffs = 10

	lastFd := fileDiff{}

	for i, fd := range differences {
		if i >= maxDiffs {
			t.Log("\t: remaining differences not shown")
			break
		}

		reportFileDiff(t, fd, lastFd)
		lastFd = fd
	}
}

// DiffDirIgnoreTopDirPerms compares the contents of the two directories and
// logs a test error if they differ. It will ignore permission differences
// between the top-level directories (the act and exp entries). Other
// differences in permissions are recorded as a difference. It is recorded as
// a difference if either act or exp is not a directory, even if neither is a
// directory.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffDirIgnoreTopDirPerms(t TI, id, name, act, exp string) bool {
	t.Helper()

	m := &matcher{
		ignorePermDiffs:         true,
		ignorePermDiffsOnceOnly: true,
	}

	return diffDirCommon(t, id, name, act, exp, m)
}

// DiffDir compares the contents of the two directories and logs a test error
// if they differ. It is recorded as a difference if either act or exp is not
// a directory, even if neither is a directory.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffDir(t TI, id, name, act, exp string) bool {
	t.Helper()

	m := &matcher{}

	return diffDirCommon(t, id, name, act, exp, m)
}

// DiffFile compares the two directory entries (which can be of any file type
// including directories) and logs a test error if they differ.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffFile(t TI, id, name, act, exp string) bool {
	t.Helper()

	m := &matcher{}

	return diffDirEntryCommon(t, id, name, act, exp, m)
}

// diffDirCommon compares the contents of the two directories and logs a test
// error if they differ. It receives a matcher pre-populated with any special
// settings. It adds a check to make sure that the first entries checked (the
// act and exp values) are directories.
//
// It returns true if the actual and expected values differ, false otherwise.
func diffDirCommon(t TI, id, name, act, exp string, m *matcher) bool {
	t.Helper()

	m.ensureFileType = true
	m.ensureFileTypeOnceOnly = true
	m.fileTypeMustBe = []fs.FileMode{fs.ModeDir}

	return diffDirEntryCommon(t, id, name, act, exp, m)
}

// diffDirEntryCommon compares the contents of the two directory entries and
// logs a test error if they differ. It receives a matcher pre-populated with
// any special settings.
//
// It returns true if the actual and expected values differ, false otherwise.
func diffDirEntryCommon(t TI, id, name, act, exp string, m *matcher) bool {
	t.Helper()

	m.cmpDirEntries(act, exp)

	if len(m.differences) > 0 {
		t.Log(id)
		reportDirEntryDiffs(t, m.differences)
		t.Errorf("\t: %s is incorrect\n", name)

		return true
	}

	return false
}
