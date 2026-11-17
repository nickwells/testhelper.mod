package testhelper_test

import (
	"testing"

	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

func TestMockT(t *testing.T) {
	testCases := []struct {
		testhelper.ID

		logFunc  func(t *testhelper.MockT, args ...any)
		logfFunc func(t *testhelper.MockT, format string, args ...any)
		args     []any

		forceFail bool

		expFailed bool
		expFatal  bool
		expLog    string
	}{
		{
			ID:      testhelper.MkID("Log"),
			logFunc: (*testhelper.MockT).Log,
			args:    []any{"test"},
			expLog:  "    mock_test.go:99: test\n",
		},
		{
			ID:       testhelper.MkID("Logf"),
			logfFunc: (*testhelper.MockT).Logf,
			args:     []any{"test: %s", "test"},
			expLog:   "    mock_test.go:99: test: test\n",
		},
		{
			ID:        testhelper.MkID("Log"),
			logFunc:   (*testhelper.MockT).Log,
			args:      []any{"test"},
			expLog:    "    mock_test.go:99: test\n",
			forceFail: true,
			expFailed: true,
		},
		{
			ID:        testhelper.MkID("Logf"),
			logfFunc:  (*testhelper.MockT).Logf,
			args:      []any{"test: %s", "test"},
			expLog:    "    mock_test.go:99: test: test\n",
			forceFail: true,
			expFailed: true,
		},
		{
			ID:        testhelper.MkID("Error"),
			logFunc:   (*testhelper.MockT).Error,
			args:      []any{"test"},
			expLog:    "    mock_test.go:99: test\n",
			expFailed: true,
		},
		{
			ID:        testhelper.MkID("Errorf"),
			logfFunc:  (*testhelper.MockT).Errorf,
			args:      []any{"test: %s", "test"},
			expLog:    "    mock_test.go:99: test: test\n",
			expFailed: true,
		},
		{
			ID:        testhelper.MkID("Fatal"),
			logFunc:   (*testhelper.MockT).Fatal,
			args:      []any{"test"},
			expLog:    "    mock_test.go:99: test\n",
			expFailed: true,
			expFatal:  true,
		},
		{
			ID:        testhelper.MkID("Fatalf"),
			logfFunc:  (*testhelper.MockT).Fatalf,
			args:      []any{"test: %s", "test"},
			expLog:    "    mock_test.go:99: test: test\n",
			expFailed: true,
			expFatal:  true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			mt := &testhelper.MockT{}

			if tc.logFunc != nil {
				tc.logFunc(mt, tc.args...)
			} else if tc.logfFunc != nil {
				if len(tc.args) == 0 {
					t.Fatalf("test: %s: too few args", tc.IDStr())

					return
				}

				format, ok := tc.args[0].(string)
				if !ok {
					t.Fatalf("test: %s bad 1st arg, must be a format string",
						tc.IDStr())
				}

				tc.logfFunc(mt, format, tc.args[1:]...)
			}

			if tc.forceFail {
				mt.Fail()
			}

			testLog, testFailed, testFatal := mt.GetMockAll()

			testhelper.DiffString(t,
				tc.IDStr(), "test log",
				testLog, tc.expLog)
			testhelper.DiffString(t,
				tc.IDStr(), "test log from MockT (2 ways)",
				testLog, mt.GetMockLog())

			testhelper.DiffBool(t,
				tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			testhelper.DiffBool(t,
				tc.IDStr(), "test failed from MockT (2 ways)",
				testFailed, mt.Failed())

			testhelper.DiffBool(t,
				tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)
		})
	}
}
