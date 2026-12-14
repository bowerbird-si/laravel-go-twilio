# Testing

Test Twilio SMS, MMS, Content Template, and voice call notifications offline using `twiliotest.Fake`, `laraveltwilio.Fake`, or `httptest.NewServer` over numeric loopback HTTP.

## In-memory fake in standalone code

`twiliotest.New(...)` implements `twilio.Sender`, encodes and validates every form payload using the same rules as `*twilio.Client`, and records deep-copied snapshots without network I/O.

```go
cfg := twilio.NewConfig()
cfg.From = "+12025550100"
fake := twiliotest.New(cfg).RespondWith("SM00000000000000000000000000000001", http.StatusCreated)

_, err := fake.Send(t.Context(), "+12025550101", twilio.EnvelopeFromSms(twilio.Sms("Order shipped.")), false)
if err != nil {
	t.Fatal(err)
}

fake.AssertSentCount(t, 1)
fake.AssertSentTo(t, "+12025550101")
```

To test failure paths, call `fake.FailWith(&twilio.HTTPError{StatusCode: 400, Code: 21211, Description: "Bad Request"})`. Call `fake.Reset()` to clear recorded requests.

## Faking in Laravel for Go tests

In `APP_ENV=testing`, install the fake on the application's `*laraveltwilio.Service` with no live Twilio credentials required:

```go
fake := laraveltwilio.Fake(client)
defer laraveltwilio.From(client.Context()).RestoreFake()

if err := notification.Send[any](client.Context(), alert, routes); err != nil {
	t.Fatal(err)
}
fake.AssertSentCount(t, 1)
```

Or call `laraveltwilio.From(ctx).InstallFake()` directly when you have an application context.

## Production guard

`InstallFake()` returns an error outside `APP_ENV=testing`, and `Package.Register` refuses a `*twiliotest.Fake` configured on `Config.Sender` in `APP_ENV=production`.

## Testing HTTP transport with `httptest`

`ParseEndpoint` permits plain `http://` strictly on numeric loopback IPs (`127.0.0.0/8` and `::1`), and the default transport bypasses `HTTP_PROXY` on numeric loopback endpoints. Point `WithEndpoint` or `TWILIO_BASE_URI` at an `httptest.NewServer` URL to test Basic Auth, form encoding, Twilio JSON error codes, and redirect rejection end to end:

```go
srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_, _ = w.Write([]byte(`{"sid":"SM00000000000000000000000000000001","status":"queued"}`))
}))
defer srv.Close()
```

Use only synthetic Account SIDs (`AC00000000000000000000000000000001`), fake tokens, and reserved fictional phone numbers (`+12025550100`–`+12025550199`). Never run tests against live Twilio endpoints.
