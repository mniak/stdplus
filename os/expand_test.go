package os

import (
	"os"
	"testing"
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
		{name: "tilde with path", input: "~/projects/stdplus", expected: home + sep + "projects/stdplus"},
		{name: "tilde with slash only", input: "~/", expected: home + sep},
		{name: "tilde with platform separator", input: "~" + sep + "projects", expected: home + sep + "projects"},
		{name: "absolute path", input: "/etc/hosts", expected: "/etc/hosts"},
		{name: "relative path", input: "projects/stdplus", expected: "projects/stdplus"},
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
			if got := ExpandTilde(testCase.input); got != testCase.expected {
				t.Errorf("got %q, want %q", got, testCase.expected)
			}
		})
	}
}

func TestExpandTildeWithoutHome(t *testing.T) {
	t.Setenv("HOME", "")

	for _, input := range []string{"~", "~/projects/stdplus", "/etc/hosts"} {
		t.Run(input, func(t *testing.T) {
			if got := ExpandTilde(input); got != input {
				t.Errorf("got %q, want %q", got, input)
			}
		})
	}
}

func TestExpandPath(t *testing.T) {
	home := t.TempDir()
	sep := string(os.PathSeparator)
	t.Setenv("HOME", home)
	t.Setenv("PROJECT", "stdplus")
	t.Setenv("TILDE", "~")
	t.Setenv("EMPTY", "")
	os.Unsetenv("UNSET_GOPKG_VAR")

	testCases := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "tilde and variable", input: "~/projects/$PROJECT", expected: home + sep + "projects/stdplus"},
		{name: "braced variable", input: "/srv/${PROJECT}/data", expected: "/srv/stdplus/data"},
		{name: "unset variable is kept", input: "/srv/$UNSET_GOPKG_VAR/data", expected: "/srv/$UNSET_GOPKG_VAR/data"},
		{name: "unset braced variable is kept", input: "/srv/${UNSET_GOPKG_VAR}/data", expected: "/srv/${UNSET_GOPKG_VAR}/data"},
		{name: "empty variable is replaced", input: "/srv/$EMPTY/data", expected: "/srv//data"},
		{name: "variable followed by text", input: "/srv/$PROJECT.d", expected: "/srv/stdplus.d"},
		{name: "tilde from variable is kept", input: "$TILDE/file", expected: "~/file"},
		{name: "lone dollar", input: "/srv/$/data", expected: "/srv/$/data"},
		{name: "trailing dollar", input: "/srv/data$", expected: "/srv/data$"},
		{name: "empty braces", input: "/srv/${}/data", expected: "/srv/${}/data"},
		{name: "unclosed brace", input: "/srv/${PROJECT/data", expected: "/srv/${PROJECT/data"},
		{name: "nothing to expand", input: "/etc/hosts", expected: "/etc/hosts"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := ExpandPath(testCase.input); got != testCase.expected {
				t.Errorf("got %q, want %q", got, testCase.expected)
			}
		})
	}
}

func TestExpandPathDoesNotExpandHome(t *testing.T) {
	home := t.TempDir() + string(os.PathSeparator) + "a$PROJECT"
	t.Setenv("HOME", home)
	t.Setenv("PROJECT", "stdplus")

	if got, want := ExpandPath("~/$PROJECT"), home+string(os.PathSeparator)+"stdplus"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestExpandPathWithoutHome(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("PROJECT", "stdplus")

	if got, want := ExpandPath("~/$PROJECT"), "~/stdplus"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
