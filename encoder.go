// Ported from league/uri-interfaces 7.10.1 (MIT).
package uri

import "strings"

const (
	subDelims  = "!$&'()*+,;="
	pathExtra  = subDelims + ":@/"
	queryExtra = pathExtra + "?"
	reserved   = ":/?#[]@" + subDelims
	hexUpper   = "0123456789ABCDEF"
)

func control(c byte) bool { return c < 32 || c == 127 }

func hasControl(s string) bool {
	for i := range len(s) {
		if control(s[i]) {
			return true
		}
	}
	return false
}

func alpha(c byte) bool      { return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' }
func digit(c byte) bool      { return c >= '0' && c <= '9' }
func unreserved(c byte) bool { return alpha(c) || digit(c) || strings.ContainsRune("-._~", rune(c)) }

func hexValue(c byte) (byte, bool) {
	switch {
	case digit(c):
		return c - '0', true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	default:
		return 0, false
	}
}

func escapeAt(s string, i int) (byte, bool) {
	if len(s)-i < 3 || s[i] != '%' {
		return 0, false
	}
	a, ok := hexValue(s[i+1])
	b, valid := hexValue(s[i+2])
	return a<<4 | b, ok && valid
}

func writeEscape(b *strings.Builder, c byte) {
	b.WriteByte('%')
	b.WriteByte(hexUpper[c>>4])
	b.WriteByte(hexUpper[c&15])
}

func encode(s, extra string, preserve bool) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if _, ok := escapeAt(s, i); preserve && ok {
			b.WriteString(s[i : i+3])
			i += 2
		} else if unreserved(c) || strings.IndexByte(extra, c) >= 0 {
			b.WriteByte(c)
		} else {
			writeEscape(&b, c)
		}
	}
	return b.String()
}

func decode(s string, accept func(byte) bool, upper bool) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c, ok := escapeAt(s, i)
		switch {
		case !ok:
			b.WriteByte(s[i])
		case accept(c):
			b.WriteByte(c)
			i += 2
		case upper:
			writeEscape(&b, c)
			i += 2
		default:
			b.WriteString(s[i : i+3])
			i += 2
		}
	}
	return b.String()
}

func normalized(s, extra string) string {
	return decode(encode(s, extra, true), unreserved, true)
}

func splitUserInfo(s string) (string, *string) {
	user, pass, found := strings.Cut(s, ":")
	if found {
		return user, &pass
	}
	return user, nil
}

func userInfo(user, pass *string) *string {
	if user == nil {
		return nil
	}
	if pass == nil {
		return StrPtr(*user)
	}
	return StrPtr(*user + ":" + *pass)
}

func decodeChecked(s string, accept func(byte) bool, upper bool) (string, error) {
	if hasControl(s) {
		return "", failure("decode component", ErrSyntax)
	}
	result := decode(s, accept, upper)
	if hasControl(result) {
		return "", failure("decode component", ErrSyntax)
	}
	return result, nil
}

// EncodeUser percent-encodes a username. PHP equivalent: League\Uri\Encoder::encodeUser.
func EncodeUser(s string) string { return encode(s, subDelims, true) }

// IsUserEncoded checks username escapes. PHP equivalent: League\Uri\Encoder::isUserEncoded.
func IsUserEncoded(s string) bool { return EncodeUser(s) == s }

// NormalizeUser canonicalizes username escapes. PHP equivalent: League\Uri\Encoder::normalizeUser.
func NormalizeUser(s string) string { return normalized(s, subDelims) }

// EncodePassword percent-encodes a password. PHP equivalent: League\Uri\Encoder::encodePassword.
func EncodePassword(s string) string { return encode(s, subDelims+":", true) }

// IsPasswordEncoded checks password escapes. PHP equivalent: League\Uri\Encoder::isPasswordEncoded.
func IsPasswordEncoded(s string) bool { return EncodePassword(s) == s }

// NormalizePassword canonicalizes password escapes. PHP equivalent: League\Uri\Encoder::normalizePassword.
func NormalizePassword(s string) string { return normalized(s, subDelims+":") }

