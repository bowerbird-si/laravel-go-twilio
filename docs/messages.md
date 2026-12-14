# Messages

Build immutable Twilio SMS, MMS, Content Template, and voice call payloads that encode to `application/x-www-form-urlencoded` form fields matching `laravel-notification-channels/twilio` 4.2.0 and `twilio/sdk` 8.15.0.

Every builder is a value type whose setter methods return a modified copy without mutating the receiver.

## SMS (`SmsMessage`)

Create an SMS with `twilio.Sms(content)` or `twilio.NewSmsMessage(content)` and wrap it in `twilio.EnvelopeFromSms(...)` (or `laraveltwilio.Text(content)` for a plain text SMS).

```go
sms := twilio.Sms("Deployment ready").
	From("+12025550110").
	MessagingServiceSID("MG00000000000000000000000000000001").
	StatusCallback("https://example.test/callbacks/sms").
	ApplicationSID("AP00000000000000000000000000000001").
	ForceDelivery(true).
	MaxPrice(0.05).
	ProvideFeedback(true).
	ValidityPeriod(120).
	Attempt(2).
	ContentRetention("discard").
	AddressRetention("obfuscate").
	SmartEncoded(true).
	PersistentAction("geo:37.787890,-122.391664|Office").
	ScheduleType("fixed").
	SendAt("2026-12-15T12:00:00Z").
	SendAsMms(true).
	RiskCheck("disable")
```

Wire encoding rules matching PHP:

- `Body` trims leading and trailing `" \n\r\t\v\x00"` (matching PHP `trim()`, preserving form feed `\f` and Unicode NBSP) and is always emitted.
- Optional parameters follow PHP truthiness: `false`, `0`, `0.0`, `""`, and empty slices are omitted; `true` booleans serialize as `"true"`.
- `From` precedence: message `From` -> message `Sender` (alphanumeric sender) -> config `From`. When `useAlphanumericSender` is true and `Config.AlphanumericSender` is set, the config alphanumeric sender overrides message `From`.
- `MessagingServiceSid` falls back to `Config.SMSServiceSID`. Either `From` or `MessagingServiceSid` must be non-empty, or encoding returns `twilio.ErrMissingFrom`.
- When `Config.ShortenURLs` is true, `ShortenUrls=true` is added.
- `StatusCallbackMethod` is stored on `SmsMessage` for builder parity and omitted from `POST /Messages.json`, matching `twilio/sdk` 8.15.0.

## MMS (`MmsMessage`)

Create an MMS with `twilio.Mms(content)` or `twilio.NewMmsMessage(content)` and set `MediaURL(url)`:

```go
mms := twilio.Mms("Receipt attached").
	MediaURL("https://example.test/media/receipt.png").
	StatusCallback("https://example.test/callbacks/mms")
```

`MmsMessage` supports all `SmsMessage` options and emits `MediaUrl` when non-empty.

## Content Templates (`ContentTemplateMessage`)

Create a Content Template message (for example for WhatsApp templates) with `twilio.ContentTemplate(contentSID)` or `twilio.NewContentTemplateMessage()`:

```go
tpl := twilio.ContentTemplate("HX00000000000000000000000000000001").
	From("whatsapp:+12025550100").
	ContentVariables(map[string]any{
		"1": "Jane Van Placeholder",
		"2": "Order #42",
	})
```

`ContentVariables` encodes the map as a JSON string in the `ContentVariables` form field. `Body` is still emitted (`""` when empty), matching PHP `TwilioContentTemplateMessage`.

## Voice calls (`CallMessage`)

Create a voice call pointing to a TwiML URL with `twilio.Call(url)` or `twilio.NewCallMessage(url)` (or set it via `.URL(url)`):

```go
call := twilio.Call("https://example.test/twiml/welcome").
	From("+12025550112").
	Method("GET").
	FallbackURL("https://example.test/twiml/fallback").
	FallbackMethod("POST").
	StatusCallback("https://example.test/callbacks/call").
	StatusCallbackMethod("PUT")
```

Wire encoding rules for `POST /Calls.json`:

- `Url` trims leading and trailing `" \n\r\t\v\x00"` (matching PHP `trim()`) and is always emitted.
- `From` is required (calls do not fall back to `MessagingServiceSid`); missing `From` returns `twilio.ErrMissingFrom`.
- `Status` (with constants `CallStatusCanceled` and `CallStatusCompleted`) is stored on `CallMessage` for builder parity and omitted from `POST /Calls.json`, matching `twilio/sdk` 8.15.0.

## Queued `Envelope` serialization

`twilio.Envelope` wraps any of the four message kinds and implements `MarshalJSON` and `UnmarshalJSON` for queued Laravel for Go notifications. Decoding enforces `MaxEnvelopeJSONBytes` (1 MiB) and a nesting limit of 32 levels before materializing structures.
