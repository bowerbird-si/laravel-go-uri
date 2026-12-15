// Test cases from league/uri 7.10.1 (MIT) and league/uri-interfaces 7.10.1 (MIT).
package uri

import (
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func requireURI(t *testing.T, s string) URI {
	t.Helper()
	u, err := Parse(s)
	if err != nil {
		t.Fatalf("Parse(%q): %v", s, err)
	}
	return u
}

func TestRFC3986Resolution(t *testing.T) {
	base := "http://a/b/c/d;p?q"
	cases := [][2]string{
		{"g:h", "g:h"}, {"g", "http://a/b/c/g"}, {"./g", "http://a/b/c/g"}, {"g/", "http://a/b/c/g/"},
		{"/g", "http://a/g"}, {"//g", "http://g"}, {"?y", "http://a/b/c/d;p?y"}, {"g?y", "http://a/b/c/g?y"},
		{"#s", "http://a/b/c/d;p?q#s"}, {"g#s", "http://a/b/c/g#s"}, {"g?y#s", "http://a/b/c/g?y#s"},
		{";x", "http://a/b/c/;x"}, {"g;x", "http://a/b/c/g;x"}, {"g;x?y#s", "http://a/b/c/g;x?y#s"},
		{"", "http://a/b/c/d;p?q"}, {".", "http://a/b/c/"}, {"./", "http://a/b/c/"}, {"..", "http://a/b/"},
		{"../", "http://a/b/"}, {"../g", "http://a/b/g"}, {"../..", "http://a/"}, {"../../", "http://a/"}, {"../../g", "http://a/g"},
		{"../../../g", "http://a/g"}, {"../../../../g", "http://a/g"}, {"/./g", "http://a/g"}, {"/../g", "http://a/g"},
		{"g.", "http://a/b/c/g."}, {".g", "http://a/b/c/.g"}, {"g..", "http://a/b/c/g.."}, {"..g", "http://a/b/c/..g"},
		{"./../g", "http://a/b/g"}, {"./g/.", "http://a/b/c/g/"}, {"g/./h", "http://a/b/c/g/h"}, {"g/../h", "http://a/b/c/h"},
		{"g;x=1/./y", "http://a/b/c/g;x=1/y"}, {"g;x=1/../y", "http://a/b/c/y"},
		{"g?y/./x", "http://a/b/c/g?y/./x"}, {"g?y/../x", "http://a/b/c/g?y/../x"},
		{"g#s/./x", "http://a/b/c/g#s/./x"}, {"g#s/../x", "http://a/b/c/g#s/../x"}, {"http:g", "http:g"},
	}
	for _, row := range cases {
		got, err := ResolveString(row[0], base)
		if err != nil || got != row[1] {
			t.Errorf("resolve %q = %q, %v; want %q", row[0], got, err, row[1])
		}
	}
}

func TestComponentsAndNetURL(t *testing.T) {
	raw := "custom://:@example.com:/a?#"
	u := requireURI(t, raw)
	c := u.ToComponents()
	if c.User == nil || *c.User != "" || c.Pass == nil || *c.Pass != "" || !c.EmptyPort || c.Query == nil || c.Fragment == nil || u.String() != raw {
		t.Fatal("empty components were lost")
	}
	c.Host = StrPtr("host.test")
	*u.Host() = "else.test"
	if u.String() != raw || value(u.Host()) != "example.com" {
		t.Fatal("URI was mutated")
	}
	v, err := url.Parse(raw)
	if err != nil || v.String() == raw {
		t.Fatal("net/url should lose the empty fragment delimiter")
	}
	if _, err := u.ToNetURL(); err == nil {
		t.Fatal("lossy conversion succeeded")
	}
	external, _ := url.Parse("https://example.com/a%2Fb?")
	w, err := FromNetURL(external)
	if err != nil || w.String() != external.String() {
		t.Fatalf("import: %v", err)
	}
	if _, err = w.ToNetURL(); err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(u)
	var back URI
	if err = json.Unmarshal(data, &back); err != nil || back.String() != raw {
		t.Fatalf("JSON round trip: %v", err)
	}
}

func TestSchemeValidation(t *testing.T) {
	for _, s := range []string{"http:/no-host", "wss://example.test/a#b", "ftp://example.test/a?b", "file://user@host/a", "mailto:/missing-at", "blob:https://example.test/no-uuid", "urn:a:test", "data:text/plain;base64,abc"} {
		if TryParse(s) != nil {
			t.Errorf("accepted %q", s)
		}
	}
	for _, s := range []string{"mailto:person@example.test?subject=Hello", "mailto:?to=person@example.test", "blob:https://example.test/550e8400-e29b-41d4-a716-446655440000", "file:///tmp/test", "ftp://example.test/a", "urn:example:a123"} {
		requireURI(t, s)
	}
	blob := requireURI(t, "blob:https://example.test/550e8400-e29b-41d4-a716-446655440000")
	if value(blob.Origin()) != "https://example.test" {
		t.Fatal("blob origin")
	}
	if len(allSchemes) != 61 || len(SchemesForPort(80)) != 3 || !SchemeHTTPS.IsWhatWGSpecial() || SchemeFile.IsWhatWGSpecial() {
		t.Fatal("scheme registry")
	}
}

func TestDataAndFileURI(t *testing.T) {
	u, err := FromData([]byte("Hello, world!"))
	if err != nil || u.String() != "data:text/plain;charset=us-ascii,Hello%2C%20world%21" {
		t.Fatalf("data URI = %q %v", u, err)
	}
	want := []byte{0, 255, 'a'}
	bin, err := FromData(want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := bin.DataBytes()
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("payload = %v %v", got, err)
	}
	p := filepath.Join(t.TempDir(), "data")
	if n, err := bin.ToFileContents(p); err != nil || n != len(want) {
		t.Fatalf("write = %d %v", n, err)
	}
	fromFile, err := FromFileContents(p)
	if err != nil {
		t.Fatal(err)
	}
	got, err = fromFile.DataBytes()
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("file payload = %v %v", got, err)
	}
	if _, err = os.Stat(p); err != nil {
		t.Fatal(err)
	}
	unix, err := FromUnixPath("/tmp/a b")
	if err != nil || unix.String() != "file:///tmp/a%20b" || value(unix.ToUnixPath()) != "/tmp/a b" {
		t.Fatalf("unix path = %q %v", unix, err)
	}
	win, err := FromWindowsPath("C:\\foo\\bar")
	if err != nil || win.String() != "file:///C:/foo/bar" || value(win.ToWindowsPath()) != "C:\\foo\\bar" {
		t.Fatalf("windows path = %q %v", win, err)
	}
	rfc, err := FromRFC8089("file://localhost/tmp/a")
	if err != nil || value(rfc.ToRFC8089()) != "file:/tmp/a" || !rfc.IsLocalFile() {
		t.Fatalf("RFC 8089 = %q %v", rfc, err)
	}
}

