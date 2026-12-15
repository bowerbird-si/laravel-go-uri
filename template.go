// Ported from league/uri 7.10.1 (MIT).
package uri

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// TemplateValue is a scalar, list, or ordered association. PHP equivalent: League\Uri\UriTemplate\VariableBag's value.
type TemplateValue struct {
	scalar *string
	list   []string
	assoc  []QueryPair
}

// StringValue creates a scalar template value. PHP equivalent: a string in League\Uri\UriTemplate\VariableBag.
func StringValue(s string) TemplateValue { return TemplateValue{scalar: &s} }

// ListValue creates a list template value. PHP equivalent: a list in League\Uri\UriTemplate\VariableBag.
func ListValue(items ...string) TemplateValue {
	return TemplateValue{list: append([]string{}, items...)}
}

// AssocValue creates an ordered associative template value. PHP equivalent: an associative array in League\Uri\UriTemplate\VariableBag.
func AssocValue(items ...QueryPair) TemplateValue {
	v := TemplateValue{assoc: make([]QueryPair, len(items))}
	for i, p := range items {
		v.assoc[i] = QueryPair{p.Key, clonePtr(p.Value)}
	}
	return v
}

// Scalar returns the scalar representation when present. PHP equivalent: League\Uri\UriTemplate\ExtractedValue::fromString.
func (v TemplateValue) Scalar() *string { return clonePtr(v.scalar) }

// List returns the list representation when present. PHP equivalent: League\Uri\UriTemplate\ExtractedValue::fromArray.
func (v TemplateValue) List() []string { return slices.Clone(v.list) }

// Association returns the associative representation when present. PHP equivalent: League\Uri\UriTemplate\ExtractedValue::fromArray.
func (v TemplateValue) Association() []QueryPair {
	if v.assoc == nil {
		return nil
	}
	return AssocValue(v.assoc...).assoc
}

// Variables maps RFC 6570 variable names to values. PHP equivalent: League\Uri\UriTemplate\VariableBag.
type Variables map[string]TemplateValue

// Template holds a parsed RFC 6570 URI template. PHP equivalent: League\Uri\UriTemplate.
type Template struct {
	raw      string
	tokens   []templateToken
	names    []string
	defaults Variables
}

type templateToken struct {
	literal    string
	expression *templateExpression
}

type templateExpression struct {
	op   templateOperator
	vars []templateVar
}

type templateVar struct {
	name    string
	explode bool
	prefix  int
}

type templateOperator struct {
	first, sep                        string
	named, equalsEmpty, allowReserved bool
}

var templateOperators = map[byte]templateOperator{
	0:   {"", ",", false, false, false},
	'+': {"", ",", false, false, true},
	'#': {"#", ",", false, false, true},
	'.': {".", ".", false, false, false},
	'/': {"/", "/", false, false, false},
	';': {";", ";", true, false, false},
	'?': {"?", "&", true, true, false},
	'&': {"&", "&", true, true, false},
}

var templateName = regexp.MustCompile(`^(?:[A-Za-z0-9_]|%[0-9A-Fa-f]{2})+(?:\.(?:[A-Za-z0-9_]|%[0-9A-Fa-f]{2})+)*$`)

const (
	templateStepLimit    = 100_000
	maxExtractInputBytes = 100_000
	maxExtractByteWork   = 1 << 20
)

