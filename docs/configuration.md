# Configuration

Configure `laraveltwilio` using `TWILIO_*` environment variables, Go configure callbacks, authentication mode precedence, `debug_to`, and ignored Twilio error codes.

## Environment variables

`laraveltwilio.New(...)` reads `TWILIO_*` variables from `app.Env()` first, then applies any configure callbacks passed in code.

| Variable | Purpose | Default |
| --- | --- | --- |
| `TWILIO_ENABLED` | Enables or disables the `"twilio"` channel (`false` skips delivery with zero HTTP requests and zero events). | `true` |
| `TWILIO_ACCOUNT_SID` | Twilio Account SID (`AC` + 32 hex chars). Required for both auth modes. | none |
| `TWILIO_AUTH_TOKEN` | Account Auth Token for Token Auth. | none |
| `TWILIO_USERNAME` | API Key SID (`SK...`) or username for API Key Auth. | none |
| `TWILIO_PASSWORD` | API Key secret for API Key Auth. | none |
| `TWILIO_FROM` | Default sender phone number or WhatsApp address. | none |
| `TWILIO_ALPHA_SENDER` | Alphanumeric sender ID used when a recipient opts in via `ToWithAlphanumericSender`. | none |
| `TWILIO_SHORTEN_URLS` | Adds `ShortenUrls=true` to SMS/MMS/Content Template requests. | `false` |
| `TWILIO_SMS_SERVICE_SID` | Default Messaging Service SID (`MG...`) for SMS/MMS/Content Template requests. | none |
| `TWILIO_DEBUG_TO` | Overrides the recipient phone number: for SMS/MMS/Content Template when non-empty and not `"0"`, and for voice calls whenever explicitly set (including `"0"` or `cfg.SetDebugTo("")`). Use `twiliotest.Fake` when you need guaranteed zero network delivery. | none |
| `TWILIO_IGNORED_ERROR_CODES` | Comma-separated Twilio integer error codes (or `*` for all) suppressed after dispatching `NotificationFailed`. | `21608,21211,21614,21408` |
| `TWILIO_BASE_URI` | Twilio REST API base URI (`https://`, or `http://` strictly on numeric loopback IPs). | `https://api.twilio.com` |
| `TWILIO_TIMEOUT` | Per-request HTTP timeout (Go duration such as `30s` or positive integer seconds). | `30s` |
| `TWILIO_CONNECT_TIMEOUT` | TCP dial and TLS handshake timeout (Go duration or positive integer seconds). | `10s` |

## Authentication precedence

Matching PHP `TwilioConfig` and `TwilioProvider`:

1. **API Key Auth** (`TWILIO_USERNAME` + `TWILIO_PASSWORD` + `TWILIO_ACCOUNT_SID`) takes precedence whenever all three are configured.
2. **Token Auth** (`TWILIO_ACCOUNT_SID` + `TWILIO_AUTH_TOKEN`) is used otherwise.
3. If neither pair is complete while `Enabled` is true:
   - In `APP_ENV=production`, `Package.Register` fails application boot with `twilio.ErrMissingConfig`.
   - Outside production, boot succeeds and records `Service.ConfigError()` so `APP_ENV=testing` can install a fake without real credentials; live sends still return `twilio.ErrMissingConfig`.

## Configure callbacks

```go
pkg := laraveltwilio.New(func(cfg *laraveltwilio.Config) {
	cfg.SetAccountSID(os.Getenv("TWILIO_ACCOUNT_SID"))
	cfg.SetAuthToken(os.Getenv("TWILIO_AUTH_TOKEN"))
	cfg.From = "+12025550100"
	cfg.AlphanumericSender = "ACME"
	cfg.IgnoredErrorCodes = []int{21608, 21211, 21614, 21408}
	cfg.QueueConnection = "redis"
	cfg.Queue = "sms"
})
```

`Config` redacts `AuthToken`, `Password`, `Credentials`, and custom `BaseURI` paths across `String`, `GoString`, `Format`, `LogValue`, `MarshalText`, and `MarshalJSON`.

To set an explicitly empty `DebugTo` value for voice calls (where any explicitly set `DebugTo`, including `""` or `"0"`, overrides the call recipient, while SMS, MMS, and Content Template preserve the original recipient whenever `DebugTo` is `""` or `"0"`), call `cfg.SetDebugTo("")` in a configure callback because environment lookups treat blank values as unset. Setting `TWILIO_ENABLED=false` skips `"twilio"` channel deliveries and avoids creating the default HTTP client, while an explicitly configured custom `Config.Sender` remains callable through direct `Service` methods (`Send`, `SendSMS`, `MakeCall`); install `twiliotest.Fake` when you need guaranteed zero network delivery across both channel and direct sends.

## Routing and `NotificationFailed`

Implement `laraveltwilio.Notifiable` on recipient models:

```go
func (u *User) TwilioRoute() laraveltwilio.Route {
	if u.SupportsAlphaSender {
		return laraveltwilio.ToWithAlphanumericSender(u.Phone)
	}
	return laraveltwilio.To(u.Phone)
}
```

When using `notification.Routes`, omitting the `"twilio"` entry or supplying the zero `Route{}` causes Laravel to skip the channel without calling `Channel`; pass `laraveltwilio.MissingRoute()` when you want missing-recipient validation (`ErrInvalidReceiver` + `NotificationFailed`) to run.

When a delivery fails on `laraveltwilio.Channel`, the channel always dispatches a `laraveltwilio.NotificationFailed` event on `go.laravel.com/event`. If `Config.IsIgnoredErrorCode(code)` matches (an explicit code in `IgnoredErrorCodes`, or `IgnoreAllErrors` / `*`), the channel suppresses the delivery error and returns only any error returned by an event listener (`nil` when listeners succeed); otherwise it returns the delivery error (joined with any listener error).
