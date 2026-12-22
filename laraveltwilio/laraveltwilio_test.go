package laraveltwilio_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bowerbird-si/laravel-go-twilio"
	"github.com/bowerbird-si/laravel-go-twilio/internal/conformance"
	"github.com/bowerbird-si/laravel-go-twilio/laraveltwilio"
	"github.com/bowerbird-si/laravel-go-twilio/twiliotest"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/notification"
	"go.laravel.com/queue"
	"go.laravel.com/queuetest"
)

type phoneRecipient struct {
	phone string
	alpha bool
}

func (r phoneRecipient) PhoneNumber() string                { return r.phone }
func (r phoneRecipient) CanReceiveAlphanumericSender() bool { return r.alpha }

type routedRecipient struct {
	route laraveltwilio.Route
	phoneRecipient
}

func (r routedRecipient) TwilioRoute() laraveltwilio.Route { return r.route }

type twilioNotification struct{ message twilio.Envelope }

func (n twilioNotification) Messages(context.Context, any) (notification.Messages, error) {
	return notification.Messages{Channels: []any{n.message}}, nil
}

func appOptions(env map[string]string, pkg laravel.Package, listeners ...laravel.Listener) laravel.Options {
	settings := map[string]string{
		"APP_ENV":          "testing",
		"APP_KEY":          "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"QUEUE_CONNECTION": "sync",
		"LOG_CHANNEL":      "null",
	}
	maps.Copy(settings, env)
	return laravel.Options{
		Env: config.NewEnv(settings), Packages: []laravel.Package{pkg}, Listeners: listeners,
	}
}

func appContext(t *testing.T, opts laravel.Options) context.Context {
	t.Helper()
	app, err := laravel.New(opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := app.Close(); err != nil {
			t.Error(err)
		}
	})
	return app.Context(t.Context())
}

func TestProviderConfig(t *testing.T) {
	defaults := laraveltwilio.From(appContext(t, appOptions(nil, laraveltwilio.New()))).Config()
	if !defaults.Enabled || defaults.ShortenURLs || defaults.BaseURI != twilio.DefaultBaseURI ||
		defaults.Timeout != twilio.DefaultTimeout || defaults.ConnectTimeout != twilio.DefaultConnectTimeout ||
		!slices.Equal(defaults.IgnoredErrorCodes, twilio.DefaultIgnoredCodes()) {
		t.Error("unexpected provider defaults")
	}
	env := map[string]string{
		"TWILIO_ENABLED": "off", "TWILIO_ACCOUNT_SID": conformance.AccountSID,
		"TWILIO_AUTH_TOKEN": conformance.AuthToken, "TWILIO_USERNAME": conformance.Username,
		"TWILIO_PASSWORD": conformance.Password, "TWILIO_FROM": conformance.From,
		"TWILIO_ALPHA_SENDER": conformance.Alpha, "TWILIO_SHORTEN_URLS": "1",
		"TWILIO_SMS_SERVICE_SID": "MG00000000000000000000000000000001",
		"TWILIO_DEBUG_TO":        "+12025550199", "TWILIO_IGNORED_ERROR_CODES": "21211, 21608,*",
		"TWILIO_BASE_URI": "https://example.test/twilio", "TWILIO_TIMEOUT": "2",
		"TWILIO_CONNECT_TIMEOUT": "300ms",
	}
	cfg := laraveltwilio.From(appContext(t, appOptions(env, laraveltwilio.New()))).Config()
	if cfg.Enabled || !cfg.ShortenURLs || cfg.AccountSID.String() != conformance.AccountSID ||
		cfg.AuthToken.ExposeSecret() != conformance.AuthToken || cfg.Username != conformance.Username ||
		cfg.Password.ExposeSecret() != conformance.Password || cfg.From != conformance.From ||
		cfg.AlphanumericSender != conformance.Alpha || cfg.SMSServiceSID != env["TWILIO_SMS_SERVICE_SID"] ||
		!cfg.HasDebugTo || cfg.DebugTo != env["TWILIO_DEBUG_TO"] || cfg.BaseURI != env["TWILIO_BASE_URI"] ||
		cfg.Timeout != 2*time.Second || cfg.ConnectTimeout != 300*time.Millisecond ||
		!slices.Equal(cfg.IgnoredErrorCodes, []int{21211, 21608}) || !cfg.IsIgnoredErrorCode(1) {
		t.Error("TWILIO_* settings were not loaded")
	}

	override := laraveltwilio.New(func(cfg *laraveltwilio.Config) {
		cfg.SetDebugTo("")
	})
	cfg = laraveltwilio.From(appContext(t, appOptions(env, override))).Config()
	if !cfg.HasDebugTo || cfg.DebugTo != "" {
		t.Error("explicit empty debug destination was lost")
	}
}

