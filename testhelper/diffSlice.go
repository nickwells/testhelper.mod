package testhelper

import (
	"fmt"

	"golang.org/x/exp/constraints"
)

// maxReportedDiffs is the maximum number of differences that will be shown
// when comparing slices using [DiffSlice], [DiffSliceFloat] or
// [DiffSliceString]. If there are more differences then a message is printed
// indicating that further differences will not be shown and any remaining
// differences are suppressed.
const maxReportedDiffs = 5

// reportDiffCount reports the number of differences found
func reportDiffCount(t TI, name string, diffCount int) {
	t.Helper()

	if diffCount > 0 {
		diffStr := "differences"
		if diffCount == 1 {
			diffStr = "difference"
		}

		t.Logf("\t: %d %s found\n", diffCount, diffStr)
		t.Errorf("\t: %s is incorrect\n", name)
	}
}

// reportLengthDiff writes to the test log if the values differ, they are
// reported as being lengths
func reportLengthDiff(t TI, name string, act, exp int) {
	t.Helper()

	reportIntDiff(t, name+" length", act, exp)
}

// diffCountIncr increments the given diffCount, checks if it is then equal
// to 1 and if so it writes the given id to the testing log. Then it checks
// if the new diffCount is one greater than the maximum number that will be
// reported; if so it writes an entry to the testing log showing that
// remaining differences will be suppressed.
//
// It returns the incremented diffCount.
func diffCountIncr(t TI, id string, diffCount int) int {
	t.Helper()

	diffCount++
	if diffCount == 1 {
		t.Log(id)
	}

	if diffCount == (maxReportedDiffs + 1) {
		t.Log("\t: further differences will not be shown ...")
	}

	return diffCount
}

// reportExtraVals ranges over the extra entries at the end of the longer of
// the two slkices slice and reports them to the test log. It returns the new
// diffCount.
func reportExtraVals[T any](
	t TI,
	id string,
	act, exp []T,
	diffCount int,
	valFmt string,
) int {
	t.Helper()

	startIdx := min(len(act), len(exp))
	vals := act
	missingOrExtra := "extra"

	if len(exp) > len(act) {
		vals = exp
		missingOrExtra = "missing"
	}

	rangeCount := len(vals) - startIdx

	if rangeCount == 1 {
		t.Logf("\t: %d %s value", rangeCount, missingOrExtra)
	} else {
		t.Logf("\t: %d %s values", rangeCount, missingOrExtra)
	}

	valFmt = "\t\t" + valFmt

	for i := range rangeCount {
		diffCount = diffCountIncr(t, id, diffCount)

		if diffCount > maxReportedDiffs {
			diffCount += rangeCount - i - 1
			break
		}

		t.Logf(valFmt, vals[startIdx+i])
	}

	return diffCount
}

// cmpSliceLengths compares the supplied lengths and if they differ it
// increments the difference count and reports the length difference. It
// returns the new diffCount.
func cmpSliceLengths(t TI, id, name string, act, exp int) int {
	t.Helper()

	diffCount := 0

	if act != exp {
		diffCount = diffCountIncr(t, id, diffCount)
		reportLengthDiff(t, name, act, exp)
	}

	return diffCount
}

// TemplateDiffSlice is a general slice difference reporting function. It takes
// the same parameters as the special slice difference checking functions but
// also takes parameters for determining equality, for reporting differences
// and the format to use when reporting extra or missing values. This allows
// a function wanting to check slices of floats, for instance, to use
// almostEqual(...) to detect equality rather than a generic equality
// operator. Similarly, string differences can be reported in a different way
// from int values.
func TemplateDiffSlice[C comparable](
	t TI,
	id, name string,
	act, exp []C,
	equals func(C, C) bool,
	reportDiff func(TI, string, C, C),
	valFmt string,
) bool {
	t.Helper()

	diffCount := cmpSliceLengths(t, id, name, len(act), len(exp))

	commonEntries := min(len(act), len(exp))

	for i := range commonEntries {
		actV := act[i]
		expV := exp[i]

		if !equals(actV, expV) {
			diffCount = diffCountIncr(t, id, diffCount)

			if diffCount > maxReportedDiffs {
				continue
			}

			reportDiff(t, fmt.Sprintf("%s [%d]", name, i), actV, expV)
		}
	}

	if len(act) != len(exp) {
		diffCount = reportExtraVals(t, id, act, exp, diffCount, valFmt)
	}

	reportDiffCount(t, name, diffCount)

	return diffCount > 0
}

// DiffSlice compares the actual against the expected value and reports an
// error if they differ. The first parameter should be a testing.T pointer.
//
// It returns true if the actual and expected values differ, false otherwise.
//
// See also [DiffSliceFloat] and [DiffSliceString].
func DiffSlice[C comparable](t TI, id, name string, act, exp []C) bool {
	t.Helper()

	return TemplateDiffSlice(t,
		id, name,
		act, exp,
		stdEquals, stdReportDiff, "%v")
}

// DiffSliceFloat compares the actual against the expected value and reports
// an error if they differ. Note that each float value is compared to an
// accuracy of epsilon (if the difference between two values is less than
// epsilon they are taken to be the same). The first parameter should be a
// testing.T pointer.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffSliceFloat[F constraints.Float](t TI, id, name string,
	act, exp []F, epsilon F,
) bool {
	t.Helper()

	return TemplateDiffSlice(t,
		id, name,
		act, exp,
		func(v1, v2 F) bool { return almostEqual(v1, v2, epsilon) },
		reportFloatDiff,
		"%5g")
}

// DiffSliceInt compares the actual against the expected value and reports an
// error if they differ. The first parameter should be a testing.T pointer.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffSliceInt[I constraints.Integer](t TI, id, name string, act, exp []I,
) bool {
	t.Helper()

	return TemplateDiffSlice(t,
		id, name,
		act, exp,
		stdEquals, reportIntDiff, "%d")
}

// DiffSliceString compares the actual against the expected value and reports
// an error if they differ. The first parameter should be a testing.T
// pointer.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffSliceString[S ~string](t TI, id, name string, act, exp []S) bool {
	t.Helper()

	return TemplateDiffSlice(t, id, name, act, exp,
		stdEquals, reportStringDiff, "%s")
}
