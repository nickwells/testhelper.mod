package testhelper

import (
	"strings"
)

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
// It returns true if the actual value doesn't contain all the expected
// values, false otherwise.
func DiffStringContains[S ~string](t TI, id, name string, act S, exp []S) bool {
	t.Helper()

	missing := missingParts(act, exp)

	eqFunc := func(v1, v2 S) bool { return len(missing) == 0 }

	reportFunc := func(t TI, name string, act, exp S) {
		t.Helper()

		t.Logf("\t: actual %s: %q\n", name, act)
		t.Log("\t: should contain, but doesn't, the following parts:")

		for _, part := range missing {
			t.Logf("\t\t%q", part)
		}
	}

	return diffAny(t, id, name, act, act, eqFunc, reportFunc)
}