func TestRFC8089RootRoundTrip(t *testing.T) {
	root, err := FromUnixPath("/")
	if err != nil || value(root.ToRFC8089()) != "file:/" {
		t.Fatalf("RFC 8089 root = %v, %v", root, err)
	}
	roundTrip, err := FromRFC8089(*root.ToRFC8089())
	if err != nil || roundTrip.String() != "file:///" || value(roundTrip.ToUnixPath()) != "/" {
		t.Fatalf("round-tripped root = %v, %v", roundTrip, err)
	}
}

func TestBuilderHTTPAndBase(t *testing.T) {
	b := NewBuilder().Path("item").Query(StrPtr(""))
	u, err := b.BuildWithBase("https://example.test/list/")
	if err != nil || u.String() != "https://example.test/list/item?" {
		t.Fatalf("builder: %q, %v", u, err)
	}
	if !b.When(true, func(b *Builder) { b.Path("elsewhere") }, nil).Validate() {
		t.Fatal("builder")
	}
	h, err := ParseHTTP("https://example.test:443//books")
	if err != nil || h.Path() != "/books" || h.Port() != nil {
		t.Fatalf("http: %v", err)
	}
	if _, err = ParseHTTP("https://example.test:65536"); err == nil {
		t.Fatal("accepted out-of-range port")
	}
	base, err := NewBaseURI("http://0177.1?b=1&a=2#one")
	if err != nil || !base.HasIPv4() || !base.IsSameDocument("http://127.0.0.1/?a=2&b=1#two") {
		t.Fatalf("base identity: %v", err)
	}
	parent := requireURI(t, "http://example.test/a/b?old")
	target := "http://example.test/a/new?k"
	ref, err := parent.Relativize(target)
	if err != nil || ref.String() != "new?k" {
		t.Fatalf("relative = %q %v", ref, err)
	}
	roundtrip, err := parent.Resolve(ref.String())
	if err != nil || roundtrip.String() != target {
		t.Fatalf("resolved = %q %v", roundtrip, err)
	}
}

