# strings

Drop-in replacement for the standard library [`strings`](https://pkg.go.dev/strings) package. It re-exports everything from it and adds a few extra functions.

## Indentation

### `Indent`

Prefixes every line of a string, including blank lines.

```go
strings.Indent("first\nsecond", "> ")
// "> first\n> second"
```

### `Dedent`

Removes the indentation shared by all lines, so multi-line raw string literals can follow the indentation of the surrounding code:

```go
func query() string {
	return strings.Dedent(`
		SELECT id, name
		FROM users
		WHERE
		    active = 1
	`)
}
// "SELECT id, name\nFROM users\nWHERE\n    active = 1\n"
```

- A blank first line is dropped. If the first line has content, it is trimmed and does not affect the common indentation.
- Deeper lines keep their indentation relative to the others.
- Whitespace-only lines become empty and do not affect the common indentation.
- Tabs and spaces are not interchangeable: only the indentation that matches exactly is removed.

### `Dedentf`

Same as `Dedent`, followed by `fmt.Sprintf`. The arguments are inserted after dedenting, so they are never changed:

```go
strings.Dedentf(`
	Name:  %s
	Items: %d
`, "Alice", 3)
// "Name:  Alice\nItems: 3\n"
```

## Lines

### `SplitLines`

Splits a string into lines, accepting `\n`, `\r\n` and `\n\r` as line terminators, even mixed in the same string. The terminators are not included in the lines:

```go
strings.SplitLines("first\r\nsecond\nthird")
// []string{"first", "second", "third"}
```
