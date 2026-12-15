package laraveluri

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"unicode"

	"github.com/bowerbird-si/laravel-go-uri"
	"go.laravel.com/validation"
)

const fuzzBaseHost = "base.test"

var fuzzAllowedHosts = []string{"example.test", "192.0.2.1", "127.0.0.1", "[::1]"}

func fuzzService(f *testing.F) *Service {
	f.Helper()
	config := DefaultConfig()
	config.BaseURI = "https://" + fuzzBaseHost
	config.AllowedSchemes = []string{"https"}
	config.AllowedHosts = fuzzAllowedHosts
	config.AllowRelativeRedirects = true
	config.BlockUserInfo = true
	svc, err := newService(config)
	if err != nil {
		f.Fatal(err)
	}
	return svc
}

func FuzzValidateURI(f *testing.F) {
	svc := fuzzService(f)
	f.Add("https://example.test/books")
	f.Add("https://0300.0.2.1/")
	f.Add("https://example.test@other.test/")
	f.Fuzz(func(t *testing.T, raw string) {
		got, err := svc.ValidateURI(raw)
		if err != nil {
			return
		}
		if strings.ContainsRune(raw, '\\') {
			t.Fatal("URI accepted a raw backslash")
		}
		assertFuzzDestination(t, got, false)
		again, err := svc.ValidateURI(got.String())
		if err != nil || again.String() != got.String() {
			t.Fatalf("canonical URI changed: %v, %v", again, err)
		}
	})
}

func FuzzValidateRedirect(f *testing.F) {
	svc := fuzzService(f)
	f.Add("/books")
	f.Add("//other.test/")
	f.Add(`/\other.test/`)
	f.Add("/%5Cother.test")
	f.Add("/books%0a")
	f.Add("https://user@example.test/")
	f.Add("https://base.test:8443/")
	f.Fuzz(func(t *testing.T, raw string) {
		got, err := svc.ValidateRedirect(raw)
		if err != nil {
			return
		}
		assertFuzzRedirectText(t, raw)
		if got.IsAbsolute() {
			input, err := uri.Parse(raw)
			if err != nil || input.HasUsername() {
				t.Fatalf("redirect accepted an invalid URI or userinfo in %q", raw)
			}
			assertFuzzDestination(t, got, true)
		} else {
			path, err := url.PathUnescape(got.Path())
			if err != nil || got.HasHost() || !strings.HasPrefix(path, "/") ||
				strings.HasPrefix(path, "//") || strings.HasPrefix(path, `/\`) {
				t.Fatalf("unsafe relative redirect %q", got)
			}
		}
	})
}

func FuzzRules(f *testing.F) {
	svc := fuzzService(f)
	for _, raw := range []string{
		"https://EXAMPLE.test/", "http://example.test/", "https://other.test/", "/books",
		"https://0300.0.2.1/", "https://3221225985/", "https://127.1/", "https://192.0.2.1./",
		"https://[0:0:0:0:0:0:0:1]/", "https://%65xample.test/", "https://[::ffff:192.0.2.1]/",
	} {
		f.Add(raw)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		ctx := context.WithValue(t.Context(), serviceKey{}, svc)
		field := validation.Field{Path: "value", Present: true, Value: raw}
		for _, tc := range []struct {
			rule     validation.Rule
			redirect bool
		}{
			{Rule(), false},
			{RedirectRule(), true},
		} {
			if err := tc.rule.Validate(ctx, field); err != nil {
				continue
			}
			if tc.redirect {
				assertFuzzRedirectText(t, raw)
				if strings.HasPrefix(raw, "/") {
					path, _, _ := strings.Cut(raw, "?")
					path, _, _ = strings.Cut(path, "#")
					decoded, err := url.PathUnescape(path)
					if err != nil || strings.HasPrefix(decoded, "//") || strings.HasPrefix(decoded, `/\`) {
						t.Fatalf("redirect rule accepted an ambiguous relative path %q", raw)
					}
					continue
				}
			}

			c, err := uri.ParseComponents(raw)
			if err != nil || strings.ToLower(stringValue(c.Scheme)) != "https" || c.Host == nil || c.User != nil {
				t.Fatalf("%T accepted an invalid authority in %q", tc.rule, raw)
			}
			host := strings.ToLower(*c.Host)
			for i := range len(*c.Host) {
				if (*c.Host)[i] >= 128 {
					t.Fatalf("%T accepted a non-ASCII host %q", tc.rule, *c.Host)
				}
			}
			if !allowedFuzzHost(host, c.Port, tc.redirect) {
				t.Fatalf("%T accepted an unapproved or non-canonical host %q", tc.rule, *c.Host)
			}
		}
	})
}

func assertFuzzDestination(t *testing.T, u *uri.URI, redirect bool) {
	t.Helper()
	if !u.IsAbsolute() || stringValue(u.Scheme()) != "https" || u.HasUsername() ||
		!allowedFuzzHost(stringValue(u.Host()), u.Port(), redirect) {
		t.Fatalf("accepted an unapproved destination %q", u)
	}
}

func allowedFuzzHost(host string, port *int, redirect bool) bool {
	for _, allowed := range fuzzAllowedHosts {
		if host == allowed {
			return true
		}
	}
	return redirect && host == fuzzBaseHost && (port == nil || *port == 443)
}

func assertFuzzRedirectText(t *testing.T, raw string) {
	t.Helper()
	decoded, err := url.PathUnescape(raw)
	if err != nil || strings.ContainsRune(raw, '\\') || strings.HasPrefix(raw, "//") ||
		strings.IndexFunc(decoded, unicode.IsControl) >= 0 {
		t.Fatalf("accepted unsafe redirect text %q", raw)
	}
}
