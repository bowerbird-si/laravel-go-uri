package laraveluri

import (
	"context"
	"errors"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/bowerbird-si/laravel-go-uri"
	laravel "go.laravel.com"
	"go.laravel.com/web"
)

// Package installs the League URI adapter in a Laravel application. Its zero
// value installs the defaults. See [ExampleNew].
type Package struct {
	configure []func(*Config)
}

var _ laravel.Package = (*Package)(nil)

type serviceKey struct{}

// New constructs a League URI adapter. Callbacks amend environment-derived
// settings in order. See [ExampleNew].
func New(configure ...func(*Config)) *Package {
	return &Package{configure: slices.Clone(configure)}
}

// Register validates and installs the League URI service and request middleware.
// See [ExampleNew] for application setup.
func (p *Package) Register(app *laravel.Registrar) error {
	if p == nil {
		return errors.New("laraveluri: nil package")
	}

	cfg := DefaultConfig()
	cfg.readFrom(app.Env())
	if err := app.Env().Err(); err != nil {
		return err
	}
	for _, configure := range p.configure {
		if configure != nil {
			configure(&cfg)
		}
	}
	if cfg.BaseURI == "" {
		if raw := app.Config().App.URL; raw != "" {
			if _, err := parseBase(raw, cfg.BlockUserInfo); err == nil {
				cfg.BaseURI = raw
			}
		}
	}
	svc, err := newService(cfg)
	if err != nil {
		return err
	}

	app.Services(svc)
	app.Middleware(func(m *laravel.Middleware) {
		m.Global.Prepend(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
			return next(r.WithContext(context.WithValue(r.Context(), serviceKey{}, svc)))
		}))
	})
	return nil
}

// Service holds immutable application policy for League URI. Obtain it with
// [From] in HTTP handlers or [laravel.ServicesOf] in other application contexts.
type Service struct {
	config  Config
	base    *uri.URI
	schemes map[string]bool
	hosts   map[string]bool
}

var defaultService, _ = newService(DefaultConfig())

// From returns the League URI service for r. It uses defaults for a nil request
// or if the application has no URI middleware. See [ExampleNew].
func From(r *web.Request) *Service {
	if r == nil || r.Request == nil {
		return FromContext(context.Background())
	}
	return FromContext(r.Context())
}

// FromContext returns the League URI service attached by request middleware, or
// a default service if absent. For a CLI or other non-request application
// context, use laravel.ServicesOf[*Service](ctx). See [ExampleNew].
func FromContext(ctx context.Context) *Service {
	if ctx != nil {
		if svc, ok := ctx.Value(serviceKey{}).(*Service); ok {
			return svc
		}
	}
	svc := *defaultService
	return &svc
}

// Config returns an independent snapshot of the League URI policy. See [ExampleNew].
func (s *Service) Config() Config { return s.config.clone() }

// Parse parses a URI reference within the byte limit. PHP equivalent:
// League\Uri\Uri::new, for example From(nil).Parse("/books").
func (s *Service) Parse(raw string) (*uri.URI, error) {
	if len(raw) > s.config.MaxLength {
		return nil, errTooLong
	}
	u, err := uri.Parse(raw)
	if err != nil {
		return nil, errInvalidURI
	}
	return &u, nil
}

// Resolve resolves a reference against the configured base, or parses an
// absolute URI if no base is set. PHP equivalent: League\Uri\Uri::parse.
// For example, From(nil).Resolve("https://example.test/books") parses an
// absolute URI.
func (s *Service) Resolve(raw string) (*uri.URI, error) {
	if len(raw) > s.config.MaxLength {
		return nil, errTooLong
	}
	if s.base != nil {
		u, err := s.base.Resolve(raw)
		if err != nil {
			return nil, errInvalidURI
		}
		return &u, nil
	}

	u, err := s.Parse(raw)
	if err != nil {
		return nil, err
	}
	if !u.IsAbsolute() {
		return nil, errInvalidURI
	}
	return u, nil
}

// ValidateURI checks an absolute League URI against the scheme, userinfo, host,
// and length policy. It returns a URI with a canonical host. For example,
// From(nil).ValidateURI("https://example.test/books") accepts HTTPS.
func (s *Service) ValidateURI(raw string) (*uri.URI, error) {
	u, err := s.Parse(raw)
	if err != nil {
		return nil, err
	}
	if strings.ContainsRune(raw, '\\') || !s.permitsURI(u) {
		return nil, errInvalidURI
	}

	u, err = canonicalAuthority(u)
	if err != nil || len(s.hosts) > 0 && !s.hosts[stringValue(u.Host())] {
		return nil, errInvalidURI
	}
	return u, nil
}

