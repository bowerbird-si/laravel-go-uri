// Ported from league/uri 7.10.1 (MIT).
package uri

import (
	"encoding/json"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
)

// Version identifies this Go port's release. PHP equivalent: the league/uri Composer package version.
const Version = "0.1.0"

// URI is an immutable RFC 3986 URI reference. PHP equivalent: League\Uri\Uri.
type URI struct {
	c    Components
	text string
}

// Parse constructs a URI reference and encodes its components. PHP equivalent: League\Uri\Uri::new.
//
// Parse("https://example.test/books") returns an absolute URI.
func Parse(s string) (URI, error) {
	if strings.TrimSpace(s) != s {
		return URI{}, failure("parse URI", ErrSyntax)
	}
	c, err := parseComponents(s, true)
	if err != nil {
		return URI{}, err
	}
	return FromComponents(c)
}

// TryParse returns nil if the URI is invalid. PHP equivalent: League\Uri\Uri::tryNew.
func TryParse(s string) *URI {
	u, err := Parse(s)
	if err != nil {
		return nil
	}
	return &u
}

// ParseWithBase resolves a reference against an absolute base. PHP equivalent: League\Uri\Uri::parse.
func ParseWithBase(s, base string) (URI, error) {
	b, err := Parse(base)
	if err != nil {
		return URI{}, err
	}
	return b.Resolve(s)
}

// FromComponents encodes and validates a URI component map. PHP equivalent: League\Uri\Uri::fromComponents.
func FromComponents(c Components) (URI, error) {
	for _, p := range []*string{c.Scheme, c.User, c.Pass, c.Host, c.Query, c.Fragment, &c.Path} {
		if p != nil && hasControl(*p) {
			return URI{}, failure("construct URI", ErrSyntax)
		}
	}
	c.Scheme = mapString(c.Scheme, asciiLower)
	if c.Scheme != nil && (*c.Scheme == "" || !IsValidScheme(*c.Scheme)) {
		return URI{}, failure("construct URI scheme", ErrSyntax)
	}
	c.Port = clonePtr(c.Port)
	var err error
	if c.Host != nil {
		h, err := NewHostRecord(c.Host)
		if err != nil {
			return URI{}, err
		}
		c.Host = h.ToASCII()
	}
	if c.User == nil && c.Pass != nil {
		c.User = StrPtr("")
	}
	c.User, c.Pass = mapString(c.User, EncodeUser), mapString(c.Pass, EncodePassword)
	c.Query, c.Fragment = mapString(c.Query, EncodeQueryOrFragment), mapString(c.Fragment, EncodeQueryOrFragment)
	scheme := UriScheme(value(c.Scheme))
	hasPort := c.Port != nil || c.EmptyPort
	if scheme == SchemeFile && hasPort {
		return URI{}, failure("construct file URI", ErrSyntax)
	}
	if c.Port != nil && equalPtr(c.Port, scheme.DefaultPort()) {
		c.Port = nil
	}
	switch scheme {
	case SchemeData:
		c.Path, err = formatDataPath(c.Path)
		if err != nil {
			return URI{}, err
		}
	case SchemeFile:
		c.Path = formatFilePath(c.Path)
	}
	if c.Scheme == nil && c.Host == nil && firstColon(c.Path) {
		return URI{}, failure("construct relative URI", ErrSyntax)
	}
	c.Path = guardPath(c, EncodePath(c.Path))
	text, err := BuildComponents(c)
	if err != nil {
		return URI{}, err
	}
	u := URI{c: c, text: text}
	if !u.validScheme(scheme) {
		return URI{}, failure("validate URI scheme", ErrSyntax)
	}
	return u, nil
}

var blobUUID = regexp.MustCompile("(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$")
var mailHeader = regexp.MustCompile("^[a-zA-Z0-9'" + string(rune(96)) + "#$%&*+.^_|~!-]+$")

