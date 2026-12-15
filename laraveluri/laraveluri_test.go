package laraveluri_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-uri"
	"github.com/bowerbird-si/laravel-go-uri/laraveluri"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

func testOptions(packages ...laravel.Package) laravel.Options {
	return laravel.Options{
		Env:      config.NewEnv(map[string]string{"APP_ENV": "testing", "APP_URL": "https://good.test"}),
		Packages: packages,
	}
}

func testService(t *testing.T, change func(*laraveluri.Config)) *laraveluri.Service {
	t.Helper()
	client := laraveltest.New(t, testOptions(laraveluri.New(change)))
	return laravel.ServicesOf[*laraveluri.Service](client.Context())
}

func TestRegistrationAndRequestURI(t *testing.T) {
	t.Parallel()
	opts := testOptions(&laraveluri.Package{})
	opts.Routes.Bare = func(route *routing.Router, _ *config.Config) {
		route.Get("/books/{id}", func(r *web.Request) *web.Response {
			svc := laraveluri.From(r)
			if svc != laraveluri.FromContext(r.Context()) || svc != laravel.ServicesOf[*laraveluri.Service](r.Context()) {
				t.Error("request context and app must expose the same service")
			}
			target, err := svc.RequestURI(r)
			if err != nil {
				return web.Fail(err)
			}
			return web.Text(target.String())
		})
	}
	app := laraveltest.New(t, opts)
	svc := laravel.ServicesOf[*laraveluri.Service](app.Context())
	want := laraveluri.DefaultConfig()
	want.BaseURI = "https://good.test"
	if got := svc.Config(); !reflect.DeepEqual(got, want) {
		t.Fatalf("registered config = %+v, want %+v", got, want)
	}
	for _, tc := range [][2]string{
		{"https://GOOD.test:443/books/42?q=a%2Bb", "https://good.test/books/42?q=a%2Bb"},
		{"https://GOOD.test:8443/books/42?", "https://good.test:8443/books/42?"},
	} {
		res := app.Get(tc[0]).AssertOK()
		if res.Body != tc[1] {
			t.Errorf("RequestURI body = %q, want %q", res.Body, tc[1])
		}
	}

	req := httptest.NewRequest(http.MethodGet, "http://example.test/a%2Fb?x=1", nil)
	req.Header.Set("X-Forwarded-Proto", "https")
	value, err := svc.RequestURI(web.NewRequest(req))
	assertURI(t, value, err, "http://example.test/a%2Fb?x=1")
	wrapped := web.NewRequest(req)
	wrapped.Host = "example.test/path"
	if _, err := svc.RequestURI(wrapped); err == nil {
		t.Error("accepted a request host containing a path")
	}
	if _, err := svc.RequestURI(nil); err == nil {
		t.Error("accepted a nil request")
	}
}

func TestEnvironmentAndImmutableConfig(t *testing.T) {
	t.Parallel()
	hosts := []string{"files.test"}
	opts := testOptions(laraveluri.New(func(cfg *laraveluri.Config) {
		cfg.AllowedHosts = hosts
		cfg.MaxLength += 10
	}, nil))
	app := laraveltest.New(t, opts, laraveltest.Env(map[string]string{
		"URI_BASE_URI":                 "https://example.test/books/",
		"URI_ALLOWED_SCHEMES":          "https, HTTP",
		"URI_ALLOWED_HOSTS":            "example.test, files.test",
		"URI_BLOCK_USERINFO":           "false",
		"URI_ALLOW_RELATIVE_REDIRECTS": "false",
		"URI_MAX_LENGTH":               "60",
	}))
	svc := laravel.ServicesOf[*laraveluri.Service](app.Context())
	want := laraveluri.Config{
		BaseURI: "https://example.test/books/", AllowedSchemes: []string{"https", "HTTP"},
		AllowedHosts: []string{"files.test"}, MaxLength: 70,
	}
	if got := svc.Config(); !reflect.DeepEqual(got, want) {
		t.Fatalf("registered config = %+v, want %+v", got, want)
	}

	hosts[0] = "other.test"
	copy := svc.Config()
	copy.AllowedHosts[0] = "other.test"
	copy.AllowedSchemes[0] = "ftp"
	if got := svc.Config(); !reflect.DeepEqual(got, want) {
		t.Fatalf("config changed through caller-owned slices: %+v", got)
	}
	value, err := svc.ValidateURI("https://reader:password@files.test")
	assertURI(t, value, err, "https://reader:password@files.test")
	if _, err := svc.ValidateRedirect("/books"); err == nil {
		t.Error("allowed a relative redirect while disabled")
	}

	envApp := laraveltest.New(t, testOptions(&laraveluri.Package{}), laraveltest.Env(map[string]string{
		"URI_ALLOWED_HOSTS": "example.test, files.test",
	}))
	envSvc := laravel.ServicesOf[*laraveluri.Service](envApp.Context())
	if got := envSvc.Config().AllowedHosts; !reflect.DeepEqual(got, []string{"example.test", "files.test"}) {
		t.Errorf("env hosts = %q", got)
	}
}

