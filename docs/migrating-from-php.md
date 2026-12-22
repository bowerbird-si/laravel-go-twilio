# Migrating from PHP

Side-by-side mapping from `laravel-notification-channels/twilio` 4.2.0 (PHP) to `laravel-go-twilio`, including every deliberate difference and migration trap.

## Before and after

In PHP:

```php
use NotificationChannels\Twilio\TwilioSmsMessage;

public function toTwilio($notifiable)
{
    return (new TwilioSmsMessage())
        ->content("Your {$notifiable->service} account was approved!")
        ->from('+12025550100')
        ->statusCallback('https://example.test/callbacks/sms');
}
```

In Go:

```go
func (n accountApproved) Messages(_ context.Context, user *User) (notification.Messages, error) {
	sms := twilio.Sms("Your " + user.Service + " account was approved!").
		From("+12025550100").
		StatusCallback("https://example.test/callbacks/sms")
	return notification.Messages{
		Channels: []any{twilio.EnvelopeFromSms(sms)},
	}, nil
}
```

## API and configuration mapping

| PHP (`laravel-notification-channels/twilio` 4.2.0) | Go (`laravel-go-twilio`) |
| --- | --- |
| `TwilioSmsMessage::create($body)` | `twilio.Sms(body)` / `twilio.NewSmsMessage(body)` |
| `TwilioMmsMessage::create($body)->mediaUrl($u)` | `twilio.Mms(body).MediaURL(u)` |
| `TwilioContentTemplateMessage::create()->contentSid($s)->contentVariables($v)` | `twilio.ContentTemplate(s).ContentVariables(v)` |
| `TwilioCallMessage::create($url)->url($u)` | `twilio.Call(url)` / `.URL(u)` |
| Plain string return from `toTwilio()` | `laraveltwilio.Text(body)` / `twilio.TextEnvelope(body)` |
| `TwilioCallMessage::STATUS_CANCELED` / `STATUS_COMPLETED` | `twilio.CallStatusCanceled` / `twilio.CallStatusCompleted` |
| `TwilioConfig` | `twilio.Config` / `laraveltwilio.Config` |
| `Twilio::sendMessage($msg, $to, $useAlpha)` | `client.Send(ctx, to, env, useAlpha)` |
| `TwilioChannel` (`'twilio'`) | `laraveltwilio.Channel` (`laraveltwilio.ChannelName`) |
| `TwilioProvider` | `laraveltwilio.New(...)` |
| `routeNotificationForTwilio()` / `$notifiable->phone_number` | `Notifiable.TwilioRoute() Route` / `PhoneNumber() string` |
| `canReceiveAlphanumericSender()` | `laraveltwilio.ToWithAlphanumericSender(phone)` |
| `NotificationFailed` event | `laraveltwilio.NotificationFailed` on `go.laravel.com/event` |
| `InvalidConfigException::missingConfig()` | `twilio.ErrMissingConfig` |
| `CouldNotSendNotification::missingFrom()` | `twilio.ErrMissingFrom` |
| `CouldNotSendNotification::invalidReceiver()` | `twilio.ErrInvalidReceiver` |
| `CouldNotSendNotification::invalidMessageObject()` | `twilio.ErrInvalidMessage` |
| `Twilio\Exceptions\RestException` | `*twilio.HTTPError` (`twilio.ErrHTTPError`, numeric `.Code`) |
| `config('twilio-notification-channel.*')` | `TWILIO_*` env vars or `laraveltwilio.Config` callback |

## Deliberate differences from PHP

Every deliberate difference is tracked as `diverged` in [`parity.toml`](../parity.toml):

1. **Transport and error filtering (`client.communication_and_security`):** Go uses a standard-library HTTP client with `DisableKeepAlives: true`, 3xx redirect rejection, a 1 MiB response cap (`MaxResponseBytes`), canonical allowlisted peer error phrases (`WithheldDescription` otherwise), fixed transport diagnostics, and credential redaction across formatting, logs, and errors.
2. **Framework channel adaptation (`channel.framework_adaptation`):** Laravel for Go registers the typed `"twilio"` channel and `*laraveltwilio.Service` singleton via `laraveltwilio.New(...)` (instead of PHP's deferrable provider), resolves a typed `Route` (phone number plus optional alphanumeric-sender flag), delivers typed `twilio.Envelope` values, and returns `error` instead of a Twilio SDK instance.

## Migration traps

- **Immutable builders:** Every Go builder method returns a modified copy. Assign the returned value when chaining (`sms = sms.From(...)`).
- **Explicitly empty or `"0"` `DebugTo`:** For SMS, MMS, and Content Template messages, `DebugTo` overrides the recipient only when non-empty and not `"0"`; for voice calls, any explicitly set `DebugTo` (including `"0"` or `cfg.SetDebugTo("")`) overrides the recipient. Because Laravel environment lookups treat blank values as unset, use `cfg.SetDebugTo("")` in a configure callback if you need that voice-call behavior. Setting `TWILIO_ENABLED=false` disables `"twilio"` channel deliveries and default client creation (a custom `Config.Sender` remains active for direct `Service.Send*` calls); install `twiliotest.Fake` when you need guaranteed zero network delivery across both channel and direct sends.
- **Wire fields dropped by `twilio/sdk` 8.15.0:** `SmsMessage.StatusCallbackMethod` is omitted from `POST /Messages.json` and `CallMessage.Status` is omitted from `POST /Calls.json`, matching PHP's exact wire behavior.
- **Strict Account SID validation:** `TWILIO_ACCOUNT_SID` must match `^AC[0-9a-fA-F]{32}$`.
