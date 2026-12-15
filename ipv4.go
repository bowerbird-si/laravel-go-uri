// Ported from league/uri-interfaces 7.10.1 (MIT).
package uri

import (
	"fmt"
	"net/netip"
	"strconv"
	"strings"
)

func ipv4Bytes(s string) ([4]byte, bool) {
	var octets [4]byte
	if strings.HasPrefix(s, "[") {
		ip, _, err := parseIPLiteral(s)
		if err != nil {
			return octets, false
		}
		if ip.Is4In6() {
			return ip.Unmap().As4(), true
		}
		if ip.Is6() {
			b := ip.As16()
			if b[0] == 0x20 && b[1] == 2 {
				return [4]byte(b[2:6]), true
			}
		}
		return octets, false
	}
	parts := strings.SplitN(strings.TrimSuffix(s, "."), ".", 5)
	if len(parts) > 4 {
		return octets, false
	}
	var n uint64
	for j, part := range parts {
		if part == "" {
			return octets, false
		}
		base := 10
		switch {
		case strings.HasPrefix(part, "0x") || strings.HasPrefix(part, "0X"):
			base, part = 16, part[2:]
		case len(part) > 1 && part[0] == '0':
			base, part = 8, part[1:]
		}
		if part == "" {
			part = "0"
		}
		if part[0] == '+' {
			return octets, false
		}
		v, err := strconv.ParseUint(part, base, 32)
		if err != nil {
			return octets, false
		}
		if j == len(parts)-1 {
			if v >= uint64(1)<<((5-len(parts))*8) {
				return octets, false
			}
			n |= v
		} else {
			if v > 255 {
				return octets, false
			}
			n |= v << (24 - 8*j)
		}
	}
	return [4]byte{byte(n >> 24), byte(n >> 16), byte(n >> 8), byte(n)}, true
}

// IPv4ToDecimal returns the dotted decimal form and reports whether conversion succeeded. PHP equivalent: League\Uri\IPv4\Converter::toDecimal.
func IPv4ToDecimal(s string) (string, bool) {
	b, ok := ipv4Bytes(s)
	if !ok {
		return "", false
	}
	return netip.AddrFrom4(b).String(), true
}

// IPv4ToOctal returns four padded octal labels. PHP equivalent: League\Uri\IPv4\Converter::toOctal.
func IPv4ToOctal(s string) (string, bool) {
	b, ok := ipv4Bytes(s)
	if !ok {
		return "", false
	}
	return fmt.Sprintf("%04o.%04o.%04o.%04o", b[0], b[1], b[2], b[3]), true
}

// IPv4ToHex returns the hexadecimal representation. PHP equivalent: League\Uri\IPv4\Converter::toHexadecimal.
func IPv4ToHex(s string) (string, bool) {
	b, ok := ipv4Bytes(s)
	if !ok {
		return "", false
	}
	return fmt.Sprintf("0x%08x", uint32(b[0])<<24|uint32(b[1])<<16|uint32(b[2])<<8|uint32(b[3])), true
}

// IPv4ToIPv6Mapped returns a bracketed IPv4-mapped address. PHP equivalent: League\Uri\IPv4\Converter::toIPv6UsingMapping.
func IPv4ToIPv6Mapped(s string) (string, bool) {
	ip, ok := IPv4ToDecimal(s)
	if !ok {
		return "", false
	}
	return "[::ffff:" + ip + "]", true
}

// IPv4ToIPv66to4 returns a bracketed 6to4 address. PHP equivalent: League\Uri\IPv4\Converter::toIPv6Using6to4.
func IPv4ToIPv66to4(s string) (string, bool) {
	b, ok := ipv4Bytes(s)
	if !ok {
		return "", false
	}
	return fmt.Sprintf("[2002:%02x%02x:%02x%02x::]", b[0], b[1], b[2], b[3]), true
}

// IsIPv4 reports whether the converter recognizes the host. PHP equivalent: League\Uri\IPv4\Converter::isIpv4.
func IsIPv4(s string) bool { _, ok := ipv4Bytes(s); return ok }
