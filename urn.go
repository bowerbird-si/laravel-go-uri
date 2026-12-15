// Ported from league/uri 7.10.1 (MIT) and league/uri-interfaces 7.10.1 (MIT).
package uri

import (
	"encoding/json"
	"regexp"
	"strings"
)

// URN is an RFC 8141 Uniform Resource Name. PHP equivalent: League\Uri\Urn.
type URN struct {
	nid, nss string
	r, q, f  *string
}

// UrnComparisonMode determines whether optional components participate in equality. PHP equivalent: League\Uri\UrnComparisonMode.
type UrnComparisonMode uint8

const (
	// ExcludeComponents compares only assigned names. PHP equivalent: League\Uri\UrnComparisonMode::ExcludeComponents.
	ExcludeComponents UrnComparisonMode = iota
	// IncludeComponents compares optional components too. PHP equivalent: League\Uri\UrnComparisonMode::IncludeComponents.
	IncludeComponents
)

var urnNID = regexp.MustCompile("(?i)^[a-z0-9][a-z0-9-]{0,30}[a-z0-9]$")

func validateURN(u URN) (URN, error) {
	if !urnNID.MatchString(u.nid) || u.nss == "" || !IsPathEncoded(u.nss) {
		return URN{}, failure("validate URN", ErrSyntax)
	}
	for i, p := range []*string{u.r, u.q, u.f} {
		if p == nil {
			continue
		}
		if *p == "" || strings.ContainsAny(*p, "?#") || !IsQueryEncoded(*p) || i == 0 && !IsPathEncoded(*p) {
			return URN{}, failure("validate URN component", ErrSyntax)
		}
	}
	return u, nil
}

// ParseURN parses an RFC 8141 URN. PHP equivalent: League\Uri\Urn::fromString.
func ParseURN(s string) (URN, error) {
	scheme, body, ok := strings.Cut(s, ":")
	if !ok || !strings.EqualFold(scheme, "urn") || !ContainsRFC3986Chars(s) {
		return URN{}, failure("parse URN", ErrSyntax)
	}
	nid, body, ok := strings.Cut(body, ":")
	if !ok || (len(nid) != 1 || !alpha(nid[0]) && !digit(nid[0])) && !urnNID.MatchString(nid) {
		return URN{}, failure("parse URN", ErrSyntax)
	}
	u := URN{nid: nid}
	var option string
	if body, option, ok = strings.Cut(body, "#"); ok {
		u.f = &option
	}
	nss, query, ok := strings.Cut(body, "?")
	u.nss = nss
	if ok {
		switch {
		case strings.HasPrefix(query, "+"):
			r, q, hasQ := strings.Cut(query[1:], "?=")
			u.r = &r
			if hasQ {
				u.q = &q
			}
		case strings.HasPrefix(query, "="):
			u.q = StrPtr(query[1:])
		default:
			return URN{}, failure("parse URN options", ErrSyntax)
		}
	}
	return validateURN(u)
}

// TryParseURN returns nil for invalid URNs. PHP equivalent: League\Uri\Urn::parse.
func TryParseURN(s string) *URN {
	u, err := ParseURN(s)
	if err != nil {
		return nil
	}
	return &u
}

// URNFromComponents parses a built URI component map as a URN. PHP equivalent: League\Uri\Urn::fromComponents.
func URNFromComponents(c Components) (URN, error) {
	s, err := BuildComponents(c)
	if err != nil {
		return URN{}, err
	}
	return ParseURN(s)
}

// URNFromRFC2141 creates a URN assigned name. PHP equivalent: League\Uri\Urn::fromRfc2141.
func URNFromRFC2141(nid, nss string) (URN, error) { return validateURN(URN{nid: nid, nss: nss}) }

// ToRFC2141 returns the assigned name. PHP equivalent: League\Uri\Urn::toRfc2141.
func (u URN) ToRFC2141() string { return "urn:" + u.nid + ":" + u.nss }

// String serializes the URN including optional components. PHP equivalent: League\Uri\Urn::toString.
func (u URN) String() string {
	s := u.ToRFC2141()
	if u.r != nil {
		s += "?+" + *u.r
	}
	if u.q != nil {
		s += "?=" + *u.q
	}
	if u.f != nil {
		s += "#" + *u.f
	}
	return s
}

// ToDisplayString converts the URN to IRI form. PHP equivalent: League\Uri\Urn::toDisplayString.
func (u URN) ToDisplayString() (string, error) { return ToIRIString(u.String()) }

// ToComponents returns template-ready URN components. PHP equivalent: League\Uri\Urn::toComponents.
func (u URN) ToComponents() Variables {
	v := Variables{"scheme": StringValue("urn"), "nid": StringValue(u.nid), "nss": StringValue(u.nss)}
	for key, p := range map[string]*string{"r_component": u.r, "q_component": u.q, "f_component": u.f} {
		if p != nil {
			v[key] = StringValue(*p)
		}
	}
	return v
}

// Resolve expands an optional resolver template. PHP equivalent: League\Uri\Urn::resolve.
func (u URN) Resolve(template ...string) (URI, error) {
	if len(template) > 0 {
		return FromTemplate(template[0], u.ToComponents())
	}
	return Parse(u.String())
}

// Normalize normalizes NID case and percent escape case. PHP equivalent: League\Uri\Urn::normalize.
func (u URN) Normalize() URN {
	u.nid, u.nss = asciiLower(u.nid), NormalizePath(u.nss)
	u.r, u.q, u.f = mapString(u.r, NormalizePath), mapString(u.q, NormalizeQuery), mapString(u.f, NormalizeFragment)
	return u
}

