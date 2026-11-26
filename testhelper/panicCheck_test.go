package testhelper

import (
	"errors"
	"testing"
)

const panicCheckIntro = "    panicCheck_test.go:99: "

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
			pi := PanicSafe(tc.f)

			DiffBool(t, tc.IDStr(), "panicked", pi.Panicked, tc.expPanicked)
			DiffAnyVal(t, tc.IDStr(), "panic val", pi.PanicVal, tc.expPanicVal)
			DiffStringContains(t, tc.IDStr(), "stack trace",
				string(pi.Stack), tc.expStack)
		})
	}
}

func TestCheckNoPanic(t *testing.T) {
	testCases := []struct {
		ID
		pi          PanicInfo
		expPanicked bool
		expTestLog  string
		expFailed   bool
		expFatal    bool
	}{
		{
			ID: MkID("no panic"),
		},
		{
			ID: MkID("panic"),
			pi: PanicInfo{
				Panicked: true,
				PanicVal: "hair on fire",
				Stack:    []byte("stack trace"),
			},
			expPanicked: true,
			expTestLog: panicCheckIntro + "id\n" +
				panicCheckIntro + "\t: Panic value:\n" +
				panicCheckIntro + "\t:\t\"hair on fire\"\n" +
				panicCheckIntro + "\t: stack trace: stack trace\n" +
				panicCheckIntro + "\t: there was an unexpected panic\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			panicked := CheckNoPanic(mt, "id", tc.pi)

			DiffBool(t, tc.IDStr(), "panicked", panicked, tc.expPanicked)

			testLog, testFailed, testFatal := mt.GetMockAll()

			DiffString(t, tc.IDStr(), "test log",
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

		pi PanicInfo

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
			pi: PanicInfo{
				Panicked: true,
				PanicVal: "expected panic",
			},
		},
		{
			ID:       MkID("panic-expected-not-string"),
			expPanic: MkExpPanic("expected panic"),
			pi: PanicInfo{
				Panicked: true,
				PanicVal: someStruct{x: 42, y: 42.0},
			},
			expChkResult: true,
			expTestLog: panicCheckIntro + "test: id\n" +
				panicCheckIntro + "\t: Panic value:\n" +
				panicCheckIntro + "\t:\ttesthelper.someStruct{x:42, y:42}\n" +
				panicCheckIntro +
				"\t: the panic value was not a string:" +
				" testhelper.someStruct\n" +
				panicCheckIntro + "\t: bad panic\n",
			expFailed: true,
		},
		{
			ID: MkID("panic-unexpected-string"),
			pi: PanicInfo{
				Panicked: true,
				PanicVal: "unexpected panic",
			},
			expChkResult: true,
			expTestLog: panicCheckIntro + "test: id\n" +
				panicCheckIntro + "\t: Panic value:\n" +
				panicCheckIntro + "\t:\t\"unexpected panic\"\n" +
				panicCheckIntro + "\t: there was an unexpected panic\n",
			expFailed: true,
		},
		{
			ID:       MkID("panic-expected-error"),
			expPanic: MkExpPanicError("expected panic"),
			pi: PanicInfo{
				Panicked: true,
				PanicVal: errors.New("expected panic"),
			},
		},
		{
			ID:       MkID("panic-expected-not-error"),
			expPanic: MkExpPanicError("expected panic"),
			pi: PanicInfo{
				Panicked: true,
				PanicVal: someStruct{x: 42, y: 42.0},
			},
			expChkResult: true,
			expTestLog: panicCheckIntro + "test: id\n" +
				panicCheckIntro + "\t: Panic value:\n" +
				panicCheckIntro + "\t:\ttesthelper.someStruct{x:42, y:42}\n" +
				panicCheckIntro +
				"\t: the panic value was not an error:" +
				" testhelper.someStruct\n" +
				panicCheckIntro + "\t: bad panic\n",
			expFailed: true,
		},
		{
			ID: MkID("panic-unexpected-error"),
			pi: PanicInfo{
				Panicked: true,
				PanicVal: errors.New("unexpected panic"),
			},
			expChkResult: true,
			expTestLog: panicCheckIntro + "test: id\n" +
				panicCheckIntro + "\t: Panic value:\n" +
				panicCheckIntro +
				"\t:\t&errors.errorString{s:\"unexpected panic\"}\n" +
				panicCheckIntro + "\t: there was an unexpected panic\n",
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

			chkResult := CheckExpPanic(mt, tc.pi, tcwp)

			DiffBool(t,
				tc.IDStr(), "CheckExpPanic result",
				chkResult, tc.expChkResult)

			if chkResult {
				testLog, testFailed, testFatal := mt.GetMockAll()

				DiffString(t, tc.IDStr(), "test log",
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
