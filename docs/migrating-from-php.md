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

- **Credential-free error messages:** PHP exceptions often interpolate the raw URI string into the exception message. Go returns `*uri.Error` containing the operation name and a static sentinel category (`ErrSyntax`, `ErrConversionFailed`, and so on) without echoing raw URI inputs that may include passwords.
- **Default IDNA hyphen checks:** The default UTS #46 profile checks ASCII label hyphens. Pass explicit `uri.IDNAOption` flags when you need PHP's permissive plain-ASCII edge-hyphen behaviour.
- **Resource bounds for untrusted input:** `Template.Extract` enforces a bounded backtracking budget and `ExtractQuery` enforces a maximum bracket nesting depth, returning `uri.ErrLimitExceeded` instead of running without bound.
- **RE2 regular expressions in `URLPattern`:** Go compiles custom `URLPattern` regular expressions with RE2 (linear-time), so PCRE-only constructs such as lookarounds or backreferences fail at compile time with `uri.ErrSyntax`.
- **No `league/uri-components`:** Query and path modifier value objects from the separate `league/uri-components` package are out of scope for `v0.1.0`.

## Differences from Go's `net/url`

`laravel-go-uri` does not wrap `net/url.Parse` for parsing because `net/url` diverges from RFC 3986 and `league/uri` in several ways:

- `net/url` collapses an empty query (`?`) or fragment (`#`) unless checked via `ForceQuery`, and cannot distinguish absent vs empty host (`///path` vs `/path`). `uri.Components` uses pointer fields (`*string`, `*int`) to preserve every empty-vs-absent distinction.
- `net/url.Parse` does not validate scheme-specific rules (`http://`, `data:`, `mailto:`, `blob:`, `urn:`) or strip scheme default ports (`:80` for `http`, `:443` for `https`).
- `net/url.URL.ResolveReference` does not implement `league/uri`'s full RFC 3986 normalisation, relativisation, IDN, IPv4 octal/hex/mapped conversion, or RFC 6570 templates.

Use `uri.FromNetURL(u)` and `u.ToNetURL()` when interoperating with `net/http`.
