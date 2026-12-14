package twiliotest_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"testing"

	"github.com/bowerbird-si/laravel-go-twilio"
	"github.com/bowerbird-si/laravel-go-twilio/twiliotest"
)

const (
	to         = "+12025550100"
	from       = "+12025550101"
	debugTo    = "+12025550102"
	sid        = "SM00000000000000000000000000000001"
	contentSID = "HX00000000000000000000000000000001"
)

func TestFakeRecordsDefensiveSnapshots(t *testing.T) {
	cfg := twilio.NewConfig().WithDebugTo(debugTo)
	cfg.From, cfg.AlphanumericSender = from, "Example"
	fake := twiliotest.New(cfg).RespondWith(sid, http.StatusCreated)
	fake.AssertNothingSent(t)
	if !fake.IsTwilioTestFake() || !fake.Config().Enabled {
		t.Fatal("configured fake could not be identified")
	}
	codes := fake.Config().IgnoredErrorCodes
	codes[0] = 0
	if !fake.Config().IsIgnoredErrorCode(21608) {
		t.Fatal("fake's config aliases its caller")
	}

	variables := map[string]any{"1": json.Number("9007199254740993")}
	actions := []string{"action"}
	message := twilio.ContentTemplate(contentSID).ContentVariables(variables).PersistentAction(actions...)
	variables["1"], actions[0] = 0, "changed"
	envelope := twilio.EnvelopeFromContentTemplate(message)
	got, err := fake.Send(context.Background(), to, envelope, true)
	if err != nil || got.SID != sid || got.StatusCode != http.StatusCreated {
		t.Fatalf("scripted response: %v, %v", got, err)
	}
	fake.AssertSentCount(t, 1)
	fake.AssertSent(t, func(r twiliotest.Record) bool { return r.Envelope.Kind() == twilio.KindContentTemplate })
	fake.AssertSentTo(t, to, func(r twiliotest.Record) bool {
		return r.UseAlphanumericSender && r.Form.Get("To") == debugTo && r.Form.Get("From") == "Example" &&
			r.Form.Get("PersistentAction") == "action" && r.Form.Get("ContentVariables") == `{"1":9007199254740993}`
	})
	record := fake.SentTo(to)[0]
	record.Form["PersistentAction"][0] = "changed"
	record.Form.Del("ContentVariables")
	record.Envelope.UnmarshalJSON([]byte("null"))
	again := fake.Sent()[0]
	if again.Envelope.IsZero() || again.Form.Get("PersistentAction") != "action" ||
		again.Form.Get("ContentVariables") != `{"1":9007199254740993}` || len(fake.SentTo(debugTo)) != 0 {
		t.Fatal("a returned record aliases the fake's stored snapshot or routing was changed")
	}
}

func TestFakeFailuresAndConcurrentSends(t *testing.T) {
	cfg := twilio.Config{From: from}
	fake := twiliotest.New(cfg)
	ctx := context.Background()
	message := twilio.TextEnvelope("hello")
	failure := errors.New("scripted failure")
	fake.FailWith(failure)
	if _, err := fake.Send(ctx, to, message, false); !errors.Is(err, failure) {
		t.Fatalf("scripted failure: %v", err)
	}
	fake.AssertSentCount(t, 1)
	fake.RespondWith(sid, http.StatusCreated)
	var workers sync.WaitGroup
	for range 20 {
		workers.Go(func() {
			got, err := fake.Send(ctx, to, message, false)
			if err != nil || got.SID != sid {
				t.Errorf("send after RespondWith: %v, %v", got, err)
			}
			if len(fake.SentTo(to)) == 0 {
				t.Error("concurrent send not recorded")
			}
		})
	}
	workers.Wait()
	fake.AssertSentCount(t, 21)

	fake.Reset()
	fake.AssertNothingSent(t)
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := fake.Send(canceled, to, message, false); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled send: %v", err)
	}
	if _, err := fake.Send(ctx, to, twilio.Envelope{}, false); !errors.Is(err, twilio.ErrInvalidMessage) {
		t.Fatalf("invalid send: %v", err)
	}
	fake.AssertNothingSent(t)
	if result, err := fake.Send(ctx, to, message, false); err != nil || result.StatusCode != http.StatusOK || result.SID != "" {
		t.Fatalf("reset response: %v, %v", result, err)
	}
}
