package testhelper

import (
	"fmt"
	"runtime/debug"
)

// PanicInfo holds the details of a panic. Panicked is set to false if no
// panic was detected.
type PanicInfo struct {
	// Panicked is set to true if a panic was detected
	Panicked bool
	// PanicVal is set to the recovered value
	PanicVal any
	// Stack records the call stack at the point the panic was recovered
	Stack []byte
}

// PanicType records the expected type of a panic value
type PanicType int

// The PanicType values given here are the values understood by the
// panic-checking testhelpers.
//
// # PTString indicates that the panic value should be a string
//
// PTError indicates that the panic value should be an error
const (
	PTString PanicType = iota
	PTError
)

// ExpPanic records details about panic expectations for a test case. It is
// intended that this should be embedded in a test case structure, which may
// also have an [ID] structure embedded. The resulting test case can then be
// passed to the [CheckExpPanic] or [CheckExpPanicWithID] func. It is similar
// to the [ExpErr] structure in form and intended use.
//
// The default value is suitable for the case where no panic is expected.
type ExpPanic struct {
	Expected      bool
	ShouldContain []string
	ExpType       PanicType
}

// MkExpPanic is a constructor for an [ExpPanic]. The Expected flag is
// set to true and the slice of strings that the panic should contain is set
// to the passed value. Use this constructor if the panic value should be a
// string. See also [MkExpPanicError].
func MkExpPanic(s ...string) ExpPanic {
	return ExpPanic{
		Expected:      true,
		ShouldContain: s,
		ExpType:       PTString,
	}
}

// MkExpPanicError is a constructor for an [ExpPanic]. The Expected
// flag is set to true and the slice of strings that the panic should
// contain is set to the passed value. Use this constructor if the
// panic value should be an error. See also [MkExpPanic].
func MkExpPanicError(s ...string) ExpPanic {
	return ExpPanic{
		Expected:      true,
		ShouldContain: s,
		ExpType:       PTError,
	}
}

// PanicExpected returns true if a panic is expected, false otherwise.
func (p ExpPanic) PanicExpected() bool { return p.Expected }

// PanicShldCont returns the set of strings that the panic value should
// contain.
func (p ExpPanic) PanicShldCont() []string { return p.ShouldContain }

// PanicType returns the expected type of the panic value
func (p ExpPanic) PanicType() PanicType { return p.ExpType }

// TestPanic is an interface wrapping the panic expectation methods. It is
// satisfied by an [ExpPanic].
type TestPanic interface {
	PanicExpected() bool
	PanicShldCont() []string
	PanicType() PanicType
}

// TestCaseWithPanic combines the TestCase and TestPanic interfaces
type TestCaseWithPanic interface {
	TestCase
	TestPanic
}

// PanicSafe will call the passed func and return the [PanicInfo] which will
// have been populated with the panic values if a panic was detected. This
// [PanicInfo] can then be passed to [CheckExpPanic], [CheckExpPanicWithID]
// or [CheckNoPanic] for comparison with the expected values.
func PanicSafe(f func()) (pi PanicInfo) {
	defer func() {
		if r := recover(); r != nil {
			pi.Panicked = true
			pi.PanicVal = r
			pi.Stack = debug.Stack()
		}
	}()

	f()

	return pi
}

// CheckExpPanic checks that the [PanicInfo] details match the expected
// values which can be recorded in a test case structure with [ID] and
// [ExpPanic] embedded values. It will return true if the panic details are
// unexpected.
//
// See also [CheckExpPanicWithID], [CheckNoPanic] and [PanicSafe].
func CheckExpPanic(t TI, pi PanicInfo, tcwp TestCaseWithPanic) bool {
	t.Helper()

	return CheckExpPanicWithID(t, tcwp.IDStr(), pi, tcwp)
}

// CheckExpPanicWithID checks that the [PanicInfo] details match the expected
// values which can be recorded in an [ExpPanic] value. It will return true
// if the panic details are unexpected.
//
// See also [CheckExpPanicID], [CheckNoPanic] and [PanicSafe].
func CheckExpPanicWithID(t TI, id string, pi PanicInfo, tp TestPanic) bool {
	t.Helper()

	if !tp.PanicExpected() {
		return CheckNoPanic(t, id, pi)
	}

	if !pi.Panicked {
		showProblems(t, id, "a panic was expected but not seen", pi, nil)
	}

	var (
		problems []string
		pvStr    string
	)

	switch tp.PanicType() {
	case PTString:
		pvStr, problems = getPanicValueExpString(pi.PanicVal)
	case PTError:
		pvStr, problems = getPanicValueExpError(pi.PanicVal)
	default:
		panic(fmt.Errorf("unexpected panic type: %d", tp.PanicType()))
	}

	if len(problems) == 0 {
		missing := missingParts(pvStr, tp.PanicShldCont())
		if len(missing) > 0 {
			problems = append(problems, "the panic message should contain:")
			problems = append(problems, missing...)
		}
	}

	if len(problems) > 0 {
		showProblems(t, id, "bad panic", pi, problems)
	}

	return len(problems) > 0
}

// CheckNoPanic will check if a panic has been detected and will report the
// unexpected panic if so. It returns true if a panic was detected, false
// otherwise.
//
// See also [CheckExpPanicID], [CheckExpPanicWithID] and [PanicSafe].
func CheckNoPanic(t TI, id string, pi PanicInfo) bool {
	t.Helper()

	if pi.Panicked {
		showProblems(t, id, "there was an unexpected panic", pi, nil)
	}

	return pi.Panicked
}

// getPanicValueExpString returns the panic value cast to a string. If the
// value cannot be cast to a string a non-empty list of problems is returned.
func getPanicValueExpString(pv any) (string, []string) {
	pvStr, ok := pv.(string)
	if !ok {
		return "",
			[]string{fmt.Sprintf("the panic value was not a string: %T", pv)}
	}

	return pvStr, nil
}

// getPanicValueExpError tries to cast the panic value to an error. If the
// cast fails a non-empty list of problems is returned. Otherwise the
// error.Error() value is returned.
func getPanicValueExpError(pv any) (string, []string) {
	pvErr, ok := pv.(error)
	if !ok {
		return "",
			[]string{fmt.Sprintf("the panic value was not an error: %T", pv)}
	}

	return pvErr.Error(), nil
}

// showProblems logs the problems found with the panic in the test log.
func showProblems(t TI, id, errMsg string, pi PanicInfo, problems []string) {
	t.Helper()

	t.Log(id)

	if pi.Panicked {
		t.Log("\t: Panic value:")
		t.Logf("\t:\t%#v", pi.PanicVal)
	}

	for _, p := range problems {
		t.Log("\t: " + p)
	}

	if len(pi.Stack) > 0 {
		t.Log("\t: stack trace: ", string(pi.Stack))
	}

	t.Error("\t: " + errMsg)
}
