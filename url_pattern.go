// Ported from league/uri 7.10.1 (MIT).
package uri

import (
	"regexp"
	"strconv"
	"strings"
)

// PatternMatchMode controls URL pattern case matching. PHP equivalent: League\Uri\UrlPattern\MatchMode.
type PatternMatchMode uint8

const (
	// CaseSensitive uses case-sensitive matching. PHP equivalent: League\Uri\UrlPattern\MatchMode::CaseSensitive.
	CaseSensitive PatternMatchMode = iota
	// CaseInsensitive uses case-insensitive matching. PHP equivalent: League\Uri\UrlPattern\MatchMode::CaseInsensitive.
	CaseInsensitive
)

// PatternType classifies URL patterns. PHP equivalent: League\Uri\UrlPattern\PatternType.
type PatternType uint8

const (
	// PatternAbsolute requires a scheme pattern. PHP equivalent: League\Uri\UrlPattern\PatternType::Absolute.
	PatternAbsolute PatternType = iota + 1
	// PatternRelative leaves the scheme unspecified. PHP equivalent: League\Uri\UrlPattern\PatternType::Relative.
	PatternRelative
)

var patternNames = [...]string{"scheme", "username", "password", "host", "port", "path", "query", "fragment"}

const (
	patScheme = iota
	patUser
	patPass
	patHost
	patPort
	patPath
	patQuery
	patFragment
)

type patternPart struct {
	source      string
	re          *regexp.Regexp
	variables   bool
	regexpGroup bool
	names       []string
	groups      []int
}

// URLPattern matches individual URL components. PHP equivalent: League\Uri\UrlPattern.
type URLPattern struct {
	parts [len(patternNames)]patternPart
	kind  PatternType
}

// PatternResult stores per-component matches. PHP equivalent: League\Uri\UrlPattern\Result.
type PatternResult struct {
	// Input is the original URI string. PHP equivalent: League\Uri\UrlPattern\Result::$input.
	Input string
	// Components stores matches keyed by component name. PHP equivalent: League\Uri\UrlPattern\Result's component properties.
	Components map[string]ComponentResult
}

// ComponentResult contains one input component and its capture groups. PHP equivalent: League\Uri\UrlPattern\ComponentResult.
type ComponentResult struct {
	// Input is the matched component. PHP equivalent: League\Uri\UrlPattern\ComponentResult::$input.
	Input string
	// Groups maps names or numeric indices to captures. PHP equivalent: League\Uri\UrlPattern\ComponentResult::variables.
	Groups map[string]*string
}

// HasValue reports whether a match has captures. PHP equivalent: League\Uri\UrlPattern\ComponentResult::hasValue.
func (r ComponentResult) HasValue() bool {
	if len(r.Groups) == 1 {
		if v := r.Groups["0"]; v != nil && *v == "" {
			return false
		}
	}
	return len(r.Groups) != 0
}

// String returns a captured string or an optional default. PHP equivalent: League\Uri\UrlPattern\ComponentResult::string.
func (r ComponentResult) String(name string, fallback ...string) *string {
	if v := r.Groups[name]; v != nil {
		return clonePtr(v)
	}
	if len(fallback) > 0 {
		return StrPtr(fallback[0])
	}
	return nil
}

// Integer returns a captured integer or an optional default. PHP equivalent: League\Uri\UrlPattern\ComponentResult::integer.
func (r ComponentResult) Integer(name string, fallback ...int) *int {
	return scalarCapture(r.Groups[name], captureInteger, fallback)
}

// HasValue reports whether any component captured a value. PHP equivalent: League\Uri\UrlPattern\Result::hasValue.
func (r PatternResult) HasValue() bool {
	for _, c := range r.Components {
		if c.HasValue() {
			return true
		}
	}
	return false
}

// Variables returns a copy of the captured variables. PHP equivalent: League\Uri\UrlPattern\ComponentResult::variables.
func (r ComponentResult) Variables() map[string]*string {
	out := make(map[string]*string, len(r.Groups))
	for name, captured := range r.Groups {
		out[name] = clonePtr(captured)
	}
	return out
}

// Float returns a captured floating-point value or an optional default. PHP equivalent: League\Uri\UrlPattern\ComponentResult::float.
func (r ComponentResult) Float(name string, fallback ...float64) *float64 {
	return scalarCapture(r.Groups[name], captureFloat, fallback)
}

