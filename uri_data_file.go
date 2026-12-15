// Ported from league/uri 7.10.1 (MIT).
package uri

import (
	"encoding/base64"
	"io"
	"mime"
	"net/http"
	"net/netip"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var mediaType = regexp.MustCompile("^[A-Za-z0-9_]+/[-.+A-Za-z0-9_]+$")

func formatDataPath(path string) (string, error) {
	if path == "" {
		return "text/plain;charset=us-ascii,", nil
	}
	meta, body, ok := strings.Cut(path, ",")
	err := failure("validate data URI", ErrSyntax)
	if !ok || nonASCII(path) {
		return "", err
	}
	typ, params, _ := strings.Cut(meta, ";")
	if typ == "" {
		typ = "text/plain"
	}
	if params == "" {
		params = "charset=us-ascii"
	}
	if !mediaType.MatchString(typ) {
		return "", err
	}
	parts := strings.Split(params, ";")
	for i, p := range parts {
		if p == "" {
			continue
		}
		if strings.EqualFold(p, "base64") && i == len(parts)-1 {
			bodyBytes, decodeErr := base64.StdEncoding.Strict().DecodeString(body)
			if decodeErr != nil || base64.StdEncoding.EncodeToString(bodyBytes) != body {
				return "", err
			}
			continue
		}
		k, _, found := strings.Cut(p, "=")
		if !found || strings.Count(p, "=") != 1 || strings.EqualFold(k, "base64") {
			return "", err
		}
	}
	return typ + ";" + params + "," + body, nil
}

// FromData constructs a data URI from bytes and optional MIME type and parameters. PHP equivalent: League\Uri\Uri::fromData.
func FromData(data []byte, media ...string) (URI, error) {
	typ, params := "text/plain", ""
	if len(media) > 0 && media[0] != "" {
		typ = media[0]
	}
	if len(media) > 1 {
		params = strings.TrimPrefix(media[1], ";")
	}
	if params != "" {
		for param := range strings.SplitSeq(params, ";") {
			key, _, ok := strings.Cut(param, "=")
			if !ok || strings.EqualFold(key, "base64") {
				return URI{}, failure("construct data URI", ErrSyntax)
			}
		}
		typ += ";" + params
	}
	return FromComponents(Components{Scheme: StrPtr("data"), Path: typ + "," + encode(string(data), "", false)})
}

// FromDataString parses a complete data URI. PHP equivalent: League\Uri\Uri::new with the data scheme.
func FromDataString(s string) (URI, error) {
	u, err := Parse(s)
	if err != nil {
		return URI{}, err
	}
	if value(u.c.Scheme) != "data" {
		return URI{}, failure("parse data URI", ErrSyntax)
	}
	return u, nil
}

func binaryData(data []byte) (URI, error) {
	detected := http.DetectContentType(data)
	typ, params, err := mime.ParseMediaType(detected)
	if err != nil {
		return URI{}, failure("detect media type", ErrConversionFailed)
	}
	meta := typ
	if charset, ok := params["charset"]; ok {
		if charset == "utf-8" && !nonASCII(string(data)) {
			charset = "us-ascii"
		}
		meta += ";charset=" + charset
	}
	return FromComponents(Components{Scheme: StrPtr("data"), Path: meta + ";base64," + base64.StdEncoding.EncodeToString(data)})
}

type progressReader struct{ io.Reader }

func (r *progressReader) Read(p []byte) (int, error) {
	for range 100 {
		n, err := r.Reader.Read(p)
		if n != 0 || err != nil {
			return n, err
		}
	}
	return 0, io.ErrNoProgress
}

// FromReader reads at most maxBytes before constructing a data URI. PHP equivalent: League\Uri\Uri::fromFileContents for streams.
func FromReader(r io.Reader, maxBytes int64) (URI, error) {
	if r == nil || maxBytes <= 0 {
		return URI{}, failure("read data URI", ErrInvalidArgument)
	}
	r = &progressReader{Reader: r}
	limited := &io.LimitedReader{R: r, N: maxBytes}
	data, err := io.ReadAll(limited)
	if err != nil {
		return URI{}, failure("read data URI", ErrConversionFailed)
	}
	if limited.N == 0 {
		var extra [1]byte
		n, err := r.Read(extra[:])
		if n > 0 {
			return URI{}, failure("read data URI", ErrLimitExceeded)
		}
		if err != io.EOF {
			return URI{}, failure("read data URI", ErrConversionFailed)
		}
	}
	return binaryData(data)
}

// FromFileContents reads a trusted local filesystem path into a data URI. PHP equivalent: League\Uri\Uri::fromFileContents.
func FromFileContents(path string) (URI, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return URI{}, failure("read data URI file", ErrConversionFailed)
	}
	return binaryData(data)
}

