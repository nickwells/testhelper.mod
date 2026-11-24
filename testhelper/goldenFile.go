package testhelper

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const (
	pBits    = 0o644
	dirPBits = 0o755
)

const (
	badResultsSuffix   = ".badResults"
	originalFileSuffix = ".orig"
)

const (
	dfltUpdFlagPfx            = "upd-golden-files-"
	dfltKeepBadResultsFlagPfx = "keep-bad-results-"
)

const (
	gfcUpdateFlagMissing = "the flag to update the golden-files" +
		" has not been added to the go test parameters:"
	gfcUpdateFlagHowto = "You should call the" +
		" AddUpdateFlag() method (typically in an init() function)"

	gfcKeepBadResultsFlagMissing = "the flag to keep bad results" +
		" has not been added to the go test parameters:"
	gfcKeepBadResultsFlagHowto = "You should call the" +
		" AddKeepBadResultsFlag() method (typically in an init() function)"

	gfcKeepBadResultsMessage = "to keep the results for later investigation"
)

// GoldenFileCfg holds common configuration details for a collection of
// golden-files. It helps with consistent naming of golden-files without
// having to repeat common parts throughout the code.
//
// A golden-file is a file that holds expected output (typically lengthy)
// that can be compared as part of a test. It avoids the need to have a long
// string in the body of a test.
//
// ID is the name of the collection of golden-files. It must be set to a
// non-empty value. It will be used as the default subdirectory in which to
// store the golden-files if DirNames is empty. It will also be used to set
// the default UpdFlagName and KeepBadResultsFlagName if either of them is
// not set.
//
// DirNames is a slice of strings holding the parts of the directory path to
// the file. These are joined with the filename to make a pathname. The
// pathname is relative to the "testdata" subdirectory of the directory whose
// files are being tested and to a subdirectory of that called
// "GoldenFiles". Note that "testdata" is the special directory, ignored by
// the go tool, intended for storing test data. You only need to set this
// value explicitly if you want to have sub-directories or a name other than
// the ID.
//
// If you are testing a package in a directory called:
//
//	"/abc/mypackage"
//
// and you have a DirNames containing just one entry:
//
//	"featureX"
//
// then a test with gfName:
//
//	"test1"
//
// will have its golden-file contents stored in:
//
//	"abc/mypackage/testdata/GoldenFiles/featureX/test1"
//
// UpdFlagName is the name of a flag that will set a bool used to decide
// whether or not to update the golden-file. If this is not set, a flag name
// will be generated when the AddUpdateFlag method is called; the flag will
// be generated from a common prefix and the ID field. You only need to set
// this value explicitly if you want to override the default flag name.
//
// KeepBadResultsFlagName is the name of an optional flag that will set a
// bool used to control whether or not to keep bad results in a separate
// file. If this is not set, a flag name will be generated from a common
// prefix and the ID field. If you want to use this flag then you must also
// call the AddKeepBadResultsFlag method (typically in an init()
// function). You only need to set this value explicitly if you want to
// override the default flag name.
type GoldenFileCfg struct {
	ID       string
	DirNames []string

	UpdFlagName  string
	updFlag      bool
	updFlagAdded bool

	KeepBadResultsFlagName  string
	keepBadResultsFlag      bool
	keepBadResultsFlagAdded bool
}

// AddUpdateFlag adds a new flag to the standard flag package. This method
// must be called (from an init function). The flag is used to control
// whether or not to update the golden-files with the new values rather than
// reporting differences as test errors. If there is already a golden-file
// present then this will be preserved in a file with the same name as the
// golden-file but with ".orig" as an additional suffix. This can then be set
// on the command line when testing and looked up by the GoldenFileCfg.Check
// method. The Check method will report the flag name to use.
func (gfc *GoldenFileCfg) AddUpdateFlag() {
	if gfc.updFlagAdded {
		return
	}

	gfGlob := gfc.PathName("*")
	if gfc.UpdFlagName == "" {
		if gfc.ID == "" {
			panic(errors.New(
				"bad GoldenFileCfg:" +
					" AddUpdateFlag has been called for files in " + gfGlob +
					" but the GoldenFileCfg has no flag name set" +
					" and the ID is blank"))
		}

		gfc.UpdFlagName = dfltUpdFlagPfx + gfc.ID
	}

	flag.BoolVar(&gfc.updFlag, gfc.UpdFlagName, false,
		"set this flag to update the golden-files in "+gfGlob)

	gfc.updFlagAdded = true
}

