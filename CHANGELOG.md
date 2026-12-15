# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.1.1] - 2026-12-15

### Changed

- Reworded PHP parity differences in `parity.toml`, `README.md`, `docs/migrating-from-php.md`, and `docs/troubleshooting.md` to use neutral language describing Go behaviour.

## [0.1.0] - 2026-12-15

Requires Go 1.27 and `go.laravel.com` v0.3.0 (adapter only; root `uri` package is framework-free).

### Added

- Framework-free core `uri` package porting `league/uri` 7.10.1 and `league/uri-interfaces` 7.10.1: RFC 3986/3987 URI parser, builder, normaliser, base-URI resolution and relativisation, UTS #46 IDNA, IPv4/IPv6 host converters, `data:` (RFC 2397), `file:` (Unix, Windows, RFC 8089), `mailto:`, `blob:`, and `urn:` (RFC 8141/2141) URIs, query string parsing/extraction/composition, RFC 6570 Levels 1–4 URI templates (expand and extract), and RE2-compiled URL patterns.
- Laravel for Go adapter (`laraveluri`) with `laraveluri.Package`, `URI_*` environment configuration, request URI extraction, and validation rules (`Rule`, `RedirectRule`, `URNRule`, `TemplateRule`) with canonical host enforcement and open-redirect protection.
- Full PHP parity suite verified against 323 fixtures across all 64 abilities (56 covered, 8 documented divergences), threat model (`design/threat-model.md`), 14 Go fuzz targets with seed corpora, and user documentation in `docs/`.
