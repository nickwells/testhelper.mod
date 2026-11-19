package testhelper

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

const gfIntro = "    goldenFile_test.go:99: "

// these constants give the names of the keys in the map returned by
// makeGfTestDir.
const (
	gfdmBaseDir           = "baseDir"
	gfdmExistingFile1     = "existing1"
	gfdmExistingFile2     = "existing2"
	gfdmNoWriteDir        = "noWriteDir"
	gfdmNoWriteDirFile    = "noWriteDirFile"
	gfdmNoWriteDirDirFile = "noWriteDirDirFile"
	gfdmMissingDir1       = "missingDir1"
	gfdmMissingDir1File   = "missingDir1File"
	gfdmMissingDir2       = "missingDir2"
	gfdmMissingDir2File   = "missingDir2File"
	gfdmMissingFile1      = "missingFile1"
	gfdmMissingFile2      = "missingFile2"
	gfdmUnreadableFile    = "unreadable"
	gfdmUnwriteableFile   = "unwriteable"
)

// makeGfDirMap creates and returns the set of directories and files to be
// used to test the Golden File functions.
func makeGfDirMap() TestDataDirMap {
	const baseContent = "GoldenFile: "

	const (
		noWriteDirPerms    = 0o500
		readWriteDirPerms  = 0o700
		nilPerms           = 0o000
		allPerms           = 0o700
		readOnlyFilePerms  = 0o400
		readWriteFilePerms = 0o600
	)

	canonicalMap := TestDataDirMap{}

	canonicalMap[gfdmExistingFile1] = TestDataDirEntry{
		Filename:   "existing1",
		Exists:     true,
		HasContent: true,
		Content:    baseContent + "existing1",
		Perms:      readWriteFilePerms,
	}

	canonicalMap[gfdmExistingFile2] = TestDataDirEntry{
		Filename:   "existing2",
		Exists:     true,
		HasContent: true,
		Content:    baseContent + "existing2",
		Perms:      readWriteFilePerms,
	}

	canonicalMap[gfdmNoWriteDir] = TestDataDirEntry{
		Filename: "noWriteDir",
		Exists:   true,
		IsDir:    true,
		Perms:    noWriteDirPerms,
	}

	canonicalMap[gfdmNoWriteDirFile] = TestDataDirEntry{
		Filename: filepath.Join("noWriteDir", "file"),
		Perms:    readWriteFilePerms,
	}

	canonicalMap[gfdmNoWriteDirDirFile] = TestDataDirEntry{
		Filename: filepath.Join("noWriteDir", "missing", "file"),
		Perms:    readWriteFilePerms,
	}

	canonicalMap[gfdmMissingDir1] = TestDataDirEntry{
		Filename: "missing1",
		IsDir:    true,
		Perms:    readWriteDirPerms,
	}

	canonicalMap[gfdmMissingDir1File] = TestDataDirEntry{
		Filename: filepath.Join("missing1", "file"),
		Perms:    readWriteFilePerms,
	}

	canonicalMap[gfdmMissingDir2] = TestDataDirEntry{
		Filename: "missing2",
		IsDir:    true,
		Perms:    readWriteDirPerms,
	}

	canonicalMap[gfdmMissingDir2File] = TestDataDirEntry{
		Filename: filepath.Join("missing2", "file"),
		Perms:    readWriteFilePerms,
	}

	canonicalMap[gfdmMissingFile1] = TestDataDirEntry{
		Filename: "missingFile1",
		Perms:    readWriteFilePerms,
	}

	canonicalMap[gfdmMissingFile2] = TestDataDirEntry{
		Filename: "missingFile2",
		Perms:    readWriteFilePerms,
	}

	canonicalMap[gfdmUnreadableFile] = TestDataDirEntry{
		Filename: "unreadable",
		Exists:   true,
		Perms:    nilPerms,
	}

	canonicalMap[gfdmUnwriteableFile] = TestDataDirEntry{
		Filename:   "unwriteable",
		Exists:     true,
		HasContent: true,
		Content:    baseContent + "unwriteable",
		Perms:      readOnlyFilePerms,
	}

	return canonicalMap
}