func TestInvalidStartupConfig(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		key, value, want string
	}{
		{"URI_BASE_URI", "/books", "BaseURI"},
		{"URI_BASE_URI", "https://reader:private-token@good.test/", "BaseURI"},
		{"URI_BASE_URI", "https://bad.test:65536/", "BaseURI"},
		{"URI_ALLOWED_SCHEMES", "https,", "AllowedSchemes[1]"},
		{"URI_ALLOWED_SCHEMES", "9https", "AllowedSchemes[0]"},
		{"URI_ALLOWED_HOSTS", "*.example.test", "AllowedHosts[0]"},
		{"URI_ALLOWED_HOSTS", "good.test:443", "AllowedHosts[0]"},
		{"URI_ALLOWED_HOSTS", "good.test%2fother.test", "AllowedHosts[0]"},
		{"URI_ALLOWED_HOSTS", "good.test,", "AllowedHosts[1]"},
		{"URI_BLOCK_USERINFO", "maybe", "URI_BLOCK_USERINFO"},
		{"URI_ALLOW_RELATIVE_REDIRECTS", "maybe", "URI_ALLOW_RELATIVE_REDIRECTS"},
		{"URI_MAX_LENGTH", "invalid", "URI_MAX_LENGTH"},
		{"URI_MAX_LENGTH", "0", "MaxLength"},
		{"URI_MAX_LENGTH", "-1", "MaxLength"},
	} {
		t.Run(tc.key+"="+tc.value, func(t *testing.T) {
			opts := testOptions(&laraveluri.Package{})
			opts.Env = opts.Env.With(map[string]string{tc.key: tc.value})
			app, err := laravel.New(opts)
			if app != nil {
				_ = app.Close()
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "private-token") {
				t.Fatalf("startup error = %v, want a sanitized error mentioning %q", err, tc.want)
			}
		})
	}

	cfg := laraveluri.DefaultConfig()
	cfg.AllowedSchemes = nil
	if err := cfg.Validate(); err == nil {
		t.Error("allowed an empty scheme list")
	}
}

func TestResolveAndLength(t *testing.T) {
	t.Parallel()
	svc := testService(t, func(cfg *laraveluri.Config) {
		cfg.BaseURI = "https://EXAMPLE.test/books/one/"
		cfg.MaxLength = 32
	})
	value, err := svc.Parse("/books")
	assertURI(t, value, err, "/books")
	value, err = svc.Resolve("../two?x=1")
	assertURI(t, value, err, "https://example.test/books/two?x=1")
	value, err = svc.Resolve("https://other.test/books")
	assertURI(t, value, err, "https://other.test/books")

	for _, check := range []func(string) (*uri.URI, error){svc.Parse, svc.Resolve, svc.ValidateURI, svc.ValidateRedirect} {
		if _, err := check("/" + strings.Repeat("é", 16)); err == nil {
			t.Error("accepted input over the byte limit")
		}
	}

	opts := testOptions(&laraveluri.Package{})
	opts.Env = opts.Env.With(map[string]string{"APP_URL": "not-an-absolute-uri"})
	app := laraveltest.New(t, opts)
	withoutBase := laravel.ServicesOf[*laraveluri.Service](app.Context())
	if withoutBase.Config().BaseURI != "" {
		t.Error("used an invalid application URL as base")
	}
	if _, err := withoutBase.Resolve("books"); err == nil {
		t.Error("resolved a relative path without a base")
	}
	value, err = withoutBase.Resolve("https://example.test/books")
	assertURI(t, value, err, "https://example.test/books")
}

