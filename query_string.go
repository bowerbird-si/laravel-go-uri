// Ported from league/uri-interfaces 7.10.1 (MIT).
package uri

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

// QueryPair is an ordered query element. PHP equivalent: League\Uri\QueryString's key/value tuple.
type QueryPair struct {
	// Key is the decoded name. PHP equivalent: the tuple's first element.
	Key string
	// Value is nil for a name with no equals delimiter. PHP equivalent: the tuple's second element.
	Value *string
}

// QueryExtractMode configures query extraction. PHP equivalent: League\Uri\QueryExtractMode.
type QueryExtractMode uint8

const (
	// QueryUnmangled preserves key spelling. PHP equivalent: League\Uri\QueryExtractMode::Unmangled.
	QueryUnmangled QueryExtractMode = iota
	// QueryNative applies PHP variable-name mangling. PHP equivalent: League\Uri\QueryExtractMode::Native.
	QueryNative
	// QueryLossless preserves missing values. PHP equivalent: League\Uri\QueryExtractMode::LossLess.
	QueryLossless
)

// QueryComposeMode configures query composition. PHP equivalent: League\Uri\QueryComposeMode.
type QueryComposeMode uint8

const (
	// ComposeNative uses native scalar conversion. PHP equivalent: League\Uri\QueryComposeMode::Native.
	ComposeNative QueryComposeMode = iota
	// ComposeSafe restricts inputs to scalar values and containers. PHP equivalent: League\Uri\QueryComposeMode::Safe.
	ComposeSafe
	// ComposeCompatible skips unsupported values. PHP equivalent: League\Uri\QueryComposeMode::Compatible.
	ComposeCompatible
	// ComposeEnumLenient skips unsupported values. PHP equivalent: League\Uri\QueryComposeMode::EnumLenient.
	ComposeEnumLenient
	// ComposeEnumCompatible rejects unsupported values. PHP equivalent: League\Uri\QueryComposeMode::EnumCompatible.
	ComposeEnumCompatible
)

// StringCoercionMode controls scalar-to-string conversion. PHP equivalent: League\Uri\StringCoercionMode.
type StringCoercionMode uint8

const (
	// CoercionNative uses PHP scalar spellings. PHP equivalent: League\Uri\StringCoercionMode::Native.
	CoercionNative StringCoercionMode = iota
	// CoercionECMAScript uses ECMAScript boolean spellings. PHP equivalent: League\Uri\StringCoercionMode::Ecmascript.
	CoercionECMAScript
)

// Coerce converts a supported scalar. PHP equivalent: League\Uri\StringCoercionMode::coerce.
func (m StringCoercionMode) Coerce(v any) (*string, error) {
	return m.coerce(v, 0)
}

// IsCoercible reports whether a value has a string conversion. PHP equivalent: League\Uri\StringCoercionMode::isCoercible.
func (m StringCoercionMode) IsCoercible(v any) bool {
	_, err := m.Coerce(v)
	return err == nil
}

func (m StringCoercionMode) coerce(v any, depth int) (*string, error) {
	if depth > queryDepthLimit {
		return nil, failure("coerce query value", ErrLimitExceeded)
	}
	switch x := v.(type) {
	case nil:
		if m == CoercionECMAScript {
			return StrPtr("null"), nil
		}
		return nil, nil
	case string:
		return &x, nil
	case *string:
		return clonePtr(x), nil
	case bool:
		if m == CoercionECMAScript {
			return StrPtr(strconv.FormatBool(x)), nil
		}
		if x {
			return StrPtr("1"), nil
		}
		return StrPtr("0"), nil
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return StrPtr(fmt.Sprint(x)), nil
	case float32:
		return StrPtr(m.formatFloat(float64(x), 32)), nil
	case float64:
		return StrPtr(m.formatFloat(x, 64)), nil
	case time.Time:
		if m == CoercionECMAScript {
			return StrPtr(x.Format(time.RFC1123Z)), nil
		}
	case []string:
		if m == CoercionECMAScript {
			return StrPtr(strings.Join(x, ",")), nil
		}
	case []any:
		if m == CoercionECMAScript {
			items := make([]string, len(x))
			for i, item := range x {
				if item == nil {
					continue
				}
				s, err := m.coerce(item, depth+1)
				if err != nil {
					return nil, err
				}
				items[i] = value(s)
			}
			return StrPtr(strings.Join(items, ",")), nil
		}
	case fmt.Stringer:
		return StrPtr(x.String()), nil
	default:
		if m == CoercionECMAScript {
			return StrPtr("[object Object]"), nil
		}
	}
	return nil, failure("coerce query value", ErrInvalidArgument)
}

