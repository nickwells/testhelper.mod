package testhelper

import (
	"fmt"
	"math"
	"strings"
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
func reportFloatDiff[T constraints.Float](t TI, name string,
	act, exp T,
) {
	t.Helper()

	t.Logf("\t: expected %s: %.6g\n", name, exp)
	t.Logf("\t:   actual %s: %.6g\n", name, act)

	charCnt := len(name) + len("expected") + 1
	t.Logf("\t: %*s: %.6g\n", charCnt, "diff", math.Abs(float64(act-exp)))
}

// DiffFloat compares the actual against the expected value and reports an
// error if they differ by more than epsilon. The first parameter should be a
// testing.T pointer.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffFloat[F constraints.Float](t TI, id, name string,
	act, exp, epsilon F,
) bool {
	t.Helper()

	return TemplateDiff(t, id, name, act, exp,
		func(v1, v2 F) bool { return almostEqual(v1, v2, epsilon) },
		reportFloatDiff)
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
func reportIntDiff[T constraints.Integer](t TI, name string, act, exp T) {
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
// error if they differ. The first parameter should be a testing.T pointer.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffInt[T constraints.Integer](t TI, id, name string, act, exp T) bool {
	t.Helper()

	return TemplateDiff(t, id, name, act, exp, nil, reportIntDiff)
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
func reportStringDiff[S ~string](t TI, name string, act, exp S) {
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
	actExtra := strings.Repeat(" ", len(expExtra))

	t.Logf("\t: expected %s: %s: %q\n", name, expExtra, expShowStr)
	t.Logf("\t:   actual %s: %s: %q\n", name, actExtra, actShowStr)

	if len(act) != len(exp) {
		diff := len(act) - len(exp)

		t.Logf("\t: lengths differ: expected: %d, actual: %d [%+d]\n",
			len(exp), len(act), diff)
	}
}

// DiffString compares the actual against the expected value and reports an
// error if they differ. It reports errors giving the character number of the
// first difference. The first parameter should be a testing.T pointer.
//
// See also [DiffStringMultiLine] and [DiffStringContains]
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffString[S ~string](t TI, id, name string, act, exp S) bool {
	t.Helper()

	return TemplateDiff(t, id, name, act, exp, nil, reportStringDiff)
}

// DiffStringMultiLine compares the actual against the expected value and
// reports an error if they differ. It reports errors giving the line number
// of the first difference. Differences within the line are reported as for
// DiffString. The first parameter should be a testing.T pointer.
//
// See also [DiffString] and [DiffStringContains]
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffStringMultiLine[S ~string](
	t TI, id, name string, act, exp S,
) bool {
	t.Helper()

	stringsDiffer := false

	if act != exp {
		actStrSlice := strings.Split(string(act), "\n")
		expStrSlice := strings.Split(string(exp), "\n")

		if strings.HasSuffix(string(act), "\n") {
			actStrSlice = actStrSlice[:len(actStrSlice)-1]

			if !strings.HasSuffix(string(exp), "\n") {
				t.Log(id)
				t.Log("\t: the actual value has a trailing newline")
				t.Log("\t: the expected value does not")
				t.Errorf("\t: %s is incorrect\n", name)

				stringsDiffer = true
			}
		}

		if strings.HasSuffix(string(exp), "\n") {
			expStrSlice = expStrSlice[:len(expStrSlice)-1]

			if !strings.HasSuffix(string(act), "\n") {
				t.Log(id)
				t.Log("\t: the actual value has no trailing newline")
				t.Log("\t: the expected value does")
				t.Errorf("\t: %s is incorrect\n", name)

				stringsDiffer = true
			}
		}

		if DiffSliceString(t, id, name, actStrSlice, expStrSlice) {
			stringsDiffer = true
		}
	}

	return stringsDiffer
}

// missingParts returns the entries in exp which are not in act
func missingParts[S ~string](act S, exp []S) []S {
	missing := []S{}

	for _, part := range exp {
		if !strings.Contains(string(act), string(part)) {
			missing = append(missing, part)
		}
	}

	return missing
}

// DiffStringContains compares the actual against the expected values. If the
// actual value does not contain all of the expected values it will report
// the error. The first parameter should be a testing.T pointer.
//
// See also [DiffStringMultiLine] and [DiffString].
//
// It returns true if the actual value doesn't contain all the expected
// values, false otherwise.
func DiffStringContains[S ~string](t TI, id, name string, act S, exp []S) bool {
	t.Helper()

	missing := missingParts(act, exp)

	eqFunc := func(_, _ S) bool { return len(missing) == 0 }

	reportFunc := func(t TI, name string, act, _ S) {
		t.Helper()

		t.Logf("\t: actual %s: %q\n", name, act)
		t.Log("\t: should contain, but doesn't, the following parts:")

		for _, part := range missing {
			t.Logf("\t\t%q", part)
		}
	}

	return TemplateDiff(t, id, name, act, act, eqFunc, reportFunc)
}

// DiffStringer compares the actual against the expected value and reports an
// error if they differ. It will report them as different if one is nil or
// has a nil value and the other isn't/doesn't or if they are both non-nil
// and the string values differ. The first parameter should be a testing.T
// pointer.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffStringer(t TI, id, name string, actS, expS fmt.Stringer) bool {
	t.Helper()

	if actS == nil && expS == nil {
		return false
	}

	if actS == nil {
		t.Log(id)
		t.Logf("\t: expected %s is non-nil\n", name)
		t.Logf("\t:   actual %s is nil\n", name)
		t.Errorf("\t: %s is incorrect\n", name)

		return true
	}

	if expS == nil {
		t.Log(id)
		t.Logf("\t: expected %s is nil\n", name)
		t.Logf("\t:   actual %s is non-nil\n", name)
		t.Errorf("\t: %s is incorrect\n", name)

		return true
	}

	return DiffString(t, id, name, actS.String(), expS.String())
}

// DiffBool compares the actual against the expected value and reports an
// error if they differ. The first parameter should be a testing.T pointer.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffBool(t TI, id, name string, act, exp bool) bool {
	t.Helper()

	return TemplateDiff(t, id, name, act, exp, nil, nil)
}

