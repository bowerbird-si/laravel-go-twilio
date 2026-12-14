package twilio

import (
	"fmt"
	"log/slog"
	"slices"
)

var defaultIgnoredCodes = [...]int{21608, 21211, 21614, 21408}

// DefaultIgnoredErrorCodes lists the codes from the PHP channel config.
// Use [DefaultIgnoredCodes] to get a new copy of the defaults.
var DefaultIgnoredErrorCodes = DefaultIgnoredCodes()

// DefaultIgnoredCodes returns a fresh copy of the PHP channel's default ignored codes.
func DefaultIgnoredCodes() []int { return slices.Clone(defaultIgnoredCodes[:]) }

// AuthMode describes the authentication selected by PHP's TwilioProvider.
type AuthMode string

const (
	// AuthNone means neither PHP TwilioConfig authentication mode is complete.
	AuthNone AuthMode = ""
	// AuthAPIKey is PHP TwilioConfig::usingUsernamePasswordAuth().
	AuthAPIKey AuthMode = "api_key"
	// AuthToken is PHP TwilioConfig::usingTokenAuth().
	AuthToken AuthMode = "token"
)

// Config is the Go equivalent of PHP TwilioConfig. Use [NewConfig] and
// populate either Credentials or the individual authentication fields.
type Config struct {
	// Enabled corresponds to TwilioConfig::enabled() for notification adapters.
	Enabled bool
	// Credentials overrides the individual authentication fields when supplied.
	Credentials Credentials
	// AccountSID corresponds to TwilioConfig::getAccountSid().
	AccountSID AccountSID
	// AuthToken corresponds to TwilioConfig::getAuthToken().
	AuthToken Secret
	// Username corresponds to TwilioConfig::getUsername().
	Username string
	// Password corresponds to TwilioConfig::getPassword().
	Password Secret
	// From corresponds to TwilioConfig::getFrom().
	From string
	// AlphanumericSender corresponds to TwilioConfig::getAlphanumericSender().
	AlphanumericSender string
	// SMSServiceSID corresponds to TwilioConfig::getServiceSid().
	SMSServiceSID string
	// DebugTo corresponds to TwilioConfig::getDebugTo().
	DebugTo string
	// HasDebugTo distinguishes an explicitly empty DebugTo from an unset one.
	HasDebugTo bool
	// ShortenURLs corresponds to TwilioConfig::isShortenUrlsEnabled().
	ShortenURLs bool
	// IgnoredErrorCodes corresponds to TwilioConfig::getIgnoredErrorCodes().
	IgnoredErrorCodes []int
	// IgnoreAllErrors corresponds to '*' in the PHP ignored_error_codes array.
	IgnoreAllErrors bool
}

// NewConfig returns the defaults from PHP's twilio-notification-channel config.
func NewConfig() Config {
	return Config{Enabled: true, IgnoredErrorCodes: DefaultIgnoredCodes()}
}

// WithDebugTo sets the PHP debug_to option, including an explicit empty value.
func (c Config) WithDebugTo(to string) Config {
	c.DebugTo, c.HasDebugTo = to, true
	return c
}

// AuthMode reports the configured PHP authentication mode.
// Use [Config.ResolveCredentials] to validate its credentials.
func (c Config) AuthMode() AuthMode {
	switch {
	case c.Credentials.mode != AuthNone:
		return c.Credentials.mode
	case c.AccountSID.value != "" && c.Username != "" && !c.Password.IsZero():
		return AuthAPIKey
	case c.AccountSID.value != "" && !c.AuthToken.IsZero():
		return AuthToken
	default:
		return AuthNone
	}
}

// ResolveCredentials selects authentication as PHP's TwilioProvider does.
// For example, if both field sets are complete, the API key takes precedence.
func (c Config) ResolveCredentials() (Credentials, error) {
	if c.Credentials.mode != AuthNone {
		return c.Credentials, nil
	}
	switch c.AuthMode() {
	case AuthAPIKey:
		return APIKeyAuth(c.Username, c.Password, c.AccountSID)
	case AuthToken:
		return TokenAuth(c.AccountSID, c.AuthToken)
	default:
		return Credentials{}, &ValidationError{sentinel: ErrMissingConfig}
	}
}

// IsIgnoredErrorCode implements PHP TwilioConfig::isIgnoredErrorCode().
func (c Config) IsIgnoredErrorCode(code int) bool {
	return c.IgnoreAllErrors || slices.Contains(c.IgnoredErrorCodes, code)
}

func (c Config) snapshot() Config {
	c.IgnoredErrorCodes = slices.Clone(c.IgnoredErrorCodes)
	return c
}

// String returns a diagnostic with authentication and addresses redacted.
func (Config) String() string { return "Config(" + Redacted + ")" }

// GoString returns the redacted diagnostic for Go-syntax formatting.
func (c Config) GoString() string { return c.String() }

// Format writes the redacted diagnostic for any formatting verb.
func (c Config) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(c.String())) }

// LogValue returns the redacted diagnostic for structured logging.
func (c Config) LogValue() slog.Value { return slog.StringValue(c.String()) }

// MarshalText returns the redacted diagnostic for text encoders.
func (c Config) MarshalText() ([]byte, error) { return []byte(c.String()), nil }

// MarshalJSON returns a JSON string containing only the redacted diagnostic.
func (c Config) MarshalJSON() ([]byte, error) { return marshalDiagnostic(c.String()) }
