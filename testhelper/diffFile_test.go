package testhelper

import (
	"errors"
	"io/fs"
	"testing"
)

const (
	testDataDir          = "testdata"
	diffDirSubDir        = "diffDir-GoldenFiles"
	diffFileSubDir       = "diffFile-GoldenFiles"
	reportDirDiffsSubDir = "reportDirDiffs-GoldenFiles"
)

var gfcDiffDir = GoldenFileCfg{
	DirNames:               []string{testDataDir, diffDirSubDir},
	Sfx:                    "txt",
	UpdFlagName:            "upd-diffDir-files",
	KeepBadResultsFlagName: "keep-bad-diffDir-results",
}

func init() {
	gfcDiffDir.AddUpdateFlag()
	gfcDiffDir.AddKeepBadResultsFlag()
}

var gfcDiffFile = GoldenFileCfg{
	DirNames:               []string{testDataDir, diffFileSubDir},
	Sfx:                    "txt",
	UpdFlagName:            "upd-diffFile-files",
	KeepBadResultsFlagName: "keep-bad-diffFile-results",
}

func init() {
	gfcDiffFile.AddUpdateFlag()
	gfcDiffFile.AddKeepBadResultsFlag()
}

var gfcReportDirDiffs = GoldenFileCfg{
	DirNames:               []string{testDataDir, reportDirDiffsSubDir},
	Sfx:                    "txt",
	UpdFlagName:            "upd-reportDirDiffs-files",
	KeepBadResultsFlagName: "keep-bad-reportDirDiffs-results",
}

func init() {
	gfcReportDirDiffs.AddUpdateFlag()
	gfcReportDirDiffs.AddKeepBadResultsFlag()
}

func TestDiffDirectories(t *testing.T) {
	testCases := []struct {
		ID
		act       string
		exp       string
		expDiff   bool
		expFailed bool
		expFatal  bool
	}{
		{
			ID:  MkID("same-dir-no-errors"),
			act: "testdata/diffDir-data/test1d1",
			exp: "testdata/diffDir-data/test1d1",
		},
		{
			ID:        MkID("different-dir-errors"),
			act:       "testdata/diffDir-data/test1d1",
			exp:       "testdata/diffDir-data/test1d2",
			expDiff:   true,
			expFailed: true,
		},
		{
			ID:        MkID("different-filetypes"),
			act:       "testdata/diffDir-data/test2d1",
			exp:       "testdata/diffDir-data/test2d2",
			expDiff:   true,
			expFailed: true,
		},
		{
			ID:        MkID("different-file-sizes"),
			act:       "testdata/diffDir-data/test3d1",
			exp:       "testdata/diffDir-data/test3d2",
			expDiff:   true,
			expFailed: true,
		},
		{
			ID:        MkID("different-file-content"),
			act:       "testdata/diffDir-data/test4d1",
			exp:       "testdata/diffDir-data/test4d2",
			expDiff:   true,
			expFailed: true,
		},
		{
			ID:        MkID("extra-file-in-actual"),
			act:       "testdata/diffDir-data/test5d1",
			exp:       "testdata/diffDir-data/test5d2",
			expDiff:   true,
			expFailed: true,
		},
		{
			ID:        MkID("extra-file-in-expected"),
			act:       "testdata/diffDir-data/test5d2",
			exp:       "testdata/diffDir-data/test5d1",
			expDiff:   true,
			expFailed: true,
		},
		{
			ID:        MkID("d1-not-a-directory"),
			act:       "testdata/diffDir-data/test5d1/file1",
			exp:       "testdata/diffDir-data/test5d2",
			expDiff:   true,
			expFailed: true,
		},
		{
			ID:        MkID("d1-and-d2-not-a-directory"),
			act:       "testdata/diffDir-data/test5d1/file1",
			exp:       "testdata/diffDir-data/test5d2/file1",
			expDiff:   true,
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			actDiff := DiffDir(mt,
				"id", "directory content",
				tc.act, tc.exp)

			DiffBool(t, tc.IDStr(), "dir", actDiff, tc.expDiff)

			testLog, testFailed, testFatal := mt.GetMockAll()

			gfcDiffDir.Check(t, tc.IDStr(), tc.Name, []byte(testLog))
			DiffBool(t, tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			DiffBool(t, tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)

			mt.ResetMock()
		})
	}
}

