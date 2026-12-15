package uri

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const fixtureDirectory = "testdata/conformance"

type fixtureCase struct {
	ID   string
	Fn   string
	Args map[string]json.RawMessage
	Out  fixtureResult
}

type fixtureResult struct {
	OK      *bool
	Value   json.RawMessage
	Error   string
	Message string
}

type fixtureGroup struct {
	file string
	run  func(fixtureCall) (any, error)
}

var (
	uriStringFixtures  = fixtureGroup{"uri_string", runURIStringFixture}
	encoderFixtures    = fixtureGroup{"encoder", runEncoderFixture}
	hostFixtures       = fixtureGroup{"host_and_ip", runHostFixture}
	queryFixtures      = fixtureGroup{"query_string", runQueryFixture}
	uriFixtures        = fixtureGroup{"uri", runURIFixture}
	resolutionFixtures = fixtureGroup{"rfc3986_resolution", runResolutionFixture}
	dataFileFixtures   = fixtureGroup{"data_and_file", runDataFileFixture}
	httpFixtures       = fixtureGroup{"http_builder_base", runHTTPBuilderBaseFixture}
	templateFixtures   = fixtureGroup{"uri_template", runTemplateFixture}
	urnFixtures        = fixtureGroup{"urn", runURNFixture}
	patternFixtures    = fixtureGroup{"url_pattern", runPatternFixture}
)

func TestConformanceUriString(t *testing.T)         { runFixtureGroup(t, uriStringFixtures) }
func TestConformanceEncoder(t *testing.T)           { runFixtureGroup(t, encoderFixtures) }
func TestConformanceHostAndIP(t *testing.T)         { runFixtureGroup(t, hostFixtures) }
func TestConformanceQueryString(t *testing.T)       { runFixtureGroup(t, queryFixtures) }
func TestConformanceUri(t *testing.T)               { runFixtureGroup(t, uriFixtures) }
func TestConformanceRFC3986Resolution(t *testing.T) { runFixtureGroup(t, resolutionFixtures) }
func TestConformanceDataAndFile(t *testing.T)       { runFixtureGroup(t, dataFileFixtures) }
func TestConformanceHttpBuilderBase(t *testing.T)   { runFixtureGroup(t, httpFixtures) }
func TestConformanceUriTemplate(t *testing.T)       { runFixtureGroup(t, templateFixtures) }
func TestConformanceUrn(t *testing.T)               { runFixtureGroup(t, urnFixtures) }
func TestConformanceUrlPattern(t *testing.T)        { runFixtureGroup(t, patternFixtures) }

func TestConformanceAllCasesExecuted(t *testing.T) {
	groups := []fixtureGroup{
		uriStringFixtures, encoderFixtures, hostFixtures, queryFixtures, uriFixtures,
		resolutionFixtures, dataFileFixtures, httpFixtures, templateFixtures, urnFixtures, patternFixtures,
	}
	paths, err := filepath.Glob(filepath.Join(fixtureDirectory, "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	var registered []string
	for _, group := range groups {
		registered = append(registered, filepath.Join(fixtureDirectory, group.file+".json"))
	}
	slices.Sort(registered)
	if !slices.Equal(paths, registered) {
		t.Fatalf("fixture files = %v, registered = %v", paths, registered)
	}

	executed := 0
	for _, group := range groups {
		t.Run(group.file, func(t *testing.T) {
			executed += runFixtureGroup(t, group)
		})
	}
	if executed != 323 {
		t.Fatalf("executed %d fixtures, want 323", executed)
	}
}

func runFixtureGroup(t *testing.T, group fixtureGroup) int {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(fixtureDirectory, group.file+".json"))
	if err != nil {
		t.Fatal(err)
	}
	doc := fixtureDecode[struct {
		Group string
		Cases []fixtureCase
	}](t, raw)
	if doc.Group != group.file {
		t.Fatalf("fixture group = %q, want %q", doc.Group, group.file)
	}
	seen := make(map[string]bool, len(doc.Cases))
	executed := 0
	for _, tc := range doc.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			if tc.ID == "" || seen[tc.ID] {
				t.Fatalf("empty or duplicate fixture ID %q", tc.ID)
			}
			seen[tc.ID] = true
			call := fixtureCall{t, tc.Fn, tc.Args}
			got, err := group.run(call)
			executed++
			assertFixtureResult(t, tc.Out, got, err)
		})
	}
	return executed
}

func assertFixtureResult(t *testing.T, want fixtureResult, got any, err error) {
	t.Helper()
	if want.OK == nil {
		t.Fatal("fixture is missing out.ok")
	}
	if !*want.OK {
		assertFixtureError(t, want, err)
		return
	}
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r, ok := got.(fixtureResolution); ok {
		out := fixtureDecode[struct {
			Raw string `json:"uri_string"`
			URI fixtureResult
		}](t, want.Value)
		if r.raw != out.Raw {
			t.Errorf("ResolveString = %q, want %q", r.raw, out.Raw)
		}
		assertFixtureResult(t, out.URI, r.uri.String(), r.err)
		return
	}
	if r, ok := got.(fixtureIPv4); ok {
		expected := fixtureDecode[fixtureIPv4](t, want.Value)
		assertFixtureIPv4(t, r, expected)
		return
	}
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	actual := fixtureDecode[any](t, raw)
	expected := fixtureDecode[any](t, want.Value)
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("got  %s\nwant %s", raw, compactFixtureJSON(want.Value))
	}
}

func compactFixtureJSON(raw json.RawMessage) string {
	var out bytes.Buffer
	_ = json.Compact(&out, raw)
	return out.String()
}

