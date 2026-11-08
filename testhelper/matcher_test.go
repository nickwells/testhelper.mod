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

			DiffInt(t,
				tc.IDStr(), "differences",
				len(m.differences), tc.expDiffCount)
			if len(m.differences) > 0 {
				DiffValsReport(t,
					tc.IDStr(), "fileDiff",
					m.differences[0], tc.expFileDiff)
			}
		})
	}
}
