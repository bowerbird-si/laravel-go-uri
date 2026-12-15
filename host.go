// Ported from league/uri-interfaces 7.10.1 (MIT).
package uri

import (
	"encoding/json"
	"net/netip"
	"strings"
)

// HostType describes an RFC 3986 host. PHP equivalent: League\Uri\HostType.
type HostType uint8

const (
	// RegisteredName identifies a registered name. PHP equivalent: League\Uri\HostType::RegisteredName.
	RegisteredName HostType = iota
	// IPv4Host identifies a dotted decimal IPv4 host. PHP equivalent: League\Uri\HostType::Ipv4.
	IPv4Host
	// IPv6Host identifies an IPv6 literal. PHP equivalent: League\Uri\HostType::Ipv6.
	IPv6Host
	// IPvFutureHost identifies an IPvFuture literal. PHP equivalent: League\Uri\HostType::IpvFuture.
	IPvFutureHost
)

// HostFormat describes the host character set. PHP equivalent: League\Uri\HostFormat.
type HostFormat uint8

const (
	// ASCIIHost identifies an ASCII host. PHP equivalent: League\Uri\HostFormat::Ascii.
	ASCIIHost HostFormat = iota
	// UnicodeHost identifies a Unicode host. PHP equivalent: League\Uri\HostFormat::Unicode.
	UnicodeHost
)

// HostRecord stores a validated host and its canonical representations. PHP equivalent: League\Uri\HostRecord.
type HostRecord struct {
	value, ascii, unicode *string
	kind                  HostType
	format                HostFormat
	version               string
}

func asciiLower(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}, s)
}

func nonASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= 128 {
			return true
		}
	}
	return false
}

func futureVersion(s string) string {
	if len(s) < 5 || s[0] != '[' || s[len(s)-1] != ']' || s[1] != 'v' && s[1] != 'V' {
		return ""
	}
	version, addr, ok := strings.Cut(s[2:len(s)-1], ".")
	if !ok || version == "" || version == "4" || version == "6" || addr == "" {
		return ""
	}
	for i := range len(version) {
		if _, ok := hexValue(version[i]); !ok {
			return ""
		}
	}
	for i := range len(addr) {
		if !unreserved(addr[i]) && strings.IndexByte(subDelims+":", addr[i]) < 0 {
			return ""
		}
	}
	return asciiLower(version)
}

// ParseHostRecord reports a valid host or nil. PHP equivalent: League\Uri\HostRecord::parse.
func ParseHostRecord(host *string) *HostRecord {
	record, _ := NewHostRecord(host)
	return record
}

// NewHostRecord validates a host and computes its ASCII and Unicode forms. PHP equivalent: League\Uri\HostRecord::from.
func NewHostRecord(host *string) (*HostRecord, error) {
	r := new(HostRecord)
	if host == nil {
		return r, nil
	}
	h := *host
	r.value, r.ascii, r.unicode = StrPtr(h), StrPtr(h), StrPtr(h)
	if hasControl(h) || strings.ContainsAny(h, "\\ /?#@") {
		return nil, failure("parse host", ErrSyntax)
	}
	if ip, err := netip.ParseAddr(h); err == nil && ip.Is4() {
		r.kind, r.version = IPv4Host, "4"
		return r, nil
	}
	if strings.HasPrefix(h, "[") {
		if v := futureVersion(h); v != "" {
			r.kind, r.version = IPvFutureHost, v
			return r, nil
		}
		if !IsIPv6(h) {
			return nil, failure("parse host", ErrSyntax)
		}
		r.kind, r.version = IPv6Host, "6"
		return r, nil
	}
	normalized := decode(asciiLower(h), unreserved, true)
	decoded := decode(normalized, func(c byte) bool { return c >= 128 }, true)
	n := decoded
	for i := 0; i < len(n); i++ {
		c := n[i]
		if c >= 128 || unreserved(c) || strings.IndexByte(subDelims, c) >= 0 {
			continue
		}
		if x, ok := escapeAt(n, i); ok && !control(x) && strings.IndexByte(":/?#[]@\\%", x) < 0 {
			i += 2
			continue
		}
		return nil, failure("parse host", ErrSyntax)
	}
	a := IDNAToASCII(n)
	if nonASCII(n) {
		if a.HasErrors() {
			return nil, failure("parse host", ErrSyntax)
		}
		if nonASCII(h) {
			r.format = UnicodeHost
		}
	}
	if !a.HasErrors() {
		n = a.Domain()
	}
	if a.HasErrors() && strings.Contains(asciiLower(n), "xn--") {
		return nil, failure("parse host", ErrSyntax)
	}
	r.ascii = StrPtr(n)
	if normalized != decoded {
		r.unicode = StrPtr(normalized)
	} else {
		r.unicode = StrPtr(IDNAToUnicode(n).Domain())
	}
	return r, nil
}

// Value returns the original host. PHP equivalent: League\Uri\HostRecord::$value.
func (r HostRecord) Value() *string { return clonePtr(r.value) }

// Type returns the classification. PHP equivalent: League\Uri\HostRecord::$type.
func (r HostRecord) Type() HostType { return r.kind }

