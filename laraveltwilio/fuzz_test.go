package laraveltwilio_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-twilio/laraveltwilio"
)

func FuzzRouteUnmarshalJSON(f *testing.F) {
	f.Add([]byte("null"))
	f.Add([]byte(`{"to":""}`))
	f.Add([]byte(`{"to":"+12025550101","alphanumeric":true}`))
	f.Add([]byte(`{"to":"+12025550101\n"}`))
	f.Add([]byte(`{"to":"` + strings.Repeat("x", 1024) + `"}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		var route laraveltwilio.Route
		if err := route.UnmarshalJSON(data); err != nil {
			return
		}
		if len(data) > 1024 {
			t.Fatal("accepted oversized route JSON")
		}
		encoded, err := json.Marshal(route)
		if err != nil {
			t.Fatal(err)
		}
		var decoded laraveltwilio.Route
		if err := decoded.UnmarshalJSON(encoded); err != nil || decoded != route {
			t.Fatalf("accepted route failed to round-trip: %v", err)
		}
	})
}
