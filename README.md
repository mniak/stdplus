# gopkg

[![Go Reference](https://pkg.go.dev/badge/github.com/mniak/gopkg.svg)](https://pkg.go.dev/github.com/mniak/gopkg)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Reusable Go packages that extend the standard library without sacrificing compatibility.

Each package re-exports the corresponding standard library API and adds focused helpers for common tasks. Import only the package you need:

| Package | Description |
| --- | --- |
| [`os`](https://pkg.go.dev/github.com/mniak/gopkg/os) | Standard `os` API plus helpers for expanding home directories and environment variables in paths. |
| [`strings`](https://pkg.go.dev/github.com/mniak/gopkg/strings) | Standard `strings` API plus indentation, line extraction, truncation, and ellipsis helpers. |

## Installation

```sh
go get github.com/mniak/gopkg@latest
```

## Usage

Import a package using the same name as its standard library counterpart and replace the import path:

```go
import mstrings "github.com/mniak/gopkg/strings"

message := mstrings.Dedent(`
    Hello,
      world!
`)
// message == "Hello,\n  world!\n"
```

```go
import mos "github.com/mniak/gopkg/os"

path := mos.ExpandPath("~/projects/$PROJECT")
```

See the [complete API reference](https://pkg.go.dev/github.com/mniak/gopkg) for package documentation and examples.

The current module version is experimental (`v0.x`). Its API may change before a stable `v1.0.0` release.

## License

Licensed under the [MIT License](LICENSE).
