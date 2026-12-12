package handler

import "testing"

func TestSafeAttachmentFilename(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "windows path", input: `C:\temp\report.pdf`, expected: "report.pdf"},
		{name: "unix path", input: "../../report.pdf", expected: "report.pdf"},
		{name: "empty name", input: "../", expected: "tep-dinh-kem"},
		{name: "control characters", input: " report\n.pdf ", expected: "report.pdf"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := safeAttachmentFilename(test.input); got != test.expected {
				t.Fatalf("safeAttachmentFilename(%q) = %q, want %q", test.input, got, test.expected)
			}
		})
	}
}
