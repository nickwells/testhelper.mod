package testhelper_test

import (
	"fmt"

	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

// This is the golden-file configuration to be used in the example
// below. Note that the golden-file directory will be called "Echo" and the
// update-golden-files and keep-bad-results flags will have the default
// values ending with "Echo". To override these defaults you may set
// DirNames, UpdFlagName and KeepBadResultsFlagName explicitly.
var exampleGfc = testhelper.GoldenFileCfg{ID: "Echo"}

// You must, at least, add the update flag, otherwise GoldenFileCfg.Check
// will panic.
func init() {
	exampleGfc.AddUpdateFlag()         // mandatory
	exampleGfc.AddKeepBadResultsFlag() // optional
}

// Echo is a function to be tested. It just returns the value it was passed.
func Echo(extras string) string {
	return extras
}

// ExampleGoldenFileCfg demonstrates a possible usage of the GoldenFile
// feature of testhelper. It uses the golden file configuration specified
// above to test a function Echo, given above. None of the golden files have
// been generated so it shows the test failure message you can expect in this
// case. The actual values received by the Check function are reported and
// should be checked by hand. If you are happy with the value then you can
// rerun the test with the update flag set (the name of the flag is reported
// in the test failure method). This will fill in the golden files and the
// test will pass. Subsequently, if it is unchanged, the value will match the
// golden-file and the test will pass.
func ExampleGoldenFileCfg() {
	// The MockT testing helper class simulates the testing.T value. When you
	// use this in your test code, just pass the testing.T value supplied to
	// the Test... function.
	t := &testhelper.MockT{} // just for the example.
	t.SetName("TestEcho")    // just for the example

	// -------------------

	testcases := []struct {
		testhelper.ID
		echoVal string
	}{
		{
			ID:      testhelper.MkID("test1"),
			echoVal: "test1",
		},
		{
			ID:      testhelper.MkID("test2"),
			echoVal: "test2",
		},
	}

	for _, tc := range testcases {
		val := Echo(tc.echoVal)

		// Check uses the testcase Name (from the embedded testhelper.ID)
		// as the golden-file name
		exampleGfc.Check(t, tc.IDStr(), tc.Name, []byte(val))
	}

	// -------------------

	testOutput, _, _ := t.GetMockAll()

	fmt.Println(testOutput)

	// Output:
	// goldenFile_example_test.go:99: test: goldenFile_example_test.go:52: test1
	//     goldenFile_example_test.go:99: 	: couldn't read the expected value from the golden-file "testdata/GoldenFiles/Echo/test1"
	//     goldenFile_example_test.go:99: 	: error: open testdata/GoldenFiles/Echo/test1: no such file or directory
	//     goldenFile_example_test.go:99: 	: ---
	//     goldenFile_example_test.go:99: 	: to update the golden-file
	//     goldenFile_example_test.go:99: 		: pass "-upd-golden-files-Echo" to 'go test'
	//     goldenFile_example_test.go:99: 	: actual
	//     test1
	//     goldenFile_example_test.go:99: test: goldenFile_example_test.go:56: test2
	//     goldenFile_example_test.go:99: 	: couldn't read the expected value from the golden-file "testdata/GoldenFiles/Echo/test2"
	//     goldenFile_example_test.go:99: 	: error: open testdata/GoldenFiles/Echo/test2: no such file or directory
	//     goldenFile_example_test.go:99: 	: ---
	//     goldenFile_example_test.go:99: 	: to update the golden-file
	//     goldenFile_example_test.go:99: 		: pass "-upd-golden-files-Echo" to 'go test'
	//     goldenFile_example_test.go:99: 	: actual
	//     test2
}
