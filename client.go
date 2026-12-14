package twilio

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultTimeout bounds each Twilio REST request and response.
	DefaultTimeout = 30 * time.Second
	// DefaultConnectTimeout bounds dialing and the TLS handshake.
	DefaultConnectTimeout = 10 * time.Second
	// MaxResponseBytes is the largest accepted Twilio response body.
	MaxResponseBytes = 1 << 20

	maxRetryAfter = 24 * time.Hour
)

// SendResult contains the Twilio REST response, like PHP's MessageInstance or
// CallInstance. Body contains the original successful response bytes.
type SendResult struct {
	// SID is the returned message or call SID.
	SID string
	// Status is the returned message or call status.
	Status string
	// StatusCode is the HTTP response status.
	StatusCode int
	// Body is the successful response body, which may contain personal data.
	Body []byte
}

// Sender sends notifications like PHP Twilio::sendMessage(). For example,
// implementations include [Client] and twiliotest.Fake.
type Sender interface {
	Send(ctx context.Context, to string, envelope Envelope, useAlphanumericSender bool) (*SendResult, error)
	Config() Config
}

// Client sends through the Twilio REST API, like PHP's Twilio class.
// Construct a client with [NewClient]; it can be reused concurrently.
type Client struct {
	state *clientState
}

type clientState struct {
	cfg        Config
	creds      Credentials
	endpoint   Endpoint
	httpClient *http.Client
}

type clientOptions struct {
	endpoint       Endpoint
	httpClient     *http.Client
	timeout        time.Duration
	connectTimeout time.Duration
}

// ClientOption configures [NewClient]. For example, use [WithEndpoint] for a local test.
type ClientOption func(*clientOptions)

// WithEndpoint sets the REST API base URI.
func WithEndpoint(endpoint Endpoint) ClientOption {
	return func(o *clientOptions) { o.endpoint = endpoint }
}

// WithHTTPClient supplies a trusted HTTP client. For example, use a test client
// with its own certificate pool. The sender applies its own redirect policy.
func WithHTTPClient(client *http.Client) ClientOption {
	return func(o *clientOptions) { o.httpClient = client }
}

// WithTimeout sets the positive request deadline, including response body reads.
func WithTimeout(timeout time.Duration) ClientOption {
	return func(o *clientOptions) { o.timeout = timeout }
}

// WithConnectTimeout sets the positive dial and TLS handshake timeout for the
// default transport.
func WithConnectTimeout(timeout time.Duration) ClientOption {
	return func(o *clientOptions) { o.connectTimeout = timeout }
}

// NewClient builds a sender, like PHP's TwilioProvider. Start with [NewConfig]
// and add credentials using [TokenAuth], [APIKeyAuth], or the corresponding fields.
func NewClient(cfg Config, opts ...ClientOption) (*Client, error) {
	creds, err := cfg.ResolveCredentials()
	if err != nil {
		return nil, err
	}
	options := clientOptions{endpoint: DefaultEndpoint(), timeout: DefaultTimeout, connectTimeout: DefaultConnectTimeout}
	for _, apply := range opts {
		if apply != nil {
			apply(&options)
		}
	}
	if options.endpoint.BaseURI() == "" {
		return nil, &EndpointError{}
	}
	if options.timeout <= 0 || options.connectTimeout <= 0 {
		return nil, &ValidationError{sentinel: ErrInvalidConfig}
	}
	return &Client{state: &clientState{
		cfg: cfg.snapshot(), creds: creds, endpoint: options.endpoint,
		httpClient: newHTTPClient(options),
	}}, nil
}

