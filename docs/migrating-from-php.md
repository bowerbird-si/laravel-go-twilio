# Migrating from PHP

This page lists each laravel-notification-channels/twilio call and its Go equivalent, for code moving from PHP.

| PHP | Go |
| --- | --- |
| `TwilioProvider` | `laraveltwilio.New()` in `laravel.Options.Packages` |
| `routeNotificationForTwilio()` | A model's `TwilioRoute() laraveltwilio.Route` method |
| `phone_number` | A model's `PhoneNumber() string` method |
| A plain string returned from `toTwilio()` | `laraveltwilio.Text(content)` in `notification.Messages.Channels` |
| `NotificationFailed` | `laraveltwilio.NotificationFailed`, registered with `laravel.Listen` |

## Differences from PHP

The Laravel for Go channel takes a typed route and a `twilio.Envelope`. Use
`ToWithAlphanumericSender` when the recipient supports the configured alphanumeric sender.
The notification API returns an error. For the response SID, send through
`laraveltwilio.From(ctx).Send` and read `SendResult.SID`.

The Go HTTP client rejects redirects, bounds response reads, and filters peer and transport error
messages. Inspect `twilio.HTTPError` with `errors.As` for the HTTP status, numeric Twilio code, or
retry delay. The built-in transport disables connection reuse.
