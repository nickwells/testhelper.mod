package testhelper

// ExpErr records common details about error expectations for a test case. It
// is intended that this should be embedded in a test case structure, which
// will also have an [ID] structure embedded. The resulting test case can
// then be passed to the [CheckExpErr] func. It is similar to the [ExpPanic]
// structure in form and intended use.
type ExpErr struct {
	Expected         bool
	ErrShouldContain []string
}

// MkExpErr is a constructor for the [ExpErr] struct. The Expected flag is
// always set to true and the slice of strings that the error should contain
// is set to the slice of strings passed. For an [ExpErr] where the error is
// not expected just leave it in its default state.
func MkExpErr(s ...string) ExpErr {
	return ExpErr{
		Expected:         true,
		ErrShouldContain: s,
	}
}

// ErrExpected returns true if an error is expected, false otherwise.
func (e ExpErr) ErrExpected() bool { return e.Expected }

// ErrShldCont returns the set of strings that the error value should contain
// (when expressed as a string).
func (e ExpErr) ErrShldCont() []string { return e.ErrShouldContain }

// TestErr is an interface wrapping the error expectation methods. It is
// satisfied by an [ExpErr].
type TestErr interface {
	ErrExpected() bool
	ErrShldCont() []string
}

// TestCaseWithErr combines the TestCase and TestErr interfaces.
type TestCaseWithErr interface {
	TestCase
	TestErr
}

// CheckExpErr calls [CheckError] using the details from the test case to
// supply the parameters. It will return false if the error is not as
// expected.
func CheckExpErr(t TI, err error, tce TestCaseWithErr) bool {
	t.Helper()

	return CheckError(t, tce.IDStr(), err, tce.ErrExpected(), tce.ErrShldCont())
}

// CheckExpErrWithID calls [CheckError] using the details from the TestErr to
// supply the parameters. The test id is supplied separately. It will return
// false if the error is not as expected.
func CheckExpErrWithID(t TI, id string, err error, te TestErr) bool {
	t.Helper()

	return CheckError(t, id, err, te.ErrExpected(), te.ErrShldCont())
}

// CheckError checks that the error is nil if it is not expected, that it is
// non-nil if it is expected and that it contains the expected content if it
// is expected and non-nil. It will return false if there is any problem with
// the error, true otherwise.
func CheckError(t TI, id string, err error,
	expected bool, shouldContain []string,
) bool {
	t.Helper()

	if err != nil {
		if !expected {
			t.Log(id)
			t.Log("\t: unexpected error:")
			t.Logf("\t\t%q", err)
			t.Errorf("\t: no error was expected")

			return false
		}

		return !DiffStringContains(t, id, "error", err.Error(), shouldContain)
	}

	if expected {
		t.Log(id)
		t.Error("\t: an error was expected but none was returned")

		return false
	}

	return true
}