// ParseTemplate parses an RFC 6570 template. PHP equivalent: League\Uri\UriTemplate::__construct.
//
// ParseTemplate("/books{/id}") accepts an optional path segment.
func ParseTemplate(raw string, defaults ...Variables) (Template, error) {
	err := failure("parse URI template", ErrSyntax)
	if !utf8.ValidString(raw) || hasControl(raw) {
		return Template{}, err
	}
	t := Template{raw: raw}
	seen := map[string]bool{}
	for raw != "" {
		literal, rest, found := strings.Cut(raw, "{")
		if strings.ContainsRune(literal, '}') {
			return Template{}, err
		}
		literal = encode(literal, reserved, true)
		if literal != "" {
			t.tokens = append(t.tokens, templateToken{literal: literal})
		}
		if !found {
			break
		}
		expr, tail, ok := strings.Cut(rest, "}")
		if !ok || expr == "" {
			return Template{}, err
		}
		e := templateExpression{op: templateOperators[0]}
		if op, ok := templateOperators[expr[0]]; ok && expr[0] != 0 {
			e.op = op
			expr = expr[1:]
		}
		for spec := range strings.SplitSeq(expr, ",") {
			v := templateVar{name: spec}
			if strings.HasSuffix(spec, "*") {
				v.name, v.explode = strings.TrimSuffix(spec, "*"), true
			} else if name, limit, ok := strings.Cut(spec, ":"); ok {
				n, e := strconv.Atoi(limit)
				if e != nil || limit == "" || limit[0] == '0' || len(limit) > 4 || strconv.Itoa(n) != limit || n < 1 {
					return Template{}, err
				}
				v.name, v.prefix = name, n
			}
			if !templateName.MatchString(v.name) {
				return Template{}, err
			}
			e.vars = append(e.vars, v)
			if !seen[v.name] {
				t.names = append(t.names, v.name)
				seen[v.name] = true
			}
		}
		t.tokens = append(t.tokens, templateToken{expression: &e})
		raw = tail
	}
	if len(defaults) > 0 {
		t = t.WithDefaultVariables(defaults[0])
	}
	return t, nil
}

// String returns the URI template. PHP equivalent: League\Uri\UriTemplate::__toString.
func (t Template) String() string { return t.raw }

// VariableNames lists variables in template order. PHP equivalent: League\Uri\UriTemplate::getVariableNames.
func (t Template) VariableNames() []string { return slices.Clone(t.names) }

// HasVariable reports whether the template has any variable, or a particular name when supplied. PHP equivalent: League\Uri\UriTemplate::hasVariable.
func (t Template) HasVariable(name ...string) bool {
	if len(name) > 0 {
		return slices.Contains(t.names, name[0])
	}
	return len(t.names) > 0
}

// DefaultVariables returns a copy of the default variable map. PHP equivalent: League\Uri\UriTemplate::getDefaultVariables.
func (t Template) DefaultVariables() Variables {
	v := make(Variables, len(t.defaults))
	for k, x := range t.defaults {
		v[k] = x
	}
	return v
}

// WithDefaultVariables replaces the default variables. PHP equivalent: League\Uri\UriTemplate::withDefaultVariables.
func (t Template) WithDefaultVariables(v Variables) Template {
	t.defaults = make(Variables, len(v))
	for _, name := range t.names {
		if x, ok := v[name]; ok {
			t.defaults[name] = x
		}
	}
	return t
}

func (op templateOperator) encode(s string) string {
	if op.allowReserved {
		return encode(s, reserved, true)
	}
	return encode(s, "", false)
}

func (op templateOperator) namedValue(key, v string) string {
	if v == "" && !op.equalsEmpty {
		return key
	}
	return key + "=" + v
}

func truncateValue(s string, n int) string {
	if n <= 0 {
		return s
	}
	for i := range s {
		if n == 0 {
			return s[:i]
		}
		n--
	}
	return s
}

func (e templateExpression) expandValue(v templateVar, x TemplateValue) ([]string, error) {
	op := e.op
	wrap := func(s string) string {
		if op.named {
			return op.namedValue(v.name, s)
		}
		return s
	}
	if x.scalar != nil {
		if !op.named && *x.scalar == "" {
			return nil, nil
		}
		return []string{wrap(op.encode(truncateValue(*x.scalar, v.prefix)))}, nil
	}
	if len(x.list)+len(x.assoc) == 0 {
		return nil, nil
	}
	if v.prefix > 0 {
		return nil, failure("expand composite prefix", ErrTemplateExpansion)
	}
	var parts []string
	for _, s := range x.list {
		encoded := op.encode(s)
		if v.explode {
			encoded = wrap(encoded)
		}
		parts = append(parts, encoded)
	}
	for _, s := range x.assoc {
		if s.Value == nil {
			continue
		}
		key, val := op.encode(s.Key), op.encode(*s.Value)
		if v.explode {
			if op.named {
				parts = append(parts, op.namedValue(key, val))
			} else {
				parts = append(parts, key+"="+val)
			}
		} else {
			parts = append(parts, key, val)
		}
	}
	if len(parts) == 0 || v.explode {
		return parts, nil
	}
	return []string{wrap(strings.Join(parts, ","))}, nil
}