// Boolean returns a captured boolean or an optional default. PHP equivalent: League\Uri\UrlPattern\ComponentResult::boolean.
func (r ComponentResult) Boolean(name string, fallback ...bool) *bool {
	return scalarCapture(r.Groups[name], captureBoolean, fallback)
}

func captureBoolean(s string) (bool, bool) {
	switch strings.ToLower(trimCaptureSpace(s)) {
	case "1", "true", "on", "yes":
		return true, true
	case "0", "false", "off", "no", "":
		return false, true
	default:
		return false, false
	}
}

// Type reports whether the pattern specifies a scheme. PHP equivalent: League\Uri\UrlPattern::$type.
func (p URLPattern) Type() PatternType { return p.kind }

// HasVariable reports whether the pattern has explicit captures. PHP equivalent: League\Uri\UrlPattern::hasVariable.
func (p URLPattern) HasVariable() bool {
	for _, part := range p.parts {
		if part.variables {
			return true
		}
	}
	return false
}

// HasRegexpGroup reports whether any explicit regular expression occurs. PHP equivalent: League\Uri\UrlPattern::$hasRegexpGroup.
func (p URLPattern) HasRegexpGroup() bool {
	for _, part := range p.parts {
		if part.regexpGroup {
			return true
		}
	}
	return false
}

// Component returns a component's pattern. PHP equivalent: League\Uri\UrlPattern::__get.
func (p URLPattern) Component(name string) (string, bool) {
	for i, key := range patternNames {
		if name == key {
			return p.parts[i].source, true
		}
	}
	return "", false
}

// Match reports if every component matches. PHP equivalent: League\Uri\UrlPattern::match.
func (p URLPattern) Match(input string) bool {
	r, err := p.Extract(input)
	return err == nil && r != nil
}

// Extract returns matched URL components and captures. PHP equivalent: League\Uri\UrlPattern::extract.
func (p URLPattern) Extract(input string) (*PatternResult, error) {
	c, err := ParseComponents(input)
	if err != nil {
		return nil, err
	}
	port := ""
	if c.Port != nil && !equalPtr(c.Port, UriScheme(value(c.Scheme)).DefaultPort()) {
		port = strconv.Itoa(*c.Port)
	}
	host := value(c.Host)
	if c.Host != nil {
		host = value(ParseHostRecord(c.Host).ToASCII())
	}
	items := [len(patternNames)]string{asciiLower(value(c.Scheme)), value(c.User), value(c.Pass), host, port, c.Path, value(c.Query), value(c.Fragment)}
	r := &PatternResult{Input: input, Components: make(map[string]ComponentResult, len(items))}
	for i, s := range items {
		part := p.parts[i]
		if part.re == nil {
			return nil, failure("match URL pattern", ErrInvalidArgument)
		}
		match := part.re.FindStringSubmatchIndex(s)
		if match == nil {
			return nil, nil
		}
		c := ComponentResult{Input: s, Groups: make(map[string]*string, len(part.names))}
		for j, name := range part.names {
			k := part.groups[j] * 2
			c.Groups[name] = nil
			if match[k] < 0 {
				continue
			}
			v := s[match[k]:match[k+1]]
			if i == patHost {
				v = IDNAToUnicode(v).Domain()
			} else {
				v, err = DecodeAll(v)
				if err != nil {
					return nil, err
				}
			}
			c.Groups[name] = &v
		}
		r.Components[patternNames[i]] = c
	}
	return r, nil
}

// ParseURLPattern parses an absolute pattern or resolves one against a base. PHP equivalent: League\Uri\UrlPattern::from.
func ParseURLPattern(pattern string, base ...string) (URLPattern, error) {
	b, err := URLPatternBuilderFrom(pattern, base...)
	if err != nil {
		return URLPattern{}, err
	}
	return b.build(CaseSensitive, PatternAbsolute)
}

// TryParseURLPattern returns nil when a pattern cannot be parsed. PHP equivalent: League\Uri\UrlPattern::parse.
func TryParseURLPattern(pattern string, base ...string) *URLPattern {
	p, err := ParseURLPattern(pattern, base...)
	if err != nil {
		return nil
	}
	return &p
}

// URLPatternBuilder collects component patterns. PHP equivalent: League\Uri\UrlPatternBuilder.
type URLPatternBuilder struct {
	parts [len(patternNames)]*string
	base  *string
}

// NewURLPatternBuilder creates an empty builder. PHP equivalent: League\Uri\UrlPatternBuilder::__construct.
func NewURLPatternBuilder() *URLPatternBuilder { return new(URLPatternBuilder) }

