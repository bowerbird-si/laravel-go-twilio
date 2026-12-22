package laraveltwilio_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/notification"

	"github.com/bowerbird-si/laravel-go-twilio"
	"github.com/bowerbird-si/laravel-go-twilio/laraveltwilio"
)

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

func TestCookbookRecipes(t *testing.T) {
	const testKey = "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="

	t.Run("SMS with alphanumeric sender", func(t *testing.T) {
		var gotForm url.Values
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("ParseForm: %v", err)
			}
			gotForm = r.PostForm
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"sid":"SM00000000000000000000000000000001","status":"queued"}`))
		}))
		defer srv.Close()

		app, err := laravel.New(laravel.Options{
			Env: config.NewEnv(map[string]string{
				"APP_ENV":             "testing",
				"APP_KEY":             testKey,
				"TWILIO_ACCOUNT_SID":  "AC00000000000000000000000000000001",
				"TWILIO_AUTH_TOKEN":   "SYNTHETIC-TWILIO-AUTH-TOKEN-0001",
				"TWILIO_FROM":         "+12025550100",
				"TWILIO_ALPHA_SENDER": "ACME",
				"TWILIO_BASE_URI":     srv.URL,
			}),
			Packages: []laravel.Package{laraveltwilio.New()},
		})
		if err != nil {
			t.Fatalf("laravel.New: %v", err)
		}
		defer app.Close()

		ctx := app.Context(context.Background())
		err = notification.Send(ctx, loginCode{Code: "482910"}, smsRecipient{
			Phone:       "+12025550101",
			AlphaSender: true,
		})
		if err != nil {
			t.Fatalf("notification.Send: %v", err)
		}
		if gotForm.Get("From") != "ACME" || gotForm.Get("ValidityPeriod") != "300" {
			t.Fatalf("unexpected form: %v", gotForm)
		}
	})

	t.Run("MMS and Content Template", func(t *testing.T) {
		var forms []url.Values
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("ParseForm: %v", err)
			}
			forms = append(forms, r.PostForm)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"sid":"SM00000000000000000000000000000001","status":"queued"}`))
		}))
		defer srv.Close()

		app, err := laravel.New(laravel.Options{
			Env: config.NewEnv(map[string]string{
				"APP_ENV":            "testing",
				"APP_KEY":            testKey,
				"TWILIO_ACCOUNT_SID": "AC00000000000000000000000000000001",
				"TWILIO_AUTH_TOKEN":  "SYNTHETIC-TWILIO-AUTH-TOKEN-0001",
				"TWILIO_FROM":        "+12025550100",
				"TWILIO_BASE_URI":    srv.URL,
			}),
			Packages: []laravel.Package{laraveltwilio.New()},
		})
		if err != nil {
			t.Fatalf("laravel.New: %v", err)
		}
		defer app.Close()

		ctx := app.Context(context.Background())
		routes := notification.Routes{laraveltwilio.ChannelName: laraveltwilio.To("+12025550101")}
		if err := notification.Send[any](ctx, receiptAlert{MediaURL: "https://example.test/media/receipt.png"}, routes); err != nil {
			t.Fatalf("MMS Send: %v", err)
		}
		waRoutes := notification.Routes{laraveltwilio.ChannelName: laraveltwilio.To("whatsapp:+12025550102")}
		if err := notification.Send[any](ctx, orderTemplate{Customer: "Jane Van Placeholder", OrderID: "Order #42"}, waRoutes); err != nil {
			t.Fatalf("Template Send: %v", err)
		}
		if len(forms) != 2 || forms[0].Get("MediaUrl") != "https://example.test/media/receipt.png" || forms[1].Get("ContentSid") != "HX00000000000000000000000000000001" {
			t.Fatalf("unexpected forms: %v", forms)
		}
	})

	t.Run("Voice call notification", func(t *testing.T) {
		var gotPath string
		var gotForm url.Values
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			if err := r.ParseForm(); err != nil {
				t.Errorf("ParseForm: %v", err)
			}
			gotForm = r.PostForm
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"sid":"CA00000000000000000000000000000001","status":"queued"}`))
		}))
		defer srv.Close()

		app, err := laravel.New(laravel.Options{
			Env: config.NewEnv(map[string]string{
				"APP_ENV":            "testing",
				"APP_KEY":            testKey,
				"TWILIO_ACCOUNT_SID": "AC00000000000000000000000000000001",
				"TWILIO_AUTH_TOKEN":  "SYNTHETIC-TWILIO-AUTH-TOKEN-0001",
				"TWILIO_FROM":        "+12025550100",
				"TWILIO_BASE_URI":    srv.URL,
			}),
			Packages: []laravel.Package{laraveltwilio.New()},
		})
		if err != nil {
			t.Fatalf("laravel.New: %v", err)
		}
		defer app.Close()

		ctx := app.Context(context.Background())
		err = notification.Send[any](ctx, pagerCall{
			TwiMLURL:    "https://example.test/twiml/alert",
			FallbackURL: "https://example.test/twiml/fallback",
		}, notification.Routes{
			laraveltwilio.ChannelName: laraveltwilio.To("+12025550102"),
		})
		if err != nil {
			t.Fatalf("Call Send: %v", err)
		}
		if gotPath != "/2010-04-01/Accounts/AC00000000000000000000000000000001/Calls.json" || gotForm.Get("FallbackMethod") != "POST" {
			t.Fatalf("unexpected call request: path=%q form=%v", gotPath, gotForm)
		}
	})

	t.Run("NotificationFailed and ignored error code 21211", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"code":21211,"message":"Invalid To phone number"}`))
		}))
		defer srv.Close()

		var failed []laraveltwilio.NotificationFailed
		app, err := laravel.New(laravel.Options{
			Env: config.NewEnv(map[string]string{
				"APP_ENV":            "testing",
				"APP_KEY":            testKey,
				"TWILIO_ACCOUNT_SID": "AC00000000000000000000000000000001",
				"TWILIO_AUTH_TOKEN":  "SYNTHETIC-TWILIO-AUTH-TOKEN-0001",
				"TWILIO_FROM":        "+12025550100",
				"TWILIO_BASE_URI":    srv.URL,
			}),
			Packages: []laravel.Package{laraveltwilio.New()},
			Listeners: []laravel.Listener{
				laravel.Listen(func(_ context.Context, ev laraveltwilio.NotificationFailed) error {
					failed = append(failed, ev)
					return nil
				}),
			},
		})
		if err != nil {
			t.Fatalf("laravel.New: %v", err)
		}
		defer app.Close()

		ctx := app.Context(context.Background())

		err = notification.Send[any](ctx, twilioNotification{laraveltwilio.Text("Hello")}, notification.Routes{
			laraveltwilio.ChannelName: laraveltwilio.To("+12025550101"),
		})
		if err != nil {
			t.Fatalf("expected ignored 21211 error to be suppressed, got %v", err)
		}
		if len(failed) != 1 || failed[0].Code != 21211 {
			t.Fatalf("expected 1 NotificationFailed with code 21211, got %+v", failed)
		}
	})
}