// EncodeUserInfo encodes a colon-separated username and password. PHP equivalent: League\Uri\Encoder::encodeUserInfo.
func EncodeUserInfo(s string) string { return EncodePassword(s) }

// IsUserInfoEncoded checks userinfo escapes. PHP equivalent: League\Uri\Encoder::isUserInfoEncoded.
func IsUserInfoEncoded(s string) bool { return EncodeUserInfo(s) == s }

// NormalizeUserInfo canonicalizes userinfo escapes. PHP equivalent: League\Uri\Encoder::normalizeUserInfo.
func NormalizeUserInfo(s string) string { return NormalizePassword(s) }

// EncodePath percent-encodes a path. PHP equivalent: League\Uri\Encoder::encodePath.
func EncodePath(s string) string { return encode(s, pathExtra, true) }

// IsPathEncoded checks path escapes. PHP equivalent: League\Uri\Encoder::isPathEncoded.
func IsPathEncoded(s string) bool { return EncodePath(s) == s }

// DecodePath decodes path escapes while preserving encoded delimiters. PHP equivalent: League\Uri\Encoder::decodePath.
func DecodePath(s string) (string, error) { return decodeChecked(s, displayOctet, true) }

// NormalizePath canonicalizes path escapes. PHP equivalent: League\Uri\Encoder::normalizePath.
func NormalizePath(s string) string { return normalized(s, pathExtra) }

// EncodeQueryOrFragment percent-encodes a query or fragment. PHP equivalent: League\Uri\Encoder::encodeQueryOrFragment.
func EncodeQueryOrFragment(s string) string { return encode(s, queryExtra, true) }

// IsQueryEncoded checks query escapes. PHP equivalent: League\Uri\Encoder::isQueryEncoded.
func IsQueryEncoded(s string) bool { return EncodeQueryOrFragment(s) == s }

// DecodeQuery decodes query escapes while preserving delimiters. PHP equivalent: League\Uri\Encoder::decodeQuery.
func DecodeQuery(s string) (string, error) { return decodeChecked(s, displayOctet, true) }

// NormalizeQuery canonicalizes query escapes. PHP equivalent: League\Uri\Encoder::normalizeQuery.
func NormalizeQuery(s string) string { return normalized(s, queryExtra) }

// IsFragmentEncoded checks fragment escapes. PHP equivalent: League\Uri\Encoder::isFragmentEncoded.
func IsFragmentEncoded(s string) bool { return IsQueryEncoded(s) }

// DecodeFragment decodes fragment escapes while preserving delimiters. PHP equivalent: League\Uri\Encoder::decodeFragment.
func DecodeFragment(s string) (string, error) { return DecodeQuery(s) }

// NormalizeFragment canonicalizes fragment escapes. PHP equivalent: League\Uri\Encoder::normalizeFragment.
func NormalizeFragment(s string) string { return NormalizeQuery(s) }

// EncodeQueryKeyValue encodes one query key or value. PHP equivalent: League\Uri\Encoder::encodeQueryKeyValue.
func EncodeQueryKeyValue(s string) string { return encode(s, "", false) }

// DecodeAll decodes all octets and rejects control characters. PHP equivalent: League\Uri\Encoder::decodeAll.
func DecodeAll(s string) (string, error) {
	return decodeChecked(s, func(byte) bool { return true }, false)
}

// DecodeNecessary decodes octets outside the URI character set. PHP equivalent: League\Uri\Encoder::decodeNecessary.
func DecodeNecessary(s string) (string, error) {
	return decodeChecked(s, func(c byte) bool {
		// The PHP display decoder preserves this set of escaped bytes.
		return c == 'z' || !unreserved(c) && !strings.ContainsRune("!\"$%&'()*+,/;=", rune(c))
	}, true)
}

// DecodeUnreserved decodes only RFC 3986 unreserved octets. PHP equivalent: League\Uri\Encoder::decodeUnreservedCharacters.
func DecodeUnreserved(s string) string { return decode(s, unreserved, false) }

func displayOctet(c byte) bool { return strings.IndexByte(reserved+"%\\", c) < 0 }