func (m StringCoercionMode) formatFloat(x float64, bits int) string {
	switch {
	case math.IsNaN(x):
		if m == CoercionECMAScript {
			return "NaN"
		}
		return "NAN"
	case math.IsInf(x, 1):
		if m == CoercionECMAScript {
			return "Infinity"
		}
		return "INF"
	case math.IsInf(x, -1):
		if m == CoercionECMAScript {
			return "-Infinity"
		}
		return "-INF"
	default:
		return strconv.FormatFloat(x, 'g', -1, bits)
	}
}

// KeyValueConverter describes query separators and escape substitutions. PHP equivalent: League\Uri\KeyValuePair\Converter.
type KeyValueConverter struct {
	separator string
	mapping   map[string]string
}

// NewKeyValueConverter creates a converter with no escape substitutions. PHP equivalent: League\Uri\KeyValuePair\Converter::new.
func NewKeyValueConverter(separator string) (KeyValueConverter, error) {
	return KeyValueConverter{}.WithSeparator(separator)
}

// RFC3986Query creates the default query converter. PHP equivalent: League\Uri\KeyValuePair\Converter::fromRFC3986.
func RFC3986Query() KeyValueConverter { return KeyValueConverter{separator: "&"} }

// RFC1738Query creates a plus-for-space query converter. PHP equivalent: League\Uri\KeyValuePair\Converter::fromRFC1738.
func RFC1738Query() KeyValueConverter {
	return RFC3986Query().WithEncodingMap(map[string]string{"%20": "+"})
}

// FormDataQuery creates a WHATWG form converter. PHP equivalent: League\Uri\KeyValuePair\Converter::fromFormData.
func FormDataQuery() KeyValueConverter {
	return RFC3986Query().WithEncodingMap(map[string]string{"%20": "+", "%2A": "*"})
}

// Separator returns the query pair delimiter. PHP equivalent: League\Uri\KeyValuePair\Converter::separator.
func (c KeyValueConverter) Separator() string {
	if c.separator == "" {
		return "&"
	}
	return c.separator
}

// EncodingMap copies the escape substitutions. PHP equivalent: League\Uri\KeyValuePair\Converter::encodingMap.
func (c KeyValueConverter) EncodingMap() map[string]string {
	m := make(map[string]string, len(c.mapping))
	for k, v := range c.mapping {
		m[k] = v
	}
	return m
}

// WithSeparator returns a converter with a different delimiter. PHP equivalent: League\Uri\KeyValuePair\Converter::withSeparator.
func (c KeyValueConverter) WithSeparator(separator string) (KeyValueConverter, error) {
	if separator == "" || hasControl(separator) {
		return KeyValueConverter{}, failure("configure query separator", ErrInvalidArgument)
	}
	c.separator = separator
	return c, nil
}

// WithEncodingMap returns a converter with new substitutions. PHP equivalent: League\Uri\KeyValuePair\Converter::withEncodingMap.
func (c KeyValueConverter) WithEncodingMap(mapping map[string]string) KeyValueConverter {
	c.mapping = mapping
	c.mapping = c.EncodingMap()
	return c
}

