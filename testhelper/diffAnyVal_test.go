package testhelper

import (
	"testing"
	"unsafe"
)

// myFunc exists only to test the behaviour of func comparisons
func myFunc() int {
	return 0
}

// otherFunc exists only to test the behaviour of func comparisons
func otherFunc() int {
	return 0
}

// myStructLoopy exists only to test the behaviour of struct comparisons
type myStructLoopy struct {
	i   int
	f   float64
	msl *myStructLoopy
}

// myStructSimple exists only to test the behaviour of struct comparisons
type myStructSimple struct {
	i int
	f float64
}

// myStructNestedUnnamed exists only to test the behaviour of struct comparisons
type myStructNestedUnnamed struct {
	s string
	myStructSimple
}

// myStructNestedNamed exists only to test the behaviour of struct comparisons
type myStructNestedNamed struct {
	s   string
	mss myStructSimple
}

//nolint:gosec
func TestDiffVals(t *testing.T) {
	i := 0
	j := 0
	k := 1

	loopyMap := make(map[string]any)
	loopyMap["loop"] = loopyMap

	var nilMap map[string]any

	loopyArray1 := [3]any{}
	loopyArray1[0] = &loopyArray1

	loopyArray2 := [3]any{}
	loopyArray2[0] = &loopyArray2

	loopySlice1 := make([]any, 0)
	loopySlice1 = append(loopySlice1, &loopySlice1)

	loopySlice2 := make([]any, 0)
	loopySlice2 = append(loopySlice2, &loopySlice2)

	var nilSlice []any

	msl1 := myStructLoopy{i: 42, f: 3.14159}
	msl1.msl = &msl1
	msl2 := myStructLoopy{i: 42, f: 3.14159}
	msl2.msl = &msl2

	mssi42 := myStructSimple{i: 42, f: 3.14159}
	mssi99 := myStructSimple{i: 99, f: 3.14159}

	msnui42 := myStructNestedUnnamed{s: "hello", myStructSimple: mssi42}
	msnui99 := myStructNestedUnnamed{s: "hello", myStructSimple: mssi99}

	msnni42 := myStructNestedNamed{s: "hello", mss: mssi42}
	msnni99 := myStructNestedNamed{s: "hello", mss: mssi99}

	chan1 := make(chan bool)
	chan2 := make(chan bool)

	var nilChan chan bool

	testCases := []struct {
		ID
		actVal any
		expVal any
		ignore [][]string
		ExpErr
	}{
		{
			ID: MkID("both nil"),
		},
		{
			ID:     MkID("exp nil, act not"),
			actVal: 42,
			ExpErr: MkExpErr("int: the expected value is nil," +
				" the actual value is not"),
		},
		{
			ID:     MkID("act nil, exp not"),
			expVal: 42,
			ExpErr: MkExpErr("the actual value is nil," +
				" the expected value is not"),
		},
		{
			ID:     MkID("types differ, array by length"),
			actVal: [...]int{1, 2, 3},
			expVal: [...]int{1, 2, 3, 4},
			ExpErr: MkExpErr(`[3]int: types differ.`,
				"Actual: [3]int, expected: [4]int"),
		},
		{
			ID:     MkID("types differ"),
			actVal: 3.14159,
			expVal: 42,
			ExpErr: MkExpErr(`float64: types differ.`,
				"Actual: float64, expected: int"),
		},
		{
			ID:     MkID("same val, bool"),
			actVal: true,
			expVal: true,
		},
		{
			ID:     MkID("vals differ, bool"),
			actVal: true,
			expVal: false,
			ExpErr: MkExpErr(`bool: bool values differ.`,
				"Actual: true, expected: false"),
		},
		{
			ID:     MkID("same val, int"),
			actVal: 42,
			expVal: 42,
		},
		{
			ID:     MkID("vals differ, int"),
			actVal: 42,
			expVal: 43,
			ExpErr: MkExpErr(`int: int values differ.`,
				"Actual: 42, expected: 43"),
		},
		{
			ID:     MkID("same val, uint"),
			actVal: uint(42),
			expVal: uint(42),
		},
		{
			ID:     MkID("vals differ, uint"),
			actVal: uint(42),
			expVal: uint(43),
			ExpErr: MkExpErr(`uint: uint values differ.`,
				"Actual: 42, expected: 43"),
		},
		{
			ID:     MkID("same val, float"),
			actVal: 3.14159,
			expVal: 3.14159,
		},
		{
			ID:     MkID("vals differ, float"),
			actVal: 3.14159,
			expVal: 4.14159,
			ExpErr: MkExpErr(`float64: float values differ.`,
				"Actual: 3.14159, expected: 4.14159"),
		},
		{
			ID:     MkID("same val, complex"),
			actVal: complex(1, 2),
			expVal: complex(1, 2),
		},
		{
			ID:     MkID("vals differ, complex"),
			actVal: complex(1, 2),
			expVal: complex(3, 4),
			ExpErr: MkExpErr(`complex128: complex values differ.`,
				"Actual: (1+2i), expected: (3+4i)"),
		},
		{
			ID:     MkID("same val, map"),
			actVal: map[string]any{"a": "A", "b": 42},
			expVal: map[string]any{"a": "A", "b": 42},
		},
		{
			ID:     MkID("map, act nil"),
			actVal: nilMap,
			expVal: map[string]any{},
		},
		{
			ID:     MkID("loopy map"),
			actVal: loopyMap,
			expVal: loopyMap,
		},
		{
			ID:     MkID("value diff by len, map"),
			actVal: map[string]any{"a": "A", "b": 42},
			expVal: map[string]any{"a": "A"},
			ExpErr: MkExpErr(
				`map[string]interface {}: map lengths differ.`,
				`Actual: 2, expected: 1`),
		},
		{
			ID:     MkID("value diff by keys, map"),
			actVal: map[string]any{"a": "A", "b": 42},
			expVal: map[string]any{"a": "A", "c": 42},
			ExpErr: MkExpErr(`map[string]interface {}[b]:` +
				` the expected value is invalid, the actual value is not`),
		},
		{
			ID:     MkID("value diff by value, map"),
			actVal: map[string]any{"a": "A", "b": 42},
			expVal: map[string]any{"a": "Not-A", "b": 42},
			ExpErr: MkExpErr(
				`map[string]interface {}[a]: strings differ.`,
				`Actual: "A", expected: "Not-A"`),
		},
		{
			ID:     MkID("value diff by type, map"),
			actVal: map[string]any{"a": "A", "b": 42},
			expVal: map[string]any{"a": 3.14159, "b": 42},
			ExpErr: MkExpErr(
				`map[string]interface {}[a]: types differ.`,
				"Actual: string, expected: float64"),
		},
		{
			ID:     MkID("same val, array"),
			actVal: [...]any{42, 3.14159, "Hello", "World", myFunc},
			expVal: [...]any{42, 3.14159, "Hello", "World", myFunc},
		},
		{
			ID:     MkID("loopy array"),
			actVal: loopyArray1,
			expVal: loopyArray2,
		},
		{
			ID:     MkID("value diff by value, array"),
			actVal: [...]any{42, 3.14159, "Hello", "World", myFunc},
			expVal: [...]any{1, 3.14159, "Hello", "World", myFunc},
			ExpErr: MkExpErr(
				`[5]interface {}[0]: int values differ.`,
				"Actual: 42, expected: 1"),
		},
		{
			ID:     MkID("value diff by type, array"),
			actVal: [...]any{42, 3.14159, "Hello", "World", myFunc},
			expVal: [...]any{1.2, 3.14159, "Hello", "World", myFunc},
			ExpErr: MkExpErr(
				`[5]interface {}[0]: types differ.`,
				"Actual: int, expected: float64"),
		},
		{
			ID:     MkID("same val, slice"),
			actVal: []any{42, 3.14159, "Hello", "World", myFunc},
			expVal: []any{42, 3.14159, "Hello", "World", myFunc},
		},
		{
			ID:     MkID("slice, act nil"),
			actVal: nilSlice,
			expVal: []any{},
		},
		{
			ID:     MkID("loopy slice"),
			actVal: loopySlice1,
			expVal: loopySlice2,
		},
		{
			ID:     MkID("value diff by length, slice"),
			actVal: []any{42, 3.14159, "Hello", "World", myFunc},
			expVal: []any{42, 3.14159, "Hello", "World"},
			ExpErr: MkExpErr(
				`[]interface {}: slice lengths differ.`,
				"Actual: 5, expected: 4"),
		},
		{
			ID:     MkID("value diff by value, slice"),
			actVal: []any{42, 3.14159, "Hello", "World", myFunc},
			expVal: []any{1, 3.14159, "Hello", "World", myFunc},
			ExpErr: MkExpErr(
				`[]interface {}[0]: int values differ.`,
				"Actual: 42, expected: 1"),
		},
		{
			ID:     MkID("value diff by type, slice"),
			actVal: []any{42, 3.14159, "Hello", "World", myFunc},
			expVal: []any{1.2, 3.14159, "Hello", "World", myFunc},
			ExpErr: MkExpErr(`[]interface {}[0]: types differ.`,
				"Actual: int, expected: float64"),
		},
		{
			ID:     MkID("same val, func"),
			actVal: myFunc,
			expVal: myFunc,
		},
		{
			ID:     MkID("vals differ, func"),
			actVal: myFunc,
			expVal: otherFunc,
			ExpErr: MkExpErr(`func() int: funcs differ.`,
				"Actual instance is not equal to expected"),
		},
		{
			ID:     MkID("same val, string"),
			actVal: "Hello",
			expVal: "Hello",
		},
		{
			ID:     MkID("vals differ, string"),
			actVal: "Hello",
			expVal: "Goodbye",
			ExpErr: MkExpErr(`string: strings differ.`,
				`Actual: "Hello", expected: "Goodbye"`),
		},
		{
			ID:     MkID("same pointer, unsafePointer"),
			actVal: unsafe.Pointer(&i),
			expVal: unsafe.Pointer(&i),
		},
		{
			ID:     MkID("diff pointer, unsafePointer"),
			actVal: unsafe.Pointer(&i),
			expVal: unsafe.Pointer(&j),
			ExpErr: MkExpErr(`unsafe.Pointer: pointers differ`),
		},
		{
			ID:     MkID("same pointer, uintptr"),
			actVal: uintptr(unsafe.Pointer(&i)),
			expVal: uintptr(unsafe.Pointer(&i)),
		},
		{
			ID:     MkID("diff pointer, uintptr"),
			actVal: uintptr(unsafe.Pointer(&i)),
			expVal: uintptr(unsafe.Pointer(&j)),
			ExpErr: MkExpErr(
				`uintptr: uintptr pointers differ`),
		},
		{
			ID:     MkID("same pointer, ptr"),
			actVal: &i,
			expVal: &i,
		},
		{
			ID:     MkID("diff pointer, same val, ptr"),
			actVal: &i,
			expVal: &j,
		},
		{
			ID:     MkID("diff pointer, diff value, ptr"),
			actVal: &i,
			expVal: &k,
			ExpErr: MkExpErr(`*int: int values differ.`,
				"Actual: 0, expected: 1"),
		},
		{
			ID:     MkID("same val, simple struct"),
			actVal: mssi42,
			expVal: mssi42,
		},
		{
			ID:     MkID("loopy struct"),
			actVal: msl1,
			expVal: msl2,
		},
		{
			ID:     MkID("vals differ, simple struct"),
			actVal: mssi42,
			expVal: mssi99,
			ExpErr: MkExpErr(
				`testhelper.myStructSimple.i: int values differ.`,
				"Actual: 42, expected: 99"),
		},
		{
			ID:     MkID("same val, nested, unnamed"),
			actVal: msnui42,
			expVal: msnui42,
		},
		{
			ID:     MkID("vals differ, nested, unnamed"),
			actVal: msnui42,
			expVal: msnui99,
			ExpErr: MkExpErr(
				"testhelper.myStructNestedUnnamed.myStructSimple.i:"+
					" int values differ.",
				"Actual: 42, expected: 99"),
		},
		{
			ID:     MkID("vals differ, ignored, nested, unnamed"),
			actVal: msnui42,
			expVal: msnui99,
			ignore: [][]string{{"myStructSimple", "i"}},
		},
		{
			ID:     MkID("same val, nested, named"),
			actVal: msnni42,
			expVal: msnni42,
		},
		{
			ID:     MkID("vals differ, nested, named"),
			actVal: msnni42,
			expVal: msnni99,
			ExpErr: MkExpErr(
				"testhelper.myStructNestedNamed.mss.i:"+
					" int values differ.",
				"Actual: 42, expected: 99"),
		},
		{
			ID:     MkID("vals differ, nested, named"),
			actVal: msnni42,
			expVal: msnni99,
			ExpErr: MkExpErr(
				`testhelper.myStructNestedNamed.mss.i: int values differ.`,
				"Actual: 42, expected: 99"),
		},
		{
			ID:     MkID("vals differ, other ignored, nested, named"),
			actVal: msnni42,
			expVal: msnni99,
			ignore: [][]string{{"mss", "f"}},
			ExpErr: MkExpErr(
				`testhelper.myStructNestedNamed.mss.i: int values differ.`,
				"Actual: 42, expected: 99"),
		},
		{
			ID:     MkID("vals differ, ignored, nested, named"),
			actVal: msnni42,
			expVal: msnni99,
			ignore: [][]string{{"mss", "i"}},
		},
		{
			ID:     MkID("chan, same val"),
			actVal: chan1,
			expVal: chan1,
		},
		{
			ID:     MkID("chan, vals differ"),
			actVal: chan1,
			expVal: chan2,
			ExpErr: MkExpErr(`chan bool: chans differ.`,
				`Actual instance is not equal to expected`),
		},
		{
			ID:     MkID("chan, vals differ, act nil"),
			actVal: nilChan,
			expVal: chan2,
			ExpErr: MkExpErr(`chan bool: chans differ.`,
				`Actual instance is not equal to expected`),
		},
		{
			ID:     MkID("chan, vals differ, exp nil"),
			actVal: chan1,
			expVal: nilChan,
			ExpErr: MkExpErr(`chan bool: chans differ.`,
				`Actual instance is not equal to expected`),
		},
	}

	for _, tc := range testCases {
		err := cmpAnyVals(tc.actVal, tc.expVal, tc.ignore...)
		CheckExpErr(t, err, tc)
	}
}
