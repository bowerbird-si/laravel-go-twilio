package twiliotest

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"sync"
	"testing"

	"github.com/bowerbird-si/laravel-go-twilio"
)

// Record is a snapshot of a send, like a call recorded by a PHP Twilio mock.
type Record struct {
	// To is the original recipient before debug overrides.
	To string
	// Envelope contains the message supplied by the caller.
	Envelope twilio.Envelope
	// UseAlphanumericSender is the sender-selection flag supplied by the caller.
	UseAlphanumericSender bool
	// Form is the wire form including any configured overrides.
	Form url.Values
}

// Fake records sends without network I/O, like the PHP tests' Twilio service mock.
// Use [New] to configure a sender. The zero value is ready to use.
type Fake struct {
	mu         sync.Mutex
	cfg        twilio.Config
	sent       []Record
	sid        string
	statusCode int
	err        error
}

var _ twilio.Sender = (*Fake)(nil)

// New constructs an empty PHP-style recording fake. Supply a config to test
// routing, or use New() for the default configuration.
func New(config ...twilio.Config) *Fake {
	cfg := twilio.NewConfig()
	if len(config) > 0 {
		cfg = config[0]
	}
	cfg.IgnoredErrorCodes = slices.Clone(cfg.IgnoredErrorCodes)
	return &Fake{cfg: cfg}
}

// IsTwilioTestFake identifies this implementation as a test fake.
func (*Fake) IsTwilioTestFake() bool { return true }

// Config returns a defensive copy of the fake's PHP TwilioConfig equivalent.
func (f *Fake) Config() twilio.Config {
	cfg := f.cfg
	cfg.IgnoredErrorCodes = slices.Clone(cfg.IgnoredErrorCodes)
	return cfg
}

// Send validates and records a Twilio::sendMessage() call and returns the
// scripted result. Configuration sender rules apply, just as on the real client.
func (f *Fake) Send(ctx context.Context, to string, envelope twilio.Envelope, useAlphanumericSender bool) (*twilio.SendResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	form, err := envelope.ToFormValues(to, f.cfg, useAlphanumericSender)
	if err != nil {
		return nil, err
	}
	data, err := envelope.MarshalJSON()
	if err != nil {
		return nil, err
	}
	var snapshot twilio.Envelope
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&snapshot); err != nil {
		return nil, err
	}

	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, Record{To: to, Envelope: snapshot, UseAlphanumericSender: useAlphanumericSender, Form: form})
	if f.err != nil {
		return nil, f.err
	}
	status := f.statusCode
	if status == 0 {
		status = http.StatusOK
	}
	return &twilio.SendResult{SID: f.sid, StatusCode: status}, nil
}

// RespondWith scripts a response for subsequent sends and clears any failure.
func (f *Fake) RespondWith(sid string, statusCode int) *Fake {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sid, f.statusCode, f.err = sid, statusCode, nil
	return f
}

// FailWith scripts a failure for subsequent sends.
func (f *Fake) FailWith(err error) *Fake {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
	return f
}

// Sent returns defensive copies of recorded sends in order.
func (f *Fake) Sent() []Record {
	f.mu.Lock()
	defer f.mu.Unlock()
	records := slices.Clone(f.sent)
	for i := range records {
		records[i].Form = maps.Clone(records[i].Form)
		for key, values := range records[i].Form {
			records[i].Form[key] = slices.Clone(values)
		}
	}
	return records
}

// SentTo returns recorded sends to the original recipient before debug overrides.
func (f *Fake) SentTo(to string) []Record {
	return slices.DeleteFunc(f.Sent(), func(record Record) bool { return record.To != to })
}

// Count returns the number of recorded sends.
func (f *Fake) Count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.sent)
}

// AssertSent requires a recorded send matching every supplied predicate.
func (f *Fake) AssertSent(t testing.TB, predicates ...func(Record) bool) {
	t.Helper()
	assertMatches(t, f.Sent(), predicates)
}

// AssertSentTo requires a send to the original recipient matching each predicate.
func (f *Fake) AssertSentTo(t testing.TB, to string, predicates ...func(Record) bool) {
	t.Helper()
	assertMatches(t, f.SentTo(to), predicates)
}

func assertMatches(t testing.TB, records []Record, predicates []func(Record) bool) {
	t.Helper()
	for _, record := range records {
		match := true
		for _, predicate := range predicates {
			if predicate != nil && !predicate(record) {
				match = false
				break
			}
		}
		if match {
			return
		}
	}
	t.Fatalf("twiliotest: no matching send (%d candidate records)", len(records))
}

// AssertSentCount requires exactly count recorded sends.
func (f *Fake) AssertSentCount(t testing.TB, count int) {
	t.Helper()
	if got := f.Count(); got != count {
		t.Fatalf("twiliotest: got %d sends, want %d", got, count)
	}
}

// AssertNothingSent requires no recorded sends.
func (f *Fake) AssertNothingSent(t testing.TB) {
	t.Helper()
	f.AssertSentCount(t, 0)
}

// Reset clears recorded sends, scripted responses and scripted failures.
func (f *Fake) Reset() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent, f.sid, f.statusCode, f.err = nil, "", 0, nil
}