// PHP diagnostics can include raw URIs and passwords. Compare their category
// and diagnostic context to the Go error without exposing URI input in Errors.
func assertFixtureError(t *testing.T, want fixtureResult, err error) {
	t.Helper()
	var kind error
	switch want.Error {
	case "SyntaxError":
		kind = ErrSyntax
	case "ValueError":
		kind = ErrInvalidArgument
	case "TemplateCanNotBeExpanded":
		kind = ErrTemplateExpansion
	case "VariableCanNotBeExtracted":
		kind = ErrTemplateExtraction
	default:
		t.Fatalf("unknown PHP error class %q", want.Error)
	}

	var op string
	switch m := want.Message; {
	case strings.Contains(m, "invalid characters"):
		op = "parse URI components"
		if strings.HasPrefix(m, "The uri ` ") {
			op = "parse URI"
		}
	case strings.Contains(m, "invalid scheme"), strings.Contains(m, "invalid path."):
		op = "parse scheme"
	case strings.HasPrefix(m, "The port `"):
		op = "parse authority"
	case strings.HasPrefix(m, "Host `"):
		op = "parse authority"
	case strings.HasPrefix(m, "The port component"):
		op = "build authority"
	case strings.HasPrefix(m, "If an authority"), strings.HasPrefix(m, "If there is no authority"):
		op = "build URI"
	case strings.HasPrefix(m, "The base URI"):
		op = "resolve URI"
	case strings.Contains(m, "valid IP host"), strings.Contains(m, "valid IPvFuture host"):
		op = "parse host"
	case strings.Contains(m, "valid IPv6 address"):
		op = "compress IPv6"
	case strings.Contains(m, "is invalid for the"):
		op = "validate URI scheme"
	case strings.HasPrefix(m, "Invalid mediatype"):
		op = "construct data URI"
	case strings.HasPrefix(m, "Invalid mimeType"),
		strings.HasPrefix(m, "The path "):
		op = "validate data URI"
	case strings.Contains(m, "As per RFC8089"):
		op = "parse RFC 8089 URI"
	case strings.Contains(m, "TCP and UDP"), strings.Contains(m, "PSR-7"):
		op = "construct HTTP URI"
	case strings.Contains(m, "without a Host"):
		op = "build authority"
	case strings.HasPrefix(m, "The scheme `"):
		op = "construct URI scheme"
	case strings.Contains(m, "required variables are missing"):
		op = "expand missing URI template variable"
	case strings.Contains(m, "cannot be applied"):
		op = "expand composite prefix"
	case strings.Contains(m, "does not provide all the variables"):
		op = "extract missing URI template variable"
	case strings.Contains(m, "NID is invalid"):
		op = "validate URN"
	case strings.Contains(m, "URN string is invalid"):
		op = "parse URN"
	default:
		t.Fatalf("unrecognized PHP diagnostic %q", m)
	}
	var got *Error
	if !errors.Is(err, kind) || !errors.As(err, &got) || got.Op != op {
		t.Errorf("got error %v, want %s: %v (PHP %s: %s)", err, op, kind, want.Error, want.Message)
	}
}

type fixtureCall struct {
	t    *testing.T
	fn   string
	args map[string]json.RawMessage
}

func fixtureDecode[T any](t *testing.T, raw json.RawMessage) T {
	t.Helper()
	var v T
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&v); err != nil {
		t.Fatalf("decode fixture value %s: %v", raw, err)
	}
	return v
}

func fixtureArg[T any](c fixtureCall, key string) T {
	c.t.Helper()
	if raw, ok := c.args[key]; ok {
		return fixtureDecode[T](c.t, raw)
	}
	var zero T
	return zero
}

func (c fixtureCall) str(key string) string  { return fixtureArg[string](c, key) }
func (c fixtureCall) ptr(key string) *string { return fixtureArg[*string](c, key) }

func fixtureOptional[T any](v *T) []T {
	if v == nil {
		return nil
	}
	return []T{*v}
}

func fixtureList[T any](v []T) []T {
	if v == nil {
		return []T{}
	}
	return v
}

func fixtureOutput[T any](v T, err error) (any, error) { return v, err }

func (c fixtureCall) unknown() (any, error) {
	c.t.Helper()
	c.t.Fatalf("unsupported fixture function %q", c.fn)
	return nil, nil
}

func fixtureAuthority(a AuthorityComponents) map[string]any {
	return map[string]any{"user": a.User, "pass": a.Pass, "host": a.Host, "port": a.Port}
}

func fixtureComponents(c Components) map[string]any {
	out := fixtureAuthority(c.authority())
	out["scheme"], out["path"], out["query"], out["fragment"] = c.Scheme, c.Path, c.Query, c.Fragment
	return out
}

func runURIStringFixture(c fixtureCall) (any, error) {
	raw := c.str("uri")
	switch c.fn {
	case "uri_string.parse":
		v, err := ParseComponents(raw)
		return fixtureComponents(v), err
	case "uri_string.parse_normalized":
		v, err := ParseNormalized(raw)
		return fixtureComponents(v), err
	case "uri_string.parse_authority":
		v, err := ParseAuthority(c.ptr("authority"))
		return fixtureAuthority(v), err
	case "uri_string.build":
		return fixtureOutput(BuildComponents(fixtureArg[Components](c, "components")))
	case "uri_string.build_uri":
		return fixtureOutput(BuildURI(c.ptr("scheme"), c.ptr("authority"), c.str("path"), c.ptr("query"), c.ptr("fragment")))
	case "uri_string.build_authority":
		return fixtureOutput(BuildAuthority(fixtureArg[AuthorityComponents](c, "components")))
	case "uri_string.normalize":
		return fixtureOutput(NormalizeString(raw))
	case "uri_string.normalize_authority":
		return fixtureOutput(NormalizeAuthority(c.ptr("authority")))
	case "uri_string.resolve":
		return fixtureOutput(ResolveString(raw, fixtureOptional(c.ptr("base_uri"))...))
	case "uri_string.remove_dot_segments":
		return RemoveDotSegments(c.str("path")), nil
	case "uri_string.to_iri_string":
		return fixtureOutput(ToIRIString(raw))
	case "uri_string.contains_rfc3986_chars":
		return ContainsRFC3986Chars(raw), nil
	case "uri_string.contains_rfc3987_chars":
		return ContainsRFC3987Chars(raw), nil
	case "uri_string.is_valid_scheme":
		return IsValidScheme(c.str("scheme")), nil
	default:
		return c.unknown()
	}
}

