// Ported from league/uri-interfaces 7.10.1 (MIT).
package uri

import (
	"encoding/hex"
	"net/netip"
	"strings"
)

func parseIPLiteral(host string) (netip.Addr, string, error) {
	invalid := failure("parse IP literal", ErrSyntax)
	if len(host) < 2 || host[0] != '[' || host[len(host)-1] != ']' {
		return netip.Addr{}, "", invalid
	}
	ip, zone, scoped := strings.Cut(host[1:len(host)-1], "%")
	addr, err := netip.ParseAddr(ip)
	if err != nil || !addr.Is6() {
		return netip.Addr{}, "", invalid
	}
	if scoped {
		b := addr.As16()
		linkLocal := !addr.Is4In6() && b[0] == 0xfe && b[1]&0xc0 == 0x80
		if !linkLocal || !strings.HasPrefix(zone, "25") || len(zone) == 2 {
			return netip.Addr{}, "", invalid
		}
		zone = zone[2:]
		for i := 0; i < len(zone); i++ {
			if unreserved(zone[i]) {
				continue
			}
			c, ok := escapeAt(zone, i)
			if !ok || c <= ' ' || c >= 127 || strings.IndexByte(":/?#[]@\\%", c) >= 0 {
				return netip.Addr{}, "", invalid
			}
			i += 2
		}
	}
	return addr, zone, nil
}

// IPv6CompressIP compresses an unbracketed IPv6 address. PHP equivalent: League\Uri\IPv6\Converter::compressIp.
func IPv6CompressIP(s string) (string, error) {
	addr, err := netip.ParseAddr(s)
	if err != nil || !addr.Is6() || addr.Zone() != "" {
		return "", failure("compress IPv6", ErrInvalidArgument)
	}
	b := addr.As16()
	if b[0] == 0 && b[1] == 0 && b[2] == 0 && b[3] == 0 && b[4] == 0 && b[5] == 0 && b[6] == 0 && b[7] == 0 && b[8] == 0 && b[9] == 0 && b[10] == 0 && b[11] == 0 && (b[12] != 0 || b[13] != 0) {
		return "::" + netip.AddrFrom4([4]byte(b[12:])).String(), nil
	}
	return addr.String(), nil
}

// IPv6ExpandIP returns eight padded hexadecimal groups. PHP equivalent: League\Uri\IPv6\Converter::expandIp.
func IPv6ExpandIP(s string) (string, error) {
	addr, err := netip.ParseAddr(s)
	if err != nil || !addr.Is6() || addr.Zone() != "" {
		return "", failure("expand IPv6", ErrInvalidArgument)
	}
	b := addr.As16()
	encoded := hex.EncodeToString(b[:])
	var groups [8]string
	for i := range groups {
		groups[i] = encoded[i*4 : i*4+4]
	}
	return strings.Join(groups[:], ":"), nil
}

func formatIPv6(s string, fn func(string) (string, error)) string {
	ip, zone, err := parseIPLiteral(s)
	if err != nil {
		return s
	}
	converted, _ := fn(ip.String())
	return IPv6Build(converted, zone)
}

// IPv6Compress compresses a bracketed IPv6 host. PHP equivalent: League\Uri\IPv6\Converter::compress.
func IPv6Compress(s string) string { return formatIPv6(s, IPv6CompressIP) }

// IPv6Expand expands a bracketed IPv6 host. PHP equivalent: League\Uri\IPv6\Converter::expand.
func IPv6Expand(s string) string { return formatIPv6(s, IPv6ExpandIP) }

// IPv6Normalize expands IPv6 and lowercases other hosts. PHP equivalent: League\Uri\IPv6\Converter::normalize.
func IPv6Normalize(s string) string {
	if IsIPv6(s) {
		return IPv6Expand(s)
	}
	return strings.ToLower(s)
}

// IsIPv6 reports whether a bracketed host is IPv6. PHP equivalent: League\Uri\IPv6\Converter::isIpv6.
func IsIPv6(s string) bool { _, _, err := parseIPLiteral(s); return err == nil }

// IPv6Build assembles an IPv6 literal from an address and an optional zone. PHP equivalent: League\Uri\IPv6\Converter::build.
func IPv6Build(ip, zone string) string {
	if ip == "" {
		return ""
	}
	if zone != "" {
		ip += "%25" + zone
	}
	host := "[" + ip + "]"
	if _, _, err := parseIPLiteral(host); err != nil {
		return ""
	}
	return host
}
