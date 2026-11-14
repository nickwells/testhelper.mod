package testhelper

import (
	"fmt"
	"runtime/debug"
)

// ExpPanic records common details about panic expectations for a test
// case. It is intended that this should be embedded in a test case
// structure, which will also have an ID structure embedded. The resulting
// test case can then be passed to the CheckExpPanic func. It is similar to the
// ExpErr structure in form and intended use.
//
// Note that this expects any panic value to be a string and it will report
// an error if that is not the case.
type ExpPanic struct {
	Expected      bool
	ShouldContain []string
}

// MkExpPanic is a constructor for the ExpPanic struct. The Expected
// flag is always set to true and the slice of strings that the panic should
// contain is set to the slice of strings passed. For an ExpPanic where a
// panic is not expected just leave it in its default state.
func MkExpPanic(s ...string) ExpPanic {
	return ExpPanic{
		Expected:      true,
		ShouldContain: s,
	}
}

// PanicExpected returns true or false according to the value of the
// PanicExpected field
func (p ExpPanic) PanicExpected() bool {
	return p.Expected
}

// PanicShldCont returns the value of the ShouldContain field
func (p ExpPanic) PanicShldCont() []string {
	return p.ShouldContain
}

// TestPanic is an interface wrapping the panic expectation methods
type TestPanic interface {
	PanicExpected() bool
	PanicShldCont() []string
}

// TestCaseWithPanic combines the TestCase and TestPanic interfaces
type TestCaseWithPanic interface {
	TestCase
	TestPanic
}

// PanicSafe will call the passed func and if it has panicked it will return
// true, the recovered panic value and the stack trace showing where the
// panic occurred. If it has not panicked it returns false, nil and nil.
//
// You can call it passing a closure that does the work you are testing or
// any func matching the signature. It is intended to reduce the volume of
// boilerplate code you need.
func PanicSafe(f func()) (panicked bool, panicVal any, stackTrace []byte) {
	defer func() {
		if r := recover(); r != nil {
			panicked = true
			panicVal = r
			stackTrace = debug.Stack()
		}
	}()

	f()

	return panicked, panicVal, stackTrace
}

// CheckExpPanic calls PanicCheckString using the details from the test case
// to supply the parameters.
//
// The stackTrace parameter is optional (variadic); if more than one is given
// only the first is used.
func CheckExpPanic(t TI,
	panicked bool, panicVal any,
	tp TestCaseWithPanic,
	stackTrace ...[]byte,
) bool {
	t.Helper()

	return PanicCheckString(t, tp.IDStr(),
		panicked, tp.PanicExpected(),
		panicVal, tp.PanicShldCont(),
		stackTrace...)
}

// CheckExpPanicError calls PanicCheckError using the details from the test
// case to supply the parameters.
//
// The stackTrace parameter is optional (variadic); if more than one is given
// only the first is used.
func CheckExpPanicError(t TI,
	panicked bool, panicVal any,
	tp TestCaseWithPanic,
	stackTrace ...[]byte,
) bool {
	t.Helper()

	return PanicCheckError(t, tp.IDStr(),
		panicked, tp.PanicExpected(),
		panicVal, tp.PanicShldCont(),
		stackTrace...)
}

// PanicCheckString tests the panic value (which should be a string) against
// the passed values. It will return true if the panic status is unexpected.
//
// The stackTrace parameter is optional (variadic); if more than one is given
// only the first is used.
func PanicCheckString(t TI, id string,
	panicked, panicExpected bool,
	panicVal any, shouldContain []string,
	stackTrace ...[]byte,
) bool {
	t.Helper()

	msgs := badPanicString(panicked, panicExpected, panicVal, shouldContain)
	if len(msgs) > 0 {
		t.Log(id)

		if len(stackTrace) > 0 &&
			len(stackTrace[0]) > 0 {
			t.Log("\t: stack trace: ", string(stackTrace[0]))
		}

		showPanicMsgs(t, panicked, panicVal, msgs)
	}

	return len(msgs) > 0
}