func (u URI) validScheme(scheme UriScheme) bool {
	c := u.c
	hasHost := value(c.Host) != ""
	noQueryOrFragment := c.Query == nil && c.Fragment == nil
	switch scheme {
	case SchemeBlob:
		sep := strings.LastIndexByte(c.Path, '/')
		if c.Host != nil || !noQueryOrFragment || sep < 0 || !blobUUID.MatchString(c.Path[sep+1:]) {
			return false
		}
		origin := c.Path[:sep]
		if origin == "null" {
			return true
		}
		b, err := ParseComponents(origin)
		return err == nil && b.Path == "" && b.Query == nil && b.Fragment == nil && UriScheme(value(b.Scheme)).IsWhatWGSpecial() && value(b.Host) != "" && b.User == nil
	case SchemeMailto:
		return validMailto(c)
	case SchemeAbout, SchemeJavascript, SchemeData:
		return c.Host == nil && noQueryOrFragment
	case SchemeFile:
		return c.Host != nil && c.User == nil && c.Pass == nil && c.Port == nil && !c.EmptyPort && noQueryOrFragment
	case SchemeFTP, SchemeGopher, SchemeAFP, SchemeDict, SchemeMSRP, SchemeMSRPS, SchemeMTQP, SchemeRsync, SchemeSSH, SchemeSVN, SchemeSNMP:
		return hasHost && noQueryOrFragment
	case SchemeHTTP, SchemeHTTPS:
		return hasHost
	case SchemeWS, SchemeWSS, SchemeIPP, SchemeIPPS:
		return hasHost && c.Fragment == nil
	case SchemeLDAP, SchemeLDAPS, SchemeAcap, SchemeIMAP, SchemeIMAPS, SchemeRedis:
		return c.Fragment == nil
	case SchemeProspero:
		return noQueryOrFragment && c.User == nil
	case SchemeURN:
		_, err := ParseURN(u.text)
		return err == nil
	case SchemeTelnet, SchemeTn3270:
		return noQueryOrFragment && (c.Path == "" || c.Path == "/")
	case SchemeVNC:
		return c.Host != nil && c.Fragment == nil && c.Path == ""
	}
	switch scheme.Type() {
	case SchemeOpaque:
		return c.Host == nil
	case SchemeHierarchical:
		return c.Host != nil
	default:
		return true
	}
}

func validMailto(c Components) bool {
	if c.Host != nil || c.Fragment != nil || strings.Contains(value(c.Query), "?") {
		return false
	}
	pairs, err := ParseQuery(c.Query)
	if err != nil {
		return false
	}
	to := false
	for _, p := range pairs {
		key := strings.ToLower(p.Key)
		switch key {
		case "to", "cc", "bcc", "reply-to", "from", "sender", "resent-to", "resent-cc", "resent-bcc", "resent-from", "resent-sender", "return-path", "delivery-to", "site-owner":
			if !validEmailList(value(p.Value)) {
				return false
			}
			to = to || key == "to"
		default:
			if !mailHeader.MatchString(p.Key) {
				return false
			}
		}
	}
	return c.Path == "" && to || validEmailList(c.Path)
}

func validEmailList(s string) bool {
	for item := range strings.SplitSeq(s, ",") {
		email, err := DecodeAll(item)
		if err != nil {
			return false
		}
		addr, err := mail.ParseAddress(email)
		if err != nil || addr.Address != email || addr.Name != "" {
			return false
		}
	}
	return true
}

// String serializes the ASCII URI. PHP equivalent: League\Uri\Uri::toString.
func (u URI) String() string { return u.text }

// ToASCIIString serializes the ASCII URI. PHP equivalent: League\Uri\Uri::toAsciiString.
func (u URI) ToASCIIString() string { return u.text }

// ToUnicodeString serializes the URI with a Unicode hostname. PHP equivalent: League\Uri\Uri::toUnicodeString.
func (u URI) ToUnicodeString() string {
	c := u.c
	c.Host = u.UnicodeHost()
	s, _ := BuildComponents(c)
	return s
}

// ToDisplayString converts the URI to IRI form. PHP equivalent: League\Uri\Uri::toDisplayString.
func (u URI) ToDisplayString() (string, error) { return iriComponents(u.c) }

// ToComponents copies this URI's component map. PHP equivalent: League\Uri\Uri::toComponents.
func (u URI) ToComponents() Components {
	c := u.c
	c.Scheme, c.User, c.Pass, c.Host = clonePtr(c.Scheme), clonePtr(c.User), clonePtr(c.Pass), clonePtr(c.Host)
	c.Port, c.Query, c.Fragment = clonePtr(c.Port), clonePtr(c.Query), clonePtr(c.Fragment)
	return c
}

// Authority returns the optional serialized authority. PHP equivalent: League\Uri\Uri::getAuthority.
func (u URI) Authority() *string { a, _ := BuildAuthority(u.c.authority()); return a }

// UserInfo returns the optional userinfo. PHP equivalent: League\Uri\Uri::getUserInfo.
func (u URI) UserInfo() *string { return userInfo(u.c.User, u.c.Pass) }

