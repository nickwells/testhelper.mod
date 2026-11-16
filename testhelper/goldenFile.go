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
	gfcUpdateFlagMissing = "the flag to update the golden files" +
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
// golden files. It helps with consistent naming of golden files without
// having to repeat common parts throughout the code.
//
// A golden file is a file that holds expected output (typically lengthy)
// that can be compared as part of a test. It avoids the need to have a long
// string in the body of a test.
//
// DirNames is a slice of strings holding the parts of the directory path to
// the file. These are joined with the filename to make a pathname. The
// pathname is relative to the "testdata" subdirectory of the directory
// whose files are being tested and to a subdirectory of that called
// "GoldenFiles". Note that "testdata" is the special directory, ignored by
// the go tool, intended for storing test data.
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
// will have its golden file contents stored in:
//
//	"abc/mypackage/testdata/GoldenFiles/featureX/test1"
//
// Pfx is an optional prefix - leave it as an empty string to exclude it. If
// it is non-empty it will be prefixed to the filename separated by a
// period.
//
// Sfx is an optional suffix - leave it as an empty string to exclude it. If
// it is non-empty it will be suffixed to the filename separated by a
// period.
//
// UpdFlagName is the name of a flag that will set a bool used to decide
// whether or not to update the golden file. This must be set and the
// AddUpdateFlag method called (typically in an init() function).
//
// KeepBadResultsFlagName is the name of an optional flag that will set a
// bool used to control whether or not to keep bad results in a separate
// file. If it is not set then it is ignored. If you have set this then you
// must also call the AddKeepBadResultsFlag method (typically in an init()
// function).
type GoldenFileCfg struct {
	DirNames []string
	Pfx      string
	Sfx      string

	UpdFlagName  string
	updFlag      bool
	updFlagAdded bool

	KeepBadResultsFlagName  string
	keepBadResultsFlag      bool
	keepBadResultsFlagAdded bool
}

// AddUpdateFlag adds a new flag to the standard flag package. The flag is
// used to control whether or not to update the Golden files with the new
// values rather than reporting differences as test errors. If there is
// already a Golden file present then this will be preserved in a file with
// the same name as the Golden file but with ".orig" as an additional
// suffix. This can then be set on the command line when testing and looked
// up by the GoldenFileCfg.Check method. The Check method will report the
// flag name to use.
func (gfc *GoldenFileCfg) AddUpdateFlag() {
	if gfc.updFlagAdded {
		return
	}

	gfGlob := gfc.PathName("*")
	if gfc.UpdFlagName == "" {
		panic(errors.New(
			"AddUpdateFlag has been called for files in " + gfGlob +
				" but the GoldenFileCfg has no flag name set"))
	}

	flag.BoolVar(&gfc.updFlag, gfc.UpdFlagName, false,
		"set this flag to update the golden files in "+gfGlob)

	gfc.updFlagAdded = true
}

// AddKeepBadResultsFlag adds a new flag to the standard flag package. The
// flag is used to control whether or not to keep the bad results in a
// file. The name of the file will be the name of the Golden file with
// ".badResults" as an additional suffix. These files can then be compared
// with the Golden files to see what changes have been made. This can then
// be set on the command line when testing and looked up by the
// GoldenFileCfg.Check method. The Check method will report the flag name to
// use if any is available.
func (gfc *GoldenFileCfg) AddKeepBadResultsFlag() {
	if gfc.keepBadResultsFlagAdded {
		return
	}

	gfGlob := gfc.PathName("*")
	if gfc.KeepBadResultsFlagName == "" {
		panic(errors.New(
			"AddKeepBadResultsFlag has been called for files in " + gfGlob +
				" but the GoldenFileCfg has no flag name set"))
	}

	flag.BoolVar(&gfc.keepBadResultsFlag, gfc.KeepBadResultsFlagName, false,
		"set this flag to keep bad results in "+gfGlob)

	gfc.keepBadResultsFlagAdded = true
}

// validateFlags checks that each flag have been properly set, so
// that the files can be updated as necessary. Any problems detected will
// result in a panic being raised. Any problems discovered should be fixed.
func (gfc *GoldenFileCfg) validateFlags() {
	if gfc.UpdFlagName == "" {
		panic("the name of the flag to update the golden files" +
			" has not been given")
	}

	if !gfc.updFlagAdded {
		panic(fmt.Sprintf(
			gfcUpdateFlagMissing+" %q. "+gfcUpdateFlagHowto,
			gfc.UpdFlagName))
	}

	if gfc.KeepBadResultsFlagName != "" && !gfc.keepBadResultsFlagAdded {
		panic(fmt.Sprintf(
			gfcKeepBadResultsFlagMissing+" %q. "+gfcKeepBadResultsFlagHowto,
			gfc.KeepBadResultsFlagName))
	}
}