func patternIdentifier(c byte) bool { return alpha(c) || digit(c) || c == '_' || c == '$' }

func questionModifier(s string, i int) bool {
	if i == 0 {
		return false
	}
	switch s[i-1] {
	case ')', '}', '*':
		return true
	}
	j := i
	for j > 0 && patternIdentifier(s[j-1]) {
		j--
	}
	return j < i && j > 0 && s[j-1] == ':'
}

func patternSeparators(s string, visit func(int, byte) bool) {
	paren, brace, bracket := 0, 0, 0
	class := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\\' {
			if i+1 < len(s) {
				if paren == 0 && brace == 0 && bracket == 0 && strings.ContainsRune(":?#", rune(s[i+1])) {
					if !visit(i+1, s[i+1]) {
						return
					}
				}
				i++
			}
			continue
		}
		if paren > 0 {
			switch c {
			case '[':
				class = true
			case ']':
				class = false
			case '(':
				if !class {
					paren++
				}
			case ')':
				if !class {
					paren--
				}
			}
			continue
		}
		switch c {
		case '(':
			paren++
		case '{':
			brace++
		case '}':
			brace--
		case '[':
			bracket++
		case ']':
			bracket--
		default:
			if brace == 0 && bracket == 0 && !visit(i, c) {
				return
			}
		}
	}
}

func patternCut(s string, delimiter byte, checkQuestion bool) (string, string, bool) {
	at := -1
	patternSeparators(s, func(i int, c byte) bool {
		if c != delimiter || checkQuestion && c == '?' && !strings.HasSuffix(s[:i], "\\") && questionModifier(s, i) {
			return true
		}
		at = i
		return false
	})
	if at < 0 {
		return s, "", false
	}
	left := s[:at]
	if delimiter == ':' || delimiter == '?' || delimiter == '#' {
		left = strings.TrimSuffix(left, "\\")
	}
	return left, s[at+1:], true
}

func splitPatternScheme(s string) (string, string, bool) {
	i := -1
	patternSeparators(s, func(pos int, c byte) bool {
		if c == '/' || c == '?' || c == '#' {
			return false
		}
		if c == ':' && pos > 0 && (pos+1 == len(s) || s[pos-1] == '\\' || !patternIdentifier(s[pos+1])) {
			i = pos
			return false
		}
		return true
	})
	if i < 0 {
		return "", s, false
	}
	return strings.TrimSuffix(s[:i], "\\"), s[i+1:], true
}

func splitPatternHostPort(authority string) (string, string, bool) {
	separator := -1
	patternSeparators(authority, func(i int, c byte) bool {
		if c != ':' || i == 0 {
			return true
		}
		if authority[i-1] == '\\' || i+1 == len(authority) ||
			authority[i+1] == ':' || digit(authority[i+1]) ||
			strings.IndexByte("*{(", authority[i+1]) >= 0 {
			separator = i
			return false
		}
		return true
	})
	if separator < 0 {
		return authority, "", false
	}
	host := strings.TrimSuffix(authority[:separator], "\\")
	return host, authority[separator+1:], true
}

// URLPatternBuilderFrom parses a pattern into a builder. PHP equivalent: League\Uri\UrlPatternBuilder::from.
func URLPatternBuilderFrom(pattern string, base ...string) (*URLPatternBuilder, error) {
	if hasControl(pattern) || len(pattern) > 16384 {
		return nil, failure("parse URL pattern", ErrSyntax)
	}
	b := NewURLPatternBuilder()
	if len(base) > 0 {
		b.base = StrPtr(base[0])
	}
	scheme, body, ok := splitPatternScheme(pattern)
	if ok {
		b.parts[patScheme] = &scheme
	}
	body, fragment, hasFragment := patternCut(body, '#', false)
	if hasFragment {
		b.parts[patFragment] = &fragment
	}
	body, query, hasQuery := patternCut(body, '?', true)
	if hasQuery {
		b.parts[patQuery] = &query
	}
	if strings.HasPrefix(body, "//") {
		authority, path, hasPath := patternCut(body[2:], '/', false)
		body = ""
		if hasPath {
			body = "/" + path
		}
		if info, host, hasInfo := patternCut(authority, '@', false); hasInfo {
			authority = host
			user, pass, hasPass := patternCut(info, ':', false)
			b.parts[patUser] = &user
			if hasPass {
				b.parts[patPass] = &pass
			}
		}
		host, port, hasPort := splitPatternHostPort(authority)
		b.parts[patHost] = &host
		if hasPort {
			b.parts[patPort] = &port
		}
	} else if ok {
		b.parts[patHost] = StrPtr("")
	}
	if body != "" {
		b.parts[patPath] = &body
	}
	return b, nil
}

