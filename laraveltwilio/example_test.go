package laraveltwilio_test

import (
	"context"
	"fmt"

	"github.com/bowerbird-si/laravel-go-twilio/laraveltwilio"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/notification"
)

func Example() {
	app, err := laravel.New(laravel.Options{
		Env: config.NewEnv(map[string]string{
			"APP_ENV":     "testing",
			"APP_KEY":     "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
			"TWILIO_FROM": "+12025550100",
		}),
		Packages: []laravel.Package{laraveltwilio.New()},
	})
	if err != nil {
		panic(err)
	}
	defer app.Close()

	ctx := app.Context(context.Background())
	fake, err := laraveltwilio.From(ctx).InstallFake()
	if err != nil {
		panic(err)
	}
	routes := notification.Routes{laraveltwilio.ChannelName: laraveltwilio.To("+12025550101")}
	if err := notification.Send[any](ctx, twilioNotification{laraveltwilio.Text("Order ready")}, routes); err != nil {
		panic(err)
	}
	fmt.Println(fake.Sent()[0].Form.Get("Body"))
	// Output: Order ready
}