// ValidateRedirect checks a target for use as a Location header. It accepts a
// permitted root-relative path or an absolute URI with a permitted scheme and
// either the configured origin or an explicitly allowed host. Use the returned
// target as shown in [ExampleService_ValidateRedirect].
func (s *Service) ValidateRedirect(raw string) (*uri.URI, error) {
	if len(raw) > s.config.MaxLength {
		return nil, errTooLong
	}
	if !safeRedirectText(raw) || strings.HasPrefix(raw, "//") {
		return nil, errInvalidRedirect
	}

	u, err := s.Parse(raw)
	if err != nil {
		return nil, errInvalidRedirect
	}
	if u.IsAbsolutePath() && s.config.AllowRelativeRedirects {
		path, err := url.PathUnescape(u.Path())
		if err == nil && !strings.HasPrefix(path, "//") && !strings.HasPrefix(path, `/\`) {
			return u, nil
		}
		return nil, errInvalidRedirect
	}
	if !s.permitsURI(u) {
		return nil, errInvalidRedirect
	}

	u, err = canonicalAuthority(u)
	if err != nil || stringValue(u.Host()) == "" {
		return nil, errInvalidRedirect
	}
	if !s.hosts[*u.Host()] && !sameOrigin(s.base, u) {
		return nil, errInvalidRedirect
	}
	return u, nil
}

// RequestURI constructs a canonical absolute URI from the request's effective
// scheme, authority, escaped path, and query. PHP equivalent:
// League\Uri\Uri::fromServer. For example, use From(r).RequestURI(r) in a handler.
func (s *Service) RequestURI(r *web.Request) (*uri.URI, error) {
	if r == nil || r.Request == nil || r.URL == nil || r.Host == "" ||
		strings.ContainsAny(r.Host, "/?#@\\") {
		return nil, errInvalidURI
	}
	path := r.URL.EscapedPath()
	if path != "" && path[0] != '/' {
		return nil, errInvalidURI
	}
	raw := r.FullURL()
	if r.URL.ForceQuery && r.URL.RawQuery == "" {
		raw += "?"
	}
	u, err := s.Parse(raw)
	if err != nil {
		return nil, err
	}
	return canonicalAuthority(u)
}

var (
	errTooLong         = errors.New("laraveluri: URI exceeds the byte limit")
	errInvalidURI      = errors.New("laraveluri: invalid or disallowed URI")
	errInvalidRedirect = errors.New("laraveluri: unsafe redirect target")
	errInvalidBase     = errors.New("laraveluri: invalid BaseURI")
)

func parseBase(raw string, blockUserInfo bool) (*uri.URI, error) {
	if !safeRedirectText(raw) {
		return nil, errInvalidBase
	}
	u, err := uri.Parse(raw)
	if err != nil || !u.IsAbsolute() || stringValue(u.Host()) == "" || blockUserInfo && u.HasUsername() {
		return nil, errInvalidBase
	}
	canonical, err := canonicalAuthority(&u)
	if err != nil {
		return nil, errInvalidBase
	}
	return canonical, nil
}

func safeRedirectText(raw string) bool {
	if raw == "" || strings.ContainsRune(raw, '\\') {
		return false
	}
	decoded, err := url.PathUnescape(raw)
	return err == nil && strings.IndexFunc(decoded, unicode.IsControl) == -1
}

func (s *Service) permitsURI(u *uri.URI) bool {
	return s.schemes[stringValue(u.Scheme())] && (!s.config.BlockUserInfo || !u.HasUsername())
}

func canonicalAuthority(u *uri.URI) (*uri.URI, error) {
	c := u.ToComponents()
	if c.Port != nil && *c.Port > 65535 {
		return nil, errInvalidURI
	}
	if stringValue(c.Host) == "" {
		return u, nil
	}
	host, err := canonicalHost(*c.Host)
	if err != nil {
		return nil, err
	}
	c.Host = &host
	c.EmptyPort = false
	canonical, err := uri.FromComponents(c)
	if err != nil {
		return nil, errInvalidURI
	}
	return &canonical, nil
}

func canonicalHost(host string) (string, error) {
	// Handle IPv6 before the legacy IPv4 converter, which also recognizes
	// embedded IPv4 in 6to4 addresses. Those remain distinct destinations.
	if strings.Contains(host, ":") {
		ip, err := netip.ParseAddr(strings.TrimSuffix(strings.TrimPrefix(host, "["), "]"))
		if err != nil || !ip.Is6() || ip.Zone() != "" ||
			strings.HasPrefix(host, "[") != strings.HasSuffix(host, "]") {
			return "", errInvalidURI
		}
		if ip.Is4In6() {
			return ip.Unmap().String(), nil
		}
		return "[" + ip.String() + "]", nil
	}

	record, err := uri.NewHostRecord(&host)
	if err != nil {
		return "", errInvalidURI
	}
	ascii := strings.ToLower(*record.ToASCII())
	if ip, ok := uri.IPv4ToDecimal(ascii); ok && validIPv4Tail(ascii) {
		return ip, nil
	}
	hostRecord := uri.ParseHostRecord(&ascii)
	if hostRecord == nil || !hostRecord.IsDomainType() || endsInNumber(ascii) {
		return "", errInvalidURI
	}
	return ascii, nil
}

func validIPv4Tail(host string) bool {
	// The legacy converter also accepts a final part that carries into
	// preceding octets. Its value must fit in the remaining bytes.
	labels := strings.Split(strings.TrimSuffix(host, "."), ".")
	last := labels[len(labels)-1]
	if last == "0x" {
		return true
	}
	_, err := strconv.ParseUint(last, 0, (5-len(labels))*8)
	return err == nil
}

func endsInNumber(host string) bool {
	host = strings.TrimSuffix(host, ".")
	last := host[strings.LastIndexByte(host, '.')+1:]
	if hex, ok := strings.CutPrefix(last, "0x"); ok {
		return strings.Trim(hex, "0123456789abcdef") == ""
	}
	return strings.Trim(last, "0123456789") == ""
}

func sameOrigin(base, target *uri.URI) bool {
	// The URI core removes scheme-default ports during construction.
	return base != nil && stringValue(base.Scheme()) == stringValue(target.Scheme()) &&
		stringValue(base.Host()) == stringValue(target.Host()) && portValue(base.Port()) == portValue(target.Port())
}

func stringValue(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func portValue(p *int) int {
	if p == nil {
		return -1
	}
	return *p
}
