# Getting started

Install `laravel-go-uri`, parse and normalise RFC 3986/3987 URIs with the core package, and register the `laraveluri` adapter in a Laravel for Go app.

## Prerequisites

- Go 1.27 or newer (minimum version declared in `go.mod`).
- For the `laraveluri` adapter only: Laravel for Go (`go.laravel.com`) `v0.3.0`. The root `uri` package imports only the Go standard library and `golang.org/x/net/idna`.

## Install

```shellscript
go get github.com/bowerbird-si/laravel-go-uri
```

## Core quick start

Parse a URI while preserving the distinction between empty (`?`) and absent query components, build URIs with `Builder`, resolve relative references, and normalise strings:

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

Use `uri.NewBuilder()` for step-by-step construction and `uri.Resolve` or `u.Resolve` for RFC 3986 base-URI resolution:

```go
u, err := uri.NewBuilder().
	Scheme(uri.StrPtr("https")).
	Host(uri.StrPtr("example.test")).
	Path("/books").
	Build()
if err != nil {
	return err
}

cover, err := uri.Resolve("../cover.png", "https://example.test/books/one/")
if err != nil {
	return err
}
fmt.Println(u, cover)
// https://example.test/books https://example.test/books/cover.png
```

## Framework setup

Register `laraveluri.New()` in `laravel.Options.Packages` to install the application URI policy, request middleware, and validation rules:

```go
app, err := laravel.New(laravel.Options{
	Env: config.NewEnv(map[string]string{"APP_ENV": "testing"}),
	Packages: []laravel.Package{
		laraveluri.New(func(cfg *laraveluri.Config) {
			cfg.BaseURI = "https://example.test/books/"
			cfg.MaxLength = 2048
		}),
	},
})
if err != nil {
	return err
}
defer app.Close()

svc := laravel.ServicesOf[*laraveluri.Service](app.Context(context.Background()))
book, err := svc.Resolve("42")
// https://example.test/books/42
```

Inside HTTP handlers, read the request-scoped service with `laraveluri.From(r)` and attach `laraveluri.Rule()` or `laraveluri.RedirectRule()` to form fields.

## Handling errors

Core operations return `*uri.Error` wrapping one of the package sentinel errors (`uri.ErrSyntax`, `uri.ErrConversionFailed`, `uri.ErrTemplateExpansion`, `uri.ErrTemplateExtraction`, `uri.ErrInvalidArgument`, `uri.ErrOffsetOutOfBounds`, or `uri.ErrLimitExceeded`). Match categories with `errors.Is`:

```go
if _, err := uri.Parse("http://"); errors.Is(err, uri.ErrSyntax) {
	// Invalid HTTP URI (empty host).
}
```

Error messages record only the operation and category and omit raw URI inputs so embedded passwords do not leak into logs.

## Next

- Expand and extract templates in [Templates and patterns](templates-and-patterns.md).
- Configure `URI_*` variables and form rules in [Laravel adapter](laravel-adapter.md).
- Follow complete recipes in [Cookbook](cookbook.md).
- Review open-redirect and SSRF boundaries in [Security](security.md).