func TestProviderGuards(t *testing.T) {
	for _, tc := range []struct {
		name      string
		env       map[string]string
		pkg       *laraveltwilio.Package
		wantError error
	}{
		{name: "nil package"},
		{name: "production missing credentials", env: map[string]string{"APP_ENV": "production"}, pkg: laraveltwilio.New(), wantError: twilio.ErrMissingConfig},
		{name: "fake in production", env: map[string]string{"APP_ENV": "production"}, pkg: laraveltwilio.New(func(cfg *laraveltwilio.Config) { cfg.Sender = twiliotest.New() })},
		{name: "bad account SID", env: map[string]string{"TWILIO_ACCOUNT_SID": "synthetic-bad-value"}, pkg: laraveltwilio.New(), wantError: twilio.ErrInvalidAccountSID},
		{name: "bad token", env: map[string]string{"TWILIO_AUTH_TOKEN": "synthetic-bad-value:token"}, pkg: laraveltwilio.New(), wantError: twilio.ErrInvalidConfig},
		{name: "bad username", env: map[string]string{"TWILIO_USERNAME": "synthetic-bad-value:key"}, pkg: laraveltwilio.New(), wantError: twilio.ErrInvalidConfig},
		{name: "bad password", pkg: laraveltwilio.New(func(cfg *laraveltwilio.Config) { cfg.SetPassword("synthetic-bad-value:password") }), wantError: twilio.ErrInvalidConfig},
		{name: "invalid boolean", env: map[string]string{"TWILIO_ENABLED": "synthetic-bad-value"}, pkg: laraveltwilio.New()},
		{name: "empty code entry", env: map[string]string{"TWILIO_IGNORED_ERROR_CODES": "*, ,21211"}, pkg: laraveltwilio.New()},
		{name: "bad code entry", env: map[string]string{"TWILIO_IGNORED_ERROR_CODES": "*,synthetic-bad-value"}, pkg: laraveltwilio.New()},
		{name: "timeout overflow", env: map[string]string{"TWILIO_TIMEOUT": "9223372036854775807"}, pkg: laraveltwilio.New()},
		{name: "invalid connect timeout", pkg: laraveltwilio.New(func(cfg *laraveltwilio.Config) { cfg.ConnectTimeout = -time.Second })},
		{name: "invalid endpoint", env: map[string]string{"TWILIO_BASE_URI": "http://example.test/synthetic-bad-value"}, pkg: laraveltwilio.New(), wantError: twilio.ErrInvalidEndpoint},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app, err := laravel.New(appOptions(tc.env, tc.pkg))
			if err == nil {
				_ = app.Close()
				t.Fatal("expected registration to fail")
			}
			if tc.wantError != nil && !errors.Is(err, tc.wantError) {
				t.Errorf("registration error = %v, want %v", err, tc.wantError)
			}
			if strings.Contains(err.Error(), "synthetic-bad-value") {
				t.Error("registration error echoed invalid configuration")
			}
		})
	}

	ctx := appContext(t, appOptions(map[string]string{"APP_ENV": "production", "TWILIO_ENABLED": "false"}, laraveltwilio.New()))
	if _, err := laraveltwilio.From(ctx).InstallFake(); err == nil {
		t.Error("InstallFake succeeded in production")
	}
}