func newHTTPClient(opts clientOptions) *http.Client {
	var client http.Client
	if opts.httpClient != nil {
		client = *opts.httpClient
	}
	if client.Timeout <= 0 || client.Timeout > opts.timeout {
		client.Timeout = opts.timeout
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	transport, standard := client.Transport.(*http.Transport)
	switch {
	case client.Transport == nil || standard && transport == nil:
		dialer := &net.Dialer{Timeout: opts.connectTimeout}
		transport := &http.Transport{
			Proxy:                  http.ProxyFromEnvironment,
			DialContext:            dialer.DialContext,
			TLSClientConfig:        &tls.Config{MinVersion: tls.VersionTLS12},
			TLSHandshakeTimeout:    opts.connectTimeout,
			MaxResponseHeaderBytes: 64 << 10,
			DisableKeepAlives:      true,
		}
		if opts.endpoint.IsLoopbackHTTP() {
			transport.Proxy = nil
		}
		client.Transport = transport
	case standard:
		// Avoid mutating a caller's transport or sharing its idle connections.
		cloned := transport.Clone()
		cloned.DisableKeepAlives = true
		if opts.endpoint.IsLoopbackHTTP() {
			cloned.Proxy = nil
		}
		client.Transport = cloned
	}
	client.Transport = redirectGuard{client.Transport}
	return &client
}

type redirectGuard struct {
	http.RoundTripper
}

func (g redirectGuard) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := g.RoundTripper.RoundTrip(req)
	if err != nil || resp == nil || resp.StatusCode < 300 || resp.StatusCode >= 400 {
		return resp, err
	}
	// net/http parses Location before calling CheckRedirect. Strip every
	// location so even a malformed redirect reaches our status handler.
	copy := *resp
	copy.Header = resp.Header.Clone()
	for name := range copy.Header {
		if strings.EqualFold(name, "Location") {
			delete(copy.Header, name)
		}
	}
	return &copy, nil
}

var _ Sender = (*Client)(nil)

// Config returns a defensive copy of the sender's PHP TwilioConfig equivalent.
func (c *Client) Config() Config {
	if c == nil || c.state == nil {
		return Config{}
	}
	return c.state.cfg.snapshot()
}

// String returns a diagnostic with the client configuration redacted.
func (Client) String() string { return "Client(" + Redacted + ")" }

// GoString returns the redacted diagnostic for Go-syntax formatting.
func (c Client) GoString() string { return c.String() }

// Format writes the redacted diagnostic for any formatting verb.
func (c Client) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(c.String())) }

// LogValue returns the redacted diagnostic for structured logging.
func (c Client) LogValue() slog.Value { return slog.StringValue(c.String()) }

// Send dispatches an envelope, like PHP Twilio::sendMessage(). The caller can
// apply the channel's enablement and ignored-error policy via [Client.Config].
func (c *Client) Send(ctx context.Context, to string, envelope Envelope, useAlphanumericSender bool) (*SendResult, error) {
	if c == nil || c.state == nil {
		return nil, &ValidationError{sentinel: ErrMissingConfig}
	}
	values, err := envelope.ToFormValues(to, c.state.cfg, useAlphanumericSender)
	if err != nil {
		return nil, err
	}
	resource := "Messages.json"
	if envelope.Kind() == KindCall {
		resource = "Calls.json"
	}
	s := c.state
	target := s.endpoint.BaseURI() + "/2010-04-01/Accounts/" + s.creds.account.value + "/" + resource
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(values.Encode()))
	if err != nil {
		return nil, &ValidationError{sentinel: ErrInvalidConfig}
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.SetBasicAuth(s.creds.BasicAuth())
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, communicationFailure("", err, s.creds)
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode >= 300 && resp.StatusCode < 400:
		return nil, communicationFailure("unexpected redirect rejected", nil, s.creds)
	case resp.StatusCode < 200 || resp.StatusCode >= 600:
		return nil, communicationFailure("unexpected HTTP status", nil, s.creds)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, MaxResponseBytes+1))
	if len(body) > MaxResponseBytes {
		return nil, ErrResponseTooLarge
	}
	if err != nil {
		return nil, communicationFailure("failed reading response body", err, s.creds)
	}
	if resp.StatusCode >= 400 {
		return nil, peerHTTPError(resp.StatusCode, resp.Header, body, s.creds, time.Now())
	}

	sid, status, ok := parseSuccessResponse(body)
	if !ok {
		return nil, communicationFailure("invalid response body", nil, s.creds)
	}
	return &SendResult{SID: sid, Status: status, StatusCode: resp.StatusCode, Body: body}, nil
}

