package testhelper

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"golang.org/x/exp/constraints"
)

// almostEqual returns true if a and b are within epsilon of one
// another. Copied from github.com/nickwells/mathutil.mod/mathutil.
// Note that the epsilon value is forced to a positive value.
func almostEqual[T constraints.Float](a, b, epsilon T) bool {
	if a == b {
		return true
	}

	return math.Abs(float64(a-b)) < math.Abs(float64(epsilon))
}

// reportFloatDiff reports the difference between two float values.
func reportFloatDiff[T constraints.Float](t *testing.T, name string,
	act, exp T,
) {
	t.Helper()

	t.Logf("\t: expected %s: %.6g\n", name, exp)
	t.Logf("\t:   actual %s: %.6g\n", name, act)

	charCnt := len(name) + len("expected") + 1
	t.Logf("\t: %*s: %.6g\n", charCnt, "diff", math.Abs(float64(act-exp)))
}

// DiffFloat compares the actual against the expected value and reports an
// error if they differ by more than epsilon.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffFloat[T constraints.Float](t *testing.T, id, name string,
	act, exp, epsilon T,
) bool {
	t.Helper()

	if !almostEqual(act, exp, epsilon) {
		t.Log(id)
		reportFloatDiff(t, name, act, exp)
		t.Errorf("\t: %s is incorrect\n", name)

		return true
	}

	return false
}

// intTypeHasStringer checks to see if the Integer type of 'v' has a Stringer
// method and returns true if so.
func intTypeHasStringer[T constraints.Integer](v T) bool {
	s := fmt.Sprint(v)
	i := fmt.Sprintf("%d", v)

	return s != i
}

// intDigits returns the maximum digits needed to display the values given
func intDigits[T constraints.Integer](v1, v2 T) int {
	v1S := fmt.Sprintf("%d", v1)
	v2S := fmt.Sprintf("%d", v2)

	return max(len(v1S), len(v2S))
}

// reportIntDiff reports the difference between two integers
func reportIntDiff[T constraints.Integer](t *testing.T, name string,
	act, exp T) {
	t.Helper()

	var sAct, sExp string
	if intTypeHasStringer(act) {
		sAct = ` ("` + fmt.Sprint(act) + `")`
		sExp = ` ("` + fmt.Sprint(exp) + `")`
	}
	digits := intDigits(act, exp)

	t.Logf("\t: expected %s: %*d%s\n", name, digits, exp, sExp)
	t.Logf("\t:   actual %s: %*d%s\n", name, digits, act, sAct)

	charCnt := len(name) + len("expected") + 1

	var diff T // T can be unsigned

	if act > exp {
		diff = act - exp
	} else {
		diff = exp - act
	}

	t.Logf("\t: %*s: %*d\n", charCnt, "diff", digits, diff)
}

// DiffInt compares the actual against the expected value and reports an
// error if they differ.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffInt[T constraints.Integer](t *testing.T, id, name string,
	act, exp T,
) bool {
	t.Helper()

	if act != exp {
		t.Log(id)
		reportIntDiff(t, name, act, exp)
		t.Errorf("\t: %s is incorrect\n", name)

		return true
	}

	return false
}

// runesFirstDiff returns the index of the first differing rune between actRunes
// and expRunes.
func runesFirstDiff(actRunes, expRunes []rune) int {
	for i, r := range actRunes {
		if i >= len(expRunes) {
			return i
		}

		if r != expRunes[i] {
			return i
		}
	}

	return len(actRunes)
}

// reportStringDiff reports the difference between two strings.
func reportStringDiff[S ~string](t *testing.T, name string, act, exp S) {
	t.Helper()

	const (
		missing    = "..."
		contextLen = 25
	)

	actRunes := []rune(act)
	expRunes := []rune(exp)

	firstDiff := runesFirstDiff(actRunes, expRunes)

	startRune := firstDiff - contextLen
	endRune := firstDiff + contextLen
	prefix := missing
	actEnd, actSuffix := len(actRunes), ""
	expEnd, expSuffix := len(expRunes), ""

	if startRune <= 0 {
		endRune -= startRune // start is negative so we add to the end
		startRune = 0
		prefix = ""
	}

	if endRune < (actEnd - len(missing)) {
		actEnd = endRune
		actSuffix = missing
	}

	if endRune < (expEnd - len(missing)) {
		expEnd = endRune
		expSuffix = missing
	}

	expShowStr := prefix + string(expRunes[startRune:expEnd]) + expSuffix
	actShowStr := prefix + string(actRunes[startRune:actEnd]) + actSuffix

	expExtra := fmt.Sprintf("diff @ %d", firstDiff)
	actExtra := fmt.Sprintf("%*s", len(expExtra), "")

	if len(act) != len(exp) {
		expExtra += fmt.Sprintf(", length: %d", len(exp))
		diff := len(act) - len(exp)
		actExtra += fmt.Sprintf("  length: %d [%+d]", len(act), diff)
	}

	exl := max(len(expExtra), len(actExtra))

	t.Logf("\t: expected %s: %-*s: %q\n", name, exl, expExtra, expShowStr)
	t.Logf("\t:   actual %s: %-*s: %q\n", name, exl, actExtra, actShowStr)
}