func TestGoldenFilePathName(t *testing.T) {
	testCases := []struct {
		ID
		ExpPanic
		gfc          GoldenFileCfg
		fname        string
		expectedPath string
	}{
		{
			ID: MkID("has all parts"),
			gfc: GoldenFileCfg{
				DirNames: []string{"subdir"},
				Pfx:      "PFX",
				Sfx:      "SFX",
			},
			fname: "file",
			expectedPath: filepath.Join("testdata", "GoldenFiles",
				"subdir",
				"PFX.file.SFX"),
		},
		{
			ID: MkID("no prefix"),
			gfc: GoldenFileCfg{
				DirNames: []string{"subdir"},
				Sfx:      "SFX",
			},
			fname: "file",
			expectedPath: filepath.Join("testdata", "GoldenFiles",
				"subdir",
				"file.SFX"),
		},
		{
			ID: MkID("no suffix"),
			gfc: GoldenFileCfg{
				DirNames: []string{"subdir"},
				Pfx:      "PFX",
			},
			fname: "file",
			expectedPath: filepath.Join("testdata", "GoldenFiles",
				"subdir",
				"PFX.file"),
		},
		{
			ID: MkID("no prefix or suffix"),
			gfc: GoldenFileCfg{
				DirNames: []string{"subdir"},
			},
			fname: "file",
			expectedPath: filepath.Join("testdata", "GoldenFiles",
				"subdir",
				"file"),
		},
		{
			ID: MkID("bad filename (has embedded ..)"),
			ExpPanic: MkExpPanic("bad DirNames: " +
				`"testdata/subdir/f" must start with "testdata/GoldenFiles"`),
			gfc: GoldenFileCfg{
				DirNames: []string{"..", "subdir"},
			},
			fname: "f",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			var path string

			panicked, panicVal, stack := PanicSafe(func() {
				path = tc.gfc.PathName(tc.fname)
			})

			CheckExpPanicError(t, panicked, panicVal, tc, stack)

			if panicked {
				return
			}

			if path != tc.expectedPath {
				t.Log(tc.IDStr())
				t.Logf("\t: expected path: %s\n", tc.expectedPath)
				t.Logf("\t:           got: %s\n", path)
				t.Errorf("\t: Unexpected pathname\n")
			}
		})
	}
}

func TestGoldenFileConfig_validateFlags(t *testing.T) {
	testCases := []struct {
		ID
		ExpPanic
		gfc *GoldenFileCfg
	}{
		{
			ID: MkID("good GFC - has update flag"),
			gfc: &GoldenFileCfg{
				DirNames: []string{"feature", "GoldenFiles"},

				UpdFlagName:  "upd-files-feature",
				updFlagAdded: true,
			},
		},
		{
			ID: MkID("bad GFC - no update flag"),
			ExpPanic: MkExpPanic("the name of the flag to" +
				" update the golden files" +
				" has not been given"),
			gfc: &GoldenFileCfg{
				DirNames: []string{"feature", "GoldenFiles"},
			},
		},
		{
			ID: MkID("bad GFC - update flag - not added"),
			ExpPanic: MkExpPanic(gfcUpdateFlagMissing +
				` "upd-files-feature". ` +
				gfcUpdateFlagHowto),
			gfc: &GoldenFileCfg{
				DirNames:    []string{"feature", "GoldenFiles"},
				UpdFlagName: "upd-files-feature",
			},
		},
		{
			ID: MkID("bad GFC - has keep bad results flag - not added"),
			ExpPanic: MkExpPanic(gfcKeepBadResultsFlagMissing +
				` "keep-bad-results-feature". ` +
				gfcKeepBadResultsFlagHowto),
			gfc: &GoldenFileCfg{
				DirNames:               []string{"feature", "GoldenFiles"},
				UpdFlagName:            "upd-files-feature",
				updFlagAdded:           true,
				KeepBadResultsFlagName: "keep-bad-results-feature",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			panicked, panicVal, stack := PanicSafe(func() {
				tc.gfc.validateFlags()
			})
			CheckExpPanic(t, panicked, panicVal, tc, stack)
		})
	}
}

// checkFileExists returns true if the file exists, false otherwise
func checkFileExists(fName string) bool {
	_, err := os.Lstat(fName)

	return !errors.Is(err, fs.ErrNotExist)
}

