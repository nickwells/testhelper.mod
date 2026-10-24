package testhelper

import (
	"errors"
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
	t.Errorf("\t: %s is incorrect\n", name)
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

// DiffInt compares the actual against the expected value and reports an
// error if they differ.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffInt[T constraints.Integer](t *testing.T, id, name string,
	act, exp T,
) bool {
	t.Helper()

	if act != exp {
		var sAct, sExp string
		if intTypeHasStringer(act) {
			sAct = ` ("` + fmt.Sprint(act) + `")`
			sExp = ` ("` + fmt.Sprint(exp) + `")`
		}

		t.Log(id)
		t.Logf("\t: expected %s: %5d%s\n", name, exp, sExp)
		t.Logf("\t:   actual %s: %5d%s\n", name, act, sAct)
		charCnt := len(name) + len("expected") + 1
		t.Logf("\t: %*s: %5d\n", charCnt, "diff",
			int64(math.Abs(float64(act-exp))))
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

	actRunes := []rune(act)
	expRunes := []rune(exp)

	reportLengthDiff(t, name, len(actRunes), len(expRunes))

	firstDiff := runesFirstDiff(actRunes, expRunes)

	const contextLen = 25

	startRune := firstDiff - contextLen
	endRune := firstDiff + contextLen
	prefix := "..."
	actEnd, actSuffix := len(actRunes), ""
	expEnd, expSuffix := len(expRunes), ""

	if startRune <= 0 {
		endRune -= startRune // start is negative so we add to the end
		startRune = 0
		prefix = ""
	}

	if endRune < actEnd {
		actEnd = endRune
		actSuffix = "..."
	}

	if endRune < expEnd {
		expEnd = endRune
		expSuffix = "..."
	}

	t.Logf("\t: expected %s: %q\n",
		name,
		prefix+string(expRunes[startRune:expEnd])+expSuffix)
	t.Logf("\t:   actual %s: %q\n",
		name,
		prefix+string(actRunes[startRune:actEnd])+actSuffix)

	t.Logf("\t: first difference is at rune %d\n", firstDiff)
	t.Errorf("\t: %s is incorrect\n", name)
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

		return true
	}

	return false
}

// linesFirstDiff returns the line number of the first difference
// between the two slices of lines.
func linesFirstDiff(actLines, expLines []string) int {
	for i, r := range actLines {
		if i >= len(expLines) {
			return i
		}

		if r != expLines[i] {
			return i
		}
	}

	return len(actLines)
}

// detectNewlineOnlyDiffs returns a non-nil error if the lengths of the two
// sets of lines differ by just one line and the last entry in either set is
// the empty string
func detectNewlineOnlyDiffs(actLines, expLines []string) error {
	if len(expLines) == len(actLines)+1 {
		if expLines[len(expLines)-1] == "" {
			return errors.New("newline missing at the end of actual results")
		}
	}

	if len(actLines) == len(expLines)+1 {
		if actLines[len(actLines)-1] == "" {
			return errors.New("extra newline at the end of actual results")
		}
	}

	return nil
}

// hasTrailingNewline returns true if the last string in the slice is an
// empty string, false otherwise. An empty slice yields false.
//
// Note that splitting a string on newlines will give an empty string at the
// end if there is a trailing newline.
func hasTrailingNewline(lines []string) bool {
	ll := len(lines)

	if ll == 0 {
		return false
	}

	return lines[ll-1] == ""
}

// adjustLineCounts checks the line sets for missing terminal new lines and
// returns the difference in adjusted line counts and a description of the
// differences.
func adjustLineCounts(actLines, expLines []string) (int, string) {
	actCount := len(actLines)
	expCount := len(expLines)
	desc := ""

	if hasTrailingNewline(actLines) && !hasTrailingNewline(expLines) {
		expCount++
		desc = ", actual ends with a newline, expected doesn't"
	}

	if hasTrailingNewline(expLines) && !hasTrailingNewline(actLines) {
		actCount++
		desc = ", expected ends with a newline, actual doesn't"
	}

	return expCount - actCount, desc
}

// firstDiffAfter checks to see if the first difference is at the end of the
// set of passed lines
func firstDiffAfter(firstDiff int, lines []string) bool {
	if firstDiff == len(lines) {
		return true
	}

	return hasTrailingNewline(lines) && firstDiff+1 == len(lines)
}

// diffIsMissingLines returns a non-nil error if the first difference is
// either at the end of the actual lines or the expected lines.
func diffIsMissingLines(firstDiff int, actLines, expLines []string) error {
	lineCountDiff, extra := adjustLineCounts(actLines, expLines)

	if lineCountDiff == 0 {
		if extra != "" {
			return errors.New("newline differences" + extra)
		}

		return nil
	}

	if firstDiffAfter(firstDiff, actLines) && lineCountDiff > 0 {
		if lineCountDiff == 1 {
			return fmt.Errorf("one more line expected at end%s", extra)
		}

		return fmt.Errorf("%d more lines expected%s at end",
			lineCountDiff, extra)
	}

	if firstDiffAfter(firstDiff, expLines) && lineCountDiff < 0 {
		if lineCountDiff == -1 {
			return fmt.Errorf("one unexpected line at end%s", extra)
		}

		return fmt.Errorf("%d unexpected lines%s at end",
			-lineCountDiff, extra)
	}

	return nil
}