func TestEncoderHostAndIP(t *testing.T) {
	if EncodeUser("name@here") != "name%40here" || NormalizePath("/%2e/%2f/%252f") != "/./%2F/%252f" || IsPathEncoded("/%xx") {
		t.Fatal("encoder")
	}
	if got, _ := DecodePath("/a%2fb/%E2%82%AC"); got != "/a%2Fb/€" {
		t.Errorf("decoded path: %q", got)
	}
	for _, row := range [][2]string{{"0x", "0.0.0.0"}, {"010.0.0.1", "8.0.0.1"}, {"192.168.257", "192.168.1.1"}, {"[::ffff:192.168.0.1]", "192.168.0.1"}, {"[2002:c0a8:0001::]", "192.168.0.1"}} {
		if s, ok := IPv4ToDecimal(row[0]); !ok || s != row[1] {
			t.Errorf("convert %q = %q", row[0], s)
		}
	}
	for _, s := range []string{"0xffffffff1", "256.256.256", "192..257", "0xfoobar", "18446744073709551616"} {
		if IsIPv4(s) {
			t.Errorf("accepted %q", s)
		}
	}
	for _, pair := range [][2]string{
		{"0.0.0.1", "0x00000001"},
		{"192.0.2.1", "0xc0000201"},
		{"127.0.0.1", "0x7f000001"},
	} {
		if got, ok := IPv4ToHex(pair[0]); !ok || got != pair[1] {
			t.Errorf("hex for %q = %q, %t", pair[0], got, ok)
		}
	}
	if got, _ := IPv4ToOctal("192.168.0.1"); got != "0300.0250.0000.0001" {
		t.Errorf("octal = %q", got)
	}
	if got, _ := IPv4ToIPv66to4("192.168.0.1"); got != "[2002:c0a8:0001::]" {
		t.Errorf("6to4 = %q", got)
	}
	if got := IPv6Compress("[FE80:0000:0000:0000:0000:0000:0000:0001%25eth0]"); got != "[fe80::1%25eth0]" {
		t.Errorf("compressed = %q", got)
	}
	if got := IPv6Expand("[2001:db8::1]"); got != "[2001:0db8:0000:0000:0000:0000:0000:0001]" {
		t.Errorf("expanded = %q", got)
	}
	r := ParseHostRecord(StrPtr("www.食狮.公司.cn"))
	if r == nil || value(r.ToASCII()) != "www.xn--85x722f.xn--55qx5d.cn" || !r.IsDomainType() || !IsIDN(*r.ToASCII()) {
		t.Fatal("IDN host")
	}
	if r := ParseHostRecord(StrPtr("[vA.01:foo]")); r == nil || value(r.IPVersion()) != "a" || value(r.IPValue()) != "01:foo" {
		t.Fatal("IPvFuture")
	}
	if u := IDNAToUnicode("www.xn--85x722f.xn--55qx5d.cn"); u.HasErrors() || u.Domain() != "www.食狮.公司.cn" {
		t.Fatal("IDNA Unicode")
	}
	for _, s := range []string{"xn--a-ecp.ru", "a⒈com", "％００.com", "to to.com", strings.Repeat("a", 64) + ".test"} {
		if !IDNAToASCII(s).HasErrors() {
			t.Errorf("valid IDNA %q", s)
		}
	}
}

func TestIPv4FinalLabelWidth(t *testing.T) {
	for _, tc := range []struct {
		max, overflow, decimal string
	}{
		{"4294967295", "4294967296", "255.255.255.255"},
		{"1.16777215", "1.16777216", "1.255.255.255"},
		{"1.2.65535", "1.2.65536", "1.2.255.255"},
		{"1.2.3.255", "1.2.3.256", "1.2.3.255"},
	} {
		if got, ok := IPv4ToDecimal(tc.max); !ok || got != tc.decimal {
			t.Errorf("IPv4ToDecimal(%q) = %q, %t, want %q", tc.max, got, ok, tc.decimal)
		}
		if got, ok := IPv4ToDecimal(tc.overflow); ok {
			t.Errorf("IPv4ToDecimal(%q) accepted as %q", tc.overflow, got)
		}
	}
}

