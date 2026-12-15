# Security

Understand the trust boundaries, host and authority normalisation guarantees, open-redirect and SSRF defences, and resource bounds in `laravel-go-uri`.

For the full maintainer threat model, see [`design/threat-model.md`](../design/threat-model.md). To report a vulnerability privately, follow [`SECURITY.md`](../SECURITY.md).

## Trust boundaries

- **Untrusted:** Raw URI, URN, host, authority, query string, and redirect strings from HTTP clients, webhooks, or external APIs.
- **Trusted:** Application configuration (`laraveluri.Config`, `BaseURI`, `AllowedSchemes`, `AllowedHosts`), application-authored URI templates and URL patterns, and local paths passed to `FromFileContents` or `ToFileContents`.

## Host and authority normalisation

URIs parsed from untrusted input can disguise hosts to bypass naive string allowlists. `laravel-go-uri` enforces the following rules:

- **Userinfo `@` and backslash confusion:** `ParseAuthority` rejects multiple unencoded `@` characters (the second `@` fails `HostRecord` validation) and rejects backslashes in hosts. `EncodeUser` and `EncodePassword` percent-encode reserved delimiters including `@`, `/`, `?`, `#`, and `\`. `URI.Origin()` omits userinfo. `laraveluri` blocks userinfo by default (`BlockUserInfo = true`).
- **Non-canonical IPv4 and distinct IPv6 identities:** `IPv4ToDecimal` enforces WHATWG remaining-byte bounds on the final label (no carry into earlier octets) and converts octal (`0177.0.0.1`), hexadecimal (`0x7f000001`), decimal integer (`2130706433`), shorthand (`127.1`), trailing-dot, IPv4-mapped IPv6, and 6to4 inputs when classifying IPv4 addresses. `URI.Origin()`, `BaseURI`, and `laraveluri` preserve full compressed IPv6 identity for 6to4 (`[2002:...]`) and IPv4-mapped IPv6 (`[::ffff:...]`) hosts instead of collapsing them into IPv4 origins or IPv4 allowlist entries.
- **IDN and percent-encoded hosts:** `IDNAToASCII` uses UTS #46 with `UseSTD3Rules`, `CheckBidi`, `CheckContextJ`, and `NonTransitionalToASCII`, preventing Unicode characters from mapping to ASCII URI delimiters. `HostRecord` and `NormalizeHost` decode unreserved percent-encoded octets (such as `%2E` to `.`) and lowercase ASCII labels.
- **IPv6 zone identifiers:** RFC 6874 zone IDs (`%25eth0`) are permitted only on native IPv6 link-local `fe80::/10` addresses (excluding IPv4-mapped `::ffff:169.254.x.x`) in the core parser and rejected outright by `laraveluri` host validation.
- **Control characters:** C0 control bytes (`\x00`–`\x1F`) and `\x7F` are rejected across URI, authority, encoder (`DecodeAll` rejects `%00` and other encoded C0 bytes), query, and URN parsers.

## Open-redirect defence and validation rules

`laraveluri.Service.ValidateRedirect` and `laraveluri.RedirectRule()` defend against redirect bypasses:

- Rejects raw backslashes (`\`), raw or percent-encoded control characters (`\r`, `\n`, `\x00`), and network-path prefixes (`//evil.test`, `///evil.test`).
- Permits root-relative paths (`/dashboard?tab=1`) only when `AllowRelativeRedirects` is `true`, the URI has neither scheme nor authority, and the percent-decoded path does not begin with `//` or `/\`.
- For absolute URIs, requires an allowed scheme, enforces `BlockUserInfo`, canonicalises the authority, and requires either an exact origin match with `BaseURI` or a canonical host match in `AllowedHosts`.
- Because `validation.Rule` returns only pass or fail without rewriting the bound form field, `laraveluri.Rule()` and `laraveluri.RedirectRule()` reject non-canonical host spellings (such as octal, hexadecimal, integer, shorthand, or trailing-dot IPv4 aliases, uncompressed IPv6, or percent-encoded ASCII hosts). When using `Service.ValidateURI` or `Service.ValidateRedirect` directly, always pass the returned `target.String()` to your HTTP client or `Location` header rather than the raw input.

## SSRF responsibilities for your application

Canonicalising the URI host eliminates parser-differential bypasses, but **applications making outbound HTTP requests must still validate the resolved IP address after DNS lookup** (for example in a custom `net.Dialer.Control` callback) to block loopback, link-local, metadata (`169.254.169.254`), and private RFC 1918 ranges and prevent DNS rebinding.

## Limits, filesystem helpers, and credentials

- **Resource bounds:** `Template.Extract` checks input length before scanning and meters both search steps and bytes examined (`uri.ErrLimitExceeded`). `ExtractQuery` enforces a maximum bracket nesting depth (`uri.ErrLimitExceeded`). `URLPattern` compiles to Go's linear-time RE2 engine. `laraveluri` enforces `MaxLength` (default `8192` bytes). When calling core `uri.Parse` or `DataBytes` directly on untrusted `data:` URIs, bound the input byte length before parsing.
- **Filesystem helpers:** Parsing `file:` or `data:` URIs never accesses the filesystem. `FromFileContents` and `ToFileContents` are explicit local-file helpers; never pass untrusted user paths to them. Use `FromReader(r, maxBytes)` to bound memory when encoding streams.
- **Credential redaction:** Core error messages omit raw URI strings so passwords never appear in logs or validation failures. Call `u.Redacted()` when logging URIs that may contain userinfo.
