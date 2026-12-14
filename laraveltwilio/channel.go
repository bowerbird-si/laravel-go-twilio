package laraveltwilio

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/bowerbird-si/laravel-go-twilio"
	"go.laravel.com/event"
	"go.laravel.com/notification"
)

// ChannelName is the registered name of the PHP TwilioChannel equivalent.
const ChannelName = "twilio"

const (
	maxRouteJSONBytes = 1024
	maxRecipientRunes = 128
)

// Notifiable is the Go equivalent of PHP's routeNotificationForTwilio method.
// Models can return To("+12025550101") to select a recipient.
type Notifiable interface {
	TwilioRoute() Route
}

// Route is a comparable recipient and sender preference for TwilioChannel.
// Use [To], [ToWithAlphanumericSender], or [MissingRoute] to construct one.
type Route struct {
	to           string
	alphanumeric bool
	missing      bool
}

var routeMissing = Route{missing: true}

// To selects the destination for TwilioChannel. A blank phone yields the zero
// route, which Laravel skips when supplied directly in notification.Routes.
func To(phone string) Route {
	if strings.TrimSpace(phone) == "" {
		return Route{}
	}
	return Route{to: phone}
}

// ToWithAlphanumericSender selects a recipient that can receive PHP's configured
// alphanumeric sender. A blank phone yields the zero route.
func ToWithAlphanumericSender(phone string) Route {
	route := To(phone)
	route.alphanumeric = route.to != ""
	return route
}

// MissingRoute makes TwilioChannel report a missing recipient. Use it with
// notification.Routes{"twilio": laraveltwilio.MissingRoute()}.
func MissingRoute() Route { return routeMissing }

// AlphanumericSender reports whether the recipient can use the configured
// alphanumeric originator, as in PHP's canReceiveAlphanumericSender().
func (r Route) AlphanumericSender() bool { return r.alphanumeric }

type storedRoute struct {
	To           string `json:"to"`
	Alphanumeric bool   `json:"alphanumeric,omitempty"`
}

// MarshalJSON encodes a route for Laravel's notification queue.
func (r Route) MarshalJSON() ([]byte, error) {
	if r == (Route{}) {
		return []byte("null"), nil
	}
	if r != routeMissing && !validRecipient(r.to) {
		return nil, twilio.ErrInvalidReceiver
	}
	data, err := json.Marshal(storedRoute{To: r.to, Alphanumeric: r.alphanumeric})
	if len(data) > maxRouteJSONBytes {
		return nil, twilio.ErrInvalidReceiver
	}
	return data, err
}

// UnmarshalJSON restores a queued route and rejects oversized or invalid recipients.
func (r *Route) UnmarshalJSON(data []byte) error {
	if len(data) > maxRouteJSONBytes || !utf8.Valid(data) {
		return twilio.ErrInvalidReceiver
	}
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		*r = Route{}
		return nil
	}
	var stored struct {
		To           *string `json:"to"`
		Alphanumeric bool    `json:"alphanumeric,omitempty"`
	}
	if err := json.Unmarshal(data, &stored); err != nil || stored.To == nil {
		return twilio.ErrInvalidReceiver
	}
	if *stored.To == "" && !stored.Alphanumeric {
		*r = routeMissing
		return nil
	}
	if !validRecipient(*stored.To) {
		return twilio.ErrInvalidReceiver
	}
	*r = Route{to: *stored.To, alphanumeric: stored.Alphanumeric}
	return nil
}

func validRecipient(to string) bool {
	return len(to) <= maxRecipientRunes*utf8.UTFMax && utf8.ValidString(to) &&
		utf8.RuneCountInString(to) <= maxRecipientRunes &&
		strings.TrimSpace(to) != "" &&
		!strings.ContainsAny(to, "\u2028\u2029") &&
		strings.IndexFunc(to, unicode.IsControl) < 0
}

