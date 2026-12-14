package twilio

import (
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"html"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"unicode"
)

const (
	// Redacted marks withheld sensitive text.
	Redacted = "[redacted]"

	// WithheldDescription replaces unrecognized peer error descriptions.
	WithheldDescription = "error description withheld"

	maxDecodePasses    = 4
	maxDiagnosticBytes = 8192
	withheldTransport  = "transport error (details withheld)"
)

// Secret holds a TwilioConfig password or auth token. Use [NewSecret] to create one.
type Secret struct {
	value *string
}

// NewSecret validates a TwilioConfig password or auth token. For example, pass
// the result of reading TWILIO_AUTH_TOKEN from the application's secret store.
func NewSecret(raw string) (Secret, error) {
	if raw == "" || len(raw) > 512 || strings.Contains(raw, ":") || hasWhitespaceOrControl(raw) {
		return Secret{}, &ValidationError{sentinel: ErrInvalidConfig}
	}
	return Secret{value: &raw}, nil
}

// ExposeSecret returns the credential for authentication.
func (s Secret) ExposeSecret() string {
	if s.value == nil {
		return ""
	}
	return *s.value
}

// IsZero reports whether the credential is unset.
func (s Secret) IsZero() bool { return s.value == nil }

// Equal compares credentials in constant time for inputs of the same length.
func (s Secret) Equal(other Secret) bool {
	return subtle.ConstantTimeCompare([]byte(s.ExposeSecret()), []byte(other.ExposeSecret())) == 1
}

// String returns a redacted diagnostic.
func (Secret) String() string { return "Secret(" + Redacted + ")" }

// GoString returns the redacted diagnostic for Go-syntax formatting.
func (s Secret) GoString() string { return s.String() }

// Format writes the redacted diagnostic for any formatting verb.
func (s Secret) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(s.String())) }

// LogValue returns the redacted diagnostic for structured logging.
func (s Secret) LogValue() slog.Value { return slog.StringValue(s.String()) }

// MarshalText returns the redacted diagnostic for text encoders.
func (s Secret) MarshalText() ([]byte, error) { return []byte(s.String()), nil }

// MarshalJSON rejects attempts to serialize a Secret.
func (Secret) MarshalJSON() ([]byte, error) {
	return nil, &ValidationError{sentinel: errSecretSerialization}
}

// AccountSID is the validated TwilioConfig account_sid used in REST API paths.
type AccountSID struct {
	value string
}

// ParseAccountSID accepts an AC prefix followed by 32 ASCII hex digits.
func ParseAccountSID(raw string) (AccountSID, error) {
	if len(raw) != 34 || !strings.HasPrefix(raw, "AC") {
		return AccountSID{}, &ValidationError{sentinel: ErrInvalidAccountSID}
	}
	for i := 2; i < len(raw); i++ {
		c := raw[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return AccountSID{}, &ValidationError{sentinel: ErrInvalidAccountSID}
		}
	}
	return AccountSID{value: raw}, nil
}

// String returns the validated SID.
func (s AccountSID) String() string { return s.value }

// Credentials holds the Basic Auth credentials selected by PHP's TwilioProvider.
// Construct it with [TokenAuth] or [APIKeyAuth].
type Credentials struct {
	account  AccountSID
	user     string
	password Secret
	mode     AuthMode
}

// APIKeyAuth constructs the PHP provider's username and password authentication.
func APIKeyAuth(username string, password Secret, accountSID AccountSID) (Credentials, error) {
	if accountSID.value == "" || password.IsZero() || username == "" {
		return Credentials{}, &ValidationError{sentinel: ErrMissingConfig}
	}
	for i := range len(username) {
		c := username[i]
		if c <= ' ' || c >= 127 || c == ':' {
			return Credentials{}, &ValidationError{sentinel: ErrInvalidConfig}
		}
	}
	return Credentials{account: accountSID, user: username, password: password, mode: AuthAPIKey}, nil
}

// TokenAuth constructs the PHP provider's account SID and auth token authentication.
func TokenAuth(accountSID AccountSID, authToken Secret) (Credentials, error) {
	if accountSID.value == "" || authToken.IsZero() {
		return Credentials{}, &ValidationError{sentinel: ErrMissingConfig}
	}
	return Credentials{account: accountSID, user: accountSID.value, password: authToken, mode: AuthToken}, nil
}

// BasicAuth returns the username and password for use in outbound authentication.
func (c Credentials) BasicAuth() (user, pass string) { return c.user, c.password.ExposeSecret() }

// String returns a redacted diagnostic for the credentials.
func (Credentials) String() string { return "Credentials(" + Redacted + ")" }

// GoString returns the redacted diagnostic for Go-syntax formatting.
func (c Credentials) GoString() string { return c.String() }

