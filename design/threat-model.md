# Threat model

`laravel-go-uri` parses, builds, normalises, resolves, relativises, and matches untrusted URI, URN, query string, RFC 6570 URI template, and URL pattern strings.

## Trust boundaries

| Trusted | Untrusted |
| --- | --- |
| Application configuration (`laraveluri.Config`, allowlisted schemes, hosts, max lengths, base URIs) and application-authored URI templates / URL patterns | Raw URI, URN, authority, host, path, query, fragment, and redirect-target strings supplied by HTTP clients, webhooks, or external APIs |
| Local filesystem paths explicitly supplied by trusted application code to `FromFileContents` / `ToFileContents` | Data URI payloads, percent-encoded sequences, IDN/Unicode labels, non-canonical IPv4/IPv6 forms, userinfo fields, and nested query parameters |

Adversaries:

- A remote attacker supplying crafted redirect targets, webhook URLs, callback URIs, or API endpoints to trigger open redirects, SSRF against loopback/private/link-local hosts, parser differentials between this library and downstream HTTP clients, or credential leakage.
- A remote attacker supplying deeply nested query keys, adversarial URI template extraction inputs, or oversized/malformed `data:` URIs to exhaust CPU or memory.

## Assets

- Integrity of host, scheme, port, and authority classification: downstream allowlists and SSRF/redirect guards rely on unambiguous scheme, host, port, and origin extraction.
- Integrity of path and network-path boundaries: relative paths must never silently upgrade into network-path (`//evil.test`) or scheme-bearing (`javascript:alert(1)`) references.
- Confidentiality of credentials embedded in URI userinfo: passwords must not leak into error strings or logs.
- Availability of server CPU and memory when parsing untrusted URIs, query strings, templates, or URL patterns.

## Threats and mitigations