// Equals compares normalized URNs. PHP equivalent: League\Uri\Urn::equals.
func (u URN) Equals(other string, modes ...UrnComparisonMode) bool {
	v, err := ParseURN(other)
	if err != nil {
		return false
	}
	u, v = u.Normalize(), v.Normalize()
	if len(modes) > 0 && modes[0] == IncludeComponents {
		return u.String() == v.String()
	}
	return u.ToRFC2141() == v.ToRFC2141()
}

// HasOptionalComponent reports whether any optional component exists. PHP equivalent: League\Uri\Urn::hasOptionalComponent.
func (u URN) HasOptionalComponent() bool { return u.r != nil || u.q != nil || u.f != nil }

// MarshalJSON serializes the URN as a JSON string. PHP equivalent: League\Uri\Urn::jsonSerialize.
func (u URN) MarshalJSON() ([]byte, error) { return json.Marshal(u.String()) }

// UnmarshalJSON parses a JSON string as a URN. PHP equivalent: League\Uri\Urn::fromString on a JSON value.
func (u *URN) UnmarshalJSON(data []byte) error {
	var text *string
	if err := json.Unmarshal(data, &text); err != nil || text == nil {
		return failure("decode URN JSON", ErrSyntax)
	}
	return u.UnmarshalText([]byte(*text))
}

// MarshalText serializes a URN. PHP equivalent: League\Uri\Urn::toString.
func (u URN) MarshalText() ([]byte, error) { return []byte(u.String()), nil }

// UnmarshalText parses and replaces a URN on success. PHP equivalent: League\Uri\Urn::fromString.
func (u *URN) UnmarshalText(s []byte) error {
	v, err := ParseURN(string(s))
	if err == nil {
		*u = v
	}
	return err
}

// When applies one of two transformations. PHP equivalent: League\Uri\Urn::when.
func (u URN) When(condition bool, onTrue, onFalse func(URN) (URN, error)) (URN, error) {
	if condition {
		return u.Transform(onTrue)
	}
	return u.Transform(onFalse)
}

// Transform applies a URN transformation. PHP equivalent: League\Uri\Urn::transform.
func (u URN) Transform(fn func(URN) (URN, error)) (URN, error) {
	if fn == nil {
		return u, nil
	}
	return fn(u)
}

// NID returns this URN component. PHP equivalent: League\Uri\Urn::getNid.
func (u URN) NID() string { return u.nid }

// WithNID replaces this URN component. PHP equivalent: League\Uri\Urn::withNid.
func (u URN) WithNID(v string) (URN, error) {
	u.nid = v
	return validateURN(u)
}

// NSS returns this URN component. PHP equivalent: League\Uri\Urn::getNss.
func (u URN) NSS() string { return u.nss }

// WithNSS replaces this URN component. PHP equivalent: League\Uri\Urn::withNss.
func (u URN) WithNSS(v string) (URN, error) {
	if hasControl(v) {
		return URN{}, failure("set URN component", ErrSyntax)
	}
	u.nss = EncodePath(v)
	return validateURN(u)
}

// RComponent returns this URN component. PHP equivalent: League\Uri\Urn::getRComponent.
func (u URN) RComponent() *string { return clonePtr(u.r) }

// HasRComponent reports whether the component is present. PHP equivalent: League\Uri\Urn::hasRComponent.
func (u URN) HasRComponent() bool { return u.r != nil }

// WithRComponent replaces this URN component. PHP equivalent: League\Uri\Urn::withRComponent.
func (u URN) WithRComponent(v *string) (URN, error) {
	if v != nil && hasControl(*v) {
		return URN{}, failure("set URN component", ErrSyntax)
	}
	u.r = mapString(v, EncodePath)
	if u.r != nil {
		u.r = StrPtr(strings.ReplaceAll(*u.r, "?", "%3F"))
	}
	return validateURN(u)
}

// QComponent returns this URN component. PHP equivalent: League\Uri\Urn::getQComponent.
func (u URN) QComponent() *string { return clonePtr(u.q) }

// HasQComponent reports whether the component is present. PHP equivalent: League\Uri\Urn::hasQComponent.
func (u URN) HasQComponent() bool { return u.q != nil }

// WithQComponent replaces this URN component. PHP equivalent: League\Uri\Urn::withQComponent.
func (u URN) WithQComponent(v *string) (URN, error) {
	if v != nil && hasControl(*v) {
		return URN{}, failure("set URN component", ErrSyntax)
	}
	u.q = mapString(v, EncodeQueryOrFragment)
	if u.q != nil {
		u.q = StrPtr(strings.ReplaceAll(*u.q, "?", "%3F"))
	}
	return validateURN(u)
}

// FComponent returns this URN component. PHP equivalent: League\Uri\Urn::getFComponent.
func (u URN) FComponent() *string { return clonePtr(u.f) }

// HasFComponent reports whether the component is present. PHP equivalent: League\Uri\Urn::hasFComponent.
func (u URN) HasFComponent() bool { return u.f != nil }

// WithFComponent replaces this URN component. PHP equivalent: League\Uri\Urn::withFComponent.
func (u URN) WithFComponent(v *string) (URN, error) {
	if v != nil && hasControl(*v) {
		return URN{}, failure("set URN component", ErrSyntax)
	}
	u.f = mapString(v, EncodeQueryOrFragment)
	if u.f != nil {
		u.f = StrPtr(strings.ReplaceAll(*u.f, "?", "%3F"))
	}
	return validateURN(u)
}
