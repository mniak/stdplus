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
		{name: "absolute path", input: "/etc/hosts", expected: "/etc/hosts"},
		{name: "relative path", input: "projects/gopkg", expected: "projects/gopkg"},
		{name: "tilde with user", input: "~alice/file", expected: "~alice/file"},
		{name: "tilde in the middle", input: "/tmp/~/file", expected: "/tmp/~/file"},
		{name: "empty", input: "", expected: ""},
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

	testCases := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "tilde and variable", input: "~/projects/$PROJECT", expected: home + sep + "projects/gopkg"},
		{name: "braced variable", input: "/srv/${PROJECT}/data", expected: "/srv/gopkg/data"},
		{name: "undefined variable", input: "/srv/$UNDEFINED_GOPKG_VAR/data", expected: "/srv//data"},
		{name: "tilde from variable is kept", input: "$TILDE/file", expected: "~/file"},
		{name: "nothing to expand", input: "/etc/hosts", expected: "/etc/hosts"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.expected, ExpandPath(testCase.input))
		})
	}
}
