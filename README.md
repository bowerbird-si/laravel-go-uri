# laravel-go-uri

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-uri/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-uri/actions/workflows/ci.yml) [![status: pre-release](https://img.shields.io/badge/status-pre--release-orange?style=flat)](#status-and-licence) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://github.com/bowerbird-si/laravel-go-uri/blob/main/docs/index.md) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20323%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE)
<!-- /kit:badges -->

Go port of [`league/uri`](https://github.com/thephpleague/uri): RFC 3986/3987 URI parser, builder, normaliser, resolver and RFC 6570 templates. Community package, not affiliated with Laravel.

It aims to produce the same output as the PHP package on Laravel for Go, and is tested against fixtures
that PHP itself generates.

**Status:** in development, not released yet.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-uri
```

```go
package uri_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-uri"
)

func Example() {
	u, err := uri.Parse("https://example.test/a%20b?")
	if err != nil {
		return
	}
	fmt.Println(*u.Host())
	fmt.Println(u.Path(), u.HasQuery())
	// Output:
	// example.test
	// /a%20b true
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [league/uri](https://github.com/thephpleague/uri) 7.10.1 (commit `c376d3a2e99e`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 64 | 64 | 0 | 0 | 323 | 2026-12-15 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-uri/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- **Credential-free error messages:** Go errors return `*uri.Error` with an operation name and static category (`ErrSyntax`, `ErrConversionFailed`, `ErrTemplateExpansion`, `ErrTemplateExtraction`, `ErrLimitExceeded`) while omitting raw URI inputs that may contain passwords.
- **Default IDNA hyphen checks:** The default UTS #46 profile checks ASCII label hyphens. Passing an explicit `uri.IDNAOption` set permits plain ASCII edge hyphens as PHP does.
- **Bounded extraction and nesting:** `Template.Extract` enforces a backtracking budget and `ExtractQuery` enforces a maximum bracket nesting depth (`uri.ErrLimitExceeded`).
- **RE2 regular expressions in `URLPattern`:** Custom regex groups compile with Go's linear-time RE2 engine rather than PCRE, rejecting lookarounds and backreferences at compile time with `uri.ErrSyntax`.
- **Scope:** `league/uri-components` (query and path modifier value objects) is out of scope for `v0.1.0`.

## Installation and configuration

```sh
go get github.com/bowerbird-si/laravel-go-uri
```

Import `github.com/bowerbird-si/laravel-go-uri` for the framework-free core package, or `github.com/bowerbird-si/laravel-go-uri/laraveluri` to register `laraveluri.New()` and validation rules in a Laravel for Go application. See the [guide](https://github.com/bowerbird-si/laravel-go-uri/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-uri` | `go.laravel.com` v0.3.0 | v0.3.0 | v0.3.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
55 tests · 323 PHP fixtures · 9 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-uri`](https://github.com/bowerbird-si/laravel-rust-uri): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [`league/uri`](https://github.com/thephpleague/uri) and [`league/uri-interfaces`](https://github.com/thephpleague/uri-interfaces). Their licence notices are in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
