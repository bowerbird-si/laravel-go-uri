// Ported from league/uri-interfaces 7.10.1 (MIT).
package uri

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// Components represents a URI reference. PHP equivalent: League\Uri\UriString's component map.
type Components struct {
	// Scheme is nil for a relative reference. PHP equivalent: the scheme map entry.
	Scheme *string
	// User is the optional username. PHP equivalent: the user map entry.
	User *string
	// Pass is the optional password. PHP equivalent: the pass map entry.
	Pass *string
	// Host is nil for an absent authority. PHP equivalent: the host map entry.
	Host *string
	// Port is the numeric port. PHP equivalent: the port map entry.
	Port *int
	// EmptyPort records an explicit colon with an empty port. PHP equivalent: the port production of League\Uri\UriString::parseAuthority.
	EmptyPort bool
	// Path is the URI path. PHP equivalent: the path map entry.
	Path string
	// Query is nil when no query delimiter appears. PHP equivalent: the query map entry.
	Query *string
	// Fragment is nil when no fragment delimiter appears. PHP equivalent: the fragment map entry.
	Fragment *string
}

// AuthorityComponents represents URI authority components. PHP equivalent: League\Uri\UriString's authority map.
type AuthorityComponents struct {
	// User is the optional username. PHP equivalent: the user map entry.
	User *string
	// Pass is the optional password. PHP equivalent: the pass map entry.
	Pass *string
	// Host is present for every authority, including an empty one. PHP equivalent: the host map entry.
	Host *string
	// Port is the numeric port. PHP equivalent: the port map entry.
	Port *int
	// EmptyPort records an explicit empty port. PHP equivalent: the port production of League\Uri\UriString::parseAuthority.
	EmptyPort bool
}

// StrPtr returns a pointer to a string component. PHP equivalent: a non-null string in the League\Uri\UriString component map.
func StrPtr(s string) *string { return &s }

// IntPtr returns a pointer to an integer component. PHP equivalent: a non-null port in the League\Uri\UriString component map.
func IntPtr(n int) *int { return &n }

