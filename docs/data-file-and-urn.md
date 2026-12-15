# Data, file, URN, and queries

Create and decode RFC 2397 `data:` URIs, convert Unix and Windows paths to `file:` and RFC 8089 URIs, manipulate RFC 8141 URNs, and parse or compose query strings.

## Data URIs (RFC 2397)

`uri.FromData` builds a validated `data:` URI from raw bytes (defaulting empty media types to `text/plain;charset=us-ascii`), and `uri.FromDataString` parses an existing `data:` URI string:

```go
u, err := uri.FromData([]byte("Hello, World!"))
// data:text/plain;charset=us-ascii,Hello%2C%20World%21

parsed, err := uri.FromDataString(u.String())
raw, err := parsed.DataBytes()
// raw = []byte("Hello, World!")
```

For binary streams and trusted local files:

- `uri.FromReader(r, maxBytes)` reads up to `maxBytes`, detects the MIME type, and returns a base64-encoded `data:` URI (returning `uri.ErrLimitExceeded` if the stream exceeds `maxBytes`).
- `uri.FromFileContents(path)` reads a trusted local file into a base64 `data:` URI.
- `u.WriteDataTo(w)` streams decoded bytes to an `io.Writer`, and `u.ToFileContents(dest)` writes them to a trusted destination path.

Never pass untrusted user-controlled paths to `FromFileContents` or `ToFileContents`.

## File URIs and RFC 8089

Convert between OS paths and `file:` URIs without touching the filesystem:

- `uri.FromUnixPath("/var/data/report 1.csv")` produces `file:///var/data/report%201.csv`; `u.ToUnixPath()` decodes it back.
- `uri.FromWindowsPath(`C:\Users\Public\report.txt`)` produces `file:///C:/Users/Public/report.txt`; UNC paths (`\\server\share\file.txt`) preserve the host; `u.ToWindowsPath()` restores backslashes.
- `uri.FromRFC8089("file:/etc/hosts")` normalises single-slash local file URIs to `file:///etc/hosts` and strips `localhost` authority; `u.ToRFC8089()` formats local files back to `file:/...`.
- `u.IsLocalFile()` reports `true` only when the scheme is `file` and the authority is empty, absent, or `localhost`.

## URNs (RFC 8141 and RFC 2141)

Parse, inspect, modify, normalise, compare, and resolve URNs independently of generic hierarchical URIs:

```go
urn, err := uri.ParseURN("urn:EXAMPLE:animal:ferret:nose?+res?=query#frag")
if err != nil {
	return err
}

fmt.Println(urn.NID())              // EXAMPLE
fmt.Println(urn.NSS())              // animal:ferret:nose
fmt.Println(urn.Normalize())        // urn:example:animal:ferret:nose?+res?=query#frag
fmt.Println(urn.ToRFC2141())        // urn:EXAMPLE:animal:ferret:nose
```

- Modify parts immutably with `WithNID`, `WithNSS`, `WithRComponent`, `WithQComponent`, and `WithFComponent`.
- Compare with `urn.Equals(other, uri.URNComparisonExcludeComponents)` (RFC 8141 URN-equivalence ignoring `r`, `q`, and `f` components) or `uri.URNComparisonIncludeComponents`.
- Expand a URN's components into a target URI with `urn.Resolve(template)` using `{nid}`, `{nss}`, `{r_component}`, `{q_component}`, and `{f_component}`.

## Query strings and key-value pairs

Unlike `net/url.ParseQuery`, `uri.ParseQuery` preserves pair order, distinguishes absent values (`flag`) from empty values (`flag=`), and avoids PHP dot/space mangling unless requested:

```go
pairs, err := uri.ParseQuery(uri.StrPtr("a=1&flag&b=hello%20world"), uri.RFC3986Query())
if err != nil {
	return err
}

rebuilt, err := uri.BuildQuery(pairs, uri.RFC3986Query())
// a=1&flag&b=hello%20world
```

- Use `uri.NewKeyValueConverter(separator)`, `uri.RFC3986Query()`, `uri.RFC1738Query()`, or `uri.FormDataQuery()` for custom separators and encoding maps (`+` vs `%20`).
- Use `uri.ExtractQuery` with `uri.QueryExtractUnmangled`, `uri.QueryExtractLossless`, or `uri.QueryExtractNative` to expand bracketed PHP query syntax (`filter[status][]=open`). Nesting depth is bounded and returns `uri.ErrLimitExceeded` when exceeded.
- Use `uri.ComposeQuery` with `uri.QueryComposeNative`, `uri.QueryComposeCompatible`, `uri.QueryComposeSafe`, `uri.QueryComposeEnumCompatible`, or `uri.QueryComposeEnumLenient`.
