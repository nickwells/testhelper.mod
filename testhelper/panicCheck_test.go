package testhelper

import (
	"errors"
	"testing"
)

const panicCheckIntro = "    panicCheck_test.go:99: "

func TestBadPanicString(t *testing.T) {
	testCases := []struct {
		ID
		ExpPanic
		panicked bool
		panicVal any
		expBad   bool
		expMsgs  []string
	}{
		{
			ID: MkID("no panic"),
		},
		{
			ID:       MkID("no panic when expected"),
			ExpPanic: MkExpPanic("xxx"),
			expBad:   true,
			expMsgs:  []string{"a panic was expected but not seen"},
		},
		{
			ID:       MkID("panic when not expected"),
			panicked: true,
			expBad:   true,
			expMsgs:  []string{"there was an unexpected panic"},
		},
		{
			ID:       MkID("panic value not a string"),
			panicked: true,
			panicVal: 1,
			ExpPanic: MkExpPanic("xxx"),
			expBad:   true,
			expMsgs:  []string{"a panic was seen but it was not a string: int"},
		},
		{
			ID: MkID(
				"panic value does not contain the expected value"),
			panicked: true,
			panicVal: "Hello, World!",
			ExpPanic: MkExpPanic("xxx"),
			expBad:   true,
			expMsgs:  []string{"the panic message should contain:", "xxx"},
		},
		{
			ID: MkID(
				"panic value does not contain any of the expected values"),
			panicked: true,
			panicVal: "Hello, World!",
			ExpPanic: MkExpPanic("X", "Y"),
			expBad:   true,
			expMsgs:  []string{"the panic message should contain:", "X", "Y"},
		},
		{
			ID:       MkID("panic value contains the expected values"),
			panicked: true,
			panicVal: "Hello, World!",
			ExpPanic: MkExpPanic("Hello", "World"),
		},
	}

	for _, tc := range testCases {
		var panicIsBad bool

		msgs := badPanicString(tc.panicked, tc.PanicExpected(),
			tc.panicVal, tc.PanicShldCont())
		if len(msgs) > 0 {
			panicIsBad = true
		}

		if panicIsBad && !tc.expBad {
			t.Log(tc.IDStr())
			t.Log("\t: badPanic message:\n")

			for _, msg := range msgs {
				t.Log("\t\t", msg, "\n")
			}

			t.Error("\t: the panic was unexpectedly reported as bad\n")
		} else if !panicIsBad && tc.expBad {
			t.Log(tc.IDStr())
			t.Error(
				"\t: the panic was expected to be reported as bad but wasn't\n")
		} else if panicIsBad && tc.expBad {
			DiffSliceString(t, tc.IDStr(), "panic value", msgs, tc.expMsgs)
		}
	}
}

func TestBadPanicError(t *testing.T) {
	testCases := []struct {
		ID
		ExpPanic
		panicked bool
		panicVal any
		expBad   bool
		expMsgs  []string
	}{
		{
			ID: MkID("no panic"),
		},
		{
			ID:       MkID("no panic when expected"),
			ExpPanic: MkExpPanic("xxx"),
			expBad:   true,
			expMsgs:  []string{"a panic was expected but not seen"},
		},
		{
			ID:       MkID("panic when not expected"),
			panicked: true,
			expBad:   true,
			expMsgs:  []string{"there was an unexpected panic"},
		},
		{
			ID:       MkID("panic value not an error"),
			panicked: true,
			panicVal: 1,
			ExpPanic: MkExpPanic("xxx"),
			expBad:   true,
			expMsgs:  []string{"a panic was seen but it was not an error: int"},
		},
		{
			ID: MkID(
				"panic value does not contain the expected value"),
			panicked: true,
			panicVal: errors.New("hello, world"),
			ExpPanic: MkExpPanic("xxx"),
			expBad:   true,
			expMsgs:  []string{"the panic message should contain:", "xxx"},
		},
		{
			ID: MkID(
				"panic value does not contain any of the expected values"),
			panicked: true,
			panicVal: errors.New("hello, world"),
			ExpPanic: MkExpPanic("X", "Y"),
			expBad:   true,
			expMsgs:  []string{"the panic message should contain:", "X", "Y"},
		},
		{
			ID:       MkID("panic value contains the expected values"),
			panicked: true,
			panicVal: errors.New("hello, world"),
			ExpPanic: MkExpPanic("hello", "world"),
		},
	}

	for _, tc := range testCases {
		var panicIsBad bool

		msgs := badPanicError(tc.panicked, tc.PanicExpected(),
			tc.panicVal, tc.PanicShldCont())
		if len(msgs) > 0 {
			panicIsBad = true
		}

		if panicIsBad && !tc.expBad {
			t.Log(tc.IDStr())
			t.Log("\t: badPanic message:\n")

			for _, msg := range msgs {
				t.Log("\t\t", msg, "\n")
			}

			t.Error("\t: the panic was unexpectedly reported as bad\n")
		} else if !panicIsBad && tc.expBad {
			t.Log(tc.IDStr())
			t.Error(
				"\t: the panic was expected to be reported as bad but wasn't\n")
		} else if panicIsBad && tc.expBad {
			DiffSliceString(t, tc.IDStr(), "panic value", msgs, tc.expMsgs)
		}
	}
}