func clonePtr[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func value[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

func equalPtr[T comparable](a, b *T) bool { return (a == nil) == (b == nil) && value(a) == value(b) }

func mapString(p *string, f func(string) string) *string {
	if p == nil {
		return nil
	}
	return StrPtr(f(*p))
}

func (c Components) authority() AuthorityComponents {
	return AuthorityComponents{User: c.User, Pass: c.Pass, Host: c.Host, Port: c.Port, EmptyPort: c.EmptyPort}
}

func (c *Components) setAuthority(a AuthorityComponents) {
	c.User, c.Pass, c.Host, c.Port, c.EmptyPort = a.User, a.Pass, a.Host, a.Port, a.EmptyPort
}

// IsValidScheme validates an RFC 3986 scheme. PHP equivalent: League\Uri\UriString::isValidScheme.
func IsValidScheme(s string) bool {
	if s == "" {
		return true
	}
	if !alpha(s[0]) {
		return false
	}
	for i := 1; i < len(s); i++ {
		if c := s[i]; !alpha(c) && !digit(c) && strings.IndexByte("+.-", c) < 0 {
			return false
		}
	}
	return true
}

// ContainsRFC3986Chars reports whether the string contains only RFC 3986 URI characters. PHP equivalent: League\Uri\UriString::containsRfc3986Chars.
func ContainsRFC3986Chars(s string) bool {
	for i := range len(s) {
		if !unreserved(s[i]) && strings.IndexByte(reserved+"%", s[i]) < 0 {
			return false
		}
	}
	return true
}

// ContainsRFC3987Chars checks the allowed input character set. PHP equivalent: League\Uri\UriString::containsRfc3987Chars.
func ContainsRFC3987Chars(s string) bool {
	return !hasControl(s) && !strings.Contains(s, " ") && utf8.ValidString(s)
}

// ParseComponents splits a URI reference without percent-encoding it. PHP equivalent: League\Uri\UriString::parse.
func ParseComponents(s string) (Components, error) {
	return parseComponents(s, false)
}

func parseComponents(s string, allowSpaces bool) (Components, error) {
	var c Components
	if hasControl(s) || !utf8.ValidString(s) || !allowSpaces && strings.Contains(s, " ") {
		return c, failure("parse URI components", ErrSyntax)
	}
	var part string
	var found bool
	if s, part, found = strings.Cut(s, "#"); found {
		c.Fragment = StrPtr(part)
	}
	if s, part, found = strings.Cut(s, "?"); found {
		c.Query = StrPtr(part)
	}
	first, _, _ := strings.Cut(s, "/")
	if scheme, _, hasScheme := strings.Cut(first, ":"); hasScheme {
		if scheme == "" || !IsValidScheme(scheme) {
			return Components{}, failure("parse scheme", ErrSyntax)
		}
		c.Scheme = StrPtr(scheme)
		s = s[len(scheme)+1:]
	}
	if strings.HasPrefix(s, "//") {
		host, tail, slash := strings.Cut(s[2:], "/")
		a, err := parseAuthority(&host, allowSpaces)
		if err != nil {
			return Components{}, err
		}
		c.setAuthority(a)
		s = ""
		if slash {
			s = "/" + tail
		}
	}
	c.Path = s
	return c, nil
}

// ParseAuthority separates optional userinfo, host and port. PHP equivalent: League\Uri\UriString::parseAuthority.
func ParseAuthority(authority *string) (AuthorityComponents, error) {
	return parseAuthority(authority, false)
}

func parseAuthority(authority *string, allowSpaces bool) (AuthorityComponents, error) {
	var a AuthorityComponents
	if authority == nil {
		return a, nil
	}
	s := *authority
	err := failure("parse authority", ErrSyntax)
	if hasControl(s) || strings.ContainsAny(s, "/?#\\") || !allowSpaces && strings.Contains(s, " ") {
		return a, err
	}
	if raw, rest, found := strings.Cut(s, "@"); found {
		if strings.Contains(rest, "@") {
			return a, err
		}
		user, pass := splitUserInfo(raw)
		a.User, a.Pass = StrPtr(user), pass
		s = rest
	}
	host, port, hasPort := s, "", false
	if strings.HasPrefix(s, "[") {
		end := strings.IndexByte(s, ']')
		if end < 0 {
			return AuthorityComponents{}, err
		}
		host = s[:end+1]
		if end+1 < len(s) {
			if s[end+1] != ':' {
				return AuthorityComponents{}, err
			}
			port, hasPort = s[end+2:], true
		}
	} else {
		host, port, hasPort = strings.Cut(s, ":")
	}
	if !IsValidHost(host) {
		return AuthorityComponents{}, err
	}
	a.Host = StrPtr(host)
	if hasPort {
		if port == "" {
			a.EmptyPort = true
			return a, nil
		}
		for i := range len(port) {
			if !digit(port[i]) {
				return AuthorityComponents{}, err
			}
		}
		n, parseErr := strconv.ParseUint(port, 10, strconv.IntSize-1)
		if parseErr != nil {
			return AuthorityComponents{}, err
		}
		a.Port = IntPtr(int(n))
	}
	return a, nil
}

// BuildAuthority serializes authority fields. PHP equivalent: League\Uri\UriString::buildAuthority.
func BuildAuthority(a AuthorityComponents) (*string, error) {
	if a.Host == nil {
		if a.User != nil || a.Pass != nil || a.Port != nil || a.EmptyPort {
			return nil, failure("build authority", ErrSyntax)
		}
		return nil, nil
	}
	if hasControl(*a.Host) || hasControl(value(a.User)) || hasControl(value(a.Pass)) {
		return nil, failure("build authority", ErrSyntax)
	}
	if a.Port != nil && (*a.Port < 0 || a.EmptyPort) {
		return nil, failure("build authority", ErrSyntax)
	}
	user := a.User
	if user == nil && a.Pass != nil {
		user = StrPtr("")
	}
	host := *a.Host
	if info := userInfo(user, a.Pass); info != nil {
		host = *info + "@" + host
	}
	if a.Port != nil {
		host += ":" + strconv.Itoa(*a.Port)
	} else if a.EmptyPort {
		host += ":"
	}
	return &host, nil
}

// BuildComponents serializes a component map. PHP equivalent: League\Uri\UriString::build.
func BuildComponents(c Components) (string, error) {
	a, err := BuildAuthority(c.authority())
	if err != nil {
		return "", err
	}
	return BuildURI(c.Scheme, a, c.Path, c.Query, c.Fragment)
}

// BuildURI serializes already encoded components. PHP equivalent: League\Uri\UriString::buildUri.
func BuildURI(scheme, authority *string, path string, query, fragment *string) (string, error) {
	if hasControl(path) || hasControl(value(authority)) || hasControl(value(query)) || hasControl(value(fragment)) {
		return "", failure("build URI", ErrSyntax)
	}
	if authority != nil && path != "" && path[0] != '/' || authority == nil && strings.HasPrefix(path, "//") || scheme == nil && authority == nil && firstColon(path) {
		return "", failure("build URI", ErrSyntax)
	}
	if scheme != nil && (*scheme == "" || !IsValidScheme(*scheme)) {
		return "", failure("build URI", ErrSyntax)
	}
	var b strings.Builder
	if scheme != nil {
		b.WriteString(*scheme)
		b.WriteByte(':')
	}
	if authority != nil {
		b.WriteString("//")
		b.WriteString(*authority)
	}
	b.WriteString(path)
	if query != nil {
		b.WriteByte('?')
		b.WriteString(*query)
	}
	if fragment != nil {
		b.WriteByte('#')
		b.WriteString(*fragment)
	}
	return b.String(), nil
}

func firstColon(path string) bool {
	first, _, _ := strings.Cut(path, "/")
	return strings.Contains(first, ":")
}

func guardPath(c Components, path string) string {
	if c.Host != nil && path != "" && path[0] != '/' {
		return "/" + path
	}
	if c.Host == nil && strings.HasPrefix(path, "//") {
		return "/." + path
	}
	if c.Host == nil && c.Scheme == nil && firstColon(path) {
		return "./" + path
	}
	return path
}

// NormalizeAuthority normalizes a serialized authority. PHP equivalent: League\Uri\UriString::normalizeAuthority.
func NormalizeAuthority(authority *string) (*string, error) {
	a, err := ParseAuthority(authority)
	if err != nil {
		return nil, err
	}
	if a.Host != nil {
		h, err := NormalizeHost(*a.Host)
		if err != nil {
			return nil, err
		}
		a.Host = &h
	}
	a.User, a.Pass = mapString(a.User, NormalizeUser), mapString(a.Pass, NormalizePassword)
	return BuildAuthority(a)
}

func normalizeComponents(c Components) (Components, error) {
	c.Scheme = mapString(c.Scheme, asciiLower)
	if c.Host != nil {
		h, err := NormalizeHost(*c.Host)
		if err != nil {
			return Components{}, err
		}
		c.Host = &h
	}
	if c.Scheme != nil || c.Host != nil || strings.HasPrefix(c.Path, "/") {
		c.Path = RemoveDotSegments(strings.NewReplacer("%2e", ".", "%2E", ".").Replace(c.Path))
	}
	c.Path = guardPath(c, NormalizePath(c.Path))
	c.User, c.Pass = mapString(c.User, NormalizeUser), mapString(c.Pass, NormalizePassword)
	c.Query, c.Fragment = mapString(c.Query, NormalizeQuery), mapString(c.Fragment, NormalizeFragment)
	return c, nil
}

// ParseNormalized parses and normalizes a URI reference. PHP equivalent: League\Uri\UriString::parseNormalized.
func ParseNormalized(s string) (Components, error) {
	c, err := ParseComponents(s)
	if err != nil {
		return Components{}, err
	}
	return normalizeComponents(c)
}

// NormalizeString normalizes a URI reference. PHP equivalent: League\Uri\UriString::normalize.
//
// NormalizeString("/books/../index") returns "/index".
func NormalizeString(s string) (string, error) {
	c, err := ParseNormalized(s)
	if err != nil {
		return "", err
	}
	return BuildComponents(c)
}

// RemoveDotSegments removes RFC 3986 dot segments. PHP equivalent: League\Uri\UriString::removeDotSegments.
func RemoveDotSegments(path string) string {
	if !strings.Contains(path, ".") {
		return path
	}
	if path == "." || path == ".." {
		return ""
	}
	segments := make([]string, 0, strings.Count(path, "/")+1)
	last := ""
	for segment := range strings.SplitSeq(path, "/") {
		last = segment
		switch segment {
		case "..":
			if len(segments) > 0 {
				segments = segments[:len(segments)-1]
			}
		case ".":
		default:
			segments = append(segments, segment)
		}
	}
	out := strings.Join(segments, "/")
	if last == "." || last == ".." {
		out += "/"
	}
	if strings.HasPrefix(path, "/") && !strings.HasPrefix(out, "/") {
		out = "/" + out
	}
	return out
}

func resolveComponents(c, b Components) Components {
	if c.Scheme != nil {
		c.Path = guardPath(c, RemoveDotSegments(c.Path))
		return c
	}
	c.Scheme = b.Scheme
	if c.Host != nil {
		c.Path = guardPath(c, RemoveDotSegments(c.Path))
		return c
	}
	c.setAuthority(b.authority())
	switch {
	case c.Path == "":
		c.Path = b.Path
		if c.Query == nil {
			c.Query = b.Query
		}
	case strings.HasPrefix(c.Path, "/"):
		c.Path = RemoveDotSegments(c.Path)
	default:
		i := strings.LastIndexByte(b.Path, '/')
		prefix := b.Path[:i+1]
		if b.Host != nil && b.Path == "" {
			prefix = "/"
		}
		c.Path = RemoveDotSegments(prefix + c.Path)
	}
	c.Path = guardPath(c, c.Path)
	return c
}

// ResolveString resolves a URI reference against an absolute base. PHP equivalent: League\Uri\UriString::resolve.
func ResolveString(reference string, base ...string) (string, error) {
	c, err := ParseComponents(reference)
	if err != nil {
		return "", err
	}
	b := c
	if len(base) > 0 {
		b, err = ParseComponents(base[0])
		if err != nil {
			return "", err
		}
	}
	if b.Scheme == nil {
		return "", failure("resolve URI", ErrSyntax)
	}
	return BuildComponents(resolveComponents(c, b))
}

// ToIRIString converts encoded URI components to display form. PHP equivalent: League\Uri\UriString::toIriString.
func ToIRIString(raw string) (string, error) {
	c, err := ParseComponents(raw)
	if err != nil {
		return "", err
	}
	return iriComponents(c)
}

func iriComponents(c Components) (string, error) {
	if c.Host != nil {
		c.Host = ParseHostRecord(c.Host).ToUnicode()
	}
	for _, p := range []**string{&c.User, &c.Pass, &c.Query, &c.Fragment} {
		if *p == nil {
			continue
		}
		s, err := decodeChecked(**p, displayOctet, true)
		if err != nil {
			return "", err
		}
		*p = StrPtr(s)
	}
	path, err := DecodePath(c.Path)
	if err != nil {
		return "", err
	}
	c.Path = guardPath(c, path)
	return BuildComponents(c)
}
