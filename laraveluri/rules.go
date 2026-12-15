package laraveluri

import (
	"context"
	"slices"
	"strings"

	"github.com/bowerbird-si/laravel-go-uri"
	"go.laravel.com/validation"
)

var (
	_ validation.Rule = URIRule{}
	_ validation.Rule = SafeRedirectRule{}
	_ validation.Rule = URNValidationRule{}
	_ validation.Rule = TemplateValidationRule{}
)

// URIRule validates a League URI using application policy and field overrides.
// See [ExampleRule].
type URIRule struct {
	schemes       []string
	hosts         []string
	blockUserInfo *bool
	maxLength     *int
	message       string
}

// Rule constructs a validation rule for League\Uri\Uri. See [ExampleRule].
func Rule() URIRule { return URIRule{} }

// Schemes overrides the scheme allowlist. For example, Rule().Schemes("https")
// requires HTTPS. Passing no schemes rejects the field.
func (r URIRule) Schemes(schemes ...string) URIRule {
	r.schemes = copyList(schemes)
	return r
}

// Hosts overrides the host allowlist. For example, Rule().Hosts("example.test")
// restricts the host to example.test. Passing no hosts clears the list.
func (r URIRule) Hosts(hosts ...string) URIRule {
	r.hosts = copyList(hosts)
	return r
}

// AllowUserInfo overrides the credential policy. Rule().AllowUserInfo(false)
// rejects URIs with userinfo.
func (r URIRule) AllowUserInfo(allow bool) URIRule {
	block := !allow
	r.blockUserInfo = &block
	return r
}

// MaxLength overrides the byte limit. For example, Rule().MaxLength(1024)
// accepts at most 1024 bytes.
func (r URIRule) MaxLength(bytes int) URIRule {
	r.maxLength = &bytes
	return r
}

// Message overrides the field failure message. For example,
// Rule().Message("Provide a valid :attribute.").
func (r URIRule) Message(message string) URIRule {
	r.message = message
	return r
}

// Validate checks a string field against the effective League URI policy.
// See [ExampleRule] for usage.
func (r URIRule) Validate(ctx context.Context, field validation.Field) error {
	raw, ok := field.Value.(string)
	if ok {
		svc := FromContext(ctx)
		if r.schemes != nil || r.hosts != nil || r.blockUserInfo != nil || r.maxLength != nil {
			cfg := svc.config
			// A URI rule does not resolve references or authorize an origin.
			cfg.BaseURI = ""
			if r.schemes != nil {
				cfg.AllowedSchemes = r.schemes
			}
			if r.hosts != nil {
				cfg.AllowedHosts = r.hosts
			}
			if r.blockUserInfo != nil {
				cfg.BlockUserInfo = *r.blockUserInfo
			}
			if r.maxLength != nil {
				cfg.MaxLength = *r.maxLength
			}
			var err error
			svc, err = newService(cfg)
			if err != nil {
				return fieldFailure(field, r.message, "The :attribute must be a valid URI.")
			}
		}
		if u, err := svc.ValidateURI(raw); err == nil && hasCanonicalHost(raw, u) {
			return nil
		}
	}
	return fieldFailure(field, r.message, "The :attribute must be a valid URI.")
}

// SafeRedirectRule validates a League URI as a redirect target. See
// [ExampleService_ValidateRedirect] for consuming the validated target.
type SafeRedirectRule struct {
	baseURI       *string
	allowRelative *bool
	hosts         []string
	blockUserInfo *bool
	message       string
}

// RedirectRule constructs a redirect validation rule. For example,
// RedirectRule().BaseURI("https://example.test") checks that origin.
func RedirectRule() SafeRedirectRule { return SafeRedirectRule{} }

// BaseURI overrides the same-origin base. For example,
// RedirectRule().BaseURI("https://example.test") accepts that origin.
// An empty base disables same-origin matching.
func (r SafeRedirectRule) BaseURI(base string) SafeRedirectRule {
	r.baseURI = &base
	return r
}

// AllowRelative overrides the root-relative policy. For example,
// RedirectRule().AllowRelative(false) requires absolute targets.
func (r SafeRedirectRule) AllowRelative(allow bool) SafeRedirectRule {
	r.allowRelative = &allow
	return r
}

// AllowHosts overrides the redirect host allowlist. For example,
// RedirectRule().AllowHosts("example.test") admits that host. Passing no hosts
// clears the list.
func (r SafeRedirectRule) AllowHosts(hosts ...string) SafeRedirectRule {
	r.hosts = copyList(hosts)
	return r
}

// BlockUserInfo overrides the credential policy. For example,
// RedirectRule().BlockUserInfo(true) rejects targets with userinfo.
func (r SafeRedirectRule) BlockUserInfo(block bool) SafeRedirectRule {
	r.blockUserInfo = &block
	return r
}

// Message overrides the field failure message. For example,
// RedirectRule().Message("Provide a safe :attribute.").
func (r SafeRedirectRule) Message(message string) SafeRedirectRule {
	r.message = message
	return r
}

