// Ported from league/uri 7.10.1 (MIT).
package uri

import "strings"

// HTTP presents a PSR-7 style URI. PHP equivalent: League\Uri\Http.
type HTTP struct{ u URI }

func httpFromURI(u URI, err error) (HTTP, error) {
	if err != nil {
		return HTTP{}, err
	}
	if u.c.Port != nil && *u.c.Port > 65535 || u.c.Scheme == nil && u.c.Host != nil && *u.c.Host == "" {
		return HTTP{}, failure("construct HTTP URI", ErrSyntax)
	}
	c := u.c
	if value(c.Query) == "" {
		c.Query = nil
	}
	if value(c.Fragment) == "" {
		c.Fragment = nil
	}
	if value(u.UserInfo()) == "" {
		c.User, c.Pass = nil, nil
	}
	c.EmptyPort = false
	u, err = FromComponents(c)
	return HTTP{u}, err
}

// ParseHTTP parses a PSR-7 URI. PHP equivalent: League\Uri\Http::new.
func ParseHTTP(s string) (HTTP, error) { return httpFromURI(Parse(s)) }

// HTTPFactory creates PSR-7 style URIs. PHP equivalent: League\Uri\HttpFactory.
//
// HTTPFactory{}.CreateURI("https://example.com/") parses an HTTPS URI.
type HTTPFactory struct{}

// CreateURI parses a URI. PHP equivalent: League\Uri\HttpFactory::createUri.
func (HTTPFactory) CreateURI(s string) (HTTP, error) { return ParseHTTP(s) }

// TryParseHTTP returns nil for invalid PSR-7 URIs. PHP equivalent: League\Uri\Http::tryNew.
func TryParseHTTP(s string) *HTTP {
	h, err := ParseHTTP(s)
	if err != nil {
		return nil
	}
	return &h
}

// HTTPFromComponents builds a PSR-7 URI. PHP equivalent: League\Uri\Http::fromComponents.
func HTTPFromComponents(c Components) (HTTP, error) { return httpFromURI(FromComponents(c)) }

// HTTPFromServer builds a PSR-7 URI from trusted server metadata. PHP equivalent: League\Uri\Http::fromServer.
func HTTPFromServer(server map[string]string) (HTTP, error) { return httpFromURI(FromServer(server)) }

// HTTPFromTemplate expands a template to a PSR-7 URI. PHP equivalent: League\Uri\Http::fromTemplate.
func HTTPFromTemplate(template string, vars Variables) (HTTP, error) {
	return httpFromURI(FromTemplate(template, vars))
}

// ParseHTTPWithBase resolves a PSR-7 URI. PHP equivalent: League\Uri\Http::parse.
func ParseHTTPWithBase(s, base string) (HTTP, error) { return httpFromURI(ParseWithBase(s, base)) }

// String returns the URI serialization. PHP equivalent: League\Uri\Http::__toString.
func (h HTTP) String() string { return h.u.String() }

// MarshalJSON encodes this URI as JSON. PHP equivalent: League\Uri\Http::jsonSerialize.
func (h HTTP) MarshalJSON() ([]byte, error) { return h.u.MarshalJSON() }

// Path returns the path with leading slashes collapsed. PHP equivalent: League\Uri\Http::getPath.
func (h HTTP) Path() string {
	p := h.u.Path()
	if strings.HasPrefix(p, "//") {
		return "/" + strings.TrimLeft(p, "/")
	}
	return p
}

// WithUserInfo replaces the user and password. PHP equivalent: League\Uri\Http::withUserInfo.
func (h HTTP) WithUserInfo(user string, pass *string) (HTTP, error) {
	if user == "" {
		return httpFromURI(h.u.WithUserInfo(nil, nil))
	}
	return httpFromURI(h.u.WithUserInfo(&user, pass))
}

// When applies one of two transformations. PHP equivalent: League\Uri\Http::when.
func (h HTTP) When(condition bool, onTrue, onFalse func(HTTP) (HTTP, error)) (HTTP, error) {
	if condition {
		return h.Transform(onTrue)
	}
	return h.Transform(onFalse)
}

// Transform applies a transformation. PHP equivalent: League\Uri\Http::transform.
func (h HTTP) Transform(fn func(HTTP) (HTTP, error)) (HTTP, error) {
	if fn == nil {
		return h, nil
	}
	return fn(h)
}

// Scheme returns this URI component. PHP equivalent: League\Uri\Http::getScheme.
func (h HTTP) Scheme() string { return value(h.u.Scheme()) }

// Authority returns this URI component. PHP equivalent: League\Uri\Http::getAuthority.
func (h HTTP) Authority() string { return value(h.u.Authority()) }

// UserInfo returns this URI component. PHP equivalent: League\Uri\Http::getUserInfo.
func (h HTTP) UserInfo() string { return value(h.u.UserInfo()) }

// Host returns this URI component. PHP equivalent: League\Uri\Http::getHost.
func (h HTTP) Host() string { return value(h.u.Host()) }

// Port returns this URI component. PHP equivalent: League\Uri\Http::getPort.
func (h HTTP) Port() *int { return h.u.Port() }

// Query returns this URI component. PHP equivalent: League\Uri\Http::getQuery.
func (h HTTP) Query() string { return value(h.u.Query()) }

// Fragment returns this URI component. PHP equivalent: League\Uri\Http::getFragment.
func (h HTTP) Fragment() string { return value(h.u.Fragment()) }

// WithScheme replaces this URI component. PHP equivalent: League\Uri\Http::withScheme.
func (h HTTP) WithScheme(v string) (HTTP, error) {
	if v == "" {
		return httpFromURI(h.u.WithScheme(nil))
	}
	return httpFromURI(h.u.WithScheme(&v))
}

// WithHost replaces this URI component. PHP equivalent: League\Uri\Http::withHost.
func (h HTTP) WithHost(v string) (HTTP, error) {
	if v == "" {
		return httpFromURI(h.u.WithHost(nil))
	}
	return httpFromURI(h.u.WithHost(&v))
}

// WithPort replaces this URI component. PHP equivalent: League\Uri\Http::withPort.
func (h HTTP) WithPort(v *int) (HTTP, error) {
	return httpFromURI(h.u.WithPort(v))
}

// WithPath replaces this URI component. PHP equivalent: League\Uri\Http::withPath.
func (h HTTP) WithPath(v string) (HTTP, error) {
	return httpFromURI(h.u.WithPath(v))
}

// WithQuery replaces this URI component. PHP equivalent: League\Uri\Http::withQuery.
func (h HTTP) WithQuery(v string) (HTTP, error) {
	if v == "" {
		return httpFromURI(h.u.WithQuery(nil))
	}
	return httpFromURI(h.u.WithQuery(&v))
}

// WithFragment replaces this URI component. PHP equivalent: League\Uri\Http::withFragment.
func (h HTTP) WithFragment(v string) (HTTP, error) {
	if v == "" {
		return httpFromURI(h.u.WithFragment(nil))
	}
	return httpFromURI(h.u.WithFragment(&v))
}