func TestReportDirectoryDiffs(t *testing.T) {
	testCases := []struct {
		ID
		differences []fileDiff
		expFailed   bool
		expFatal    bool
	}{
		{
			ID: MkID("no-diffs"),
		},
		{
			ID: MkID("1-diff-noDIff-no-files"),
			differences: []fileDiff{
				{kind: noDiff},
			},
		},
		{
			ID: MkID("1-diff-noDIff-with-act"),
			differences: []fileDiff{
				{
					act:  "path/name",
					kind: noDiff,
				},
			},
		},
		{
			ID: MkID("1-diff-noDIff-with-exp"),
			differences: []fileDiff{
				{
					exp:  "path/name",
					kind: noDiff,
				},
			},
		},
		{
			ID: MkID("1-diff-noDIff-with-act-and-exp"),
			differences: []fileDiff{
				{
					act:  "path/name",
					exp:  "path/name",
					kind: noDiff,
				},
			},
		},
		{
			ID: MkID("1-diff-noDIff-with-act-exp-and-extra"),
			differences: []fileDiff{
				{
					act:       "path/name",
					exp:       "path/name",
					extraInfo: "extra info about the diff",
					kind:      noDiff,
				},
			},
		},
		{
			ID: MkID("1-diff-bad-kind"),
			differences: []fileDiff{
				{
					kind: 99,
				},
			},
		},
		{
			ID: MkID("1-diff-openErr"),
			differences: []fileDiff{
				{
					act:  "path/name",
					err:  errors.New("open error"),
					kind: openErr,
				},
			},
		},
		{
			ID: MkID("1-diff-readDirErr"),
			differences: []fileDiff{
				{
					act:  "path/name",
					err:  errors.New("ReadDir error"),
					kind: readDirErr,
				},
			},
		},
		{
			ID: MkID("1-diff-statErr"),
			differences: []fileDiff{
				{
					act:  "path/name",
					err:  errors.New("Stat error"),
					kind: statErr,
				},
			},
		},
		{
			ID: MkID("1-diff-fileTypeDiff-act-file-exp-dir"),
			differences: []fileDiff{
				{
					act:     "path/name",
					exp:     "path/name",
					actMode: 0,
					expMode: fs.ModeDir,
					kind:    fileTypeDiff,
				},
			},
		},
		{
			ID: MkID("1-diff-badFileType"),
			differences: []fileDiff{
				{
					act:       "path/name",
					actMode:   0,
					extraInfo: "must be directory",
					kind:      badFileType,
				},
			},
		},
		{
			ID: MkID("1-diff-fileTypeDiff-act-file-exp-symlink"),
			differences: []fileDiff{
				{
					act:     "path/name",
					exp:     "path/name",
					actMode: 0,
					expMode: fs.ModeSymlink,
					kind:    fileTypeDiff,
				},
			},
		},
		{
			ID: MkID("1-diff-fileTypeDiff-act-file-exp-namedpipe"),
			differences: []fileDiff{
				{
					act:     "path/name",
					exp:     "path/name",
					actMode: 0,
					expMode: fs.ModeNamedPipe,
					kind:    fileTypeDiff,
				},
			},
		},
		{
			ID: MkID("1-diff-fileTypeDiff-act-file-exp-socket"),
			differences: []fileDiff{
				{
					act:     "path/name",
					exp:     "path/name",
					actMode: 0,
					expMode: fs.ModeSocket,
					kind:    fileTypeDiff,
				},
			},
		},
		{
			ID: MkID("1-diff-fileTypeDiff-act-file-exp-device"),
			differences: []fileDiff{
				{
					act:     "path/name",
					exp:     "path/name",
					actMode: 0,
					expMode: fs.ModeDevice,
					kind:    fileTypeDiff,
				},
			},
		},
		{
			ID: MkID("1-diff-fileTypeDiff-act-file-exp-char-device"),
			differences: []fileDiff{
				{
					act:     "path/name",
					exp:     "path/name",
					actMode: 0,
					expMode: fs.ModeDevice | fs.ModeCharDevice,
					kind:    fileTypeDiff,
				},
			},
		},
		{
			ID: MkID("1-diff-fileTypeDiff-act-file-exp-irregular"),
			differences: []fileDiff{
				{
					act:     "path/name",
					exp:     "path/name",
					actMode: 0,
					expMode: fs.ModeIrregular,
					kind:    fileTypeDiff,
				},
			},
		},
		{
			ID: MkID("1-diff-permDiff"),
			differences: []fileDiff{
				{
					act:     "path/name",
					exp:     "path/name",
					actMode: 0,
					expMode: 0o700,
					kind:    permDiff,
				},
			},
		},
		{
			ID: MkID("1-diff-otherModeDiff"),
			differences: []fileDiff{
				{
					act:     "path/name",
					exp:     "path/name",
					actMode: fs.ModeAppend | fs.ModeExclusive | fs.ModeSetuid | fs.ModeSticky,
					expMode: fs.ModeAppend | fs.ModeExclusive | fs.ModeTemporary | fs.ModeSetgid,
					kind:    modeDiff,
				},
			},
		},
		{
			ID: MkID("1-diff-act-entry-missing"),
			differences: []fileDiff{
				{
					act:  "path/name",
					kind: entryMissing,
				},
			},
		},
		{
			ID: MkID("1-diff-exp-entry-missing"),
			differences: []fileDiff{
				{
					exp:  "path/name",
					kind: entryMissing,
				},
			},
		},
		{
			ID: MkID("1-diff-sizeDiff"),
			differences: []fileDiff{
				{
					act:     "path/name",
					exp:     "path/name",
					actSize: 42,
					expSize: 43,
					kind:    sizeDiff,
				},
			},
		},
		{
			ID: MkID("1-diff-contentsDiff"),
			differences: []fileDiff{
				{
					act:       "path/name",
					exp:       "path/name",
					extraInfo: "some more details",
					kind:      contentsDiff,
				},
			},
		},
		{
			ID: MkID("2-diffs-names-differ"),
			differences: []fileDiff{
				{
					act:       "path/name",
					exp:       "path/name",
					extraInfo: "some more details",
					kind:      contentsDiff,
				},
				{
					act:       "path2/name",
					exp:       "path2/name",
					extraInfo: "some more details",
					kind:      contentsDiff,
				},
			},
		},
		{
			ID: MkID("2-diffs-names-same"),
			differences: []fileDiff{
				{
					act:     "path/name",
					exp:     "path/name",
					actMode: 0,
					expMode: 0o700,
					kind:    permDiff,
				},
				{
					act:       "path/name",
					exp:       "path/name",
					extraInfo: "some more details",
					kind:      contentsDiff,
				},
			},
		},
		{
			ID: MkID("3-diffs-names-same"),
			differences: []fileDiff{
				{
					act:     "path/name",
					exp:     "path/name",
					actMode: 0,
					expMode: 0o700,
					kind:    permDiff,
				},
				{
					act:     "path/name",
					exp:     "path/name",
					actMode: fs.ModeSetuid,
					expMode: fs.ModeSetgid,
					kind:    modeDiff,
				},
				{
					act:       "path/name",
					exp:       "path/name",
					extraInfo: "some more details",
					kind:      contentsDiff,
				},
			},
		},
		{
			ID: MkID("11-diffs"),
			differences: []fileDiff{
				{
					act:     "path/name",
					exp:     "path/name",
					actMode: 0,
					expMode: 0o700,
					kind:    permDiff,
				},
				{
					act:     "path/name",
					exp:     "path/name",
					actMode: fs.ModeSetuid,
					expMode: fs.ModeSetgid,
					kind:    modeDiff,
				},
				{
					act:       "path/name",
					exp:       "path/name",
					extraInfo: "some more details",
					kind:      contentsDiff,
				},
				{
					exp:  "path/name1",
					kind: entryMissing,
				},
				{
					exp:  "path/name2",
					kind: entryMissing,
				},
				{
					exp:  "path/name3",
					kind: entryMissing,
				},
				{
					exp:  "path/name4",
					kind: entryMissing,
				},
				{
					exp:  "path/name5",
					kind: entryMissing,
				},
				{
					exp:  "path/name6",
					kind: entryMissing,
				},
				{
					exp:  "path/name7",
					kind: entryMissing,
				},
				{
					exp:  "path/name8",
					kind: entryMissing,
				},
			},
		},
	}

	for _, tc := range testCases {
		mt := &MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			reportDirEntryDiffs(mt, tc.differences)

			testLog, testFailed, testFatal := mt.GetMockAll()

			gfcReportDirDiffs.Check(t, tc.IDStr(), tc.Name, []byte(testLog))

			// these are always expected to be false
			DiffBool(t, tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			DiffBool(t, tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)

			mt.ResetMock()
		})
	}
}

func TestDiffFile(t *testing.T) {
	testCases := []struct {
		ID
		act       string
		exp       string
		expDiff   bool
		expFailed bool
		expFatal  bool
	}{
		{
			ID:  MkID("no-diff-both-dirs-same"),
			act: "testdata/diffDir-data/test1d1",
			exp: "testdata/diffDir-data/test1d1",
		},
		{
			ID:  MkID("no-diff-both-files-same"),
			act: "testdata/diffDir-data/test1d1/file1",
			exp: "testdata/diffDir-data/test1d1/file1",
		},
	}

	for _, tc := range testCases {
		mt := &MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			actDiff := DiffFile(mt,
				"id", "file",
				tc.act, tc.exp)

			DiffBool(t, tc.IDStr(), "dir", actDiff, tc.expDiff)

			testLog, testFailed, testFatal := mt.GetMockAll()

			gfcDiffFile.Check(t, tc.IDStr(), tc.Name, []byte(testLog))
			DiffBool(t, tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			DiffBool(t, tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)

			mt.ResetMock()
		})
	}
}
