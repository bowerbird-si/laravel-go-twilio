package twilio

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

var (
	// ErrMissingConfig matches PHP InvalidConfigException::missingConfig().
	ErrMissingConfig = errors.New("twilio: missing authentication configuration")
	// ErrInvalidConfig identifies invalid authentication or client options.
	ErrInvalidConfig = errors.New("twilio: invalid configuration")
	// ErrInvalidEndpoint identifies an invalid or disallowed base URI.
	ErrInvalidEndpoint = errors.New("twilio: invalid API endpoint")
	// ErrInvalidAccountSID identifies an invalid TwilioConfig account_sid.
	ErrInvalidAccountSID = errors.New("twilio: invalid account SID")
	// ErrMissingFrom matches PHP CouldNotSendNotification::missingFrom().
	ErrMissingFrom = errors.New("twilio: missing sender")
	// ErrInvalidReceiver matches PHP CouldNotSendNotification::invalidReceiver().
	ErrInvalidReceiver = errors.New("twilio: missing or invalid recipient")
	// ErrInvalidMessage matches PHP CouldNotSendNotification::invalidMessageObject().
	ErrInvalidMessage = errors.New("twilio: invalid message")
	// ErrHTTPError corresponds to a PHP SDK REST exception for an HTTP error.
	ErrHTTPError = errors.New("twilio: HTTP error")
	// ErrCommunication identifies a failed exchange with the Twilio service.
	ErrCommunication = errors.New("twilio: communication error")
	// ErrResponseTooLarge identifies a response above [MaxResponseBytes].
	ErrResponseTooLarge = errors.New("twilio: response exceeds size limit")

	errSecretSerialization = errors.New("twilio: secret JSON serialization is prohibited")
)

// ValidationError reports invalid local input, such as a PHP
// InvalidConfigException or CouldNotSendNotification. Use errors.Is to
// identify the cause, for example [ErrMissingConfig].
type ValidationError struct {
	sentinel error
}

// Error returns a fixed diagnostic for the validation failure.
func (e ValidationError) Error() string {
	if e.sentinel == nil {
		return "twilio: validation error"
	}
	return e.sentinel.Error()
}

// Unwrap returns the corresponding validation sentinel.
func (e ValidationError) Unwrap() error { return e.sentinel }

// String returns the safe diagnostic.
func (e ValidationError) String() string { return e.Error() }

// GoString returns the safe diagnostic for Go-syntax formatting.
func (e ValidationError) GoString() string { return e.String() }

// Format writes the safe diagnostic for any formatting verb.
func (e ValidationError) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(e.String())) }

// LogValue returns the safe diagnostic for structured logging.
func (e ValidationError) LogValue() slog.Value { return slog.StringValue(e.String()) }

// MarshalJSON encodes the safe diagnostic as a JSON string.
func (e ValidationError) MarshalJSON() ([]byte, error) { return marshalDiagnostic(e.String()) }

// EndpointError reports endpoint validation failure without the original URI.
// For example, errors.Is(err, ErrInvalidEndpoint) matches this error.
type EndpointError struct{}

// Error returns a fixed diagnostic for invalid endpoints.
func (EndpointError) Error() string { return ErrInvalidEndpoint.Error() }

// Unwrap returns [ErrInvalidEndpoint].
func (EndpointError) Unwrap() error { return ErrInvalidEndpoint }

// String returns the safe diagnostic.
func (e EndpointError) String() string { return e.Error() }

// GoString returns the safe diagnostic for Go-syntax formatting.
func (e EndpointError) GoString() string { return e.String() }

// Format writes the safe diagnostic for any formatting verb.
func (e EndpointError) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(e.String())) }

// LogValue returns the safe diagnostic for structured logging.
func (e EndpointError) LogValue() slog.Value { return slog.StringValue(e.String()) }

// MarshalJSON encodes the safe diagnostic as a JSON string.
func (e EndpointError) MarshalJSON() ([]byte, error) { return marshalDiagnostic(e.String()) }

// HTTPError reports a 4xx or 5xx Twilio REST response, like the PHP SDK's
// RestException. Use errors.As to inspect its status, code, or retry delay.
type HTTPError struct {
	// StatusCode is the HTTP response status.
	StatusCode int
	// Code is the PHP SDK exception's Twilio code, or zero when absent or invalid.
	Code int
	// Description is a sanitized Twilio error message.
	Description string
	// RetryAfter is the accepted Retry-After delay.
	RetryAfter time.Duration
	// HasRetryAfter distinguishes an accepted zero delay from an absent header.
	HasRetryAfter bool
}

// Error returns a diagnostic with a canonical description.
func (e HTTPError) Error() string {
	return fmt.Sprintf("twilio: HTTP error %d (code %d): %s", e.StatusCode, e.Code, SanitizePeerMessage(e.Description, Credentials{}))
}

// Unwrap returns [ErrHTTPError].
func (HTTPError) Unwrap() error { return ErrHTTPError }

// String returns the safe diagnostic.
func (e HTTPError) String() string { return e.Error() }

// GoString returns the safe diagnostic for Go-syntax formatting.
func (e HTTPError) GoString() string { return e.String() }

// Format writes the safe diagnostic for any formatting verb.
func (e HTTPError) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(e.String())) }

// LogValue returns the safe diagnostic for structured logging.
func (e HTTPError) LogValue() slog.Value { return slog.StringValue(e.String()) }

// MarshalJSON encodes the safe diagnostic as a JSON string.
func (e HTTPError) MarshalJSON() ([]byte, error) { return marshalDiagnostic(e.String()) }

// CommunicationError reports a network, redirect, or response failure. Match it
// with errors.Is(err, ErrCommunication) and inspect cancellation with errors.Is.
type CommunicationError struct {
	// Message is the sanitized description of the failure.
	Message string
	cause   error
}

// Error returns the canonical diagnostic for the transport failure.
func (e CommunicationError) Error() string {
	return "twilio: " + SanitizeTransportMessage(e.Message, Credentials{})
}

// Is reports whether target is [ErrCommunication].
func (CommunicationError) Is(target error) bool { return target == ErrCommunication }

// Unwrap returns the known cancellation or timeout cause, if present.
func (e CommunicationError) Unwrap() error { return e.cause }

// String returns the safe diagnostic.
func (e CommunicationError) String() string { return e.Error() }

// GoString returns the safe diagnostic for Go-syntax formatting.
func (e CommunicationError) GoString() string { return e.String() }

// Format writes the safe diagnostic for any formatting verb.
func (e CommunicationError) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(e.String())) }

// LogValue returns the safe diagnostic for structured logging.
func (e CommunicationError) LogValue() slog.Value { return slog.StringValue(e.String()) }

// MarshalJSON encodes the safe diagnostic as a JSON string.
func (e CommunicationError) MarshalJSON() ([]byte, error) { return marshalDiagnostic(e.String()) }

func marshalDiagnostic(s string) ([]byte, error) { return json.Marshal(s) }
