package strings

import (
	"fmt"
	"strings"
)

// Indent prefixes every line of s with prefix. An empty s is returned unchanged.
func Indent(s, prefix string) string {
	if s == "" {
		return s
	}

	return prefix + strings.ReplaceAll(s, "\n", "\n"+prefix)
}

const indentCutset = " \t"

// Dedent removes the indentation shared by the lines of text, so that a raw string
// literal can be indented along with the code around it. The first line is dropped
// when blank and has its leading indentation trimmed otherwise; blank lines become empty.
func Dedent(text string) string {
	lines := strings.Split(text, "\n")

	var first []string
	if !isBlank(lines[0]) {
		first = []string{strings.TrimLeft(lines[0], indentCutset)}
	}
	lines = lines[1:]

	indent := commonIndent(lines)
	for i, line := range lines {
		if isBlank(line) {
			lines[i] = ""
			continue
		}
		lines[i] = strings.TrimPrefix(line, indent)
	}

	return strings.Join(append(first, lines...), "\n")
}

// Dedentf applies Dedent to the format text and then formats it with args.
func Dedentf(text string, args ...any) string {
	return fmt.Sprintf(Dedent(text), args...)
}

// commonIndent returns the longest indentation shared by the non-blank lines.
func commonIndent(lines []string) string {
	var indent string
	var found bool
	for _, line := range lines {
		if isBlank(line) {
			continue
		}
		lineIndent := leadingIndent(line)
		if !found {
			indent, found = lineIndent, true
			continue
		}
		indent = commonPrefix(indent, lineIndent)
	}
	return indent
}

// leadingIndent returns the leading spaces and tabs of line.
func leadingIndent(line string) string {
	return line[:len(line)-len(strings.TrimLeft(line, indentCutset))]
}

// commonPrefix returns the longest prefix shared by a and b.
func commonPrefix(a, b string) string {
	var i int
	for i < min(len(a), len(b)) && a[i] == b[i] {
		i++
	}
	return a[:i]
}

// isBlank reports whether line holds only whitespace.
func isBlank(line string) bool {
	return strings.TrimSpace(line) == ""
}
