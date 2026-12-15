// Ported from league/uri-interfaces 7.10.1 (MIT).
package uri

import "errors"

var (
	// ErrSyntax identifies invalid URI syntax. PHP equivalent: League\Uri\Exceptions\SyntaxError.
	ErrSyntax = errors.New("invalid URI syntax")
	// ErrConversionFailed identifies failed conversions. PHP equivalent: League\Uri\Exceptions\ConversionFailed.
	ErrConversionFailed = errors.New("URI conversion failed")
	// ErrTemplateExpansion identifies failed expansions. PHP equivalent: League\Uri\Exceptions\TemplateCanNotBeExpanded.
	ErrTemplateExpansion = errors.New("URI template expansion failed")
	// ErrTemplateExtraction identifies failed extraction. PHP equivalent: League\Uri\Exceptions\TemplateCanNotBeExtracted.
	ErrTemplateExtraction = errors.New("URI template extraction failed")
	// ErrInvalidArgument identifies invalid API arguments. PHP equivalent: League\Uri\Exceptions\InvalidArgument.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrOffsetOutOfBounds identifies invalid offsets. PHP equivalent: League\Uri\Exceptions\OffsetOutOfBounds.
	ErrOffsetOutOfBounds = errors.New("offset out of bounds")
	// ErrLimitExceeded identifies an exceeded resource bound. PHP equivalent: League\Uri\Exceptions\UriException with a Go resource limit.
	ErrLimitExceeded = errors.New("URI resource limit exceeded")
)

// Error identifies an operation and its error category. PHP equivalent: League\Uri\Exceptions\UriException.
type Error struct {
	// Op names the operation. PHP equivalent: League\Uri\Exceptions\UriException context.
	Op string
	// Kind identifies the error category. PHP equivalent: the League\Uri\Exceptions\UriException subtype.
	Kind error
}

// Error returns a credential-free description. PHP equivalent: League\Uri\Exceptions\UriException::getMessage.
func (e *Error) Error() string { return e.Op + ": " + e.Kind.Error() }

// Unwrap exposes the category. PHP equivalent: League\Uri\Exceptions\UriException::getPrevious.
func (e *Error) Unwrap() error { return e.Kind }

func failure(op string, kind error) error { return &Error{Op: op, Kind: kind} }