// PanicCheckError tests the panic value (which should be an error) against
// the passed values. It will return true if the panic status is
// unexpected.
//
// The stackTrace parameter is optional (variadic); if more than one is given
// only the first is used.
func PanicCheckError(t TI, id string,
	panicked, panicExpected bool,
	panicVal any, shouldContain []string,
	stackTrace ...[]byte,
) bool {
	t.Helper()

	msgs := badPanicError(panicked, panicExpected, panicVal, shouldContain)
	if len(msgs) > 0 {
		t.Log(id)

		if len(stackTrace) > 0 &&
			len(stackTrace[0]) > 0 {
			t.Log("\t: stack trace: ", string(stackTrace[0]))
		}

		showPanicMsgs(t, panicked, panicVal, msgs)
	}

	return len(msgs) > 0
}

// ReportUnexpectedPanic will check if panicked is true and will report the
// unexpected panic if so. It returns the panicked value. The last parameter
// (the stack trace) is optional (variadic) and will be skipped if not
// present. If it is present only the first trace will be used, any other
// values will be silently ignored.
func ReportUnexpectedPanic(t TI, id string,
	panicked bool, panicVal any, stackTrace ...[]byte,
) bool {
	t.Helper()

	if panicked {
		t.Log(id)
		t.Logf("\t: panic: %v", panicVal)

		if len(stackTrace) > 0 {
			t.Log("\t: At: ", string(stackTrace[0]))
		}

		t.Error("\t: An unexpected panic was seen")
	}

	return panicked
}

// badPanicString checks whether the panic which should be a string is
// unexpected in some way and returns true and some explanatory message if
// so, false otherwise
func badPanicString(panicked, panicExpected bool,
	panicVal any, shouldContain []string,
) []string {
	if !panicked || !panicExpected {
		return badPanic(panicked, panicExpected)
	}

	pvStr, ok := panicVal.(string)
	if !ok {
		return []string{
			fmt.Sprintf("a panic was seen but it was not a string: %T",
				panicVal),
		}
	}

	return badPanicVal(pvStr, shouldContain)
}

// badPanicError checks whether the panic which should be a error is
// unexpected in some way and returns true and some explanatory message if
// so, false otherwise
func badPanicError(panicked, panicExpected bool,
	panicVal any, shouldContain []string,
) []string {
	if !panicked || !panicExpected {
		return badPanic(panicked, panicExpected)
	}

	pvErr, ok := panicVal.(error)
	if !ok {
		return []string{
			fmt.Sprintf("a panic was seen but it was not an error: %T",
				panicVal),
		}
	}

	pvStr := pvErr.Error()

	return badPanicVal(pvStr, shouldContain)
}

// badPanicVal checks the panic value
func badPanicVal(act string, exp []string) []string {
	missing := missingParts(act, exp)
	if len(missing) > 0 {
		rval := []string{"the panic message should contain:"}
		return append(rval, missing...)
	}

	return nil
}

// badPanic checks the flags
func badPanic(panicked, panicExpected bool) []string {
	if !panicked && !panicExpected {
		return nil
	}

	if panicked && !panicExpected {
		return []string{"there was an unexpected panic"}
	}

	if !panicked && panicExpected {
		return []string{"a panic was expected but not seen"}
	}

	return []string{"badPanic has been called unexpectedly"}
}

// showPanicMsgs reports the problems found with the panic
func showPanicMsgs(t TI, panicked bool, pv any, msgs []string) {
	t.Helper()

	if len(msgs) > 0 {
		if panicked {
			t.Log("\t: Panic value:")
			t.Logf("\t\t%#v", pv)
		}

		intro := "\t: "

		for _, msg := range msgs {
			t.Log(intro + msg)
			intro = "\t\t"
		}

		t.Error("\t: Bad Panic")
	}
}
