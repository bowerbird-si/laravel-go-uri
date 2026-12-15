package uri_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-uri"
)

func TestCookbookTemplateExpandAndExtract(t *testing.T) {
	t.Parallel()

	tmpl, err := uri.ParseTemplate("https://api.example.test/v1/books{/category,id}{?fields*,page}")
	if err != nil {
		t.Fatalf("ParseTemplate: %v", err)
	}

	expanded, err := tmpl.ExpandOrFail(uri.Variables{
		"category": uri.StringValue("networking"),
		"id":       uri.StringValue("42"),
		"fields":   uri.ListValue("title", "isbn"),
		"page":     uri.StringValue("2"),
	})
	if err != nil {
		t.Fatalf("ExpandOrFail: %v", err)
	}
	want := "https://api.example.test/v1/books/networking/42?fields=title&fields=isbn&page=2"
	if expanded.String() != want {
		t.Fatalf("expanded = %q, want %q", expanded.String(), want)
	}

	extracted, err := tmpl.ExtractOrFail(expanded.String())
	if err != nil {
		t.Fatalf("ExtractOrFail: %v", err)
	}
	category := extracted.String("category")
	if category == nil || *category != "networking" {
		t.Fatalf("category = %v; want networking", category)
	}
	id := extracted.Integer("id")
	if id == nil || *id != 42 {
		t.Fatalf("id = %v; want 42", id)
	}
	page := extracted.Integer("page")
	if page == nil || *page != 2 {
		t.Fatalf("page = %v; want 2", page)
	}
}

func TestCookbookResolveAndRelativize(t *testing.T) {
	t.Parallel()

	base, err := uri.Parse("https://example.test/docs/v1/guide.html")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	resolved, err := base.Resolve("../v2/intro.html#install")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if resolved.String() != "https://example.test/docs/v2/intro.html#install" {
		t.Fatalf("resolved = %q", resolved.String())
	}

	relative, err := base.Relativize(resolved.String())
	if err != nil {
		t.Fatalf("Relativize: %v", err)
	}
	if relative.String() != "../v2/intro.html#install" {
		t.Fatalf("relative = %q", relative.String())
	}
}

func TestCookbookDataURIReader(t *testing.T) {
	t.Parallel()

	src := strings.NewReader("id,name\n1,Sample\n")
	dataURI, err := uri.FromReader(src, 64*1024)
	if err != nil {
		t.Fatalf("FromReader: %v", err)
	}

	payload, err := dataURI.DataBytes()
	if err != nil {
		t.Fatalf("DataBytes: %v", err)
	}
	if string(payload) != "id,name\n1,Sample\n" {
		t.Fatalf("payload = %q", string(payload))
	}

	if _, err := uri.FromReader(strings.NewReader("abcdef"), 3); !errors.Is(err, uri.ErrLimitExceeded) {
		t.Fatalf("expected ErrLimitExceeded, got %v", err)
	}
}

func TestDocsSnippetsURNAndURLPattern(t *testing.T) {
	t.Parallel()

	urn, err := uri.ParseURN("urn:EXAMPLE:animal:ferret:nose?+res?=query#frag")
	if err != nil {
		t.Fatalf("ParseURN: %v", err)
	}
	if urn.NID() != "EXAMPLE" || urn.NSS() != "animal:ferret:nose" {
		t.Fatalf("unexpected urn parts: %q %q", urn.NID(), urn.NSS())
	}
	if urn.Normalize().String() != "urn:example:animal:ferret:nose?+res?=query#frag" {
		t.Fatalf("normalized = %q", urn.Normalize().String())
	}
	if urn.ToRFC2141() != "urn:EXAMPLE:animal:ferret:nose" {
		t.Fatalf("rfc2141 = %q", urn.ToRFC2141())
	}

	pattern, err := uri.ParseURLPattern(`https://example.test/books/:category/:id(\d+)`)
	if err != nil {
		t.Fatalf("ParseURLPattern: %v", err)
	}
	res, err := pattern.Extract("https://example.test/books/go/42")
	if err != nil || res == nil {
		t.Fatalf("Extract: res=%v err=%v", res, err)
	}
	cat := res.Components["path"].String("category")
	if cat == nil || *cat != "go" {
		t.Fatalf("category = %v", cat)
	}
	id := res.Components["path"].Integer("id")
	if id == nil || *id != 42 {
		t.Fatalf("id = %v", id)
	}

	pairs, err := uri.ParseQuery(uri.StrPtr("a=1&flag&b=hello%20world"), uri.RFC3986Query())
	if err != nil {
		t.Fatalf("ParseQuery: %v", err)
	}
	rebuilt, err := uri.BuildQuery(pairs, uri.RFC3986Query())
	if err != nil || rebuilt == nil || *rebuilt != "a=1&flag&b=hello%20world" {
		t.Fatalf("BuildQuery = %v, %v", rebuilt, err)
	}

	// Verify guide snippets for AssocValue, URLPatternBuilder, FromData/FromDataString, ResolveString, and IDNAToASCII.
	assocTmpl, err := uri.ParseTemplate("https://example.test/users{?filter*}")
	if err != nil {
		t.Fatalf("ParseTemplate assoc: %v", err)
	}
	assocURI, err := assocTmpl.Expand(uri.Variables{
		"filter": uri.AssocValue(uri.QueryPair{Key: "role", Value: uri.StrPtr("admin")}),
	})
	if err != nil || assocURI.String() != "https://example.test/users?role=admin" {
		t.Fatalf("assocURI = %v, %v", assocURI, err)
	}

	builtPattern, err := uri.NewURLPatternBuilder().
		Scheme("https").
		Host("example.test").
		Path("/books/:id").
		Build(uri.CaseSensitive)
	if err != nil || builtPattern.Type() != uri.PatternAbsolute || !builtPattern.Match("https://example.test/books/42") {
		t.Fatalf("builtPattern = %v, err=%v", builtPattern, err)
	}

	dataURI, err := uri.FromData([]byte("Hello, World!"))
	if err != nil {
		t.Fatalf("FromData: %v", err)
	}
	parsedData, err := uri.FromDataString(dataURI.String())
	if err != nil {
		t.Fatalf("FromDataString: %v", err)
	}
	raw, err := parsedData.DataBytes()
	if err != nil || string(raw) != "Hello, World!" {
		t.Fatalf("DataBytes = %q, %v", string(raw), err)
	}

	resolvedStr, err := uri.ResolveString("http:g", "http://a/b/c/d;p?q")
	if err != nil || resolvedStr != "http:g" {
		t.Fatalf("ResolveString = %q, %v", resolvedStr, err)
	}

	idnaRes := uri.IDNAToASCII("-example.test", uri.IDNA2008ASCIIOptions)
	if idnaRes.HasErrors() || idnaRes.Domain() != "-example.test" {
		t.Fatalf("IDNAToASCII explicit options = %+v", idnaRes)
	}
}