func TestWriteFile(t *testing.T) {
	gfdm, cleanup := makeGfDirMap().MakeDir(t)

	if cleanup != nil {
		defer cleanup()
	}

	if gfdm == nil {
		t.Fatal("couldn't create the test files/directories")

		return
	}

	tempDirName, err := os.MkdirTemp("", "TestWriteFile.")
	if err != nil {
		t.Fatal("couldn't create the temp dir:", err)

		return
	}

	defer func() { _ = os.RemoveAll(tempDirName) }()

	tmpDirFName := filepath.Join(tempDirName, "nonLocalFile")

	testCases := []struct {
		ID
		filename      string
		val           string
		expWriteOK    bool
		expFileExists bool
		expTestLog    string
		expFailed     bool
		expFatal      bool
	}{
		{
			ID:       MkID("non-local file"),
			filename: tmpDirFName,
			val:      "TEST: non-local-file",
			expTestLog: gfIntro + "test: ID\n" +
				gfIntro + "\t: bad test filename: \"" + tmpDirFName + "\"\n" +
				gfIntro + "\t: it is not local to the test directory\n" +
				gfIntro + "\t: the test file has not been written\n",
			expFailed: true,
		},
		{
			ID:       MkID("file in unwriteable dir"),
			filename: gfdm[gfdmNoWriteDirFile].Filename,
			val:      "TEST: file-in-unwriteable-dir",
			expTestLog: gfIntro + "test: ID\n" +
				gfIntro + "\t: couldn't write the test file: \"" +
				gfdm[gfdmNoWriteDirFile].Filename + "\"\n" +
				gfIntro + "\t: error: open " +
				gfdm[gfdmNoWriteDirFile].Filename + ": permission denied\n",
			expFailed: true,
		},
		{
			ID:       MkID("unwriteable file"),
			filename: gfdm[gfdmUnwriteableFile].Filename,
			val:      "TEST: unwriteable-file",
			expTestLog: gfIntro + "test: ID\n" +
				gfIntro + "\t: couldn't write the test file: \"" +
				gfdm[gfdmUnwriteableFile].Filename + "\"\n" +
				gfIntro + "\t: error: open " +
				gfdm[gfdmUnwriteableFile].Filename + ": permission denied\n",
			expFileExists: true,
			expFailed:     true,
		},
		{
			ID:            MkID("missing dir file"),
			filename:      gfdm[gfdmMissingDir1File].Filename,
			val:           "TEST: expected-content",
			expWriteOK:    true,
			expFileExists: true,
		},
		{
			ID:            MkID("existing file"),
			filename:      gfdm[gfdmExistingFile1].Filename,
			val:           "TEST: expected-content",
			expWriteOK:    true,
			expFileExists: true,
		},
	}

	for _, tc := range testCases {
		mt := &MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			writeOK := GoldenFileCfg{}.writeFile(mt,
				"test: ID", tc.filename, "test",
				[]byte(tc.val))

			DiffBool(t, tc.IDStr(), tc.filename, writeOK, tc.expWriteOK)

			fileExists := checkFileExists(tc.filename)
			DiffBool(t,
				tc.IDStr(), tc.filename+" exists",
				fileExists, tc.expFileExists)

			if fileExists && tc.expFileExists && writeOK {
				contents, err := os.ReadFile(tc.filename)
				if err != nil {
					t.Fatalf("couldn't read %q to check its contents: %s",
						tc.filename, err)

					return
				}

				DiffString(t,
					tc.IDStr(), "post-write content",
					string(contents), tc.val)
			}

			testLog, testFailed, testFatal := mt.GetMockAll()

			DiffStringMultiLine(t, tc.IDStr(), "test log",
				testLog, tc.expTestLog)
			DiffBool(t, tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			DiffBool(t, tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)

			mt.ResetMock()
		})
	}
}

