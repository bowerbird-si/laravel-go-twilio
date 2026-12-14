package twilio

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestEndpointValidation(t *testing.T) {
	for _, raw := range []string{
		"https://example.test", "https://example.test./", "https://example.com:443/base/", "https://[::1]:443/base",
		"https://192.0.2.1:443/base", "http://127.1.2.3:1234/base///", "http://[::1]", "http://[0:0:0:0:0:0:0:1]:80",
	} {
		endpoint, err := ParseEndpoint(raw)
		if err != nil || endpoint.IsLoopbackHTTP() != strings.HasPrefix(raw, "http://") ||
			strings.HasSuffix(endpoint.BaseURI(), "/") || strings.HasSuffix(endpoint.SafeSummary(), "/base") {
			t.Errorf("valid endpoint %q: %v, %v", raw, endpoint, err)
		}
	}
	for _, raw := range []string{
		"", "//example.test", "ftp://example.test", "https://", "https:///example.test", "http://localhost",
		"http://example.test", "http://0.0.0.0", "http://127.1", "http://[::ffff:127.0.0.1]", "http://[::1%25lo]",
		"https://[::1%25lo]", "https://[127.0.0.1]", "https://::1", "http://127.000.0.1",
		"https://example.test:", "https://example.test:0", "https://example.test:65536",
		"https://-example.test", "https://example..test", "https://éxample.test",
		"https://" + testToken + "@example.test", "https://example.test?", "https://example.test#",
		"https://example.test/a/../b", "https://example.test/a/./b", "https://example.test/%2e%2E",
		"https://example.test/%252e%252e%252fb", "https://example.test/a%5cb",
		"https://example.test/a%00b", "https://example.test/a%20b", "https://example.test/a\tb",
		"https://example.test\\@example.com", "\nhttps://example.test",
	} {
		_, err := ParseEndpoint(raw)
		var endpointErr *EndpointError
		if !errors.Is(err, ErrInvalidEndpoint) || !errors.As(err, &endpointErr) || strings.Contains(err.Error(), testToken) {
			t.Errorf("invalid endpoint %q: %v", raw, err)
		}
	}
	privatePath, err := ParseEndpoint("https://example.test/" + testToken)
	if err != nil || strings.Contains(fmt.Sprintf("%#v", privatePath), testToken) {
		t.Fatalf("endpoint summary includes private path: %v", err)
	}
}

func TestAccountSIDAndSecretValidation(t *testing.T) {
	for _, raw := range []string{testAccount, "AC" + strings.Repeat("aE", 16)} {
		sid, err := ParseAccountSID(raw)
		if err != nil || sid.String() != raw {
			t.Fatalf("valid account SID: %v, %v", sid, err)
		}
	}
	for _, raw := range []string{"", testUsername, testAccount + "x", strings.ToLower(testAccount), "AC" + strings.Repeat("g", 32), testAccount[:29] + "../x", testToken} {
		if _, err := ParseAccountSID(raw); !errors.Is(err, ErrInvalidAccountSID) || strings.Contains(err.Error(), testToken) {
			t.Errorf("invalid account SID: %v", err)
		}
	}
	a, err := NewSecret(testToken)
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewSecret(testToken)
	if err != nil || !a.Equal(b) || a.IsZero() || a.Equal(Secret{}) || a.ExposeSecret() != testToken {
		t.Fatalf("unexpected secret state: %v", err)
	}
	for _, raw := range []string{"", " ", testToken + " ", testToken + "\n", testToken + ":", testToken + "\x7f", strings.Repeat("x", 513)} {
		if _, err := NewSecret(raw); !errors.Is(err, ErrInvalidConfig) || strings.Contains(err.Error(), testToken) {
			t.Errorf("invalid secret: %v", err)
		}
	}
}

func TestConfigDefaultsAndPrecedence(t *testing.T) {
	first := NewConfig()
	second := NewConfig()
	first.IgnoredErrorCodes[0] = 0
	if !first.Enabled || first.ShortenURLs || !second.IsIgnoredErrorCode(21608) ||
		first.IsIgnoredErrorCode(21608) || len(second.IgnoredErrorCodes) != 4 {
		t.Fatal("PHP config defaults were not independently copied")
	}
	second.IgnoreAllErrors = true
	if !second.IsIgnoredErrorCode(1) {
		t.Fatal("ignore-all does not match arbitrary code")
	}
	if _, err := second.ResolveCredentials(); !errors.Is(err, ErrMissingConfig) {
		t.Fatalf("missing config: %v", err)
	}
	cfg := testConfig(t)
	cfg.Username = testUsername
	if cfg.AuthMode() != AuthToken {
		t.Fatal("partial API key must allow complete token auth")
	}
	password, err := NewSecret(testPassword)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Password = password
	if cfg.AuthMode() != AuthAPIKey {
		t.Fatal("complete API key must take precedence")
	}
	cfg.Username = "bad:username"
	if _, err := cfg.ResolveCredentials(); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("invalid complete API key config: %v", err)
	}
	cfg.Username = testUsername
	for _, option := range []ClientOption{WithEndpoint(Endpoint{}), WithTimeout(0), WithConnectTimeout(-1)} {
		if _, err := NewClient(cfg, option); err == nil {
			t.Fatal("invalid option accepted")
		}
	}
	client, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	cfg.IgnoredErrorCodes[0] = 0
	copy := client.Config()
	copy.IgnoredErrorCodes[0] = 0
	if !client.Config().IsIgnoredErrorCode(21608) {
		t.Fatal("client config aliases ignored codes")
	}
}