type patternCompiler struct {
	text, delimiter       string
	pos, depth, anonymous int
	names                 []string
	regexpGroup           bool
	seen                  map[string]bool
}

func compileURLPart(raw string, component int, mode PatternMatchMode, explicit bool) (patternPart, error) {
	if len(raw) > 16384 || hasControl(raw) {
		return patternPart{}, failure("compile URL pattern", ErrSyntax)
	}
	part := patternPart{source: raw}
	delimiter := ""
	if component == patHost {
		delimiter = "."
	}
	if component == patPath {
		delimiter = "/"
	}
	var expression string
	var err error
	switch {
	case raw == "*" && !explicit:
		expression = "(.*)"
		part.names = []string{"0"}
		part.groups = []int{1}
	case component == patHost && strings.HasPrefix(raw, "[") && IsIPHost(raw):
		expression = regexp.QuoteMeta(asciiLower(raw))
	case component == patHost && !strings.ContainsAny(raw, ":()*?{}\\"):
		host := ParseHostRecord(&raw)
		if host == nil {
			return patternPart{}, failure("compile URL pattern host", ErrSyntax)
		}
		expression = regexp.QuoteMeta(value(host.ToASCII()))
	default:
		c := patternCompiler{text: raw, delimiter: delimiter, seen: map[string]bool{}}
		expression, err = c.sequence(false)
		part.regexpGroup = c.regexpGroup
		part.names = c.names
		part.variables = len(c.names) > 0
	}
	if err != nil {
		return patternPart{}, err
	}
	if mode == CaseInsensitive {
		expression = "(?i:" + expression + ")"
	}
	part.re, err = regexp.Compile("^(?:" + expression + ")$")
	if err != nil {
		return patternPart{}, failure("compile URL pattern regex", ErrSyntax)
	}
	if part.variables {
		for i := range part.names {
			group := part.re.SubexpIndex("Group" + strconv.Itoa(i))
			part.groups = append(part.groups, group)
		}
	}
	return part, nil
}

func (c *patternCompiler) regex() (string, error) {
	c.regexpGroup = true
	start := c.pos + 1
	depth := 1
	class := false
	for c.pos = start; c.pos < len(c.text); c.pos++ {
		ch := c.text[c.pos]
		switch ch {
		case '\\':
			c.pos++
		case '[':
			class = true
		case ']':
			class = false
		case '(':
			if !class {
				if !strings.HasPrefix(c.text[c.pos:], "(?:") {
					return "", failure("compile URL pattern group", ErrSyntax)
				}
				depth++
			}
		case ')':
			if class {
				continue
			}
			depth--
			if depth == 0 {
				re := c.text[start:c.pos]
				c.pos++
				if re == "" {
					return "", failure("compile URL pattern group", ErrSyntax)
				}
				return re, nil
			}
		}
	}
	return "", failure("compile URL pattern group", ErrSyntax)
}

func (c *patternCompiler) modifier() string {
	if c.pos < len(c.text) && strings.IndexByte("?+*", c.text[c.pos]) >= 0 {
		m := c.text[c.pos : c.pos+1]
		c.pos++
		return m
	}
	return ""
}

func (c *patternCompiler) capture() (name, expr, modifier string, err error) {
	ch := c.text[c.pos]
	if ch == ':' {
		start := c.pos + 1
		c.pos = start
		for c.pos < len(c.text) && patternIdentifier(c.text[c.pos]) {
			c.pos++
		}
		if c.pos == start {
			return "", "", "", failure("compile URL pattern parameter", ErrSyntax)
		}
		name = c.text[start:c.pos]
	} else {
		name = strconv.Itoa(c.anonymous)
		c.anonymous++
	}
	switch {
	case ch == '*':
		expr = ".*"
		c.pos++
	case c.pos < len(c.text) && c.text[c.pos] == '(':
		expr, err = c.regex()
		if err != nil {
			return "", "", "", err
		}
	default:
		expr = ".+?"
		if c.delimiter != "" {
			expr = "[^" + regexp.QuoteMeta(c.delimiter) + "]+?"
		}
	}
	if c.seen[name] {
		return "", "", "", failure("compile duplicate URL pattern parameter", ErrSyntax)
	}
	c.seen[name] = true
	return name, expr, c.modifier(), nil
}

