# Cookbook

Task-oriented recipes for sending Twilio SMS, MMS, Content Template, and voice call notifications in Go and Laravel for Go. Every recipe on this page is compiled and tested in `laraveltwilio/cookbook_test.go`.

## Send an SMS with alphanumeric sender support

**Goal:** Deliver an SMS to a `Notifiable` user and automatically switch to the configured `TWILIO_ALPHA_SENDER` when the recipient supports alphanumeric sender IDs.

**Setup:** Register `laraveltwilio.New()` with `TWILIO_FROM` and `TWILIO_ALPHA_SENDER`.

```go
type smsRecipient struct {
	Phone       string
	AlphaSender bool
}

func (r smsRecipient) TwilioRoute() laraveltwilio.Route {
	if r.AlphaSender {
		return laraveltwilio.ToWithAlphanumericSender(r.Phone)
	}
	return laraveltwilio.To(r.Phone)
}

type loginCode struct {
	Code string
}

func (n loginCode) Messages(_ context.Context, _ smsRecipient) (notification.Messages, error) {
	return notification.Messages{
		Channels: []any{
			twilio.EnvelopeFromSms(
				twilio.Sms("Your verification code is " + n.Code).ValidityPeriod(300),
			),
		},
	}, nil
}

err := notification.Send(ctx, loginCode{Code: "482910"}, smsRecipient{
	Phone:       "+12025550101",
	AlphaSender: true,
})
```

**How it works and pitfalls:** When `ToWithAlphanumericSender` is returned and `TWILIO_ALPHA_SENDER` is configured, the channel overrides `From` with the alphanumeric sender on SMS requests. Voice calls always use `From` rather than an alphanumeric sender.

## Send an MMS or WhatsApp Content Template

**Goal:** Send media attachments with `MmsMessage` or structured template variables with `ContentTemplateMessage`.

**Setup:** Configure `laraveltwilio.New()` with a sender number or `TWILIO_SMS_SERVICE_SID`.

```go
type receiptAlert struct {
	MediaURL string
}

func (n receiptAlert) Messages(_ context.Context, _ any) (notification.Messages, error) {
	mms := twilio.Mms("Your receipt is attached.").
		MediaURL(n.MediaURL).
		StatusCallback("https://example.test/callbacks/mms")
	return notification.Messages{
		Channels: []any{twilio.EnvelopeFromMms(mms)},
	}, nil
}

type orderTemplate struct {
	Customer string
	OrderID  string
}

func (n orderTemplate) Messages(_ context.Context, _ any) (notification.Messages, error) {
	tpl := twilio.ContentTemplate("HX00000000000000000000000000000001").
		From("whatsapp:+12025550100").
		ContentVariables(map[string]any{
			"1": n.Customer,
			"2": n.OrderID,
		})
	return notification.Messages{
		Channels: []any{twilio.EnvelopeFromContentTemplate(tpl)},
	}, nil
}
```

**How it works and pitfalls:** `ContentTemplateMessage` emits `Body: ""` alongside `ContentSid` and JSON-encoded `ContentVariables`, matching `laravel-notification-channels/twilio` 4.2.0.

## Place a voice call notification

**Goal:** Trigger an outbound Twilio voice call pointing at a TwiML URL with fallback handling.

**Setup:** Set `TWILIO_FROM` (or call `.From(...)` on the `CallMessage`, because voice calls require a `From` number and do not fall back to `MessagingServiceSid`).

```go
type pagerCall struct {
	TwiMLURL    string
	FallbackURL string
}

func (n pagerCall) Messages(_ context.Context, _ any) (notification.Messages, error) {
	call := twilio.Call(n.TwiMLURL).
		Method("GET").
		FallbackURL(n.FallbackURL).
		FallbackMethod("POST").
		StatusCallback("https://example.test/callbacks/call").
		StatusCallbackMethod("PUT")
	return notification.Messages{
		Channels: []any{twilio.EnvelopeFromCall(call)},
	}, nil
}

err := notification.Send[any](ctx, pagerCall{
	TwiMLURL:    "https://example.test/twiml/alert",
	FallbackURL: "https://example.test/twiml/fallback",
}, notification.Routes{
	laraveltwilio.ChannelName: laraveltwilio.To("+12025550102"),
})
```

**How it works and pitfalls:** Voice calls post to `/2010-04-01/Accounts/{AccountSid}/Calls.json`. If neither `CallMessage.From` nor `TWILIO_FROM` is set, encoding fails with `twilio.ErrMissingFrom`.

## Observe `NotificationFailed` and handle ignored error codes

**Goal:** Record failed Twilio deliveries via `go.laravel.com/event` while letting Twilio error code `21211` (invalid `To` number) fail silently according to `TWILIO_IGNORED_ERROR_CODES`.

**Setup:** Register a `laravel.Listen` handler for `laraveltwilio.NotificationFailed` in `laravel.Options{Listeners: ...}`.

```go
var failed []laraveltwilio.NotificationFailed
app, err := laravel.New(laravel.Options{
	Packages: []laravel.Package{laraveltwilio.New()},
	Listeners: []laravel.Listener{
		laravel.Listen(func(_ context.Context, ev laraveltwilio.NotificationFailed) error {
			failed = append(failed, ev)
			return nil
		}),
	},
})

// Default IgnoredErrorCodes includes 21211: NotificationFailed fires, and Send returns nil.
err = notification.Send[any](ctx, alert, notification.Routes{
	laraveltwilio.ChannelName: laraveltwilio.To("+12025550101"),
})
```

**How it works and pitfalls:** Non-ignored Twilio errors (such as `20003` authentication failure) still fire `NotificationFailed` AND return the underlying `*twilio.HTTPError` to the caller.