func (c KeyValueConverter) substitute(s string, reverse bool) string {
	keys := make([]string, 0, len(c.mapping))
	for k := range c.mapping {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	pairs := make([]string, 0, len(keys)*2)
	for _, k := range keys {
		x, y := k, c.mapping[k]
		if reverse {
			x, y = y, x
		}
		if x != "" {
			pairs = append(pairs, x, y)
		}
	}
	return strings.NewReplacer(pairs...).Replace(s)
}

// ToPairs splits a query string into encoded pairs. PHP equivalent: League\Uri\KeyValuePair\Converter::toPairs.
func (c KeyValueConverter) ToPairs(query *string) ([]QueryPair, error) {
	if query == nil {
		return nil, nil
	}
	if hasControl(*query) {
		return nil, failure("parse query", ErrSyntax)
	}
	var pairs []QueryPair
	for raw := range strings.SplitSeq(c.substitute(*query, true), c.Separator()) {
		k, v, hasValue := strings.Cut(raw, "=")
		p := QueryPair{Key: k}
		if hasValue {
			p.Value = &v
		}
		pairs = append(pairs, p)
	}
	return pairs, nil
}

// ToValue joins encoded query pairs. PHP equivalent: League\Uri\KeyValuePair\Converter::toValue.
func (c KeyValueConverter) ToValue(pairs []QueryPair) (*string, error) {
	if len(pairs) == 0 {
		return nil, nil
	}
	var b strings.Builder
	for i, p := range pairs {
		if hasControl(p.Key) || hasControl(value(p.Value)) {
			return nil, failure("build query", ErrSyntax)
		}
		if i > 0 {
			b.WriteString(c.Separator())
		}
		b.WriteString(p.Key)
		if p.Value != nil {
			b.WriteByte('=')
			b.WriteString(*p.Value)
		}
	}
	s := c.substitute(b.String(), false)
	if hasControl(s) {
		return nil, failure("build query", ErrSyntax)
	}
	return &s, nil
}

func queryConverter(converters []KeyValueConverter) KeyValueConverter {
	if len(converters) > 0 {
		return converters[0]
	}
	return RFC3986Query()
}

// ParseQuery parses ordered decoded pairs, retaining duplicates and empty values. PHP equivalent: League\Uri\QueryString::parse.
func ParseQuery(query *string, converters ...KeyValueConverter) ([]QueryPair, error) {
	pairs, err := queryConverter(converters).ToPairs(query)
	if err != nil {
		return nil, err
	}
	for i, p := range pairs {
		k, err := DecodeAll(p.Key)
		if err != nil {
			return nil, err
		}
		pairs[i].Key = k
		if p.Value != nil {
			v, err := DecodeAll(*p.Value)
			if err != nil {
				return nil, err
			}
			pairs[i].Value = &v
		}
	}
	return pairs, nil
}

// BuildQuery serializes an ordered list of decoded pairs. PHP equivalent: League\Uri\QueryString::build.
func BuildQuery(pairs []QueryPair, converters ...KeyValueConverter) (*string, error) {
	encoded := make([]QueryPair, len(pairs))
	for i, p := range pairs {
		if hasControl(p.Key) || hasControl(value(p.Value)) {
			return nil, failure("build query", ErrSyntax)
		}
		encoded[i] = QueryPair{Key: EncodeQueryKeyValue(p.Key), Value: mapString(p.Value, EncodeQueryKeyValue)}
	}
	return queryConverter(converters).ToValue(encoded)
}

const queryDepthLimit = 64

// ExtractQuery parses a query into nested maps using PHP bracket syntax. PHP equivalent: League\Uri\QueryString::extract.
func ExtractQuery(query *string, modes ...QueryExtractMode) (map[string]any, error) {
	mode := QueryUnmangled
	if len(modes) > 0 {
		mode = modes[0]
	}
	var converters []KeyValueConverter
	if mode == QueryNative {
		converters = append(converters, RFC1738Query())
	}
	pairs, err := ParseQuery(query, converters...)
	if err != nil {
		return nil, err
	}
	return ConvertQueryPairs(pairs, mode)
}

func queryKey(key string) ([]string, error) {
	if strings.Count(key, "[") > queryDepthLimit {
		return nil, failure("extract query", ErrLimitExceeded)
	}
	first := strings.IndexByte(key, '[')
	if first < 0 || !strings.Contains(key[first:], "]") {
		return []string{key}, nil
	}
	root := key[:first]
	if root == "" {
		root = "0"
	}
	segments := []string{root}
	key = key[first:]
	for strings.HasPrefix(key, "[") {
		segment, rest, found := strings.Cut(key[1:], "]")
		if !found {
			break
		}
		segments = append(segments, segment)
		key = rest
	}
	return segments, nil
}

type queryArray struct {
	values map[string]any
	next   uint64
}

func (a *queryArray) index(key string, appendKey bool) string {
	if key == "" && appendKey {
		key = strconv.FormatUint(a.next, 10)
		a.next++
		return key
	}
	if n, err := strconv.ParseUint(key, 10, 63); err == nil && strconv.FormatUint(n, 10) == key && n >= a.next {
		a.next = n + 1
	}
	return key
}

func (a *queryArray) plain() map[string]any {
	for k, v := range a.values {
		if child, ok := v.(*queryArray); ok {
			a.values[k] = child.plain()
		}
	}
	return a.values
}

// ConvertQueryPairs interprets bracketed keys in decoded pairs. PHP equivalent: League\Uri\QueryString::convert.
func ConvertQueryPairs(pairs []QueryPair, modes ...QueryExtractMode) (map[string]any, error) {
	mode := QueryUnmangled
	if len(modes) > 0 {
		mode = modes[0]
	}
	root := &queryArray{values: map[string]any{}}
	for _, p := range pairs {
		if hasControl(p.Key) || hasControl(value(p.Value)) {
			return nil, failure("extract query", ErrSyntax)
		}
		if p.Key == "" {
			continue
		}
		segments, err := queryKey(p.Key)
		if err != nil {
			return nil, err
		}
		if mode == QueryNative {
			segments[0] = strings.NewReplacer(".", "_", " ", "_", "[", "_").Replace(strings.TrimLeft(segments[0], " "))
		}
		current := root
		for i, seg := range segments {
			seg = current.index(seg, i > 0)
			if i == len(segments)-1 {
				if p.Value == nil && mode == QueryLossless {
					current.values[seg] = nil
				} else {
					current.values[seg] = value(p.Value)
				}
				break
			}
			child, ok := current.values[seg].(*queryArray)
			if !ok {
				child = &queryArray{values: map[string]any{}}
				current.values[seg] = child
			}
			current = child
		}
	}
	return root.plain(), nil
}

// ComposeQuery serializes nested string-keyed maps and lists as bracketed query pairs. PHP equivalent: League\Uri\QueryString::compose.
func ComposeQuery(data map[string]any, modes ...QueryComposeMode) (*string, error) {
	return ComposeQueryWithConverter(data, RFC1738Query(), modes...)
}

// ComposeQueryWithConverter serializes nested data with the selected query encoding.
// PHP equivalent: QueryString::compose with an explicit separator and encoding.
//
// ComposeQueryWithConverter(data, RFC1738Query()) encodes spaces as plus signs.
func ComposeQueryWithConverter(data map[string]any, converter KeyValueConverter, modes ...QueryComposeMode) (*string, error) {
	mode := ComposeNative
	if len(modes) > 0 {
		mode = modes[0]
	}
	var pairs []QueryPair
	if err := composeQuery(&pairs, "", data, 0, mode); err != nil {
		return nil, err
	}
	return BuildQuery(pairs, converter)
}

func composeQuery(pairs *[]QueryPair, key string, data any, depth int, mode QueryComposeMode) error {
	if depth > queryDepthLimit {
		return failure("compose query", ErrLimitExceeded)
	}
	child := func(k string, v any) error {
		if depth > 0 {
			k = key + "[" + k + "]"
		}
		return composeQuery(pairs, k, v, depth+1, mode)
	}
	switch x := data.(type) {
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			if err := child(k, x[k]); err != nil {
				return err
			}
		}
	case []any:
		for i, v := range x {
			index := strconv.Itoa(i)
			if mode == ComposeSafe {
				index = ""
			}
			if err := child(index, v); err != nil {
				return err
			}
		}
	case []string:
		for i, v := range x {
			index := strconv.Itoa(i)
			if mode == ComposeSafe {
				index = ""
			}
			if err := child(index, v); err != nil {
				return err
			}
		}
	case nil:
		if mode == ComposeSafe {
			*pairs = append(*pairs, QueryPair{Key: key})
		}
	default:
		if _, ok := data.(fmt.Stringer); mode == ComposeSafe && ok {
			return failure("compose query", ErrInvalidArgument)
		}
		v, err := CoercionNative.Coerce(data)
		if err != nil {
			if mode == ComposeCompatible || mode == ComposeEnumLenient {
				return nil
			}
			return err
		}
		*pairs = append(*pairs, QueryPair{Key: key, Value: v})
	}
	return nil
}
