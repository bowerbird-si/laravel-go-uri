package uri_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-uri"
)

func Example() {
	u, err := uri.Parse("https://example.test/a%20b?")
	if err != nil {
		return
	}
	fmt.Println(*u.Host())
	fmt.Println(u.Path(), u.HasQuery())
	// Output:
	// example.test
	// /a%20b true
}

func ExampleNewBuilder() {
	u, err := uri.NewBuilder().
		Scheme(uri.StrPtr("https")).
		Host(uri.StrPtr("example.test")).
		Path("/books").
		Build()
	if err == nil {
		fmt.Println(u)
	}
	// Output: https://example.test/books
}

func ExampleResolve() {
	u, err := uri.Resolve("../cover.png", "https://example.test/books/one/")
	if err == nil {
		fmt.Println(u)
	}
	// Output: https://example.test/books/cover.png
}

func ExampleNormalizeString() {
	result, err := uri.NormalizeString("HTTPS://EXAMPLE.TEST/a/../%7Ereader")
	if err == nil {
		fmt.Println(result)
	}
	// Output: https://example.test/~reader
}

func ExampleTemplate_Expand() {
	tmpl, err := uri.ParseTemplate("https://example.test/books{/id}{?edition}")
	if err != nil {
		return
	}
	u, err := tmpl.Expand(uri.Variables{
		"id":      uri.StringValue("12"),
		"edition": uri.StringValue("second edition"),
	})
	if err == nil {
		fmt.Println(u)
	}
	// Output: https://example.test/books/12?edition=second%20edition
}
