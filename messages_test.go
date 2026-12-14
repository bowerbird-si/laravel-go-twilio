package twilio

import (
	"encoding/json"
	"errors"
	"math"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

const (
	testAccount     = "AC00000000000000000000000000000001"
	testUsername    = "SK00000000000000000000000000000001"
	testService     = "MG00000000000000000000000000000001"
	testContent     = "HX00000000000000000000000000000001"
	testApplication = "AP00000000000000000000000000000001"
	testMessageSID  = "SM00000000000000000000000000000001"
	testCallSID     = "CA00000000000000000000000000000001"
	testToken       = "SYNTHETIC-TWILIO-AUTH-TOKEN-0001"
	testPassword    = "SYNTHETIC-API-KEY-SECRET-0001"
	testTo          = "+12025550100"
	testFrom        = "+12025550101"
	testDebug       = "+12025550102"
	testOther       = "+12025550110"
	testURL         = "https://example.test/twiml"
)

func TestSMSOptions(t *testing.T) {
	actions := []string{"action-one", "action-two"}
	message := Sms("  notification  ").From(testOther).Sender("Alternate").
		StatusCallback(testURL).StatusCallbackMethod("PUT").MessagingServiceSID(testService).
		ApplicationSID(testApplication).ForceDelivery(true).MaxPrice(0.05).ProvideFeedback(true).
		ValidityPeriod(120).Attempt(2).ContentRetention("discard").AddressRetention("obfuscate").
		SmartEncoded(true).PersistentAction(actions...).ScheduleType("fixed").
		SendAt("2026-12-15T12:00:00Z").SendAsMms(true).RiskCheck("enable")
	actions[0] = "changed"
	cfg := Config{From: testFrom, AlphanumericSender: "Example", DebugTo: testDebug, ShortenURLs: true}
	want := url.Values{
		"To": {testDebug}, "Body": {"notification"}, "From": {"Example"}, "MessagingServiceSid": {testService},
		"StatusCallback": {testURL}, "ApplicationSid": {testApplication}, "ForceDelivery": {"true"},
		"MaxPrice": {"0.05"}, "ProvideFeedback": {"true"}, "ValidityPeriod": {"120"}, "Attempt": {"2"},
		"ContentRetention": {"discard"}, "AddressRetention": {"obfuscate"}, "SmartEncoded": {"true"},
		"PersistentAction": {"action-one", "action-two"}, "ScheduleType": {"fixed"},
		"SendAt": {"2026-12-15T12:00:00Z"}, "SendAsMms": {"true"}, "RiskCheck": {"enable"}, "ShortenUrls": {"true"},
	}
	got, err := message.ToFormValues(testTo, cfg, true)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("SMS form = %v, %v", got, err)
	}
	if message.GetFrom() != testOther || message.GetMessagingServiceSID() != testService {
		t.Fatal("configured alpha sender modified original builder")
	}
	got["PersistentAction"][0] = "changed again"
	again, err := message.ToFormValues(testTo, cfg, true)
	if err != nil || !reflect.DeepEqual(again, want) {
		t.Fatalf("form mutation affected builder: %v, %v", again, err)
	}
}

func TestFalsyOptionsAndSenderFallback(t *testing.T) {
	msg := Sms("  ").StatusCallback("0").StatusCallbackMethod("POST").
		ApplicationSID("").ForceDelivery(false).MaxPrice(0).ProvideFeedback(false).
		ValidityPeriod(0).Attempt(0).ContentRetention("0").AddressRetention("").
		SmartEncoded(false).PersistentAction().ScheduleType("").SendAt("").SendAsMms(false).RiskCheck("")
	cfg := Config{SMSServiceSID: testService}.WithDebugTo("")
	form, err := msg.ToFormValues(testTo, cfg, false)
	want := url.Values{"To": {testTo}, "Body": {""}, "MessagingServiceSid": {testService}}
	if err != nil || !reflect.DeepEqual(form, want) {
		t.Fatalf("falsy options: %v, %v", form, err)
	}
	cfg.From = testFrom
	form, err = msg.Sender("Example").ToFormValues(testTo, cfg, false)
	if err != nil || form.Get("From") != "Example" {
		t.Fatalf("message sender fallback: %v, %v", form, err)
	}
	form, err = msg.ToFormValues(testTo, cfg, true)
	if err != nil || form.Get("From") != testFrom {
		t.Fatalf("config sender fallback: %v, %v", form, err)
	}
	if _, err := msg.ToFormValues(testTo, Config{}, false); !errors.Is(err, ErrMissingFrom) {
		t.Fatalf("missing sender: %v", err)
	}
	if _, err := msg.ToFormValues("", cfg, false); !errors.Is(err, ErrInvalidReceiver) {
		t.Fatalf("missing recipient: %v", err)
	}
	if _, err := msg.MaxPrice(math.NaN()).ToFormValues(testTo, cfg, false); !errors.Is(err, ErrInvalidMessage) {
		t.Fatalf("invalid price: %v", err)
	}
}