func (c *patternCompiler) sequence(brace bool) (string, error) {
	if c.depth > 64 {
		return "", failure("compile URL pattern", ErrLimitExceeded)
	}
	var result strings.Builder
	var literal strings.Builder
	flush := func() {
		result.WriteString(regexp.QuoteMeta(literal.String()))
		literal.Reset()
	}
	for c.pos < len(c.text) {
		ch := c.text[c.pos]
		switch ch {
		case '\\':
			c.pos++
			if c.pos >= len(c.text) {
				return "", failure("compile URL pattern escape", ErrSyntax)
			}
			literal.WriteByte(c.text[c.pos])
			c.pos++
		case '{':
			flush()
			c.pos++
			c.depth++
			part, err := c.sequence(true)
			c.depth--
			if err != nil {
				return "", err
			}
			result.WriteString("(?:" + part + ")" + c.modifier())
		case '}':
			if !brace {
				return "", failure("compile URL pattern brace", ErrSyntax)
			}
			c.pos++
			flush()
			return result.String(), nil
		case ':', '(', '*':
			if ch == ':' && (c.pos+1 == len(c.text) || !patternIdentifier(c.text[c.pos+1])) {
				literal.WriteByte(ch)
				c.pos++
				continue
			}
			name, expr, modifier, err := c.capture()
			if err != nil {
				return "", err
			}
			prefix := ""
			if !brace && c.delimiter != "" && strings.HasSuffix(literal.String(), c.delimiter) {
				prefix = regexp.QuoteMeta(c.delimiter)
				s := strings.TrimSuffix(literal.String(), c.delimiter)
				literal.Reset()
				literal.WriteString(s)
			}
			flush()
			number := strconv.Itoa(len(c.names))
			c.names = append(c.names, name)
			if modifier == "+" || modifier == "*" {
				expr = "(?:" + expr + ")(?:" + prefix + "(?:" + expr + "))*"
			}
			group := prefix + "(?P<Group" + number + ">" + expr + ")"
			if modifier == "?" || modifier == "*" {
				group = "(?:" + group + ")?"
			}
			result.WriteString(group)
		default:
			literal.WriteByte(ch)
			c.pos++
		}
	}
	if brace {
		return "", failure("compile URL pattern brace", ErrSyntax)
	}
	flush()
	return result.String(), nil
}

func quotePatternLiteral(s string) string {
	return strings.NewReplacer("\\", "\\\\", ":", "\\:", "(", "\\(", ")", "\\)", "{", "\\{", "}", "\\}", "*", "\\*", "+", "\\+", "?", "\\?").Replace(s)
}

func (b URLPatternBuilder) build(mode PatternMatchMode, kind PatternType) (URLPattern, error) {
	if b.base != nil {
		base, err := Parse(*b.base)
		if err != nil || !base.IsAbsolute() {
			return URLPattern{}, failure("build base URL pattern", ErrSyntax)
		}
		if b.parts[patScheme] == nil {
			b.parts[patScheme] = base.Scheme()
			if b.parts[patHost] == nil {
				b.parts[patHost] = mapString(base.Host(), quotePatternLiteral)
				port := ""
				if base.c.Port != nil {
					port = strconv.Itoa(*base.c.Port)
				}
				if b.parts[patPort] == nil {
					b.parts[patPort] = &port
				}
			}
			if b.parts[patPath] == nil {
				if base.Path() != "" {
					b.parts[patPath] = StrPtr(quotePatternLiteral(base.Path()))
				}
			} else if !strings.HasPrefix(*b.parts[patPath], "/") {
				path := base.Path()
				if j := strings.LastIndexByte(path, '/'); j >= 0 {
					b.parts[patPath] = StrPtr(quotePatternLiteral(path[:j+1]) + *b.parts[patPath])
				}
			}
		}
	}
	hasScheme := b.parts[patScheme] != nil
	if kind == PatternAbsolute && !hasScheme || kind == PatternRelative && hasScheme {
		return URLPattern{}, failure("build URL pattern type", ErrSyntax)
	}
	if b.parts[patPort] == nil && b.parts[patHost] != nil {
		b.parts[patPort] = StrPtr("")
	}
	if port := UriScheme(value(b.parts[patScheme])).DefaultPort(); port != nil && value(b.parts[patPort]) == strconv.Itoa(*port) {
		b.parts[patPort] = StrPtr("")
	}
	p := URLPattern{kind: PatternRelative}
	if hasScheme && *b.parts[patScheme] != "*" {
		p.kind = PatternAbsolute
	}
	for i, raw := range b.parts {
		source := "*"
		if raw != nil {
			source = *raw
		}
		if i == patScheme {
			source = asciiLower(source)
		}
		part, err := compileURLPart(source, i, mode, raw != nil)
		if err != nil {
			return URLPattern{}, err
		}
		p.parts[i] = part
	}
	return p, nil
}

