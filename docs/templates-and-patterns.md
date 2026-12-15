# Templates and patterns

Expand and reverse-extract RFC 6570 URI templates (Levels 1 to 4) and match component-level WHATWG URL patterns compiled to linear-time regular expressions.

## RFC 6570 URI templates

Parse a template once with `uri.ParseTemplate`, optionally supplying default variables, then expand it into a `*uri.URI` or raw string.

```go
tmpl, err := uri.ParseTemplate("https://example.test/books{/id}{?edition}")
if err != nil {
	return err
}

u, err := tmpl.Expand(uri.Variables{
	"id":      uri.StringValue("12"),
	"edition": uri.StringValue("second edition"),
})
// https://example.test/books/12?edition=second%20edition
```

### Variable types and modifiers

`uri.Variables` maps variable names to `uri.TemplateValue`:

- `uri.StringValue("value")` for scalar strings (supports `:maxLength` prefix modifiers on UTF-8 runes).
- `uri.ListValue("red", "green", "blue")` for ordered lists (supports `*` explode).
- `uri.AssocValue(uri.KeyValue{Key: "role", Value: "admin"})` for ordered key/value maps (supports `*` explode).

All eight RFC 6570 operators are supported: simple (`{var}`), reserved (`{+var}`), fragment (`{#var}`), label (`{.var}`), path segment (`{/var}`), path parameter (`{;var}`), form query (`{?var}`), and query continuation (`{&var}`).

### Strict expansion and default variables

- `tmpl.Expand(vars)` omits undefined variables as RFC 6570 specifies.
- `tmpl.ExpandOrFail(vars)` returns `uri.ErrTemplateExpansion` when any variable declared in the template is missing.
- `tmpl.WithDefaultVariables(defaults)` returns a new template with defaults filtered to the template's declared variable names.
- `tmpl.ExpandWithBase(vars, base)` and `tmpl.ExpandOrFailWithBase(vars, base)` resolve the expanded reference against a base URI.

### Extracting variables from URIs

Reverse-match a URI against a template with `Extract`, `ExtractOrFail`, or `Match`:

```go
tmpl, err := uri.ParseTemplate("https://example.test/books/{category}/{id}{?page}")
if err != nil {
	return err
}

res, err := tmpl.ExtractOrFail("https://example.test/books/go/42?page=3")
if err != nil {
	return err
}

category := *res.String("category") // "go"
id := *res.Integer("id")            // 42
page := *res.Integer("page")        // 3
```

`ExtractionResult` provides typed accessors (`String`, `Strings`, `Integer`, `Integers`, `Float`, `Floats`, `Boolean`, `Booleans`, `Host`, `Hosts`), `MissingNames()`, `IsSuccessful()`, and `Reasons()`.

Template extraction enforces a bounded backtracking budget and returns `uri.ErrLimitExceeded` on pathological inputs.

## URL patterns

`URLPattern` matches URIs component by component (`scheme`, `username`, `password`, `host`, `port`, `path`, `query`, `fragment`) using path-to-regexp syntax compiled to Go's linear-time RE2 (`regexp`) engine.

```go
pattern, err := uri.ParseURLPattern(`https://example.test/books/:category/:id(\d+)`)
if err != nil {
	return err
}

res, err := pattern.Extract("https://example.test/books/go/42")
if err != nil || res == nil {
	return err
}

category := *res.Components["path"].String("category") // "go"
id := *res.Components["path"].Integer("id")            // 42
```

### Building patterns with a base URL

Use `uri.NewURLPatternBuilder()` or `uri.URLPatternBuilderFrom(pattern, baseURL)` when building patterns programmatically or resolving relative path patterns against a base URL:

- Set component patterns with `.Scheme(...)`, `.Host(...)`, `.Port(...)`, `.Path(...)`, `.Query(...)`, `.Fragment(...)`, and `.BaseURL(...)`.
- Call `.Validate(patternType)` or `.Guard(patternType)` before `.Build(matchMode, patternType)`.
- Choose `uri.PatternMatchCaseSensitive` or `uri.PatternMatchCaseInsensitive` and `uri.PatternAbsolute` or `uri.PatternRelative`.

Because Go's `regexp` package implements RE2, unsupported PCRE backtracking constructs (such as lookarounds or backreferences) fail cleanly at pattern compile time with `uri.ErrSyntax` instead of risking exponential runtime.
