package strings_test

import (
	"fmt"

	"github.com/mniak/stdplus/strings"
)

func ExampleSplitLines() {
	fmt.Printf("%q\n", strings.SplitLines("first\r\nsecond\nthird"))
	// Output:
	// ["first" "second" "third"]
}