| Threat | Mitigation | Where |
| --- | --- | --- |
| Authority / userinfo `@` and backslash confusion (SSRF & open redirect, e.g. `https://good.test@evil.test`, `https://evil.test\@good.test`) | Strict RFC 3986 authority splitting rejects multiple unencoded `@` characters (second `@` fails `HostRecord` validation) and rejects `\` in hosts. Userinfo percent-encodes reserved delimiters (`@`, `/`, `?`, `#`, `\`). `Origin()` strips userinfo entirely, and `laraveluri` blocks userinfo by default (`BlockUserInfo = true`). | `uri_string.go`, `host.go`, `encoder.go`, `uri.go`, `laraveluri/` |
| Open redirect via network-path or backslash-prefixed paths (`//evil.test`, `///evil.test`, `/\evil.test`) | `ParseComponents` and `Parse` preserve empty hosts (`///evil.test` has `HasHost() == true`, `IsNetworkPath() == true`, `IsAbsolutePath() == false`). Backslashes in paths are percent-encoded (`%5C`). `NormalizeString` and `URI.WithPath` guard authority-less paths starting with `//` using the `/.//` prefix. `HTTP.Path()` collapses leading `//` per PSR-7. `laraveluri.Service.ValidateRedirect` rejects raw backslashes, network-path `//` prefixes, control bytes (raw or decoded), and decoded root-relative `//` or `/\` prefixes. | `uri_string.go`, `uri.go`, `http.go`, `laraveluri/uri.go` |
| SSRF / origin confusion via non-canonical IPv4 and IPv6 forms (octal `0177.0.0.1`, hex `0x7f000001`, integer `2130706433`, shorthand `127.1`, trailing dot, overflowing final label, 6to4 `[2002:...]`, IPv4-mapped IPv6 `[::ffff:...]`) | `IPv4ToDecimal` implements the WHATWG IPv4 number parser with exact `uint64` overflow and remaining-byte width checks on the final label (no carry into earlier octets), and `IPv4ToHex` formats a zero-padded 8-digit hex integer (`0x%08x`) that round-trips cleanly. `Origin()`, `BaseURI`, and `laraveluri` preserve full compressed IPv6 identity (never collapsing 6to4 or IPv4-mapped IPv6 into IPv4) while canonicalising IPv4 aliases. | `ipv4.go`, `ipv6.go`, `uri.go`, `base_uri.go`, `laraveluri/uri.go` |
| Parser differential between validation rules and downstream HTTP clients | Because `validation.Rule` returns only pass/fail without modifying the validated string, `laraveluri.Rule()` and `laraveluri.RedirectRule()` reject non-canonical host spellings (octal/hex/integer/shorthand/trailing-dot IPv4, uncompressed IPv6, percent-encoded ASCII hosts). Callers wishing to accept and normalise aliases consume the `*uri.URI` returned by `Service.ValidateURI` / `Service.ValidateRedirect`. | `laraveluri/rules.go`, `laraveluri/uri.go` |
| SSRF / host confusion via IDN / Unicode / percent-encoding | `IDNAToASCII` applies UTS #46 with `UseSTD3Rules`, `CheckBidi`, `CheckContextJ`, and `NonTransitionalToASCII` by default (including explicit `IDNABidi` error classification), preventing Unicode characters from mapping to ASCII URI delimiters. `HostRecord` and `NormalizeHost` decode unreserved percent-encoded octets (including `%2E` -> `.`), lowercase ASCII labels, and convert valid IDNs to Punycode ASCII. | `idna.go`, `host.go`, `encoder.go`, `uri_string.go` |
| IPv6 zone identifier smuggling | RFC 6874 zone identifiers (`%25<zone>`) are accepted only on native IPv6 link-local `fe80::/10` addresses (explicitly excluding IPv4-mapped `::ffff:169.254.x.x`) and must contain no non-ASCII or gen-delim characters. `laraveluri` rejects scoped IPv6 hosts outright. | `host.go`, `ipv6.go`, `laraveluri/uri.go` |
| Control character / CRLF / header-injection smuggling (`\r`, `\n`, `\x00`, `\t`, DEL) | `ParseComponents`, `Parse`, `Builder`, `Encoder.Decode*`, `KeyValueConverter`, and `ParseURN` reject C0 control characters (`\x00`–`\x1F`) and `\x7F`. `DecodeAll` rejects percent-encoded C0 control bytes including `%00`. `Parse` rejects leading/trailing whitespace and encodes internal spaces to `%20`. | `uri_string.go`, `uri.go`, `builder.go`, `encoder.go`, `query_string.go`, `urn.go` |
| Path traversal via percent-encoded dot segments (`%2e%2e`, `.`, `..`) | `NormalizeString` decodes `%2E`/`%2e` before applying RFC 3986 §5.2.4 `RemoveDotSegments`, preserving leading `/` on absolute paths even when `..` overshoots root, and prefixes `./` when a relative first segment contains `:`. | `uri_string.go`, `uri.go` |
| Arbitrary local file read/write or memory exhaustion via `data:` or `file:` URI helpers | `FromFileContents` and `ToFileContents` are explicit filesystem APIs documented for trusted paths only; parsing a `file:` or `data:` URI never touches the filesystem. `FromReader` enforces an explicit byte limit (`maxBytes`). Callers parsing untrusted `data:` URIs with core `Parse` must cap input length first (as `laraveluri` does via `MaxLength`). | `uri_data_file.go`, `docs/security.md` |
| Backtracking / regex DoS in URI template extraction, URL patterns, and nested query extraction | `URLPattern` compiles to Go's linear-time RE2 (`regexp`) engine. `Template.Extract` checks input length before scanning and meters both backtracking steps and bytes examined during delimiter/literal scans (`ErrLimitExceeded`). `ExtractQuery` enforces a maximum bracket nesting depth (`ErrLimitExceeded`). | `template.go`, `url_pattern.go`, `query_string.go` |
| Credential leakage in errors and logs | Error messages from URI, authority, and userinfo validation contain only static operation names and error categories without echoing raw URI strings or passwords; `URI.Redacted()` replaces passwords with `REDACTED` for safe logging. | `errors.go`, `uri.go`, `laraveluri/rules.go` |

## Assumptions

- Host-level SSRF protection requires applications to validate the resolved IP address after DNS lookup (to defend against DNS rebinding), in addition to using canonical URI/origin checks from this package.
- Core `Parse` and `DataBytes` operate on caller-supplied strings; callers accepting untrusted `data:` URIs directly in the core package must bound input size before parsing.
- `FromFileContents` and `ToFileContents` operate on caller-supplied paths; applications must never pass untrusted user input directly as a filesystem path.
- `FromServer` and `RequestURI` trust the request/server metadata provided by the caller; untrusted `Host` headers must be validated against an application allowlist before constructing external links.

## Pre-release verification

Before releasing, run the independent `review-port` audit, the independent `gpt-6.2-astra` security review at `xhigh`, all conformance and security tests, and all 14 Go fuzz targets (`FuzzParse`, `FuzzParseComponents`, `FuzzNormalize`, `FuzzHostRecord`, `FuzzIPv4ToDecimal`, `FuzzParseURN`, `FuzzTemplateExpandExtract`, `FuzzTemplateExtract`, `FuzzDataURI`, `FuzzURLPattern`, `FuzzQueryString`, `laraveluri.FuzzValidateURI`, `laraveluri.FuzzValidateRedirect`, `laraveluri.FuzzRules`) over their committed seed corpora.