func TestServiceFakeLifecycle(t *testing.T) {
	client := laraveltest.New(t, appOptions(map[string]string{"TWILIO_FROM": conformance.From}, laraveltwilio.New()))
	ctx := client.Context()
	service := laraveltwilio.From(ctx)
	if service != laraveltwilio.From(ctx) {
		t.Fatal("service is not app-scoped")
	}
	other := laraveltwilio.From(appContext(t, appOptions(nil, laraveltwilio.New())))
	cfg := service.Config()
	cfg.IgnoredErrorCodes[0] = 0
	if service.Config().IsIgnoredErrorCode(0) {
		t.Error("config snapshot modified the active ignored-error policy")
	}
	if !errors.Is(service.ConfigError(), twilio.ErrMissingConfig) {
		t.Fatalf("config error = %v, want ErrMissingConfig", service.ConfigError())
	}
	if _, err := laraveltwilio.SendSMS(ctx, conformance.To, twilio.Sms("before fake"), false); !errors.Is(err, twilio.ErrMissingConfig) {
		t.Fatalf("send error = %v, want ErrMissingConfig", err)
	}

	fake := laraveltwilio.Fake(client).RespondWith(conformance.MessageSID, 201)
	if !service.IsFaked() || other.IsFaked() {
		t.Fatal("installed fake was not scoped to the test application")
	}
	sender, err := service.Sender()
	if err != nil || sender != fake {
		t.Fatalf("active sender differs from the fake: %v", err)
	}
	send := []func() (*twilio.SendResult, error){
		func() (*twilio.SendResult, error) {
			return laraveltwilio.Send(ctx, conformance.To, laraveltwilio.Text("generic send"), false)
		},
		func() (*twilio.SendResult, error) {
			return laraveltwilio.SendSMS(ctx, conformance.To, twilio.Sms("direct SMS"), false)
		},
		func() (*twilio.SendResult, error) {
			return service.SendMMS(ctx, conformance.To, twilio.Mms("attachment").MediaURL("https://example.test/photo"), false)
		},
		func() (*twilio.SendResult, error) {
			return service.SendContentTemplate(ctx, conformance.To, twilio.ContentTemplate("HX00000000000000000000000000000001"), false)
		},
		func() (*twilio.SendResult, error) {
			return laraveltwilio.MakeCall(ctx, conformance.To, twilio.Call("https://example.test/twiml"))
		},
	}
	for i, deliver := range send {
		result, err := deliver()
		if err != nil || result == nil || result.SID != conformance.MessageSID {
			t.Fatalf("fake delivery %d: result = %+v, error = %v", i, result, err)
		}
	}
	fake.AssertSentCount(t, len(send))

	service.RestoreFake()
	if service.IsFaked() {
		t.Error("fake remained active after RestoreFake")
	}
	if _, err := service.Sender(); !errors.Is(err, twilio.ErrMissingConfig) {
		t.Errorf("restored sender error = %v, want ErrMissingConfig", err)
	}
}

func TestQueueDelivery(t *testing.T) {
	cfg := twilio.NewConfig()
	cfg.From = conformance.From
	cfg.AlphanumericSender = conformance.Alpha
	fake := twiliotest.New(cfg)
	opts := appOptions(map[string]string{"APP_ENV": "local"}, laraveltwilio.New(func(cfg *laraveltwilio.Config) {
		cfg.Sender = fake
		cfg.QueueConnection = "twilio-sync"
		cfg.Queue = "twilio-notifications"
	}))
	opts.QueueConnections = map[string]queue.Connection{"twilio-sync": {Driver: queue.SyncDriver}}
	ctx := appContext(t, opts)

	n := twilioNotification{laraveltwilio.Text("Queued SMS")}
	routes := notification.Routes{laraveltwilio.ChannelName: laraveltwilio.ToWithAlphanumericSender(conformance.To)}
	if err := notification.Queue[any](ctx, n, routes); err != nil {
		t.Fatal(err)
	}
	fake.AssertSentTo(t, conformance.To, func(record twiliotest.Record) bool {
		return record.Form.Get("Body") == "Queued SMS" &&
			record.UseAlphanumericSender && record.Form.Get("From") == conformance.Alpha
	})

	recorder := &queuetest.Fake{}
	if !queue.From(ctx).Fake(recorder) {
		t.Fatal("queue recorder already installed")
	}
	if err := notification.Queue[any](ctx, n, routes); err != nil {
		t.Fatal(err)
	}
	jobs := recorder.Pushed[any]()
	if len(jobs) != 1 || jobs[0].Connection != "twilio-sync" || jobs[0].Queue != "twilio-notifications" {
		t.Errorf("unexpected queued jobs: %+v", jobs)
	}
}

func TestFailureDispatch(t *testing.T) {
	listenerErr := errors.New("synthetic listener failure")
	for _, tc := range []struct {
		name       string
		notifiable any
		message    twilio.Envelope
		cause      error
		ignore     bool
	}{
		{"missing interface", struct{}{}, laraveltwilio.Text("missing route"), twilio.ErrInvalidReceiver, false},
		{"empty typed route overrides phone", routedRecipient{phoneRecipient: phoneRecipient{phone: conformance.To}}, laraveltwilio.Text("missing route"), twilio.ErrInvalidReceiver, false},
		{"explicit missing route", notification.Routes{laraveltwilio.ChannelName: laraveltwilio.MissingRoute()}, laraveltwilio.Text("missing route"), twilio.ErrInvalidReceiver, false},
		{"missing envelope", phoneRecipient{phone: conformance.To}, twilio.Envelope{}, twilio.ErrInvalidMessage, false},
		{"ignored validation error", phoneRecipient{phone: conformance.To}, twilio.Envelope{}, twilio.ErrInvalidMessage, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls int
			listener := laravel.Listen(func(_ context.Context, failure laraveltwilio.NotificationFailed) error {
				calls++
				if !errors.Is(failure.Err, tc.cause) || failure.Code != 0 || failure.Channel != laraveltwilio.ChannelName {
					t.Errorf("unexpected validation failure event: %v", failure)
				}
				return listenerErr
			})
			ctx := appContext(t, appOptions(nil, laraveltwilio.New(func(cfg *laraveltwilio.Config) {
				cfg.IgnoreAllErrors = tc.ignore
			}), listener))
			err := notification.Send(ctx, twilioNotification{tc.message}, tc.notifiable)
			if calls != 1 || !errors.Is(err, listenerErr) || errors.Is(err, tc.cause) == tc.ignore {
				t.Errorf("dispatch calls = %d, error = %v, ignore delivery error = %t", calls, err, tc.ignore)
			}
		})
	}
}

