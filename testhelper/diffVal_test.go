package testhelper_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/nickwells/testhelper.mod/v3/testhelper"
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

const diffValIntro = "    diffVal_test.go:99: "

func TestDiffInt(t *testing.T) {
	testCases := []struct {
		testhelper.ID
		actVal, expVal int
		expDiff        bool
		expTestLog     string
		expFailed      bool
		expFatal       bool
	}{
		{
			ID:     testhelper.MkID("ints match"),
			actVal: 0,
			expVal: 0,
		},
		{
			ID:      testhelper.MkID("ints differ-actLTexp"),
			actVal:  0,
			expVal:  1,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro + "\t: expected val: 1\n" +
				diffValIntro + "\t:   actual val: 0\n" +
				diffValIntro + "\t:         diff: 1\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("ints differ-actGTexp"),
			actVal:  2,
			expVal:  1,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro + "\t: expected val: 1\n" +
				diffValIntro + "\t:   actual val: 2\n" +
				diffValIntro + "\t:         diff: 1\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			diff := testhelper.DiffInt(mt, "id", "val", tc.actVal, tc.expVal)
			testhelper.DiffBool(t, tc.IDStr(), "diff", diff, tc.expDiff)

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
}

func TestDiffDuration(t *testing.T) {
	testCases := []struct {
		testhelper.ID
		actVal, expVal time.Duration
		expDiff        bool
		expTestLog     string
		expFailed      bool
		expFatal       bool
	}{
		{
			ID:     testhelper.MkID("durations match"),
			actVal: 0,
			expVal: 0,
		},
		{
			ID:      testhelper.MkID("durations differ-actLTexp"),
			actVal:  0,
			expVal:  1,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro + "\t: expected val: 1ns\n" +
				diffValIntro + "\t:   actual val: 0s\n" +
				diffValIntro + "\t:         diff: 1ns\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("durations differ-actGTexp"),
			actVal:  2,
			expVal:  1,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro + "\t: expected val: 1ns\n" +
				diffValIntro + "\t:   actual val: 2ns\n" +
				diffValIntro + "\t:         diff: 1ns\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			diff := testhelper.DiffDuration(mt,
				"id", "val",
				tc.actVal, tc.expVal)

			testhelper.DiffBool(t, tc.IDStr(), "diff", diff, tc.expDiff)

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
}

func TestDiffIntWithStringer(t *testing.T) {
	testCases := []struct {
		testhelper.ID
		actVal, expVal IntHasStringer
		expDiff        bool
		expTestLog     string
		expFailed      bool
		expFatal       bool
	}{
		{
			ID:     testhelper.MkID("ints match"),
			actVal: 0,
			expVal: 0,
		},
		{
			ID:      testhelper.MkID("ints differ"),
			actVal:  0,
			expVal:  1,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro + "\t: expected val: 1 (\"one\")\n" +
				diffValIntro + "\t:   actual val: 0 (\"zero\")\n" +
				diffValIntro + "\t:         diff: 1\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			diff := testhelper.DiffInt(mt, "id", "val", tc.actVal, tc.expVal)
			testhelper.DiffBool(t, tc.IDStr(), "diff", diff, tc.expDiff)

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
}

func TestDiffFloat(t *testing.T) {
	testCases := []struct {
		testhelper.ID
		actVal, expVal float64
		epsilon        float64
		expDiff        bool
		expTestLog     string
		expFailed      bool
		expFatal       bool
	}{
		{
			ID:      testhelper.MkID("floats match"),
			actVal:  0.0,
			expVal:  0.0,
			epsilon: 0.001,
		},
		{
			ID:      testhelper.MkID("floats differ"),
			actVal:  0.01,
			expVal:  0.0001,
			epsilon: 0.001,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro + "\t: expected val: 0.0001\n" +
				diffValIntro + "\t:   actual val: 0.01\n" +
				diffValIntro + "\t:         diff: 0.0099\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			diff := testhelper.DiffFloat(mt, "id", "val",
				tc.actVal, tc.expVal, tc.epsilon)

			testhelper.DiffBool(t, tc.IDStr(), "diff", diff, tc.expDiff)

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
}

func TestDiffString(t *testing.T) {
	fill := "X    5    |    5    |    5X"
	xxx := "---"

	testCases := []struct {
		testhelper.ID
		actVal, expVal string
		expDiff        bool
		expTestLog     string
		expFailed      bool
		expFatal       bool
	}{
		{
			ID:     testhelper.MkID("strings match"),
			actVal: "hello",
			expVal: "hello",
		},
		{
			ID:      testhelper.MkID("strings differ"),
			actVal:  "hello",
			expVal:  "world",
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro + "\t: expected val: diff @ 0: \"world\"\n" +
				diffValIntro + "\t:   actual val:         : \"hello\"\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("strings differ at end"),
			actVal:  fill + xxx + "x",
			expVal:  fill + xxx + "y",
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro + "\t: expected val: diff @ " +
				fmt.Sprintf("%d", len(fill)+len(xxx)) + `: "` +
				"..." + fill[5:] + xxx + "y" +
				"\"\n" +
				diffValIntro + "\t" + `:   actual val:          : "` +
				"..." + fill[5:] + xxx + "x" +
				"\"\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("strings differ near start"),
			actVal:  "x" + xxx + fill,
			expVal:  "y" + xxx + fill,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro + "\t: expected val: diff @ 0: \"" +
				"y" + xxx + fill +
				"\"\n" +
				diffValIntro + "\t" + `:   actual val:         : "` +
				"x" + xxx + fill +
				"\"\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("strings differ at middle"),
			actVal:  fill + "x" + xxx + fill,
			expVal:  fill + "y" + xxx + fill,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro + "\t: expected val: diff @ 27: \"" +
				"..." + fill[2:] + "y" + xxx + fill[:len(fill)-6] + "..." +
				"\"\n" +
				diffValIntro + "\t" + `:   actual val:          : "` +
				"..." + fill[2:] + "x" + xxx + fill[:len(fill)-6] + "..." +
				"\"\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("string lengths differ"),
			actVal:  fill,
			expVal:  fill + fill,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro +
				"\t: expected val: diff @ 27: \"" +
				"..." + fill[2:] + fill + "\"\n" +
				diffValIntro +
				"\t:   actual val:          : \"" + "..." + fill[2:] + "\"\n" +
				diffValIntro +
				"\t: lengths differ: expected: 54, actual: 27 [-27]\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			diff := testhelper.DiffString(mt, "id", "val",
				tc.actVal, tc.expVal)

			testhelper.DiffBool(t, tc.IDStr(), "diff", diff, tc.expDiff)

			testLog, testFailed, testFatal := mt.GetMockAll()

			if testLog != tc.expTestLog {
				t.Log("\t: expected test log:")
				t.Log(tc.expTestLog)
				t.Log("\t:   actual test log:")
				t.Log(testLog)
				t.Error("\t: DiffString failed")
			}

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
		actVal, expVal string
		expDiff        bool
		expTestLog     string
		expFailed      bool
		expFatal       bool
	}{
		{
			ID:     testhelper.MkID("strings match"),
			actVal: "hello\nworld",
			expVal: "hello\nworld",
		},
		{
			ID:      testhelper.MkID("strings differ-extra line"),
			actVal:  "hello\nworld\n",
			expVal:  "hello\nworld\nblahblah\n",
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro + "\t: expected val lines length: 3\n" +
				diffValIntro + "\t:   actual val lines length: 2\n" +
				diffValIntro + "\t:                      diff: 1\n" +
				diffValIntro + "\t: 1 missing value\n" +
				diffValIntro + "\t: val lines [2]: blahblah\n" +
				diffValIntro + "\t: 2 differences found\n" +
				diffValIntro + "\t: val lines is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("strings differ-act has trailing nl"),
			actVal:  "hello\nworld\n",
			expVal:  "hello\nworld",
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro + "\t: the actual value has a trailing newline\n" +
				diffValIntro + "\t: the expected value does not\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("strings differ-exp has trailing nl"),
			actVal:  "hello\nworld",
			expVal:  "hello\nworld\n",
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro + "\t: the actual value has no trailing newline\n" +
				diffValIntro + "\t: the expected value does\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			diff := testhelper.DiffStringMultiLine(mt, "id", "val",
				tc.actVal, tc.expVal)

			testhelper.DiffBool(t, tc.IDStr(), "diff", diff, tc.expDiff)

			testLog, testFailed, testFatal := mt.GetMockAll()

			if testLog != tc.expTestLog {
				t.Log("\t: expected test log:")
				t.Log(tc.expTestLog)
				t.Log("\t:   actual test log:")
				t.Log(testLog)
			}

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
		actVal, expVal fmt.Stringer
		expDiff        bool
		expTestLog     string
		expFailed      bool
		expFatal       bool
	}{
		{
			ID:     testhelper.MkID("strings match"),
			actVal: s1,
			expVal: s1,
		},
		{
			ID: testhelper.MkID("both nil"),
		},
		{
			ID:      testhelper.MkID("actVal nil, expVal non-nil"),
			expVal:  s2,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro + "\t: expected val is non-nil\n" +
				diffValIntro + "\t:   actual val is nil\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("expVal nil, actVal non-nil"),
			actVal:  s1,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro + "\t: expected val is nil\n" +
				diffValIntro + "\t:   actual val is non-nil\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("strings differ"),
			actVal:  s1,
			expVal:  s2,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro + "\t: expected val: diff @ 8: \"string: 2\"\n" +
				diffValIntro + "\t:   actual val:         : \"string: 1\"\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			diff := testhelper.DiffStringer(mt, "id", "val",
				tc.actVal, tc.expVal)

			testhelper.DiffBool(t, tc.IDStr(), "diff", diff, tc.expDiff)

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
}

func TestDiffBool(t *testing.T) {
	testCases := []struct {
		testhelper.ID
		actVal, expVal bool
		expDiff        bool
		expTestLog     string
		expFailed      bool
		expFatal       bool
	}{
		{
			ID:     testhelper.MkID("values match"),
			actVal: true,
			expVal: true,
		},
		{
			ID:      testhelper.MkID("actVal true, expVal false"),
			actVal:  true,
			expVal:  false,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro + "\t: expected val: false\n" +
				diffValIntro + "\t:   actual val: true\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("actVal false, expVal true"),
			actVal:  false,
			expVal:  true,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro + "\t: expected val: true\n" +
				diffValIntro + "\t:   actual val: false\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			diff := testhelper.DiffBool(mt, "id", "val", tc.actVal, tc.expVal)

			if diff != tc.expDiff {
				t.Log(tc.IDStr())
				t.Logf("\t: expected diff: %v", tc.expDiff)
				t.Logf("\t:   actual diff: %v", diff)
				t.Error("\t: DiffBool failed")
			}

			testLog, testFailed, testFatal := mt.GetMockAll()

			testhelper.DiffStringMultiLine(t, tc.IDStr(), "test log",
				testLog, tc.expTestLog)

			if testFailed != tc.expFailed {
				t.Log(tc.IDStr())
				t.Logf("\t: expected failure: %v", tc.expFailed)
				t.Logf("\t:   actual failure: %v", testFailed)
				t.Error("\t: DiffBool failed")
			}

			if testFatal != tc.expFatal {
				t.Log(tc.IDStr())
				t.Logf("\t: expected fatal: %v", tc.expFatal)
				t.Logf("\t:   actual fatal: %v", testFatal)
				t.Error("\t: DiffBool failed")
			}

			mt.ResetMock()
		})
	}
}

func TestDiffErr(t *testing.T) {
	testCases := []struct {
		testhelper.ID
		actVal, expVal error
		expDiff        bool
		expTestLog     string
		expFailed      bool
		expFatal       bool
	}{
		{
			ID: testhelper.MkID("two nil errors"),
		},
		{
			ID:     testhelper.MkID("two errors, equal"),
			actVal: errors.New("error message"),
			expVal: errors.New("error message"),
		},
		{
			ID:      testhelper.MkID("two errors, different"),
			actVal:  errors.New("error message"),
			expVal:  errors.New("different error message"),
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro + "\t: expected val: different error message\n" +
				diffValIntro + "\t:   actual val: error message\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("one error, actVal nil"),
			expVal:  errors.New("error message"),
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro + "\t: expected val: error message\n" +
				diffValIntro + "\t:   actual val: <nil>\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("one error, expVal nil"),
			actVal:  errors.New("error message"),
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro + "\t: expected val: <nil>\n" +
				diffValIntro + "\t:   actual val: error message\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			diff := testhelper.DiffErr(mt, "id", "val",
				tc.actVal, tc.expVal)

			testhelper.DiffBool(t, tc.IDStr(), "diff", diff, tc.expDiff)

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
}

func TestDiffTime(t *testing.T) {
	t1 := time.Date(2026, time.October, 28, 12, 6, 0, 0, time.UTC)
	t2 := t1.Add(time.Nanosecond)
	t3 := t1.Add(1000 * time.Nanosecond)
	t4 := t1.Add(1000_000 * time.Nanosecond)
	t5 := t1.Add(time.Second)
	t6 := t1.Add(time.Minute)

	testCases := []struct {
		testhelper.ID
		actVal, expVal time.Time
		epsilon        time.Duration
		expDiff        bool
		expTestLog     string
		expFailed      bool
		expFatal       bool
	}{
		{
			ID:     testhelper.MkID("two equal times"),
			actVal: t1,
			expVal: t1,
		},
		{
			ID:      testhelper.MkID("actVal one nanosecond after expVal"),
			actVal:  t2,
			expVal:  t1,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro +
				"\t: expected val: 2026-10-28 12:06:00.000000000 UTC\n" +
				diffValIntro +
				"\t:   actual val: 2026-10-28 12:06:00.000000001 UTC\n" +
				diffValIntro +
				"\t:         diff: 1ns (actual is after expected)\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("actVal one nanosecond before expVal"),
			actVal:  t1,
			expVal:  t2,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro +
				"\t: expected val: 2026-10-28 12:06:00.000000001 UTC\n" +
				diffValIntro +
				"\t:   actual val: 2026-10-28 12:06:00.000000000 UTC\n" +
				diffValIntro +
				"\t:         diff: 1ns (actual is before expected)\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("actVal 1 microsecond before expVal"),
			actVal:  t1,
			expVal:  t3,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro +
				"\t: expected val: 2026-10-28 12:06:00.000001 UTC\n" +
				diffValIntro +
				"\t:   actual val: 2026-10-28 12:06:00.000000 UTC\n" +
				diffValIntro +
				"\t:         diff: 1µs (actual is before expected)\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("actVal 1 millisecond before expVal"),
			actVal:  t1,
			expVal:  t4,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro +
				"\t: expected val: 2026-10-28 12:06:00.001 UTC\n" +
				diffValIntro +
				"\t:   actual val: 2026-10-28 12:06:00.000 UTC\n" +
				diffValIntro +
				"\t:         diff: 1ms (actual is before expected)\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("actVal one second before expVal"),
			actVal:  t1,
			expVal:  t5,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro +
				"\t: expected val: 2026-10-28 12:06:01 UTC\n" +
				diffValIntro +
				"\t:   actual val: 2026-10-28 12:06:00 UTC\n" +
				diffValIntro +
				"\t:         diff: 1s (actual is before expected)\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("actVal one minute before expVal"),
			actVal:  t1,
			expVal:  t6,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro +
				"\t: expected val: 2026-10-28 12:07 UTC\n" +
				diffValIntro +
				"\t:   actual val: 2026-10-28 12:06 UTC\n" +
				diffValIntro +
				"\t:         diff: 1m0s (actual is before expected)\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			diff := testhelper.DiffTime(mt, "id", "val", tc.actVal, tc.expVal)

			testhelper.DiffBool(t, tc.IDStr(), "diff", diff, tc.expDiff)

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
}

func TestDiffTimeApprox(t *testing.T) {
	t1 := time.Date(2026, time.October, 28, 12, 6, 0, 0, time.UTC)
	t2 := t1.Add(time.Nanosecond)
	t3 := t1.Add(59 * time.Second)

	testCases := []struct {
		testhelper.ID
		actVal, expVal time.Time
		epsilon        time.Duration
		expDiff        bool
		expTestLog     string
		expFailed      bool
		expFatal       bool
	}{
		{
			ID:     testhelper.MkID("two equal times, epsilon: 0"),
			actVal: t1,
			expVal: t1,
		},
		{
			ID:      testhelper.MkID("actVal = expVal+1ns, epsilon: 1ns"),
			actVal:  t1,
			expVal:  t2,
			epsilon: time.Nanosecond,
		},
		{
			ID:      testhelper.MkID("expVal = actVal+1ns, epsilon: 1ns"),
			actVal:  t1,
			expVal:  t2,
			epsilon: time.Nanosecond,
		},
		{
			ID:      testhelper.MkID("actVal = expVal+1ns, epsilon: 0"),
			actVal:  t2,
			expVal:  t1,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro +
				"\t: expected val: 2026-10-28 12:06:00.000000000 UTC\n" +
				diffValIntro +
				"\t:   actual val: 2026-10-28 12:06:00.000000001 UTC\n" +
				diffValIntro +
				"\t:         diff: 1ns (actual is after expected)\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("expVal = actVal+1ns, epsilon: 0"),
			actVal:  t1,
			expVal:  t2,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro +
				"\t: expected val: 2026-10-28 12:06:00.000000001 UTC\n" +
				diffValIntro +
				"\t:   actual val: 2026-10-28 12:06:00.000000000 UTC\n" +
				diffValIntro +
				"\t:         diff: 1ns (actual is before expected)\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("expVal = actVal+59s, epsilon: 0"),
			actVal:  t1,
			expVal:  t3,
			expDiff: true,
			expTestLog: diffValIntro + "id\n" +
				diffValIntro +
				"\t: expected val: 2026-10-28 12:06:59 UTC\n" +
				diffValIntro +
				"\t:   actual val: 2026-10-28 12:06:00 UTC\n" +
				diffValIntro +
				"\t:         diff: 59s (actual is before expected)\n" +
				diffValIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("expVal = actVal+59s, epsilon: 59s++"),
			actVal:  t1,
			expVal:  t3,
			epsilon: 59*time.Second + time.Nanosecond,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			diff := testhelper.DiffTimeApprox(mt, "id", "val",
				tc.actVal, tc.expVal, tc.epsilon)

			testhelper.DiffBool(t, tc.IDStr(), "diff", diff, tc.expDiff)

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
}