var fixtureEncoders = map[string]func(string) string{
	"encode_user": EncodeUser, "normalize_user": NormalizeUser,
	"encode_password": EncodePassword, "normalize_password": NormalizePassword,
	"encode_userinfo": EncodeUserInfo, "normalize_userinfo": NormalizeUserInfo,
	"encode_path": EncodePath, "normalize_path": NormalizePath,
	"normalize_query": NormalizeQuery, "normalize_fragment": NormalizeFragment,
	"encode_query_or_fragment": EncodeQueryOrFragment, "encode_query_key_value": EncodeQueryKeyValue,
	"decode_unreserved": DecodeUnreserved,
}

var fixtureDecoders = map[string]func(string) (string, error){
	"decode_path": DecodePath, "decode_query": DecodeQuery, "decode_fragment": DecodeFragment,
	"normalize_host": NormalizeHost, "decode_all": DecodeAll, "decode_necessary": DecodeNecessary,
}

var fixtureEncodingChecks = map[string]func(string) bool{
	"is_user_encoded": IsUserEncoded, "is_password_encoded": IsPasswordEncoded,
	"is_userinfo_encoded": IsUserInfoEncoded, "is_path_encoded": IsPathEncoded,
	"is_query_encoded": IsQueryEncoded, "is_fragment_encoded": IsFragmentEncoded,
}

func runEncoderFixture(c fixtureCall) (any, error) {
	fn, ok := strings.CutPrefix(c.fn, "encoder.")
	if !ok {
		return c.unknown()
	}
	v := c.str("value")
	if f := fixtureEncoders[fn]; f != nil {
		return f(v), nil
	}
	if f := fixtureDecoders[fn]; f != nil {
		return fixtureOutput(f(v))
	}
	if f := fixtureEncodingChecks[fn]; f != nil {
		return f(v), nil
	}
	return c.unknown()
}

func fixtureConvertedIP(s string, ok bool) *string {
	if !ok {
		return nil
	}
	return &s
}

type fixtureIPv4 struct {
	IsIPv4      bool    `json:"is_ipv4"`
	Decimal     *string `json:"decimal"`
	Octal       *string `json:"octal"`
	Hexadecimal *string `json:"hexadecimal"`
	SixToFour   *string `json:"ipv6_6to4"`
	Mapped      *string `json:"ipv6_mapped"`
}

func assertFixtureIPv4(t *testing.T, got, want fixtureIPv4) {
	t.Helper()
	// League URI omits octet padding. Require a fixed-width hex value
	// that round-trips to the fixture's decimal address.
	if want.Decimal == nil {
		if got.Hexadecimal != nil {
			t.Errorf("hexadecimal = %q for an invalid IPv4 address", *got.Hexadecimal)
		}
	} else {
		hex := value(got.Hexadecimal)
		decimal, ok := IPv4ToDecimal(hex)
		if len(hex) != 10 || !strings.HasPrefix(hex, "0x") ||
			strings.Trim(hex[2:], "0123456789abcdef") != "" || !ok || decimal != *want.Decimal {
			t.Errorf("hexadecimal = %q, want eight hex digits encoding %q", hex, *want.Decimal)
		}
	}
	got.Hexadecimal, want.Hexadecimal = nil, nil
	if !reflect.DeepEqual(got, want) {
		actual, _ := json.Marshal(got)
		expected, _ := json.Marshal(want)
		t.Errorf("got  %s\nwant %s", actual, expected)
	}
}

func fixtureIDNAErrors(r IDNAResult) []string {
	names := [...]string{
		"EMPTY_LABEL", "LABEL_TOO_LONG", "DOMAIN_NAME_TOO_LONG", "LEADING_HYPHEN", "TRAILING_HYPHEN",
		"HYPHEN_3_4", "LEADING_COMBINING_MARK", "DISALLOWED", "PUNYCODE", "LABEL_HAS_DOT", "INVALID_ACE_LABEL",
		"BIDI", "CONTEXTJ", "CONTEXTO_PUNCTUATION", "CONTEXTO_DIGITS",
	}
	out := []string{}
	for _, issue := range r.Errors() {
		i := -1
		for idx := range names {
			if issue == 1<<idx {
				i = idx
				break
			}
		}
		out = append(out, names[i])
	}
	return out
}