func TestPanicSafe(t *testing.T) {
	commonStackParts := []string{
		"testhelper.TestPanicSafe.func",
		"testhelper.PanicSafe",
		"testhelper/panicCheck.go",
		"testhelper/panicCheck_test.go",
	}
	testCases := []struct {
		ID
		f           func()
		expPanicked bool
		expPanicVal any
		expStack    []string
	}{
		{
			ID: MkID("no panic"),
			f:  func() {},
		},
		{
			ID:          MkID("panic string"),
			f:           func() { panic("hair on fire") },
			expPanicked: true,
			expPanicVal: "hair on fire",
			expStack:    commonStackParts,
		},
		{
			ID:          MkID("panic int"),
			f:           func() { panic(42) },
			expPanicked: true,
			expPanicVal: 42,
			expStack:    commonStackParts,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			panicked, panicVal, stackTrace := PanicSafe(tc.f)

			DiffBool(t, tc.IDStr(), "panicked", panicked, tc.expPanicked)
			DiffAnyVal(t, tc.IDStr(), "panic val", panicVal, tc.expPanicVal)
			DiffStringContains(t, tc.IDStr(), "stack trace",
				string(stackTrace), tc.expStack)
		})
	}
}

func TestReportUnexpectedPanic(t *testing.T) {
	testCases := []struct {
		ID
		panicked    bool
		panicVal    any
		stackTrace  string
		expPanicked bool
		expTestLog  string
		expFailed   bool
		expFatal    bool
	}{
		{
			ID: MkID("no panic"),
		},
		{
			ID:          MkID("panic"),
			panicked:    true,
			panicVal:    "hair on fire",
			stackTrace:  "stack trace",
			expPanicked: true,
			expTestLog: panicCheckIntro + "id\n" +
				panicCheckIntro + "\t: panic: hair on fire\n" +
				panicCheckIntro + "\t: At: stack trace\n" +
				panicCheckIntro + "\t: An unexpected panic was seen\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			panicked := ReportUnexpectedPanic(mt, "id",
				tc.panicked, tc.panicVal, []byte(tc.stackTrace))

			DiffBool(t, tc.IDStr(), "panicked", panicked, tc.expPanicked)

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

func TestCheckExpPanic(t *testing.T) {
	type testCaseWithPanic struct {
		ID
		ExpPanic
	}

	type someStruct struct {
		x int
		y float64
	}

	testCases := []struct {
		ID

		panicked   bool
		panicVal   any
		stackTrace []byte

		expPanic     ExpPanic
		expChkResult bool
		expTestLog   string
		expFailed    bool
		expFatal     bool
	}{
		{
			ID: MkID("no-panic-expected"),
		},
		{
			ID:       MkID("panic-expected-string"),
			expPanic: MkExpPanic("expected panic"),
			panicked: true,
			panicVal: "expected panic",
		},
		{
			ID:           MkID("panic-expected-not-string"),
			expPanic:     MkExpPanic("expected panic"),
			panicked:     true,
			panicVal:     someStruct{x: 42, y: 42.0},
			expChkResult: true,
			expTestLog: panicCheckIntro + "test: id\n" +
				panicCheckIntro + "\t: Panic value:\n" +
				panicCheckIntro + "\t\ttesthelper.someStruct{x:42, y:42}\n" +
				panicCheckIntro +
				"\t: a panic was seen but it was not a string:" +
				" testhelper.someStruct\n" +
				panicCheckIntro + "\t: Bad Panic\n",
			expFailed: true,
		},
		{
			ID:           MkID("panic-unexpected-string"),
			panicked:     true,
			panicVal:     "unexpected panic",
			expChkResult: true,
			expTestLog: panicCheckIntro + "test: id\n" +
				panicCheckIntro + "\t: Panic value:\n" +
				panicCheckIntro + "\t\t\"unexpected panic\"\n" +
				panicCheckIntro + "\t: there was an unexpected panic\n" +
				panicCheckIntro + "\t: Bad Panic\n",
			expFailed: true,
		},
	}

	mt := &MockT{}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			tcwp := testCaseWithPanic{
				ID{Name: "id"},
				tc.expPanic,
			}

			chkResult := CheckExpPanic(mt,
				tc.panicked, tc.panicVal,
				tcwp, tc.stackTrace)

			DiffBool(t,
				tc.IDStr(), "CheckExpPanic result",
				chkResult, tc.expChkResult)

			if chkResult {
				testLog, testFailed, testFatal := mt.GetMockAll()

				DiffStringMultiLine(t, tc.IDStr(), "test log",
					testLog, tc.expTestLog)
				DiffBool(t, tc.IDStr(), "test failed",
					testFailed, tc.expFailed)
				DiffBool(t, tc.IDStr(), "test fatal",
					testFatal, tc.expFatal)
			}

			mt.ResetMock()
		})
	}
}

