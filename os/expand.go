package os

import (
	"os"
	"strings"
)

// ExpandTilde replaces a leading tilde in path with the current user's home
// directory, as reported by [UserHomeDir].
//
// Only "~" on its own and paths starting with "~/" are expanded. The "/" that
// follows the tilde is replaced by [PathSeparator] and the rest of the path is
// kept as is. Other uses of the tilde, such as "~user/file" or a tilde in the
// middle of the path, are returned unchanged.
//
// If the home directory cannot be determined, for example because $HOME is not
// set, path is returned unchanged, tilde included.
func ExpandTilde(path string) string {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path
	}
	homedir, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	if path == "~" {
		return homedir
	}
	return homedir + string(os.PathSeparator) + path[len("~/"):]
}

// ExpandPath expands a leading tilde in path, as [ExpandTilde] does, and then
// replaces the ${var} and $var environment variables in it, as [ExpandEnv]
// does.
//
// It is meant for paths that come from configuration files or user input,
// where both forms are customary:
//
//	os.ExpandPath("~/projects/$PROJECT")
//	// "/home/alice/projects/gopkg", given HOME=/home/alice and PROJECT=gopkg
//
// Because the tilde is expanded first, a tilde produced by an environment
// variable is left untouched.
func ExpandPath(path string) string {
	path = ExpandTilde(path)
	path = os.ExpandEnv(path)
	return path
}
