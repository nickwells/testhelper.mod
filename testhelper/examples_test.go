package testhelper_test

import (
	"fmt"

	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

func ExampleID_IDStr() {
	testCases := []struct {
		testhelper.ID
		v1, v2 int
	}{
		{
			ID: testhelper.MkID("my first example"),
			v1: 1,
			v2: 2,
		},
	}

	for _, tc := range testCases {
		if tc.v1 != tc.v2 { // You could use the testhelper.DiffInt(...) func
			fmt.Println(tc.IDStr()) // in a real test this will be t.Error(...)
		}
	}
	// Output:
	// test: examples_test.go:15: my first example
}

// ExampleExpErr provides an example of how the [ExpErr] type (and the [ID]
// type) may be used in a Test... function.
func ExampleExpErr() {
	testCases := []struct {
		testhelper.ID
		testhelper.ExpErr
		v int
	}{
		{
			ID: testhelper.MkID("No error expected"),
			v:  1,
		},
		{
			ID:     testhelper.MkID("error expected"),
			ExpErr: testhelper.MkExpErr("part1", "another part"),
			v:      99,
		},
	}

	// this is the function that we are testing, in your code this would
	// be some external function
	mayFail := func(v int) error {
		if v != 1 {
			return fmt.Errorf("v (%d) is not equal to 1", v)
		}

		return nil
	}

	// for this example we use a mock testing.T; in your code you would use
	// the value passed to your Test... function.
	t := &testhelper.MockT{}

	for _, tc := range testCases {
		err := mayFail(tc.v)

		testhelper.CheckExpErr(t, err, tc)

		t.ResetMock() // only needed for the mock tester
	}
}

// ExampleExpPanic provides an example of how the [ExpPanic] type (and the
// [ID] type) may be used in a Test... function.
func ExampleExpPanic() {
	testCases := []struct {
		testhelper.ID
		testhelper.ExpPanic
		v int
	}{
		{
			ID: testhelper.MkID("No panic expected"),
			v:  1,
		},
		{
			ID:       testhelper.MkID("panic expected"),
			ExpPanic: testhelper.MkExpPanic("v (", ") is not equal to 1"),
			v:        2,
		},
	}

	// this is the function that we are testing, in your code this would
	// be some external function
	panicker := func(v int) {
		if v != 1 {
			panic(fmt.Sprintf("v (%d) is not equal to 1", v))
		}
	}

	// for this example we use a mock testing.T; in your code you would use
	// the value passed to your Test... function.
	t := &testhelper.MockT{}

	for _, tc := range testCases {
		panicked, panicVal, stackTrace := testhelper.PanicSafe(
			func() { panicker(tc.v) },
		)

		testhelper.CheckExpPanic(t, panicked, panicVal, tc, stackTrace)

		t.ResetMock() // only needed for the mock tester
	}
}

// ExamplePanicSafe demonstrates how the PanicSafe function may be used. Note
// that the third return value, the stack trace, is not used here.
func ExamplePanicSafe() {
	panicked, panicVal, _ := testhelper.PanicSafe(
		func() {
			panic("As expected")
		})
	fmt.Println("Panicked:", panicked)
	fmt.Println("PanicVal:", panicVal)
	// Output:
	// Panicked: true
	// PanicVal: As expected
}
