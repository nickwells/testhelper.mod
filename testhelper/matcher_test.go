package testhelper

import (
	"io/fs"
	"testing"
)

func TestAddDiff(t *testing.T) {
	testCases := []struct {
		ID
		ExpPanic
		fdKinds        []fileDiffKind
		expDifferences int
	}{
		{
			ID:             MkID("good: openErr"),
			fdKinds:        []fileDiffKind{openErr},
			expDifferences: 1,
		},
		{
			ID:             MkID("good: openErr, contentsDiff"),
			fdKinds:        []fileDiffKind{openErr, contentsDiff},
			expDifferences: 2,
		},
		{
			ID:             MkID("bad: noDiff"),
			ExpPanic:       MkExpPanic("bad fileDiff kind: noDiff"),
			fdKinds:        []fileDiffKind{noDiff},
			expDifferences: 0,
		},
		{
			ID:             MkID("bad: maxKind"),
			ExpPanic:       MkExpPanic("invalid fileDiff kind: "),
			fdKinds:        []fileDiffKind{maxKind},
			expDifferences: 0,
		},
		{
			ID:             MkID("bad: kind = 99"),
			ExpPanic:       MkExpPanic("invalid fileDiff kind: 99"),
			fdKinds:        []fileDiffKind{99},
			expDifferences: 0,
		},
		{
			ID:             MkID("bad: kind = -1"),
			ExpPanic:       MkExpPanic("invalid fileDiff kind: -1"),
			fdKinds:        []fileDiffKind{-1},
			expDifferences: 0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			m := &matcher{}

			for _, kind := range tc.fdKinds {
				fd := fileDiff{
					kind: kind,
				}

				panicked, panicVal, stack := PanicSafe(
					func() {
						m.addDiff(fd)
					})
				CheckExpPanic(t, panicked, panicVal, tc, stack)
			}

			DiffInt(t,
				tc.IDStr(), "difference count",
				len(m.differences), tc.expDifferences)
		})
	}
}

func TestFileTypeListToString(t *testing.T) {
	testCases := []struct {
		ID
		fileTypes []fs.FileMode
		expStr    string
	}{
		{
			ID:     MkID("no types"),
			expStr: "no allowed file types",
		},
		{
			ID:        MkID("just directory"),
			fileTypes: []fs.FileMode{fs.ModeDir},
			expStr:    "file type must be directory",
		},
		{
			ID:        MkID("just regular file"),
			fileTypes: []fs.FileMode{0},
			expStr:    "file type must be regular file",
		},
		{
			ID:        MkID("directory and regular file"),
			fileTypes: []fs.FileMode{fs.ModeDir, 0},
			expStr:    "file type must be one of directory, regular file",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			s := fileTypeListToString(tc.fileTypes)
			DiffString(t, tc.IDStr(), "file-type list", s, tc.expStr)
		})
	}
}

func TestCmpOtherMode(t *testing.T) {
	testCases := []struct {
		ID
		actMode      fs.FileMode
		expMode      fs.FileMode
		expDiffCount int
		expFileDiff  fileDiff
	}{
		{
			ID:      MkID("no diff"),
			actMode: fs.ModeSetuid,
			expMode: fs.ModeSetuid,
		},
		{
			ID:           MkID("differs"),
			actMode:      fs.ModeSetuid,
			expMode:      fs.ModeSetgid,
			expDiffCount: 1,
			expFileDiff: fileDiff{
				act:     "act",
				exp:     "exp",
				actMode: fs.ModeSetuid,
				expMode: fs.ModeSetgid,
				kind:    modeDiff,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			m := &matcher{}
			m.cmpOtherMode("act", "exp", tc.actMode, tc.expMode)

			DiffInt(t, tc.IDStr(), "difference count",
				len(m.differences), tc.expDiffCount)

			if len(m.differences) > 0 {
				DiffAnyVal(t, tc.IDStr(), "fileDiff",
					m.differences[0], tc.expFileDiff)
			}
		})
	}
}

func TestCmpFileContent(t *testing.T) {
	const (
		f1          = "file1"
		f1dup       = "file1dup"
		f2          = "file2"
		f3          = "file3"
		missingFile = "missing"
	)

	tmplDM := TestDataDirMap{
		f1: {
			Filename:   "file1",
			Exists:     true,
			HasContent: true,
			Content:    "the contents of file1",
			Perms:      0o600,
		},
		f1dup: {
			Filename:   "file1dup",
			Exists:     true,
			HasContent: true,
			Content:    "the contents of file1",
			Perms:      0o600,
		},
		f2: {
			Filename:   "file2",
			Exists:     true,
			HasContent: true,
			Content:    "the contents of file2",
			Perms:      0o400,
		},
		f3: {
			Filename:   "file3",
			Exists:     true,
			HasContent: true,
			Content:    "file3 has more content than file1 or file2",
			Perms:      0o600,
		},
		missingFile: {
			Filename: "missing",
			Exists:   false,
			Perms:    0o400,
		},
	}

	dm, cleanup := tmplDM.MakeDir(t)

	if cleanup != nil {
		defer cleanup()
	}

	if dm == nil {
		t.Fatal(t.Name(), ": couldn't create the test data directory")
		return
	}

	testCases := []struct {
		ID
		file1    string
		file2    string
		expDiffs []fileDiff
	}{
		{
			ID:    MkID("duplicate"),
			file1: dm[f1].Filename,
			file2: dm[f1dup].Filename,
		},
		{
			ID:    MkID("missing f1"),
			file1: dm[missingFile].Filename,
			file2: dm[f1].Filename,
			expDiffs: []fileDiff{
				{
					act: dm[missingFile].Filename,
					// we ignore the err
					kind: openErr,
				},
			},
		},
		{
			ID:    MkID("missing f2"),
			file1: dm[f1].Filename,
			file2: dm[missingFile].Filename,
			expDiffs: []fileDiff{
				{
					exp: dm[missingFile].Filename,
					// we ignore the err
					kind: openErr,
				},
			},
		},
		{
			ID:    MkID("content differs"),
			file1: dm[f1].Filename,
			file2: dm[f2].Filename,
			expDiffs: []fileDiff{
				{
					act: dm[f1].Filename,
					exp: dm[f2].Filename,
					// we ignore the err
					kind:      contentsDiff,
					extraInfo: "diff at byte: 20",
				},
			},
		},
		{
			ID:    MkID("content size differs"),
			file1: dm[f1].Filename,
			file2: dm[f3].Filename,
			expDiffs: []fileDiff{
				{
					act: dm[f1].Filename,
					exp: dm[f3].Filename,
					// we ignore the err
					kind:      contentsDiff,
					extraInfo: "read 21 from actual, 42 from expected; after 0",
				},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			m := &matcher{}
			m.cmpFileContents(tc.file1, tc.file2)

			if DiffAnyVal(t,
				tc.IDStr(), "matcher diffs",
				m.differences, tc.expDiffs,
				[]string{"err"}) {
				reportDirEntryDiffs(t, m.differences)
				t.Error("\t: differences show above")
			}
		})
	}
}