func TestFallbackWithoutRegistration(t *testing.T) {
	t.Parallel()
	opts := testOptions()
	opts.Routes.Bare = func(route *routing.Router, _ *config.Config) {
		route.Get("/books", func(r *web.Request) *web.Response {
			if _, err := laraveluri.From(r).ValidateRedirect("/books?x=1#top"); err != nil {
				return web.Fail(err)
			}
			return web.Text("ok")
		})
	}
	laraveltest.New(t, opts).Get("/books").AssertOK()
	svc := laraveluri.FromContext(t.Context())
	if !reflect.DeepEqual(svc.Config(), laraveluri.DefaultConfig()) {
		t.Error("missing middleware must use defaults")
	}
	if _, err := laraveluri.From(nil).ValidateRedirect("https://example.test/"); err == nil {
		t.Error("authorized an absolute redirect with no configured origin or hosts")
	}
}

func TestRedirectAndURIRejectUnexpectedDestinations(t *testing.T) {
	t.Parallel()
	svc := testService(t, func(cfg *laraveluri.Config) { cfg.AllowedHosts = []string{"good.test"} })
	for _, raw := range []string{
		"", "//evil.test", "///evil.test", `/\evil.test`, "/%2Fevil.test", "/%5Cevil.test",
		"https://good.test@evil.test", "https://evil.test@good.test", "https://@good.test",
		"https://0177.0.0.1/", "https://0x7f000001/", "https://[::ffff:127.0.0.1]/",
		"https://example.test%2f@evil.test", "https://good.test%2Fevil.test/",
		"javascript:alert(1)", "/path\r\nheader", "/path\x00", "/path%0d%0a", "/path%00",
		"https:////evil.test", "https://127.0.0.1.good.test/", "https://good.test.evil.test/",
		"https://good.test:65536/", "https://evil.test/", "../books", "?book=1",
	} {
		if _, err := svc.ValidateRedirect(raw); err == nil {
			t.Errorf("accepted a disallowed redirect %q", raw)
		}
		if _, err := svc.ValidateURI(raw); err == nil {
			t.Errorf("accepted a disallowed URI %q", raw)
		}
	}

	value, err := svc.ValidateRedirect("/path?x=1#top")
	assertURI(t, value, err, "/path?x=1#top")
	value, err = svc.ValidateRedirect("https://GOOD.test:443/path")
	assertURI(t, value, err, "https://good.test/path")

	originOnly := testService(t, nil)
	for _, raw := range []string{"http://good.test/path", "https://good.test:8443/path", "https://good.test./path"} {
		if _, err := originOnly.ValidateRedirect(raw); err == nil {
			t.Errorf("accepted a cross-origin redirect %q", raw)
		}
	}
	// The host allowlist is explicit and independent of same-origin matching.
	value, err = svc.ValidateRedirect("https://good.test:8443/path")
	assertURI(t, value, err, "https://good.test:8443/path")
}

func TestCanonicalHostComparisons(t *testing.T) {
	t.Parallel()
	svc := testService(t, func(cfg *laraveluri.Config) {
		cfg.AllowedHosts = []string{"0177.0.0.1", "bücher.test", "2001:db8::1", "[::ffff:127.0.0.1]"}
	})
	for _, tc := range [][2]string{
		{"https://0x7f000001/", "https://127.0.0.1/"},
		{"https://0177.0.0.1/", "https://127.0.0.1/"},
		{"https://%31%32%37.0.0.1/", "https://127.0.0.1/"},
		{"https://B%C3%BCcher.test/", "https://xn--bcher-kva.test/"},
		{"https://[2001:0DB8:0:0:0:0:0:1]/", "https://[2001:db8::1]/"},
		{"https://[::FFFF:7f00:1]/", "https://[::ffff:127.0.0.1]/"},
	} {
		v, err := svc.ValidateURI(tc[0])
		assertURI(t, v, err, tc[1])
		v, err = svc.ValidateRedirect(tc[0])
		assertURI(t, v, err, tc[1])
	}
	for _, raw := range []string{"https://[2002:7f00:1::]/", "https://127.0.0.256/", "https://[2001:db8::1%25zone]/"} {
		if _, err := svc.ValidateRedirect(raw); err == nil {
			t.Errorf("accepted a different or invalid address %q", raw)
		}
	}

}

