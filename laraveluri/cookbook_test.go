package laraveluri_test

import (
	"context"
	"testing"

	"github.com/bowerbird-si/laravel-go-uri/laraveluri"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type webhookSubscription struct {
	Endpoint string `json:"endpoint"`
}

func (f *webhookSubscription) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(
			&f.Endpoint,
			rule.Required,
			laraveluri.Rule().
				Schemes("https").
				Hosts("hooks.example.test").
				AllowUserInfo(false).
				MaxLength(1024),
		),
	)
}

func TestCookbookValidateRedirect(t *testing.T) {
	t.Parallel()

	app, err := laravel.New(laravel.Options{
		Env: config.NewEnv(map[string]string{"APP_ENV": "testing"}),
		Packages: []laravel.Package{
			laraveluri.New(func(cfg *laraveluri.Config) {
				cfg.BaseURI = "https://app.example.test"
				cfg.AllowedHosts = []string{"docs.example.test"}
			}),
		},
	})
	if err != nil {
		t.Fatalf("laravel.New: %v", err)
	}
	defer app.Close()

	svc := laravel.ServicesOf[*laraveluri.Service](app.Context(context.Background()))

	safeRel, err := svc.ValidateRedirect("/settings?tab=security")
	if err != nil || safeRel.String() != "/settings?tab=security" {
		t.Fatalf("safeRel = %v, %v", safeRel, err)
	}
	safeSameOrigin, err := svc.ValidateRedirect("https://app.example.test:443/dashboard")
	if err != nil || safeSameOrigin.String() != "https://app.example.test/dashboard" {
		t.Fatalf("safeSameOrigin = %v, %v", safeSameOrigin, err)
	}
	safePartner, err := svc.ValidateRedirect("https://docs.example.test/guides")
	if err != nil || safePartner.String() != "https://docs.example.test/guides" {
		t.Fatalf("safePartner = %v, %v", safePartner, err)
	}

	if _, err := svc.ValidateRedirect("//evil.test/login"); err == nil {
		t.Fatal("expected network-path redirect to fail")
	}
	if _, err := svc.ValidateRedirect(`/\evil.test`); err == nil {
		t.Fatal("expected backslash redirect to fail")
	}
	if _, err := svc.ValidateRedirect("https://user:secret@[::1]/"); err == nil {
		t.Fatal("expected userinfo redirect to fail")
	}
}

func TestCookbookWebhookForm(t *testing.T) {
	t.Parallel()

	form := &webhookSubscription{Endpoint: "https://hooks.example.test/events"}
	if bag, err := validation.Validate(context.Background(), form); err != nil || len(bag) != 0 {
		t.Fatalf("expected valid webhook URL, got bag=%v err=%v", bag, err)
	}

	bad := &webhookSubscription{Endpoint: "https://user:secret@hooks.example.test/events"}
	if bag, err := validation.Validate(context.Background(), bad); err != nil || len(bag) == 0 {
		t.Fatalf("expected userinfo webhook URL to fail, got bag=%v err=%v", bag, err)
	}
}