func (t Template) expand(vars Variables, strict bool) (string, error) {
	var b strings.Builder
	for _, token := range t.tokens {
		if token.expression == nil {
			b.WriteString(token.literal)
			continue
		}
		e := token.expression
		var results []string
		for _, v := range e.vars {
			x, ok := vars[v.name]
			if !ok {
				x, ok = t.defaults[v.name]
			}
			if !ok || x.scalar == nil && x.list == nil && x.assoc == nil {
				if strict {
					return "", failure("expand missing URI template variable", ErrTemplateExpansion)
				}
				continue
			}
			parts, err := e.expandValue(v, x)
			if err != nil {
				return "", err
			}
			results = append(results, parts...)
		}
		if len(results) > 0 {
			b.WriteString(e.op.first)
			b.WriteString(strings.Join(results, e.op.sep))
		}
	}
	return b.String(), nil
}

// ExpandString expands defined variables to a string. PHP equivalent: League\Uri\UriTemplate\Template::expand.
func (t Template) ExpandString(vars Variables) (string, error) { return t.expand(vars, false) }

// ExpandStringOrFail requires every variable to be defined. PHP equivalent: League\Uri\UriTemplate\Template::expandOrFail.
func (t Template) ExpandStringOrFail(vars Variables) (string, error) { return t.expand(vars, true) }

// Expand expands and parses a URI. PHP equivalent: League\Uri\UriTemplate::expand.
func (t Template) Expand(vars Variables) (URI, error) {
	s, err := t.ExpandString(vars)
	if err != nil {
		return URI{}, err
	}
	return Parse(s)
}

// ExpandWithBase expands and resolves a URI. PHP equivalent: League\Uri\UriTemplate::expand with a base URI.
func (t Template) ExpandWithBase(vars Variables, base string) (URI, error) {
	s, err := t.ExpandString(vars)
	if err != nil {
		return URI{}, err
	}
	return ParseWithBase(s, base)
}

// ExpandOrFail expands and parses a URI, requiring all variables. PHP equivalent: League\Uri\UriTemplate::expandOrFail.
func (t Template) ExpandOrFail(vars Variables) (URI, error) {
	s, err := t.ExpandStringOrFail(vars)
	if err != nil {
		return URI{}, err
	}
	return Parse(s)
}

// ExpandOrFailWithBase expands all variables and resolves the URI. PHP equivalent: League\Uri\UriTemplate::expandOrFail with a base URI.
func (t Template) ExpandOrFailWithBase(vars Variables, base string) (URI, error) {
	s, err := t.ExpandStringOrFail(vars)
	if err != nil {
		return URI{}, err
	}
	return ParseWithBase(s, base)
}

// FromTemplate parses and expands a URI template. PHP equivalent: League\Uri\Uri::fromTemplate.
func FromTemplate(template string, vars Variables) (URI, error) {
	t, err := ParseTemplate(template)
	if err != nil {
		return URI{}, err
	}
	return t.Expand(vars)
}

// ExtractedValue holds a captured template value. PHP equivalent: League\Uri\UriTemplate\ExtractedValue.
type ExtractedValue struct {
	TemplateValue
	// PrefixLength is zero for a full capture. PHP equivalent: League\Uri\UriTemplate\ExtractedValue's maximum length.
	PrefixLength int
}

// ExtractionErrorReason classifies an extraction mismatch. PHP equivalent: League\Uri\UriTemplate\ExtractionErrorReason.
type ExtractionErrorReason string

