//go:build go1.27

package strings

import (
	"strings"
)

// CutLast slices s around the last instance of sep,
// returning the text before and after sep.
// The found result reports whether sep appears in s.
// If sep does not appear in s, CutLast returns s, "", false.
func CutLast(s, sep string) (before, after string, found bool) { return strings.CutLast(s, sep) }