func runHostFixture(c fixtureCall) (any, error) {
	raw := c.str("host")
	switch c.fn {
	case "host.inspect":
		input := c.ptr("host")
		h, err := NewHostRecord(input)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"value": h.Value(), "type": [...]string{"RegisteredName", "Ipv4", "Ipv6", "IpvFuture"}[h.Type()],
			"format": [...]string{"Ascii", "Unicode"}[h.Format()], "ascii": h.ToASCII(), "unicode": h.ToUnicode(),
			"percent_encoded": h.PercentEncoded(), "is_domain": h.IsDomainType(), "is_ipv4": IsIPv4Host(raw),
			"is_ipv6": IsIPv6Host(raw), "is_ipvfuture": IsIPvFutureHost(raw), "is_ip": IsIPHost(raw),
			"is_registered_name": IsRegisteredNameHost(raw), "has_zone_id": h.HasZoneIdentifier(),
			"ip_version": h.IPVersion(), "ip_value": h.IPValue(),
		}, nil
	case "host.is_valid":
		return IsValidHost(raw), nil
	case "idna.to_ascii":
		var options []IDNAOption
		switch c.str("option") {
		case "idna2008", "std3":
			options = []IDNAOption{IDNA2008ASCIIOptions}
		case "transitional":
			options = []IDNAOption{IDNA2008ASCIIOptions &^ IDNANonTransitionalToASCII}
		}
		r := IDNAToASCII(c.str("domain"), options...)
		return map[string]any{"domain": r.Domain(), "has_errors": r.HasErrors(), "errors": fixtureIDNAErrors(r), "transitional_different": r.IsTransitionalDifferent()}, nil
	case "idna.to_unicode":
		r := IDNAToUnicode(c.str("domain"))
		return map[string]any{"domain": r.Domain(), "has_errors": r.HasErrors(), "errors": fixtureIDNAErrors(r), "is_idn": IsIDN(c.str("domain"))}, nil
	case "ipv4.convert":
		return fixtureIPv4{
			IsIPv4:      IsIPv4(raw),
			Decimal:     fixtureConvertedIP(IPv4ToDecimal(raw)),
			Octal:       fixtureConvertedIP(IPv4ToOctal(raw)),
			Hexadecimal: fixtureConvertedIP(IPv4ToHex(raw)),
			SixToFour:   fixtureConvertedIP(IPv4ToIPv66to4(raw)),
			Mapped:      fixtureConvertedIP(IPv4ToIPv6Mapped(raw)),
		}, nil
	case "ipv6.convert":
		return map[string]any{"is_ipv6": IsIPv6(raw), "compress": IPv6Compress(raw), "expand": IPv6Expand(raw), "normalize": IPv6Normalize(raw)}, nil
	case "ipv6.compress_ip":
		return fixtureOutput(IPv6CompressIP(c.str("ip")))
	case "ipv6.expand_ip":
		return fixtureOutput(IPv6ExpandIP(c.str("ip")))
	default:
		return c.unknown()
	}
}

func fixtureQueryConverter(c fixtureCall) (KeyValueConverter, error) {
	var converter KeyValueConverter
	switch c.str("encoding") {
	case "rfc1738":
		converter = RFC1738Query()
	case "form_data":
		converter = FormDataQuery()
	case "":
		if c.fn == "query_string.compose" {
			converter = RFC1738Query()
		} else {
			converter = RFC3986Query()
		}
	default:
		converter = RFC3986Query()
	}
	if sep := c.ptr("separator"); sep != nil {
		return converter.WithSeparator(*sep)
	}
	return converter, nil
}

func fixturePHPMap(v map[string]any) any {
	array := make([]any, len(v))
	for key, child := range v {
		if m, ok := child.(map[string]any); ok {
			child = fixturePHPMap(m)
			v[key] = child
		}
		i, err := strconv.Atoi(key)
		if err == nil && strconv.Itoa(i) == key && i >= 0 && i < len(array) {
			array[i] = child
		}
	}
	for i := range array {
		if _, ok := v[strconv.Itoa(i)]; !ok {
			return v
		}
	}
	return array
}

func runQueryFixture(c fixtureCall) (any, error) {
	converter, err := fixtureQueryConverter(c)
	if err != nil {
		return nil, err
	}
	switch c.fn {
	case "query_string.parse":
		pairs, err := ParseQuery(c.ptr("query"), converter)
		result := make([][2]*string, 0, len(pairs))
		for _, p := range pairs {
			result = append(result, [2]*string{StrPtr(p.Key), p.Value})
		}
		return result, err
	case "query_string.build":
		mode := CoercionNative
		if c.str("coercion") == "ecmascript" {
			mode = CoercionECMAScript
		}
		var pairs []QueryPair
		for _, pair := range fixtureArg[[][2]any](c, "pairs") {
			key, err := mode.Coerce(pair[0])
			if err != nil {
				return nil, err
			}
			val, err := mode.Coerce(pair[1])
			if err != nil {
				return nil, err
			}
			pairs = append(pairs, QueryPair{value(key), val})
		}
		return fixtureOutput(BuildQuery(pairs, converter))
	case "query_string.extract":
		mode := map[string]QueryExtractMode{"native": QueryNative, "lossless": QueryLossless}[c.str("mode")]
		pairs, err := ParseQuery(c.ptr("query"), converter)
		if err != nil {
			return nil, err
		}
		out, err := ConvertQueryPairs(pairs, mode)
		return fixturePHPMap(out), err
	case "query_string.compose":
		mode := map[string]QueryComposeMode{"compatible": ComposeCompatible, "safe": ComposeSafe}[c.str("mode")]
		data := fixtureArg[map[string]any](c, "data")
		if encoding := c.str("encoding"); (encoding == "" || encoding == "rfc1738") && c.ptr("separator") == nil {
			return fixtureOutput(ComposeQuery(data, mode))
		}
		return fixtureOutput(ComposeQueryWithConverter(data, converter, mode))
	default:
		return c.unknown()
	}
}

func fixtureURI(u URI, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	display, err := u.ToDisplayString()
	return map[string]any{
		"string": u.String(), "ascii": u.ToASCIIString(), "unicode": u.ToUnicodeString(), "display": display,
		"scheme": u.Scheme(), "authority": u.Authority(), "userinfo": u.UserInfo(), "username": u.Username(),
		"password": u.Password(), "host": u.Host(), "unicode_host": u.UnicodeHost(), "port": u.Port(),
		"path": u.Path(), "query": u.Query(), "fragment": u.Fragment(), "origin": u.Origin(),
		"components": fixtureComponents(u.ToComponents()),
	}, err
}