func TestSensitiveTypesFormats(t *testing.T) {
	cfg := testConfig(t)
	cfg.DebugTo = testDebug
	creds, err := cfg.ResolveCredentials()
	if err != nil {
		t.Fatal(err)
	}
	client, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	httpErr := HTTPError{StatusCode: 400, Code: 21211, Description: testToken + " " + testTo}
	commErr := CommunicationError{Message: testToken + " " + testTo}
	valErr := ValidationError{sentinel: ErrMissingFrom}
	endpointErr := EndpointError{}
	secret := cfg.AuthToken
	for _, v := range []any{
		secret, &secret, creds, &creds, cfg, &cfg, client, *client,
		httpErr, &httpErr, commErr, &commErr, valErr, &valErr, endpointErr, &endpointErr,
	} {
		for _, verb := range []string{"%v", "%#v", "%+v", "%s", "%q", "%x", "%d"} {
			assertSafeDiagnostic(t, fmt.Sprintf(verb, v))
		}
		var buf bytes.Buffer
		slog.New(slog.NewJSONHandler(&buf, nil)).Info("diagnostic", "value", v)
		assertSafeDiagnostic(t, buf.String())
		data, err := json.Marshal(v)
		switch v.(type) {
		case Secret, *Secret:
			if err == nil {
				t.Fatal("Secret accepted JSON serialization")
			}
			assertSafeDiagnostic(t, err.Error())
		default:
			if err != nil {
				t.Fatalf("marshal %T: %v", v, err)
			}
		}
		assertSafeDiagnostic(t, string(data))
		if textValue, ok := v.(interface{ MarshalText() ([]byte, error) }); ok {
			data, err := textValue.MarshalText()
			if err != nil {
				t.Fatal(err)
			}
			assertSafeDiagnostic(t, string(data))
		}
	}
	if secret.String() != "Secret([redacted])" {
		t.Fatalf("unexpected placeholder: %s", secret)
	}
}

func assertSafeDiagnostic(t *testing.T, value string) {
	t.Helper()
	for _, sensitive := range []string{testToken, testPassword, testAccount, testTo, testFrom, testDebug} {
		if strings.Contains(value, sensitive) {
			t.Fatal("diagnostic contains sensitive data")
		}
	}
}

func TestSanitizers(t *testing.T) {
	creds, err := testConfig(t).ResolveCredentials()
	if err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{testToken, strings.ToLower(testToken), testTo,
		"Bad Request\n", "Unauthorized: " + testTo, "HTTP error: https://example.test"} {
		if got := SanitizePeerMessage(raw, creds); got != WithheldDescription {
			t.Fatalf("peer text was not withheld: %q", got)
		}
		if got := SanitizeTransportMessage(raw, creds); got != withheldTransport {
			t.Fatalf("transport text was not withheld: %q", got)
		}
	}
	if got := SanitizePeerMessage("unAUThorized", creds); got != "Unauthorized" {
		t.Fatalf("canonical phrase = %q", got)
	}
	if got := SanitizeTransportMessage("Unexpected Redirect Rejected", creds); got != "unexpected redirect rejected" {
		t.Fatalf("canonical diagnostic = %q", got)
	}
	for _, raw := range []string{testToken, "prefix AUTH-TOKEN suffix", "%2553YNTHETIC-TWILIO-AUTH-TOKEN-0001",
		`prefix \u0053YNTHETIC-TWILIO-AUTH-TOKEN-0001`, "&#83;YNTHETIC-TWILIO-AUTH-TOKEN-0001"} {
		if got := RedactSecret(raw, testToken); got != Redacted {
			t.Fatal("credential fragment escaped redaction")
		}
	}
	if got := RedactSecret("result%20ok", testToken); got != "result%20ok" {
		t.Fatalf("unrelated diagnostic changed: %q", got)
	}
}
