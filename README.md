# laravel-go-twilio

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-twilio/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-twilio/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-twilio) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-twilio/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%2030%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`laravel-notification-channels/twilio`](https://github.com/laravel-notification-channels/twilio) 4.2.0: Twilio SMS, MMS, Content Template, and voice call notification channel for Go and Laravel for Go.

The module has three packages. The root `twilio` package imports only the Go standard library: it provides immutable builders (`SmsMessage`, `MmsMessage`, `ContentTemplateMessage`, `CallMessage`, `Envelope`), validates Account SIDs and endpoints, sends `application/x-www-form-urlencoded` requests to the Twilio REST API with HTTP Basic Auth, redacts credentials fail-closed, rejects HTTP redirects, and parses Twilio numeric error codes. `laraveltwilio` adds the `"twilio"` Laravel for Go v0.5.0 notification channel, `TWILIO_*` configuration, `NotificationFailed` events, ignored error codes, and `Service`. `twiliotest` provides an in-memory fake for tests.

## Quick start

```shellscript
go get github.com/bowerbird-si/laravel-go-twilio
```

```go
package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bowerbird-si/laravel-go-twilio"
	"github.com/bowerbird-si/laravel-go-twilio/twiliotest"
)

func main() {
	cfg := twilio.NewConfig()
	cfg.From = "+12025550101"
	sender := twiliotest.New(cfg).RespondWith("SM00000000000000000000000000000001", http.StatusCreated)
	message := twilio.EnvelopeFromSms(twilio.Sms("Your order is ready."))

	result, err := sender.Send(context.Background(), "+12025550100", message, false)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(result.StatusCode)
	fmt.Println(sender.Sent()[0].Form.Get("Body"))
}
```

This matches [`example_test.go`](example_test.go); CI compiles and runs it.

In a Laravel for Go application, register `laraveltwilio.New()`, return a `twilio.Envelope` (or `laraveltwilio.Text(...)`) from `Messages`, and deliver through `notification.Send`:

```go
package main

import (
	"context"
	"fmt"

	"github.com/bowerbird-si/laravel-go-twilio"
	"github.com/bowerbird-si/laravel-go-twilio/laraveltwilio"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/notification"
)

type orderNotification struct {
	envelope twilio.Envelope
}

func (n orderNotification) Messages(context.Context, any) (notification.Messages, error) {
	return notification.Messages{Channels: []any{n.envelope}}, nil
}

func main() {
	app, err := laravel.New(laravel.Options{
		Env: config.NewEnv(map[string]string{
			"APP_ENV":     "testing",
			"APP_KEY":     "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
			"TWILIO_FROM": "+12025550100",
		}),
		Packages: []laravel.Package{laraveltwilio.New()},
	})
	if err != nil {
		panic(err)
	}
	defer app.Close()

	ctx := app.Context(context.Background())
	fake, err := laraveltwilio.From(ctx).InstallFake()
	if err != nil {
		panic(err)
	}

	routes := notification.Routes{laraveltwilio.ChannelName: laraveltwilio.To("+12025550101")}
	if err := notification.Send[any](ctx, orderNotification{laraveltwilio.Text("Order ready")}, routes); err != nil {
		panic(err)
	}
	fmt.Println(fake.Sent()[0].Form.Get("Body"))
}
```

This matches [`laraveltwilio/example_test.go`](laraveltwilio/example_test.go); CI compiles and runs it.

## PHP parity

<!-- kit:parity -->
Follows [laravel-notification-channels/twilio](https://github.com/laravel-notification-channels/twilio) 4.2.0 (commit `31abf845e315`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 20 | 18 | 2 | 0 | 30 | 2026-12-14 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-twilio/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

Every deliberate difference is recorded in [`parity.toml`](parity.toml) and detailed in [Migrating from PHP](docs/migrating-from-php.md):

- **Transport and error filtering (`client.communication_and_security`):** Go replaces the PHP Twilio SDK HTTP client with a standard-library client that sets `DisableKeepAlives: true` on its default transport, rejects HTTP `3xx` redirects, caps responses at 1 MiB (`MaxResponseBytes`), filters peer and transport diagnostics through fixed canonical allowlists (`WithheldDescription`), and redacts Basic Auth credentials across formatting, logs, and JSON.
- **Framework channel adaptation (`channel.framework_adaptation`):** Laravel for Go registers the typed `"twilio"` channel and `*laraveltwilio.Service` singleton via `laraveltwilio.New(...)` (instead of PHP's deferrable provider), resolves a typed `Route` via `Notifiable.TwilioRoute()` or `PhoneNumber()` (without dynamic class-vs-name lookup), requires explicit `laraveltwilio.Text(...)` / `twilio.TextEnvelope(...)` wrapping for plain strings into typed `twilio.Envelope` values, and returns `error` instead of a Twilio SDK instance.
- **Account SID and endpoint validation:** `ParseAccountSID` requires `^AC[0-9a-fA-F]{32}$`, and `ParseEndpoint` requires `https://` outside numeric loopback (`127.0.0.0/8`, `::1`).
- **Explicitly empty `debug_to`:** Laravel environment lookups treat blank values as unset; call `cfg.SetDebugTo("")` in a configure callback if you need an explicitly empty debug override.

## Installation and configuration

Install the module, register `laraveltwilio.New()` in `bootstrap/app.go`, and configure:

| Variable | What | Default |
| --- | --- | --- |
| `TWILIO_ENABLED` | Enables or disables the `"twilio"` channel. | `true` |
| `TWILIO_ACCOUNT_SID` | Twilio Account SID (`AC` + 32 hex chars). | none |
| `TWILIO_AUTH_TOKEN` | Account Auth Token for Token Auth. | none |
| `TWILIO_USERNAME` | API Key SID (`SK...`) or username for API Key Auth (takes precedence over Token Auth). | none |
| `TWILIO_PASSWORD` | API Key secret for API Key Auth. | none |
| `TWILIO_FROM` | Default sender phone number or WhatsApp address. | none |
| `TWILIO_ALPHA_SENDER` | Alphanumeric sender ID for recipients using `ToWithAlphanumericSender`. | none |
| `TWILIO_SHORTEN_URLS` | Sends `ShortenUrls=true` on SMS/MMS/Content Template requests. | `false` |
| `TWILIO_SMS_SERVICE_SID` | Default Messaging Service SID (`MG...`). | none |
| `TWILIO_DEBUG_TO` | Overrides recipient phone number (for SMS/MMS/Content Template when non-empty and not `"0"`; for voice calls whenever explicitly set, including `"0"`). Install `twiliotest.Fake` for guaranteed zero network delivery across channel and direct sends. | none |
| `TWILIO_IGNORED_ERROR_CODES` | Comma-separated Twilio error codes (or `*`) suppressed after dispatching `NotificationFailed`. | `21608,21211,21614,21408` |
| `TWILIO_BASE_URI` | Twilio REST API base URI (`https://`, or `http://` on numeric loopback). | `https://api.twilio.com` |
| `TWILIO_TIMEOUT` | Per-request HTTP timeout (Go duration or positive integer seconds). | `30s` |
| `TWILIO_CONNECT_TIMEOUT` | TCP dial and TLS handshake timeout (Go duration or positive integer seconds). | `10s` |

See [Getting started](docs/getting-started.md), [Messages](docs/messages.md), [Configuration](docs/configuration.md), [Cookbook](docs/cookbook.md), and [Security](docs/security.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-twilio` | `go.laravel.com` v0.5.0 | v0.5.0 | v0.5.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
38 tests · 30 PHP fixtures · 8 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-twilio`](https://github.com/bowerbird-si/laravel-rust-twilio): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, and features. Contributions written with AI coding agents are welcome too; please say what you checked. Run `scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you are unsure, open an issue first.

## Credits

Based on [`laravel-notification-channels/twilio`](https://github.com/laravel-notification-channels/twilio) 4.2.0 (MIT). Its licence notice is kept in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
