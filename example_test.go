package twilio_test

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bowerbird-si/laravel-go-twilio"
	"github.com/bowerbird-si/laravel-go-twilio/twiliotest"
)

func Example() {
	cfg := twilio.NewConfig()
	cfg.From = "+12025550101"
	sender := twiliotest.New(cfg).RespondWith("SM00000000000000000000000000000001", http.StatusCreated)
	message := twilio.EnvelopeFromSms(twilio.Sms("Your order is ready."))

	result, err := sender.Send(context.Background(), "+12025550100", message, false)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(result.StatusCode)
	fmt.Println(sender.Sent()[0].Form.Get("Body"))
	// Output:
	// 201
	// Your order is ready.
}
