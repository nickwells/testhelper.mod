package testhelper_test

import (
	"errors"
	"testing"

	"github.com/nickwells/testhelper.mod/v2/testhelper"
)

const errorCheckIntro = "    errorCheck_test.go:99: "

func TestCheckError(t *testing.T) {
	testCases := []struct {
		testhelper.ID
		testhelper.ExpErr
		actErr       error
		expChkResult bool
		expTestLog   string
		expFailed    bool
		expFatal     bool
	}{
		{
			ID:           testhelper.MkID("no error"),
			expChkResult: true,
		},
		{
			ID:           testhelper.MkID("expected error"),
			ExpErr:       testhelper.MkExpErr("expected"),
			actErr:       errors.New("expected"),
			expChkResult: true,
		},
		{
			ID:     testhelper.MkID("unexpected error"),
			actErr: errors.New("unexpected"),
			expTestLog: errorCheckIntro + "id\n" +
				errorCheckIntro + "\t: unexpected error:\n" +
				errorCheckIntro + "\t\t\"unexpected\"\n" +
				errorCheckIntro + "\t: no error was expected\n",
			expFailed: true,
		},
		{
			ID:     testhelper.MkID("expected error but different"),
			ExpErr: testhelper.MkExpErr("error expected"),
			actErr: errors.New("unexpected"),
			expTestLog: errorCheckIntro + "id\n" +
				errorCheckIntro + "\t: an unexpected error value was seen:\n" +
				errorCheckIntro + "\t\tunexpected\n" +
				errorCheckIntro + "\t: it should contain:\n" +
				errorCheckIntro + "\t\terror expected\n" +
				errorCheckIntro + "\t: Parts of the string were missing\n",
			expFailed: true,
		},
		{
			ID:     testhelper.MkID("error expected but not seen"),
			ExpErr: testhelper.MkExpErr("expected"),
			expTestLog: errorCheckIntro + "id\n" +
				errorCheckIntro +
				"\t: an error was expected but none was returned\n",
			expFailed: true,
		},
	}

	for _, tc := range testCases {
		mt := &testhelper.MockT{}

		t.Run(tc.Name, func(t *testing.T) {
			chkResult := testhelper.CheckError(mt, "id", tc.actErr,
				tc.Expected, tc.ErrShouldContain)

			testhelper.DiffBool(t, tc.IDStr(), "CheckError-result",
				chkResult, tc.expChkResult)

			testLog, testFailed, testFatal := mt.GetMockAll()

			testhelper.DiffMultiLineString(t, tc.IDStr(), "test log",
				testLog, tc.expTestLog)
			testhelper.DiffBool(t, tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			testhelper.DiffBool(t, tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)

			mt.ResetMock()

			// Repeat the test with the testcase embedded ExpErr
			chkResult = testhelper.CheckExpErrWithID(mt, "id", tc.actErr, tc)

			testhelper.DiffBool(t, tc.IDStr(), "CheckError-result",
				chkResult, tc.expChkResult)

			testLog, testFailed, testFatal = mt.GetMockAll()

			testhelper.DiffMultiLineString(t, tc.IDStr(), "test log",
				testLog, tc.expTestLog)
			testhelper.DiffBool(t, tc.IDStr(), "test failed",
				testFailed, tc.expFailed)
			testhelper.DiffBool(t, tc.IDStr(), "test fatal",
				testFatal, tc.expFatal)

			mt.ResetMock()
		})
	}
}
