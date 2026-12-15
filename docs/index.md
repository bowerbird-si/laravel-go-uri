# laravel-go-uri

Go port of [`league/uri`](https://github.com/thephpleague/uri) and [`league/uri-interfaces`](https://github.com/thephpleague/uri-interfaces) for RFC 3986/3987 URIs, RFC 6570 templates, and Laravel for Go validation.

The module ships a framework-free core package (`uri`) verified against 323 PHP-generated fixtures and a Laravel for Go adapter (`laraveluri`) for startup URI policy, request URI extraction, and open-redirect validation rules.

| If you want to… | Read |
| --- | --- |
| Install the package and parse, build, or validate your first URI | [Getting started](getting-started.md) |
| Expand and extract RFC 6570 URI templates or match URL patterns | [Templates and patterns](templates-and-patterns.md) |
| Work with `data:`, `file:`, `urn:`, and query strings | [Data, file, URN, and queries](data-file-and-urn.md) |
| Configure `laraveluri` and attach validation rules to Laravel forms | [Laravel adapter](laravel-adapter.md) |
| Follow end-to-end recipes for redirects, webhooks, and templates | [Cookbook](cookbook.md) |
| Map PHP `League\Uri` classes and `net/url` habits to Go | [Migrating from PHP](migrating-from-php.md) |
| Diagnose syntax errors, port limits, IDNA errors, and redirect rejections | [Troubleshooting](troubleshooting.md) |
| Review trust boundaries, host normalisation, and SSRF/redirect defences | [Security](security.md) |

See the [README](../README.md#differences-from-php) for the summary of every deliberate difference from the PHP package.

Community package, not affiliated with Laravel.
