// Package conformance shares the PHP fixture loader and wire assertions used by
// the core and Laravel adapter tests.
package conformance

import (
	"encoding/json"
	"fmt"
	"maps"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"sync/atomic"
	"testing"
)

const (
	AccountSID = "AC00000000000000000000000000000001"
	Username   = "SK00000000000000000000000000000001"
	AuthToken  = "SYNTHETIC-TWILIO-AUTH-TOKEN-0001"
	Password   = "SYNTHETIC-TWILIO-API-SECRET-0001"
	From       = "+12025550100"
	To         = "+12025550101"
	MessageSID = "SM00000000000000000000000000000001"
	CallSID    = "CA00000000000000000000000000000001"
	Alpha      = "ExampleApp"
)

type Case[Input, Expected any] struct {
	ID       string
	Input    Input
	Expected Expected
}

func Load[Input, Expected any](t *testing.T, path string, count int) []Case[Input, Expected] {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct{ Cases []Case[Input, Expected] }
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Cases) != count {
		t.Fatalf("%s has %d cases, want %d", path, len(fixture.Cases), count)
	}
	ids := make(map[string]bool, count)
	for _, c := range fixture.Cases {
		if c.ID == "" || ids[c.ID] {
			t.Fatalf("missing or duplicate fixture ID %q", c.ID)
		}
		ids[c.ID] = true
	}
	return fixture.Cases
}

type Outcome struct {
	OK        bool
	SID       *string
	Skipped   bool
	Exception string
	Status    int
	Code      int
}

type Request struct {
	Method       string
	URL          string
	AuthUser     string `json:"auth_user"`
	AuthPassword string `json:"auth_password"`
	Data         map[string]any
}

type Delivery struct {
	Outcome  Outcome
	Requests []Request
}

type Response struct {
	Status  int
	SID     string
	Code    int
	Message string
}

// Serve checks each HTTP request against the recorded PHP input, then returns
// the scenario's scripted Twilio response. Cleanup checks the request count.
func Serve(t *testing.T, requests []Request, response Response) (*httptest.Server, func() int) {
	t.Helper()
	var count atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		index := int(count.Add(1)) - 1
		if index >= len(requests) {
			t.Errorf("unexpected request %d: %s %s", index+1, r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		checkRequest(t, r, requests[index])
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(response.Status)
		if response.SID != "" {
			_ = json.NewEncoder(w).Encode(map[string]string{"sid": response.SID, "status": "queued"})
		} else {
			_ = json.NewEncoder(w).Encode(map[string]any{"code": response.Code, "message": response.Message})
		}
	}))
	t.Cleanup(func() {
		server.Close()
		if got := int(count.Load()); got != len(requests) {
			t.Errorf("got %d HTTP requests, want %d", got, len(requests))
		}
	})
	return server, func() int { return int(count.Load()) }
}

func checkRequest(t *testing.T, r *http.Request, want Request) {
	t.Helper()
	wantURL, err := url.Parse(want.URL)
	if err != nil {
		t.Error(err)
		return
	}
	if r.Method != want.Method || r.URL.RequestURI() != wantURL.RequestURI() {
		t.Errorf("got %s %s, want %s %s", r.Method, r.URL.RequestURI(), want.Method, wantURL.RequestURI())
	}
	if user, pass, ok := r.BasicAuth(); !ok || user != want.AuthUser || pass != want.AuthPassword {
		t.Error("Basic Auth does not match the fixture")
	}
	if media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || media != "application/x-www-form-urlencoded" {
		t.Errorf("unexpected Content-Type %q", r.Header.Get("Content-Type"))
	}
	if err := r.ParseForm(); err != nil {
		t.Error(err)
		return
	}
	values := make(url.Values, len(want.Data))
	for key, value := range want.Data {
		if list, ok := value.([]any); ok {
			for _, item := range list {
				values.Add(key, fmt.Sprint(item))
			}
		} else {
			values.Set(key, fmt.Sprint(value))
		}
	}
	if !maps.EqualFunc(r.PostForm, values, slices.Equal[[]string]) {
		t.Errorf("form = %v, want %v", r.PostForm, values)
	}
}
