package twilio_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/bowerbird-si/laravel-go-twilio"
	"github.com/bowerbird-si/laravel-go-twilio/internal/conformance"
)

type messageInput struct {
	Content               string
	To                    string
	Scenario              string
	SMSServiceSID         string `json:"sms_service_sid"`
	From                  *string
	Sender                string
	ConfigAlpha           string  `json:"config_alpha"`
	UseAlphanumericSender bool    `json:"use_alphanumeric_sender"`
	DebugTo               *string `json:"debug_to"`
	Auth                  string
	MediaURL              string
	ContentSID            string
	ContentVariables      map[string]any
	URL                   string
	Status                int
	Code                  int
}

const conformanceServiceSID = "MG00000000000000000000000000000001"

func TestConformanceMessages(t *testing.T) {
	for _, c := range conformance.Load[messageInput, conformance.Delivery](t, "testdata/conformance/messages.json", 17) {
		t.Run(c.ID, func(t *testing.T) {
			input := c.Input
			cfg := twilio.NewConfig()
			cfg.From = conformance.From
			cfg.SMSServiceSID = input.SMSServiceSID
			cfg.AlphanumericSender = input.ConfigAlpha
			if input.DebugTo != nil {
				cfg = cfg.WithDebugTo(*input.DebugTo)
			}
			mode := input.Auth
			if mode == "" {
				mode = "token"
			}
			setConformanceAuth(t, &cfg, mode)
			to := input.To
			if to == "" {
				to = conformance.To
			}
			envelope := buildConformanceMessage(t, c.ID, input, &cfg, &to)
			response := conformance.Response{Status: http.StatusCreated, SID: conformance.MessageSID}
			if envelope.Kind() == twilio.KindCall {
				response.SID = conformance.CallSID
			}
			if input.Status != 0 {
				response = conformance.Response{Status: input.Status, Code: input.Code, Message: conformanceErrorText(input.Code)}
			}
			server, _ := conformance.Serve(t, c.Expected.Requests, response)
			endpoint, err := twilio.ParseEndpoint(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			client, err := twilio.NewClient(cfg, twilio.WithEndpoint(endpoint))
			if err != nil {
				t.Fatal(err)
			}

			result, err := client.Send(t.Context(), to, envelope, input.UseAlphanumericSender)
			assertMessageOutcome(t, result, err, c.Expected.Outcome, response.Status)
		})
	}
}

func buildConformanceMessage(t *testing.T, id string, input messageInput, cfg *twilio.Config, to *string) twilio.Envelope {
	t.Helper()
	var sms twilio.SmsMessage
	switch id {
	case "sms:basic-trimmed":
		sms = twilio.Sms(input.Content)
	case "sms:all-options", "sms:falsy-options-omitted":
		sms = conformanceSMSOptions(t, input.Scenario, cfg)
	case "sms:messaging-service-sid-without-from":
		cfg.From = nullableString(input.From)
		sms = twilio.Sms("Service SID only")
	case "sms:message-alphanumeric-sender":
		cfg.From = ""
		sms = twilio.Sms("Alpha sender").Sender(input.Sender)
	case "sms:config-alphanumeric-sender-override":
		sms = twilio.Sms("Config alpha").From("+12025550111")
	case "sms:error:missing-from":
		cfg.From = nullableString(input.From)
		sms = twilio.Sms("No sender")
	case "sms:debug-to-override":
		sms = twilio.Sms("Debug redirect")
	case "sms:auth-api-key":
		sms = twilio.Sms("API key auth")
	case "mms:basic":
		return twilio.EnvelopeFromMms(twilio.Mms(input.Content).
			MediaURL(input.MediaURL).StatusCallback("https://example.test/callbacks/mms"))
	case "content-template:basic":
		cfg.From = "whatsapp:" + conformance.From
		*to = "whatsapp:+12025550102"
		return twilio.EnvelopeFromContentTemplate(twilio.ContentTemplate(input.ContentSID).ContentVariables(input.ContentVariables))
	case "call:all-options":
		return twilio.EnvelopeFromCall(twilio.Call(input.URL).From("+12025550112").Method("GET").
			Status(twilio.CallStatusCompleted).FallbackURL("https://example.test/twiml/fallback").
			FallbackMethod("POST").StatusCallback("https://example.test/callbacks/call").StatusCallbackMethod("PUT"))
	case "call:url-setter-and-debug-to":
		return twilio.EnvelopeFromCall(twilio.Call("").URL(input.URL))
	case "call:error:missing-from":
		cfg.From = nullableString(input.From)
		return twilio.EnvelopeFromCall(twilio.Call("https://example.test/twiml/alert"))
	case "client:error:http-400-code-21211":
		sms = twilio.Sms("Invalid target")
	case "client:error:http-401-code-20003":
		sms = twilio.Sms("Bad creds")
	case "client:error:http-429-code-20429":
		sms = twilio.Sms("Rate limited")
	default:
		t.Fatalf("unknown message fixture %q", id)
	}
	return twilio.EnvelopeFromSms(sms)
}

func conformanceSMSOptions(t *testing.T, scenario string, cfg *twilio.Config) twilio.SmsMessage {
	t.Helper()
	switch scenario {
	case "all_options":
		cfg.ShortenURLs = true
		return twilio.Sms("Deployment ready").From("+12025550110").MessagingServiceSID(conformanceServiceSID).
			StatusCallback("https://example.test/callbacks/sms").StatusCallbackMethod("POST").
			ApplicationSID("AP00000000000000000000000000000001").ForceDelivery(true).MaxPrice(0.05).
			ProvideFeedback(true).ValidityPeriod(120).Attempt(2).ContentRetention("discard").
			AddressRetention("obfuscate").SmartEncoded(true).PersistentAction("geo:37.787890,-122.391664|Office").
			ScheduleType("fixed").SendAt("2026-12-15T12:00:00Z").SendAsMms(true).RiskCheck("disable")
	case "falsy_options":
		return twilio.Sms("Falsy options").ForceDelivery(false).ProvideFeedback(false).
			SmartEncoded(false).SendAsMms(false).ValidityPeriod(0).Attempt(0).PersistentAction()
	default:
		t.Fatalf("unknown SMS option scenario %q", scenario)
		return twilio.SmsMessage{}
	}
}

func conformanceErrorText(code int) string {
	switch code {
	case 21211:
		return "The 'To' number +12025550101 is not a valid phone number."
	case 20003:
		return "Authenticate"
	case 20429:
		return "Too Many Requests"
	default:
		return "Unexpected error"
	}
}

func assertMessageOutcome(t *testing.T, result *twilio.SendResult, err error, want conformance.Outcome, status int) {
	t.Helper()
	if want.OK {
		if err != nil || result == nil || want.Skipped || result.SID != nullableString(want.SID) || result.StatusCode != status {
			t.Fatalf("send result = %+v, error = %v, want SID %q and HTTP %d", result, err, nullableString(want.SID), status)
		}
		return
	}
	if result != nil {
		t.Errorf("failed send returned a successful result: %+v", result)
	}
	switch want.Exception {
	case "Twilio\\Exceptions\\RestException":
		var peerErr *twilio.HTTPError
		if !errors.As(err, &peerErr) || peerErr.StatusCode != want.Status || peerErr.Code != want.Code {
			t.Fatalf("send error = %v, want HTTP %d, Twilio code %d", err, want.Status, want.Code)
		}
	case "NotificationChannels\\Twilio\\Exceptions\\CouldNotSendNotification":
		if want.Code != 0 || !errors.Is(err, twilio.ErrMissingFrom) {
			t.Fatalf("send error = %v, want ErrMissingFrom", err)
		}
	default:
		t.Fatalf("unknown expected exception %q", want.Exception)
	}
}
