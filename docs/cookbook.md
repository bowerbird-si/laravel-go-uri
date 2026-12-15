# Cookbook

End-to-end recipes for safe redirect handling, webhook URL validation, RFC 6570 API templates, base-URI link resolution, and `data:` URI encoding.

## Validate a post-login redirect target

**Goal:** Accept a user-supplied `next` parameter after login without introducing open redirects via protocol-relative URLs, backslashes, userinfo confusion, or non-canonical IP hosts.

**Setup:** Register `laraveluri.New(...)` with `BaseURI` set to your application's public origin.

```go
app, err := laravel.New(laravel.Options{
	Env: config.NewEnv(map[string]string{"APP_ENV": "testing"}),
	Packages: []laravel.Package{
		laraveluri.New(func(cfg *laraveluri.Config) {
			cfg.BaseURI = "https://app.example.test"
			cfg.AllowedHosts = []string{"docs.example.test"}
		}),
	},
})
if err != nil {
	return err
}
defer app.Close()

svc := laravel.ServicesOf[*laraveluri.Service](app.Context(context.Background()))

// Safe targets pass and return canonical serialisations.
safeRel, err := svc.ValidateRedirect("/settings?tab=security")
safeSameOrigin, err := svc.ValidateRedirect("https://app.example.test:443/dashboard")
safePartner, err := svc.ValidateRedirect("https://docs.example.test/guides")

// Bypass attempts fail closed.
_, errNetworkPath := svc.ValidateRedirect("//evil.test/login")
_, errBackslash := svc.ValidateRedirect(`/\evil.test`)
_, errUserInfo := svc.ValidateRedirect("https://user:secret@[::1]/")
```

**How it works and pitfalls:** `ValidateRedirect` rejects control characters (including percent-encoded `\r`/`\n`), backslashes, network-path references (`//evil.test`), userinfo, and unapproved hosts. Always redirect to the string returned by `target.String()` rather than the raw input string.

## Validate webhook URLs in a Laravel form

**Goal:** Enforce HTTPS, a canonical host allowlist, and credential blocking on a JSON form payload.

**Setup:** Attach `laraveluri.Rule()` inside your form's `Rules()` method.

```go
type WebhookSubscription struct {
	Endpoint string `json:"endpoint"`
}

func (f *WebhookSubscription) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(
			&f.Endpoint,
			rule.Required,
			laraveluri.Rule().
				Schemes("https").
				Hosts("hooks.example.test").
				AllowUserInfo(false).
				MaxLength(1024),
		),
	)
}
```

**How it works and pitfalls:** Because `URIRule` returns only pass or fail without rewriting the bound struct field, it rejects non-canonical host spellings (such as octal, hexadecimal, integer, or shorthand IPv4 aliases, uncompressed IPv6, or percent-encoded ASCII hostnames) so downstream HTTP clients see the exact host that passed validation. If you want to accept and normalise aliases instead, call `canonical, err := laraveluri.From(r).ValidateURI(form.Endpoint)` and send requests to `canonical.String()`. For SSRF protection against private networks, also validate the resolved IP address at dial time to defend against DNS rebinding.

## Expand and reverse-extract RFC 6570 API templates

**Goal:** Generate canonical API URLs from a shared template and parse incoming URLs back into typed Go values.

**Setup:** Core `uri` package only.

```go
tmpl, err := uri.ParseTemplate("https://api.example.test/v1/books{/category,id}{?fields*,page}")
if err != nil {
	return err
}

expanded, err := tmpl.ExpandOrFail(uri.Variables{
	"category": uri.StringValue("networking"),
	"id":       uri.StringValue("42"),
	"fields":   uri.ListValue("title", "isbn"),
	"page":     uri.StringValue("2"),
})
// https://api.example.test/v1/books/networking/42?fields=title&fields=isbn&page=2

extracted, err := tmpl.ExtractOrFail(expanded.String())
if err != nil {
	return err
}
category := *extracted.String("category")
id := *extracted.Integer("id")
page := *extracted.Integer("page")
```

**How it works and pitfalls:** Use `ExpandOrFail` when every declared placeholder is required; use `Expand` when optional query or path placeholders may be omitted. `ExtractOrFail` returns `uri.ErrTemplateExtraction` on mismatch or missing variables and `uri.ErrLimitExceeded` if backtracking exceeds its budget.

## Resolve and relativise links against a base URI

**Goal:** Turn relative HTML `href` values into absolute URLs and shorten internal absolute URLs back into relative links.

**Setup:** Core `uri` package only.

```go
base, err := uri.Parse("https://example.test/docs/v1/guide.html")
if err != nil {
	return err
}

resolved, err := base.Resolve("../v2/intro.html#install")
// https://example.test/docs/v2/intro.html#install

relative, err := base.Relativize(resolved.String())
// ../v2/intro.html#install
```

**How it works and pitfalls:** `base.Resolve` enforces scheme-specific validation on the resulting URI (for example rejecting `http:g` without an authority), whereas `uri.ResolveString` performs pure RFC 3986 string resolution. `Relativize` returns the target unchanged if the scheme or authority differs.

## Encode and decode a `data:` URI with a byte limit

**Goal:** Convert a bounded stream into an RFC 2397 `data:` URI and decode its payload safely back to bytes.

**Setup:** Core `uri` package only.

```go
src := strings.NewReader("id,name\n1,Sample\n")
dataURI, err := uri.FromReader(src, 64*1024)
if err != nil {
	return err
}

payload, err := dataURI.DataBytes()
if err != nil {
	return err
}
```

**How it works and pitfalls:** `FromReader` refuses streams larger than `maxBytes` with `uri.ErrLimitExceeded` so untrusted readers cannot exhaust memory. `DataBytes` returns the raw decoded bytes without touching the filesystem.
