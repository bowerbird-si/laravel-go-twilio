# Getting started

Install `laravel-go-twilio`, build a Twilio SMS or voice call message, and register the `"twilio"` notification channel in Laravel for Go.

## Prerequisites

- Go 1.27 or newer.
- A Twilio Account SID (`AC...`) with either an Auth Token or an API Key (`SK...`) and secret.
- For Laravel integration: `go.laravel.com` v0.5.0.

## Install

```shellscript
go get github.com/bowerbird-si/laravel-go-twilio
```

The module contains three packages:

- `github.com/bowerbird-si/laravel-go-twilio` (`twilio`): standard-library-only message builders, `Envelope`, `Config`, `Credentials`, `Endpoint`, and Twilio REST API client.
- `github.com/bowerbird-si/laravel-go-twilio/laraveltwilio`: Laravel for Go package, `"twilio"` notification channel, `NotificationFailed` event, and `Service`.
- `github.com/bowerbird-si/laravel-go-twilio/twiliotest`: standard-library-only in-memory fake for tests.

## Minimal standalone example

Send an SMS using `twiliotest.Fake` (or pass a configured `*twilio.Client` in production):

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

To construct a live client against `https://api.twilio.com`:

```go
sid, err := twilio.ParseAccountSID(os.Getenv("TWILIO_ACCOUNT_SID"))
if err != nil {
	return err
}
tok, err := twilio.NewSecret(os.Getenv("TWILIO_AUTH_TOKEN"))
if err != nil {
	return err
}
creds, err := twilio.TokenAuth(sid, tok)
if err != nil {
	return err
}

cfg := twilio.NewConfig()
cfg.Credentials = creds
cfg.From = os.Getenv("TWILIO_FROM")

client, err := twilio.NewClient(cfg)
if err != nil {
	return err
}
result, err := client.SendSMS(ctx, "+12025550101", twilio.Sms("Order #42 shipped."), false)
```

## Laravel for Go setup

Register `laraveltwilio.New()` in your application options and set `TWILIO_ACCOUNT_SID`, `TWILIO_AUTH_TOKEN` (or `TWILIO_USERNAME` and `TWILIO_PASSWORD`), and `TWILIO_FROM` (or `TWILIO_SMS_SERVICE_SID`):

```go
opts := laravel.Options{
	Packages: []laravel.Package{
		laraveltwilio.New(),
	},
}
```

Implement `laraveltwilio.Notifiable` on a recipient or pass `notification.Routes`:

```go
routes := notification.Routes{
	laraveltwilio.ChannelName: laraveltwilio.To("+12025550101"),
}
err := notification.Send[any](ctx, orderNotification, routes)
```

## Next

- Explore SMS, MMS, Content Template, and voice call builders in [Messages](messages.md).
- Configure auth precedence, `debug_to`, and ignored error codes in [Configuration](configuration.md).
- See complete end-to-end recipes in [Cookbook](cookbook.md).
