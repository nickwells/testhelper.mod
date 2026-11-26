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
// [ID] type) may be used in a Test... function and how the [PanicSafe]
// function can be used to gather the details of any panic into a [PanicInfo]
// value suitable to be passed to the [CheckExpPanic] function.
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
			ExpPanic: testhelper.MkExpPanic("the value is not equal to 1"),
			v:        2,
		},
	}

	// this is the function that we are testing, in your code this would
	// be some external function
	panicker := func(v int) {
		if v != 1 {
			panic("the value is not equal to 1")
		}
	}

	// for this example we use a mock testing.T; in your code you would use
	// the value passed to your Test... function.
	t := &testhelper.MockT{}

	for _, tc := range testCases {
		pi := testhelper.PanicSafe(func() { panicker(tc.v) })

		testhelper.CheckExpPanic(t, pi, tc)

		t.ResetMock() // only needed for the mock tester
	}
}

// ExamplePanicSafe demonstrates how the PanicSafe function may be used.
func ExamplePanicSafe() {
	pi := testhelper.PanicSafe(func() { panic("As expected") })
	fmt.Println("Panicked:", pi.Panicked)
	fmt.Println("PanicVal:", pi.PanicVal)

	pi = testhelper.PanicSafe(func() {})
	fmt.Println("Panicked:", pi.Panicked)

	// Output:
	// Panicked: true
	// PanicVal: As expected
	// Panicked: false
}
