package testhelper

import "testing"

func TestID(t *testing.T) {
	testCases := []struct {
		ID
		name             string
		at               string
		atFullName       string
		expIDStr         string
		expIDStrFullName string
	}{
		{
			ID:               MkID("with at OK"),
			name:             "name",
			at:               "file:99",
			atFullName:       "/dir1/dir2/file:99",
			expIDStr:         "test: file:99: name",
			expIDStrFullName: "test: /dir1/dir2/file:99: name",
		},
		{
			ID:               MkID("with at missing"),
			name:             "name",
			expIDStr:         "test: name",
			expIDStrFullName: "test: name",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			id := ID{
				Name:       tc.name,
				At:         tc.at,
				AtFullName: tc.atFullName,
			}

			DiffString(t, tc.IDStr(), "id.IDStr()",
				id.IDStr(), tc.expIDStr)
			DiffString(t, tc.IDStr(), "id.IDStrFullName()",
				id.IDStrFullName(), tc.expIDStrFullName)
		})
	}
}