func TestKeepBadResults(t *testing.T) {
	gfdm, cleanup := makeGfDirMap().MakeDir(t)

	if cleanup != nil {
		defer cleanup()
	}

	if gfdm == nil {
		t.Fatal("couldn't create the test files/directories")
		return
	}

	testCases := []struct {
		ID
		gfc           GoldenFileCfg
		filename      string
		val           string
		expFileExists bool
		expTestLog    string
		expFailed     bool
		expFatal      bool
	}{
		{
			ID:            MkID("flag not set - no flag name"),
			gfc:           GoldenFileCfg{},
			filename:      gfdm[gfdmMissingFile1].Filename,
			val:           "TestKeepBadResults: bad-results",
			expFileExists: false,
		},
		{
			ID:            MkID("flag not set - flag name set"),
			gfc:           GoldenFileCfg{KeepBadResultsFlagName: "any"},
			filename:      gfdm[gfdmMissingFile2].Filename,
			val:           "TestKeepBadResults: bad-results",
			expFileExists: false,
			expTestLog: gfIntro + "\t: ---\n" +
				gfIntro + "\t: " + gfcKeepBadResultsMessage + "\n" +
				gfIntro + "\t\t: pass \"-any\" to 'go test'\n",
			expFailed: true,
		},
		{
			ID:            MkID("flag set - ok - dir exists"),
			gfc:           GoldenFileCfg{keepBadResultsFlag: true},
			filename:      gfdm[gfdmExistingFile1].Filename,
			val:           "TestKeepBadResults: bad-results",
			expFileExists: true,
		},
		{
			ID:            MkID("flag set - ok - dir does not exist"),
			gfc:           GoldenFileCfg{keepBadResultsFlag: true},
			filename:      gfdm[gfdmMissingDir1File].Filename,
			val:           "TestKeepBadResults: bad-results",
			expFileExists: true,
		},
		{
			ID:            MkID("flag set - bad - cannot write to dir"),
			gfc:           GoldenFileCfg{keepBadResultsFlag: true},
			filename:      gfdm[gfdmNoWriteDirFile].Filename,
			val:           "TestKeepBadResults: bad-results",
			expFileExists: false,
			expTestLog: gfIntro + "test: ID\n" +
				gfIntro + "\t: couldn't write the bad results file: \"" +
				gfdm[gfdmNoWriteDirFile].Filename + badResultsSuffix + "\"\n" +
				gfIntro + "\t: error: open " +
				gfdm[gfdmNoWriteDirFile].Filename + badResultsSuffix +
				": permission denied\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			tc.gfc.keepBadResults(mt, "test: ID", tc.filename, []byte(tc.val))

			badResultsFilename := tc.filename + badResultsSuffix

			fileExists := checkFileExists(badResultsFilename)
			DiffBool(t,
				tc.IDStr(), badResultsFilename+" exists",
				fileExists, tc.expFileExists)

			if fileExists && tc.expFileExists {
				contents, err := os.ReadFile(badResultsFilename) //nolint:gosec
				if err != nil {
					t.Fatalf("couldn't read %q to check its contents: %s",
						badResultsFilename, err)

					return
				}

				DiffString(t,
					tc.IDStr(), "post-write bad-results content",
					string(contents), tc.val)
			}

			testLog, testFailed, testFatal := mt.GetMockAll()

			DiffStringMultiLine(t, tc.IDStr(), "test log",
				testLog, tc.expTestLog)
			DiffBool(t, tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			DiffBool(t, tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)

			mt.ResetMock()
		})
	}
}

func TestAddUpdateFlag(t *testing.T) {
	expGfGlob := filepath.Join("testdata", "GoldenFiles", "any", "*")

	testCases := []struct {
		ID
		ExpPanic
		gfc GoldenFileCfg
	}{
		{
			ID: MkID("previously set - early return"),
			gfc: GoldenFileCfg{
				DirNames:     []string{"any"},
				updFlagAdded: true,
			},
		},
		{
			ID: MkID("bad - no flag name"),
			ExpPanic: MkExpPanic(
				"AddUpdateFlag has been called for files in " +
					expGfGlob +
					" but the GoldenFileCfg has no flag name set"),
			gfc: GoldenFileCfg{
				DirNames: []string{"any"},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			panicked, panicVal, stackTrace := PanicSafe(func() {
				tc.gfc.AddUpdateFlag()
			})
			CheckExpPanicError(t, panicked, panicVal, tc, stackTrace)
		})
	}
}