// UnicodeHost returns the optional host in Unicode form. PHP equivalent: League\Uri\Uri::getUnicodeHost.
func (u URI) UnicodeHost() *string { return ParseHostRecord(u.c.Host).ToUnicode() }

// Redacted serializes the URI with its password replaced. PHP equivalent: League\Uri\Uri::toString with a redacted password.
func (u URI) Redacted() string {
	if u.c.Pass == nil {
		return u.String()
	}
	c := u.c
	c.Pass = StrPtr("REDACTED")
	s, _ := BuildComponents(c)
	return s
}

// MarshalText serializes the URI. PHP equivalent: League\Uri\Uri::toString.
func (u URI) MarshalText() ([]byte, error) { return []byte(u.text), nil }

// UnmarshalText parses and replaces a URI on success. PHP equivalent: League\Uri\Uri::new.
func (u *URI) UnmarshalText(data []byte) error {
	v, err := Parse(string(data))
	if err == nil {
		*u = v
	}
	return err
}

// MarshalJSON serializes the URI as a JSON string. PHP equivalent: League\Uri\Uri::jsonSerialize.
func (u URI) MarshalJSON() ([]byte, error) { return json.Marshal(u.text) }

// UnmarshalJSON parses a JSON URI string. PHP equivalent: League\Uri\Uri::new on a JSON string.
func (u *URI) UnmarshalJSON(data []byte) error {
	var s *string
	if err := json.Unmarshal(data, &s); err != nil || s == nil {
		return failure("decode URI JSON", ErrSyntax)
	}
	return u.UnmarshalText([]byte(*s))
}

// FromNetURL imports the serialization of a Go URL. PHP equivalent: League\Uri\Uri::createFromUri.
func FromNetURL(u *url.URL) (URI, error) {
	if u == nil {
		return URI{}, failure("import net/url", ErrInvalidArgument)
	}
	return Parse(u.String())
}

// ToNetURL converts to a Go URL and rejects representations that change on serialization. PHP equivalent: League\Uri\HttpFactory::createUri.
func (u URI) ToNetURL() (*url.URL, error) {
	v, err := url.Parse(u.text)
	if err != nil || v.String() != u.text {
		return nil, failure("export net/url", ErrConversionFailed)
	}
	return v, nil
}

// WithUserInfo returns a URI with replaced credentials. PHP equivalent: League\Uri\Uri::withUserInfo.
func (u URI) WithUserInfo(user, pass *string) (URI, error) {
	c := u.c
	c.User, c.Pass = user, pass
	return FromComponents(c)
}

// When applies one of two transformations. PHP equivalent: League\Uri\Uri::when.
func (u URI) When(condition bool, onTrue, onFalse func(URI) (URI, error)) (URI, error) {
	if condition {
		return u.Transform(onTrue)
	}
	return u.Transform(onFalse)
}

// Transform applies a URI transformation. PHP equivalent: League\Uri\Uri::transform.
func (u URI) Transform(fn func(URI) (URI, error)) (URI, error) {
	if fn == nil {
		return u, nil
	}
	return fn(u)
}

// Scheme returns the URI scheme. PHP equivalent: League\Uri\Uri::getScheme.
func (u URI) Scheme() *string { return clonePtr(u.c.Scheme) }

// WithScheme replaces the URI scheme. PHP equivalent: League\Uri\Uri::withScheme.
func (u URI) WithScheme(v *string) (URI, error) {
	c := u.c
	c.Scheme = v
	return FromComponents(c)
}

// HasScheme reports whether the scheme is present. PHP equivalent: League\Uri\Uri::getScheme compared to null.
func (u URI) HasScheme() bool { return u.c.Scheme != nil }

// Username returns the URI username. PHP equivalent: League\Uri\Uri::getUsername.
func (u URI) Username() *string { return clonePtr(u.c.User) }

// WithUsername replaces the URI username. PHP equivalent: League\Uri\Uri::withUsername.
func (u URI) WithUsername(v *string) (URI, error) {
	c := u.c
	c.User = v
	if v == nil {
		c.Pass = nil
	}
	return FromComponents(c)
}

// HasUsername reports whether the username is present. PHP equivalent: League\Uri\Uri::getUsername compared to null.
func (u URI) HasUsername() bool { return u.c.User != nil }