// AddKeepBadResultsFlag adds a new flag to the standard flag package. The
// flag is used to control whether or not to keep the bad results in a
// file. The name of the file will be the name of the golden-file with
// ".badResults" as an additional suffix. These files can then be compared
// with the golden-files to see what changes have been made. This can then
// be set on the command line when testing and looked up by the
// GoldenFileCfg.Check method. The Check method will report the flag name to
// use if any is available.
func (gfc *GoldenFileCfg) AddKeepBadResultsFlag() {
	if gfc.keepBadResultsFlagAdded {
		return
	}

	gfGlob := gfc.PathName("*")
	if gfc.KeepBadResultsFlagName == "" {
		if gfc.ID == "" {
			panic(errors.New(
				"bad GoldenFileCfg:" +
					" AddKeepBadResultsFlag has been called for files in " +
					gfGlob +
					" but the GoldenFileCfg has no flag name set" +
					" and the ID is blank"))
		}

		gfc.KeepBadResultsFlagName = dfltKeepBadResultsFlagPfx + gfc.ID
	}

	flag.BoolVar(&gfc.keepBadResultsFlag, gfc.KeepBadResultsFlagName, false,
		"set this flag to keep bad results in "+gfGlob)

	gfc.keepBadResultsFlagAdded = true
}

// validateFlags checks that each flag have been properly set, so
// that the files can be updated as necessary. Any problems detected will
// result in a panic being raised. Any problems discovered should be fixed.
func (gfc *GoldenFileCfg) validateFlags() {
	if !gfc.updFlagAdded {
		panic(fmt.Errorf(
			gfcUpdateFlagMissing+" %q. "+gfcUpdateFlagHowto,
			gfc.UpdFlagName))
	}

	if gfc.KeepBadResultsFlagName != "" && !gfc.keepBadResultsFlagAdded {
		panic(fmt.Errorf(
			gfcKeepBadResultsFlagMissing+" %q. "+gfcKeepBadResultsFlagHowto,
			gfc.KeepBadResultsFlagName))
	}
}

// Check compares the value given with the contents of the golden-file and
// returns true if it does, false otherwise. It will report any errors it
// finds including any problems reading from or writing to the golden-file
// itself.
//
// The golden-file name is passed as the gfName parameter, before the value
// to be checked. This is just the last component of the pathname and will be
// assembled into the final pathname as described by
// [GoldenFileCfg.PathName]. A suggested value for the golden-file name is
// the name of the test as given by the t.Name() function or, for
// table-driven tests, a name from the individual test. Note that the file
// names must be unique within the namespace of the GoldenFileCfg otherwise
// the files will be overwritten by subsequent tests.
//
// If the AddUpdateFlag method has not been called (typically in an init()
// function) then this will panic.
//
// You can update the contents of the golden-file through a command-line
// parameter to the 'go test' command and then pass that to this function as follows:
//
//	gfc := testhelper.GoldenFileCfg{ID: "feature"}
//
//	func init() {
//	    gfc.AddUpdateFlag()
//	}
//	...
//	gfc.Check(t, "my value test", t.Name(), val)
//
// Then to update the golden-files you would invoke the 'go test' command as
// follows:
//
//	go test -upd-golden-files-feature
//
// Similarly with the KeepBadResultsFlag.
//
// Give the -v argument to 'go test' to see what is being updated.
func (gfc GoldenFileCfg) Check(t TI, id, gfName string, val []byte) bool {
	t.Helper()

	gfc.validateFlags()

	return gfc.checkFile(t, id, gfc.PathName(gfName), val)
}

