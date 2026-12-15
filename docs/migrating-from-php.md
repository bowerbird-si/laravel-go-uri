# Migrating from PHP

Map `league/uri` 7.10.1 and `league/uri-interfaces` 7.10.1 classes to `laravel-go-uri`, and note the deliberate differences from PHP and Go's `net/url`.

## Side-by-side example

PHP (`league/uri` 7.10.1):

```php
use League\Uri\Builder;
use League\Uri\Uri;
use League\Uri\UriTemplate;

$base = Uri::new('https://example.test/books/one/');
$resolved = $base->resolve('../cover.png');

$built = (new Builder())
    ->scheme('https')
    ->host('example.test')
    ->path('/books')
    ->build();

$tmpl = new UriTemplate('https://example.test/books{/id}{?edition}');
$expanded = $tmpl->expand(['id' => '12', 'edition' => 'second edition']);
```

Go (`laravel-go-uri`):

```go
base, err := uri.Parse("https://example.test/books/one/")
resolved, err := base.Resolve("../cover.png")

built, err := uri.NewBuilder().
	Scheme(uri.StrPtr("https")).
	Host(uri.StrPtr("example.test")).
	Path("/books").
	Build()

tmpl, err := uri.ParseTemplate("https://example.test/books{/id}{?edition}")
expanded, err := tmpl.Expand(uri.Variables{
	"id":      uri.StringValue("12"),
	"edition": uri.StringValue("second edition"),
})
```

## API mapping

| PHP (`league/uri` / `league/uri-interfaces`) | Go (`github.com/bowerbird-si/laravel-go-uri`) |
| --- | --- |
| `Uri::new($s)` / `Uri::tryNew($s)` / `Uri::parse($u, $base)` | `uri.Parse(s)` / `uri.TryParse(s)` / `uri.ParseWithBase(u, base)` |
| `Uri::fromComponents($c)` / `$u->toComponents()` | `uri.FromComponents(c)` / `u.ToComponents()` |
| `Uri::fromData(...)` / `fromFileContents(...)` / `toFileContents(...)` | `uri.FromData(...)` / `uri.FromDataString(...)` / `uri.FromFileContents(...)` / `uri.FromReader(...)` / `u.ToFileContents(...)` |
| `Uri::fromUnixPath` / `fromWindowsPath` / `fromRfc8089` | `uri.FromUnixPath` / `uri.FromWindowsPath` / `uri.FromRFC8089` |
| `Uri::fromServer($_SERVER)` | `uri.FromServer(server)` / `laraveluri.From(r).RequestURI(r)` |
| `Http::new($s)` / `HttpFactory::createUri($s)` | `uri.ParseHTTP(s)` / `uri.HTTPFromComponents(c)` |
| `BaseUri::from($s)` / `UriResolver` / `UriInfo` | `uri.ParseBaseURI(s)` / `uri.Resolve` / `uri.Relativize` |
| `new Builder()` | `uri.NewBuilder()` |
| `UriString::parse` / `build` / `normalize` / `resolve` | `uri.ParseComponents` / `uri.BuildComponents` / `uri.NormalizeString` / `uri.ResolveString` |
| `Encoder::encode*` / `decode*` / `normalize*` | `uri.Encode*` / `uri.Decode*` / `uri.Normalize*` |
| `HostRecord::from` / `Idna\Converter` / `IPv4\Converter` / `IPv6\Converter` | `uri.NewHostRecord` / `uri.IDNAToASCII` / `uri.IPv4ToDecimal` / `uri.IPv6Compress` |
| `QueryString::parse` / `build` / `extract` / `compose` | `uri.ParseQuery` / `uri.BuildQuery` / `uri.ExtractQuery` / `uri.ComposeQuery` |
| `Urn::new` / `Urn::fromRfc2141` | `uri.ParseURN` / `uri.URNFromRFC2141` |
| `new UriTemplate($t)` | `uri.ParseTemplate(t)` |
| `UrlPattern::from($p)` / `UrlPatternBuilder::from($p)` | `uri.ParseURLPattern(p)` / `uri.URLPatternBuilderFrom(p, base)` |
| `SyntaxError`, `ConversionFailed`, `TemplateCanNotBeExpanded`, `VariableCanNotBeExtracted` | `errors.Is(err, uri.ErrSyntax)`, `uri.ErrConversionFailed`, `uri.ErrTemplateExpansion`, `uri.ErrTemplateExtraction` |