type fixtureOperation struct {
	Op    string
	Value json.RawMessage
	User  *string
	Pass  *string
}

func (op fixtureOperation) text(t *testing.T) *string { return fixtureDecode[*string](t, op.Value) }
func (op fixtureOperation) port(t *testing.T) *int    { return fixtureDecode[*int](t, op.Value) }

func modifyFixtureURI(t *testing.T, u URI, op fixtureOperation) (URI, error) {
	switch op.Op {
	case "scheme":
		return u.WithScheme(op.text(t))
	case "userinfo":
		return u.WithUserInfo(op.User, op.Pass)
	case "username":
		return u.WithUsername(op.text(t))
	case "password":
		return u.WithPassword(op.text(t))
	case "host":
		return u.WithHost(op.text(t))
	case "port":
		return u.WithPort(op.port(t))
	case "path":
		return u.WithPath(value(op.text(t)))
	case "query":
		return u.WithQuery(op.text(t))
	case "fragment":
		return u.WithFragment(op.text(t))
	default:
		t.Fatalf("unsupported URI modifier %q", op.Op)
		return URI{}, nil
	}
}

func fixtureURIClassification(u URI) map[string]any {
	return map[string]any{
		"is_absolute": u.IsAbsolute(), "is_opaque": u.IsOpaque(), "is_network_path": u.IsNetworkPath(),
		"is_absolute_path": u.IsAbsolutePath(), "is_relative_path": u.IsRelativePath(), "is_local_file": u.IsLocalFile(),
	}
}

func runURIFixture(c fixtureCall) (any, error) {
	raw := c.str("uri")
	switch c.fn {
	case "uri.new":
		return fixtureURI(Parse(raw))
	case "uri.parse":
		if base := c.ptr("base_uri"); base != nil {
			u, err := ParseWithBase(raw, *base)
			if err != nil {
				return nil, nil
			}
			return fixtureURI(u, nil)
		}
		if u := TryParse(raw); u != nil {
			return fixtureURI(*u, nil)
		}
		return nil, nil
	case "uri.from_components":
		return fixtureURI(FromComponents(fixtureArg[Components](c, "components")))
	case "uri.from_server":
		return fixtureURI(FromServer(fixtureArg[map[string]string](c, "server")))
	case "uri.from_template":
		return fixtureURI(FromTemplate(c.str("template"), fixtureVariables(c, "variables")))
	case "uri.resolve", "uri.relativize":
		u, err := Parse(c.str("base"))
		if err != nil {
			return nil, err
		}
		if c.fn == "uri.resolve" {
			return fixtureURI(u.Resolve(c.str("target")))
		}
		return fixtureURI(u.Relativize(c.str("target")))
	}
	u, err := Parse(raw)
	if err != nil {
		return nil, err
	}
	switch c.fn {
	case "uri.modify":
		for _, op := range fixtureArg[[]fixtureOperation](c, "ops") {
			u, err = modifyFixtureURI(c.t, u, op)
			if err != nil {
				return nil, err
			}
		}
		return fixtureURI(u, nil)
	case "uri.normalize":
		return fixtureURI(u.Normalize())
	case "uri.equals":
		other := c.str("other")
		return map[string]any{
			"exclude_fragment": u.Equals(other, ExcludeFragment), "include_fragment": u.Equals(other, IncludeFragment),
			"same_document": u.IsSameDocument(other),
		}, nil
	case "uri.origin_check":
		other := c.str("other")
		return map[string]any{"origin": u.Origin(), "same_origin": u.IsSameOrigin(other), "cross_origin": u.IsCrossOrigin(other)}, nil
	case "uri.classify":
		out := fixtureURIClassification(u)
		out["is_ipv4_host"], out["is_ipv6_host"], out["is_ipvfuture_host"] = u.IsIPv4Host(), u.IsIPv6Host(), u.IsIPvFutureHost()
		out["is_ip_host"], out["is_registered_name_host"], out["is_domain_host"] = u.IsIPHost(), u.IsRegisteredNameHost(), u.IsDomainHost()
		return out, nil
	default:
		return c.unknown()
	}
}

type fixtureResolution struct {
	raw string
	uri URI
	err error
}

func runResolutionFixture(c fixtureCall) (any, error) {
	if c.fn != "rfc3986.resolve" {
		return c.unknown()
	}
	ref, base := c.str("reference"), c.str("base")
	s, err := ResolveString(ref, base)
	if err != nil {
		return nil, err
	}
	b, err := Parse(base)
	if err != nil {
		return nil, err
	}
	u, err := b.Resolve(ref)
	return fixtureResolution{s, u, err}, nil
}

func fixtureDataRoundtrip(c fixtureCall) (any, error) {
	data, err := base64.StdEncoding.DecodeString(c.str("bytes_base64"))
	if err != nil {
		c.t.Fatal(err)
	}
	dir := c.t.TempDir()
	path, dest := filepath.Join(dir, "source"), filepath.Join(dir, "dest")
	if err := os.WriteFile(path, data, 0600); err != nil {
		c.t.Fatal(err)
	}
	u, err := FromFileContents(path)
	if err != nil {
		return nil, err
	}
	n, err := u.ToFileContents(dest)
	if err != nil {
		return nil, err
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		c.t.Fatal(err)
	}
	return map[string]any{
		"uri": u.String(), "written_bytes": n, "roundtrip_exact": bytes.Equal(got, data),
		"decoded_base64": base64.StdEncoding.EncodeToString(got),
	}, nil
}

