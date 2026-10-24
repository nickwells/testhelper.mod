package testhelper

import (
	"strings"
	"testing"
)

func TestRunesFirstDiff(t *testing.T) {
	testCases := []struct {
		ID
		s1           string
		s2           string
		expFirstDiff int
	}{
		{
			ID:           MkID("no diff: len(s2)"),
			s1:           "Hello",
			s2:           "Hello",
			expFirstDiff: 5,
		},
		{
			ID:           MkID("len s2 > len s1: len(s1)"),
			s1:           "Hello",
			s2:           "Hello, World",
			expFirstDiff: 5,
		},
		{
			ID:           MkID("len s1 > len s2: len(s2)"),
			s1:           "Hello, World",
			s2:           "Hello",
			expFirstDiff: 5,
		},
		{
			ID:           MkID("differ at first rune"),
			s1:           "Hello",
			s2:           "Bye",
			expFirstDiff: 0,
		},
		{
			ID:           MkID("differ at last rune"),
			s1:           "Hello",
			s2:           "Hella",
			expFirstDiff: 4,
		},
	}

	for _, tc := range testCases {
		fd := runesFirstDiff([]rune(tc.s1), []rune(tc.s2))
		DiffInt(t, tc.IDStr(), "firstDiff", fd, tc.expFirstDiff)
	}
}

func TestDetectNewLineOnlyDiffs(t *testing.T) {
	testCases := []struct {
		ID
		ExpErr
		act string
		exp string
	}{
		{
			ID: MkID("good - empty strings"),
		},
		{
			ID:  MkID("good - identical strings - no newlines"),
			act: "hello",
			exp: "hello",
		},
		{
			ID:  MkID("good - identical strings - one newline"),
			act: "hello\nworld",
			exp: "hello\nworld",
		},
		{
			ID:  MkID("good - identical strings - newline at end"),
			act: "hello\n",
			exp: "hello\n",
		},
		{
			ID:     MkID("bad - act is missing newline at end"),
			ExpErr: MkExpErr("newline missing at the end of actual results"),
			act:    "hello",
			exp:    "hello\n",
		},
		{
			ID:     MkID("bad - act has extra newline at end"),
			ExpErr: MkExpErr("extra newline at the end of actual results"),
			act:    "hello\n",
			exp:    "hello",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			actLines := strings.Split(tc.act, "\n")
			expLines := strings.Split(tc.exp, "\n")

			err := detectNewlineOnlyDiffs(actLines, expLines)
			CheckExpErr(t, err, tc)
		})
	}
}

func TestLinesFirstDiff(t *testing.T) {
	testCases := []struct {
		ID
		ExpErr
		act          string
		exp          string
		expFirstDiff int
	}{
		{
			ID:           MkID("first line - diff 0"),
			act:          "hello\n",
			exp:          "world\n",
			expFirstDiff: 0,
		},
		{
			ID:           MkID("diff 1, extra line"),
			ExpErr:       MkExpErr("one more line expected"),
			act:          "hello\n",
			exp:          "hello\nworld\n",
			expFirstDiff: 1,
		},
		{
			ID:           MkID("diff 1, extra lines"),
			ExpErr:       MkExpErr("2 more lines expected"),
			act:          "hello\n",
			exp:          "hello\nworld\nextra\n",
			expFirstDiff: 1,
		},
		{
			ID: MkID("diff 1, extra line - exp - no trailing newline"),
			ExpErr: MkExpErr("one more line expected at end," +
				" actual ends with a newline, expected doesn't"),
			act:          "hello\n",
			exp:          "hello\nworld",
			expFirstDiff: 1,
		},
		{
			ID: MkID("diff 1, newline differences - exp"),
			ExpErr: MkExpErr("newline differences," +
				" actual ends with a newline, expected doesn't"),
			act:          "hello\n",
			exp:          "hello",
			expFirstDiff: 1,
		},
		{
			ID: MkID("diff 1, newline differences - expected"),
			ExpErr: MkExpErr("newline differences," +
				" expected ends with a newline, actual doesn't"),
			act:          "hello",
			exp:          "hello\n",
			expFirstDiff: 1,
		},
		{
			ID:           MkID("diff 1, extra line - no trailing newlines"),
			ExpErr:       MkExpErr("one more line expected"),
			act:          "hello",
			exp:          "hello\nworld",
			expFirstDiff: 1,
		},
		{
			ID:           MkID("diff 1, too few lines"),
			ExpErr:       MkExpErr("one unexpected line"),
			act:          "hello\nworld\n",
			exp:          "hello\n",
			expFirstDiff: 1,
		},
		{
			ID:           MkID("diff 2, too few lines"),
			ExpErr:       MkExpErr("2 unexpected lines"),
			act:          "hello\nworld\nextra\n",
			exp:          "hello\n",
			expFirstDiff: 1,
		},
		{
			ID: MkID("diff 1, extra line - exp - no trailing newline"),
			ExpErr: MkExpErr("one unexpected line at end," +
				" expected ends with a newline, actual doesn't"),
			act:          "hello\nworld",
			exp:          "hello\n",
			expFirstDiff: 1,
		},
		{
			ID:           MkID("diff 1, extra line - no trailing newlines"),
			ExpErr:       MkExpErr("one unexpected line"),
			act:          "hello\nworld",
			exp:          "hello",
			expFirstDiff: 1,
		},
		{
			ID:           MkID("diff 1, extra line - no trailing newlines"),
			act:          "hello\nworld",
			exp:          "bye",
			expFirstDiff: 0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			if tc.exp == tc.act {
				t.Fatalf("%s\t: bad test: exp and act must differ", tc.IDStr())
			}

			actLines := strings.Split(tc.act, "\n")
			expLines := strings.Split(tc.exp, "\n")

			fld := linesFirstDiff(actLines, expLines)
			DiffInt(t, tc.IDStr(), "first differing line", fld, tc.expFirstDiff)

			err := diffIsMissingLines(fld, actLines, expLines)
			CheckExpErr(t, err, tc)
		})
	}
}

func TestAlmostEqual(t *testing.T) {
	testCases := []struct {
		ID
		a, b, epsilon float64
		expected      bool
	}{
		{
			ID:       MkID("a == b, epsilon: 0"),
			a:        1.234,
			b:        1.234,
			epsilon:  0,
			expected: true,
		},
		{
			ID:       MkID("a == b, epsilon: 1"),
			a:        1.234,
			b:        1.234,
			epsilon:  1,
			expected: true,
		},
		{
			ID:       MkID("a != b, epsilon: 0"),
			a:        1.234,
			b:        2.345,
			epsilon:  0,
			expected: false,
		},
		{
			ID:       MkID("a != b, epsilon < diff"),
			a:        1.234,
			b:        1.235,
			epsilon:  0.0001,
			expected: false,
		},
		{
			ID:       MkID("a != b, epsilon > diff"),
			a:        1.234,
			b:        1.235,
			epsilon:  0.01,
			expected: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			result := almostEqual(tc.a, tc.b, tc.epsilon)
			DiffBool(t, tc.IDStr(), "almostEqual", result, tc.expected)
		})
	}
}