// reportMultiLineStringDiff reports the difference between two multi-line
// strings.
func reportMultiLineStringDiff[S ~string](
	t *testing.T, name string, act, exp S,
) {
	t.Helper()

	actLines := strings.Split(string(act), "\n")
	expLines := strings.Split(string(exp), "\n")

	if len(expLines) != len(actLines) {
		diff := len(actLines) - len(expLines)
		if diff < 0 {
			diff *= -1
		}

		t.Logf("\t: line counts differ: expected %s: %4d\n",
			name, len(expLines))
		t.Logf("\t:                       actual %s: %4d\n",
			name, len(actLines))
		t.Logf("\t:                     %*s: %4d\n",
			len(name)+len("expected")+1, "diff", diff)

		if err := detectNewlineOnlyDiffs(actLines, expLines); err != nil {
			t.Logf("\t: %s", err)
		}
	}

	firstDiff := linesFirstDiff(actLines, expLines)

	if err := diffIsMissingLines(firstDiff, actLines, expLines); err != nil {
		t.Logf("\t: %s", err)
		t.Errorf("\t: %s is incorrect\n", name)

		return
	}

	reportStringDiff(t,
		fmt.Sprintf("%s: line %d", name, firstDiff+1),
		actLines[firstDiff],
		expLines[firstDiff])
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
		t.Log(id)
		reportMultiLineStringDiff(t, name, act, exp)

		return true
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
	vals []T,
	diffCount, commonEntries int,
	missingOrExtra, valFmt string,
) int {
	t.Helper()

	rangeCount := len(vals) - commonEntries
	if rangeCount <= 0 {
		return diffCount
	}

	t.Logf("\t: %d %s values", rangeCount, missingOrExtra)

	logFmt := "\t: %s [%d]: " + valFmt + "\n"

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

// DiffSlice compares the actual against the expected value and reports
// an error if they differ. At most [MaxReportedDiffs] are reported.
//
// It returns true if the actual and expected values differ, false otherwise.
//
// See also [DiffFloatSlice] and [DiffStringSlice].
func DiffSlice[C comparable](t *testing.T, id, name string, act, exp []C) bool {
	t.Helper()

	diffCount := 0

	if len(act) != len(exp) {
		t.Log(id)
		reportLengthDiff(t, name, len(act), len(exp))

		diffCount++
	}

	commonEntries := min(len(act), len(exp))

	for i := range commonEntries {
		actV := act[i]
		expV := exp[i]

		if actV != expV {
			diffCount = diffCountIncr(t, id, diffCount)

			if diffCount > MaxReportedDiffs {
				continue
			}

			t.Logf("\t: expected %s [%d]: %v\n", name, i, expV)
			t.Logf("\t:   actual %s [%d]: %v\n", name, i, actV)
		}
	}

	diffCount = reportMissingOrExtraVals(t, id, name,
		exp, diffCount, commonEntries,
		"missing", "%v")

	diffCount = reportMissingOrExtraVals(t, id, name,
		act, diffCount, commonEntries,
		"extra", "%v")

	reportDiffCount(t, name, diffCount)

	return diffCount > 0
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

	diffCount := 0

	if len(act) != len(exp) {
		t.Log(id)
		reportLengthDiff(t, name, len(act), len(exp))

		diffCount++
	}

	commonEntries := min(len(act), len(exp))

	for i := range commonEntries {
		actV := act[i]
		expV := exp[i]

		if !almostEqual(actV, expV, epsilon) {
			diffCount = diffCountIncr(t, id, diffCount)

			if diffCount > MaxReportedDiffs {
				continue
			}

			reportFloatDiff(t, fmt.Sprintf("%s [%d]", name, i), actV, expV)
		}
	}

	diffCount = reportMissingOrExtraVals(t, id, name,
		exp, diffCount, commonEntries,
		"missing", "%5g")

	diffCount = reportMissingOrExtraVals(t, id, name,
		act, diffCount, commonEntries,
		"extra", "%5g")

	reportDiffCount(t, name, diffCount)

	return diffCount > 0
}

// DiffStringSlice compares the actual against the expected value and reports
// an error if they differ. At most [MaxReportedDiffs] are reported.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffStringSlice[S ~string](t *testing.T, id, name string,
	act, exp []S,
) bool {
	t.Helper()

	diffCount := 0

	if len(act) != len(exp) {
		t.Log(id)
		reportLengthDiff(t, name, len(act), len(exp))

		diffCount++
	}

	commonEntries := min(len(act), len(exp))

	for i := range commonEntries {
		actV := act[i]
		expV := exp[i]

		if actV != expV {
			diffCount = diffCountIncr(t, id, diffCount)

			if diffCount > MaxReportedDiffs {
				continue
			}

			reportStringDiff(t, fmt.Sprintf("%s [%d]", name, i), actV, expV)
		}
	}

	diffCount = reportMissingOrExtraVals(t, id, name,
		exp, diffCount, commonEntries,
		"missing", "%s")

	diffCount = reportMissingOrExtraVals(t, id, name,
		act, diffCount, commonEntries,
		"extra", "%s")

	reportDiffCount(t, name, diffCount)

	return diffCount > 0
}
