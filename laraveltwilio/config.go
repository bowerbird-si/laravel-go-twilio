package laraveltwilio

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/bowerbird-si/laravel-go-twilio"
	"go.laravel.com/config"
)

// Config is the Laravel adapter's PHP TwilioConfig equivalent. [New] reads
// the environment before running application configuration callbacks.
type Config struct {
	Enabled            bool              // TWILIO_ENABLED, defaults to true.
	AccountSID         twilio.AccountSID // TWILIO_ACCOUNT_SID.
	AuthToken          twilio.Secret     // TWILIO_AUTH_TOKEN.
	Username           string            // TWILIO_USERNAME.
	Password           twilio.Secret     // TWILIO_PASSWORD.
	From               string            // TWILIO_FROM.
	AlphanumericSender string            // TWILIO_ALPHA_SENDER.
	ShortenURLs        bool              // TWILIO_SHORTEN_URLS, defaults to false.
	SMSServiceSID      string            // TWILIO_SMS_SERVICE_SID.
	DebugTo            string            // TWILIO_DEBUG_TO.
	HasDebugTo         bool              // Allows an explicitly empty debug override.
	IgnoredErrorCodes  []int             // TWILIO_IGNORED_ERROR_CODES, defaults to twilio.DefaultIgnoredCodes().
	IgnoreAllErrors    bool              // TWILIO_IGNORED_ERROR_CODES contains "*".
	BaseURI            string            // TWILIO_BASE_URI, defaults to twilio.DefaultBaseURI.
	Timeout            time.Duration     // TWILIO_TIMEOUT, defaults to twilio.DefaultTimeout.
	ConnectTimeout     time.Duration     // TWILIO_CONNECT_TIMEOUT, defaults to twilio.DefaultConnectTimeout.
	HTTPClient         *http.Client      // Trusted HTTP client options for the generated sender.
	Sender             twilio.Sender     // Optional replacement for the generated sender.
	QueueConnection    string            // Default queue connection for the channel.
	Queue              string            // Default queue name for the channel.

	envErr error
}

// SetAccountSID validates and sets PHP's account_sid option. Invalid input
// prevents registration.
func (c *Config) SetAccountSID(raw string) {
	sid, err := twilio.ParseAccountSID(raw)
	if err != nil {
		c.recordError("TWILIO_ACCOUNT_SID", err)
		return
	}
	c.AccountSID = sid
}

// SetAuthToken validates and sets PHP's auth_token option.
func (c *Config) SetAuthToken(raw string) {
	c.setSecret("TWILIO_AUTH_TOKEN", raw, &c.AuthToken)
}

// SetUsername validates and sets PHP's username option.
func (c *Config) SetUsername(raw string) {
	if raw == "" || strings.IndexFunc(raw, func(r rune) bool {
		return r <= ' ' || r >= 127 || r == ':'
	}) >= 0 {
		c.recordError("TWILIO_USERNAME", twilio.ErrInvalidConfig)
		return
	}
	c.Username = raw
}

// SetPassword validates and sets PHP's password option.
func (c *Config) SetPassword(raw string) {
	c.setSecret("TWILIO_PASSWORD", raw, &c.Password)
}

// SetDebugTo sets PHP's debug_to option, including an explicit empty value.
func (c *Config) SetDebugTo(to string) {
	c.DebugTo, c.HasDebugTo = to, true
}

// IsIgnoredErrorCode reports whether PHP's ignored_error_codes policy suppresses code.
func (c Config) IsIgnoredErrorCode(code int) bool {
	return c.coreConfig().IsIgnoredErrorCode(code)
}

func (c Config) coreConfig() twilio.Config {
	return twilio.Config{
		Enabled: c.Enabled, AccountSID: c.AccountSID, AuthToken: c.AuthToken,
		Username: c.Username, Password: c.Password, From: c.From,
		AlphanumericSender: c.AlphanumericSender, ShortenURLs: c.ShortenURLs,
		SMSServiceSID: c.SMSServiceSID, DebugTo: c.DebugTo, HasDebugTo: c.HasDebugTo,
		IgnoredErrorCodes: c.IgnoredErrorCodes, IgnoreAllErrors: c.IgnoreAllErrors,
	}
}