// Build compiles component patterns as linear-time Go regular expressions. PHP equivalent: League\Uri\UrlPatternBuilder::build.
func (b *URLPatternBuilder) Build(modes ...PatternMatchMode) (URLPattern, error) {
	mode := CaseSensitive
	if len(modes) > 0 {
		mode = modes[0]
	}
	return b.build(mode, 0)
}

// Guard validates the builder. PHP equivalent: League\Uri\UrlPatternBuilder::guard.
func (b *URLPatternBuilder) Guard(kinds ...PatternType) error {
	var kind PatternType
	if len(kinds) > 0 {
		kind = kinds[0]
	}
	_, err := b.build(CaseSensitive, kind)
	return err
}

// Validate checks whether the builder can compile. PHP equivalent: League\Uri\UrlPatternBuilder::validate.
func (b *URLPatternBuilder) Validate(kinds ...PatternType) bool { return b.Guard(kinds...) == nil }

// BaseURL sets the absolute base URL. PHP equivalent: League\Uri\UrlPatternBuilder::baseUrl.
func (b *URLPatternBuilder) BaseURL(base *string) *URLPatternBuilder {
	b.base = clonePtr(base)
	return b
}

// Reset clears the builder. PHP equivalent: League\Uri\UrlPatternBuilder::reset.
func (b *URLPatternBuilder) Reset() *URLPatternBuilder { *b = URLPatternBuilder{}; return b }

// When applies one of two callbacks. PHP equivalent: League\Uri\UrlPatternBuilder::when.
func (b *URLPatternBuilder) When(condition bool, onTrue, onFalse func(*URLPatternBuilder)) *URLPatternBuilder {
	if condition {
		return b.Transform(onTrue)
	}
	return b.Transform(onFalse)
}

// Transform applies a builder callback. PHP equivalent: League\Uri\UrlPatternBuilder::transform.
func (b *URLPatternBuilder) Transform(fn func(*URLPatternBuilder)) *URLPatternBuilder {
	if fn != nil {
		fn(b)
	}
	return b
}

// Scheme sets a component pattern. PHP equivalent: League\Uri\UrlPatternBuilder::scheme.
func (b *URLPatternBuilder) Scheme(pattern string) *URLPatternBuilder {
	b.parts[patScheme] = &pattern
	return b
}

// Username sets a component pattern. PHP equivalent: League\Uri\UrlPatternBuilder::username.
func (b *URLPatternBuilder) Username(pattern string) *URLPatternBuilder {
	b.parts[patUser] = &pattern
	return b
}

// Password sets a component pattern. PHP equivalent: League\Uri\UrlPatternBuilder::password.
func (b *URLPatternBuilder) Password(pattern string) *URLPatternBuilder {
	b.parts[patPass] = &pattern
	return b
}

// Host sets a component pattern. PHP equivalent: League\Uri\UrlPatternBuilder::host.
func (b *URLPatternBuilder) Host(pattern string) *URLPatternBuilder {
	b.parts[patHost] = &pattern
	return b
}

// Port sets a component pattern. PHP equivalent: League\Uri\UrlPatternBuilder::port.
func (b *URLPatternBuilder) Port(pattern string) *URLPatternBuilder {
	b.parts[patPort] = &pattern
	return b
}

// Path sets a component pattern. PHP equivalent: League\Uri\UrlPatternBuilder::path.
func (b *URLPatternBuilder) Path(pattern string) *URLPatternBuilder {
	b.parts[patPath] = &pattern
	return b
}

// Query sets a component pattern. PHP equivalent: League\Uri\UrlPatternBuilder::query.
func (b *URLPatternBuilder) Query(pattern string) *URLPatternBuilder {
	b.parts[patQuery] = &pattern
	return b
}

// Fragment sets a component pattern. PHP equivalent: League\Uri\UrlPatternBuilder::fragment.
func (b *URLPatternBuilder) Fragment(pattern string) *URLPatternBuilder {
	b.parts[patFragment] = &pattern
	return b
}
