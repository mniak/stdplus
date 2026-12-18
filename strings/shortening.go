package strings

import "strings"

// FirstLine returns message's first line with leading and trailing whitespace
// removed.
func FirstLine(message string) string {
	subject, _, _ := strings.Cut(message, "\n")
	return strings.TrimSpace(subject)
}

// Truncate returns text shortened to at most limit Unicode code points.
func Truncate(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit])
}

// Ellipsis returns txt shortened to at most max bytes when possible, adding an
// ellipsis if truncation leaves room for it. Values of max smaller than 4 are
// returned unchanged.
func Ellipsis(txt string, max int) string {
	if len(txt) > max && max > 3 {
		return Truncate(txt, max-3) + "..."
	}
	return txt
}