func parseSuccessResponse(body []byte) (string, string, bool) {
	var result struct {
		SID    string `json:"sid"`
		Status string `json:"status"`
	}
	if data := bytes.Trim(body, " \t\r\n"); len(data) > 0 && (data[0] != '{' || json.Unmarshal(data, &result) != nil) {
		return "", "", false
	}
	return result.SID, result.Status, true
}

// SendSMS sends an SMS, like PHP Twilio::sendSmsMessage().
func (c *Client) SendSMS(ctx context.Context, to string, message SmsMessage, useAlphanumericSender bool) (*SendResult, error) {
	return c.Send(ctx, to, EnvelopeFromSms(message), useAlphanumericSender)
}

// SendMMS sends an MMS, like PHP Twilio::sendSmsMessage() with a TwilioMmsMessage.
func (c *Client) SendMMS(ctx context.Context, to string, message MmsMessage, useAlphanumericSender bool) (*SendResult, error) {
	return c.Send(ctx, to, EnvelopeFromMms(message), useAlphanumericSender)
}

// SendContentTemplate sends a PHP TwilioContentTemplateMessage equivalent.
func (c *Client) SendContentTemplate(ctx context.Context, to string, message ContentTemplateMessage, useAlphanumericSender bool) (*SendResult, error) {
	return c.Send(ctx, to, EnvelopeFromContentTemplate(message), useAlphanumericSender)
}

// MakeCall places a voice call, like PHP Twilio::makeCall().
func (c *Client) MakeCall(ctx context.Context, to string, message CallMessage) (*SendResult, error) {
	return c.Send(ctx, to, EnvelopeFromCall(message), false)
}

func communicationFailure(message string, err error, creds Credentials) *CommunicationError {
	var cause error
	switch {
	case errors.Is(err, context.Canceled):
		message, cause = "request canceled", context.Canceled
	case errors.Is(err, context.DeadlineExceeded):
		message, cause = "request timed out", context.DeadlineExceeded
	}
	return &CommunicationError{Message: SanitizeTransportMessage(message, creds), cause: cause}
}

func peerHTTPError(status int, headers http.Header, body []byte, creds Credentials, now time.Time) *HTTPError {
	var peer struct {
		Code    json.RawMessage `json:"code"`
		Message json.RawMessage `json:"message"`
	}
	err := json.Unmarshal(body, &peer)
	description := WithheldDescription
	code := 0
	if err == nil {
		var message string
		if json.Unmarshal(peer.Message, &message) == nil {
			description = SanitizePeerMessage(message, creds)
		}
		if parsed, err := strconv.Atoi(string(peer.Code)); err == nil && parsed > 0 && !credentialOverlap(string(peer.Code), creds) {
			code = parsed
		}
	}
	var retryAfter []string
	for name, values := range headers {
		if strings.EqualFold(name, "Retry-After") {
			retryAfter = append(retryAfter, values...)
		}
	}
	delay, ok := parseRetryAfter(retryAfter, now)
	return &HTTPError{StatusCode: status, Code: code, Description: description, RetryAfter: delay, HasRetryAfter: ok}
}

func parseRetryAfter(values []string, now time.Time) (time.Duration, bool) {
	if len(values) != 1 || len(values[0]) > 128 {
		return 0, false
	}
	value := strings.Trim(values[0], " \t")
	if value == "" {
		return 0, false
	}
	if strings.IndexFunc(value, func(r rune) bool { return r < '0' || r > '9' }) < 0 {
		seconds, err := strconv.ParseUint(value, 10, 64)
		if err != nil || seconds >= uint64(maxRetryAfter/time.Second) {
			return maxRetryAfter, true
		}
		return time.Duration(seconds) * time.Second, true
	}
	date, err := http.ParseTime(value)
	if err != nil {
		return 0, false
	}
	return min(max(date.Sub(now), 0), maxRetryAfter), true
}
