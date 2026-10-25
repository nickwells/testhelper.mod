package testhelper

import (
	"fmt"
	"testing"

	"golang.org/x/exp/constraints"
)

// MaxReportedDiffs is the maximum number of differences that will be
// shown when comparing slices using [DiffSlice], [DiffFloatSlice] or
// [DiffStringSlice]. If there are more differences then an elipsis (...)
// is printed and any remaining differences are suppressed.
const MaxReportedDiffs = 5

// reportDiffCount reports the number of differences found
func reportDiffCount(t *testing.T, name string, diffCount int) {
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
func reportLengthDiff(t *testing.T, name string, act, exp int) {
	t.Helper()

	if act != exp {
		diff := act - exp
		if diff < 0 {
			diff *= -1
		}

		expNameLen := len(name) + len("expected") + 1

		t.Logf("\t: Lengths differ: expected %s: %4d\n", name, exp)
		t.Logf("\t:                   actual %s: %4d\n", name, act)
		t.Logf("\t:                 %*s: %4d\n", expNameLen, "diff", diff)
	}
}

// diffCountIncr increments the given diffCount, checks if it is then equal
// to 1 and if so it writes the given id to the testing log. Then it checks
// if the new diffCount is one greater than the maximum number that will be
// reported; if so it writes an entry to the testing log showing that
// remaining differences will be suppressed.
//
// It returns the incremented diffCount.
func diffCountIncr(t *testing.T, id string, diffCount int) int {
	t.Helper()

	diffCount++
	if diffCount == 1 {
		t.Log(id)
	}

	if diffCount == (MaxReportedDiffs + 1) {
		t.Log("\t: more differences not shown ...")
	}

	return diffCount
}

// reportMissingOrExtraVals ranges over the vals slice and reports any
// entries with an index greater than commonEntries. It returns the new
// diffCount.
func reportMissingOrExtraVals[T any](
	t *testing.T,
	id, name string,
	act, exp []T,
	diffCount, commonEntries int,
	valFmt string,
) int {
	t.Helper()

	vals := act
	missingOrExtra := "extra"

	rangeCount := len(vals) - commonEntries
	if rangeCount <= 0 {
		vals = exp
		missingOrExtra = "missing"
	}

	rangeCount = len(vals) - commonEntries
	if rangeCount <= 0 {
		return diffCount
	}

	logFmt := "\t: %d %s values"
	if rangeCount == 1 {
		logFmt = "\t: %d %s value"
	}

	t.Logf(logFmt, rangeCount, missingOrExtra)

	logFmt = "\t: %s [%d]: " + valFmt + "\n"

	for i := range rangeCount {
		diffCount = diffCountIncr(t, id, diffCount)

		if diffCount > MaxReportedDiffs {
			diffCount += rangeCount - i - 1
			break
		}

		idx := commonEntries + i
		expV := vals[idx]

		t.Logf(logFmt, name, idx, expV)
	}

	return diffCount
}

// cmpSliceLengths compares the supplied lengths and if they differ it
// increments the difference count and reports the length difference. It
// returns the new diffCount.
func cmpSliceLengths(t *testing.T, id, name string, act, exp int) int {
	t.Helper()

	diffCount := 0

	if act != exp {
		diffCount = diffCountIncr(t, id, diffCount)
		reportLengthDiff(t, name, act, exp)
	}

	return diffCount
}

// diffAnySlice is a general slice difference reporting function. It takes
// the same parameters as the special slice difference checking functions but
// also takes parameters for determining equality, for reporting differences
// and the format to use when reporting extra or missing values. This allows
// a function wanting to check slices of floats, for instance, to use
// almostEqual(...) to detect equality rather than a generic equality
// operator. Similarly, string differences can be reported in a different way
// from int values.
func diffAnySlice[C comparable](
	t *testing.T,
	id, name string,
	act, exp []C,
	equals func(C, C) bool,
	reportDiff func(*testing.T, string, C, C),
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

			if diffCount > MaxReportedDiffs {
				continue
			}

			reportDiff(t, fmt.Sprintf("%s [%d]", name, i), actV, expV)
		}
	}

	diffCount = reportMissingOrExtraVals(t, id, name,
		act, exp, diffCount, commonEntries, valFmt)

	reportDiffCount(t, name, diffCount)

	return diffCount > 0
}

// DiffSlice compares the actual against the expected value and reports
// an error if they differ. At most [MaxReportedDiffs] are reported.
//
// It returns true if the actual and expected values differ, false otherwise.
//
// See also [DiffFloatSlice] and [DiffStringSlice].
func DiffSlice[C comparable](t *testing.T, id, name string, act, exp []C) bool {
	t.Helper()

	return diffAnySlice(t, id, name, act, exp,
		func(v1, v2 C) bool {
			return v1 == v2
		},
		func(t *testing.T, s string, actVal, expVal C) {
			t.Logf("\t: expected %s: %v\n", name, expVal)
			t.Logf("\t:   actual %s: %v\n", name, actVal)
		},
		"%v")
}

// DiffFloatSlice compares the actual against the expected value and reports
// an error if they differ. At most [MaxReportedDiffs] are reported. Note
// that each float value is compared to an accuracy of epsilon (if the
// difference between two values is less than epsilon they are taken to be
// the same).
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffFloatSlice[F constraints.Float](t *testing.T, id, name string,
	act, exp []F, epsilon F,
) bool {
	t.Helper()

	return diffAnySlice(t, id, name, act, exp,
		func(v1, v2 F) bool {
			return almostEqual(v1, v2, epsilon)
		},
		reportFloatDiff,
		"%5g")

}

// DiffIntSlice compares the actual against the expected value and reports
// an error if they differ. At most [MaxReportedDiffs] are reported.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffIntSlice[I constraints.Integer](t *testing.T, id, name string,
	act, exp []I,
) bool {
	t.Helper()

	return diffAnySlice(t, id, name, act, exp,
		func(v1, v2 I) bool {
			return v1 == v2
		},
		reportIntDiff,
		"%d")

}

// DiffStringSlice compares the actual against the expected value and reports
// an error if they differ. At most [MaxReportedDiffs] are reported.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffStringSlice[S ~string](t *testing.T, id, name string,
	act, exp []S,
) bool {
	t.Helper()

	return diffAnySlice(t, id, name, act, exp,
		func(v1, v2 S) bool {
			return v1 == v2
		},
		reportStringDiff,
		"%s")
}
