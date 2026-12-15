package laraveluri

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bowerbird-si/laravel-go-uri"
	"go.laravel.com/config"
)

// Config defines application policy for League URI. See [ExampleNew].
type Config struct {
	// BaseURI is the absolute URI (URI_BASE_URI) used for resolution and
	// same-origin redirect checks. Registration can infer it from the app URL.
	BaseURI string

	// AllowedSchemes lists permitted schemes (URI_ALLOWED_SCHEMES, comma-separated).
	AllowedSchemes []string

	// AllowedHosts lists permitted hostnames or IP literals (URI_ALLOWED_HOSTS,
	// comma-separated). Redirects to these hosts can use any port.
	AllowedHosts []string

	// BlockUserInfo rejects credentials in validated URIs (URI_BLOCK_USERINFO).
	BlockUserInfo bool

	// AllowRelativeRedirects permits root-relative paths (URI_ALLOW_RELATIVE_REDIRECTS).
	AllowRelativeRedirects bool

	// MaxLength caps the byte length of input (URI_MAX_LENGTH).
	MaxLength int
}

// DefaultConfig returns the default League URI policy for the adapter. See [ExampleNew].
func DefaultConfig() Config {
	return Config{
		AllowedSchemes:         []string{"http", "https"},
		BlockUserInfo:          true,
		AllowRelativeRedirects: true,
		MaxLength:              8192,
	}
}

// Validate checks the League URI policy and rejects invalid settings. To
// customize and validate settings at registration, see [ExampleNew].
func (c Config) Validate() error {
	_, err := newService(c)
	return err
}

func (c Config) clone() Config {
	c.AllowedSchemes = slices.Clone(c.AllowedSchemes)
	c.AllowedHosts = slices.Clone(c.AllowedHosts)
	return c
}

func newService(c Config) (*Service, error) {
	if c.MaxLength <= 0 {
		return nil, fmt.Errorf("laraveluri: MaxLength must be positive")
	}
	if len(c.AllowedSchemes) == 0 {
		return nil, fmt.Errorf("laraveluri: AllowedSchemes must contain at least one scheme")
	}

	c = c.clone()
	svc := &Service{config: c}
	svc.schemes = make(map[string]bool, len(c.AllowedSchemes))
	for i, scheme := range c.AllowedSchemes {
		if scheme == "" || !uri.IsValidScheme(scheme) {
			return nil, fmt.Errorf("laraveluri: invalid scheme at AllowedSchemes[%d]", i)
		}
		svc.schemes[strings.ToLower(scheme)] = true
	}

	svc.hosts = make(map[string]bool, len(c.AllowedHosts))
	for i, host := range c.AllowedHosts {
		canonical, err := canonicalHost(host)
		if err != nil {
			return nil, fmt.Errorf("laraveluri: invalid host at AllowedHosts[%d]", i)
		}
		svc.hosts[canonical] = true
	}

	if c.BaseURI != "" {
		base, err := parseBase(c.BaseURI, c.BlockUserInfo)
		if err != nil {
			return nil, err
		}
		svc.base = base
	}
	return svc, nil
}

func (c *Config) readFrom(env *config.Env) {
	c.BaseURI = env.String("URI_BASE_URI", c.BaseURI)
	if raw, ok := env.Lookup("URI_ALLOWED_SCHEMES"); ok {
		c.AllowedSchemes = splitList(raw)
	}
	if raw, ok := env.Lookup("URI_ALLOWED_HOSTS"); ok {
		c.AllowedHosts = splitList(raw)
	}
	c.BlockUserInfo = env.Bool("URI_BLOCK_USERINFO", c.BlockUserInfo)
	c.AllowRelativeRedirects = env.Bool("URI_ALLOW_RELATIVE_REDIRECTS", c.AllowRelativeRedirects)
	c.MaxLength = env.Int("URI_MAX_LENGTH", c.MaxLength)
}

func splitList(raw string) []string {
	items := strings.Split(raw, ",")
	for i, item := range items {
		items[i] = strings.TrimSpace(item)
	}
	return items
}