// Check confirms that the value given matches the contents of the golden
// file and returns true if it does, false otherwise. It will report any
// errors it finds including any problems reading from or writing to the
// golden file itself.
//
// The golden file name (less any prefixes or suffixes) is passed as the
// gfName parameter, before the value to be checked. This is just the last
// component of the pathname and will be assembled into the final pathname as
// described by [GoldenFileCfg.PathName]. A suggested value for the
// golden-file name is the name of the test as given by the t.Name() function
// or, for table-driven tests, a name from the individual test.
//
// If UpdFlagName is not empty and the AddUpdateFlag method has been called
// (typically in an init() function) then the corresponding flag value will
// be looked up and if the flag is set to true the golden file will be
// updated with the supplied value.  If UpdFlagName is not empty and the
// AddUpdateFlag method has not been called, a panic will be raised.
//
// You can set this value through a command-line parameter to the test and
// then pass that to this function as follows:
//
//	gfc := testhelper.GoldenFileCfg{
//	    DirNames:    []string{"feature"},
//	    Pfx:         "values",
//	    Sfx:         "txt",
//	    UpdFlagName: "upd-files-feature",
//	}
//
//	func init() {
//	    gfc.AddUpdateFlag()
//	}
//	...
//	gfc.Check(t, "my value test", t.Name(), val)
//
// Then to update the golden files you would invoke the test command as follows:
//
//	go test -upd-files-feature
//
// Similarly with the KeepBadResultsFlag.
//
// Give the -v argument to go test to see what is being updated.
func (gfc GoldenFileCfg) Check(t TI, id, gfName string, val []byte) bool {
	t.Helper()

	gfc.validateFlags()

	return gfc.checkFile(t, id, gfc.PathName(gfName), val)
}

// PathName will return the name of a golden file. It applies the directory
// names and any prefix or suffix to the supplied string to give a well-formed
// name using the appropriate filepath separators for the operating system. A
// suggested name to pass to this method might be the name of the current
// test as given by the Name() method on testing.T.
//
// Note that any supplied name is "cleaned" by removing any part prior to an
// embedded filepath.Separator.
func (gfc GoldenFileCfg) PathName(name string) string {
	fNameParts := make([]string, 0)

	if gfc.Pfx != "" {
		fNameParts = append(fNameParts, gfc.Pfx)
	}

	fNameParts = append(fNameParts, filepath.Base(name))

	if gfc.Sfx != "" {
		fNameParts = append(fNameParts, gfc.Sfx)
	}

	fName := strings.Join(fNameParts, ".")

	const (
		testdata = "testdata"
		gf       = "GoldenFiles"
	)

	pathParts := make([]string, 0,
		len(gfc.DirNames)+
			1+ // for testdata at the start
			1+ // for the GoldenFiles subdirectory
			1) // for the filename at the end
	pathParts = append(pathParts, testdata)
	pathParts = append(pathParts, gf)
	pathParts = append(pathParts, gfc.DirNames...)
	pathParts = append(pathParts, fName)

	mustStart := filepath.Join(testdata, gf)

	gfPath := filepath.Join(pathParts...)

	if !strings.HasPrefix(gfPath, mustStart) {
		panic(fmt.Errorf("bad DirNames: %q must start with %q",
			gfPath, mustStart))
	}

	return gfPath
}

// checkFile confirms that the value given matches the contents of the golden
// file and returns true if it does, false otherwise. It will report any
// errors it finds including any problems reading from or writing to the
// golden file itself. If the updGF flag is set to true then the golden file
// will be updated with the supplied value.
func (gfc GoldenFileCfg) checkFile(t TI, id, gfPath string, val []byte) bool {
	t.Helper()

	expVal, ok := gfc.getExpVal(t, id, gfPath, val)
	if !ok {
		t.Log("\t: ---")
		t.Log("\t: to update the golden file")
		gfc.logFlag(t, gfc.UpdFlagName)
		t.Error("\t: actual\n" + string(val))

		return false
	}

	if !DiffStringMultiLine(t, id, "value", string(val), string(expVal)) {
		return true
	}

	t.Log("\t: ---")
	t.Logf("\t: the value differs from the contents of the golden file: %q",
		gfPath)
	t.Log("\t: to update the golden file")
	gfc.logFlag(t, gfc.UpdFlagName)

	gfc.keepBadResults(t, id, gfPath, val)

	return false
}

// getExpVal reads the contents of the golden file. If the updGF flag is set
// then it will write the contents of the file before reading it. It returns
// the contents and true if all went well, nil and false otherwise. It will
// report any errors it finds including any problems reading from or writing
// to the golden file itself.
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
		t.Logf("\t: couldn't read the expected value from the golden file %q",
			gfPath)
		t.Errorf("\t: error: %s", err)

		return nil, false
	}

	return expVal, true
}

// updateFile will attempt to update the golden file with the new
// content and return true if it succeeds or false otherwise. If there is an
// existing golden file it will try to preverve the contents so that they can
// be compared with the new file. It reports its progress; if the file hasn't
// changed it does nothing.
func (gfc GoldenFileCfg) updateFile(t TI, id, gfPath string, val []byte) bool {
	t.Helper()

	if gfc.contentsMatch(t, id, gfPath, val) {
		return true
	}

	return gfc.writeFile(t, id, gfPath, "golden", val)
}

// contentsMatch tries to read the content of the golden file. If it can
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
		t.Logf("\t: couldn't read the golden file: %q", gfPath)
		t.Errorf("\t: error: %s", err)

		return false
	}

	if bytes.Equal(val, origVal) {
		return true
	}

	origFileName := gfPath + originalFileSuffix
	gfc.writeFile(t, id, origFileName, "original contents", origVal)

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
		gfc.writeFile(t, id, fName, "bad results", val)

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
		t.Logf("\t: bad %s filename: %q", desc, fName)
		t.Log("\t: it is not local to the test directory")
		t.Errorf("\t: the %s file has not been written", desc)

		return false
	}

	err := os.WriteFile(fName, val, pBits) //nolint:gosec // G703
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return gfc.mkdirAndRewrite(t, id, fName, desc, val)
		}

		t.Log(id)
		t.Logf("\t: couldn't write the %s file: %q", desc, fName)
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