func TestIPv6DestinationIdentity(t *testing.T) {
	t.Parallel()
	for _, pair := range [][2]string{
		{"[2002:7f00:1::1]", "[2002:7f00:1::2]"},
		{"127.0.0.1", "[::ffff:127.0.0.1]"},
		{"[::ffff:127.0.0.1]", "127.0.0.1"},
	} {
		approved, disallowed := "https://"+pair[0]+"/", "https://"+pair[1]+"/"
		allowlist := testService(t, func(cfg *laraveluri.Config) { cfg.AllowedHosts = []string{pair[0]} })
		origin := testService(t, func(cfg *laraveluri.Config) { cfg.BaseURI = approved })
		if _, err := allowlist.ValidateURI(disallowed); err == nil {
			t.Errorf("host allowlist for %q accepted %q", approved, disallowed)
		}
		for _, svc := range []*laraveluri.Service{allowlist, origin} {
			value, err := svc.ValidateRedirect(approved)
			assertURI(t, value, err, approved)
			if _, err := svc.ValidateRedirect(disallowed); err == nil {
				t.Errorf("redirect policy for %q accepted %q", approved, disallowed)
			}
		}
	}
}

func TestRuleHostSpelling(t *testing.T) {
	t.Parallel()
	hosts := []string{"192.0.2.1", "127.0.0.1", "[::1]", "[2001:db8::1]", "example.test", "xn--bcher-kva.test", "k.example"}
	svc := testService(t, func(cfg *laraveluri.Config) { cfg.AllowedHosts = hosts })
	rules := []validation.Rule{
		laraveluri.Rule().Hosts(hosts...),
		laraveluri.RedirectRule().AllowHosts(hosts...),
	}
	for _, tc := range []struct {
		host, canonical string
		pass            bool
	}{
		{"0300.0.2.1", "192.0.2.1", false},
		{"3221225985", "192.0.2.1", false},
		{"0xc0000201", "192.0.2.1", false},
		{"127.1", "127.0.0.1", false},
		{"192.0.2.1.", "192.0.2.1", false},
		{"[0:0:0:0:0:0:0:1]", "[::1]", false},
		{"%65xample.test", "example.test", false},
		{"bücher.test", "xn--bcher-kva.test", false},
		{"K.example", "k.example", false},
		{"[::ffff:192.0.2.1]", "", false},
		{"192.0.2.1", "192.0.2.1", true},
		{"[::1]", "[::1]", true},
		{"[2001:DB8::1]", "[2001:db8::1]", true},
		{"example.test", "example.test", true},
		{"EXAMPLE.TEST", "example.test", true},
	} {
		t.Run(tc.host, func(t *testing.T) {
			raw := "https://" + tc.host + "/"
			field := validation.Field{Path: "value", Present: true, Value: raw}
			for _, rule := range rules {
				if err := rule.Validate(t.Context(), field); (err == nil) != tc.pass {
					t.Errorf("%T.Validate(%q) = %v, want accepted = %t", rule, raw, err, tc.pass)
				}
			}
			for _, validate := range []func(string) (*uri.URI, error){svc.ValidateURI, svc.ValidateRedirect} {
				got, err := validate(raw)
				if tc.canonical == "" {
					if err == nil {
						t.Errorf("service accepted %q", raw)
					}
				} else {
					assertURI(t, got, err, "https://"+tc.canonical+"/")
				}
			}
		})
	}
}

