# Security

Understand how `laravel-go-twilio` protects Twilio Basic Auth credentials, validates endpoints and Account SIDs, and handles untrusted peer responses.

Twilio Auth Tokens and API Key secrets grant programmatic access to send billable SMS messages and place voice calls. For the full threat analysis, see the [threat model](../design/threat-model.md). To report a vulnerability, see the [security policy](../SECURITY.md).

## Controls enforced by this package

- **Credential redaction:** `Secret` and `Credentials` store secret bytes behind an unexported heap pointer so `%#v`, `%v`, `%+v`, `String`, `GoString`, `Format`, `LogValue`, and `MarshalText` never reveal the auth token or API key password. `Secret.MarshalJSON` returns an error refusing JSON serialization; `Credentials.MarshalJSON`, `laraveltwilio.Config.MarshalJSON`, and `laraveltwilio.NotificationFailed.MarshalJSON` (along with their `MarshalText` methods) emit redacted diagnostic strings so credentials, recipients, and custom error fields are never serialized into JSON output. `laraveltwilio.Service` implements redacting `String`, `GoString`, `Format`, and `LogValue` and has no exported fields, so default JSON encoding produces `{}` without exposing credentials.
- **Strict Account SID and endpoint validation:** `ParseAccountSID` enforces `^AC[0-9a-fA-F]{32}$` before constructing `/2010-04-01/Accounts/{AccountSid}/...` paths, preventing path injection. `ParseEndpoint` requires `https://` for remote hosts and allows `http://` strictly on numeric loopback IPs (`127.0.0.0/8` or `::1` without an IPv6 zone), rejecting `http://localhost`, userinfo, queries, fragments, control characters, backslashes, and `.`/`..` segments without echoing the input.
- **Redirect rejection and transport hygiene:** The HTTP client strips `Location` on `3xx` replies, disables redirects (`http.ErrUseLastResponse`), and fails on every `3xx` status even when given a custom `*http.Client`, so `Authorization: Basic` is never forwarded across hosts. The package-owned default transport enforces TLS 1.2+, sets `DisableKeepAlives: true` (preventing Go's idle HTTP/1.1 keep-alive reader from writing peer bytes to the process logger), and bypasses ambient proxy variables on numeric loopback endpoints.
- **Bounded reads and allowlisted diagnostics:** Response reads are capped at `MaxResponseBytes` (1 MiB, returning `ErrResponseTooLarge` on oversized 2xx replies). `*HTTPError` decodes the numeric Twilio error `code` and filters peer messages through a fixed canonical allowlist (`WithheldDescription` otherwise), suppressing any overlap with credentials. `*CommunicationError` emits fixed transport diagnostics. Both error types implement value-receiver safe formatters and `MarshalJSON`. `Retry-After` is parsed only when a single header value is present and is capped at 24 hours.
- **Bounded queue decoding:** `Envelope.UnmarshalJSON` enforces `MaxEnvelopeJSONBytes` (1 MiB) and a nesting limit of 32 levels before allocating decoded structures; `laraveltwilio.Route.UnmarshalJSON` is bounded to 1 KiB and rejects control characters.
- **Production fake guard:** `Package.Register` rejects `*twiliotest.Fake` in `APP_ENV=production`, and `Service.InstallFake` runs only in `APP_ENV=testing`.

## Application responsibilities

- **Protect destination phone numbers and callback URLs:** Validate user-supplied phone numbers and rate-limit SMS/call sends to prevent SMS pumping or toll fraud. Restrict `StatusCallback`, `MediaURL`, `Url`, and `FallbackURL` values to trusted HTTPS URLs you control.
- **Do not log `SendResult.Body`:** Successful response bodies are returned as raw untrusted bytes bounded to 1 MiB. Do not log them verbatim.
- **Audit custom transports:** A custom `http.RoundTripper` supplied via `WithHTTPClient` receives the `Authorization` header and controls TLS and proxy routing. Treat custom transports as trusted code.
