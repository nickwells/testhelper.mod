package testhelper

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

// TI is an interface that the testhelper functions accept which matches
// the testing.T methods that they use. It allows us to test the functions.
type TI interface {
	Name() string
	Helper()
	Error(...any)
	Errorf(string, ...any)
	Fatal(...any)
	Fatalf(string, ...any)
	Log(...any)
	Logf(string, ...any)
	Fail()
	Failed() bool
}

const (
	mockIndent = "    "
)

// MockT is a mock replacement for the testing.T type which is suitable for
// use by the testhelper functions. It captures the results of its methods so
// that they can be examined to ensure you have the desired behaviour.
//
// Note that the filename used when prefixing test log messages will reflect
// the actual file used but the line number is fixed at 99. This is to avoid
// needing to rewrite tests every time a new test is added.
type MockT struct {
	b      strings.Builder
	failed bool
	fatal  bool

	name string

	helperFunctions map[string]struct{}
}

// Name mocks the testing.T Name method
func (t *MockT) Name() string {
	if t.name == "" {
		return "TestName"
	}

	return t.name
}

// SetName sets the value to be returned by the Name method
func (t *MockT) SetName(name string) {
	t.name = name
}

// Helper mocks the testing.T Helper method
func (t *MockT) Helper() {
	if t.helperFunctions == nil {
		t.helperFunctions = make(map[string]struct{})
	}

	callers := make([]uintptr, 1)

	const skipCallers = 2 // MockT.Helper -> runtime.Callers

	n := runtime.Callers(skipCallers, callers)
	if n == 0 {
		panic("cannot find the caller of the Helper function")
	}

	frames := runtime.CallersFrames(callers)
	f, _ := frames.Next()

	t.helperFunctions[f.Function] = struct{}{}
}

// Failed mocks the testing.T Failed method
func (t *MockT) Failed() bool {
	return t.failed
}

// Fail mocks the testing.T Fail method
func (t *MockT) Fail() {
	t.failed = true
}

// useFrame returns true if the given frame can be used to report the
// file/line. This will be true if there are no helper functions given
// (t.helperFunctions is nil) or if the function name is not in
// t.helperFunctions.
func (t MockT) useFrame(f runtime.Frame) bool {
	if t.helperFunctions == nil {
		return true
	}

	_, isHelper := t.helperFunctions[f.Function]

	return !isHelper
}

// writeLog writes the given string to the log. It is called from either log
// or logf which is in turn called by Log/Logf/Error/Errorf/Fatal/Fatalf and
// so the caller of interest lies above this, skipping Helper functions.
//
// Note that it prefixes the string with the filename and line number of the
// first non-helper-function that called the testlog function.
func (t *MockT) writeLog(s string) {
	s = strings.TrimRight(s, "\n")
	s = strings.ReplaceAll(s, "\n", "\n"+mockIndent)

	const maxStackDepth = 10

	callers := make([]uintptr, maxStackDepth)

	const skipCallers = 4 // MockT.Log -> MockT.log -> MockT.writeLog -> Callers

	n := runtime.Callers(skipCallers, callers)
	if n == 0 {
		panic("cannot find the caller of the Helper function")
	}

	file := "unknown"

	frames := runtime.CallersFrames(callers[:n])
	for {
		f, more := frames.Next()

		if t.useFrame(f) {
			file = f.File
			break
		}

		if !more {
			break
		}
	}

	fmt.Fprintf(&t.b, "%s%s:99: ", mockIndent, filepath.Base(file))

	t.b.WriteString(s)

	t.b.WriteRune('\n')
}

// log generates the unformatted log message for all the parent methods
func (t *MockT) log(v ...any) {
	var b strings.Builder
	fmt.Fprint(&b, v...)

	t.writeLog(b.String())
}

// logf generates the formatted log message for all the parent methods
func (t *MockT) logf(format string, v ...any) {
	var b strings.Builder
	fmt.Fprintf(&b, format, v...)

	t.writeLog(b.String())
}

// Log mocks the testing.T Log method
func (t *MockT) Log(v ...any) {
	t.log(v...)
}

// Logf mocks the testing.T Logf method
func (t *MockT) Logf(format string, v ...any) {
	t.logf(format, v...)
}

// Error mocks the testing.T Error method
func (t *MockT) Error(v ...any) {
	t.log(v...)
	t.Fail()
}

// Errorf mocks the testing.T Errorf method
func (t *MockT) Errorf(format string, v ...any) {
	t.logf(format, v...)
	t.Fail()
}

// Fatal mocks the testing.T Fatal method
func (t *MockT) Fatal(v ...any) {
	t.log(v...)
	t.Fail()
	t.fatal = true
}

// Fatalf mocks the testing.T Fatalf method
func (t *MockT) Fatalf(format string, v ...any) {
	t.logf(format, v...)
	t.Fail()
	t.fatal = true
}

// GetMockLog returns the current contents of the test log
func (t *MockT) GetMockLog() string {
	return t.b.String()
}

// GetMockAll returns the test log, the failed flag and the fatal flag
func (t *MockT) GetMockAll() (string, bool, bool) {
	return t.b.String(), t.failed, t.fatal
}

// ResetMock resets the MockT to its initial state.
func (t *MockT) ResetMock() {
	t.b.Reset()
	t.failed = false
	t.fatal = false
	t.helperFunctions = make(map[string]struct{})
}