// DiffString compares the actual against the expected value and reports an
// error if they differ. It reports errors giving the character number of the
// first difference.
//
// See also [DiffMultiLineString]
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffString[S ~string](t *testing.T, id, name string, act, exp S) bool {
	t.Helper()

	if act != exp {
		t.Log(id)
		reportStringDiff(t, name, act, exp)
		t.Errorf("\t: %s is incorrect", name)

		return true
	}

	return false
}

// DiffMultiLineString compares the actual against the expected value and
// reports an error if they differ. It reports errors giving the line number
// of the first difference. Differences within the line are reported as for
// DiffString.
//
// See also [DiffString]
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffMultiLineString[S ~string](
	t *testing.T, id, name string, act, exp S,
) bool {
	t.Helper()

	if act != exp {
		return DiffStringSlice(t,
			id, name,
			strings.Split(string(act), "\n"),
			strings.Split(string(exp), "\n"))
	}

	return false
}

// DiffStringer compares the actual against the expected value and reports an
// error if they differ. It will report them as different if one is nil or
// has a nil value and the other isn't/doesn't or if they are both non-nil
// and the string values differ.
//
// Note that this cannot be used for fmt.Stringer types which have an
// underlying int or float type as these will cause a panic when the IsNil
// checks are performed. This is a consequence of the reflect library
// behaviour.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffStringer(t *testing.T, id, name string, actS, expS fmt.Stringer) bool {
	t.Helper()

	actIsNil := actS == nil || reflect.ValueOf(actS).IsNil()
	expIsNil := expS == nil || reflect.ValueOf(expS).IsNil()

	if actIsNil && expIsNil {
		return false
	}

	if actIsNil {
		t.Log(id)
		t.Logf("\t: expected %s is non-nil\n", name)
		t.Logf("\t:   actual %s is nil\n", name)
		t.Errorf("\t: %s is incorrect\n", name)

		return true
	}

	if expIsNil {
		t.Log(id)
		t.Logf("\t: expected %s is nil\n", name)
		t.Logf("\t:   actual %s is non-nil\n", name)
		t.Errorf("\t: %s is incorrect\n", name)

		return true
	}

	return DiffString(t, id, name, actS.String(), expS.String())
}

// DiffBool compares the actual against the expected value and reports an
// error if they differ.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffBool(t *testing.T, id, name string, act, exp bool) bool {
	t.Helper()

	if act != exp {
		t.Log(id)
		t.Logf("\t: expected %s: %v\n", name, exp)
		t.Logf("\t:   actual %s: %v\n", name, act)
		t.Errorf("\t: %s is incorrect\n", name)

		return true
	}

	return false
}

// DiffTime compares the actual against the expected value and reports an
// error if they differ.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffTime(t *testing.T, id, name string, act, exp time.Time) bool {
	t.Helper()

	if d := act.Sub(exp); d != 0 {
		t.Log(id)
		t.Logf("\t: expected %s: %v\n", name, exp)
		t.Logf("\t:   actual %s: %v\n", name, act)
		charCnt := len(name) + len("expected") + 1
		t.Logf("\t: %*s: %v\n", charCnt, "diff", d)
		t.Errorf("\t: %s is incorrect\n", name)

		return true
	}

	return false
}

// DiffTimeApprox compares the actual against the expected value and reports
// an error if they differ by more that the epsilon Duration. Note that the
// epsilon value should be a positive duration, greater than zero.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffTimeApprox(t *testing.T,
	id, name string,
	act, exp time.Time, epsilon time.Duration,
) bool {
	t.Helper()

	d := act.Sub(exp)

	if d < 0 {
		d *= -1
	}

	if d > epsilon {
		t.Log(id)
		t.Logf("\t: expected %s: %v\n", name, exp)
		t.Logf("\t:   actual %s: %v\n", name, act)
		t.Logf("\t: difference: %v is greater than epsilon(%v)\n", d, epsilon)
		t.Errorf("\t: %s is incorrect\n", name)

		return true
	}

	return false
}

// DiffErr compares the actual against the expected value and reports an
// error if they differ. Note that it compares the string representation and
// not the error type so there might be a mismatch.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffErr(t *testing.T, id, name string, act, exp error) bool {
	t.Helper()

	if act == nil && exp == nil {
		return false
	}

	if act == nil && exp != nil ||
		act != nil && exp == nil ||
		act.Error() != exp.Error() {
		t.Log(id)
		t.Logf("\t: expected %s: %v\n", name, exp)
		t.Logf("\t:   actual %s: %v\n", name, act)
		t.Errorf("\t: %s is incorrect\n", name)

		return true
	}

	return false
}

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
// the same)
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
	report func(*testing.T, string, C, C),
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

			report(t, fmt.Sprintf("%s [%d]", name, i), actV, expV)
		}
	}

	diffCount = reportMissingOrExtraVals(t, id, name,
		act, exp, diffCount, commonEntries, valFmt)

	reportDiffCount(t, name, diffCount)

	return diffCount > 0
}
