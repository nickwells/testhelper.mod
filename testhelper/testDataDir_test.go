package testhelper_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

const testDirIntro = "    testDataDir_test.go:99: "

func TestMakeTestDataDir(t *testing.T) {
	const tdName = "testdata/tmpDir.TestName"

	testCases := []struct {
		testhelper.ID
		dirMap           testhelper.TestDataDirMap
		expNonNilDirMap  bool
		expNonNilCleanup bool
		expTestLog       string
		expFailed        bool
		expFatal         bool
	}{
		{
			ID:               testhelper.MkID("all good - no map entries"),
			dirMap:           testhelper.TestDataDirMap{},
			expNonNilDirMap:  true,
			expNonNilCleanup: true,
		},
		{
			ID: testhelper.MkID("all good - just one file"),
			dirMap: testhelper.TestDataDirMap{
				"k1": {
					Filename: "file1",
				},
			},
			expNonNilDirMap:  true,
			expNonNilCleanup: true,
		},
		{
			ID: testhelper.MkID("bad - empty filename"),
			dirMap: testhelper.TestDataDirMap{
				"k1": {
					Filename: "",
				},
			},
			expTestLog: testDirIntro + "TestName\n" +
				testDirIntro + "\t: k1\n" +
				testDirIntro + "\t: the Filename is empty\n",
			expFailed: true,
			expFatal:  true,
		},
		{
			ID: testhelper.MkID("map has dup entries"),
			dirMap: testhelper.TestDataDirMap{
				"k1": {
					Filename: "file1",
				},
				"k2": {
					Filename: "file1",
				},
			},
			expTestLog: testDirIntro + "TestName\n" +
				testDirIntro +
				"\t: map entries \"k1\" and \"k2\" both have filename: \"" +
				tdName + "/file1" + "\"\n" +
				testDirIntro + "\t: duplicate filename\n",
			expFailed: true,
			expFatal:  true,
		},
		{
			ID: testhelper.MkID("map has non-local entry"),
			dirMap: testhelper.TestDataDirMap{
				"k1": {
					Filename: filepath.Join("..", "..", "file1"),
				},
			},
			expTestLog: testDirIntro + "TestName\n" +
				testDirIntro + "\t: k1\n" +
				testDirIntro + "\t:      filename: \"../../file1\"\n" +
				testDirIntro + "\t:   joined name: \"file1\"\n" +
				testDirIntro + "\t: doesn't start: \"" + tdName + "\"\n" +
				testDirIntro + "\t: bad filename\n",
			expFailed: true,
			expFatal:  true,
		},
		{
			ID: testhelper.MkID("bad perms"),
			dirMap: testhelper.TestDataDirMap{
				"k1": {
					Filename: "file1",
					Perms:    0o7777,
				},
			},
			expTestLog: testDirIntro + "TestName\n" +
				testDirIntro + "\t: k1\n" +
				testDirIntro + "\t:  perms: 0o00000007777 != 0o00000000777\n" +
				testDirIntro + "\t: extras: 0o00000007000\n" +
				testDirIntro + "\t: mode bits are not all permissions\n",
			expFailed: true,
			expFatal:  true,
		},
		{
			ID: testhelper.MkID("content missing"),
			dirMap: testhelper.TestDataDirMap{
				"k1": {
					Filename:   "file1",
					Exists:     true,
					HasContent: true,
				},
			},
			expTestLog: testDirIntro + "TestName\n" +
				testDirIntro + "\t: k1\n" +
				testDirIntro + "\t: no content provided\n",
			expFailed: true,
			expFatal:  true,
		},
		{
			ID: testhelper.MkID("content present but HasContent == false"),
			dirMap: testhelper.TestDataDirMap{
				"k1": {
					Filename:   "file1",
					Exists:     true,
					HasContent: false,
					Content:    "some content",
				},
			},
			expTestLog: testDirIntro + "TestName\n" +
				testDirIntro + "\t: k1\n" +
				testDirIntro +
				"\t: content provided but HasContent is not set\n",
			expFailed: true,
			expFatal:  true,
		},
		{
			ID: testhelper.MkID("content given for a non-existent file"),
			dirMap: testhelper.TestDataDirMap{
				"k1": {
					Filename:   "file1",
					Exists:     false,
					HasContent: true,
					Content:    "some content",
				},
			},
			expTestLog: testDirIntro + "TestName\n" +
				testDirIntro + "\t: k1\n" +
				testDirIntro +
				"\t: content has been given for a non-existent file\n",
			expFailed: true,
			expFatal:  true,
		},
		{
			ID: testhelper.MkID("content given for a directory"),
			dirMap: testhelper.TestDataDirMap{
				"k1": {
					Filename:   "dir",
					IsDir:      true,
					Exists:     true,
					HasContent: true,
					Content:    "some content",
				},
			},
			expTestLog: testDirIntro + "TestName\n" +
				testDirIntro + "\t: k1\n" +
				testDirIntro +
				"\t: content has been given for a directory\n",
			expFailed: true,
			expFatal:  true,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}
		mt.SetName("TestName")

		t.Run(tc.Name, func(t *testing.T) {
			dm, cleanup := tc.dirMap.MakeDir(mt)

			testhelper.DiffBool(t,
				tc.IDStr(), "non-nil dir map",
				dm != nil, tc.expNonNilDirMap)

			testhelper.DiffBool(t,
				tc.IDStr(), "non-nil cleanup func",
				cleanup != nil, tc.expNonNilCleanup)

			if cleanup != nil {
				defer cleanup()
			}

			testLog, testFailed, testFatal := mt.GetMockAll()

			testhelper.DiffStringMultiLine(t, tc.IDStr(), "test log",
				testLog, tc.expTestLog)
			testhelper.DiffBool(t, tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			testhelper.DiffBool(t, tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)

			mt.ResetMock()
		})
	}

	_, err := os.Lstat(tdName)

	if !errors.Is(err, fs.ErrNotExist) {
		t.Logf("temp directory %q", tdName)
		t.Error("still exists after the tests have completed")
	}
}
