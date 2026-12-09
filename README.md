![Laravel Go Plausible](banners/laravel-go-plausible.png)

# Laravel Go Plausible

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-plausible?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-plausible/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-plausible/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-plausible/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-plausible?style=flat-square)](LICENSE.md)

[Plausible Analytics script](https://plausible.io) for [Laravel for Go](https://go.laravel.com), with its settings stored in the database: change them without a deploy.

Go port of [jeffersongoncalves/laravel-plausible](https://github.com/jeffersongoncalves/laravel-plausible). The settings live in the same `settings` rows (group `plausible`), through [laravel-go-settings](https://github.com/jeffersongoncalves/laravel-go-settings), so a PHP app and a Go app can share them.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-plausible
```

Register the settings package (it creates the `settings` table):

```go
import (
	settings "github.com/jeffersongoncalves/laravel-go-settings"
	plausible "github.com/jeffersongoncalves/laravel-go-plausible"
)

laravel.Options{
	Packages: []laravel.Package{settings.New()},
}
```

## Usage

```go
s := plausible.Settings{}.Defaults()
s.ScriptID = new("pa-AbC123")
err := settings.Save(r, s)

// in your layout's <head>
head, err := plausible.Render(r)
```

`Render` returns a `template.HTML` and adds the request's CSP nonce (`vite.CSPNonce`, set by [laravel-go-security-headers](https://github.com/jeffersongoncalves/laravel-go-security-headers)). `plausible.Script(settings, nonce)` renders from given settings (`nonce` `""` for none).

## Settings

`Settings`, json names = row names:

| Setting | Default | Meaning |
|---|---|---|
| `script_id` | `nil` | Per-site script id from Plausible's current snippet (`pa-XXXX`, `pa-XXXX.js` or the full URL). Wins over `domains`. |
| `domains` | `nil` | `data-domain` for the legacy snippet. Empty (and no `script_id`) renders nothing. |
| `host_analytics` | `https://plausible.io` | Plausible host, for self-hosted instances. |

Missing rows read as the defaults above (the PHP settings migration's values).

## Errors

The PHP package renders nothing when the settings can't be read; `Render` returns the `error` instead.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
