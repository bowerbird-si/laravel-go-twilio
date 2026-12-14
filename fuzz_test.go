package twilio

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func FuzzParseEndpoint(f *testing.F) {
	f.Add(DefaultBaseURI)
	f.Add("http://[::1]:8080")
	f.Add("https://example.test/%252e%252e")
	f.Add("http://[::ffff:127.0.0.1]")
	f.Fuzz(func(t *testing.T, raw string) {
		endpoint, err := ParseEndpoint(raw)
		if err != nil {
			if endpoint.BaseURI() != "" || err.Error() != ErrInvalidEndpoint.Error() {
				t.Fatal("rejected endpoint retained input")
			}
			return
		}
		again, err := ParseEndpoint(endpoint.BaseURI())
		if err != nil || again != endpoint {
			t.Fatal("base URI must parse to an equivalent endpoint")
		}
		if !strings.HasPrefix(endpoint.BaseURI(), "https://") && !endpoint.IsLoopbackHTTP() {
			t.Fatal("accepted a non-TLS endpoint outside numeric loopback")
		}
	})
}

func FuzzParseAccountSID(f *testing.F) {
	f.Add(testAccount)
	f.Add(testUsername)
	f.Add("AC/../../")
	f.Fuzz(func(t *testing.T, raw string) {
		sid, err := ParseAccountSID(raw)
		if err != nil {
			if sid.String() != "" || err.Error() != ErrInvalidAccountSID.Error() {
				t.Fatal("rejected account SID retained input")
			}
			return
		}
		if sid.String() != raw || len(raw) != 34 || !strings.HasPrefix(raw, "AC") ||
			strings.ContainsFunc(raw[2:], func(r rune) bool { return !strings.ContainsRune("0123456789abcdefABCDEF", r) }) {
			t.Fatal("accepted an invalid SID")
		}
	})
}

func FuzzRedactSecret(f *testing.F) {
	f.Add(testToken)
	f.Add("%2553YNTHETIC-TWILIO-AUTH-TOKEN-0001")
	f.Add("unrelated")
	f.Fuzz(func(t *testing.T, raw string) {
		got := RedactSecret(raw, testToken)
		if got != Redacted && (raw != got || strings.Contains(strings.ToLower(got), strings.ToLower(testToken))) {
			t.Fatal("redaction returned altered input or exposed a token")
		}
	})
}

func FuzzPeerErrorBody(f *testing.F) {
	f.Add([]byte(`{"code":21211,"message":"Invalid 'To' Phone Number"}`))
	f.Add([]byte(`{"code":21211.1}`))
	f.Add([]byte(testToken))
	creds, err := testConfig(f).ResolveCredentials()
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > MaxResponseBytes {
			t.Skip()
		}
		err := peerHTTPError(400, nil, raw, creds, time.Time{})
		assertSafeDiagnostic(t, err.Error())
		if err.StatusCode != 400 || err.Code < 0 ||
			SanitizePeerMessage(err.Description, creds) != err.Description {
			t.Fatal("unsafe or unexpected peer metadata")
		}
	})
}

func FuzzSuccessResponseBody(f *testing.F) {
	f.Add([]byte(`{"sid":"SM00000000000000000000000000000001","status":"queued"}`))
	f.Add([]byte(`  {}`))
	f.Add([]byte(``))
	f.Add([]byte(`[]`))
	f.Add([]byte(`{"sid":123}`))
	f.Add([]byte(`not-json`))
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > MaxResponseBytes {
			t.Skip()
		}
		sid, status, ok := parseSuccessResponse(raw)
		if !ok && (sid != "" || status != "") {
			t.Fatal("failed parse returned non-empty metadata")
		}
	})
}

func FuzzRetryAfter(f *testing.F) {
	f.Add("120", false)
	f.Add("Mon, 14 Dec 2026 12:01:00 GMT", false)
	f.Add("1", true)
	f.Fuzz(func(t *testing.T, raw string, duplicate bool) {
		now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
		values := []string{raw}
		if duplicate {
			values = append(values, raw)
		}
		delay, ok := parseRetryAfter(values, now)
		if delay < 0 || delay > maxRetryAfter || duplicate && ok || !ok && delay != 0 {
			t.Fatalf("invalid Retry-After result: %v, %v", delay, ok)
		}
	})
}

func FuzzEnvelopeUnmarshalJSON(f *testing.F) {
	f.Add([]byte(`{"kind":"sms","message":{"content":"hi"}}`))
	f.Add([]byte(`{"kind":"content_template","message":{"contentVariables":"{}"}}`))
	f.Add([]byte("null"))
	f.Add([]byte(`{"kind":"call","message":null}`))
	f.Fuzz(func(t *testing.T, raw []byte) {
		var envelope Envelope
		if err := envelope.UnmarshalJSON(raw); err != nil {
			if !envelope.IsZero() {
				t.Fatal("invalid data partially changed the envelope")
			}
			return
		}
		data, err := json.Marshal(envelope)
		if err != nil {
			// A minimally escaped input can increase in size when re-encoded.
			if len(raw) < MaxEnvelopeJSONBytes/6 || !errors.Is(err, ErrInvalidMessage) {
				t.Fatal(err)
			}
			return
		}
		var decoded Envelope
		if err := decoded.UnmarshalJSON(data); err != nil || decoded.Kind() != envelope.Kind() {
			t.Fatalf("round-trip envelope: %v", err)
		}
	})
}