// reportTimeDiff writes a testing log entry showing the expected and actual
// time values and the difference between them.
func reportTimeDiff(t TI, name string, act, exp time.Time) {
	t.Helper()

	timeFmt := "2006-01-02 03:04"

	d := act.Sub(exp)
	beforeAfter := "actual is after expected"

	if d < 0 {
		d = d.Abs()
		beforeAfter = "actual is before expected"
	}

	if d < 60*time.Second {
		timeFmt += ":05"
	}

	if d < time.Second {
		timeFmt += ".000"
	}

	if d < 1000_000*time.Nanosecond {
		timeFmt += "000"
	}

	if d < 1000*time.Nanosecond {
		timeFmt += "000"
	}

	timeFmt += " MST"

	t.Logf("\t: expected %s: %s\n", name, exp.Format(timeFmt))
	t.Logf("\t:   actual %s: %s\n", name, act.Format(timeFmt))
	charCnt := len(name) + len("expected") + 1
	t.Logf("\t: %*s: %v (%s)\n", charCnt, "diff", d, beforeAfter)
}

// DiffTime compares the actual against the expected value and reports an
// error if they differ. The first parameter should be a testing.T pointer.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffTime(t TI, id, name string, act, exp time.Time) bool {
	t.Helper()

	return TemplateDiff(t, id, name, act, exp,
		func(t1, t2 time.Time) bool { return t1.Equal(t2) },
		reportTimeDiff)
}

// DiffTimeApprox compares the actual against the expected value and reports
// an error if they differ by more that the epsilon Duration. Note that the
// epsilon value should be a positive duration, greater than zero. The first
// parameter should be a testing.T pointer.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffTimeApprox(t TI,
	id, name string,
	act, exp time.Time, epsilon time.Duration,
) bool {
	t.Helper()

	approxEqual := func(t1, t2 time.Time) bool {
		d := t1.Sub(t2)

		if d < 0 {
			d = d.Abs()
		}

		return d <= epsilon
	}

	return TemplateDiff(t, id, name, act, exp, approxEqual, reportTimeDiff)
}

// reportDurationDiff writes a testing log entry showing the expected and
// actual durations and the difference between them.
func reportDurationDiff(t TI, name string, act, exp time.Duration) {
	t.Helper()

	d := act - exp

	if d < 0 {
		d = d.Abs()
	}

	t.Logf("\t: expected %s: %s\n", name, exp)
	t.Logf("\t:   actual %s: %s\n", name, act)
	charCnt := len(name) + len("expected") + 1
	t.Logf("\t: %*s: %s\n", charCnt, "diff", d)
}

// DiffDuration compares the actual against the expected value and reports an
// error if they differ. The first parameter should be a testing.T pointer.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffDuration(t TI, id, name string, act, exp time.Duration) bool {
	t.Helper()

	return TemplateDiff(t, id, name, act, exp, stdEquals, reportDurationDiff)
}

// errorEquals tests the two errors for equality and returns true if they
// are. if they are both nil, they are considered equal. If one is nil and
// the other isn't they are considered not equal. Finally if they are both
// non-nil they are considered equal if their string representations match.
func errorEquals(act, exp error) bool {
	if act == nil && exp == nil {
		return true
	}

	if act == nil && exp != nil {
		return false
	}

	if act != nil && exp == nil {
		return false
	}

	return act.Error() == exp.Error()
}

// DiffErr compares the actual against the expected value and reports an
// error if they differ. Note that it compares the string representation and
// not the error type so there might be a mismatch. The first parameter
// should be a testing.T pointer.
//
// It returns true if the actual and expected values differ, false otherwise.
func DiffErr(t TI, id, name string, act, exp error) bool {
	t.Helper()

	return TemplateDiff(t, id, name, act, exp, errorEquals, nil)
}

// stdReportDiff writes the actual and expected values to the test log.
func stdReportDiff[C comparable](t TI, name string, act, exp C) {
	t.Helper()

	t.Logf("\t: expected %s: %v\n", name, exp)
	t.Logf("\t:   actual %s: %v\n", name, act)
}

// stdEquals returns true if the actual and expected values are equal
func stdEquals[C comparable](act, exp C) bool { return act == exp }

// TemplateDiff is a template function for generating test logs when two
// values differ. This is called by many of the Diff... functions which
// supply bespoke 'equals' and 'reportDiff' functions to supply the
// type-specific behaviour. If either the 'equals' or 'reportDiff' functions
// are nil this will use standard default implementations.
//
// It returns true if the actual and expected values differ, false otherwise.
func TemplateDiff[C comparable](t TI, id, name string, act, exp C,
	equals func(C, C) bool,
	reportDiff func(TI, string, C, C),
) bool {
	t.Helper()

	if equals == nil {
		equals = stdEquals
	}

	if reportDiff == nil {
		reportDiff = stdReportDiff
	}

	if equals(act, exp) {
		return false
	}

	t.Log(id)
	reportDiff(t, name, act, exp)
	t.Errorf("\t: %s is incorrect\n", name)

	return true
}
