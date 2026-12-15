package laraveluri_test

import (
	"context"
	"fmt"

	"github.com/bowerbird-si/laravel-go-uri/laraveluri"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/validation"
)

func ExampleNew() {
	app, err := laravel.New(laravel.Options{
		Env: config.NewEnv(map[string]string{"APP_ENV": "testing"}),
		Packages: []laravel.Package{
			laraveluri.New(func(cfg *laraveluri.Config) {
				cfg.BaseURI = "https://example.test/books/"
				cfg.MaxLength = 2048
			}),
		},
	})
	if err != nil {
		panic(err)
	}
	defer app.Close()

	svc := laravel.ServicesOf[*laraveluri.Service](app.Context(context.Background()))
	book, err := svc.Resolve("42")
	if err != nil {
		panic(err)
	}
	fmt.Println(book)
	// Output: https://example.test/books/42
}

func ExampleService_ValidateRedirect() {
	target, err := laraveluri.From(nil).ValidateRedirect("/books?edition=2#top")
	if err != nil {
		panic(err)
	}

	// Set Location to the validated target's serialization.
	fmt.Println(target.String())
	// Output: /books?edition=2#top
}

func ExampleRule() {
	check := laraveluri.Rule().Schemes("https").Hosts("example.test")
	field := validation.Field{Path: "link", Value: "https://example.test/books", Present: true}
	fmt.Println(check.Validate(context.Background(), field) == nil)
	// Output: true
}
