package strings_test

import (
	"fmt"

	"github.com/mniak/stdplus/strings"
)

func ExampleIndent() {
	fmt.Println(strings.Indent("first\nsecond", "> "))
	// Output:
	// > first
	// > second
}

func ExampleDedent() {
	text := strings.Dedent(`
		SELECT id, name
		FROM users
		WHERE
		    active = 1
	`)
	fmt.Print(text)
	// Output:
	// SELECT id, name
	// FROM users
	// WHERE
	//     active = 1
}

func ExampleDedent_firstLine() {
	text := strings.Dedent(`Dear user,
		your order has shipped.
	`)
	fmt.Print(text)
	// Output:
	// Dear user,
	// your order has shipped.
}

func ExampleDedentf() {
	text := strings.Dedentf(`
		Name:  %s
		Items: %d
	`, "Alice", 3)
	fmt.Print(text)
	// Output:
	// Name:  Alice
	// Items: 3
}