func TestCheckExpPanicError(t *testing.T) {
	type testCaseWithPanic struct {
		ID
		ExpPanic
	}

	type someStruct struct {
		x int
		y float64
	}

	testCases := []struct {
		ID

		panicked   bool
		panicVal   any
		stackTrace []byte

		expPanic     ExpPanic
		expChkResult bool
		expTestLog   string
		expFailed    bool
		expFatal     bool
	}{
		{
			ID: MkID("no-panic-expected"),
		},
		{
			ID:       MkID("panic-expected-error"),
			expPanic: MkExpPanic("expected panic"),
			panicked: true,
			panicVal: errors.New("expected panic"),
		},
		{
			ID:           MkID("panic-expected-not-error"),
			expPanic:     MkExpPanic("expected panic"),
			panicked:     true,
			panicVal:     someStruct{x: 42, y: 42.0},
			expChkResult: true,
			expTestLog: panicCheckIntro + "test: id\n" +
				panicCheckIntro + "\t: Panic value:\n" +
				panicCheckIntro + "\t\ttesthelper.someStruct{x:42, y:42}\n" +
				panicCheckIntro +
				"\t: a panic was seen but it was not an error:" +
				" testhelper.someStruct\n" +
				panicCheckIntro + "\t: Bad Panic\n",
			expFailed: true,
		},
		{
			ID:           MkID("panic-unexpected-error"),
			panicked:     true,
			panicVal:     errors.New("unexpected panic"),
			expChkResult: true,
			expTestLog: panicCheckIntro + "test: id\n" +
				panicCheckIntro + "\t: Panic value:\n" +
				panicCheckIntro +
				"\t\t&errors.errorString{s:\"unexpected panic\"}\n" +
				panicCheckIntro + "\t: there was an unexpected panic\n" +
				panicCheckIntro + "\t: Bad Panic\n",
			expFailed: true,
		},
	}

	mt := &MockT{}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			tcwp := testCaseWithPanic{
				ID{Name: "id"},
				tc.expPanic,
			}

			chkResult := CheckExpPanicError(mt,
				tc.panicked, tc.panicVal,
				tcwp, tc.stackTrace)

			DiffBool(t,
				tc.IDStr(), "CheckExpPanicError result",
				chkResult, tc.expChkResult)

			if chkResult {
				testLog, testFailed, testFatal := mt.GetMockAll()

				DiffStringMultiLine(t, tc.IDStr(), "test log",
					testLog, tc.expTestLog)
				DiffBool(t, tc.IDStr(), "test failed",
					testFailed, tc.expFailed)
				DiffBool(t, tc.IDStr(), "test fatal",
					testFatal, tc.expFatal)
			}

			mt.ResetMock()
		})
	}
}
