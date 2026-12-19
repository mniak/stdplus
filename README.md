# stdplus

[![Go Reference](https://pkg.go.dev/badge/github.com/mniak/stdplus.svg)](https://pkg.go.dev/github.com/mniak/stdplus)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Reusable Go packages that extend the standard library without sacrificing compatibility.

Each package re-exports the corresponding standard library API and adds focused helpers for common tasks. Import only the package you need:

| Package | Description |
| --- | --- |
| [`crypto/cipher`](https://pkg.go.dev/github.com/mniak/stdplus/crypto/cipher) | Standard `crypto/cipher` API plus the ECB block mode. |
| [`os`](https://pkg.go.dev/github.com/mniak/stdplus/os) | Standard `os` API plus helpers for expanding home directories and environment variables in paths. |
| [`strings`](https://pkg.go.dev/github.com/mniak/stdplus/strings) | Standard `strings` API plus indentation, line extraction, truncation, and ellipsis helpers. |

## Installation

```sh
go get github.com/mniak/stdplus@latest
```

## Usage

Replace the standard library import path and keep using the same package name—no alias is required:

```go
import "github.com/mniak/stdplus/strings"

message := strings.Dedent(`
    Hello,
      world!
`)
// message == "Hello,\n  world!\n"
```

```go
import "github.com/mniak/stdplus/os"

path := os.ExpandPath("~/projects/$PROJECT")
```

See the [complete API reference](https://pkg.go.dev/github.com/mniak/stdplus) for package documentation and examples.

The current module version is experimental (`v0.x`). Its API may change before a stable `v1.0.0` release.

## License

Licensed under the [MIT License](LICENSE).
