# Laravel adapter

Register `laraveluri.Package` in a Laravel for Go application to enforce startup-validated URI policy, inspect request URIs, and validate form fields against open redirects and disallowed hosts.

## Registration and configuration

Install the package with `laraveluri.New(...)`. Environment variables are read first, then any functional configuration callbacks run in order, and `Config.Validate()` runs at startup so invalid settings fail immediately before serving traffic.

```go
app, err := laravel.New(laravel.Options{
	Packages: []laravel.Package{
		laraveluri.New(func(cfg *laraveluri.Config) {
			cfg.BaseURI = "https://example.test"
			cfg.AllowedHosts = []string{"docs.example.test"}
			cfg.MaxLength = 4096
		}),
	},
})
```

| Environment variable | Config field | Default | Meaning |
| --- | --- | --- | --- |
| `URI_BASE_URI` | `BaseURI` | `APP_URL` if valid, else `""` | Absolute base URI used by `Resolve` and same-origin redirect checks |
| `URI_ALLOWED_SCHEMES` | `AllowedSchemes` | `http,https` | Comma-separated allowlist of permitted URI schemes |
| `URI_ALLOWED_HOSTS` | `AllowedHosts` | empty (any host for `ValidateURI`, origin-only for redirects) | Comma-separated canonical host allowlist |
| `URI_BLOCK_USERINFO` | `BlockUserInfo` | `true` | Rejects URIs containing username or password userinfo |
| `URI_ALLOW_RELATIVE_REDIRECTS` | `AllowRelativeRedirects` | `true` | Allows root-relative paths (`/dashboard`) in redirect checks |
| `URI_MAX_LENGTH` | `MaxLength` | `8192` | Maximum input byte length across `Service` and validation rules |

Startup fails if `MaxLength <= 0`, `AllowedSchemes` is empty or contains an invalid scheme, any entry in `AllowedHosts` is not a valid domain or IP literal, or `BaseURI` is not an absolute URI with a host (or contains userinfo when `BlockUserInfo` is enabled).

## Using the service

The package registers `*laraveluri.Service` in the application container and prepends global middleware attaching it to every request context:

- Inside HTTP handlers: `svc := laraveluri.From(r)`
- Inside validation rules or request contexts: `svc := laraveluri.FromContext(ctx)`
- Inside CLI commands or background workers: `svc := laravel.ServicesOf[*laraveluri.Service](ctx)`

### Service methods

- `svc.Parse(raw)` parses a URI reference within `MaxLength`.
- `svc.Resolve(raw)` resolves a reference against `BaseURI` (or parses an absolute URI when `BaseURI` is empty).
- `svc.ValidateURI(raw)` enforces `MaxLength`, rejects backslashes, checks `AllowedSchemes`, `BlockUserInfo`, and canonical `AllowedHosts`, and returns a `*uri.URI` with a canonical authority.
- `svc.ValidateRedirect(raw)` validates a `Location` redirect target against open-redirect vectors (see [Security](security.md)).
- `svc.RequestURI(r)` constructs a canonical absolute `*uri.URI` from `*web.Request`.

## Validation rules

Attach any of the four `validation.Rule` implementations to Laravel form structs:

| Constructor | Return type | Purpose | Per-field overrides |
| --- | --- | --- | --- |
| `laraveluri.Rule()` | `URIRule` | Validates an absolute URI against scheme, host, userinfo, and length policy | `.Schemes(...)`, `.Hosts(...)`, `.AllowUserInfo(bool)`, `.MaxLength(int)`, `.Message(string)` |
| `laraveluri.RedirectRule()` | `SafeRedirectRule` | Validates a safe redirect target (root-relative path, same origin, or allowed host) | `.BaseURI(string)`, `.AllowRelative(bool)`, `.AllowHosts(...)`, `.BlockUserInfo(bool)`, `.Message(string)` |
| `laraveluri.URNRule()` | `URNValidationRule` | Validates RFC 8141 URN syntax and optional namespace identifiers | `.NIDs(...)`, `.Message(string)` |
| `laraveluri.TemplateRule()` | `TemplateValidationRule` | Validates RFC 6570 URI template syntax | `.Message(string)` |

```go
type WebhookForm struct {
	CallbackURL string `json:"callback_url"`
	Next        string `json:"next"`
	ResourceURN string `json:"resource_urn"`
}

func (f *WebhookForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CallbackURL, rule.Required, laraveluri.Rule().Schemes("https").Hosts("hooks.example.test")),
		rule.Field(&f.Next, laraveluri.RedirectRule()),
		rule.Field(&f.ResourceURN, laraveluri.URNRule().NIDs("isbn", "oid")),
	)
}
```

All rules fail closed if an override is misconfigured (for example an invalid host or empty scheme list) and return fixed or custom messages without echoing raw URI values or credentials.
