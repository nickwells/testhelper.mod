package testhelper_test

import (
	"fmt"
	"testing"

	"github.com/nickwells/testhelper.mod/v2/testhelper"
)

// HasStringer is a type having a String method (for testing DiffStringer)
type HasStringer struct {
	i int
	s string
}

// String returns a string-form of the struct
func (hs HasStringer) String() string {
	return fmt.Sprintf("%s: %d", hs.s, hs.i)
}

// IntHasStringer is an int type with a String method (for testing DiffInt)
type IntHasStringer int

// String returns a name for the int values
func (ihs IntHasStringer) String() string {
	switch ihs {
	case 0:
		return "zero"
	case 1:
		return "one"
	case 2:
		return "two"
	}

	return fmt.Sprintf("unknown:%d", ihs)
}

const diffIntro = "    diffVal_test.go:99: "

func TestDiffInt(t *testing.T) {
	testCases := []struct {
		testhelper.ID
		act, exp   int
		expDiff    bool
		expTestLog string
		expFailed  bool
		expFatal   bool
	}{
		{
			ID:  testhelper.MkID("ints match"),
			act: 0,
			exp: 0,
		},
		{
			ID:      testhelper.MkID("ints differ"),
			act:     0,
			exp:     1,
			expDiff: true,
			expTestLog: diffIntro + "id\n" +
				diffIntro + "\t: expected val: 1\n" +
				diffIntro + "\t:   actual val: 0\n" +
				diffIntro + "\t:         diff: 1\n" +
				diffIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			diff := testhelper.DiffInt(mt, "id", "val", tc.act, tc.exp)
			testhelper.DiffBool(t, tc.IDStr(), "diff", diff, tc.expDiff)

			testLog, testFailed, testFatal := mt.GetMockAll()

			testhelper.DiffMultiLineString(t, tc.IDStr(), "test log",
				testLog, tc.expTestLog)
			testhelper.DiffBool(t, tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			testhelper.DiffBool(t, tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)

			mt.ResetMock()
		})
	}
}

func TestDiffIntWithStringer(t *testing.T) {
	testCases := []struct {
		testhelper.ID
		act, exp   IntHasStringer
		expDiff    bool
		expTestLog string
		expFailed  bool
		expFatal   bool
	}{
		{
			ID:  testhelper.MkID("ints match"),
			act: 0,
			exp: 0,
		},
		{
			ID:      testhelper.MkID("ints differ"),
			act:     0,
			exp:     1,
			expDiff: true,
			expTestLog: diffIntro + "id\n" +
				diffIntro + "\t: expected val: 1 (\"one\")\n" +
				diffIntro + "\t:   actual val: 0 (\"zero\")\n" +
				diffIntro + "\t:         diff: 1\n" +
				diffIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			diff := testhelper.DiffInt(mt, "id", "val", tc.act, tc.exp)
			testhelper.DiffBool(t, tc.IDStr(), "diff", diff, tc.expDiff)

			testLog, testFailed, testFatal := mt.GetMockAll()

			testhelper.DiffMultiLineString(t, tc.IDStr(), "test log",
				testLog, tc.expTestLog)
			testhelper.DiffBool(t, tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			testhelper.DiffBool(t, tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)

			mt.ResetMock()
		})
	}
}

func TestDiffFloat(t *testing.T) {
	testCases := []struct {
		testhelper.ID
		act, exp   float64
		epsilon    float64
		expDiff    bool
		expTestLog string
		expFailed  bool
		expFatal   bool
	}{
		{
			ID:      testhelper.MkID("floats match"),
			act:     0.0,
			exp:     0.0,
			epsilon: 0.001,
		},
		{
			ID:      testhelper.MkID("floats differ"),
			act:     0.01,
			exp:     0.0001,
			epsilon: 0.001,
			expDiff: true,
			expTestLog: diffIntro + "id\n" +
				diffIntro + "\t: expected val: 0.0001\n" +
				diffIntro + "\t:   actual val: 0.01\n" +
				diffIntro + "\t:         diff: 0.0099\n" +
				diffIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			diff := testhelper.DiffFloat(mt, "id", "val",
				tc.act, tc.exp, tc.epsilon)

			testhelper.DiffBool(t, tc.IDStr(), "diff", diff, tc.expDiff)

			testLog, testFailed, testFatal := mt.GetMockAll()

			testhelper.DiffMultiLineString(t, tc.IDStr(), "test log",
				testLog, tc.expTestLog)
			testhelper.DiffBool(t, tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			testhelper.DiffBool(t, tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)

			mt.ResetMock()
		})
	}
}