// DataBytes decodes the data URI payload. PHP equivalent: League\Uri\Uri::toFileContents payload decoding.
func (u URI) DataBytes() ([]byte, error) {
	if value(u.c.Scheme) != "data" {
		return nil, failure("decode data URI", ErrConversionFailed)
	}
	meta, body, _ := strings.Cut(u.c.Path, ",")
	if strings.HasSuffix(strings.ToLower(meta), ";base64") {
		b, err := base64.StdEncoding.Strict().DecodeString(body)
		if err != nil {
			return nil, failure("decode data URI", ErrSyntax)
		}
		return b, nil
	}
	return []byte(decode(body, func(byte) bool { return true }, false)), nil
}

// WriteDataTo writes decoded data URI bytes. PHP equivalent: League\Uri\Uri::toFileContents with a stream.
func (u URI) WriteDataTo(w io.Writer) (int, error) {
	data, err := u.DataBytes()
	if err != nil {
		return 0, err
	}
	if w == nil {
		return 0, failure("write data URI", ErrInvalidArgument)
	}
	n, err := w.Write(data)
	if err == nil && n != len(data) {
		err = io.ErrShortWrite
	}
	return n, err
}

// ToFileContents writes decoded data to a trusted local filesystem path. PHP equivalent: League\Uri\Uri::toFileContents.
func (u URI) ToFileContents(path string) (int, error) {
	data, err := u.DataBytes()
	if err != nil {
		return 0, err
	}
	if err = os.WriteFile(path, data, 0600); err != nil {
		return 0, failure("write data URI file", ErrConversionFailed)
	}
	return len(data), nil
}

func formatFilePath(path string) string {
	for _, i := range []int{0, 1} {
		if i == 1 && !strings.HasPrefix(path, "/") {
			break
		}
		if len(path) <= i+1 || !alpha(path[i]) {
			continue
		}
		vol := path[i+1:]
		for _, s := range []string{"|", "%7C", "%7c", "%3A", "%3a"} {
			if strings.HasPrefix(vol, s) {
				return path[:i+1] + ":" + vol[len(s):]
			}
		}
	}
	return path
}

// FromUnixPath constructs a URI from a Unix path. PHP equivalent: League\Uri\Uri::fromUnixPath.
func FromUnixPath(path string) (URI, error) {
	c := Components{Path: encode(path, "/", false)}
	if strings.HasPrefix(path, "/") {
		c.Scheme, c.Host = StrPtr("file"), StrPtr("")
	}
	return FromComponents(c)
}

// FromWindowsPath constructs a URI from a drive or UNC path. PHP equivalent: League\Uri\Uri::fromWindowsPath.
func FromWindowsPath(path string) (URI, error) {
	path = strings.ReplaceAll(path, "\\", "/")
	if len(path) > 1 && alpha(path[0]) && (path[1] == ':' || path[1] == '|') {
		return FromComponents(Components{Scheme: StrPtr("file"), Host: StrPtr(""), Path: "/" + path[:1] + ":" + encode(path[2:], "/", false)})
	}
	if strings.HasPrefix(path, "//") {
		host, tail, _ := strings.Cut(path[2:], "/")
		return FromComponents(Components{Scheme: StrPtr("file"), Host: StrPtr(host), Path: "/" + encode(tail, "/", false)})
	}
	return FromComponents(Components{Path: encode(path, "/", false)})
}

// FromRFC8089 parses an RFC 8089 file URI. PHP equivalent: League\Uri\Uri::fromRfc8089.
func FromRFC8089(s string) (URI, error) {
	const prefix = "file:/"
	if len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix) {
		path := s[len(prefix):]
		if !strings.HasPrefix(path, "/") {
			s = "file:///" + path
		}
	}
	u, err := Parse(s)
	if err != nil {
		return URI{}, err
	}
	if value(u.c.Scheme) != "file" {
		return URI{}, failure("parse RFC 8089 URI", ErrSyntax)
	}
	if value(u.c.Host) == "localhost" {
		return u.WithHost(StrPtr(""))
	}
	return u, nil
}

