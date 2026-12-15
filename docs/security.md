# Security

Understand the trust boundaries, host and authority normalisation guarantees, open-redirect and SSRF defences, and resource bounds in `laravel-go-uri`.

For the full maintainer threat model, see [`design/threat-model.md`](../design/threat-model.md). To report a vulnerability privately, follow [`SECURITY.md`](../SECURITY.md).

## Trust boundaries

- **Untrusted:** Raw URI, URN, host, authority, query string, and redirect strings from HTTP clients, webhooks, or external APIs.
- **Trusted:** Application configuration (`laraveluri.Config`, `BaseURI`, `AllowedSchemes`, `AllowedHosts`), application-authored URI templates and URL patterns, and local paths passed to `FromFileContents` or `ToFileContents`.

## Host and authority normalisation

URIs parsed from untrusted input can disguise hosts to bypass naive string allowlists. `laravel-go-uri` enforces the following rules:

- **Userinfo `@` and backslash confusion:** `ParseAuthority` rejects multiple unencoded `@` characters (the second `@` fails `HostRecord` validation) and rejects backslashes in hosts. `EncodeUser` and `EncodePassword` percent-encode reserved delimiters including `@`, `/`, `?`, `#`, and `\`. `URI.Origin()` omits userinfo. `laraveluri` blocks userinfo by default (`BlockUserInfo = true`).
- **Non-canonical IPv4 forms:** `IPv4ToDecimal` converts octal (`0177.0.0.1`), hexadecimal (`0x7f000001`), decimal integer (`2130706433`), shorthand (`127.1`), trailing-dot, IPv4-mapped IPv6 (`[::ffff:127.0.0.1]`), and 6to4 (`[2002:7f00:0001::]`) representations. `laraveluri` unmaps IPv4-mapped IPv6 addresses and canonicalises IPv4 literals before comparing hosts.
- **IDN and percent-encoded hosts:** `IDNAToASCII` uses UTS #46 with `UseSTD3Rules`, `CheckBidi`, `CheckContextJ`, and `NonTransitionalToASCII`, preventing Unicode characters from mapping to ASCII URI delimiters. `HostRecord` and `NormalizeHost` decode unreserved percent-encoded octets (such as `%2E` to `.`) and lowercase ASCII labels.
- **IPv6 zone identifiers:** RFC 6874 zone IDs (`%25eth0`) are permitted only on link-local `fe80::/10` addresses in the core parser and rejected outright by `laraveluri` host validation.
- **Control characters:** C0 control bytes (`\x00`–`\x1F`) and `\x7F` are rejected across URI, authority, encoder, query, and URN parsers.

## Open-redirect defence

`laraveluri.Service.ValidateRedirect` and `laraveluri.RedirectRule()` defend against common redirect bypasses:

- Rejects raw and percent-encoded control characters (`\r`, `\n`, `\x00`) and backslashes (`\`).
- Rejects protocol-relative network-path targets (`//evil.test`, `///evil.test`) and decoded `/\` prefixes.
- Permits root-relative paths (`/dashboard?tab=1`) only when `AllowRelativeRedirects` is `true` and the URI has neither scheme nor authority.
- For absolute URIs, requires an allowed scheme, enforces `BlockUserInfo`, canonicalises the authority, and requires either an exact origin match with `BaseURI` or a canonical host match in `AllowedHosts`.
- Always redirect to the returned `target.String()`, not the original raw parameter.

## SSRF responsibilities for your application

Canonicalising the URI host eliminates parser-differential bypasses, but **applications making outbound HTTP requests must still validate the resolved IP address after DNS lookup** (for example in a custom `net.Dialer.Control` callback) to block loopback, link-local, metadata (`169.254.169.254`), and private RFC 1918 ranges and prevent DNS rebinding.

## Limits, filesystem helpers, and credentials

- **Resource bounds:** `Template.Extract` enforces a bounded backtracking step limit and `ExtractQuery` enforces a maximum bracket nesting depth (`uri.ErrLimitExceeded`). `URLPattern` compiles to Go's linear-time RE2 engine. `laraveluri` enforces `MaxLength` (default `8192` bytes).
- **Filesystem helpers:** Parsing `file:` or `data:` URIs never accesses the filesystem. `FromFileContents` and `ToFileContents` are explicit local-file helpers; never pass untrusted user paths to them. Use `FromReader(r, maxBytes)` to bound memory when encoding streams.
- **Credential redaction:** Core error messages omit raw URI strings so passwords never appear in logs or validation failures. Call `u.Redacted()` when logging URIs that may contain userinfo.
