package testhelper_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

// ExampleTestDataDirMap_MakeDir demonstrates how to use the DirMap and use
// it to construct a test data directory.
//
// For the exaple we use a testhelper.MockT and set the name explicitly; in
// production code just pass the *testing.T value from the Test... function
// which will have the Name populated automatically.
//
// Also you might want to construct the template DirMap in a separate
// function so that it can be used in several Test functions.
func ExampleTestDataDirMap_MakeDir() {
	t := &testhelper.MockT{}  // just for the example.
	t.SetName("TestSomeFunc") // just for the example

	const (
		rwFile      = "file1"
		rFile       = "file2"
		dir         = "directory"
		fileInDir   = "fileInDir"
		missingFile = "missing"
	)

	tmplDM := testhelper.TestDataDirMap{
		rwFile: {
			Filename:   "file1",
			Exists:     true,
			HasContent: true,
			Content:    "the contents of file1",
			Perms:      0o600,
		},
		rFile: {
			Filename:   "file2",
			Exists:     true,
			HasContent: true,
			Content:    "the contents of file2",
			Perms:      0o400,
		},
		dir: {
			Filename: "somedir",
			IsDir:    true,
			Exists:   true,
			Perms:    0o700,
		},
		fileInDir: {
			Filename: filepath.Join("somedir", "file"),
			Exists:   true,
			Perms:    0o600,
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
		fmt.Println("there was some problem with the template DirMap")

		return
	}

	fmt.Println("filename for fileInDir:", dm[fileInDir].Filename)

	files, err := os.ReadDir(filepath.Join("testdata", "tmpDir.TestSomeFunc"))
	if err != nil {
		fmt.Println("couldn't read the tmpDir", err)
	}

	for _, file := range files {
		fmt.Println(file.Name())
	}

	// Output:
	// filename for fileInDir: testdata/tmpDir.TestSomeFunc/somedir/file
	// file1
	// file2
	// somedir
}