func runDataFileFixture(c fixtureCall) (any, error) {
	switch c.fn {
	case "uri.new":
		return fixtureURI(Parse(c.str("uri")))
	case "uri.from_data":
		return fixtureURI(FromData([]byte(c.str("data")), c.str("mimetype"), c.str("parameters")))
	case "uri.data_roundtrip_file":
		return fixtureDataRoundtrip(c)
	}
	var u URI
	var err error
	switch c.fn {
	case "uri.from_unix_path":
		u, err = FromUnixPath(c.str("path"))
	case "uri.from_windows_path":
		u, err = FromWindowsPath(c.str("path"))
	case "uri.from_rfc8089":
		u, err = FromRFC8089(c.str("uri"))
	default:
		return c.unknown()
	}
	if err != nil {
		return nil, err
	}
	out := map[string]any{"uri": u.String(), "rfc8089": u.ToRFC8089(), "is_local_file": u.IsLocalFile()}
	if c.fn != "uri.from_windows_path" {
		out["unix_path"] = u.ToUnixPath()
	}
	if c.fn != "uri.from_unix_path" {
		out["windows_path"] = u.ToWindowsPath()
	}
	return out, nil
}

func fixtureHTTP(h HTTP, err error) (any, error) {
	return map[string]any{
		"string": h.String(), "scheme": h.Scheme(), "authority": h.Authority(), "userinfo": h.UserInfo(),
		"host": h.Host(), "port": h.Port(), "path": h.Path(), "query": h.Query(), "fragment": h.Fragment(),
	}, err
}

func modifyFixtureHTTP(t *testing.T, h HTTP, op fixtureOperation) (HTTP, error) {
	switch op.Op {
	case "scheme":
		return h.WithScheme(value(op.text(t)))
	case "userinfo":
		return h.WithUserInfo(value(op.User), op.Pass)
	case "host":
		return h.WithHost(value(op.text(t)))
	case "port":
		return h.WithPort(op.port(t))
	case "path":
		return h.WithPath(value(op.text(t)))
	case "query":
		return h.WithQuery(value(op.text(t)))
	case "fragment":
		return h.WithFragment(value(op.text(t)))
	default:
		t.Fatalf("unsupported HTTP modifier %q", op.Op)
		return HTTP{}, nil
	}
}

func runHTTPBuilderBaseFixture(c fixtureCall) (any, error) {
	raw := c.str("uri")
	switch c.fn {
	case "http.new":
		return fixtureHTTP(ParseHTTP(raw))
	case "http.factory":
		return fixtureHTTP(HTTPFactory{}.CreateURI(raw))
	case "http.parse":
		if base := c.ptr("base_uri"); base != nil {
			h, err := ParseHTTPWithBase(raw, *base)
			if err != nil {
				return nil, nil
			}
			return fixtureHTTP(h, nil)
		}
		if h := TryParseHTTP(raw); h != nil {
			return fixtureHTTP(*h, nil)
		}
		return nil, nil
	case "http.from_components":
		return fixtureHTTP(HTTPFromComponents(fixtureArg[Components](c, "components")))
	case "http.from_server":
		return fixtureHTTP(HTTPFromServer(fixtureArg[map[string]string](c, "server")))
	case "http.modify":
		h, err := ParseHTTP(raw)
		for _, op := range fixtureArg[[]fixtureOperation](c, "ops") {
			if err != nil {
				break
			}
			h, err = modifyFixtureHTTP(c.t, h, op)
		}
		return fixtureHTTP(h, err)
	case "builder.build":
		b := NewBuilder().Scheme(c.ptr("scheme"))
		if _, ok := c.args["authority"]; ok {
			b.Authority(c.ptr("authority"))
		}
		_, hasUser := c.args["user"]
		_, hasPass := c.args["pass"]
		if hasUser || hasPass {
			b.UserInfo(c.ptr("user"), c.ptr("pass"))
		}
		if _, ok := c.args["host"]; ok {
			b.Host(c.ptr("host"))
		}
		if _, ok := c.args["port"]; ok {
			b.Port(fixtureArg[*int](c, "port"))
		}
		b.Path(c.str("path")).Query(c.ptr("query")).Fragment(c.ptr("fragment"))
		if fixtureArg[bool](c, "reset") {
			b.Reset()
		}
		valid := b.Validate(fixtureOptional(c.ptr("base_uri"))...)
		var u URI
		var err error
		if base := c.ptr("base_uri"); base != nil {
			u, err = b.BuildWithBase(*base)
		} else {
			u, err = b.Build()
		}
		return map[string]any{"valid": valid, "uri": u.String()}, err
	case "base_uri.ops":
		b, err := NewBaseURI(c.str("base"))
		if err != nil {
			return nil, err
		}
		out := fixtureURIClassification(b.GetURI())
		out["string"], out["origin"] = b.GetURIString(), b.Origin()
		out["has_idn"], out["has_ipv4"] = b.HasIDN(), b.HasIPv4()
		out["unix_path"], out["windows_path"], out["rfc8089"] = b.UnixPath(), b.WindowsPath(), b.ToRFC8089()
		if target := c.ptr("target"); target != nil {
			resolved, err := b.Resolve(*target)
			if err != nil {
				return nil, err
			}
			relative, err := b.Relativize(*target)
			if err != nil {
				return nil, err
			}
			out["resolved"], out["relativized"] = resolved.GetURIString(), relative.GetURIString()
			out["is_cross_origin"], out["is_same_document"] = b.IsCrossOrigin(*target), b.IsSameDocument(*target)
		}
		return out, nil
	case "scheme.inspect":
		scheme := UriScheme(c.str("scheme"))
		if !slices.Contains(allSchemes[:], scheme) {
			return map[string]any{"known": false}, nil
		}
		types := map[SchemeType]string{SchemeUnknown: "Unknown", SchemeOpaque: "Opaque", SchemeHierarchical: "Hierarchical"}
		return map[string]any{
			"known": true, "value": scheme, "port": scheme.Port(), "type": types[scheme.Type()], "whatwg_special": scheme.IsWhatWGSpecial(),
		}, nil
	case "scheme.from_port":
		return fixtureList(SchemesForPort(fixtureArg[int](c, "port"))), nil
	default:
		return c.unknown()
	}
}

