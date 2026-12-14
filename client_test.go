package twilio

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func testConfig(t testing.TB) Config {
	t.Helper()
	account, err := ParseAccountSID(testAccount)
	if err != nil {
		t.Fatal(err)
	}
	token, err := NewSecret(testToken)
	if err != nil {
		t.Fatal(err)
	}
	cfg := NewConfig()
	cfg.From, cfg.AccountSID, cfg.AuthToken = testFrom, account, token
	return cfg
}

func testClient(t testing.TB, base string, cfg Config, options ...ClientOption) *Client {
	t.Helper()
	endpoint, err := ParseEndpoint(base)
	if err != nil {
		t.Fatal(err)
	}
	client, err := NewClient(cfg, append([]ClientOption{WithEndpoint(endpoint)}, options...)...)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestClientWire(t *testing.T) {
	cfg := testConfig(t)
	password, err := NewSecret(testPassword)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Username, cfg.Password = testUsername, password
	cfg.AlphanumericSender = "Example"
	cfg.DebugTo = testDebug
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != testUsername || pass != testPassword {
			t.Error("API key auth did not take precedence")
		}
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" || r.Header.Get("Accept") != "application/json" {
			t.Error("incorrect request method or headers")
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse wire form: %v", err)
		}
		if r.PostForm.Get("To") != testDebug {
			t.Error("debug recipient missing on wire")
		}
		prefix := "/mock/2010-04-01/Accounts/" + testAccount
		sid := testMessageSID
		switch r.URL.Path {
		case prefix + "/Messages.json":
			if r.PostForm.Get("From") != "Example" || r.PostForm.Has("StatusCallbackMethod") || !r.PostForm.Has("Body") {
				t.Errorf("unexpected messages form %v", r.PostForm)
			}
			switch r.PostForm.Get("Body") {
			case "SMS":
				if r.PostForm.Has("MediaUrl") || r.PostForm.Has("ContentSid") {
					t.Errorf("unexpected SMS options: %v", r.PostForm)
				}
			case "MMS":
				if r.PostForm.Get("MediaUrl") != testURL {
					t.Errorf("incorrect media URL: %v", r.PostForm)
				}
			case "":
				if r.PostForm.Get("ContentSid") != testContent || r.PostForm.Get("ContentVariables") != `{"1":"Example"}` {
					t.Errorf("incorrect template options: %v", r.PostForm)
				}
			default:
				t.Errorf("unexpected message body: %v", r.PostForm)
			}
		case prefix + "/Calls.json":
			sid = testCallSID
			if r.PostForm.Has("Status") || r.PostForm.Get("Url") != testURL ||
				r.PostForm.Get("From") != testFrom || r.PostForm.Get("StatusCallbackMethod") != "PUT" {
				t.Errorf("unexpected call form: %v", r.PostForm)
			}
		default:
			t.Errorf("unexpected HTTP path %q", r.URL.Path)
		}
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, `{"sid":%q,"status":"queued"}`, sid)
	}))
	defer server.Close()
	client := testClient(t, server.URL+"/mock/", cfg)
	ctx := context.Background()
	check := func(want string, result *SendResult, err error) {
		t.Helper()
		if err != nil || result.SID != want || result.StatusCode != http.StatusCreated ||
			result.Status != "queued" || !bytes.Contains(result.Body, []byte(want)) {
			t.Fatalf("send result: %#v, %v", result, err)
		}
	}
	result, err := client.SendSMS(ctx, testTo, Sms("SMS").StatusCallbackMethod("PUT"), true)
	check(testMessageSID, result, err)
	result, err = client.SendMMS(ctx, testTo, Mms("MMS").MediaURL(testURL), true)
	check(testMessageSID, result, err)
	result, err = client.SendContentTemplate(ctx, testTo, ContentTemplate(testContent).ContentVariables(map[string]any{"1": "Example"}), true)
	check(testMessageSID, result, err)
	result, err = client.MakeCall(ctx, testTo, Call(testURL).Status(CallStatusCompleted).StatusCallbackMethod("PUT"))
	check(testCallSID, result, err)
}

