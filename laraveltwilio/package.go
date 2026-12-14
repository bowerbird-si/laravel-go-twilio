package laraveltwilio

import (
	"errors"
	"fmt"
	"slices"

	"github.com/bowerbird-si/laravel-go-twilio"
	laravel "go.laravel.com"
	"go.laravel.com/config"
)

// Package installs the Twilio service and channel, like PHP's TwilioProvider.
// Each registration builds fresh application state.
type Package struct {
	configure []func(cfg *Config)
}

// New creates a Laravel package that reads TWILIO_* settings and applies configure.
//
//	laraveltwilio.New(func(cfg *laraveltwilio.Config) {
//		cfg.Queue = "notifications"
//	})
func New(configure ...func(cfg *Config)) *Package {
	return &Package{configure: slices.Clone(configure)}
}

// Register installs [Service] and [Channel], like PHP TwilioProvider::register().
func (p *Package) Register(app *laravel.Registrar) error {
	if p == nil {
		return errors.New("laraveltwilio: package is nil")
	}
	cfg := Config{
		Enabled: true, IgnoredErrorCodes: twilio.DefaultIgnoredCodes(),
		BaseURI: twilio.DefaultBaseURI, Timeout: twilio.DefaultTimeout,
		ConnectTimeout: twilio.DefaultConnectTimeout,
	}
	cfg.readFrom(app.Env())
	for _, configure := range p.configure {
		if configure != nil {
			configure(&cfg)
		}
	}

	svc, err := buildService(cfg, app.Config().App.Env)
	if err != nil {
		return fmt.Errorf("laraveltwilio: %w", err)
	}
	app.Services(svc)
	app.NotificationChannels(Channel.OnConnection(cfg.QueueConnection).OnQueue(cfg.Queue))
	return nil
}

func buildService(cfg Config, env config.Environment) (*Service, error) {
	switch {
	case cfg.envErr != nil:
		return nil, cfg.envErr
	case cfg.Timeout <= 0:
		return nil, errors.New("TWILIO_TIMEOUT must be above zero")
	case cfg.ConnectTimeout <= 0:
		return nil, errors.New("TWILIO_CONNECT_TIMEOUT must be above zero")
	}
	endpoint, err := twilio.ParseEndpoint(cfg.BaseURI)
	if err != nil {
		return nil, fmt.Errorf("TWILIO_BASE_URI: %w", err)
	}
	if env == config.Production && isTestFake(cfg.Sender) {
		return nil, errors.New("a Twilio testing fake cannot be installed in production")
	}

	cfg.IgnoredErrorCodes = slices.Clone(cfg.IgnoredErrorCodes)
	state := &serviceState{cfg: cfg, env: env, sender: cfg.Sender}
	if cfg.Enabled && state.sender == nil {
		opts := []twilio.ClientOption{
			twilio.WithEndpoint(endpoint),
			twilio.WithTimeout(cfg.Timeout),
			twilio.WithConnectTimeout(cfg.ConnectTimeout),
			twilio.WithHTTPClient(cfg.HTTPClient),
		}
		client, err := twilio.NewClient(cfg.coreConfig(), opts...)
		if err != nil {
			if env == config.Production || !errors.Is(err, twilio.ErrMissingConfig) {
				return nil, err
			}
			state.configErr = err
		} else {
			state.sender = client
		}
	}

	return &Service{state: state}, nil
}

func isTestFake(sender twilio.Sender) bool {
	fake, ok := sender.(interface{ IsTwilioTestFake() bool })
	return ok && fake.IsTwilioTestFake()
}
