package strings

import (
	"fmt"
	"strings"
)

// Indent returns a copy of s with prefix inserted at the start of every line.
//
// Lines are separated by "\n". Every line receives the prefix, including blank
// lines and the empty line that follows a trailing newline. An empty s is
// returned unchanged.
//
// Indent is the counterpart of [Dedent].
func Indent(s, prefix string) string {
	if s == "" {
		return s
	}

	return prefix + strings.ReplaceAll(s, "\n", "\n"+prefix)
}

const indentCutset = " \t"

// Dedent removes the indentation shared by the lines of text.
//
// It is meant for raw string literals that are indented along with the code
// around them, so that multi-line text can be written inline without breaking
// the layout of the source:
//
//	msg := strings.Dedent(`
//		Hello,
//		  world!
//	`)
//	// msg == "Hello,\n  world!\n"
//
// Lines are separated by "\n" and indentation is made of spaces and tabs.
// Dedent applies the following rules:
//
//   - The first line is special, because it follows the opening backtick. If it
//     is blank, it is dropped. Otherwise its leading indentation is removed and
//     it does not take part in computing the common indentation.
//   - The common indentation is the longest prefix of spaces and tabs shared by
//     every remaining non-blank line, and it is removed from each of them.
//     Deeper lines keep their indentation relative to it.
//   - Spaces and tabs are compared byte by byte, so mixing them is never
//     treated as equivalent indentation.
//   - Blank lines, those containing only whitespace, do not affect the common
//     indentation and are returned empty. A trailing line holding only the
//     indentation of the closing backtick therefore leaves a trailing newline.
//
// Dedent is the counterpart of [Indent].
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

// Dedentf applies [Dedent] to the format string text and then formats it
// with args, as [fmt.Sprintf] does.
//
// Because the formatting happens after the indentation is removed, the
// values in args are inserted verbatim and are never dedented, even when
// they span multiple lines.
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