func TestAddKeepBadResultsFlag(t *testing.T) {
	expGfGlob := filepath.Join("testdata", "GoldenFiles", "any", "*")

	testCases := []struct {
		ID
		ExpPanic
		gfc GoldenFileCfg
	}{
		{
			ID: MkID("previously set - early return"),
			gfc: GoldenFileCfg{
				DirNames:                []string{"any"},
				keepBadResultsFlagAdded: true,
			},
		},
		{
			ID: MkID("bad - no flag name"),
			ExpPanic: MkExpPanic(
				"AddKeepBadResultsFlag has been called for files in " +
					expGfGlob +
					" but the GoldenFileCfg has no flag name set"),
			gfc: GoldenFileCfg{
				DirNames: []string{"any"},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			panicked, panicVal, stackTrace := PanicSafe(func() {
				tc.gfc.AddKeepBadResultsFlag()
			})
			CheckExpPanicError(t, panicked, panicVal, tc, stackTrace)
		})
	}
}

func TestGfContentsMatch(t *testing.T) {
	gfdm, cleanup := makeGfDirMap().MakeDir(t)

	if cleanup != nil {
		defer cleanup()
	}

	if gfdm == nil {
		t.Fatal("couldn't create the test files/directories")
		return
	}

	testCases := []struct {
		ID
		filename      string
		val           string
		expContent    string
		expNoChange   bool
		expCopyExists bool
		expTestLog    string
		expFailed     bool
		expFatal      bool
	}{
		{
			ID:          MkID("no change"),
			filename:    gfdm[gfdmExistingFile1].Filename,
			val:         gfdm[gfdmExistingFile1].Content,
			expNoChange: true,
		},
		{
			ID:            MkID("new value / copy file generated"),
			filename:      gfdm[gfdmExistingFile2].Filename,
			val:           "TestGfContentsMatch: new content",
			expContent:    gfdm[gfdmExistingFile2].Content,
			expCopyExists: true,
		},
		{
			ID:       MkID("no original file"),
			filename: gfdm[gfdmMissingFile1].Filename,
			val:      "TestGfContentsMatch: any value",
		},
		{
			ID:       MkID("unreadable file"),
			filename: gfdm[gfdmUnreadableFile].Filename,
			val:      "TestGfContentsMatch: any value",
			expTestLog: gfIntro + "test: ID\n" +
				gfIntro + "\t: couldn't save the original contents\n" +
				gfIntro + "\t: couldn't read the golden file: \"" +
				gfdm[gfdmUnreadableFile].Filename + "\"\n" +
				gfIntro + "\t: error: open " +
				gfdm[gfdmUnreadableFile].Filename +
				": permission denied\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			noChange := GoldenFileCfg{}.contentsMatch(mt,
				"test: ID", tc.filename,
				[]byte(tc.val))

			DiffBool(t,
				tc.IDStr(), "content unchanged",
				noChange, tc.expNoChange)

			origfileName := tc.filename + originalFileSuffix

			fileExists := checkFileExists(origfileName)
			DiffBool(t,
				tc.IDStr(), origfileName+" exists",
				fileExists, tc.expCopyExists)

			if fileExists && tc.expCopyExists {
				contents, err := os.ReadFile(origfileName) //nolint:gosec
				if err != nil {
					t.Fatalf("couldn't read %q to check its contents: %s",
						origfileName, err)

					return
				}

				DiffString(t,
					tc.IDStr(), "post-write original content",
					string(contents), tc.expContent)
			}

			testLog, testFailed, testFatal := mt.GetMockAll()

			DiffStringMultiLine(t, tc.IDStr(), "test log",
				testLog, tc.expTestLog)
			DiffBool(t, tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			DiffBool(t, tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)

			mt.ResetMock()
		})
	}
}