// Format returns the input character set. PHP equivalent: League\Uri\HostRecord::$format.
func (r HostRecord) Format() HostFormat { return r.format }

// ToASCII returns the ASCII serialization. PHP equivalent: League\Uri\HostRecord::toAscii.
func (r HostRecord) ToASCII() *string { return clonePtr(r.ascii) }

// ToUnicode returns the Unicode serialization. PHP equivalent: League\Uri\HostRecord::toUnicode.
func (r HostRecord) ToUnicode() *string { return clonePtr(r.unicode) }

// PercentEncoded returns the percent-encoded host. PHP equivalent: League\Uri\HostRecord::percentEncoded.
func (r HostRecord) PercentEncoded() *string {
	if r.kind != RegisteredName || r.unicode == nil {
		return r.ToUnicode()
	}
	return StrPtr(encode(*r.unicode, "", true))
}

// HasZoneIdentifier reports an IPv6 scope. PHP equivalent: League\Uri\HostRecord::hasZoneIdentifier.
func (r HostRecord) HasZoneIdentifier() bool {
	return r.kind == IPv6Host && strings.Contains(value(r.value), "%")
}

// IsDomainType reports DNS hostname syntax. PHP equivalent: League\Uri\HostRecord::isDomainType.
func (r HostRecord) IsDomainType() bool {
	if r.kind != RegisteredName {
		return false
	}
	if r.ascii == nil {
		return true
	}
	if strings.Contains(*r.value, "%") {
		return false
	}
	s := strings.TrimSuffix(*r.ascii, ".")
	if s == "" || len(s) > 253 {
		return false
	}
	for label := range strings.SplitSeq(s, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := range len(label) {
			if c := label[i]; !alpha(c) && !digit(c) && c != '-' {
				return false
			}
		}
	}
	return true
}

// IPVersion returns the IP version when applicable. PHP equivalent: League\Uri\HostRecord::ipVersion.
func (r HostRecord) IPVersion() *string {
	if r.version == "" {
		return nil
	}
	return StrPtr(r.version)
}

// IPValue returns the IP literal without brackets. PHP equivalent: League\Uri\HostRecord::ipValue.
func (r HostRecord) IPValue() *string {
	switch r.kind {
	case IPv4Host:
		return r.Value()
	case IPv6Host:
		inner := (*r.value)[1 : len(*r.value)-1]
		ip, zone, scoped := strings.Cut(inner, "%25")
		if scoped {
			return StrPtr(ip + "%" + DecodeUnreserved(zone))
		}
		return StrPtr(ip)
	case IPvFutureHost:
		_, ip, _ := strings.Cut((*r.value)[1:len(*r.value)-1], ".")
		return StrPtr(ip)
	default:
		return nil
	}
}

// MarshalJSON encodes the input host as JSON. PHP equivalent: League\Uri\HostRecord::jsonSerialize.
func (r HostRecord) MarshalJSON() ([]byte, error) { return json.Marshal(r.value) }

// IsValidHost validates a host. PHP equivalent: League\Uri\HostRecord::isValid.
func IsValidHost(s string) bool { return ParseHostRecord(&s) != nil }

func isHostType(s string, kind HostType) bool {
	r := ParseHostRecord(&s)
	return r != nil && r.kind == kind
}

// IsIPv4Host reports dotted decimal IPv4 syntax. PHP equivalent: League\Uri\HostRecord::isIpv4.
func IsIPv4Host(s string) bool { return isHostType(s, IPv4Host) }

// IsIPv6Host reports bracketed IPv6 syntax. PHP equivalent: League\Uri\HostRecord::isIpv6.
func IsIPv6Host(s string) bool { return isHostType(s, IPv6Host) }

// IsIPvFutureHost reports IPvFuture syntax. PHP equivalent: League\Uri\HostRecord::isIpvFuture.
func IsIPvFutureHost(s string) bool { return isHostType(s, IPvFutureHost) }

// IsIPHost reports an IP literal. PHP equivalent: League\Uri\HostRecord::isIp.
func IsIPHost(s string) bool { r := ParseHostRecord(&s); return r != nil && r.kind != RegisteredName }

// IsRegisteredNameHost reports registered-name syntax. PHP equivalent: League\Uri\HostRecord::isRegisteredName.
func IsRegisteredNameHost(s string) bool { return isHostType(s, RegisteredName) }

// IsDomainHost reports DNS hostname syntax. PHP equivalent: League\Uri\HostRecord::isDomain.
func IsDomainHost(s string) bool { r := ParseHostRecord(&s); return r != nil && r.IsDomainType() }

// NormalizeHost canonicalizes host case, escapes, IDNA and IPv6. PHP equivalent: League\Uri\Encoder::normalizeHost.
func NormalizeHost(s string) (string, error) {
	r, err := NewHostRecord(&s)
	if err != nil {
		return "", err
	}
	if r.kind == IPv6Host {
		return IPv6Normalize(s), nil
	}
	return decode(asciiLower(value(r.ascii)), unreserved, true), nil
}
