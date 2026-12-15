// Ported from league/uri 7.10.1 (MIT) and league/uri-interfaces 7.10.1 (MIT).
package uri

import (
	"slices"
	"strings"
)

// ComparisonMode determines whether URI equality includes the fragment. PHP equivalent: League\Uri\UriComparisonMode.
type ComparisonMode uint8

const (
	// ExcludeFragment ignores fragments. PHP equivalent: League\Uri\UriComparisonMode::ExcludeFragment.
	ExcludeFragment ComparisonMode = iota
	// IncludeFragment compares fragments. PHP equivalent: League\Uri\UriComparisonMode::IncludeFragment.
	IncludeFragment
)

// IsAbsolute reports a present scheme. PHP equivalent: League\Uri\Uri::isAbsolute.
func (u URI) IsAbsolute() bool { return u.c.Scheme != nil }

// IsNetworkPath reports a relative reference with an authority. PHP equivalent: League\Uri\Uri::isNetworkPath.
func (u URI) IsNetworkPath() bool { return !u.IsAbsolute() && u.HasHost() }

// IsAbsolutePath reports a scheme-less, authority-less, rooted path. PHP equivalent: League\Uri\Uri::isAbsolutePath.
func (u URI) IsAbsolutePath() bool {
	return !u.IsAbsolute() && !u.HasHost() && strings.HasPrefix(u.c.Path, "/")
}

// IsRelativePath reports an unrooted relative path reference. PHP equivalent: League\Uri\Uri::isRelativePath.
func (u URI) IsRelativePath() bool {
	return !u.IsAbsolute() && !u.HasHost() && !strings.HasPrefix(u.c.Path, "/")
}

// IsOpaque reports an absolute URI without an authority. PHP equivalent: League\Uri\Uri::isOpaque.
func (u URI) IsOpaque() bool { return u.IsAbsolute() && !u.HasHost() }

func canonicalOriginHost(host string) string {
	if strings.HasPrefix(host, "[") {
		return IPv6Compress(host)
	}
	if v, ok := IPv4ToDecimal(host); ok {
		return v
	}
	return host
}

// Origin returns the canonical tuple origin. PHP equivalent: League\Uri\Uri::getOrigin.
func (u URI) Origin() *string {
	c := u.c
	scheme := UriScheme(value(c.Scheme))
	if scheme == SchemeBlob {
		i := strings.LastIndexByte(c.Path, '/')
		if i < 0 || c.Path[:i] == "null" {
			return nil
		}
		o, err := Parse(c.Path[:i])
		if err != nil {
			return nil
		}
		return o.Origin()
	}
	if !scheme.IsWhatWGSpecial() || value(c.Host) == "" {
		return nil
	}
	host := canonicalOriginHost(*c.Host)
	c = Components{Scheme: c.Scheme, Host: &host, Port: c.Port}
	res, err := BuildComponents(c)
	if err != nil {
		return nil
	}
	return &res
}

// IsCrossOrigin reports different or opaque origins. PHP equivalent: League\Uri\Uri::isCrossOrigin.
func (u URI) IsCrossOrigin(other string) bool { return !u.IsSameOrigin(other) }

// IsSameOrigin compares canonical tuple origins. PHP equivalent: League\Uri\Uri::isSameOrigin.
func (u URI) IsSameOrigin(other string) bool {
	v := TryParse(other)
	o := u.Origin()
	return v != nil && o != nil && equalPtr(o, v.Origin())
}

// Normalize performs URI syntax and scheme normalization. PHP equivalent: League\Uri\Uri::normalize.
func (u URI) Normalize() (URI, error) {
	c, err := normalizeComponents(u.c)
	if err != nil {
		return URI{}, err
	}
	if c.Host != nil && c.Path == "" && UriScheme(value(c.Scheme)).IsWhatWGSpecial() {
		c.Path = "/"
	}
	return FromComponents(c)
}

// Equals compares normalized URIs. PHP equivalent: League\Uri\Uri::equals.
func (u URI) Equals(other string, mode ...ComparisonMode) bool {
	v, err := Parse(other)
	if err != nil {
		return false
	}
	if len(mode) == 0 || mode[0] == ExcludeFragment {
		u.c.Fragment = nil
		v.c.Fragment = nil
	}
	a, err := u.Normalize()
	b, otherErr := v.Normalize()
	return err == nil && otherErr == nil && a.text == b.text
}

// IsSameDocument compares normalized URIs excluding fragments. PHP equivalent: League\Uri\Uri::isSameDocument.
func (u URI) IsSameDocument(other string) bool { return u.Equals(other) }

// Resolve resolves a reference against this URI. PHP equivalent: League\Uri\Uri::resolve.
func (u URI) Resolve(reference string) (URI, error) {
	if u.c.Scheme == nil {
		return URI{}, failure("resolve URI", ErrSyntax)
	}
	ref, err := Parse(reference)
	if err != nil {
		return URI{}, err
	}
	return FromComponents(resolveComponents(ref.c, u.c))
}

// Resolve resolves a URI against an absolute base URI. PHP equivalent: League\Uri\UriResolver::resolve.
//
// Resolve("../cover.png", "https://example.test/books/one/") resolves to "/books/cover.png" on the base host.
func Resolve(reference, base string) (URI, error) { return ParseWithBase(reference, base) }

// Relativize computes a reference to a target against this URI. PHP equivalent: League\Uri\Uri::relativize.
func (u URI) Relativize(target string) (URI, error) {
	v, err := Parse(target)
	if err != nil {
		return URI{}, err
	}
	return u.relativize(v)
}