// Validate checks a string field as a League URI redirect target.
// See [ExampleService_ValidateRedirect] for consuming the target.
func (r SafeRedirectRule) Validate(ctx context.Context, field validation.Field) error {
	raw, ok := field.Value.(string)
	if ok {
		svc := FromContext(ctx)
		if r.baseURI != nil || r.allowRelative != nil || r.hosts != nil || r.blockUserInfo != nil {
			cfg := svc.config
			if r.baseURI != nil {
				cfg.BaseURI = *r.baseURI
			}
			if r.allowRelative != nil {
				cfg.AllowRelativeRedirects = *r.allowRelative
			}
			if r.hosts != nil {
				cfg.AllowedHosts = r.hosts
			}
			if r.blockUserInfo != nil {
				cfg.BlockUserInfo = *r.blockUserInfo
			}
			var err error
			svc, err = newService(cfg)
			if err != nil {
				return fieldFailure(field, r.message, "The :attribute must be a safe redirect target.")
			}
		}
		if u, err := svc.ValidateRedirect(raw); err == nil && hasCanonicalHost(raw, u) {
			return nil
		}
	}
	return fieldFailure(field, r.message, "The :attribute must be a safe redirect target.")
}

// URNValidationRule validates a League\Uri\Urn with optional namespace
// restrictions. For example, use URNRule().NIDs("isbn").
type URNValidationRule struct {
	nids    []string
	invalid bool
	message string
}

// URNRule constructs a rule for League\Uri\Urn. For example,
// URNRule().NIDs("isbn") accepts URNs from the ISBN namespace.
func URNRule() URNValidationRule { return URNValidationRule{} }

// NIDs restricts the permitted namespace identifiers, ignoring letter case.
// For example, URNRule().NIDs("isbn", "oid") permits either namespace.
func (r URNValidationRule) NIDs(nids ...string) URNValidationRule {
	r.nids = slices.Clone(nids)
	r.invalid = false
	for i, nid := range r.nids {
		if _, err := uri.URNFromRFC2141(nid, "value"); err != nil {
			r.invalid = true
		}
		r.nids[i] = strings.ToLower(nid)
	}
	return r
}

// Message overrides the field failure message. For example,
// URNRule().Message("Provide a valid :attribute.").
func (r URNValidationRule) Message(message string) URNValidationRule {
	r.message = message
	return r
}

// Validate checks a League\Uri\Urn string against the namespace policy.
// For example, URNRule().NIDs("isbn") accepts "urn:isbn:9780000000000".
func (r URNValidationRule) Validate(ctx context.Context, field validation.Field) error {
	if raw, ok := field.Value.(string); ok && !r.invalid && len(raw) <= FromContext(ctx).config.MaxLength {
		u, err := uri.ParseURN(raw)
		if err == nil && (len(r.nids) == 0 || slices.Contains(r.nids, strings.ToLower(u.NID()))) {
			return nil
		}
	}
	return fieldFailure(field, r.message, "The :attribute must be a valid URN.")
}

// TemplateValidationRule validates RFC 6570 syntax using League\Uri\UriTemplate.
// For example, TemplateRule() accepts "/books/{id}".
type TemplateValidationRule struct {
	message string
}

// TemplateRule constructs a rule for League\Uri\UriTemplate. For example,
// validate the field containing "/books/{id}" with TemplateRule().
func TemplateRule() TemplateValidationRule { return TemplateValidationRule{} }

// Message overrides the field failure message. For example,
// TemplateRule().Message("Provide a valid :attribute.").
func (r TemplateValidationRule) Message(message string) TemplateValidationRule {
	r.message = message
	return r
}

// Validate checks RFC 6570 template syntax. For example, "/books/{id}" is a
// valid League\Uri\UriTemplate string.
func (r TemplateValidationRule) Validate(ctx context.Context, field validation.Field) error {
	if raw, ok := field.Value.(string); ok && len(raw) <= FromContext(ctx).config.MaxLength {
		if _, err := uri.ParseTemplate(raw); err == nil {
			return nil
		}
	}
	return fieldFailure(field, r.message, "The :attribute must be a valid URI template.")
}

// Validation leaves the submitted value unchanged.
func hasCanonicalHost(raw string, canonical *uri.URI) bool {
	host := canonical.Host()
	if host == nil || *host == "" {
		return true
	}
	c, err := uri.ParseComponents(raw)
	if err != nil || c.Host == nil {
		return false
	}
	for i := range len(*c.Host) {
		if (*c.Host)[i] >= 128 {
			return false
		}
	}
	return strings.EqualFold(*c.Host, *host)
}

func copyList(items []string) []string {
	return append([]string{}, items...)
}

func fieldFailure(field validation.Field, custom, fallback string) error {
	if custom != "" {
		return field.Fail(custom)
	}
	return field.Fail(fallback)
}
