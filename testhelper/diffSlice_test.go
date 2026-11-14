package testhelper_test

import (
	"testing"

	"github.com/nickwells/testhelper.mod/v2/testhelper"
)

const diffSliceIntro = "    diffSlice_test.go:99: "

func TestDiffSlice(t *testing.T) {
	testCases := []struct {
		testhelper.ID
		actVal     []int
		expVal     []int
		expDiff    bool
		expTestLog string
		expFailed  bool
		expFatal   bool
	}{
		{
			ID:     testhelper.MkID("two slices-identical"),
			actVal: []int{1, 2, 3, 4},
			expVal: []int{1, 2, 3, 4},
		},
		{
			ID:      testhelper.MkID("two slices-same length-diff values"),
			actVal:  []int{1, 2, 3, 4},
			expVal:  []int{1, 0, 3, 4},
			expDiff: true,
			expTestLog: diffSliceIntro + "id\n" +
				diffSliceIntro + "\t: expected val [1]: 0\n" +
				diffSliceIntro + "\t:   actual val [1]: 2\n" +
				diffSliceIntro + "\t: 1 difference found\n" +
				diffSliceIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("two slices-same length-2 diff values"),
			actVal:  []int{1, 2, 3, 4},
			expVal:  []int{1, 0, 0, 4},
			expDiff: true,
			expTestLog: diffSliceIntro + "id\n" +
				diffSliceIntro + "\t: expected val [1]: 0\n" +
				diffSliceIntro + "\t:   actual val [1]: 2\n" +
				diffSliceIntro + "\t: expected val [2]: 0\n" +
				diffSliceIntro + "\t:   actual val [2]: 3\n" +
				diffSliceIntro + "\t: 2 differences found\n" +
				diffSliceIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("two slices-act longer than exp"),
			actVal:  []int{1, 2, 3, 4, 5},
			expVal:  []int{1, 2, 3, 4},
			expDiff: true,
			expTestLog: diffSliceIntro + "id\n" +
				diffSliceIntro + "\t: expected val length: 4\n" +
				diffSliceIntro + "\t:   actual val length: 5\n" +
				diffSliceIntro + "\t:                diff: 1\n" +
				diffSliceIntro + "\t: 1 extra value\n" +
				diffSliceIntro + "\t: val [4]: 5\n" +
				diffSliceIntro + "\t: 2 differences found\n" +
				diffSliceIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("two slices-exp longer than act"),
			actVal:  []int{1, 2, 3, 4},
			expVal:  []int{1, 2, 3, 4, 5},
			expDiff: true,
			expTestLog: diffSliceIntro + "id\n" +
				diffSliceIntro + "\t: expected val length: 5\n" +
				diffSliceIntro + "\t:   actual val length: 4\n" +
				diffSliceIntro + "\t:                diff: 1\n" +
				diffSliceIntro + "\t: 1 missing value\n" +
				diffSliceIntro + "\t: val [4]: 5\n" +
				diffSliceIntro + "\t: 2 differences found\n" +
				diffSliceIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("two slices-exp longer by 5 entries"),
			actVal:  []int{1, 2, 3, 4},
			expVal:  []int{1, 2, 3, 4, 5, 6, 7, 8, 9},
			expDiff: true,
			expTestLog: diffSliceIntro + "id\n" +
				diffSliceIntro + "\t: expected val length: 9\n" +
				diffSliceIntro + "\t:   actual val length: 4\n" +
				diffSliceIntro + "\t:                diff: 5\n" +
				diffSliceIntro + "\t: 5 missing values\n" +
				diffSliceIntro + "\t: val [4]: 5\n" +
				diffSliceIntro + "\t: val [5]: 6\n" +
				diffSliceIntro + "\t: val [6]: 7\n" +
				diffSliceIntro + "\t: val [7]: 8\n" +
				diffSliceIntro +
				"\t: further differences will not be shown ...\n" +
				diffSliceIntro + "\t: 6 differences found\n" +
				diffSliceIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
		{
			ID:      testhelper.MkID("two slices-exp differs from act"),
			actVal:  []int{1, 2, 3, 4, 5, 6, 7, 8},
			expVal:  []int{2, 3, 4, 5, 6, 7, 8, 9},
			expDiff: true,
			expTestLog: diffSliceIntro + "id\n" +
				diffSliceIntro + "\t: expected val [0]: 2\n" +
				diffSliceIntro + "\t:   actual val [0]: 1\n" +
				diffSliceIntro + "\t: expected val [1]: 3\n" +
				diffSliceIntro + "\t:   actual val [1]: 2\n" +
				diffSliceIntro + "\t: expected val [2]: 4\n" +
				diffSliceIntro + "\t:   actual val [2]: 3\n" +
				diffSliceIntro + "\t: expected val [3]: 5\n" +
				diffSliceIntro + "\t:   actual val [3]: 4\n" +
				diffSliceIntro + "\t: expected val [4]: 6\n" +
				diffSliceIntro + "\t:   actual val [4]: 5\n" +
				diffSliceIntro +
				"\t: further differences will not be shown ...\n" +
				diffSliceIntro + "\t: 8 differences found\n" +
				diffSliceIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			diff := testhelper.DiffSlice(mt, "id", "val", tc.actVal, tc.expVal)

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

func TestDiffSliceFloat(t *testing.T) {
	testCases := []struct {
		testhelper.ID
		actVal     []float64
		expVal     []float64
		epsilon    float64
		expDiff    bool
		expTestLog string
		expFailed  bool
		expFatal   bool
	}{
		{
			ID:     testhelper.MkID("two slices-identical, epsilon = 0.0"),
			actVal: []float64{0.1, 0.2, 0.3, 0.4},
			expVal: []float64{0.1, 0.2, 0.3, 0.4},
		},
		{
			ID:      testhelper.MkID("two slices-diff values-epsilon=0.11"),
			actVal:  []float64{0.1, 0.2, 0.3, 0.4},
			expVal:  []float64{0.1, 0.1, 0.1, 0.4},
			epsilon: 0.11,
			expDiff: true,
			expTestLog: diffSliceIntro + "id\n" +
				diffSliceIntro + "\t: expected val [2]: 0.1\n" +
				diffSliceIntro + "\t:   actual val [2]: 0.3\n" +
				diffSliceIntro + "\t:             diff: 0.2\n" +
				diffSliceIntro + "\t: 1 difference found\n" +
				diffSliceIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			diff := testhelper.DiffSliceFloat(mt, "id", "val",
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

func TestDiffSliceInt(t *testing.T) {
	testCases := []struct {
		testhelper.ID
		actVal     []int
		expVal     []int
		expDiff    bool
		expTestLog string
		expFailed  bool
		expFatal   bool
	}{
		{
			ID:     testhelper.MkID("two slices-identical"),
			actVal: []int{1, 2, 3, 4},
			expVal: []int{1, 2, 3, 4},
		},
		{
			ID:      testhelper.MkID("two slices-diff values"),
			actVal:  []int{1, 2, 3, 4},
			expVal:  []int{1, 1, 3, 4},
			expDiff: true,
			expTestLog: diffSliceIntro + "id\n" +
				diffSliceIntro + "\t: expected val [1]: 1\n" +
				diffSliceIntro + "\t:   actual val [1]: 2\n" +
				diffSliceIntro + "\t:             diff: 1\n" +
				diffSliceIntro + "\t: 1 difference found\n" +
				diffSliceIntro + "\t: val is incorrect\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			diff := testhelper.DiffSliceInt(mt, "id", "val",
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