// PathName will return the name of a golden-file. It applies the directory
// names to the supplied string to give a well-formed name using the
// appropriate filepath separators for the operating system. A suggested name
// to pass to this method might be the name of the current test as given by
// the Name() method on testing.T. If no directory names have been given the
// ID field will be used; if that is set to the empty string, a panic will be
// generated.
//
// Note that any supplied name is "cleaned" by removing any part prior to an
// embedded filepath.Separator.
func (gfc GoldenFileCfg) PathName(name string) string {
	fName := filepath.Base(name)

	dirNames := gfc.DirNames
	if len(dirNames) == 0 {
		if gfc.ID == "" {
			panic(errors.New(
				"bad GoldenFileCfg:" +
					" no directory names (DirNames) have been given" +
					" and the ID is blank"))
		}

		dirNames = append(dirNames, gfc.ID)
	}

	mustStart := filepath.Join("testdata", "GoldenFiles")
	pathParts := make([]string, 0,
		len(gfc.DirNames)+
			1+ // for the testdata/GoldenFiles subdirectory
			1) // for the filename at the end
	pathParts = append(pathParts, mustStart)
	pathParts = append(pathParts, dirNames...)
	pathParts = append(pathParts, fName)

	gfPath := filepath.Join(pathParts...)

	if !strings.HasPrefix(gfPath, mustStart) {
		panic(fmt.Errorf(
			"bad GoldenFileCfg: bad DirNames: %q must start with %q",
			gfPath, mustStart))
	}

	return gfPath
}

// checkFile confirms that the value given matches the contents of the golden
// file and returns true if it does, false otherwise. It will report any
// errors it finds including any problems reading from or writing to the
// golden-file itself. If the updGF flag is set to true then the golden-file
// will be updated with the supplied value.
func (gfc GoldenFileCfg) checkFile(t TI, id, gfPath string, actVal []byte,
) bool {
	t.Helper()

	expVal, ok := gfc.getExpVal(t, id, gfPath, actVal)
	if !ok {
		t.Log("\t: ---")
		t.Log("\t: to update the golden-file")
		gfc.logFlag(t, gfc.UpdFlagName)
		t.Error("\t: actual\n" + string(actVal))

		return false
	}

	if utf8.Valid(actVal) && utf8.Valid(expVal) {
		if !DiffString(t, id, "value", string(actVal), string(expVal)) {
			return true
		}
	} else {
		if !DiffSlice(t, id, "byte", actVal, expVal) {
			return true
		}
	}

	t.Log("\t: ---")
	t.Logf("\t: the value differs from the contents of the golden-file: %q",
		gfPath)
	t.Log("\t: to update the golden-file")
	gfc.logFlag(t, gfc.UpdFlagName)

	gfc.keepBadResults(t, id, gfPath, actVal)

	return false
}

// getExpVal reads the contents of the golden-file. If the updGF flag is set
// then it will write the contents of the file before reading it. It returns
// the contents and true if all went well, nil and false otherwise. It will
// report any errors it finds including any problems reading from or writing
// to the golden-file itself.
func (gfc GoldenFileCfg) getExpVal(t TI, id, gfPath string, val []byte,
) ([]byte, bool) {
	t.Helper()

	if gfc.updFlag {
		if !gfc.updateFile(t, id, gfPath, val) {
			return nil, false
		}

		return val, true
	}

	expVal, err := os.ReadFile(gfPath) //nolint:gosec
	if err != nil {
		t.Log(id)
		t.Logf("\t: couldn't read the expected value from the golden-file %q",
			gfPath)
		t.Errorf("\t: error: %s", err)

		return nil, false
	}

	return expVal, true
}

// updateFile will attempt to update the golden-file with the new
// content and return true if it succeeds or false otherwise. If there is an
// existing golden-file it will try to preverve the contents so that they can
// be compared with the new file. It reports its progress; if the file hasn't
// changed it does nothing.
func (gfc GoldenFileCfg) updateFile(t TI, id, gfPath string, val []byte) bool {
	t.Helper()

	if gfc.contentsMatch(t, id, gfPath, val) {
		return true
	}

	return gfc.writeFile(t, id, gfPath, "golden-file", val)
}

