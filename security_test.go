package uri

import (
	"errors"
	"strings"
	"testing"
)

func TestAuthorityConfusion(t *testing.T) {
	for _, s := range []string{
		"https://good.test@@evil.test/", "https://evil.test\\@good.test/", "https://good.test\\evil.test/",
		"https://good.test%40evil.test/", "https://good.test%2Fevil.test/", "https://good.test／evil.test/",
		"https://good.test＠evil.test/", "https://[2001:db8::1%25eth0]/", "https://[fe80::1%25eth%2f0]/",
		"https://[fe80::1%25eth%40evil]/", "https://[::ffff:169.254.1.1%25eth0]/", "https://[fe80::1%eth0]/",
		"https://good.test/\r\nbad", "https://good.test/x\x00", "https://good.test/x\x7f", " https://good.test/", "https://good.test/ ",
	} {
		if _, err := Parse(s); !errors.Is(err, ErrSyntax) {
			t.Errorf("Parse(%q) error = %v", s, err)
		}
	}
	for _, s := range []string{"http://0177.0.0.1", "http://0x7f000001", "http://2130706433", "http://127.1.", "http://127%2e0%2e0%2e1", "http://127。0。0。1"} {
		if got := value(requireURI(t, s).Origin()); got != "http://127.0.0.1" {
			t.Errorf("origin for %q = %q", s, got)
		}
	}
	u := requireURI(t, "https://good.test@evil.test/")
	if value(u.Host()) != "evil.test" || value(u.Origin()) != "https://evil.test" {
		t.Fatal("incorrect host or origin")
	}
	requireURI(t, "https://[febf::1%25eth0]/")
	requireURI(t, "https://[fe80::1%25eth0]/")
}

func TestIPv6OriginIdentity(t *testing.T) {
	for _, pair := range [][2]string{
		{"[2002:7f00:1::1]", "[2002:7f00:1::2]"},
		{"[::ffff:127.0.0.1]", "127.0.0.1"},
	} {
		left, right := "http://"+pair[0]+"/", "http://"+pair[1]+"/"
		for i, raw := range []string{left, right} {
			u := requireURI(t, raw)
			if got := value(u.Origin()); got != "http://"+pair[i] {
				t.Errorf("origin for %q = %q", raw, got)
			}
			base, err := NewBaseURI(raw)
			if err != nil || value(base.Host()) != pair[i] {
				t.Errorf("base for %q = %v, %v", raw, base, err)
			}
		}
		if !requireURI(t, left).IsCrossOrigin(right) || !requireURI(t, right).IsCrossOrigin(left) {
			t.Errorf("expected cross-origin comparison for %q and %q", left, right)
		}
	}
	base, err := NewBaseURI("https://example.test/docs/")
	if err != nil {
		t.Fatalf("NewBaseURI: %v", err)
	}
	resolved, err := base.Resolve("http://[2002:7f00:0001:0000:0000:0000:0000:0001]/api")
	if err != nil {
		t.Fatalf("BaseURI.Resolve: %v", err)
	}
	if got := value(resolved.Host()); got != "[2002:7f00:1::1]" {
		t.Errorf("BaseURI.Resolve host = %q, want [2002:7f00:1::1]", got)
	}
	if resolved.String() != "http://[2002:7f00:1::1]/api" {
		t.Errorf("BaseURI.Resolve string = %q", resolved.String())
	}
}

func TestRedirectAndPathGuards(t *testing.T) {
	u := requireURI(t, "///evil.test")
	if !u.HasHost() || !u.IsNetworkPath() || u.IsAbsolutePath() {
		t.Fatal("empty authority was lost")
	}
	u = requireURI(t, "/\\evil.test")
	if u.IsNetworkPath() || u.String() != "/%5Cevil.test" {
		t.Fatal("backslash was treated as path separator")
	}
	u, err := requireURI(t, "/path").WithPath("//evil.test")
	if err != nil || u.String() != "/.//evil.test" || u.IsNetworkPath() {
		t.Fatalf("path guard %q %v", u, err)
	}
	for _, p := range [][2]string{{"/a/%2e%2e//evil.test", "/.//evil.test"}, {"/a/%2e%2e/%2e%2e//evil.test", "/evil.test"}, {"/a/%252e%252e/b", "/a/%252e%252e/b"}, {"/a%2fb", "/a%2Fb"}} {
		if got, err := NormalizeString(p[0]); err != nil || got != p[1] {
			t.Errorf("normalize %q = %q %v", p[0], got, err)
		}
	}
}

func TestCredentialRedactionAndControls(t *testing.T) {
	const pass = "secret-value"
	u := requireURI(t, "https://user:"+pass+"@example.test")
	if strings.Contains(u.Redacted(), pass) || u.Redacted() != "https://user:REDACTED@example.test" {
		t.Fatal("password was not redacted")
	}
	for _, s := range []string{"https://user:" + pass + "@@example.test", "https://user:" + pass + "@example.test:invalid", "ws://user:" + pass + "@example.test/#invalid"} {
		_, err := Parse(s)
		if err == nil || strings.Contains(err.Error(), pass) {
			t.Fatal("missing error or password in error")
		}
	}
	for _, s := range []string{"%0d%0a", "%00", "\x7f"} {
		if _, err := DecodeAll(s); !errors.Is(err, ErrSyntax) {
			t.Errorf("decoded control %q", s)
		}
		if _, err := ParseQuery(StrPtr("x=" + s)); !errors.Is(err, ErrSyntax) {
			t.Errorf("parsed query control %q", s)
		}
	}
	if _, err := NewBuilder().Path("/a\r\n").BuildWithBase("https://example.test/"); !errors.Is(err, ErrSyntax) {
		t.Fatal("builder accepted CRLF")
	}
}

func TestResourceLimits(t *testing.T) {
	if _, err := FromReader(strings.NewReader("abcd"), 3); !errors.Is(err, ErrLimitExceeded) {
		t.Fatalf("reader limit = %v", err)
	}
	if _, err := FromReader(strings.NewReader(""), 0); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("reader argument = %v", err)
	}
	if _, err := FromReader(strings.NewReader("abc"), 3); err != nil {
		t.Fatalf("exact reader limit = %v", err)
	}
	if _, err := ExtractQuery(StrPtr("x" + strings.Repeat("[x]", 65) + "=y")); !errors.Is(err, ErrLimitExceeded) {
		t.Fatalf("query depth = %v", err)
	}
	tmpl, err := ParseTemplate(strings.Repeat("{+x}a", 12) + "z")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tmpl.Extract(strings.Repeat("a", 200)); !errors.Is(err, ErrLimitExceeded) {
		t.Fatalf("template search = %v", err)
	}
	if _, err := ParseURLPattern("https://example.test/:id((a+)+)"); err == nil {
		t.Fatal("unexpected acceptance of nested capture")
	}
}
