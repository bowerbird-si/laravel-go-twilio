# laravel-go-twilio

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-twilio/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-twilio/actions/workflows/ci.yml) [![status: pre-release](https://img.shields.io/badge/status-pre--release-orange?style=flat)](#status-and-licence) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://github.com/bowerbird-si/laravel-go-twilio/blob/main/docs/index.md) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%2030%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE)
<!-- /kit:badges -->

Go port of [`laravel-notification-channels/twilio`](https://github.com/laravel-notification-channels/twilio): twilio SMS, MMS, Content Template, and Voice Call notification channel for Go and Laravel for Go. Community package, not affiliated with Laravel.

It aims to produce the same output as the PHP package on Laravel for Go, and is tested against fixtures
that PHP itself generates.

**Status:** in development, not released yet.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-twilio
```

```go
package twilio_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-twilio"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	fmt.Println(twilio.Version != "")
	// Output: true
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [laravel-notification-channels/twilio](https://github.com/laravel-notification-channels/twilio) 4.2.0 (commit `31abf845e315`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 20 | 18 | 2 | 0 | 30 | 2026-12-14 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-twilio/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- The Go sender rejects redirects, bounds response reads, and filters peer and transport diagnostics
  through allowlists. It disables connection reuse in the built-in HTTP transport.
- The Laravel for Go adapter registers a typed `twilio` channel. Models supply a `TwilioRoute()` or
  `PhoneNumber()`, notifications supply a `twilio.Envelope`, and the framework send call returns an
  error. Use `laraveltwilio.Text` for a plain SMS and the service methods when you need the response SID.

## Installation and configuration

See the [guide](https://github.com/bowerbird-si/laravel-go-twilio/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-twilio` | `go.laravel.com` v0.3.0 | v0.3.0 | v0.3.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
36 tests · 30 PHP fixtures · 7 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-twilio`](https://github.com/bowerbird-si/laravel-rust-twilio): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [laravel-notification-channels/twilio](https://github.com/laravel-notification-channels/twilio). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