// ToUnixPath returns a decoded Unix filesystem path. PHP equivalent: League\Uri\Uri::toUnixPath.
func (u URI) ToUnixPath() *string {
	if u.c.Scheme != nil && *u.c.Scheme != "file" {
		return nil
	}
	return StrPtr(decode(u.c.Path, func(byte) bool { return true }, false))
}

// ToWindowsPath returns a decoded Windows filesystem path. PHP equivalent: League\Uri\Uri::toWindowsPath.
func (u URI) ToWindowsPath() *string {
	if u.c.Scheme != nil && *u.c.Scheme != "file" {
		return nil
	}
	toWindows := func(s string) string {
		return strings.ReplaceAll(decode(s, func(byte) bool { return true }, false), "/", "\\")
	}
	path := strings.TrimPrefix(u.c.Path, "/")
	if len(path) > 1 && alpha(path[0]) && path[1] == ':' {
		return StrPtr(toWindows(path))
	}
	if u.c.Host == nil {
		return StrPtr(toWindows(u.c.Path))
	}
	return StrPtr("\\\\" + *u.c.Host + "\\" + toWindows(path))
}

// ToRFC8089 serializes file URIs in RFC 8089 form. PHP equivalent: League\Uri\Uri::toRfc8089.
func (u URI) ToRFC8089() *string {
	if value(u.c.Scheme) != "file" {
		return nil
	}
	if host := value(u.c.Host); host != "" && host != "localhost" {
		return StrPtr(u.String())
	}
	path := u.c.Path
	if path != "" && !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return StrPtr("file:" + path)
}

// IsLocalFile reports a local file URI. PHP equivalent: League\Uri\Uri::isLocalFile.
func (u URI) IsLocalFile() bool {
	host := value(u.c.Host)
	return value(u.c.Scheme) == "file" && (host == "" || host == "localhost")
}

// FromServer constructs a URI from trusted server metadata. PHP equivalent: League\Uri\Uri::fromServer.
func FromServer(server map[string]string) (URI, error) {
	scheme := "http"
	if s := strings.ToLower(server["HTTPS"]); s != "" && s != "off" && s != "0" && s != "false" && s != "no" {
		scheme = "https"
	}
	host, ok := server["HTTP_HOST"]
	if !ok || host == "" {
		host = server["SERVER_NAME"]
	}
	if host == "" {
		host = server["SERVER_ADDR"]
		if addr, err := netip.ParseAddr(host); err == nil && addr.Is6() && addr.Zone() == "" {
			host = "[" + host + "]"
		}
	}
	a, err := ParseAuthority(&host)
	if err != nil || a.User != nil {
		return URI{}, failure("parse server authority", ErrSyntax)
	}
	if p := server["SERVER_PORT"]; a.Port == nil && p != "" {
		port, err := strconv.Atoi(p)
		if err != nil || port < 0 {
			return URI{}, failure("parse server port", ErrSyntax)
		}
		a.Port = &port
	}
	user, hasUser := server["PHP_AUTH_USER"]
	pass, hasPass := server["PHP_AUTH_PW"]
	if header := server["HTTP_AUTHORIZATION"]; len(header) >= 6 && strings.EqualFold(header[:6], "Basic ") {
		b, err := base64.StdEncoding.DecodeString(header[6:])
		if err != nil {
			return URI{}, failure("parse server credentials", ErrSyntax)
		}
		user, pass, hasPass = strings.Cut(string(b), ":")
		hasUser = true
	}
	if hasUser {
		a.User = StrPtr(encode(user, "", false))
	}
	if hasPass {
		a.Pass = StrPtr(encode(pass, "", false))
	}
	path, q, hasQuery := strings.Cut(server["REQUEST_URI"], "?")
	if path == "" {
		path = server["PHP_SELF"]
	}
	c := Components{Scheme: &scheme, Path: path}
	c.setAuthority(a)
	if hasQuery {
		c.Query = &q
	} else if q, ok := server["QUERY_STRING"]; ok && q != "" {
		c.Query = &q
	}
	return FromComponents(c)
}