// String returns a diagnostic with the recipient redacted.
func (Route) String() string { return "laraveltwilio.Route(" + twilio.Redacted + ")" }

// GoString returns the redacted diagnostic for Go-syntax formatting.
func (r Route) GoString() string { return r.String() }

// Format writes the redacted diagnostic for every fmt verb.
func (r Route) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(r.String())) }

// LogValue returns the redacted diagnostic for structured logging.
func (r Route) LogValue() slog.Value { return slog.StringValue(r.String()) }

// Text wraps a string as an SMS, matching PHP TwilioChannel's string coercion.
func Text(content string) twilio.Envelope { return twilio.TextEnvelope(content) }

// NotificationFailed is emitted for a Twilio delivery failure, including an
// ignored error. It corresponds to Illuminate\Notifications\Events\NotificationFailed.
// To and Err are application data intended for trusted listeners.
type NotificationFailed struct {
	Channel string
	To      string
	Kind    twilio.MessageKind
	Code    int
	Err     error
}

// String reports the numeric code with the recipient and error text redacted.
func (e NotificationFailed) String() string {
	return fmt.Sprintf("laraveltwilio.NotificationFailed{code:%d, details:%s}", e.Code, twilio.Redacted)
}

// GoString returns the redacted diagnostic for Go-syntax formatting.
func (e NotificationFailed) GoString() string { return e.String() }

// Format writes the redacted diagnostic for every fmt verb.
func (e NotificationFailed) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(e.String())) }

// LogValue returns the redacted diagnostic for structured logging.
func (e NotificationFailed) LogValue() slog.Value { return slog.StringValue(e.String()) }

// MarshalText encodes the redacted diagnostic as text without exposing To or Err.
func (e NotificationFailed) MarshalText() ([]byte, error) { return []byte(e.String()), nil }

// MarshalJSON encodes the redacted diagnostic as JSON without exposing To or Err.
func (e NotificationFailed) MarshalJSON() ([]byte, error) { return json.Marshal(e.String()) }

// Channel delivers Twilio envelopes and dispatches [NotificationFailed] for
// any delivery failure, matching PHP TwilioChannel::send().
var Channel = notification.NewChannel[any, Route, twilio.Envelope](ChannelName, routeForTwilio, sendToTwilio)

func routeForTwilio(notifiable any) Route {
	if n, ok := notifiable.(Notifiable); ok {
		if route := n.TwilioRoute(); route != (Route{}) {
			return route
		}
		return routeMissing
	}
	if n, ok := notifiable.(interface{ PhoneNumber() string }); ok {
		if route := To(n.PhoneNumber()); route != (Route{}) {
			if alpha, ok := notifiable.(interface{ CanReceiveAlphanumericSender() bool }); ok {
				route.alphanumeric = alpha.CanReceiveAlphanumericSender()
			}
			return route
		}
	}
	return routeMissing
}

func sendToTwilio(ctx context.Context, route Route, envelope twilio.Envelope) error {
	svc := From(ctx)
	cfg := svc.state.cfg
	if !cfg.Enabled {
		return nil
	}

	var err error
	switch {
	case !validRecipient(route.to):
		err = twilio.ErrInvalidReceiver
	case envelope.IsZero():
		err = twilio.ErrInvalidMessage
	default:
		_, err = svc.Send(ctx, route.to, envelope, route.AlphanumericSender())
	}
	if err == nil {
		return nil
	}

	ev := NotificationFailed{Channel: ChannelName, To: route.to, Kind: envelope.Kind(), Err: err}
	var httpErr *twilio.HTTPError
	if errors.As(err, &httpErr) && httpErr != nil {
		ev.Code = httpErr.Code
	}
	dispatchErr := event.Dispatch(ctx, ev)
	if cfg.IsIgnoredErrorCode(ev.Code) {
		return dispatchErr
	}
	if dispatchErr != nil {
		return errors.Join(err, dispatchErr)
	}
	return err
}