func (u URI) relativize(v URI) (URI, error) {
	if !equalPtr(u.c.Scheme, v.c.Scheme) || !equalPtr(u.Authority(), v.Authority()) || v.IsRelativePath() {
		return v, nil
	}
	c := Components{Path: v.c.Path, Query: v.c.Query, Fragment: v.c.Fragment}
	if u.c.Path == c.Path {
		switch {
		case equalPtr(u.c.Query, c.Query):
			c.Path, c.Query = "", nil
		case c.Query != nil:
			c.Path = ""
		default:
			i := strings.LastIndexByte(c.Path, '/')
			c.Path = c.Path[i+1:]
			if c.Path == "" {
				c.Path = "./"
			}
		}
	} else {
		base := strings.Split(strings.TrimPrefix(u.c.Path, "/"), "/")
		target := strings.Split(strings.TrimPrefix(c.Path, "/"), "/")
		base = base[:len(base)-1]
		for len(base) > 0 && len(target) > 1 && base[0] == target[0] {
			base, target = base[1:], target[1:]
		}
		c.Path = strings.Repeat("../", len(base)) + strings.Join(target, "/")
		if c.Path == "" {
			switch u.c.Path {
			case "", "/":
				c.Path = u.c.Path
			default:
				c.Path = "./"
			}
		} else if strings.HasPrefix(c.Path, "/") {
			c.Path = "./" + c.Path
		}
	}
	c.Path = guardPath(c, c.Path)
	return FromComponents(c)
}

// Relativize computes a URI reference against a base. PHP equivalent: League\Uri\UriResolver::relativize.
func Relativize(target, base string) (URI, error) {
	u, err := Parse(base)
	if err != nil {
		return URI{}, err
	}
	return u.Relativize(target)
}

// BaseURI wraps a URI with URI analysis operations. PHP equivalent: League\Uri\BaseUri.
type BaseURI struct{ URI }

// NewBaseURI constructs a base URI. PHP equivalent: League\Uri\BaseUri::from.
func NewBaseURI(s string) (BaseURI, error) {
	u, err := parseBaseURI(s)
	return BaseURI{u}, err
}

func parseBaseURI(s string) (URI, error) {
	u, err := Parse(s)
	if err != nil || u.c.Host == nil {
		return u, err
	}
	if host := canonicalOriginHost(*u.c.Host); host != *u.c.Host {
		return u.WithHost(&host)
	}
	return u, nil
}

// Resolve resolves a reference and retains the wrapper. PHP equivalent: League\Uri\BaseUri::resolve.
func (b BaseURI) Resolve(reference string) (BaseURI, error) {
	u, err := b.URI.Resolve(reference)
	if err != nil || u.c.Host == nil {
		return BaseURI{u}, err
	}
	if host := canonicalOriginHost(*u.c.Host); host != *u.c.Host {
		u, err = u.WithHost(&host)
	}
	return BaseURI{u}, err
}

// Relativize computes a relative reference and retains the wrapper. PHP equivalent: League\Uri\BaseUri::relativize.
func (b BaseURI) Relativize(target string) (BaseURI, error) {
	v, err := parseBaseURI(target)
	if err != nil {
		return BaseURI{}, err
	}
	u, err := b.URI.relativize(v)
	return BaseURI{u}, err
}

// HasIDN reports a valid internationalized domain. PHP equivalent: League\Uri\BaseUri::hasIdn.
func (b BaseURI) HasIDN() bool { return IsIDN(value(b.c.Host)) }

// HasIPv4 recognizes canonical, legacy, and embedded IPv4 forms. PHP equivalent: League\Uri\BaseUri::hasIPv4.
func (b BaseURI) HasIPv4() bool { return IsIPv4(value(b.c.Host)) }

// UnixPath converts to a Unix path. PHP equivalent: League\Uri\BaseUri::unixPath.
func (b BaseURI) UnixPath() *string { return b.ToUnixPath() }

// WindowsPath converts to a Windows path. PHP equivalent: League\Uri\BaseUri::windowsPath.
func (b BaseURI) WindowsPath() *string { return b.ToWindowsPath() }

// IsSameDocument compares canonical URIs and sorted query pairs. PHP equivalent: League\Uri\BaseUri::isSameDocument.
func (b BaseURI) IsSameDocument(other string) bool {
	v, err := Parse(other)
	if err != nil {
		return false
	}
	left, ok := documentKey(b.URI)
	right, valid := documentKey(v)
	return ok && valid && left == right
}

func documentKey(u URI) (string, bool) {
	u.c.Fragment = nil
	if u.c.Host != nil {
		u.c.Host = StrPtr(canonicalOriginHost(*u.c.Host))
	}
	if u.c.Host != nil && u.c.Path == "" {
		u.c.Path = "/"
	}
	if u.c.Query != nil && strings.Contains(*u.c.Query, "&") {
		pairs := strings.Split(NormalizeQuery(*u.c.Query), "&")
		slices.Sort(pairs)
		u.c.Query = StrPtr(strings.Join(pairs, "&"))
	}
	n, err := u.Normalize()
	return n.String(), err == nil
}

// URIInfo exposes URI analysis helpers. PHP equivalent: League\Uri\UriInfo.
type URIInfo struct{ BaseURI }

// URIResolver operates on references with a fixed base. PHP equivalent: League\Uri\UriResolver.
type URIResolver struct{ BaseURI }

// GetURI returns the wrapped immutable URI. PHP equivalent: League\Uri\BaseUri::getUri.
func (b BaseURI) GetURI() URI { return b.URI }

// GetURIString returns the wrapped URI serialization. PHP equivalent: League\Uri\BaseUri::getUriString.
func (b BaseURI) GetURIString() string { return b.String() }
