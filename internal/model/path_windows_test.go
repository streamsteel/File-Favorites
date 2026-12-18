package model

import "testing"

// Exercise filepath's actual Windows volume and separator rules on Windows.
func TestWindowsPaths(t *testing.T) {
	for _, tc := range []struct{ name, path, want string }{
		{"drive", "C:/Users/me/report.pdf", "C:\\Users\\me\\report.pdf"},
		{"normalized", "C:\\Users\\me\\temp\\..\\report.pdf", "C:\\Users\\me\\report.pdf"},
		{"drive-relative", "C:report.pdf", ""},
		{"root-relative", "\\report.pdf", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Absolute(tc.path)
			if got != tc.want || (err != nil) != (tc.want == "") {
				t.Fatalf("Absolute(%q) = %q, %v", tc.path, got, err)
			}
		})
	}
	c := Empty()
	result, err := c.Add([]File{
		{Path: "C:\\Users\\me\\报告.PDF"},
		{Path: "c:/users/ME/./报告.pdf"},
	}, All)
	if err != nil || result.New != 1 || result.Duplicates != 1 || len(c.Items) != 1 {
		t.Fatalf("Windows duplicates: %+v, %v", result, err)
	}
}
