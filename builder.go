// Ported from league/uri 7.10.1 (MIT).
package uri

// Builder collects components for a URI. PHP equivalent: League\Uri\Builder.
type Builder struct {
	c            Components
	authorityErr error
}

// NewBuilder creates a builder, optionally seeded with components. PHP equivalent: League\Uri\Builder::__construct.
//
// NewBuilder().Path("/books").Build() creates a relative URI.
func NewBuilder(components ...Components) *Builder {
	b := new(Builder)
	if len(components) > 0 {
		b.c = URI{c: components[0]}.ToComponents()
	}
	return b
}

// UserInfo sets the credentials. PHP equivalent: League\Uri\Builder::userInfo.
func (b *Builder) UserInfo(user, pass *string) *Builder {
	b.c.User, b.c.Pass = clonePtr(user), clonePtr(pass)
	return b
}

// Authority sets userinfo, host and port together. PHP equivalent: League\Uri\Builder::authority.
func (b *Builder) Authority(s *string) *Builder {
	a, err := ParseAuthority(s)
	b.authorityErr = err
	if err == nil {
		b.c.setAuthority(a)
	}
	return b
}

// Reset clears the builder. PHP equivalent: League\Uri\Builder::reset.
func (b *Builder) Reset() *Builder { *b = Builder{}; return b }

func (b *Builder) validateAuthority() error {
	if b.authorityErr != nil {
		return b.authorityErr
	}
	if p := b.c.Port; p != nil && (*p < 0 || *p >= 65535) {
		return failure("set builder port", ErrSyntax)
	}
	if b.c.Host == nil && (b.c.Port != nil || b.c.EmptyPort || b.c.User != nil || b.c.Pass != nil) {
		return failure("build authority", ErrSyntax)
	}
	return nil
}

// Build validates and builds the URI. PHP equivalent: League\Uri\Builder::build.
func (b *Builder) Build() (URI, error) {
	if err := b.validateAuthority(); err != nil {
		return URI{}, err
	}
	return FromComponents(b.c)
}

// BuildWithBase builds and resolves a URI. PHP equivalent: League\Uri\Builder::build with a base.
func (b *Builder) BuildWithBase(base string) (URI, error) {
	if err := b.validateAuthority(); err != nil {
		return URI{}, err
	}
	v, err := Parse(base)
	if err != nil || !v.IsAbsolute() {
		return URI{}, failure("resolve builder URI", ErrSyntax)
	}
	for _, p := range []*string{b.c.Scheme, b.c.User, b.c.Pass, b.c.Host, b.c.Query, b.c.Fragment, &b.c.Path} {
		if p != nil && hasControl(*p) {
			return URI{}, failure("resolve builder URI", ErrSyntax)
		}
	}
	c := b.c
	if c.Scheme != nil && (*c.Scheme == "" || !IsValidScheme(*c.Scheme)) || c.Scheme == nil && c.Host == nil && firstColon(c.Path) {
		return URI{}, failure("resolve builder URI", ErrSyntax)
	}
	c.Path = guardPath(c, EncodePath(c.Path))
	return FromComponents(resolveComponents(c, v.c))
}

// Guard validates the builder. PHP equivalent: League\Uri\Builder::guard.
func (b *Builder) Guard(base ...string) error {
	if len(base) > 0 {
		_, err := b.BuildWithBase(base[0])
		return err
	}
	_, err := b.Build()
	return err
}

// Validate reports whether the builder can build a URI. PHP equivalent: League\Uri\Builder::validate.
func (b *Builder) Validate(base ...string) bool { return b.Guard(base...) == nil }

// When executes one of two callbacks. PHP equivalent: League\Uri\Builder::when.
func (b *Builder) When(condition bool, onTrue, onFalse func(*Builder)) *Builder {
	if condition {
		return b.Transform(onTrue)
	}
	return b.Transform(onFalse)
}

// Transform executes a builder callback. PHP equivalent: League\Uri\Builder::transform.
func (b *Builder) Transform(fn func(*Builder)) *Builder {
	if fn != nil {
		fn(b)
	}
	return b
}

// Scheme sets the scheme. PHP equivalent: League\Uri\Builder::scheme.
func (b *Builder) Scheme(v *string) *Builder {
	b.c.Scheme = clonePtr(v)
	return b
}

// Host sets the host. PHP equivalent: League\Uri\Builder::host.
func (b *Builder) Host(v *string) *Builder {
	b.c.Host = clonePtr(v)
	return b
}

// Port sets the port. Build and Guard reject ports outside 0 through 65534.
// PHP equivalent: League\Uri\Builder::port.
func (b *Builder) Port(v *int) *Builder {
	b.c.Port = clonePtr(v)
	b.c.EmptyPort = false
	return b
}

// Path sets the path. PHP equivalent: League\Uri\Builder::path.
func (b *Builder) Path(v string) *Builder {
	b.c.Path = v
	return b
}

// Query sets the query. PHP equivalent: League\Uri\Builder::query.
func (b *Builder) Query(v *string) *Builder {
	b.c.Query = clonePtr(v)
	return b
}

// Fragment sets the fragment. PHP equivalent: League\Uri\Builder::fragment.
func (b *Builder) Fragment(v *string) *Builder {
	b.c.Fragment = clonePtr(v)
	return b
}