func TestMMSAndTemplate(t *testing.T) {
	mms := NewMmsMessage("  caption ").Content("  revised  ").From(testFrom).MediaURL(testURL).SmartEncoded(true)
	form, err := mms.ToFormValues(testTo, Config{}, false)
	if err != nil || !reflect.DeepEqual(form, url.Values{
		"To": {testTo}, "Body": {"revised"}, "From": {testFrom}, "MediaUrl": {testURL}, "SmartEncoded": {"true"},
	}) {
		t.Fatalf("MMS form: %v, %v", form, err)
	}
	m := map[string]any{"1": map[string]any{"count": json.Number("9007199254740993")}}
	message := ContentTemplate(testContent).ContentVariables(m).MessagingServiceSID(testService)
	m["1"].(map[string]any)["count"] = 0
	form, err = message.ToFormValues(testTo, Config{}, false)
	if err != nil || !reflect.DeepEqual(form, url.Values{
		"To": {testTo}, "Body": {""}, "MessagingServiceSid": {testService},
		"ContentSid": {testContent}, "ContentVariables": {`{"1":{"count":9007199254740993}}`},
	}) {
		t.Fatalf("template form: %v, %v", form, err)
	}
	for _, invalid := range []ContentTemplateMessage{
		message.ContentVariables(map[string]any{"unsupported": make(chan int)}),
		message.ContentVariablesJSON("{"),
		message.ContentVariablesJSON(strings.Repeat("[", 33) + strings.Repeat("]", 33)),
	} {
		if _, err := invalid.ToFormValues(testTo, Config{}, false); !errors.Is(err, ErrInvalidMessage) {
			t.Fatalf("template variables accepted: %v", err)
		}
	}
}

func TestCallOptions(t *testing.T) {
	message := NewCallMessage("placeholder").Content("  " + testURL + "  ").
		StatusCallback(testURL + "/callback").StatusCallbackMethod("PUT").Method("GET").
		Status(CallStatusCanceled).FallbackURL(testURL + "/fallback").FallbackMethod("POST")
	cfg := Config{From: testFrom, SMSServiceSID: testService, AlphanumericSender: "Example"}.WithDebugTo("")
	want := url.Values{
		"To": {""}, "From": {testFrom}, "Url": {testURL}, "StatusCallback": {testURL + "/callback"},
		"StatusCallbackMethod": {"PUT"}, "Method": {"GET"},
		"FallbackUrl": {testURL + "/fallback"}, "FallbackMethod": {"POST"},
	}
	got, err := EnvelopeFromCall(message).ToFormValues(testTo, cfg, true)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("call form: %v, %v", got, err)
	}
	cfg.DebugTo, cfg.HasDebugTo = testDebug, false
	got, err = message.From(testOther).URL(testURL+"/other").ToFormValues(testTo, cfg)
	if err != nil || got.Get("To") != testDebug || got.Get("From") != testOther || got.Get("Url") != testURL+"/other" {
		t.Fatalf("explicit call overrides: %v, %v", got, err)
	}
	if _, err := message.ToFormValues(testTo, Config{SMSServiceSID: testService}); !errors.Is(err, ErrMissingFrom) {
		t.Fatalf("call accepted messaging service as its sender: %v", err)
	}
}

func TestEnvelopeRoundTrip(t *testing.T) {
	cfg := Config{From: testFrom}
	for _, test := range []struct {
		envelope Envelope
		kind     MessageKind
		snapshot string
	}{
		{TextEnvelope("hello"), KindSMS, `"content":"hello"`},
		{EnvelopeFromSms(Sms("").StatusCallbackMethod("PUT")), KindSMS, `"statusCallbackMethod":"PUT"`},
		{EnvelopeFromMms(Mms("").MediaURL(testURL).Attempt(2)), KindMMS, `"attempt":2`},
		{EnvelopeFromContentTemplate(ContentTemplate(testContent).ContentVariablesJSON(`{"1":9007199254740993}`)), KindContentTemplate, "9007199254740993"},
		{EnvelopeFromCall(Call(testURL).Status(CallStatusCompleted)), KindCall, `"status":"completed"`},
	} {
		data, err := json.Marshal(test.envelope)
		if err != nil || !strings.Contains(string(data), test.snapshot) {
			t.Fatalf("encode %s: %s, %v", test.kind, data, err)
		}
		var decoded Envelope
		if err := json.Unmarshal(data, &decoded); err != nil || decoded.Kind() != test.kind {
			t.Fatalf("decode %s: kind=%s err=%v", test.kind, decoded.Kind(), err)
		}
		want, err := test.envelope.ToFormValues(testTo, cfg, false)
		got, gotErr := decoded.ToFormValues(testTo, cfg, false)
		if err != nil || gotErr != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("round-trip form %s: %v, %v", test.kind, got, gotErr)
		}
	}
}