func fixtureVariables(c fixtureCall, key string) Variables {
	v := Variables{}
	if bytes.Equal(bytes.TrimSpace(c.args[key]), []byte("[]")) {
		return v
	}
	for name, raw := range fixtureArg[map[string]json.RawMessage](c, key) {
		switch raw[0] {
		case '"':
			v[name] = StringValue(fixtureDecode[string](c.t, raw))
		case '[':
			v[name] = ListValue(fixtureDecode[[]string](c.t, raw)...)
		case '{':
			dec := json.NewDecoder(bytes.NewReader(raw))
			if _, err := dec.Token(); err != nil {
				c.t.Fatal(err)
			}
			var pairs []QueryPair
			for dec.More() {
				k, err := dec.Token()
				if err != nil {
					c.t.Fatal(err)
				}
				var val string
				if err := dec.Decode(&val); err != nil {
					c.t.Fatal(err)
				}
				pairs = append(pairs, QueryPair{k.(string), &val})
			}
			v[name] = AssocValue(pairs...)
		default:
			c.t.Fatalf("unsupported fixture variable %q: %s", name, raw)
		}
	}
	return v
}

func fixtureVariableOutput(v TemplateValue) any {
	if list := v.List(); list != nil {
		return list
	}
	if assoc := v.Association(); assoc != nil {
		out := make(map[string]any, len(assoc))
		for _, pair := range assoc {
			out[pair.Key] = pair.Value
		}
		return fixturePHPMap(out)
	}
	return v.Scalar()
}

type fixtureGetter struct {
	Name, Type, Component string
	Default               json.RawMessage
}

func fixtureDefault[T any](c fixtureCall, g fixtureGetter) []T {
	if g.Default == nil {
		return nil
	}
	return fixtureOptional(fixtureDecode[*T](c.t, g.Default))
}

type scalarFixtureGetters interface {
	String(string, ...string) *string
	Integer(string, ...int) *int
	Float(string, ...float64) *float64
	Boolean(string, ...bool) *bool
}

func fixtureTypedGetter(c fixtureCall, r scalarFixtureGetters, g fixtureGetter) any {
	switch g.Type {
	case "string":
		return r.String(g.Name, fixtureDefault[string](c, g)...)
	case "integer":
		return r.Integer(g.Name, fixtureDefault[int](c, g)...)
	case "float":
		return r.Float(g.Name, fixtureDefault[float64](c, g)...)
	case "boolean":
		return r.Boolean(g.Name, fixtureDefault[bool](c, g)...)
	}
	if e, ok := r.(ExtractionResult); ok {
		switch g.Type {
		case "host":
			return e.Host(g.Name, fixtureDefault[string](c, g)...)
		case "strings":
			return e.Strings(g.Name, fixtureDefault[string](c, g)...)
		case "integers":
			return e.Integers(g.Name, fixtureDefault[int](c, g)...)
		case "floats":
			return e.Floats(g.Name, fixtureDefault[float64](c, g)...)
		case "booleans":
			return e.Booleans(g.Name, fixtureDefault[bool](c, g)...)
		}
	}
	c.t.Fatalf("unsupported typed getter %q", g.Type)
	return nil
}

func runTemplateFixture(c fixtureCall) (any, error) {
	tpl, err := ParseTemplate(c.str("template"), fixtureVariables(c, "defaults"))
	if err != nil {
		return nil, err
	}
	switch c.fn {
	case "template.expand":
		var u URI
		vars := fixtureVariables(c, "variables")
		base, strict := c.ptr("base_uri"), fixtureArg[bool](c, "strict")
		switch {
		case base != nil && strict:
			u, err = tpl.ExpandOrFailWithBase(vars, *base)
		case base != nil:
			u, err = tpl.ExpandWithBase(vars, *base)
		case strict:
			u, err = tpl.ExpandOrFail(vars)
		default:
			u, err = tpl.Expand(vars)
		}
		return map[string]any{"expanded": u.String(), "variable_names": fixtureList(tpl.VariableNames()), "has_variable": tpl.HasVariable()}, err
	case "template.extract", "template.extract_typed":
		input := c.str("uri")
		var result ExtractionResult
		if fixtureArg[bool](c, "strict") {
			result, err = tpl.ExtractOrFail(input)
		} else {
			result, err = tpl.Extract(input)
		}
		if err != nil {
			return nil, err
		}
		if c.fn == "template.extract_typed" {
			out := map[string]any{}
			for _, g := range fixtureArg[[]fixtureGetter](c, "getters") {
				out[g.Name] = fixtureTypedGetter(c, result, g)
			}
			return out, nil
		}
		variables := map[string]any{}
		for k, v := range result.Variables() {
			variables[k] = fixtureVariableOutput(v)
		}
		reasonNames := map[ExtractionErrorReason]string{
			LiteralMismatch: "LiteralMismatch", UndeterminedDelimiter: "UndeterminedDelimiter", MissingVariables: "MissingVariables",
		}
		reasons := []string{}
		for _, reason := range result.Reasons() {
			reasons = append(reasons, reasonNames[reason])
		}
		return map[string]any{
			"matched": tpl.Match(input), "successful": result.IsSuccessful(), "variables": fixturePHPMap(variables),
			"names": fixtureList(result.Names()), "missing_names": fixtureList(result.MissingNames()), "reasons": reasons,
		}, nil
	default:
		return c.unknown()
	}
}

