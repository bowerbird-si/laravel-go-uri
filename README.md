# laravel-go-uri

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-uri/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-uri/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-uri) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-uri/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20323%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`league/uri`](https://github.com/thephpleague/uri): RFC 3986/3987 URI parser, builder, normaliser, resolver and RFC 6570 templates. Community package, not affiliated with Laravel.

It aims to produce the same output as the PHP package on Laravel for Go, and is tested against fixtures
that PHP itself generates.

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
| full | 64 | 56 | 8 | 0 | 323 | 2026-12-15 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-uri/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- **Origin and `BaseURI` IPv6 identity (`uri.origin`, `base_uri.info`):** `URI.Origin()`, `BaseURI`, and `laraveluri` preserve the full compressed IPv6 host for 6to4 (`[2002:...]`) and IPv4-mapped IPv6 (`[::ffff:...]`) origins instead of rewriting them to IPv4.
- **IPv4 bounds and round-trip hex (`ipv4.convert`):** `IPv4ToDecimal` enforces WHATWG remaining-byte bounds on the final label without carry, and `IPv4ToHex` formats a zero-padded 8-digit hexadecimal integer (`0x%08x`) so it round-trips via `IPv4ToDecimal`.
- **Control-byte rejection in `DecodeAll` (`encoder.decode`):** `DecodeAll` rejects percent-encoded C0 control bytes including `%00` (NUL) with `uri.ErrSyntax`.
- **Default IDNA hyphen checks (`idna.to_ascii`):** The default UTS #46 profile checks ASCII label hyphens. Passing explicit `uri.IDNAOption` flags permits plain-ASCII edge hyphens as PHP does.
- **Deterministic key order in `ComposeQuery` (`query_string.compose`):** `ComposeQuery` defaults to RFC 1738 encoding like PHP and sorts Go map keys deterministically; callers needing explicit pair order use `BuildQuery`.
- **Typed extraction getters (`template.extract_typed`, `url_pattern.result_typed`):** Implements string, integer, float, boolean, and host getters, omitting PHP-specific `DateTimeImmutable` and `BackedEnum` getters.
- **Credential-free errors, resource bounds, and RE2:** Go errors return `*uri.Error` with a static category without echoing raw URI inputs; `Template.Extract` meters search steps and bytes scanned and `ExtractQuery` caps bracket nesting depth (`uri.ErrLimitExceeded`); `URLPattern` compiles custom regex groups with Go's linear-time RE2 engine.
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
| `github.com/bowerbird-si/laravel-go-uri` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
64 tests · 323 PHP fixtures · 14 fuzz targets (counted by `kit readme`)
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