func TestGetExpVal(t *testing.T) {
	newContent := t.Name() + ": New! New! New!"

	gfdm, cleanup := makeGfDirMap().MakeDir(t)

	if cleanup != nil {
		defer cleanup()
	}

	if gfdm == nil {
		t.Fatal("couldn't create the test files/directories")

		return
	}

	testCases := []struct {
		ID
		filename      string
		val           string
		gfc           GoldenFileCfg
		expContent    string
		expGotEV      bool
		expFileExists bool
		expTestLog    string
		expFailed     bool
		expFatal      bool
	}{
		{
			ID:       MkID("bad - missing file1"),
			filename: gfdm[gfdmMissingFile1].Filename,
			expTestLog: gfIntro + "test: ID\n" +
				gfIntro +
				"\t: couldn't read the expected value from the golden file \"" +
				gfdm[gfdmMissingFile1].Filename + "\"\n" +
				gfIntro + "\t: error: open " + gfdm[gfdmMissingFile1].Filename +
				": no such file or directory\n",
			expFailed: true,
		},
		{
			ID:            MkID("good - missing file2 - update"),
			filename:      gfdm[gfdmMissingFile2].Filename,
			val:           newContent,
			gfc:           GoldenFileCfg{updFlag: true},
			expContent:    newContent,
			expGotEV:      true,
			expFileExists: true,
		},
		{
			ID:            MkID("good - original file1 - no update"),
			filename:      gfdm[gfdmExistingFile1].Filename,
			val:           newContent,
			gfc:           GoldenFileCfg{updFlag: false},
			expContent:    gfdm[gfdmExistingFile1].Content,
			expGotEV:      true,
			expFileExists: true,
		},
		{
			ID:            MkID("good - original file2 - update"),
			filename:      gfdm[gfdmExistingFile2].Filename,
			val:           newContent,
			gfc:           GoldenFileCfg{updFlag: true},
			expContent:    newContent,
			expGotEV:      true,
			expFileExists: true,
		},
		{
			ID:            MkID("bad - unwriteable file - update"),
			filename:      gfdm[gfdmUnwriteableFile].Filename,
			val:           newContent,
			gfc:           GoldenFileCfg{updFlag: true},
			expFileExists: true,
			expContent:    gfdm[gfdmUnwriteableFile].Content,
			expTestLog: gfIntro + "test: ID\n" +
				gfIntro + "\t: couldn't write the golden file: \"" +
				gfdm[gfdmUnwriteableFile].Filename + "\"\n" +
				gfIntro + "\t: error: open " +
				gfdm[gfdmUnwriteableFile].Filename + ": permission denied\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			ev, gotEV := tc.gfc.getExpVal(mt,
				"test: ID", tc.filename,
				[]byte(tc.val))

			DiffBool(t,
				tc.IDStr(), "EV retrieved",
				gotEV, tc.expGotEV)

			if gotEV && tc.expGotEV {
				DiffString(t,
					tc.IDStr(), "content",
					string(ev), tc.expContent)
			}

			fileExists := checkFileExists(tc.filename)
			DiffBool(t,
				tc.IDStr(), tc.filename+" exists",
				fileExists, tc.expFileExists)

			if fileExists && tc.expFileExists {
				contents, err := os.ReadFile(tc.filename)
				if err != nil {
					t.Fatalf("couldn't read %q to check its contents: %s",
						tc.filename, err)

					return
				}

				DiffString(t,
					tc.IDStr(), "content from file",
					string(contents), tc.expContent)
			}

			testLog, testFailed, testFatal := mt.GetMockAll()

			DiffStringMultiLine(t, tc.IDStr(), "test log",
				testLog, tc.expTestLog)
			DiffBool(t, tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			DiffBool(t, tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)

			mt.ResetMock()
		})
	}
}

func TestMakeGoldenFileDir(t *testing.T) {
	gfdm, cleanup := makeGfDirMap().MakeDir(t)

	if cleanup != nil {
		defer cleanup()
	}

	if gfdm == nil {
		t.Fatal("couldn't create the test files/directories")

		return
	}

	testCases := []struct {
		ID
		filename   string
		expOK      bool
		expTestLog string
		expFailed  bool
		expFatal   bool
	}{
		{
			ID:       MkID("file in missing dir"),
			filename: gfdm[gfdmMissingDir1File].Filename,
			expOK:    true,
		},
		{
			ID:       MkID("file with no dir"),
			filename: "file",
			expOK:    false,
			expTestLog: gfIntro + "test ID\n" +
				gfIntro + "\t: the file is in the current directory\n" +
				gfIntro + "\t: couldn't write the GFtype file: \"file\"\n",
			expFailed: true,
		},
		{
			ID:       MkID("file with missing dir in unwriteable dir"),
			filename: gfdm[gfdmNoWriteDirDirFile].Filename,
			expOK:    false,
			expTestLog: gfIntro + "test ID\n" +
				gfIntro + "\t: couldn't make the directory, \"" +
				filepath.Dir(gfdm[gfdmNoWriteDirDirFile].Filename) + "\"" +
				" for the GFtype file\n" +
				gfIntro + "\t: couldn't write the GFtype file: \"" +
				gfdm[gfdmNoWriteDirDirFile].Filename + "\"\n" +
				gfIntro + "\t: error: mkdir " +
				filepath.Dir(gfdm[gfdmNoWriteDirDirFile].Filename) +
				": permission denied\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			ok := GoldenFileCfg{}.makeGoldenFileDir(mt,
				"test ID", tc.filename, "GFtype")

			DiffBool(t,
				tc.IDStr(), "directory successfully made",
				ok, tc.expOK)

			if ok && tc.expOK {
				dir := filepath.Dir(tc.filename)
				fileExists := checkFileExists(dir)

				DiffBool(t,
					tc.IDStr(), dir+" exists",
					fileExists, tc.expOK)
			}

			testLog, testFailed, testFatal := mt.GetMockAll()

			DiffStringMultiLine(t, tc.IDStr(), "test log",
				testLog, tc.expTestLog)
			DiffBool(t, tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			DiffBool(t, tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)

			mt.ResetMock()
		})
	}
}