func fixtureURN(u URN, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	display, err := u.ToDisplayString()
	parts := map[string]any{}
	v := u.ToComponents()
	for _, key := range []string{"scheme", "nid", "nss", "r_component", "q_component", "f_component"} {
		parts[key] = v[key].Scalar()
	}
	return map[string]any{
		"string": u.String(), "rfc2141": u.ToRFC2141(), "display": display, "nid": u.NID(), "nss": u.NSS(),
		"r_component": u.RComponent(), "q_component": u.QComponent(), "f_component": u.FComponent(),
		"has_r": u.HasRComponent(), "has_q": u.HasQComponent(), "has_f": u.HasFComponent(),
		"has_optional": u.HasOptionalComponent(), "components": parts,
	}, err
}

func modifyFixtureURN(t *testing.T, u URN, op fixtureOperation) (URN, error) {
	p := op.text(t)
	switch op.Op {
	case "nid":
		return u.WithNID(value(p))
	case "nss":
		return u.WithNSS(value(p))
	case "r":
		return u.WithRComponent(p)
	case "q":
		return u.WithQComponent(p)
	case "f":
		return u.WithFComponent(p)
	default:
		t.Fatalf("unsupported URN modifier %q", op.Op)
		return URN{}, nil
	}
}

func runURNFixture(c fixtureCall) (any, error) {
	raw := c.str("urn")
	switch c.fn {
	case "urn.parse":
		if u := TryParseURN(raw); u != nil {
			return fixtureURN(*u, nil)
		}
		return nil, nil
	case "urn.from_components":
		return fixtureURN(URNFromComponents(fixtureArg[Components](c, "components")))
	case "urn.from_rfc2141":
		return fixtureURN(URNFromRFC2141(c.str("nid"), c.str("nss")))
	}
	u, err := ParseURN(raw)
	if err != nil {
		return nil, err
	}
	switch c.fn {
	case "urn.new":
		return fixtureURN(u, nil)
	case "urn.modify":
		for _, op := range fixtureArg[[]fixtureOperation](c, "ops") {
			u, err = modifyFixtureURN(c.t, u, op)
			if err != nil {
				return nil, err
			}
		}
		return fixtureURN(u, nil)
	case "urn.normalize":
		return fixtureURN(u.Normalize(), nil)
	case "urn.equals":
		other := c.str("other")
		return map[string]bool{"exclude_components": u.Equals(other, ExcludeComponents), "include_components": u.Equals(other, IncludeComponents)}, nil
	case "urn.resolve":
		resolved, err := u.Resolve(fixtureOptional(c.ptr("template"))...)
		return resolved.String(), err
	default:
		return c.unknown()
	}
}

func fixturePatternVars(r *PatternResult, component string) any {
	if r == nil {
		return nil
	}
	out := map[string]any{}
	for k, v := range r.Components[component].Variables() {
		out[k] = v
	}
	return fixturePHPMap(out)
}

func runPatternFixture(c fixtureCall) (any, error) {
	var b *URLPatternBuilder
	var p URLPattern
	var err error
	mode := CaseSensitive
	if fixtureArg[bool](c, "case_insensitive") {
		mode = CaseInsensitive
	}
	var kind PatternType
	if c.fn == "url_pattern.builder" {
		if from := c.ptr("from"); from != nil {
			b, err = URLPatternBuilderFrom(*from, fixtureOptional(c.ptr("base_url"))...)
		} else {
			b = NewURLPatternBuilder()
		}
		if err != nil {
			return nil, err
		}
		setters := []func(string) *URLPatternBuilder{b.Scheme, b.Username, b.Password, b.Host, b.Port, b.Path, b.Query, b.Fragment}
		for i, name := range patternNames {
			if v := c.ptr(name); v != nil {
				setters[i](*v)
			}
		}
		if _, ok := c.args["set_base_url"]; ok {
			b.BaseURL(c.ptr("set_base_url"))
		}
		kind = map[string]PatternType{"absolute": PatternAbsolute, "relative": PatternRelative}[c.str("type")]
		p, err = b.build(mode, kind)
	} else if mode == CaseSensitive {
		p, err = ParseURLPattern(c.str("pattern"), fixtureOptional(c.ptr("base_url"))...)
	} else {
		b, err = URLPatternBuilderFrom(c.str("pattern"), fixtureOptional(c.ptr("base_url"))...)
		if err == nil {
			p, err = b.Build(mode)
		}
	}
	if err != nil {
		return nil, err
	}
	input := c.str("input")
	result, err := p.Extract(input)
	if err != nil {
		return nil, err
	}
	switch c.fn {
	case "url_pattern.match_extract":
		out := map[string]any{"matched": p.Match(input), "has_variable": p.HasVariable(), "extracted": nil}
		if result != nil {
			out["has_value"] = result.HasValue()
			parts := map[string]any{}
			for _, name := range patternNames {
				parts[name] = fixturePatternVars(result, name)
			}
			out["extracted"] = parts
		}
		return out, nil
	case "url_pattern.typed":
		out := map[string]any{"matched": result != nil}
		if result != nil {
			for _, g := range fixtureArg[[]fixtureGetter](c, "getters") {
				out[g.Component+"."+g.Name] = fixtureTypedGetter(c, result.Components[g.Component], g)
			}
		}
		return out, nil
	case "url_pattern.builder":
		return map[string]any{
			"valid": b.Validate(kind), "type": map[PatternType]string{PatternAbsolute: "Absolute", PatternRelative: "Relative"}[p.Type()],
			"has_variable": p.HasVariable(), "matched": p.Match(input), "path_vars": fixturePatternVars(result, "path"),
			"host_vars": fixturePatternVars(result, "host"), "query_vars": fixturePatternVars(result, "query"),
		}, nil
	default:
		return c.unknown()
	}
}
