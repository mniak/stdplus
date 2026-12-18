package strings

import "testing"

func TestEllipsis(t *testing.T) {
	t.Run("Small text wont be ellipsed", func(t *testing.T) {
		result := Ellipsis("ABC", 2)
		if result != "ABC" {
			t.Errorf("got %q, want %q", result, "ABC")
		}
	})

	t.Run("Just text wont be ellipsed", func(t *testing.T) {
		result := Ellipsis("ABCDEF", 6)
		if result != "ABCDEF" {
			t.Errorf("got %q, want %q", result, "ABCDEF")
		}
	})

	t.Run("If text lengthier than specified, shorten", func(t *testing.T) {
		result := Ellipsis("ABCDEFG", 6)
		if result != "ABC..." {
			t.Errorf("got %q, want %q", result, "ABC...")
		}
	})

	t.Run("If text lengthier than specified, shorten", func(t *testing.T) {
		result := Ellipsis("abcdefghijklmopqrstuvwxyz", 6)
		if result != "abc..." {
			t.Errorf("got %q, want %q", result, "abc...")
		}
	})
}
