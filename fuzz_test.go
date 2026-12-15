package uri

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func FuzzParse(f *testing.F) {
	f.Add("https://u:p@example.test:443/a?b#c")
	f.Add("///example.test")
	f.Add("data:,hi")
	f.Fuzz(func(t *testing.T, s string) {
		u, err := Parse(s)
		if err != nil {
			return
		}
		v, err := Parse(u.String())
		if err != nil || v.String() != u.String() {
			t.Fatalf("unstable serialization of %q: %q, %v", s, u, err)
		}
	})
}

func FuzzParseComponents(f *testing.F) {
	f.Add("scheme://:@[fe80::1%25eth0]:/#")
	f.Add("/a?x#y")
	f.Fuzz(func(t *testing.T, s string) {
		c, err := ParseComponents(s)
		if err != nil {
			return
		}
		output, err := BuildComponents(c)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ParseComponents(output); err != nil {
			t.Fatal(err)
		}
	})
}

func FuzzNormalize(f *testing.F) {
	f.Add("HTTPS://EXAMPLE.test/%7e/%2E%2e//x")
	f.Add("/.//authority.test")
	f.Fuzz(func(t *testing.T, s string) {
		a, err := NormalizeString(s)
		if err != nil {
			return
		}
		b, err := NormalizeString(a)
		if err != nil || a != b {
			t.Fatalf("unstable normalized URI %q -> %q (%v)", a, b, err)
		}
	})
}

func FuzzHostRecord(f *testing.F) {
	f.Add("faß.example")
	f.Add("[febf::1%25zone]")
	f.Add("127%2e0%2e0%2e1")
	f.Fuzz(func(t *testing.T, s string) {
		h := ParseHostRecord(&s)
		if h == nil {
			return
		}
		if !IsValidHost(value(h.ToASCII())) {
			t.Fatal("invalid ASCII serialization")
		}
		_ = h.IPValue()
		_ = h.PercentEncoded()
	})
}

func FuzzIPv4ToDecimal(f *testing.F) {
	f.Add("0x7f000001")
	f.Add("192.0.2.1")
	f.Add("1.2.3.256")
	f.Add("0xffffffffffffffff")
	f.Fuzz(func(t *testing.T, s string) {
		decimal, ok := IPv4ToDecimal(s)
		if !ok {
			return
		}
		if !IsIPv4Host(decimal) {
			t.Fatalf("invalid IPv4 result %q", decimal)
		}
		for _, convert := range []func(string) (string, bool){IPv4ToHex, IPv4ToOctal} {
			encoded, ok := convert(decimal)
			got, valid := IPv4ToDecimal(encoded)
			if !ok || !valid || got != decimal {
				t.Fatalf("IPv4 round trip %q -> %q -> %q", decimal, encoded, got)
			}
		}
	})
}

func FuzzParseURN(f *testing.F) {
	f.Add("urn:example:a123?+r?=q#f")
	f.Add("urn:isbn:9780131103627")
	f.Fuzz(func(t *testing.T, s string) {
		u, err := ParseURN(s)
		if err != nil {
			return
		}
		n := u.Normalize()
		if _, err := ParseURN(n.String()); err != nil {
			t.Fatal(err)
		}
	})
}

func FuzzTemplateExpandExtract(f *testing.F) {
	f.Add("x{/value}{?key}", "a/b", "a&b")
	f.Add("{+value}/{key}", "x%20y", "X")
	f.Fuzz(func(t *testing.T, notation, s, v string) {
		if len(notation) > 4096 || len(s)+len(v) > 4096 {
			t.Skip()
		}
		tmpl, err := ParseTemplate(notation)
		if err != nil {
			return
		}
		out, err := tmpl.ExpandString(Variables{"value": StringValue(s), "key": StringValue(v)})
		if err != nil {
			return
		}
		result, err := tmpl.Extract(out)
		if err == nil && result.IsSuccessful() {
			_, _ = tmpl.ExpandString(result.Variables())
		}
	})
}

