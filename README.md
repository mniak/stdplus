# gopkg

[![Go Reference](https://pkg.go.dev/badge/github.com/mniak/gopkg.svg)](https://pkg.go.dev/github.com/mniak/gopkg)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Reusable Go packages that extend the standard library while preserving its APIs.

## Packages

- [`os`](https://pkg.go.dev/github.com/mniak/gopkg/os) is a drop-in replacement for the standard library `os` package, with additional path expansion helpers.
- [`strings`](https://pkg.go.dev/github.com/mniak/gopkg/strings) is a drop-in replacement for the standard library `strings` package, with additional formatting and shortening helpers.

## Installation

```sh
go get github.com/mniak/gopkg@latest
```

## Usage

```go
package main

import (
	"fmt"

	mstrings "github.com/mniak/gopkg/strings"
)

func main() {
	message := mstrings.Dedent(`
		Hello,
		world!
	`)
	fmt.Print(message)
}
```

The current module version is experimental (`v0.x`). Its API may change before a stable `v1.0.0` release.

## License

Licensed under the [MIT License](LICENSE).
