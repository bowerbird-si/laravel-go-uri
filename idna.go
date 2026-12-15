// Ported from league/uri-interfaces 7.10.1 (MIT).
package uri

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/idna"
)

// IDNAOption stores UTS #46 option flags. PHP equivalent: League\Uri\Idna\Option.
type IDNAOption uint8

const (
	// IDNAAllowUnassigned is the ICU unassigned flag. PHP equivalent: League\Uri\Idna\Option::allowUnassigned.
	IDNAAllowUnassigned IDNAOption = 1 << iota
	// IDNAUseSTD3Rules applies STD3 hostname validation. PHP equivalent: League\Uri\Idna\Option::useSTD3Rules.
	IDNAUseSTD3Rules
	// IDNACheckBidi checks bidirectional labels. PHP equivalent: League\Uri\Idna\Option::checkBidi.
	IDNACheckBidi
	// IDNACheckContextJ checks joiner contexts. PHP equivalent: League\Uri\Idna\Option::checkContextJ.
	IDNACheckContextJ
	// IDNANonTransitionalToASCII preserves deviation characters in ASCII conversion. PHP equivalent: League\Uri\Idna\Option::nonTransitionalToAscii.
	IDNANonTransitionalToASCII
	// IDNANonTransitionalToUnicode preserves deviation characters in Unicode conversion. PHP equivalent: League\Uri\Idna\Option::nonTransitionalToUnicode.
	IDNANonTransitionalToUnicode
	// IDNACheckContextO is the ICU contextual flag. PHP equivalent: League\Uri\Idna\Option::checkContextO.
	IDNACheckContextO

	// IDNA2008ASCIIOptions applies the recommended ASCII profile. PHP equivalent: League\Uri\Idna\Option::forIDNA2008Ascii.
	IDNA2008ASCIIOptions = IDNAUseSTD3Rules | IDNACheckBidi | IDNACheckContextJ | IDNANonTransitionalToASCII
	// IDNA2008UnicodeOptions applies the recommended Unicode profile. PHP equivalent: League\Uri\Idna\Option::forIDNA2008Unicode.
	IDNA2008UnicodeOptions = IDNAUseSTD3Rules | IDNACheckBidi | IDNACheckContextJ | IDNANonTransitionalToUnicode
)

// IDNAError identifies a domain validation issue. PHP equivalent: League\Uri\Idna\Error.
type IDNAError uint16

const (
	// IDNAEmptyLabel identifies an empty domain label. PHP equivalent: League\Uri\Idna\Error::EMPTY_LABEL.
	IDNAEmptyLabel IDNAError = 1 << iota
	// IDNALabelTooLong identifies a label exceeding 63 octets. PHP equivalent: League\Uri\Idna\Error::LABEL_TOO_LONG.
	IDNALabelTooLong
	// IDNADomainTooLong identifies a name exceeding the DNS length limit. PHP equivalent: League\Uri\Idna\Error::DOMAIN_NAME_TOO_LONG.
	IDNADomainTooLong
	// IDNALeadingHyphen identifies a leading hyphen. PHP equivalent: League\Uri\Idna\Error::LEADING_HYPHEN.
	IDNALeadingHyphen
	// IDNATrailingHyphen identifies a trailing hyphen. PHP equivalent: League\Uri\Idna\Error::TRAILING_HYPHEN.
	IDNATrailingHyphen
	// IDNAHyphen34 identifies a reserved hyphen pair. PHP equivalent: League\Uri\Idna\Error::HYPHEN_3_4.
	IDNAHyphen34
	// IDNALeadingCombiningMark identifies a leading combining mark. PHP equivalent: League\Uri\Idna\Error::LEADING_COMBINING_MARK.
	IDNALeadingCombiningMark
	// IDNADisallowed identifies a disallowed code point. PHP equivalent: League\Uri\Idna\Error::DISALLOWED.
	IDNADisallowed
	// IDNAPunycode identifies invalid Punycode. PHP equivalent: League\Uri\Idna\Error::PUNYCODE.
	IDNAPunycode
	// IDNALabelHasDot identifies a dot inside a label. PHP equivalent: League\Uri\Idna\Error::LABEL_HAS_DOT.
	IDNALabelHasDot
	// IDNAInvalidACELabel identifies an invalid ASCII-compatible label. PHP equivalent: League\Uri\Idna\Error::INVALID_ACE_LABEL.
	IDNAInvalidACELabel
	// IDNABidi identifies a bidirectional label error. PHP equivalent: League\Uri\Idna\Error::BIDI.
	IDNABidi
	// IDNAContextJ identifies a contextual joiner error. PHP equivalent: League\Uri\Idna\Error::CONTEXTJ.
	IDNAContextJ
	// IDNAContextOPunctuation identifies a contextual punctuation error. PHP equivalent: League\Uri\Idna\Error::CONTEXTO_PUNCTUATION.
	IDNAContextOPunctuation
	// IDNAContextODigits identifies mixed contextual digit sets. PHP equivalent: League\Uri\Idna\Error::CONTEXTO_DIGITS.
	IDNAContextODigits
)

