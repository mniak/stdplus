package strings

// SplitLines slices s into the lines it contains and returns a slice of them,
// without their line terminators.
//
// Lines may be terminated by "\n", "\r\n" or "\n\r", and the kinds can be
// mixed within s. A lone "\r" is not a terminator and is kept in the line.
//
// Like [Split], SplitLines returns a slice with a single empty string when s
// is empty, and the slice ends with an empty string when s ends with a line
// terminator.
func SplitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\n':
			lines = append(lines, s[start:i])
			if i+1 < len(s) && s[i+1] == '\r' {
				i++
			}
			start = i + 1
		case '\r':
			if i+1 < len(s) && s[i+1] == '\n' {
				lines = append(lines, s[start:i])
				i++
				start = i + 1
			}
		}
	}
	return append(lines, s[start:])
}
