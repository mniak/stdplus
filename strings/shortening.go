package strings

import "strings"

func FirstLine(message string) string {
	subject, _, _ := strings.Cut(message, "\n")
	return strings.TrimSpace(subject)
}

func Truncate(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit])
}

func Ellipsis(txt string, max int) string {
	if len(txt) > max && max > 3 {
		return Truncate(txt, max-3) + "..."
	}
	return txt
}