func TestRouteJSON(t *testing.T) {
	for _, route := range []laraveltwilio.Route{
		{}, laraveltwilio.MissingRoute(), laraveltwilio.To(conformance.To),
		laraveltwilio.ToWithAlphanumericSender(conformance.To),
		laraveltwilio.To(strings.Repeat("ø", 128)),
	} {
		data, err := json.Marshal(route)
		if err != nil {
			t.Fatal(err)
		}
		var decoded laraveltwilio.Route
		if err := json.Unmarshal(data, &decoded); err != nil || decoded != route {
			t.Fatalf("route did not round-trip: %v", err)
		}
	}
	previous := laraveltwilio.To(conformance.To)
	for _, data := range []string{
		`{}`, `[]`, `{"to":null}`, `{"to":"","alphanumeric":true}`, `{"to":"+12025550101\n"}`,
		`{"to":"+12025550101\u2028"}`, `{"to":"   "}`, `{"to":"` + strings.Repeat("x", 129) + `"}`,
		strings.Repeat(" ", 1021) + "null",
	} {
		route := previous
		if err := route.UnmarshalJSON([]byte(data)); !errors.Is(err, twilio.ErrInvalidReceiver) || route != previous {
			t.Errorf("invalid input should preserve the existing route: %v", err)
		}
	}
	if _, err := json.Marshal(laraveltwilio.To(conformance.To + "\n")); !errors.Is(err, twilio.ErrInvalidReceiver) {
		t.Errorf("encoding a route with a newline returned %v", err)
	}
}

func TestRedaction(t *testing.T) {
	const endpointPath = "synthetic-private-path"
	ctx := appContext(t, appOptions(nil, laraveltwilio.New(func(cfg *laraveltwilio.Config) {
		cfg.SetAccountSID(conformance.AccountSID)
		cfg.SetUsername(conformance.Username)
		cfg.SetPassword(conformance.Password)
		cfg.SetAuthToken(conformance.AuthToken)
		cfg.BaseURI = "https://example.test/" + endpointPath
	})))
	svc := laraveltwilio.From(ctx)
	cfg := svc.Config()
	values := []fmt.Formatter{
		cfg, &cfg, svc, *svc, laraveltwilio.To(conformance.To),
		laraveltwilio.NotificationFailed{
			Channel: laraveltwilio.ChannelName, To: conformance.To,
			Err: errors.New(conformance.AuthToken + "/" + endpointPath),
		},
	}
	for _, value := range values {
		assertRedacted(t, fmt.Sprintf("%v %+v %#v %s %q %x", value, value, value, value, value, value))
		if logValuer, ok := value.(slog.LogValuer); ok {
			assertRedacted(t, logValuer.LogValue().String())
		}
	}
	asJSON, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	asText, err := cfg.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	assertRedacted(t, string(asJSON))
	assertRedacted(t, string(asText))

	customErr := customSensitiveErr{SecretField: conformance.AuthToken + "/" + endpointPath}
	failureVal := laraveltwilio.NotificationFailed{
		Channel: laraveltwilio.ChannelName,
		To:      conformance.To,
		Code:    21211,
		Err:     customErr,
	}
	for _, candidate := range []any{failureVal, &failureVal} {
		data, err := json.Marshal(candidate)
		if err != nil {
			t.Fatalf("json.Marshal(%T): %v", candidate, err)
		}
		assertRedacted(t, string(data))
	}
	failureText, err := failureVal.MarshalText()
	if err != nil {
		t.Fatalf("MarshalText: %v", err)
	}
	assertRedacted(t, string(failureText))
	ptrText, err := (&failureVal).MarshalText()
	if err != nil {
		t.Fatalf("ptr MarshalText: %v", err)
	}
	assertRedacted(t, string(ptrText))
}

type customSensitiveErr struct {
	SecretField string
}

func (e customSensitiveErr) Error() string { return "custom error: " + e.SecretField }

func assertRedacted(t *testing.T, diagnostic string) {
	t.Helper()
	for _, raw := range []string{conformance.AuthToken, conformance.Password, "synthetic-private-path", conformance.To} {
		if strings.Contains(diagnostic, raw) {
			t.Error("diagnostic exposed sensitive data")
		}
	}
}