// contentsMatch tries to read the content of the golden-file. If it can
// read the content and it matches the supplied value this will return true,
// otherwise false.
//
// If the file contents differ from the new value it will preserve the
// original contents for later comparison. It will write any problems
// encountered while preserving the contents to the test log.
func (gfc GoldenFileCfg) contentsMatch(t TI, id, gfPath string, val []byte,
) bool {
	t.Helper()

	origVal, err := os.ReadFile(gfPath) //nolint:gosec
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false // no original contents to be saved
		}

		t.Log(id)
		t.Log("\t: couldn't save the original contents")
		t.Logf("\t: couldn't read the golden-file: %q", gfPath)
		t.Errorf("\t: error: %s", err)

		return false
	}

	if bytes.Equal(val, origVal) {
		return true
	}

	origFileName := gfPath + originalFileSuffix
	gfc.writeFile(t, id, origFileName, "original contents file", origVal)

	return false
}

// keepBadResults will attempt to write the bad results to a new file if the
// keepBadResultsFlag is set. Otherwise, if there is a non-blank
// keepBadResultsFlag, it will add a message to the test log showing how to
// keep the bad results.
func (gfc GoldenFileCfg) keepBadResults(t TI, id, gfPath string, val []byte) {
	t.Helper()

	if gfc.keepBadResultsFlag {
		fName := gfPath + badResultsSuffix
		gfc.writeFile(t, id, fName, "bad results file", val)

		return
	}

	if gfc.KeepBadResultsFlagName != "" {
		t.Log("\t: ---")
		t.Log("\t: " + gfcKeepBadResultsMessage)
		gfc.logFlag(t, gfc.KeepBadResultsFlagName)
	}
}

// logFlag reports the flag name and how to use it
func (gfc GoldenFileCfg) logFlag(t TI, flagName string) {
	t.Helper()

	t.Errorf("\t\t: pass %q to 'go test'\n", "-"+flagName)
}

// writeFile will write the values into the file. If the parent directories
// do not exist then it will create them and try again.
func (gfc GoldenFileCfg) writeFile(t TI, id, fName, desc string, val []byte,
) bool {
	t.Helper()

	fName = filepath.Clean(fName)

	if !filepath.IsLocal(fName) {
		t.Log(id)
		t.Logf("\t: bad %s name: %q", desc, fName)
		t.Log("\t: it is not local to the test directory")
		t.Errorf("\t: the %s has not been written", desc)

		return false
	}

	err := os.WriteFile(fName, val, pBits) //nolint:gosec // G703
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return gfc.mkdirAndRewrite(t, id, fName, desc, val)
		}

		t.Log(id)
		t.Logf("\t: couldn't write the %s: %q", desc, fName)
		t.Errorf("\t: error: %s", err)

		return false
	}

	return true
}

// mkdirAndRewrite tries to make the missing directory and then write the
// file. It returns true if the file was successfully written, false
// otherwise.
func (gfc GoldenFileCfg) mkdirAndRewrite(t TI,
	id, fName, desc string,
	val []byte,
) bool {
	t.Helper()

	if !gfc.makeGoldenFileDir(t, id, fName, desc) {
		return false
	}

	err := os.WriteFile(fName, val, pBits) //nolint:gosec // G703
	if err != nil {
		t.Log(id)
		t.Logf("\t: couldn't write the %s file: %q", desc, fName)
		t.Errorf("\t: error: %s", err)

		return false
	}

	return true
}

// makeGoldenFileDir makes the GoldenFile directory and returns true if the
// directory was successfully created, false otherwise.
func (gfc GoldenFileCfg) makeGoldenFileDir(t TI, id, fName, desc string) bool {
	t.Helper()

	dir := filepath.Dir(fName)
	if dir == "." {
		t.Log(id)
		t.Log("\t: the file is in the current directory")
		t.Errorf("\t: couldn't write the %s file: %q", desc, fName)

		return false
	}

	err := os.MkdirAll(dir, dirPBits)
	if err != nil {
		t.Log(id)
		t.Logf("\t: couldn't make the directory, %q for the %s file", dir, desc)
		t.Logf("\t: couldn't write the %s file: %q", desc, fName)
		t.Errorf("\t: error: %s", err)

		return false
	}

	return true
}