## Deliberate differences from PHP

- **Origin and `BaseURI` IPv6 identity (`uri.origin`, `base_uri.info`):** `URI.Origin()`, `BaseURI`, and `laraveluri` preserve full compressed IPv6 identity for 6to4 (`[2002:...]`) and IPv4-mapped IPv6 (`[::ffff:...]`) hosts instead of collapsing them into IPv4, preventing cross-endpoint origin confusion. Embedded-IPv4 extraction remains available via `IPv4ToDecimal` and `IsIPv4`.
- **IPv4 strict bounds and round-trip hex (`ipv4.convert`):** `IPv4ToDecimal` enforces WHATWG remaining-byte bounds on the final label without carrying into preceding octets, and `IPv4ToHex` emits a zero-padded 8-digit hexadecimal integer (`0x%08x`) that round-trips cleanly back to the same address.
- **Control-byte rejection in `DecodeAll` (`encoder.decode`):** `DecodeAll` rejects percent-encoded C0 control bytes (including `%00` NUL) with `uri.ErrSyntax` rather than returning raw control bytes.
- **Default IDNA hyphen checks (`idna.to_ascii`):** The default UTS #46 profile checks ASCII label hyphens. Pass explicit `uri.IDNAOption` flags when you need PHP's permissive plain-ASCII edge-hyphen behaviour.
- **Deterministic key order in `ComposeQuery` (`query_string.compose`):** `ComposeQuery` defaults to RFC 1738 encoding like PHP and sorts Go map keys deterministically because Go maps have undefined iteration order. Use `BuildQuery` with `[]uri.QueryPair` when input order matters.
- **Typed extraction getters (`template.extract_typed`, `url_pattern.result_typed`):** `ExtractionResult` provides string, integer, float, boolean, and host getters, and `ComponentResult` provides string, integer, float, and boolean getters; both omit PHP-specific `DateTimeImmutable` and `BackedEnum` getters.
- **Credential-free error messages:** Go errors return `*uri.Error` containing the operation name and static category (`ErrSyntax`, `ErrConversionFailed`, `ErrTemplateExpansion`, `ErrTemplateExtraction`, `ErrLimitExceeded`) without echoing raw URI inputs that may contain passwords.
- **Resource bounds and RE2:** `Template.Extract` enforces bounded search steps and scanned bytes and `ExtractQuery` enforces a maximum bracket nesting depth (`uri.ErrLimitExceeded`). `URLPattern` compiles custom regex groups with Go's linear-time RE2 engine rather than PCRE.
- **No `league/uri-components`:** Query and path modifier value objects from the separate `league/uri-components` package are out of scope for `v0.1.0`.

## Differences from Go's `net/url`

`laravel-go-uri` does not wrap `net/url.Parse` for parsing because `net/url` diverges from RFC 3986 and `league/uri` in several ways:

- While Go 1.27's `net/url` preserves empty queries via `ForceQuery` and distinguishes `/path` from `///path` on round-trip, it drops an empty fragment delimiter (`#`) and does not expose pointer-typed absent-vs-empty fields across all eight RFC 3986 components (`scheme`, `user`, `pass`, `host`, `port`, `path`, `query`, `fragment`).
- `net/url.Parse` does not enforce scheme-specific validation (`http://`, `data:`, `mailto:`, `blob:`, `urn:`) or strip scheme default ports (`:80` for `http`, `:443` for `https`).
- `net/url` does not implement `league/uri`'s RFC 3986 normalisation, relativisation, UTS #46 IDNA, IPv4/IPv6 converters, `data:`/`file:`/`urn:` helpers, RFC 6570 templates, or WHATWG-style URL patterns.

Use `uri.FromNetURL(u)` and `u.ToNetURL()` when interoperating with `net/http`.