// HasError reports a specific validation flag. PHP equivalent: League\Uri\Idna\Result::hasError.
func (r IDNAResult) HasError(flag IDNAError) bool {
	for _, issue := range r.issues {
		if issue == flag {
			return true
		}
	}
	return false
}

// IDNAResult reports a conversion and any validation errors. PHP equivalent: League\Uri\Idna\Result.
type IDNAResult struct {
	domain                string
	issues                []IDNAError
	transitionalDifferent bool
}

// Domain returns the converted name. PHP equivalent: League\Uri\Idna\Result::domain.
func (r IDNAResult) Domain() string { return r.domain }

// Errors returns the validation issues. PHP equivalent: League\Uri\Idna\Result::errors.
func (r IDNAResult) Errors() []IDNAError { return append([]IDNAError(nil), r.issues...) }

// HasErrors reports conversion errors. PHP equivalent: League\Uri\Idna\Result::hasErrors.
func (r IDNAResult) HasErrors() bool { return len(r.issues) > 0 }

// IsTransitionalDifferent reports whether transitional mapping changes the result. PHP equivalent: League\Uri\Idna\Result::isTransitionalDifferent.
func (r IDNAResult) IsTransitionalDifferent() bool { return r.transitionalDifferent }

func idnaProfile(o IDNAOption, transitional, length, checkHyphens bool) *idna.Profile {
	options := []idna.Option{idna.MapForLookup(), idna.CheckHyphens(checkHyphens), idna.Transitional(transitional), idna.StrictDomainName(o&IDNAUseSTD3Rules != 0), idna.CheckJoiners(o&IDNACheckContextJ != 0), idna.VerifyDNSLength(length)}
	if o&IDNACheckBidi != 0 {
		options = append(options, idna.BidiRule())
	}
	return idna.New(options...)
}

func idnaConvert(s string, ascii bool, opts []IDNAOption) IDNAResult {
	o, flag := IDNA2008UnicodeOptions, IDNANonTransitionalToUnicode
	if ascii {
		o, flag = IDNA2008ASCIIOptions, IDNANonTransitionalToASCII
	}
	if len(opts) > 0 {
		o = opts[0]
	}
	if s == "" {
		return IDNAResult{}
	}
	// PHP accepts plain ASCII edge hyphens with these options. The default
	// profile and internationalized labels retain the stricter checks.
	checkHyphens := len(opts) == 0 || nonASCII(s) || strings.Contains(asciiLower(s), "xn--")
	profile := idnaProfile(o, o&flag == 0, ascii, checkHyphens)
	convert := (*idna.Profile).ToUnicode
	if ascii {
		convert = (*idna.Profile).ToASCII
	}
	domain, err := convert(profile, s)
	r := IDNAResult{domain: domain}
	if err != nil || !utf8.ValidString(s) || strings.ContainsAny(domain, ":/?#[]@\\% ") || hasControl(domain) {
		r.domain = s
		r.issues = idnaIssues(s, domain, ascii, o)
		if err != nil && o&IDNACheckBidi != 0 {
			// Retry with bidi validation disabled to identify bidi failures
			// through the profile API.
			withoutBidi := idnaProfile(o&^IDNACheckBidi, o&flag == 0, ascii, checkHyphens)
			if _, otherErr := convert(withoutBidi, s); otherErr == nil {
				r.issues = []IDNAError{IDNABidi}
			}
		}
		if len(r.issues) == 0 {
			r.issues = []IDNAError{IDNADisallowed}
		}
	} else {
		other, _ := idnaProfile(o, o&flag != 0, ascii, checkHyphens).ToASCII(s)
		current, _ := profile.ToASCII(s)
		r.transitionalDifferent = other != current
		if o&IDNACheckContextO != 0 {
			unicodeName, _ := profile.ToUnicode(s)
			r.issues = contextualIssues(unicodeName)
		}
	}
	return r
}

