// Test cases from RFC 6570 and league/uri 7.10.1 (MIT).
package uri

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestRFC6570Levels(t *testing.T) {
	vars := Variables{
		"var": StringValue("value"), "hello": StringValue("Hello World!"), "path": StringValue("/foo/bar"), "empty": StringValue(""),
		"x": StringValue("1024"), "y": StringValue("768"), "list": ListValue("red", "green", "blue"),
		"keys": AssocValue(QueryPair{"semi", StrPtr(";")}, QueryPair{"dot", StrPtr(".")}, QueryPair{"comma", StrPtr(",")}),
	}
	for _, row := range [][2]string{
		{"{var}", "value"}, {"{hello}", "Hello%20World%21"}, {"{+var}", "value"}, {"{+hello}", "Hello%20World!"}, {"{+path}/here", "/foo/bar/here"},
		{"here?ref={+path}", "here?ref=/foo/bar"}, {"X{#var}", "X#value"}, {"X{#hello}", "X#Hello%20World!"},
		{"map?{x,y}", "map?1024,768"}, {"{x,hello,y}", "1024,Hello%20World%21,768"}, {"{+x,hello,y}", "1024,Hello%20World!,768"},
		{"{+path,x}/here", "/foo/bar,1024/here"}, {"{#x,hello,y}", "#1024,Hello%20World!,768"}, {"{#path,x}/here", "#/foo/bar,1024/here"},
		{"X{.var}", "X.value"}, {"X{.x,y}", "X.1024.768"}, {"{/var}", "/value"}, {"{/var,x}/here", "/value/1024/here"},
		{"{;x,y}", ";x=1024;y=768"}, {"{;x,y,empty}", ";x=1024;y=768;empty"}, {"{?x,y}", "?x=1024&y=768"},
		{"{?x,y,empty}", "?x=1024&y=768&empty="}, {"?fixed=yes{&x}", "?fixed=yes&x=1024"}, {"{&x,y,empty}", "&x=1024&y=768&empty="},
		{"{var:3}", "val"}, {"{var:30}", "value"}, {"{list}", "red,green,blue"}, {"{list*}", "red,green,blue"},
		{"{keys}", "semi,%3B,dot,.,comma,%2C"}, {"{keys*}", "semi=%3B,dot=.,comma=%2C"},
		{"{+path:6}/here", "/foo/b/here"}, {"{+list}", "red,green,blue"}, {"{+list*}", "red,green,blue"},
		{"{+keys}", "semi,;,dot,.,comma,,"}, {"{+keys*}", "semi=;,dot=.,comma=,"},
		{"{#path:6}/here", "#/foo/b/here"}, {"{#list}", "#red,green,blue"}, {"{#list*}", "#red,green,blue"},
		{"{#keys}", "#semi,;,dot,.,comma,,"}, {"{#keys*}", "#semi=;,dot=.,comma=,"},
		{"X{.var:3}", "X.val"}, {"X{.list}", "X.red,green,blue"}, {"X{.list*}", "X.red.green.blue"},
		{"X{.keys}", "X.semi,%3B,dot,.,comma,%2C"}, {"X{.keys*}", "X.semi=%3B.dot=..comma=%2C"},
		{"{/var:1,var}", "/v/value"}, {"{/list}", "/red,green,blue"}, {"{/list*}", "/red/green/blue"}, {"{/list*,path:4}", "/red/green/blue/%2Ffoo"},
		{"{/keys}", "/semi,%3B,dot,.,comma,%2C"}, {"{/keys*}", "/semi=%3B/dot=./comma=%2C"},
		{"{;hello:5}", ";hello=Hello"}, {"{;list}", ";list=red,green,blue"}, {"{;list*}", ";list=red;list=green;list=blue"},
		{"{;keys}", ";keys=semi,%3B,dot,.,comma,%2C"}, {"{;keys*}", ";semi=%3B;dot=.;comma=%2C"},
		{"{?var:3}", "?var=val"}, {"{?list}", "?list=red,green,blue"}, {"{?list*}", "?list=red&list=green&list=blue"},
		{"{?keys}", "?keys=semi,%3B,dot,.,comma,%2C"}, {"{?keys*}", "?semi=%3B&dot=.&comma=%2C"},
		{"{&var:3}", "&var=val"}, {"{&list}", "&list=red,green,blue"}, {"{&list*}", "&list=red&list=green&list=blue"},
		{"{&keys}", "&keys=semi,%3B,dot,.,comma,%2C"}, {"{&keys*}", "&semi=%3B&dot=.&comma=%2C"},
		{"café{+path}{#hello}", "caf%C3%A9/foo/bar#Hello%20World!"}, {"x%20y{var}z%20w", "x%20yvaluez%20w"},
		{"100%/{var}", "100%25/value"}, {"a b/{var}", "a%20b/value"},
	} {
		tmpl, err := ParseTemplate(row[0])
		if err != nil {
			t.Errorf("%q: %v", row[0], err)
			continue
		}
		if result, err := tmpl.ExpandString(vars); err != nil || result != row[1] {
			t.Errorf("%s = %q, %v; want %q", row[0], result, err, row[1])
		}
	}
	for _, bad := range []string{"{", "{}", "{.}", "{id:0}", "{id:0001}", "{id:12345}", "{id**}", "{id,,var}", "{+id:2*}", "{!var}", "{x-%}"} {
		if _, err := ParseTemplate(bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestTemplateDefaultVariablesAccessor(t *testing.T) {
	want := Variables{"id": StringValue("42"), "tags": ListValue("go", "uri")}
	tmpl, err := ParseTemplate("/books{/id}{?tags*}", Variables{
		"id": want["id"], "tags": want["tags"], "ignored": StringValue("unused"),
	})
	if err != nil {
		t.Fatal(err)
	}
	defaults := tmpl.DefaultVariables()
	if !reflect.DeepEqual(defaults, want) {
		t.Fatalf("defaults = %#v, want %#v", defaults, want)
	}
	delete(defaults, "id")
	if got := tmpl.DefaultVariables(); !reflect.DeepEqual(got, want) {
		t.Errorf("mutating returned defaults changed the template: %#v", got)
	}
}

func TestTemplateClosingBrace(t *testing.T) {
	for _, raw := range []string{"item}", "item}{id}", "{id}}"} {
		if _, err := ParseTemplate(raw); !errors.Is(err, ErrSyntax) {
			t.Errorf("ParseTemplate(%q) error = %v, want ErrSyntax", raw, err)
		}
	}
	tmpl, err := ParseTemplate("item%7D")
	if err != nil || !tmpl.Match("item%7D") {
		t.Fatalf("encoded closing brace did not match: %v", err)
	}
}

func TestTemplateExtractionByteLimit(t *testing.T) {
	longLiteral := strings.Repeat("a", 2000) + "z"
	for _, tc := range []struct {
		name, notation, input string
	}{
		{"input limit before control scan", "{id}", "\x00" + strings.Repeat("a", maxExtractInputBytes)},
		{"repeated delimiter scans", "{a}{/b}", strings.Repeat("a", 24) + "/" + strings.Repeat("b", 75_000)},
		{"repeated literal comparisons", "{+a}" + longLiteral, strings.Repeat("a", 1500) + longLiteral},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl, err := ParseTemplate(tc.notation)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := tmpl.Extract(tc.input); !errors.Is(err, ErrLimitExceeded) {
				t.Errorf("extraction error = %v, want ErrLimitExceeded", err)
			}
		})
	}
}

func TestTemplateExtraction(t *testing.T) {
	for _, row := range [][2]string{
		{"/users/{id}", "/users/42"}, {"/{id}/{id}", "/42/42"}, {"{/segments*}/{file}", "/path/to/file"},
		{"{?values*}", "?values=foo%20bar&values=baz%26qux"}, {"{?foo,bar}", "?bar=two&foo=one"},
		{"/{term:1}/{term}{?a,b}{#fragment}", "/t/thomas?a=0&b=1#section"},
		{"{;count*}", ";count=one;count=two;count=three"}, {"{?dates*}", "?to=2026-09-14&from=2026-01-14"},
	} {
		tmpl, err := ParseTemplate(row[0])
		if err != nil {
			t.Fatal(err)
		}
		r, err := tmpl.ExtractOrFail(row[1])
		if err != nil || !r.IsSuccessful() {
			t.Errorf("%q matches %q: %v", row[0], row[1], err)
		}
	}
	tmpl, _ := ParseTemplate("https://{host}{/segments*}/{file}{.extensions*}")
	r, err := tmpl.ExtractOrFail("https://www.host.test/path/to/a/file.x.y")
	if err != nil || value(r.Variables()["file"].Scalar()) != "file" ||
		!reflect.DeepEqual(r.Variables()["segments"].List(), []string{"path", "to", "a"}) {
		t.Fatalf("ambiguous delimiter extraction: %v %v", r, err)
	}
	tmpl, _ = ParseTemplate("{/words*}")
	result, err := tmpl.Extract("/a%2fb/c")
	if err != nil || !reflect.DeepEqual(result.Variables()["words"].List(), []string{"a/b", "c"}) {
		t.Fatalf("capture: %v %v", result, err)
	}
	for _, row := range [][2]string{{"/{foo}{bar}", "/onetwo"}, {"/{id}/{id}", "/42/43"}, {"{?values*}", "?values=a#fragment"}, {"{?dates*}", "?a=1&a=2"}} {
		tmpl, err := ParseTemplate(row[0])
		if err != nil {
			t.Fatal(err)
		}
		if tmpl.Match(row[1]) {
			t.Errorf("%s unexpectedly matched %s", row[0], row[1])
		}
	}
}

func TestURLPatterns(t *testing.T) {
	for _, row := range []struct {
		pattern, input, key string
		want                *string
	}{
		{"/book/:id?", "http://example.test/book", "id", nil},
		{"/book/:id?", "http://example.test/book/123", "id", StrPtr("123")},
		{"/book/:id(\\d+)", "http://example.test/book/123", "id", StrPtr("123")},
		{"/:foo", "http://example.test/%F0%9F%8D%85", "foo", StrPtr("🍅")},
		{"/files/:parts+", "http://example.test/files/a/b/c", "parts", StrPtr("a/b/c")},
		{"/shelf{/:id}?", "http://example.test/shelf/123", "id", StrPtr("123")},
	} {
		p, err := ParseURLPattern(row.pattern, "http://example.test")
		if err != nil {
			t.Errorf("%s: %v", row.pattern, err)
			continue
		}
		r, err := p.Extract(row.input)
		if err != nil || r == nil || !equalPtr(r.Components["path"].String(row.key), row.want) {
			t.Errorf("%s: %v %v", row.pattern, r, err)
		}
	}
	host, err := NewURLPatternBuilder().Host("{:foo}.example.test").Build()
	if err != nil {
		t.Fatal(err)
	}
	r, err := host.Extract("http://xn--fi8h.example.test")
	if err != nil || r == nil || value(r.Components["host"].String("foo")) != "🍅" {
		t.Fatalf("host pattern match = %v %v", r, err)
	}
	c, err := NewURLPatternBuilder().Path("/Book/:id").Build(CaseInsensitive)
	if err != nil || !c.Match("/book/42") {
		t.Fatalf("case-insensitive pattern: %v", err)
	}
	p, err := ParseURLPattern("data\\:foo*")
	if err != nil || !p.Match("data:foobar") {
		t.Fatalf("opaque pattern: %v", err)
	}
	if _, err := ParseURLPattern("https://example.test/%("); err == nil {
		t.Fatal("unclosed regexp")
	}
}

func TestURLPatternTypedCaptures(t *testing.T) {
	pattern, err := NewURLPatternBuilder().
		Scheme("https").Host("example.com").Path("/items/:id(\\d+)/:price").
		Query("active=:active").Build()
	if err != nil {
		t.Fatal(err)
	}
	res, err := pattern.Extract("https://example.com/items/42/19.5?active=true")
	if err != nil || res == nil || !res.HasValue() {
		t.Fatalf("pattern extraction = %v, %v", res, err)
	}
	path, query := res.Components["path"], res.Components["query"]
	if value(path.Integer("id")) != 42 || value(path.Float("price")) != 19.5 ||
		!value(query.Boolean("active")) || value(path.String("missing", "none")) != "none" {
		t.Fatalf("typed captures = %#v", res.Components)
	}
}

func TestTemplateTypedListCaptures(t *testing.T) {
	tpl, err := ParseTemplate("/items{?ids*,prices*,flags*,hosts*}")
	if err != nil {
		t.Fatal(err)
	}
	got, err := tpl.ExtractOrFail("/items?ids=001&ids=2&prices=3.5&prices=bad&flags=yes&flags=off&hosts=xn--caf-dma.example&hosts=example.com")
	if err != nil {
		t.Fatal(err)
	}
	if ids := got.Integers("ids", 9); !slices.Equal(ids, []int{9, 2}) {
		t.Errorf("integers = %v", ids)
	}
	if prices := got.Floats("prices", 0); !slices.Equal(prices, []float64{3.5, 0}) {
		t.Errorf("floats = %v", prices)
	}
	if flags := got.Booleans("flags"); !slices.Equal(flags, []bool{true, false}) {
		t.Errorf("booleans = %v", flags)
	}
	if hosts := got.Hosts("hosts"); !slices.Equal(hosts, []string{"café.example", "example.com"}) {
		t.Errorf("hosts = %v", hosts)
	}
}