const (
	// LiteralMismatch identifies a template mismatch. PHP equivalent: League\Uri\UriTemplate\ExtractionErrorReason::LiteralMismatch.
	LiteralMismatch ExtractionErrorReason = "literal mismatch"
	// UndeterminedDelimiter identifies an ambiguous adjacent expression. PHP equivalent: League\Uri\UriTemplate\ExtractionErrorReason::UndeterminedDelimiter.
	UndeterminedDelimiter ExtractionErrorReason = "undetermined delimiter"
	// MissingVariables identifies absent required captures. PHP equivalent: League\Uri\UriTemplate\ExtractionErrorReason::MissingVariables.
	MissingVariables ExtractionErrorReason = "missing variables"
)

// ExtractionResult contains the captures and their match state. PHP equivalent: League\Uri\UriTemplate\ExtractionResult.
type ExtractionResult struct {
	captures map[string]ExtractedValue
	names    []string
	reason   ExtractionErrorReason
}

// IsSuccessful reports whether the template matched. PHP equivalent: League\Uri\UriTemplate\ExtractionResult::isSuccessful.
func (r ExtractionResult) IsSuccessful() bool { return r.captures != nil && r.reason == "" }

// Variables returns a map suitable for expansion. PHP equivalent: League\Uri\UriTemplate\ExtractionResult::variables.
func (r ExtractionResult) Variables() Variables {
	v := make(Variables, len(r.captures))
	if r.IsSuccessful() {
		for _, name := range r.names {
			v[name] = TemplateValue{}
		}
	}
	for k, x := range r.captures {
		v[k] = x.TemplateValue
	}
	return v
}

// Fetch returns a captured variable. PHP equivalent: League\Uri\UriTemplate\ExtractionResult::fetch.
func (r ExtractionResult) Fetch(name string) *ExtractedValue {
	v, ok := r.captures[name]
	if !ok {
		return nil
	}
	return &v
}

// HasValue reports whether a variable was captured. PHP equivalent: League\Uri\UriTemplate\ExtractionResult::hasValue.
func (r ExtractionResult) HasValue() bool { return len(r.captures) > 0 }

// Count returns the number of captured variables. PHP equivalent: League\Uri\UriTemplate\ExtractionResult::count.
func (r ExtractionResult) Count() int { return len(r.captures) }

// String returns a captured scalar or an optional default. PHP equivalent: League\Uri\UriTemplate\ExtractionResult::string.
func (r ExtractionResult) String(name string, fallback ...string) *string {
	if capture, ok := r.captures[name]; ok && capture.scalar != nil {
		return capture.Scalar()
	}
	if len(fallback) > 0 {
		return StrPtr(fallback[0])
	}
	return nil
}

// Integer returns a captured integer or an optional default. PHP equivalent: League\Uri\UriTemplate\ExtractionResult::integer.
func (r ExtractionResult) Integer(name string, fallback ...int) *int {
	return scalarCapture(r.String(name), captureInteger, fallback)
}

// Host returns a captured valid host or an optional default. PHP equivalent: League\Uri\UriTemplate\ExtractionResult::host.
func (r ExtractionResult) Host(name string, fallback ...string) *string {
	return scalarCapture(r.String(name), captureHost, fallback)
}

// Strings returns the captured strings in order. PHP equivalent: ExtractionResult::strings.
//
// r.Strings("tags") returns all captures of an exploded tags variable.
func (r ExtractionResult) Strings(name string, fallback ...string) []string {
	return listCapture(r.captureValues(name), func(s string) (string, bool) { return s, true }, fallback)
}

// Float returns a captured float or the optional default.
// PHP equivalent: ExtractionResult::float. For example, r.Float("price", 0).
func (r ExtractionResult) Float(name string, fallback ...float64) *float64 {
	return scalarCapture(r.String(name), captureFloat, fallback)
}

// Boolean returns a captured boolean or the optional default.
// PHP equivalent: ExtractionResult::boolean. For example, r.Boolean("active", false).
func (r ExtractionResult) Boolean(name string, fallback ...bool) *bool {
	return scalarCapture(r.String(name), captureBoolean, fallback)
}

