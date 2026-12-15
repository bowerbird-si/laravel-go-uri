# Troubleshooting

Diagnose common parsing errors, port boundary differences, IDNA validation failures, and redirect rejections in `laravel-go-uri`.

## `Builder.Build()` rejects port 65535 while `ParseHTTP` accepts it

- **Symptom:** `uri.NewBuilder().Port(uri.IntPtr(65535)).Build()` (and `.Guard()`) returns `uri.ErrSyntax`, while `uri.ParseHTTP("https://example.test:65535")` succeeds.
- **Cause:** This matches `league/uri` 7.10.1: `Builder.Port` returns the builder for chaining, and `Build` / `Guard` enforce `$port >= 0 && $port < 65535` (accepting `0..65534`), whereas `Http` accepts `0..65535` and `Uri` accepts any non-negative integer.
- **Fix:** Use `uri.FromComponents` or `uri.ParseHTTP` if you need port `65535`, or check ports against `0..65534` before calling `Builder.Build()`.

## `URI.Resolve("http:g")` returns `ErrSyntax` while `ResolveString` succeeds

- **Symptom:** `base.Resolve("http:g")` returns `uri.ErrSyntax`, whereas `uri.ResolveString("http:g", base.String())` returns `"http:g"`.
- **Cause:** RFC 3986 §5.4 defines `"http:g"` as a strict resolution result with scheme `http` and no authority. `uri.ResolveString` (like PHP's `UriString::resolve`) returns the RFC 3986 string, while `URI.Resolve` constructs a `URI` and enforces `http`'s scheme rule requiring a non-empty host.
- **Fix:** Use `uri.ResolveString` when you want pure RFC 3986 string resolution without scheme-specific validation.

## `URI.Parse` rejects URIs with leading or trailing whitespace

- **Symptom:** `uri.Parse(" https://example.test ")` returns `uri.ErrSyntax`.
- **Cause:** Matches `League\Uri\Uri::new()`, which rejects leading or trailing whitespace and control characters (`\r`, `\n`, `\t`, `\x00`) while encoding internal spaces to `%20`.
- **Fix:** Trim intentional user-entered whitespace before parsing if appropriate, and reject inputs containing CR, LF, or NUL bytes.

## `IDNAToASCII` reports a hyphen error on plain ASCII labels

- **Symptom:** `uri.IDNAToASCII("-example.test")` reports an error by default.
- **Cause:** The default UTS #46 profile checks ASCII label hyphens for stricter hostname safety.
- **Fix:** Pass explicit `uri.IDNAOption` flags (for example `uri.IDNAToASCII("-example.test", uri.IDNA2008ASCIIOptions)`) if you need PHP's permissive plain-ASCII edge-hyphen handling.

## `laraveluri.RedirectRule()` rejects a seemingly valid redirect target

- **Symptom:** A redirect like `//example.test/home`, `/\example.test`, `https://user:pass@[::1]/`, or `https://other.test/` fails validation.
- **Cause:** `ValidateRedirect` blocks protocol-relative URLs (`//`), backslashes (`\`), control characters (raw or percent-encoded), userinfo (when `BlockUserInfo` is true), and cross-origin hosts that are not listed in `AllowedHosts` or equal to `BaseURI`'s origin.
- **Fix:** Pass a root-relative path starting with a single slash (`/home`), set `URI_BASE_URI` (or `APP_URL`) to your site origin, or explicitly list trusted redirect hosts in `URI_ALLOWED_HOSTS` / `.AllowHosts(...)`.

## `Template.Extract` or `ExtractQuery` returns `ErrLimitExceeded`

- **Symptom:** Calling `Extract` on a template or `ExtractQuery` on a query string returns `uri.ErrLimitExceeded`.
- **Cause:** The input triggered the backtracking step budget in template extraction or the maximum bracket nesting depth in query extraction.
- **Fix:** Reject the untrusted input with HTTP 400 or 422; do not retry blindly with the same payload.

## `URLPattern` fails to compile a PCRE regex group

- **Symptom:** `uri.ParseURLPattern` returns `uri.ErrSyntax` on a group using lookahead `(?=...)` or backreferences `\1`.
- **Cause:** Go compiles `URLPattern` groups with RE2 (`regexp`), which guarantees linear-time matching and intentionally omits backtracking-only PCRE features.
- **Fix:** Rewrite the group expression using RE2-compatible character classes and quantifiers.
