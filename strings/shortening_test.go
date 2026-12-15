package strings

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEllipsis(t *testing.T) {
	t.Run("Small text wont be ellipsed", func(t *testing.T) {
		result := Ellipsis("ABC", 2)
		assert.Equal(t, "ABC", result)
	})

	t.Run("Just text wont be ellipsed", func(t *testing.T) {
		result := Ellipsis("ABCDEF", 6)
		assert.Equal(t, "ABCDEF", result)
	})

	t.Run("If text lengthier than specified, shorten", func(t *testing.T) {
		result := Ellipsis("ABCDEFG", 6)
		assert.Equal(t, "ABC...", result)
	})

	t.Run("If text lengthier than specified, shorten", func(t *testing.T) {
		result := Ellipsis("abcdefghijklmopqrstuvwxyz", 6)
		assert.Equal(t, "abc...", result)
	})
}