func TestClientHTTPErrorAndTokenAuth(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != testAccount || pass != testToken {
			t.Error("token authorization incorrect")
		}
		w.Header().Add("Retry-After", "1")
		w.Header().Add("Retry-After", "2")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, `{"code":21211,"message":%q}`, "invalid 'to' phone number")
	}))
	defer server.Close()
	client := testClient(t, server.URL, testConfig(t))
	_, err := client.Send(context.Background(), testTo, TextEnvelope("hello"), false)
	var got *HTTPError
	if !errors.Is(err, ErrHTTPError) || !errors.As(err, &got) || got.StatusCode != 400 ||
		got.Code != 21211 || got.Description != "Invalid 'To' Phone Number" || got.HasRetryAfter {
		t.Fatalf("HTTP error: %v", err)
	}
}

func TestPeerErrorBody(t *testing.T) {
	creds, err := testConfig(t).ResolveCredentials()
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		body string
		code int
		desc string
	}{
		{`{"code":21211,"message":"unaUTHorized"}`, 21211, "Unauthorized"},
		{`{"code":21211,"message":{"unexpected":true}}`, 21211, WithheldDescription},
		{`{"code":"21211","message":"Forbidden"}`, 0, "Forbidden"},
		{`{"code":21211.0}`, 0, WithheldDescription},
		{`{"code":21211e0}`, 0, WithheldDescription},
		{`{"code":9999999999999999999999999}`, 0, WithheldDescription},
		{`{"code":-21211}`, 0, WithheldDescription},
		{`{"code":null}`, 0, WithheldDescription},
		{fmt.Sprintf(`{"code":21211,"message":%q}`, testToken+" "+testTo), 21211, WithheldDescription},
		{`{"message":"Unauthorized"}{}`, 0, WithheldDescription},
		{`["Unauthorized"]`, 0, WithheldDescription},
	} {
		got := peerHTTPError(400, nil, []byte(test.body), creds, time.Time{})
		if got.Code != test.code || got.Description != test.desc {
			t.Fatalf("peer error metadata: code=%d description=%q", got.Code, got.Description)
		}
	}
}

func TestRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	for _, test := range []struct {
		values []string
		delay  time.Duration
		ok     bool
	}{
		{[]string{" 0 "}, 0, true},
		{[]string{"42"}, 42 * time.Second, true},
		{[]string{"00001"}, time.Second, true},
		{[]string{"86401"}, 24 * time.Hour, true},
		{[]string{"9999999999999999999999"}, 24 * time.Hour, true},
		{[]string{now.Add(time.Hour).Format(http.TimeFormat)}, time.Hour, true},
		{[]string{now.Add(-time.Hour).Format(http.TimeFormat)}, 0, true},
		{[]string{now.Add(48 * time.Hour).Format(http.TimeFormat)}, 24 * time.Hour, true},
		{[]string{"1", "2"}, 0, false},
		{[]string{"1, 2"}, 0, false},
		{[]string{"+1"}, 0, false},
		{[]string{"1.0"}, 0, false},
		{[]string{"-1"}, 0, false},
		{nil, 0, false},
	} {
		if got, ok := parseRetryAfter(test.values, now); got != test.delay || ok != test.ok {
			t.Errorf("parseRetryAfter(%q) = %s, %v", test.values, got, ok)
		}
	}
}

func TestClientRejectsRedirects(t *testing.T) {
	var forwarded atomic.Int32
	destination := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		forwarded.Add(1)
	}))
	defer destination.Close()
	for _, status := range []int{300, 301, 302, 303, 304, 305, 307, 308, 399} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Location", destination.URL)
				if status == 308 {
					w.Header().Set("Location", "http://"+testToken+"@example.test/%zz")
				}
				w.WriteHeader(status)
			}))
			defer server.Close()
			custom := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
				t.Error("caller redirect hook ran")
				return nil
			}}
			client := testClient(t, server.URL, testConfig(t), WithHTTPClient(custom))
			_, err := client.Send(context.Background(), testTo, TextEnvelope("hello"), false)
			var comm *CommunicationError
			if !errors.Is(err, ErrCommunication) || !errors.As(err, &comm) ||
				comm.Message != "unexpected redirect rejected" || strings.Contains(err.Error(), testToken) {
				t.Fatalf("redirect error: %v", err)
			}
		})
	}
	if forwarded.Load() != 0 {
		t.Fatalf("forwarded %d redirects", forwarded.Load())
	}
}

func TestClientResponseBoundsAndCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
			return
		}
		switch r.PostForm.Get("Body") {
		case "oversized":
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, strings.Repeat("x", MaxResponseBytes+1))
		case "bad JSON":
			io.WriteString(w, testToken)
		case "no content":
			w.WriteHeader(http.StatusNoContent)
		case "delay":
			<-r.Context().Done()
		}
	}))
	defer server.Close()
	client := testClient(t, server.URL, testConfig(t))
	for _, test := range []struct {
		body string
		err  error
	}{
		{"oversized", ErrResponseTooLarge},
		{"bad JSON", ErrCommunication},
		{"no content", nil},
	} {
		_, err := client.Send(context.Background(), testTo, TextEnvelope(test.body), false)
		if !errors.Is(err, test.err) {
			t.Fatalf("send %q: %v", test.body, err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := client.Send(ctx, testTo, TextEnvelope("hello"), false)
	if !errors.Is(err, context.Canceled) || !errors.Is(err, ErrCommunication) {
		t.Fatalf("canceled request: %v", err)
	}
	deadlineClient := testClient(t, server.URL, testConfig(t), WithTimeout(50*time.Millisecond))
	_, err = deadlineClient.Send(context.Background(), testTo, TextEnvelope("delay"), false)
	if !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, ErrCommunication) {
		t.Fatalf("request deadline: %v", err)
	}
}

type lockedLog struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (l *lockedLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.Write(p)
}

func (l *lockedLog) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.String()
}

func TestIdleConnectionDoesNotLogPeerData(t *testing.T) {
	tcp, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	listener := tcp.(*net.TCPListener)
	defer listener.Close()
	listener.SetDeadline(time.Now().Add(5 * time.Second))
	writeUnexpected := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			done <- err
			return
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(5 * time.Second))
		request, err := http.ReadRequest(bufio.NewReader(conn))
		if err != nil {
			done <- err
			return
		}
		_, err = io.Copy(io.Discard, request.Body)
		request.Body.Close()
		if err != nil {
			done <- err
			return
		}
		_, err = io.WriteString(conn, "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: 2\r\n\r\n{}")
		if err != nil {
			done <- err
			return
		}
		<-writeUnexpected
		io.WriteString(conn, testToken+" "+testTo+"\r\n")
		var trailer [1]byte
		_, err = conn.Read(trailer[:])
		// The write can race the peer closing the socket. Either EOF or
		// a reset confirms the connection is no longer reusable.
		if errors.Is(err, io.EOF) || errors.Is(err, syscall.ECONNRESET) {
			err = nil
		}
		done <- err
	}()

	var output lockedLog
	previous := log.Writer()
	log.SetOutput(&output)
	defer log.SetOutput(previous)
	client := testClient(t, "http://"+listener.Addr().String(), testConfig(t))
	result, err := client.Send(context.Background(), testTo, TextEnvelope("hello"), false)
	close(writeUnexpected)
	if err != nil || result.StatusCode != http.StatusOK {
		t.Fatalf("initial raw TCP response: %v, %v", result, err)
	}
	if err := <-done; err != nil {
		t.Fatalf("raw TCP connection did not close: %v", err)
	}
	if logs := output.String(); strings.Contains(logs, testToken) || strings.Contains(logs, testTo) {
		t.Fatal("net/http printed peer data from an idle connection")
	}
}

func TestLoopbackBypassesConfiguredProxy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	transport := &http.Transport{Proxy: func(*http.Request) (*url.URL, error) {
		t.Error("loopback request consulted proxy configuration")
		return nil, errors.New("proxy failure")
	}}
	client := testClient(t, server.URL, testConfig(t), WithHTTPClient(&http.Client{Transport: transport}))
	result, err := client.Send(context.Background(), testTo, TextEnvelope("hello"), false)
	if err != nil || result.StatusCode != http.StatusNoContent || transport.Proxy == nil || transport.DisableKeepAlives {
		t.Fatalf("loopback send or caller transport mutation: %v, %v", result, err)
	}
}

type failingTransport struct{}

func (failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, fmt.Errorf("%s %s: %w", testToken, testTo, context.DeadlineExceeded)
}

func TestTransportCauseIsSanitized(t *testing.T) {
	client := testClient(t, "https://example.test", testConfig(t),
		WithHTTPClient(&http.Client{Transport: failingTransport{}}))
	_, err := client.Send(context.Background(), testTo, TextEnvelope("hello"), false)
	var got *CommunicationError
	if !errors.As(err, &got) || errors.Unwrap(got) != context.DeadlineExceeded ||
		got.Message != "request timed out" {
		t.Fatalf("unexpected transport diagnostic: %v", err)
	}
	assertSafeDiagnostic(t, fmt.Sprintf("%#v", got))
}
