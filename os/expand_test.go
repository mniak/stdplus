package os

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExpandTilde(t *testing.T) {
	home := t.TempDir()
	sep := string(os.PathSeparator)
	t.Setenv("HOME", home)

	testCases := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "tilde alone", input: "~", expected: home},
		{name: "tilde with path", input: "~/projects/gopkg", expected: home + sep + "projects/gopkg"},
		{name: "tilde with slash only", input: "~/", expected: home + sep},
		{name: "tilde with platform separator", input: "~" + sep + "projects", expected: home + sep + "projects"},
		{name: "absolute path", input: "/etc/hosts", expected: "/etc/hosts"},
		{name: "relative path", input: "projects/gopkg", expected: "projects/gopkg"},
		{name: "tilde with user", input: "~alice/file", expected: "~alice/file"},
		{name: "tilde in the middle", input: "/tmp/~/file", expected: "/tmp/~/file"},
		{name: "empty", input: "", expected: ""},
	}
	if !os.IsPathSeparator('\\') {
		testCases = append(testCases, struct {
			name     string
			input    string
			expected string
		}{name: "backslash is not a separator", input: `~\projects`, expected: `~\projects`})
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.expected, ExpandTilde(testCase.input))
		})
	}
}

func TestExpandTildeWithoutHome(t *testing.T) {
	t.Setenv("HOME", "")

	for _, input := range []string{"~", "~/projects/gopkg", "/etc/hosts"} {
		t.Run(input, func(t *testing.T) {
			assert.Equal(t, input, ExpandTilde(input))
		})
	}
}

func TestExpandPath(t *testing.T) {
	home := t.TempDir()
	sep := string(os.PathSeparator)
	t.Setenv("HOME", home)
	t.Setenv("PROJECT", "gopkg")
	t.Setenv("TILDE", "~")
	t.Setenv("EMPTY", "")
	os.Unsetenv("UNSET_GOPKG_VAR")

	testCases := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "tilde and variable", input: "~/projects/$PROJECT", expected: home + sep + "projects/gopkg"},
		{name: "braced variable", input: "/srv/${PROJECT}/data", expected: "/srv/gopkg/data"},
		{name: "unset variable is kept", input: "/srv/$UNSET_GOPKG_VAR/data", expected: "/srv/$UNSET_GOPKG_VAR/data"},
		{name: "unset braced variable is kept", input: "/srv/${UNSET_GOPKG_VAR}/data", expected: "/srv/${UNSET_GOPKG_VAR}/data"},
		{name: "empty variable is replaced", input: "/srv/$EMPTY/data", expected: "/srv//data"},
		{name: "variable followed by text", input: "/srv/$PROJECT.d", expected: "/srv/gopkg.d"},
		{name: "tilde from variable is kept", input: "$TILDE/file", expected: "~/file"},
		{name: "lone dollar", input: "/srv/$/data", expected: "/srv/$/data"},
		{name: "trailing dollar", input: "/srv/data$", expected: "/srv/data$"},
		{name: "empty braces", input: "/srv/${}/data", expected: "/srv/${}/data"},
		{name: "unclosed brace", input: "/srv/${PROJECT/data", expected: "/srv/${PROJECT/data"},
		{name: "nothing to expand", input: "/etc/hosts", expected: "/etc/hosts"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.expected, ExpandPath(testCase.input))
		})
	}
}

func TestExpandPathDoesNotExpandHome(t *testing.T) {
	home := t.TempDir() + string(os.PathSeparator) + "a$PROJECT"
	t.Setenv("HOME", home)
	t.Setenv("PROJECT", "gopkg")

	assert.Equal(t, home+string(os.PathSeparator)+"gopkg", ExpandPath("~/$PROJECT"))
}

func TestExpandPathWithoutHome(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("PROJECT", "gopkg")

	assert.Equal(t, "~/gopkg", ExpandPath("~/$PROJECT"))
}
