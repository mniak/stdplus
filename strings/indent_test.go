package strings

import "testing"

func TestIndent(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		prefix   string
		expected string
	}{
		{
			name:     "empty",
			input:    "",
			prefix:   "  ",
			expected: "",
		},
		{
			name:     "single line",
			input:    "Line 1",
			prefix:   "\t",
			expected: "\tLine 1",
		},
		{
			name:     "multiple lines",
			input:    "Line 1\nLine 2",
			prefix:   "  ",
			expected: "  Line 1\n  Line 2",
		},
		{
			name:     "blank lines and trailing newline are indented",
			input:    "Line 1\n\nLine 2\n",
			prefix:   "> ",
			expected: "> Line 1\n> \n> Line 2\n> ",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := Indent(testCase.input, testCase.prefix); got != testCase.expected {
				t.Errorf("got %q, want %q", got, testCase.expected)
			}
		})
	}
}

func TestDedent(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "empty",
			input:    "",
			expected: "",
		},
		{
			name:     "single line without indentation",
			input:    "Line 1",
			expected: "Line 1",
		},
		{
			name:     "single line with indentation",
			input:    "\t\tLine 1",
			expected: "Line 1",
		},
		{
			name:     "blank first line is dropped",
			input:    "\nLine 1",
			expected: "Line 1",
		},
		{
			name:     "first line blank, indentation removed, deeper line kept relative",
			input:    "\n\t\tLine 1,\n\t\tLine 2.\n\t\t\tLine 3\n\t",
			expected: "Line 1,\nLine 2.\n\tLine 3\n",
		},
		{
			name:     "first line holds content, same result as the blank-first-line form",
			input:    "Line 1,\n\t\tLine 2.\n\t\t\tLine 3\n\t",
			expected: "Line 1,\nLine 2.\n\tLine 3\n",
		},
		{
			name:     "space indentation",
			input:    "\n    Line 1\n      Line 2\n",
			expected: "Line 1\n  Line 2\n",
		},
		{
			name:     "shallowest line defines the common indentation",
			input:    "\n\t\t\tLine 1\n\tLine 2\n\t\tLine 3\n",
			expected: "\t\tLine 1\nLine 2\n\tLine 3\n",
		},
		{
			name:     "already unindented text is untouched",
			input:    "Line 1\nLine 2\n",
			expected: "Line 1\nLine 2\n",
		},
		{
			name:     "blank lines in the middle are preserved and emptied",
			input:    "\n\tLine 1\n\n   \n\tLine 2\n",
			expected: "Line 1\n\n\nLine 2\n",
		},
		{
			name:     "blank lines do not shrink the common indentation",
			input:    "\n\t\tLine 1\n\n\t\tLine 2\n\t",
			expected: "Line 1\n\nLine 2\n",
		},
		{
			name:     "inconsistent tab and space indentation is left untouched",
			input:    "\n    Line 1\n\tLine 2\n",
			expected: "    Line 1\n\tLine 2\n",
		},
		{
			name:     "trailing whitespace within a line is kept",
			input:    "\n\tLine 1   \n\tLine 2\n",
			expected: "Line 1   \nLine 2\n",
		},
		{
			name:     "no trailing newline",
			input:    "\n\t\tLine 1\n\t\t\tLine 2",
			expected: "Line 1\n\tLine 2",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := Dedent(testCase.input); got != testCase.expected {
				t.Errorf("got %q, want %q", got, testCase.expected)
			}
		})
	}
}

// TestDedentRawStringLiteral exercises the intended usage: a raw string literal
// indented along with the code around it, in both of the accepted forms.
func TestDedentRawStringLiteral(t *testing.T) {
	const expected = "Line 1,\nLine 2.\n\tLine 3\n"

	t.Run("newline right after the opening backtick", func(t *testing.T) {
		actual := Dedent(`
			Line 1,
			Line 2.
				Line 3
		`)

		if actual != expected {
			t.Errorf("got %q, want %q", actual, expected)
		}
	})

	t.Run("content right after the opening backtick", func(t *testing.T) {
		actual := Dedent(`Line 1,
			Line 2.
				Line 3
		`)

		if actual != expected {
			t.Errorf("got %q, want %q", actual, expected)
		}
	})
}