func idnaIssues(input, mapped string, ascii bool, opts IDNAOption) []IDNAError {
	var flags IDNAError
	name := strings.TrimSuffix(mapped, ".")
	if ascii && len(name) > 253 {
		flags |= IDNADomainTooLong
	}
	for label := range strings.SplitSeq(name, ".") {
		if label == "" {
			flags |= IDNAEmptyLabel
			continue
		}
		if ascii && len(label) > 63 {
			flags |= IDNALabelTooLong
		}
		if strings.HasPrefix(label, "-") {
			flags |= IDNALeadingHyphen
		}
		if strings.HasSuffix(label, "-") {
			flags |= IDNATrailingHyphen
		}
		if len(label) >= 4 && label[2:4] == "--" && !strings.HasPrefix(label, "xn--") {
			flags |= IDNAHyphen34
		}
		r, _ := utf8.DecodeRuneInString(label)
		if unicode.IsMark(r) {
			flags |= IDNALeadingCombiningMark
		}
	}
	if strings.Contains(asciiLower(input), "xn--") && flags == 0 {
		flags |= IDNAInvalidACELabel
	}
	if strings.ContainsAny(input, "\u200C\u200D") && opts&IDNACheckContextJ != 0 {
		flags |= IDNAContextJ
	}
	return idnaFlags(flags)
}

func idnaFlags(flags IDNAError) []IDNAError {
	var issues []IDNAError
	for flag := IDNAEmptyLabel; flag <= IDNAContextODigits; flag <<= 1 {
		if flags&flag != 0 {
			issues = append(issues, flag)
		}
	}
	return issues
}

func contextualIssues(domain string) []IDNAError {
	var flags IDNAError
	for label := range strings.SplitSeq(domain, ".") {
		runes := []rune(label)
		japanese := false
		for _, r := range runes {
			japanese = japanese || unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana)
		}
		var arabicDigits, extendedDigits bool
		for i, r := range runes {
			switch {
			case r == '\u00B7':
				if i == 0 || i+1 == len(runes) || runes[i-1] != 'l' || runes[i+1] != 'l' {
					flags |= IDNAContextOPunctuation
				}
			case r == '\u0375':
				if i+1 == len(runes) || !unicode.Is(unicode.Greek, runes[i+1]) {
					flags |= IDNAContextOPunctuation
				}
			case r == '\u05F3' || r == '\u05F4':
				if i == 0 || !unicode.Is(unicode.Hebrew, runes[i-1]) {
					flags |= IDNAContextOPunctuation
				}
			case r == '\u30FB':
				if !japanese {
					flags |= IDNAContextOPunctuation
				}
			case r >= '\u0660' && r <= '\u0669':
				arabicDigits = true
			case r >= '\u06F0' && r <= '\u06F9':
				extendedDigits = true
			}
		}
		if arabicDigits && extendedDigits {
			flags |= IDNAContextODigits
		}
	}
	return idnaFlags(flags)
}

// IDNAToASCII converts a UTS #46 domain to ASCII. PHP equivalent: League\Uri\Idna\Converter::toAscii.
func IDNAToASCII(s string, opts ...IDNAOption) IDNAResult { return idnaConvert(s, true, opts) }

// IDNAToUnicode converts a UTS #46 domain to Unicode. PHP equivalent: League\Uri\Idna\Converter::toUnicode.
func IDNAToUnicode(s string, opts ...IDNAOption) IDNAResult { return idnaConvert(s, false, opts) }

func idnaOrFail(result IDNAResult) (string, error) {
	if result.HasErrors() {
		return "", failure("convert IDNA domain", ErrConversionFailed)
	}
	return result.Domain(), nil
}

// IDNAToASCIIOrFail converts a valid IDN to ASCII. PHP equivalent: League\Uri\Idna\Converter::toAsciiOrFail.
func IDNAToASCIIOrFail(s string, opts ...IDNAOption) (string, error) {
	return idnaOrFail(IDNAToASCII(s, opts...))
}

// IDNAToUnicodeOrFail converts a valid IDN to Unicode. PHP equivalent: League\Uri\Idna\Converter::toUnicodeOrFail.
func IDNAToUnicodeOrFail(s string, opts ...IDNAOption) (string, error) {
	return idnaOrFail(IDNAToUnicode(s, opts...))
}

// IsIDN reports whether the host has distinct valid ASCII and Unicode representations. PHP equivalent: League\Uri\Idna\Converter::isIdn.
func IsIDN(s string) bool {
	s = decode(s, func(c byte) bool { return c >= 128 || unreserved(c) }, false)
	a, u := IDNAToASCII(s), IDNAToUnicode(s)
	return !a.HasErrors() && !u.HasErrors() && a.Domain() != u.Domain()
}