// Format writes the redacted diagnostic for any formatting verb.
func (c Credentials) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(c.String())) }

// LogValue returns the redacted diagnostic for structured logging.
func (c Credentials) LogValue() slog.Value { return slog.StringValue(c.String()) }

// MarshalText returns the redacted diagnostic for text encoders.
func (c Credentials) MarshalText() ([]byte, error) { return []byte(c.String()), nil }

// MarshalJSON returns a JSON string containing only the redacted diagnostic.
func (c Credentials) MarshalJSON() ([]byte, error) { return marshalDiagnostic(c.String()) }

func hasWhitespaceOrControl(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) })
}

// RedactSecret replaces the diagnostic with [Redacted] when it contains a
// credential or a recognizable fragment, including common escaped forms.
func RedactSecret(text string, secrets ...string) string {
	if len(text) > maxDiagnosticBytes || len(secrets) > 16 {
		return Redacted
	}
	for _, secret := range secrets {
		if len(secret) > maxDiagnosticBytes {
			return Redacted
		}
	}
	original := text
	for i := 0; i <= maxDecodePasses; i++ {
		for _, secret := range secrets {
			if overlapsSecret(text, secret) {
				return Redacted
			}
		}
		decoded := decodeDiagnostic(text)
		if decoded == text {
			break
		}
		if i == maxDecodePasses {
			return Redacted
		}
		text = decoded
	}
	return original
}

func decodeDiagnostic(text string) string {
	// Decode valid escapes even if unrelated percent escapes are malformed.
	var out strings.Builder
	for i := 0; i < len(text); i++ {
		if text[i] == '%' && i+2 < len(text) {
			decoded, err := url.PathUnescape(text[i : i+3])
			if err == nil {
				out.WriteString(decoded)
				i += 2
				continue
			}
		}
		if text[i] == '\\' && i+1 < len(text) {
			switch text[i+1] {
			case 'u':
				if i+6 <= len(text) {
					if r, err := strconv.ParseUint(text[i+2:i+6], 16, 16); err == nil {
						out.WriteRune(rune(r))
						i += 5
						continue
					}
				}
			case '\\', '/':
				i++
			}
		}
		out.WriteByte(text[i])
	}
	return html.UnescapeString(out.String())
}

func overlapsSecret(text, secret string) bool {
	if text == "" || secret == "" {
		return false
	}
	text, secret = strings.ToLower(text), strings.ToLower(secret)
	if strings.Contains(text, secret) || len(text) >= 4 && strings.Contains(secret, text) {
		return true
	}
	isSeparator := func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }
	for token := range strings.FieldsFuncSeq(text, isSeparator) {
		if len(token) >= 4 && strings.Contains(secret, token) {
			return true
		}
	}
	for i := 0; len(text) >= 8 && i+8 <= len(secret); i++ {
		if strings.Contains(text, secret[i:i+8]) {
			return true
		}
	}
	return false
}

var peerPhrases = []string{
	"Bad Request", "Unauthorized", "Forbidden", "Not Found", "Method Not Allowed",
	"Request Timeout", "Conflict", "Unprocessable Entity", "Too Many Requests",
	"Internal Server Error", "Bad Gateway", "Service Unavailable", "Gateway Timeout",
	"Authentication Error", "Authenticate", "Invalid 'To' Phone Number",
	"'To' number is not a valid mobile number", "Permission Denied",
}

var transportPhrases = []string{
	"unexpected redirect rejected", "request canceled", "request timed out",
	"failed reading response body", "invalid response body", "unexpected HTTP status",
}

// SanitizePeerMessage returns a canonical Twilio or HTTP phrase when safe,
// or [WithheldDescription] for arbitrary peer text.
func SanitizePeerMessage(raw string, creds Credentials) string {
	return safePhrase(raw, creds, peerPhrases, WithheldDescription)
}

// SanitizeTransportMessage returns a fixed transport diagnostic for recognized
// local failures and withholds arbitrary transport text.
func SanitizeTransportMessage(raw string, creds Credentials) string {
	return safePhrase(raw, creds, transportPhrases, withheldTransport)
}

func safePhrase(raw string, creds Credentials, phrases []string, fallback string) string {
	if len(raw) > 256 {
		return fallback
	}
	for _, phrase := range phrases {
		if strings.EqualFold(raw, phrase) && !credentialOverlap(phrase, creds) {
			return phrase
		}
	}
	return fallback
}

func credentialOverlap(text string, creds Credentials) bool {
	user, pass := creds.BasicAuth()
	basic := ""
	if pass != "" {
		basic = base64.StdEncoding.EncodeToString([]byte(user + ":" + pass))
	}
	return RedactSecret(text, user, pass, creds.account.value, basic) == Redacted
}
