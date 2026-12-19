package os

import (
	"os"
	"strings"
)

// ExpandTilde replaces a leading tilde in path with the current user's home
// directory, as reported by [UserHomeDir].
//
// Only "~" on its own and paths starting with "~" followed by a path
// separator, such as "~/" or, on Windows, also "~\", are expanded. The
// separator that follows the tilde is replaced by [PathSeparator] and the rest
// of the path is kept as is. Other uses of the tilde, such as "~user/file" or
// a tilde in the middle of the path, are returned unchanged.
//
// If the home directory cannot be determined, for example because $HOME is not
// set, path is returned unchanged, tilde included.
func ExpandTilde(path string) string {
	home, rest, _ := cutTilde(path)
	return home + rest
}

// ExpandPath expands a leading tilde in path, as [ExpandTilde] does, and the
// ${var} and $var environment variables in the rest of it.
//
// It is meant for paths that come from configuration files and command-line
// flags, where both forms are customary:
//
//	os.ExpandPath("~/projects/$PROJECT")
//	// "/home/alice/projects/stdplus", given HOME=/home/alice and PROJECT=stdplus
//
// Unlike [ExpandEnv], references to variables that are not set are left
// unchanged instead of being replaced by an empty string, so that a missing
// variable never turns the path into a different one, such as "$CACHE/x" into
// "/x". A variable set to an empty string is still replaced by it.
//
// The home directory and the values of the variables are inserted verbatim
// and are not expanded again, so a home directory containing a "$" or a
// variable whose value starts with a tilde is kept as is.
func ExpandPath(path string) string {
	home, rest, _ := cutTilde(path)
	return home + expandSetEnv(rest)
}

// cutTilde splits a path starting with a tilde into the home directory and the
// rest of the path, which keeps the leading separator. When the path does not
// start with a tilde or the home directory is unknown, home is empty and rest
// is the whole path.
func cutTilde(path string) (home, rest string, ok bool) {
	switch {
	case path == "~":
	case len(path) >= 2 && path[0] == '~' && os.IsPathSeparator(path[1]):
		rest = string(os.PathSeparator) + path[2:]
	default:
		return "", path, false
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", path, false
	}
	return home, rest, true
}

// expandSetEnv replaces the ${var} and $var references in s by the values of
// the environment variables they name, leaving the references to variables
// that are not set unchanged.
func expandSetEnv(s string) string {
	var b strings.Builder
	for {
		i := strings.IndexByte(s, '$')
		if i < 0 || i == len(s)-1 {
			b.WriteString(s)
			return b.String()
		}
		b.WriteString(s[:i])
		s = s[i:]

		var name, ref string
		if s[1] == '{' {
			end := strings.IndexByte(s, '}')
			if end < 0 {
				b.WriteString(s)
				return b.String()
			}
			name, ref = s[2:end], s[:end+1]
		} else {
			end := 1
			for end < len(s) && isNameByte(s[end]) {
				end++
			}
			name, ref = s[1:end], s[:end]
		}

		if value, set := os.LookupEnv(name); name != "" && set {
			b.WriteString(value)
		} else {
			b.WriteString(ref)
		}
		s = s[len(ref):]
	}
}

func isNameByte(c byte) bool {
	return c == '_' || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}