func TestDiffString(t *testing.T) {
	testCases := []struct {
		testhelper.ID
		act, exp   string
		expDiff    bool
		expTestLog string
		expFailed  bool
		expFatal   bool
	}{
		{
			ID:  testhelper.MkID("strings match"),
			act: "hello",
			exp: "hello",
		},
		{
			ID:      testhelper.MkID("strings differ"),
			act:     "hello",
			exp:     "world",
			expDiff: true,
			expTestLog: diffIntro + "id\n" +
				diffIntro + "\t: expected val: diff @ 0: \"world\"\n" +
				diffIntro + "\t:   actual val:         : \"hello\"\n" +
				diffIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			diff := testhelper.DiffString(mt, "id", "val",
				tc.act, tc.exp)

			testhelper.DiffBool(t, tc.IDStr(), "diff", diff, tc.expDiff)

			testLog, testFailed, testFatal := mt.GetMockAll()

			testhelper.DiffMultiLineString(t, tc.IDStr(), "test log",
				testLog, tc.expTestLog)
			testhelper.DiffBool(t, tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			testhelper.DiffBool(t, tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)

			mt.ResetMock()
		})
	}
}

func TestDiffMultiLineString(t *testing.T) {
	testCases := []struct {
		testhelper.ID
		act, exp   string
		expDiff    bool
		expTestLog string
		expFailed  bool
		expFatal   bool
	}{
		{
			ID:  testhelper.MkID("multi-line strings match"),
			act: "hello\nworld",
			exp: "hello\nworld",
		},
		{
			ID:      testhelper.MkID("multi-line strings differ, extra line"),
			act:     "hello\nworld",
			exp:     "hello\nworld\nblahblah",
			expDiff: true,
			expTestLog: diffIntro + "id\n" +
				diffIntro + "\t: expected val lines length: 3\n" +
				diffIntro + "\t:   actual val lines length: 2\n" +
				diffIntro + "\t:                      diff: 1\n" +
				diffIntro + "\t: 1 missing value\n" +
				diffIntro + "\t: val lines [2]: blahblah\n" +
				diffIntro + "\t: 2 differences found\n" +
				diffIntro + "\t: val lines is incorrect\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			diff := testhelper.DiffMultiLineString(mt, "id", "val",
				tc.act, tc.exp)

			testhelper.DiffBool(t, tc.IDStr(), "diff", diff, tc.expDiff)

			testLog, testFailed, testFatal := mt.GetMockAll()

			testhelper.DiffMultiLineString(t, tc.IDStr(), "test log",
				testLog, tc.expTestLog)
			testhelper.DiffBool(t, tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			testhelper.DiffBool(t, tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)

			mt.ResetMock()
		})
	}
}

func TestDiffStringer(t *testing.T) {
	s1 := HasStringer{i: 1, s: "string"}
	s2 := HasStringer{i: 2, s: "string"}

	testCases := []struct {
		testhelper.ID
		act, exp   fmt.Stringer
		expDiff    bool
		expTestLog string
		expFailed  bool
		expFatal   bool
	}{
		{
			ID:  testhelper.MkID("strings match"),
			act: s1,
			exp: s1,
		},
		{
			ID: testhelper.MkID("both nil"),
		},
		{
			ID:      testhelper.MkID("act nil, exp non-nil"),
			exp:     s2,
			expDiff: true,
			expTestLog: diffIntro + "id\n" +
				diffIntro + "\t: expected val is non-nil\n" +
				diffIntro + "\t:   actual val is nil\n" +
				diffIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("exp nil, act non-nil"),
			act:     s1,
			expDiff: true,
			expTestLog: diffIntro + "id\n" +
				diffIntro + "\t: expected val is nil\n" +
				diffIntro + "\t:   actual val is non-nil\n" +
				diffIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("strings differ"),
			act:     s1,
			exp:     s2,
			expDiff: true,
			expTestLog: diffIntro + "id\n" +
				diffIntro + "\t: expected val: diff @ 8: \"string: 2\"\n" +
				diffIntro + "\t:   actual val:         : \"string: 1\"\n" +
				diffIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			diff := testhelper.DiffStringer(mt, "id", "val",
				tc.act, tc.exp)

			testhelper.DiffBool(t, tc.IDStr(), "diff", diff, tc.expDiff)

			testLog, testFailed, testFatal := mt.GetMockAll()

			testhelper.DiffMultiLineString(t, tc.IDStr(), "test log",
				testLog, tc.expTestLog)
			testhelper.DiffBool(t, tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			testhelper.DiffBool(t, tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)

			mt.ResetMock()
		})
	}
}
