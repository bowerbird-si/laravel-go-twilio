package twilio_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/bowerbird-si/laravel-go-twilio"
	"github.com/bowerbird-si/laravel-go-twilio/internal/conformance"
)

type configInput struct {
	Mode  string
	Codes []int
}

type configExpected struct {
	conformance.Outcome
	Enabled                   bool
	UsingUsernamePasswordAuth bool  `json:"using_username_password_auth"`
	UsingTokenAuth            bool  `json:"using_token_auth"`
	ShortenURLs               bool  `json:"shorten_urls"`
	IgnoredErrorCodes         []int `json:"ignored_error_codes"`
	From                      *string
	AlphanumericSender        *string `json:"alphanumeric_sender"`
	ServiceSID                *string `json:"service_sid"`
	DebugTo                   *string `json:"debug_to"`
	Specific                  map[int]bool
	Wildcard                  map[int]bool
}

func TestConformanceConfig(t *testing.T) {
	for _, c := range conformance.Load[configInput, configExpected](t, "testdata/conformance/config.json", 5) {
		t.Run(c.ID, func(t *testing.T) {
			cfg := twilio.NewConfig()
			switch c.ID {
			case "config:defaults":
				// PHP constructs TwilioConfig([]) before the provider merges
				// the defaults from the published Laravel config file.
				if !slices.Equal(cfg.IgnoredErrorCodes, []int{21608, 21211, 21614, 21408}) {
					t.Fatalf("published ignored codes = %v", cfg.IgnoredErrorCodes)
				}
				cfg.IgnoredErrorCodes = nil
				assertConfigDefaults(t, cfg, c.Expected)
			case "config:auth:token", "config:auth:username-password-precedence":
				setConformanceAuth(t, &cfg, c.Input.Mode)
				assertConfigAuth(t, cfg, c.Expected)
			case "config:auth:missing-throws":
				if c.Input.Mode != "missing" {
					t.Fatalf("unexpected auth scenario %q", c.Input.Mode)
				}
				_, err := cfg.ResolveCredentials()
				if c.Expected.OK || c.Expected.Code != 0 ||
					c.Expected.Exception != "NotificationChannels\\Twilio\\Exceptions\\InvalidConfigException" ||
					!errors.Is(err, twilio.ErrMissingConfig) {
					t.Fatalf("missing credentials: got %v, fixture expects %+v", err, c.Expected.Outcome)
				}
			case "config:ignored-error-codes":
				cfg.IgnoredErrorCodes = []int{21211, 21608}
				wildcard := twilio.Config{IgnoreAllErrors: true}
				specificGot := make(map[int]bool)
				wildcardGot := make(map[int]bool)
				for _, code := range c.Input.Codes {
					specificGot[code] = cfg.IsIgnoredErrorCode(code)
					// The PHP fixture records wildcard results for two of the three inputs.
					if _, present := c.Expected.Wildcard[code]; present {
						wildcardGot[code] = wildcard.IsIgnoredErrorCode(code)
					}
				}
				if !reflect.DeepEqual(specificGot, c.Expected.Specific) || !reflect.DeepEqual(wildcardGot, c.Expected.Wildcard) {
					t.Errorf("ignored codes: specific=%v, wildcard=%v, want %v and %v",
						specificGot, wildcardGot, c.Expected.Specific, c.Expected.Wildcard)
				}
			default:
				t.Fatalf("unknown config fixture %q", c.ID)
			}
		})
	}
}

func assertConfigDefaults(t *testing.T, cfg twilio.Config, want configExpected) {
	t.Helper()
	if cfg.Enabled != want.Enabled || cfg.ShortenURLs != want.ShortenURLs ||
		!slices.Equal(cfg.IgnoredErrorCodes, want.IgnoredErrorCodes) ||
		cfg.From != nullableString(want.From) || cfg.AlphanumericSender != nullableString(want.AlphanumericSender) ||
		cfg.SMSServiceSID != nullableString(want.ServiceSID) || cfg.DebugTo != nullableString(want.DebugTo) ||
		cfg.HasDebugTo != (want.DebugTo != nil) || cfg.IgnoreAllErrors {
		t.Error("configuration defaults differ from the PHP fixture")
	}
	assertConfigAuth(t, cfg, want)
}

func assertConfigAuth(t *testing.T, cfg twilio.Config, want configExpected) {
	t.Helper()
	mode := twilio.AuthNone
	var user, pass string
	if want.UsingUsernamePasswordAuth {
		mode, user, pass = twilio.AuthAPIKey, conformance.Username, conformance.Password
	} else if want.UsingTokenAuth {
		mode, user, pass = twilio.AuthToken, conformance.AccountSID, conformance.AuthToken
	}
	if got := cfg.AuthMode(); got != mode {
		t.Errorf("auth mode = %q, want %q", got, mode)
	}
	// The PHP predicates can both be true even though the provider resolves
	// only one mode. Check the token configuration independently.
	tokenOnly := cfg
	tokenOnly.Username, tokenOnly.Password = "", twilio.Secret{}
	if got := tokenOnly.AuthMode() == twilio.AuthToken; got != want.UsingTokenAuth {
		t.Errorf("token auth available = %t, want %t", got, want.UsingTokenAuth)
	}
	keyOnly := cfg
	keyOnly.AuthToken = twilio.Secret{}
	if got := keyOnly.AuthMode() == twilio.AuthAPIKey; got != want.UsingUsernamePasswordAuth {
		t.Errorf("API key auth available = %t, want %t", got, want.UsingUsernamePasswordAuth)
	}
	creds, err := cfg.ResolveCredentials()
	if mode == twilio.AuthNone {
		if !errors.Is(err, twilio.ErrMissingConfig) {
			t.Errorf("default credentials = %v, want ErrMissingConfig", err)
		}
		return
	}
	if gotUser, gotPass := creds.BasicAuth(); err != nil || gotUser != user || gotPass != pass {
		t.Errorf("resolved credentials differ from the PHP fixture: %v", err)
	}
}

func setConformanceAuth(t *testing.T, cfg *twilio.Config, mode string) {
	t.Helper()
	var err error
	cfg.AccountSID, err = twilio.ParseAccountSID(conformance.AccountSID)
	if err != nil {
		t.Fatal(err)
	}
	cfg.AuthToken, err = twilio.NewSecret(conformance.AuthToken)
	if err != nil {
		t.Fatal(err)
	}
	switch mode {
	case "token":
	case "username_password_and_token", "api_key":
		cfg.Username = conformance.Username
		cfg.Password, err = twilio.NewSecret(conformance.Password)
		if err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatalf("unknown auth mode %q", mode)
	}
}

func nullableString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