func TestIDNABidiError(t *testing.T) {
	const domain = "aא.example"
	for _, got := range []IDNAResult{IDNAToASCII(domain), IDNAToUnicode(domain)} {
		if !got.HasError(IDNABidi) {
			t.Errorf("expected bidi error for %q, got %v", domain, got.Errors())
		}
	}
	if got := IDNAToASCII(domain, IDNA2008ASCIIOptions&^IDNACheckBidi); got.HasErrors() {
		t.Errorf("bidi check disabled, got %v", got.Errors())
	}
}

func TestQueryPairsAndNestedValues(t *testing.T) {
	pairs, err := ParseQuery(StrPtr("a=x+y&a=x%20y&flag&empty=&a%5Bx%5D=value"))
	if err != nil || len(pairs) != 5 || value(pairs[0].Value) != "x+y" || pairs[2].Value != nil || pairs[3].Value == nil {
		t.Fatalf("parsed query: %v %v", pairs, err)
	}
	s, err := BuildQuery(pairs, RFC1738Query())
	if err != nil || value(s) != "a=x%2By&a=x+y&flag&empty=&a%5Bx%5D=value" {
		t.Fatalf("built query: %v %v", value(s), err)
	}
	nested, err := ExtractQuery(StrPtr("a[]=one&a[3]=three&a[]=four&b.x=two&flag"), QueryLossless)
	want := map[string]any{"a": map[string]any{"0": "one", "3": "three", "4": "four"}, "b.x": "two", "flag": nil}
	if err != nil || !reflect.DeepEqual(nested, want) {
		t.Fatalf("nested query: %v %v", nested, err)
	}
	s, err = ComposeQuery(map[string]any{"a": []string{"one", "two"}, "flag": nil}, ComposeSafe)
	if err != nil || value(s) != "a%5B%5D=one&a%5B%5D=two&flag" {
		t.Fatalf("compose: %q %v", value(s), err)
	}
}

func TestURN(t *testing.T) {
	u, err := ParseURN("URN:EXAMPLE:a%2db?+r?=q#f")
	if err != nil || u.Normalize().String() != "urn:example:a-b?+r?=q#f" {
		t.Fatalf("URN = %q %v", u, err)
	}
	if !u.Equals("urn:example:a-b") || u.Equals("urn:example:a-b", IncludeComponents) {
		t.Fatal("URN equivalence")
	}
	for _, s := range []string{"urn:a:x", "urn:ex:", "urn:ex:foo?=", "urn:ex:foo?#bar", "urn:ex:x#", "urn:ex:x?+v?other"} {
		if TryParseURN(s) != nil {
			t.Errorf("accepted %q", s)
		}
	}
}

func TestDotSegmentRootAndTrailingSlash(t *testing.T) {
	for _, row := range [][2]string{
		{"a/..", "/"},
		{"/../../book", "/book"},
		{"/a/../", "/"},
		{"a/../b", "b"},
		{".", ""},
		{"..", ""},
	} {
		if got := RemoveDotSegments(row[0]); got != row[1] {
			t.Errorf("remove dot segments %q = %q; want %q", row[0], got, row[1])
		}
	}
}

func TestBuilderPortBounds(t *testing.T) {
	const authority = "https://example.com"
	for _, port := range []int{0, 65534} {
		builder := NewBuilder().Authority(StrPtr("example.com")).Scheme(StrPtr("https")).Port(&port)
		if _, err := builder.Build(); err != nil || !builder.Validate(authority) {
			t.Errorf("valid Builder port %d: %v", port, err)
		}
	}
	for _, port := range []int{-1, 65535, 65536} {
		builder := NewBuilder().Authority(StrPtr("example.com")).Scheme(StrPtr("https")).Port(&port)
		if _, err := builder.Build(); !errors.Is(err, ErrSyntax) || builder.Validate(authority) {
			t.Errorf("invalid Builder port %d: %v", port, err)
		}
		if !builder.Port(nil).Validate() {
			t.Errorf("clearing port %d left invalid builder", port)
		}
	}
}
