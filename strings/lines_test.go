package strings

import (
	"slices"
	"testing"
)

func TestSplitLines(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "empty",
			input:    "",
			expected: []string{""},
		},
		{
			name:     "single line",
			input:    "Line 1",
			expected: []string{"Line 1"},
		},
		{
			name:     "LF",
			input:    "Line 1\nLine 2",
			expected: []string{"Line 1", "Line 2"},
		},
		{
			name:     "CRLF",
			input:    "Line 1\r\nLine 2",
			expected: []string{"Line 1", "Line 2"},
		},
		{
			name:     "LFCR",
			input:    "Line 1\n\rLine 2",
			expected: []string{"Line 1", "Line 2"},
		},
		{
			name:     "mixed terminators",
			input:    "Line 1\nLine 2\r\nLine 3\n\rLine 4",
			expected: []string{"Line 1", "Line 2", "Line 3", "Line 4"},
		},
		{
			name:     "trailing terminator yields an empty last line",
			input:    "Line 1\r\n",
			expected: []string{"Line 1", ""},
		},
		{
			name:     "terminator only",
			input:    "\n",
			expected: []string{"", ""},
		},
		{
			name:     "consecutive CRLF yield empty lines",
			input:    "Line 1\r\n\r\nLine 2",
			expected: []string{"Line 1", "", "Line 2"},
		},
		{
			name:     "consecutive LF yield empty lines",
			input:    "Line 1\n\nLine 2",
			expected: []string{"Line 1", "", "Line 2"},
		},
		{
			name:     "lone CR is kept",
			input:    "Line 1\rLine 2",
			expected: []string{"Line 1\rLine 2"},
		},
		{
			name:     "leading CR is kept",
			input:    "\rLine 1",
			expected: []string{"\rLine 1"},
		},
		{
			name:     "indentation is kept",
			input:    "\tLine 1\n    Line 2",
			expected: []string{"\tLine 1", "    Line 2"},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := SplitLines(testCase.input); !slices.Equal(got, testCase.expected) {
				t.Errorf("got %q, want %q", got, testCase.expected)
			}
		})
	}
}