// Password returns the URI password. PHP equivalent: League\Uri\Uri::getPassword.
func (u URI) Password() *string { return clonePtr(u.c.Pass) }

// WithPassword replaces the URI password. PHP equivalent: League\Uri\Uri::withPassword.
func (u URI) WithPassword(v *string) (URI, error) {
	c := u.c
	c.Pass = v
	return FromComponents(c)
}

// HasPassword reports whether the password is present. PHP equivalent: League\Uri\Uri::getPassword compared to null.
func (u URI) HasPassword() bool { return u.c.Pass != nil }

// Host returns the URI host. PHP equivalent: League\Uri\Uri::getHost.
func (u URI) Host() *string { return clonePtr(u.c.Host) }

// WithHost replaces the URI host. PHP equivalent: League\Uri\Uri::withHost.
func (u URI) WithHost(v *string) (URI, error) {
	c := u.c
	c.Host = v
	return FromComponents(c)
}

// HasHost reports whether the host is present. PHP equivalent: League\Uri\Uri::getHost compared to null.
func (u URI) HasHost() bool { return u.c.Host != nil }

// Port returns the URI port. PHP equivalent: League\Uri\Uri::getPort.
func (u URI) Port() *int { return clonePtr(u.c.Port) }

// WithPort replaces the URI port. PHP equivalent: League\Uri\Uri::withPort.
func (u URI) WithPort(v *int) (URI, error) {
	c := u.c
	c.Port = v
	c.EmptyPort = false
	return FromComponents(c)
}

// HasPort reports whether the port is present. PHP equivalent: League\Uri\Uri::getPort compared to null.
func (u URI) HasPort() bool { return u.c.Port != nil || u.c.EmptyPort }

// Path returns the URI path. PHP equivalent: League\Uri\Uri::getPath.
func (u URI) Path() string { return u.c.Path }

// WithPath replaces the URI path. PHP equivalent: League\Uri\Uri::withPath.
func (u URI) WithPath(v string) (URI, error) {
	c := u.c
	c.Path = v
	return FromComponents(c)
}

// Query returns the URI query. PHP equivalent: League\Uri\Uri::getQuery.
func (u URI) Query() *string { return clonePtr(u.c.Query) }

// WithQuery replaces the URI query. PHP equivalent: League\Uri\Uri::withQuery.
func (u URI) WithQuery(v *string) (URI, error) {
	c := u.c
	c.Query = v
	return FromComponents(c)
}

// HasQuery reports whether the query is present. PHP equivalent: League\Uri\Uri::getQuery compared to null.
func (u URI) HasQuery() bool { return u.c.Query != nil }

// Fragment returns the URI fragment. PHP equivalent: League\Uri\Uri::getFragment.
func (u URI) Fragment() *string { return clonePtr(u.c.Fragment) }

// WithFragment replaces the URI fragment. PHP equivalent: League\Uri\Uri::withFragment.
func (u URI) WithFragment(v *string) (URI, error) {
	c := u.c
	c.Fragment = v
	return FromComponents(c)
}

// HasFragment reports whether the fragment is present. PHP equivalent: League\Uri\Uri::getFragment compared to null.
func (u URI) HasFragment() bool { return u.c.Fragment != nil }

// IsIPv4Host classifies the URI host. PHP equivalent: League\Uri\Uri::isIpv4Host.
func (u URI) IsIPv4Host() bool { return IsIPv4Host(value(u.c.Host)) }

// IsIPv6Host classifies the URI host. PHP equivalent: League\Uri\Uri::isIpv6Host.
func (u URI) IsIPv6Host() bool { return IsIPv6Host(value(u.c.Host)) }

// IsIPvFutureHost classifies the URI host. PHP equivalent: League\Uri\Uri::isIpvFutureHost.
func (u URI) IsIPvFutureHost() bool { return IsIPvFutureHost(value(u.c.Host)) }

// IsIPHost classifies the URI host. PHP equivalent: League\Uri\Uri::isIpHost.
func (u URI) IsIPHost() bool { return IsIPHost(value(u.c.Host)) }

// IsRegisteredNameHost classifies the URI host. PHP equivalent: League\Uri\Uri::isRegisteredNameHost.
func (u URI) IsRegisteredNameHost() bool { return IsRegisteredNameHost(value(u.c.Host)) }

// IsDomainHost classifies the URI host. PHP equivalent: League\Uri\Uri::isDomainHost.
func (u URI) IsDomainHost() bool { return ParseHostRecord(u.c.Host).IsDomainType() }
