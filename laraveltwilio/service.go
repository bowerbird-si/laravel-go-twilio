package laraveltwilio

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"

	"github.com/bowerbird-si/laravel-go-twilio"
	"github.com/bowerbird-si/laravel-go-twilio/twiliotest"
	laravel "go.laravel.com"
	"go.laravel.com/config"
)

// Service is the application-scoped equivalent of PHP's Twilio service.
// Retrieve it with [From]. Fake installation and delivery can run concurrently.
type Service struct {
	state *serviceState
}

type serviceState struct {
	cfg       Config
	env       config.Environment
	sender    twilio.Sender
	configErr error

	mu   sync.RWMutex
	fake *twiliotest.Fake
}

// From resolves the application's Twilio service from the Laravel context.
// Like laravel.ServicesOf, it panics if the application has no Twilio package.
func From(ctx context.Context) *Service { return laravel.ServicesOf[*Service](ctx) }

// Config returns a snapshot of the application's configured Twilio options.
func (s *Service) Config() Config {
	cfg := s.state.cfg
	cfg.IgnoredErrorCodes = slices.Clone(cfg.IgnoredErrorCodes)
	return cfg
}

// ConfigError returns a missing-credentials error deferred outside production,
// if any. Installing a fake does not change the stored configuration.
func (s *Service) ConfigError() error { return s.state.configErr }

// Sender returns the active Twilio sender or an error if no sender is available.
func (s *Service) Sender() (twilio.Sender, error) {
	if fake := s.activeFake(); fake != nil {
		return fake, nil
	}
	if s.state.configErr != nil {
		return nil, s.state.configErr
	}
	if s.state.sender == nil {
		return nil, twilio.ErrMissingConfig
	}
	return s.state.sender, nil
}

// Send delivers an envelope, like PHP Twilio::sendMessage(). The notification
// channel applies its own enablement and ignored-error policy.
func (s *Service) Send(ctx context.Context, to string, envelope twilio.Envelope, useAlphanumericSender bool) (*twilio.SendResult, error) {
	sender, err := s.Sender()
	if err != nil {
		return nil, err
	}
	return sender.Send(ctx, to, envelope, useAlphanumericSender)
}

// SendSMS delivers a PHP TwilioSmsMessage equivalent.
func (s *Service) SendSMS(ctx context.Context, to string, message twilio.SmsMessage, useAlphanumericSender bool) (*twilio.SendResult, error) {
	return s.Send(ctx, to, twilio.EnvelopeFromSms(message), useAlphanumericSender)
}

// SendMMS delivers a PHP TwilioMmsMessage equivalent.
func (s *Service) SendMMS(ctx context.Context, to string, message twilio.MmsMessage, useAlphanumericSender bool) (*twilio.SendResult, error) {
	return s.Send(ctx, to, twilio.EnvelopeFromMms(message), useAlphanumericSender)
}

// SendContentTemplate delivers a PHP TwilioContentTemplateMessage equivalent.
func (s *Service) SendContentTemplate(ctx context.Context, to string, message twilio.ContentTemplateMessage, useAlphanumericSender bool) (*twilio.SendResult, error) {
	return s.Send(ctx, to, twilio.EnvelopeFromContentTemplate(message), useAlphanumericSender)
}

// MakeCall delivers a PHP TwilioCallMessage equivalent.
func (s *Service) MakeCall(ctx context.Context, to string, message twilio.CallMessage) (*twilio.SendResult, error) {
	return s.Send(ctx, to, twilio.EnvelopeFromCall(message), false)
}

// InstallFake replaces the sender with a recording fake in APP_ENV=testing.
func (s *Service) InstallFake() (*twiliotest.Fake, error) {
	if s.state.env != config.Testing {
		return nil, errors.New("laraveltwilio: Twilio fakes require APP_ENV=testing")
	}
	cfg := s.state.cfg.coreConfig()
	// The recording fake needs only message policy, not HTTP credentials.
	cfg.AccountSID, cfg.Username = twilio.AccountSID{}, ""
	cfg.AuthToken, cfg.Password = twilio.Secret{}, twilio.Secret{}
	fake := twiliotest.New(cfg)
	s.state.mu.Lock()
	s.state.fake = fake
	s.state.mu.Unlock()
	return fake, nil
}

// RestoreFake removes the installed fake, restoring the configured sender.
func (s *Service) RestoreFake() {
	s.state.mu.Lock()
	s.state.fake = nil
	s.state.mu.Unlock()
}

// IsFaked reports whether the active sender is a Twilio testing fake.
func (s *Service) IsFaked() bool {
	return s.activeFake() != nil || isTestFake(s.state.sender)
}

// Fake installs a recording fake on a Laravel test client. It panics if the
// application lacks [Package] or is outside APP_ENV=testing.
func Fake(client interface{ Context() context.Context }) *twiliotest.Fake {
	fake, err := From(client.Context()).InstallFake()
	if err != nil {
		panic(err)
	}
	return fake
}

func (s *Service) activeFake() *twiliotest.Fake {
	s.state.mu.RLock()
	defer s.state.mu.RUnlock()
	return s.state.fake
}

// String returns a diagnostic with configuration and credentials redacted.
func (Service) String() string { return "laraveltwilio.Service(" + twilio.Redacted + ")" }

// GoString returns the redacted diagnostic for Go-syntax formatting.
func (s Service) GoString() string { return s.String() }

// Format writes the redacted diagnostic for every fmt verb.
func (s Service) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(s.String())) }

// LogValue returns the redacted diagnostic for structured logging.
func (s Service) LogValue() slog.Value { return slog.StringValue(s.String()) }

// Send delivers an envelope through the application's Twilio service.
func Send(ctx context.Context, to string, envelope twilio.Envelope, useAlphanumericSender bool) (*twilio.SendResult, error) {
	return From(ctx).Send(ctx, to, envelope, useAlphanumericSender)
}

// SendSMS delivers a PHP TwilioSmsMessage equivalent through the app's service.
func SendSMS(ctx context.Context, to string, message twilio.SmsMessage, useAlphanumericSender bool) (*twilio.SendResult, error) {
	return From(ctx).SendSMS(ctx, to, message, useAlphanumericSender)
}

// MakeCall delivers a PHP TwilioCallMessage equivalent through the app's service.
func MakeCall(ctx context.Context, to string, message twilio.CallMessage) (*twilio.SendResult, error) {
	return From(ctx).MakeCall(ctx, to, message)
}