// Integers returns the captured integers, using the optional default for each failed conversion.
// PHP equivalent: ExtractionResult::integers. For example, r.Integers("ids", 0).
func (r ExtractionResult) Integers(name string, fallback ...int) []int {
	return listCapture(r.captureValues(name), captureInteger, fallback)
}

// Floats returns the captured floats, using the optional default for each failed conversion.
// PHP equivalent: ExtractionResult::floats. For example, r.Floats("prices", 0).
func (r ExtractionResult) Floats(name string, fallback ...float64) []float64 {
	return listCapture(r.captureValues(name), captureFloat, fallback)
}

// Booleans returns the captured booleans, using the optional default for each failed conversion.
// PHP equivalent: ExtractionResult::booleans. For example, r.Booleans("flags", false).
func (r ExtractionResult) Booleans(name string, fallback ...bool) []bool {
	return listCapture(r.captureValues(name), captureBoolean, fallback)
}

// Hosts returns the captured hosts as Unicode, using the optional default for invalid hosts.
// PHP equivalent: ExtractionResult::hosts. For example, r.Hosts("hosts", "example.com").
func (r ExtractionResult) Hosts(name string, fallback ...string) []string {
	return listCapture(r.captureValues(name), captureHost, fallback)
}

func (r ExtractionResult) captureValues(name string) []*string {
	capture := r.captures[name]
	switch {
	case capture.scalar != nil:
		return []*string{capture.scalar}
	case capture.list != nil:
		values := make([]*string, len(capture.list))
		for i := range capture.list {
			values[i] = &capture.list[i]
		}
		return values
	default:
		values := make([]*string, len(capture.assoc))
		for i, pair := range capture.assoc {
			values[i] = pair.Value
		}
		return values
	}
}

func captureHost(s string) (string, bool) {
	r := ParseHostRecord(&s)
	if r == nil {
		return "", false
	}
	return value(r.ToUnicode()), true
}