func (c *Config) setSecret(key, raw string, target *twilio.Secret) {
	secret, err := twilio.NewSecret(raw)
	if err != nil {
		c.recordError(key, err)
		return
	}
	*target = secret
}

func (c *Config) recordError(key string, err error) {
	c.envErr = errors.Join(c.envErr, fmt.Errorf("%s: %w", key, err))
}

func (c *Config) readFrom(env *config.Env) {
	for _, opt := range []struct {
		key string
		set func(string)
	}{
		{"TWILIO_ACCOUNT_SID", c.SetAccountSID},
		{"TWILIO_AUTH_TOKEN", c.SetAuthToken},
		{"TWILIO_USERNAME", c.SetUsername},
		{"TWILIO_PASSWORD", c.SetPassword},
		{"TWILIO_DEBUG_TO", c.SetDebugTo},
		{"TWILIO_BASE_URI", func(raw string) { c.BaseURI = raw }},
		{"TWILIO_IGNORED_ERROR_CODES", c.setIgnoredCodes},
	} {
		if raw, ok := env.Lookup(opt.key); ok {
			opt.set(raw)
		}
	}

	c.From, _ = env.Lookup("TWILIO_FROM")
	c.AlphanumericSender, _ = env.Lookup("TWILIO_ALPHA_SENDER")
	c.SMSServiceSID, _ = env.Lookup("TWILIO_SMS_SERVICE_SID")
	c.readBool(env, "TWILIO_ENABLED", &c.Enabled)
	c.readBool(env, "TWILIO_SHORTEN_URLS", &c.ShortenURLs)
	c.readTimeout(env, "TWILIO_TIMEOUT", &c.Timeout)
	c.readTimeout(env, "TWILIO_CONNECT_TIMEOUT", &c.ConnectTimeout)
}

func (c *Config) setIgnoredCodes(raw string) {
	if strings.TrimSpace(raw) == "" {
		return
	}
	var codes []int
	var all bool
	for entry := range strings.SplitSeq(raw, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "*" {
			all = true
			continue
		}
		code, err := strconv.Atoi(entry)
		if err != nil {
			c.recordError("TWILIO_IGNORED_ERROR_CODES", errors.New("expected comma-separated integers or *"))
			return
		}
		codes = append(codes, code)
	}
	c.IgnoredErrorCodes, c.IgnoreAllErrors = codes, all
}

func (c *Config) readBool(env *config.Env, key string, target *bool) {
	if raw, ok := env.Lookup(key); ok {
		switch strings.ToLower(raw) {
		case "true", "1", "on", "yes", "(true)":
			*target = true
		case "false", "0", "off", "no", "(false)":
			*target = false
		default:
			c.recordError(key, errors.New("expected a boolean"))
		}
	}
}

func (c *Config) readTimeout(env *config.Env, key string, target *time.Duration) {
	raw, ok := env.Lookup(key)
	if !ok {
		return
	}
	var duration time.Duration
	if seconds, err := strconv.ParseInt(raw, 10, 64); err == nil {
		if seconds > 0 && seconds <= math.MaxInt64/int64(time.Second) {
			duration = time.Duration(seconds) * time.Second
		}
	} else {
		duration, _ = time.ParseDuration(raw)
	}
	if duration <= 0 {
		c.recordError(key, errors.New("expected a positive duration such as 30s or 30"))
		return
	}
	*target = duration
}

// String returns a diagnostic with credentials and application data redacted.
func (Config) String() string { return "laraveltwilio.Config(" + twilio.Redacted + ")" }

// GoString returns the redacted diagnostic for Go-syntax formatting.
func (c Config) GoString() string { return c.String() }

// Format writes the redacted diagnostic for every fmt verb.
func (c Config) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(c.String())) }

// LogValue returns the redacted diagnostic for structured logging.
func (c Config) LogValue() slog.Value { return slog.StringValue(c.String()) }

// MarshalText encodes the redacted diagnostic.
func (c Config) MarshalText() ([]byte, error) { return []byte(c.String()), nil }

// MarshalJSON encodes the redacted diagnostic as a JSON string.
func (c Config) MarshalJSON() ([]byte, error) { return json.Marshal(c.String()) }