func TestCheckFile(t *testing.T) {
	gfdm, cleanup := makeGfDirMap().MakeDir(t)

	if cleanup != nil {
		defer cleanup()
	}

	if gfdm == nil {
		t.Fatal("couldn't create the test files/directories")

		return
	}

	testCases := []struct {
		ID
		filename   string
		gfc        GoldenFileCfg
		val        string
		expOK      bool
		expTestLog string
		expFailed  bool
		expFatal   bool
	}{
		{
			ID:       MkID("act == exp"),
			filename: gfdm[gfdmExistingFile1].Filename,
			gfc: GoldenFileCfg{
				UpdFlagName: "any",
			},
			val:   gfdm[gfdmExistingFile1].Content,
			expOK: true,
		},
		{
			ID:       MkID("missing file - no update"),
			filename: gfdm[gfdmMissingFile1].Filename,
			gfc: GoldenFileCfg{
				UpdFlagName: "any",
			},
			val:   "Differing value",
			expOK: false,
			expTestLog: gfIntro + "test ID\n" +
				gfIntro +
				"\t: couldn't read the expected value from the golden file \"" +
				gfdm[gfdmMissingFile1].Filename + "\"\n" +
				gfIntro + "\t: error: open " +
				gfdm[gfdmMissingFile1].Filename +
				": no such file or directory\n" +
				gfIntro + "\t: ---\n" +
				gfIntro + "\t: to update the golden file\n" +
				gfIntro + "\t\t: pass \"-any\" to 'go test'\n" +
				gfIntro + "\t: actual\n" +
				"    Differing value\n",
			expFailed: true,
		},
		{
			ID:       MkID("existing file - differing value - no update"),
			filename: gfdm[gfdmExistingFile1].Filename,
			gfc: GoldenFileCfg{
				UpdFlagName: "any",
			},
			val:   "Differing value",
			expOK: false,
			expTestLog: gfIntro + "test ID\n" +
				gfIntro +
				"\t: expected value [0]: diff @ 0:" +
				" \"GoldenFile: existing1\"\n" +
				gfIntro +
				"\t:   actual value [0]:         :" +
				" \"Differing value\"\n" +
				gfIntro + "\t: lengths differ: expected: 21, actual: 15 [-6]\n" +
				gfIntro + "\t: 1 difference found\n" +
				gfIntro + "\t: value is incorrect\n" +
				gfIntro + "\t: ---\n" +
				gfIntro + "\t: the value differs from" +
				" the contents of the golden file: \"" +
				gfdm[gfdmExistingFile1].Filename + "\"\n" +
				gfIntro + "\t: to update the golden file\n" +
				gfIntro + "\t\t: pass \"-any\" to 'go test'\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			ok := tc.gfc.checkFile(mt, "test ID", tc.filename, []byte(tc.val))

			DiffBool(t,
				tc.IDStr(), "compares the same",
				ok, tc.expOK)

			testLog, testFailed, testFatal := mt.GetMockAll()

			DiffStringMultiLine(t, tc.IDStr(), "test log",
				testLog, tc.expTestLog)
			DiffBool(t, tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			DiffBool(t, tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)

			mt.ResetMock()
		})
	}
}