func captureInteger(s string) (int, bool) {
	s = trimCaptureSpace(s)
	digits := strings.TrimPrefix(strings.TrimPrefix(s, "+"), "-")
	if len(digits) > 1 && digits[0] == '0' {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	return n, err == nil
}

func captureFloat(s string) (float64, bool) {
	if strings.ContainsAny(s, "xX_") {
		return 0, false
	}
	n, err := strconv.ParseFloat(trimCaptureSpace(s), 64)
	return n, err == nil && !math.IsNaN(n) && !math.IsInf(n, 0)
}

func trimCaptureSpace(s string) string { return strings.Trim(s, " \t\n\r\v\f") }

func scalarCapture[T any](s *string, convert func(string) (T, bool), fallback []T) *T {
	if s != nil {
		if v, ok := convert(*s); ok {
			return &v
		}
	}
	if len(fallback) > 0 {
		return &fallback[0]
	}
	return nil
}

func listCapture[T any](values []*string, convert func(string) (T, bool), fallback []T) []T {
	out := make([]T, 0, len(values))
	for _, item := range values {
		v := scalarCapture(item, convert, fallback)
		if v == nil {
			return []T{}
		}
		out = append(out, *v)
	}
	return out
}

// Names returns all template variables in order. PHP equivalent: League\Uri\UriTemplate\ExtractionResult::names.
func (r ExtractionResult) Names() []string { return slices.Clone(r.names) }

// MissingNames lists uncaptured names. PHP equivalent: League\Uri\UriTemplate\ExtractionResult::missingNames.
func (r ExtractionResult) MissingNames() []string {
	if r.captures == nil {
		return nil
	}
	var out []string
	for _, name := range r.names {
		if _, ok := r.captures[name]; !ok {
			out = append(out, name)
		}
	}
	return out
}

// Reasons reports why an extraction failed. PHP equivalent: League\Uri\UriTemplate\ExtractionResult::reasons.
func (r ExtractionResult) Reasons() []ExtractionErrorReason {
	if r.reason == "" {
		return nil
	}
	return []ExtractionErrorReason{r.reason}
}

type templateSearch struct {
	remaining int
	byteWork  int
	captures  map[string]ExtractedValue
}

func (s *templateSearch) charge(n int) bool {
	if n > s.remaining {
		s.remaining = -1
		return false
	}
	s.remaining -= n
	return true
}

func (s *templateSearch) chargeBytes(n int) bool {
	if n > s.byteWork {
		s.remaining = -1
		return false
	}
	s.byteWork -= n
	return true
}

func (s *templateSearch) hasPrefix(input, prefix string) bool {
	return len(input) >= len(prefix) && s.chargeBytes(len(prefix)) && strings.HasPrefix(input, prefix)
}

func (t Template) search(s *templateSearch, index int, input string) bool {
	if !s.charge(1) {
		return false
	}
	if index == len(t.tokens) {
		return input == ""
	}
	token := t.tokens[index]
	if token.expression == nil {
		return s.hasPrefix(input, token.literal) && t.search(s, index+1, input[len(token.literal):])
	}
	e := token.expression
	limit := len(input)
	if !e.op.allowReserved {
		start := 0
		if e.op.first != "" && strings.HasPrefix(input, e.op.first) {
			start = 1
		}
		if !s.chargeBytes(len(input) - start) {
			return false
		}
		if i := strings.IndexAny(input[start:], "?#"); i >= 0 {
			limit = start + i
		}
	}
	start := 1
	if index == len(t.tokens)-1 {
		start = limit
	}
	greedy := e.vars[len(e.vars)-1].explode
	for candidate := start; candidate <= limit; candidate++ {
		end := candidate
		if greedy {
			end = limit - (candidate - start)
		}
		if !s.charge(1) {
			return false
		}
		if index+1 < len(t.tokens) {
			next := t.tokens[index+1]
			if next.expression == nil && !s.hasPrefix(input[end:], next.literal) {
				continue
			}
		}
		if end == 0 || !strings.HasPrefix(input, e.op.first) || end < len(e.op.first) {
			continue
		}
		body := input[len(e.op.first):end]
		if !s.charge(len(body) + len(e.vars)) {
			return false
		}
		values, ok := e.capture(body)
		if !ok {
			continue
		}
		before := make(map[string]*ExtractedValue, len(values))
		for key, candidate := range values {
			if old, exists := s.captures[key]; exists {
				before[key] = &old
				candidate, ok = reconcileTemplateValue(old, candidate)
				if !ok {
					break
				}
			} else {
				before[key] = nil
			}
			s.captures[key] = candidate
		}
		if ok && t.search(s, index+1, input[end:]) {
			return true
		}
		for key, old := range before {
			if old == nil {
				delete(s.captures, key)
			} else {
				s.captures[key] = *old
			}
		}
	}
	return s.remaining >= 0 && t.search(s, index+1, input)
}

func reconcileTemplateValue(a, b ExtractedValue) (ExtractedValue, bool) {
	if a.scalar != nil && b.scalar != nil {
		if a.PrefixLength > 0 && truncateValue(*b.scalar, a.PrefixLength) == *a.scalar {
			return b, true
		}
		if b.PrefixLength > 0 && truncateValue(*a.scalar, b.PrefixLength) == *b.scalar {
			return a, true
		}
		return a, *a.scalar == *b.scalar
	}
	if a.scalar != nil && len(b.list) == 1 {
		return a, *a.scalar == b.list[0]
	}
	if b.scalar != nil && len(a.list) == 1 {
		return b, *b.scalar == a.list[0]
	}
	if (a.scalar == nil) != (b.scalar == nil) || (a.list == nil) != (b.list == nil) || (a.assoc == nil) != (b.assoc == nil) {
		return ExtractedValue{}, false
	}
	return a, slices.Equal(a.list, b.list) && slices.EqualFunc(a.assoc, b.assoc, func(a, b QueryPair) bool { return a.Key == b.Key && equalPtr(a.Value, b.Value) })
}

func (e templateExpression) capture(body string) (map[string]ExtractedValue, bool) {
	out := make(map[string]ExtractedValue)
	split := strings.Split(body, e.op.sep)
	if e.op.named {
		return e.captureNamed(split)
	}
	for i, v := range e.vars {
		if len(split) == 0 {
			break
		}
		count := 1
		if v.explode {
			count = max(1, len(split)-(len(e.vars)-i-1))
		} else if i == len(e.vars)-1 {
			count = len(split)
		}
		parts := split[:count]
		if !v.explode && e.op.sep != "," {
			if count > 1 {
				return nil, false
			}
			parts = strings.Split(parts[0], ",")
		}
		x, ok := captureTemplateValue(v, parts, e.op)
		if !ok {
			return nil, false
		}
		if old, exists := out[v.name]; exists {
			x, ok = reconcileTemplateValue(old, x)
			if !ok {
				return nil, false
			}
		}
		out[v.name] = x
		split = split[count:]
	}
	return out, len(split) == 0
}

func (e templateExpression) captureNamed(parts []string) (map[string]ExtractedValue, bool) {
	out := make(map[string]ExtractedValue)
	groups := make(map[string][]string)
	known := make(map[string]templateVar, len(e.vars))
	var assocName string
	exploded := 0
	for _, v := range e.vars {
		known[v.name] = v
		if v.explode {
			assocName = v.name
			exploded++
		}
	}
	assoc := make([]QueryPair, 0)
	assocKeys := map[string]bool{}
	for _, part := range parts {
		if strings.Contains(part, "?") || part == "" {
			if part == "" {
				continue
			}
			return nil, false
		}
		k, v, _ := strings.Cut(part, "=")
		if _, ok := known[k]; ok {
			groups[k] = append(groups[k], v)
			continue
		}
		if exploded != 1 {
			return nil, false
		}
		key, err := decodeTemplate(k, false)
		val, e := decodeTemplate(v, false)
		if err != nil || e != nil || assocKeys[key] {
			return nil, false
		}
		assocKeys[key] = true
		assoc = append(assoc, QueryPair{key, &val})
	}
	for k, parts := range groups {
		v := known[k]
		if !v.explode && len(parts) > 1 {
			return nil, false
		}
		if len(parts) == 1 && !v.explode && v.prefix == 0 && strings.Contains(parts[0], ",") {
			parts = strings.Split(parts[0], ",")
			if e.op.first == ";" {
				x, ok := captureTemplatePairs(parts, false, true)
				if !ok {
					return nil, false
				}
				out[k] = x
				continue
			}
		}
		x, ok := captureTemplateValue(v, parts, e.op)
		if !ok {
			return nil, false
		}
		out[k] = x
	}
	if len(assoc) > 0 {
		if _, exists := out[assocName]; exists {
			return nil, false
		}
		out[assocName] = ExtractedValue{TemplateValue: AssocValue(assoc...)}
	}
	return out, true
}

func decodeTemplate(s string, allowReserved bool) (string, error) {
	if hasControl(s) || strings.ContainsAny(s, " \\") {
		return "", failure("decode template capture", ErrTemplateExtraction)
	}
	for i := 0; i < len(s); i++ {
		if s[i] != '%' {
			continue
		}
		c, ok := escapeAt(s, i)
		if !ok || control(c) {
			return "", failure("decode template capture", ErrTemplateExtraction)
		}
		i += 2
	}
	if allowReserved {
		return decode(s, func(c byte) bool { return c != ' ' && c != '/' }, false), nil
	}
	return DecodeAll(s)
}

func captureTemplatePairs(parts []string, allowReserved, pad bool) (ExtractedValue, bool) {
	var pairs []QueryPair
	seen := map[string]bool{}
	if len(parts)%2 != 0 && pad {
		parts = append(parts, "")
	}
	for i := 0; i < len(parts); {
		if i+1 == len(parts) {
			return ExtractedValue{}, false
		}
		key, value := parts[i], parts[i+1]
		i += 2
		if allowReserved && value == "" {
			if i == len(parts) || parts[i] != "" {
				return ExtractedValue{}, false
			}
			i++
			value = ","
		}
		k, err := decodeTemplate(key, allowReserved)
		v, otherErr := decodeTemplate(value, allowReserved)
		if err != nil || otherErr != nil || seen[k] {
			return ExtractedValue{}, false
		}
		seen[k] = true
		pairs = append(pairs, QueryPair{Key: k, Value: &v})
	}
	return ExtractedValue{TemplateValue: AssocValue(pairs...)}, true
}

func captureTemplateValue(v templateVar, parts []string, op templateOperator) (ExtractedValue, bool) {
	if len(parts) > 1 && !v.explode && op.allowReserved {
		return captureTemplatePairs(parts, true, false)
	}
	list := make([]string, 0, len(parts))
	assoc := make([]QueryPair, 0)
	seen := map[string]bool{}
	for _, s := range parts {
		if key, val, ok := strings.Cut(s, "="); v.explode && !op.named && ok {
			k, err := decodeTemplate(key, op.allowReserved)
			x, e := decodeTemplate(val, op.allowReserved)
			if err != nil || e != nil || seen[k] {
				return ExtractedValue{}, false
			}
			seen[k] = true
			assoc = append(assoc, QueryPair{k, &x})
			continue
		}
		if !op.allowReserved && (strings.ContainsAny(s, "?#") || op.first == "/" && strings.Contains(s, "/")) {
			return ExtractedValue{}, false
		}
		x, err := decodeTemplate(s, op.allowReserved)
		if err != nil {
			return ExtractedValue{}, false
		}
		list = append(list, x)
	}
	switch {
	case len(assoc) > 0:
		return ExtractedValue{TemplateValue: AssocValue(assoc...)}, len(list) == 0
	case v.explode || len(list) > 1:
		return ExtractedValue{TemplateValue: ListValue(list...)}, v.prefix == 0
	case len(list) == 1:
		return ExtractedValue{StringValue(list[0]), v.prefix}, v.prefix == 0 || utf8.RuneCountInString(list[0]) <= v.prefix
	default:
		return ExtractedValue{}, false
	}
}

// Extract matches the template with a bounded search. PHP equivalent: League\Uri\UriTemplate::extract.
func (t Template) Extract(input string) (ExtractionResult, error) {
	r := ExtractionResult{names: t.names}
	if len(t.tokens) > 512 || len(input) > maxExtractInputBytes {
		return r, failure("extract URI template", ErrLimitExceeded)
	}
	if hasControl(input) {
		return r, failure("extract URI template", ErrSyntax)
	}
	for i, token := range t.tokens {
		if i == 0 || token.expression == nil || t.tokens[i-1].expression == nil {
			continue
		}
		if token.expression.op.first == "" {
			r.reason = UndeterminedDelimiter
			return r, nil
		}
	}
	s := templateSearch{
		remaining: templateStepLimit,
		byteWork:  maxExtractByteWork,
		captures:  make(map[string]ExtractedValue),
	}
	if t.search(&s, 0, input) {
		r.captures = s.captures
		return r, nil
	}
	if s.remaining < 0 {
		return r, failure("extract URI template", ErrLimitExceeded)
	}
	r.reason = LiteralMismatch
	return r, nil
}

// ExtractOrFail requires an unambiguous match and all variables. PHP equivalent: League\Uri\UriTemplate::extractOrFail.
func (t Template) ExtractOrFail(input string) (ExtractionResult, error) {
	r, err := t.Extract(input)
	if err != nil {
		return r, err
	}
	if !r.IsSuccessful() {
		return r, failure("extract URI template", ErrTemplateExtraction)
	}
	if len(r.MissingNames()) > 0 {
		r.reason = MissingVariables
		return r, failure("extract missing URI template variable", ErrTemplateExtraction)
	}
	return r, nil
}

// Match reports whether extraction succeeds. PHP equivalent: League\Uri\UriTemplate::match.
func (t Template) Match(input string) bool {
	r, err := t.Extract(input)
	return err == nil && r.IsSuccessful()
}