func TestValidationRulesInRequest(t *testing.T) {
	t.Parallel()
	opts := testOptions(laraveluri.New(func(cfg *laraveluri.Config) {
		cfg.AllowedSchemes = []string{"https"}
		cfg.AllowedHosts = []string{"good.test"}
	}))
	opts.Routes.Bare = func(route *routing.Router, _ *config.Config) {
		route.Post("/validate", func(r *web.Request) *web.Response {
			var form struct {
				URI      string `json:"uri"`
				Redirect string `json:"redirect"`
				URN      string `json:"urn"`
				Template string `json:"template"`
			}
			if err := r.ValidateInto(&form,
				rule.Field(&form.URI, rule.Required, laraveluri.Rule().Message("Provide a valid :attribute.")),
				rule.Field(&form.Redirect, rule.Required, laraveluri.RedirectRule().AllowRelative(false).AllowHosts("files.test")),
				rule.Field(&form.URN, rule.Required, laraveluri.URNRule().NIDs("ISBN")),
				rule.Field(&form.Template, rule.Required, laraveluri.TemplateRule()),
			); err != nil {
				return web.Fail(err)
			}
			return web.Text("ok")
		})
	}
	client := laraveltest.New(t, opts)
	client.PostJSON("/validate", map[string]string{
		"uri": "https://good.test/books", "redirect": "https://files.test/books",
		"urn": "urn:isbn:9780000000000", "template": "/books/{id}{?edition}",
	}).AssertOK()

	res := client.PostJSON("/validate", map[string]string{
		"uri": "http://reader:private-token@good.test/books", "redirect": "/books",
		"urn": "urn:oid:1.2.3", "template": "/books/{id",
	}).AssertUnprocessable()
	for _, want := range []string{"Provide a valid uri.", "safe redirect target", "valid URN", "valid URI template"} {
		if !strings.Contains(res.Body, want) {
			t.Errorf("validation response missing %q: %s", want, res.Body)
		}
	}
	if strings.Contains(res.Body, "private-token") {
		t.Error("validation response leaked a password")
	}
}

func TestRuleOverridesAndFailures(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		rule  validation.Rule
		value any
		pass  bool
	}{
		{"URI overrides", laraveluri.Rule().Schemes("HTTPS").Hosts("good.test").AllowUserInfo(true).MaxLength(100), "https://reader:placeholder@good.test/", true},
		{"too long", laraveluri.Rule().MaxLength(8), "https://good.test", false},
		{"invalid scheme", laraveluri.Rule().Schemes("9https"), "https://good.test", false},
		{"empty scheme list", laraveluri.Rule().Schemes(), "https://good.test", false},
		{"invalid host", laraveluri.Rule().Hosts("good.test:443"), "https://good.test", false},
		{"invalid length", laraveluri.Rule().MaxLength(0), "https://good.test", false},
		{"invalid field type", laraveluri.Rule(), 42, false},
		{"redirect base", laraveluri.RedirectRule().BaseURI("https://good.test"), "https://good.test/path", true},
		{"redirect host and credentials", laraveluri.RedirectRule().AllowHosts("good.test").BlockUserInfo(false), "https://reader:placeholder@good.test/path", true},
		{"bad base on relative path", laraveluri.RedirectRule().BaseURI("/bad"), "/books", false},
		{"bad host on relative path", laraveluri.RedirectRule().AllowHosts("good.test%2fother.test"), "/books", false},
		{"message for redirect", laraveluri.RedirectRule().Message("invalid field"), "//evil.test", false},
		{"bad URN namespace list", laraveluri.URNRule().NIDs("isbn", "!"), "urn:isbn:9780000000000", false},
		{"message for URN", laraveluri.URNRule().Message("invalid field"), "https://good.test", false},
		{"message for template", laraveluri.TemplateRule().Message("invalid field"), "/books/{id", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.rule.Validate(t.Context(), validation.Field{Path: "value", Present: true, Value: tc.value})
			if tc.pass {
				if err != nil {
					t.Fatalf("expected rule to pass, got %v", err)
				}
				return
			}
			var failure *validation.Failure
			if !errors.As(err, &failure) {
				t.Fatalf("expected field failure, got %v", err)
			}
			if strings.HasPrefix(tc.name, "message for ") && failure.Message != "invalid field" {
				t.Errorf("custom rule message = %q", failure.Message)
			}
		})
	}
}

func assertURI(t *testing.T, value *uri.URI, err error, want string) {
	t.Helper()
	if err != nil {
		t.Fatalf("URI error = %v, want %q", err, want)
	}
	if value == nil || value.String() != want {
		t.Errorf("URI = %v, want %q", value, want)
	}
}