func FuzzTemplateExtract(f *testing.F) {
	f.Add("{x}{/y}", "a/b")
	f.Add("{?key*}", "?key=one&key=two")
	f.Add("{a}{/b}", strings.Repeat("a", 24)+"/"+strings.Repeat("b", 75_000))
	f.Add("{id}", strings.Repeat("x", maxExtractInputBytes+1))
	f.Fuzz(func(t *testing.T, notation, input string) {
		if len(notation) > maxExtractInputBytes {
			t.Skip()
		}
		tmpl, err := ParseTemplate(notation)
		if err != nil {
			return
		}
		result, err := tmpl.Extract(input)
		if len(input) > maxExtractInputBytes || len(tmpl.tokens) > 512 {
			if !errors.Is(err, ErrLimitExceeded) {
				t.Fatalf("oversized extraction returned %v", err)
			}
		}
		if err != nil && (result.IsSuccessful() || !errors.Is(err, ErrLimitExceeded) && !errors.Is(err, ErrSyntax)) {
			t.Fatalf("invalid extraction result for error %v", err)
		}
	})
}

func FuzzDataURI(f *testing.F) {
	f.Add([]byte("hello world"), "data:,hello%20world")
	f.Add([]byte{0xff, 0x00, '%'}, "data:application/octet-stream;base64,/wAl")
	f.Fuzz(func(t *testing.T, payload []byte, raw string) {
		if len(payload) > 64<<10 || len(raw) > 64<<10 {
			t.Skip()
		}
		u, err := FromData(payload)
		if err != nil {
			t.Fatal(err)
		}
		checkDataURIRoundTrip(t, u, payload)

		if u, err := Parse(raw); err == nil && value(u.Scheme()) == "data" {
			want, err := u.DataBytes()
			if err != nil {
				t.Fatal(err)
			}
			checkDataURIRoundTrip(t, u, want)
		}
	})
}

func checkDataURIRoundTrip(t *testing.T, u URI, want []byte) {
	t.Helper()
	v, err := Parse(u.String())
	if err != nil || v.String() != u.String() {
		t.Fatalf("data URI serialization changed: %q, %v", v, err)
	}
	data, err := v.DataBytes()
	if err != nil || !bytes.Equal(data, want) {
		t.Fatalf("data payload changed: %x, %v", data, err)
	}
	var out bytes.Buffer
	n, err := v.WriteDataTo(&out)
	if err != nil || n != len(want) || !bytes.Equal(out.Bytes(), want) {
		t.Fatalf("data stream changed: wrote %d bytes, %v", n, err)
	}
}

func FuzzURLPattern(f *testing.F) {
	f.Add("https://example.test/:id(\\d+)", "https://example.test/123")
	f.Add("/book/:id?", "/book")
	f.Fuzz(func(t *testing.T, notation, input string) {
		b, err := URLPatternBuilderFrom(notation)
		if err != nil {
			return
		}
		p, err := b.Build()
		if err == nil {
			_, _ = p.Extract(input)
		}
	})
}

func FuzzQueryString(f *testing.F) {
	f.Add("a[x][]=1&a[x][]=2&flag&empty=")
	f.Add("a" + strings.Repeat("[x]", 65) + "=y")
	f.Fuzz(func(t *testing.T, s string) {
		p, err := ParseQuery(&s)
		if err != nil {
			return
		}
		encoded, err := BuildQuery(p)
		if err != nil {
			t.Fatal(err)
		}
		roundtrip, err := ParseQuery(encoded)
		if err != nil || len(roundtrip) != len(p) {
			t.Fatal("query round trip")
		}
		for i := range p {
			if p[i].Key != roundtrip[i].Key || !equalPtr(p[i].Value, roundtrip[i].Value) {
				t.Fatal("query pair changed")
			}
		}
		_, _ = ExtractQuery(&s)
	})
}