func TestEnvelopeBounds(t *testing.T) {
	valid := `{"kind":"sms","message":{"content":"[a] \\\" {}" }}`
	e := Envelope{}
	if err := e.UnmarshalJSON([]byte(valid)); err != nil || e.IsZero() {
		t.Fatalf("valid queue envelope: %v", err)
	}
	for _, raw := range []string{
		"", `{}`, `{"kind":"unknown","message":{}}`, `{"kind":"sms","message":null}`,
		`{"kind":"sms","message":{"forceDelivery":"true"}}`, valid + valid,
		strings.Repeat(" ", MaxEnvelopeJSONBytes) + valid,
		`{"kind":"sms","message":{"persistentAction":` + strings.Repeat("[", 31) + strings.Repeat("]", 31) + "}}",
	} {
		if err := e.UnmarshalJSON([]byte(raw)); !errors.Is(err, ErrInvalidMessage) || e.Kind() != KindSMS {
			t.Fatalf("invalid queue envelope accepted or receiver changed: bytes=%d err=%v", len(raw), err)
		}
	}
	if !boundedJSON(strings.Repeat("[", 32)+strings.Repeat("]", 32)) ||
		boundedJSON(strings.Repeat("[", 33)+strings.Repeat("]", 33)) {
		t.Fatal("depth boundary is incorrect")
	}
	if _, err := json.Marshal(TextEnvelope(strings.Repeat("x", MaxEnvelopeJSONBytes))); !errors.Is(err, ErrInvalidMessage) {
		t.Fatalf("oversized envelope marshal: %v", err)
	}
	if err := json.Unmarshal([]byte("null"), &e); err != nil || !e.IsZero() {
		t.Fatalf("zero envelope: %v", err)
	}
	if _, err := e.ToFormValues(testTo, Config{}, false); !errors.Is(err, ErrInvalidMessage) {
		t.Fatalf("zero envelope form: %v", err)
	}
}

func TestPHPTrimBoundaries(t *testing.T) {
	cfg := NewConfig()
	cfg.From = testFrom

	// PHP trim() strips " \n\r\t\v\x00" and preserves form feed (\f) and NBSP (\u00A0).
	rawBody := " \t\r\n\v\x00\f\u00A0hello world\u00A0\f\x00\v\n\r\t "
	wantBody := "\f\u00A0hello world\u00A0\f"

	smsForm, err := Sms(rawBody).ToFormValues(testTo, cfg, false)
	if err != nil {
		t.Fatalf("Sms ToFormValues: %v", err)
	}
	if smsForm.Get("Body") != wantBody {
		t.Fatalf("SMS Body = %q, want %q", smsForm.Get("Body"), wantBody)
	}

	mmsForm, err := Mms(rawBody).MediaURL("https://example.test/m.png").ToFormValues(testTo, cfg, false)
	if err != nil {
		t.Fatalf("Mms ToFormValues: %v", err)
	}
	if mmsForm.Get("Body") != wantBody {
		t.Fatalf("MMS Body = %q, want %q", mmsForm.Get("Body"), wantBody)
	}

	tplForm, err := ContentTemplate("HX00000000000000000000000000000001").Content(rawBody).ToFormValues(testTo, cfg, false)
	if err != nil {
		t.Fatalf("ContentTemplate ToFormValues: %v", err)
	}
	if tplForm.Get("Body") != wantBody {
		t.Fatalf("Template Body = %q, want %q", tplForm.Get("Body"), wantBody)
	}

	rawURL := " \t\r\n\v\x00\fhttps://example.test/twiml\u00A0\x00\v\n\r\t "
	wantURL := "\fhttps://example.test/twiml\u00A0"
	callForm, err := Call(rawURL).ToFormValues(testTo, cfg)
	if err != nil {
		t.Fatalf("Call ToFormValues: %v", err)
	}
	if callForm.Get("Url") != wantURL {
		t.Fatalf("Call Url = %q, want %q", callForm.Get("Url"), wantURL)
	}
}
