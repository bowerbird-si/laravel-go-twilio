package laraveltwilio_test

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-twilio"
	"github.com/bowerbird-si/laravel-go-twilio/internal/conformance"
	"github.com/bowerbird-si/laravel-go-twilio/laraveltwilio"
	laravel "go.laravel.com"
	"go.laravel.com/notification"
)

type channelInput struct {
	Enabled           *bool
	ClassRoute        string `json:"class_route"`
	TwilioRoute       string `json:"twilio_route"`
	PhoneNumber       string `json:"phone_number"`
	CanReceiveAlpha   bool   `json:"can_receive_alpha"`
	Message           string
	Receiver          *string
	IgnoredErrorCodes []json.RawMessage `json:"ignored_error_codes"`
	APICode           int               `json:"api_code"`
}

type channelEvent struct {
	Channel string
	Code    int
}

type channelExpected struct {
	conformance.Delivery
	Events []channelEvent
}

func TestConformanceChannel(t *testing.T) {
	for _, c := range conformance.Load[channelInput, channelExpected](t, "../testdata/conformance/channel.json", 8) {
		t.Run(c.ID, func(t *testing.T) {
			input := c.Input
			notifiable, envelope, to := buildConformanceNotification(t, c.ID, input)
			response := conformance.Response{Status: http.StatusCreated, SID: conformance.MessageSID}
			switch input.APICode {
			case 0:
			case 21211:
				response = conformance.Response{Status: http.StatusBadRequest, Code: input.APICode, Message: "The 'To' number +12025550101 is not a valid phone number."}
			case 20003:
				response = conformance.Response{Status: http.StatusUnauthorized, Code: input.APICode, Message: "Authenticate"}
			default:
				t.Fatalf("unknown channel API error %d", input.APICode)
			}
			server, requestCount := conformance.Serve(t, c.Expected.Requests, response)

			env := map[string]string{
				"TWILIO_ACCOUNT_SID": conformance.AccountSID,
				"TWILIO_AUTH_TOKEN":  conformance.AuthToken,
				"TWILIO_FROM":        conformance.From,
				"TWILIO_BASE_URI":    server.URL,
			}
			if input.CanReceiveAlpha {
				env["TWILIO_ALPHA_SENDER"] = conformance.Alpha
			}
			if input.Enabled != nil && !*input.Enabled {
				env["TWILIO_ENABLED"] = "false"
			}
			if len(input.IgnoredErrorCodes) > 0 {
				codes := make([]string, len(input.IgnoredErrorCodes))
				for i, raw := range input.IgnoredErrorCodes {
					codes[i] = strings.Trim(string(raw), `"`)
				}
				env["TWILIO_IGNORED_ERROR_CODES"] = strings.Join(codes, ",")
			}

			var events []laraveltwilio.NotificationFailed
			ctx := appContext(t, appOptions(env, laraveltwilio.New(), laravel.Listen(
				func(_ context.Context, failure laraveltwilio.NotificationFailed) error {
					events = append(events, failure)
					return nil
				},
			)))
			err := notification.Send(ctx, twilioNotification{envelope}, notifiable)
			assertChannelOutcome(t, err, c.Expected.Outcome, response, requestCount())
			got := make([]channelEvent, 0, len(events))
			for _, failure := range events {
				got = append(got, channelEvent{failure.Channel, failure.Code})
				if failure.To != to || failure.Kind != envelope.Kind() || failure.Err == nil {
					t.Errorf("failure event has incorrect recipient, kind or cause: %v", failure)
				}
				if input.APICode == 0 && !errors.Is(failure.Err, twilio.ErrInvalidReceiver) {
					t.Errorf("failure event cause = %v, want ErrInvalidReceiver", failure.Err)
				}
				if input.APICode != 0 {
					var peer *twilio.HTTPError
					if !errors.As(failure.Err, &peer) || peer.StatusCode != response.Status || peer.Code != response.Code {
						t.Errorf("failure event cause = %v, want HTTP %d, Twilio code %d", failure.Err, response.Status, response.Code)
					}
				}
			}
			if !slices.Equal(got, c.Expected.Events) {
				t.Errorf("events = %+v, want %+v", got, c.Expected.Events)
			}
		})
	}
}

func buildConformanceNotification(t *testing.T, id string, input channelInput) (any, twilio.Envelope, string) {
	t.Helper()
	to := conformance.To
	var body string
	switch id {
	case "channel:disabled-skips":
		body = "Disabled"
	case "channel:route:class-precedence":
		// PHP resolves the class-specific and named methods dynamically. The
		// Go model exposes the class-specific choice through its typed route.
		to = cmp.Or(input.ClassRoute, input.TwilioRoute)
		return routedRecipient{laraveltwilio.To(to), phoneRecipient{input.PhoneNumber, false}},
			twilio.TextEnvelope("Class route"), to
	case "channel:send:string-auto-wrapped":
		to = input.TwilioRoute
		return routedRecipient{route: laraveltwilio.To(to)}, laraveltwilio.Text(input.Message), to
	case "channel:route:phone-number-and-alpha":
		to = input.PhoneNumber
		return phoneRecipient{to, input.CanReceiveAlpha}, twilio.TextEnvelope("Phone attr + alpha"), to
	case "channel:error:missing-receiver":
		to = ""
		if input.Receiver != nil {
			to = *input.Receiver
		}
		body = "No receiver"
	case "channel:error:ignored-code-suppressed":
		body = "Ignored error"
	case "channel:error:wildcard-ignored-suppressed":
		body = "Wildcard ignored"
	case "channel:error:non-ignored-rethrown":
		body = "Rethrown error"
	default:
		t.Fatalf("unknown channel fixture %q", id)
	}
	return routedRecipient{route: laraveltwilio.To(to)}, twilio.TextEnvelope(body), to
}

func assertChannelOutcome(t *testing.T, err error, want conformance.Outcome, response conformance.Response, requests int) {
	t.Helper()
	if want.OK {
		if err != nil {
			t.Fatalf("channel returned %v, fixture expects success", err)
		}
		// Go's notification channel exposes only an error. The verified
		// request and scripted peer response distinguish delivered from skipped.
		var sid *string
		if requests != 0 && response.SID != "" {
			sid = &response.SID
		}
		if (sid == nil) != want.Skipped || (sid == nil) != (want.SID == nil) ||
			(sid != nil && want.SID != nil && *sid != *want.SID) {
			t.Errorf("fixture delivery differs: %d request(s), scripted SID %q, want %+v", requests, response.SID, want)
		}
		return
	}
	switch want.Exception {
	case "NotificationChannels\\Twilio\\Exceptions\\CouldNotSendNotification":
		if want.Code != 0 || !errors.Is(err, twilio.ErrInvalidReceiver) {
			t.Errorf("channel returned %v, want ErrInvalidReceiver", err)
		}
	case "Twilio\\Exceptions\\RestException":
		var peer *twilio.HTTPError
		if !errors.As(err, &peer) || peer.StatusCode != want.Status || peer.Code != want.Code {
			t.Errorf("channel returned %v, want HTTP %d and Twilio code %d", err, want.Status, want.Code)
		}
	default:
		t.Fatalf("unknown channel exception %q", want.Exception)
	}
}
