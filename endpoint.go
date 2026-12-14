package twilio

import (
	"fmt"
	"log/slog"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

// DefaultBaseURI is the default Twilio REST API origin used by the PHP SDK.
const DefaultBaseURI = "https://api.twilio.com"

// Endpoint is a validated base URI for the Twilio REST API. For example, use
// [DefaultEndpoint] for production or [ParseEndpoint] with an httptest URL.
type Endpoint struct {
	baseURI      string
	summary      string
	loopbackHTTP bool
}

// DefaultEndpoint returns the PHP SDK's default Twilio REST API origin.
func DefaultEndpoint() Endpoint {
	return Endpoint{baseURI: DefaultBaseURI, summary: DefaultBaseURI}
}

// ParseEndpoint validates an HTTPS base URI, such as "https://example.test/api".
// Plain HTTP is accepted only for numeric loopback addresses. Errors omit raw input.
func ParseEndpoint(raw string) (Endpoint, error) {
	if strings.ContainsAny(raw, "\\?#") || hasWhitespaceOrControl(raw) {
		return Endpoint{}, &EndpointError{}
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return Endpoint{}, &EndpointError{}
	}

	host := u.Hostname()
	ip, ipErr := netip.ParseAddr(host)
	bracketed := strings.HasPrefix(u.Host, "[")
	if ipErr == nil {
		if ip.Zone() != "" || bracketed != ip.Is6() {
			return Endpoint{}, &EndpointError{}
		}
	} else if bracketed || !validHostname(host) {
		return Endpoint{}, &EndpointError{}
	}
	if port := u.Port(); port != "" || strings.HasSuffix(u.Host, ":") {
		p, err := strconv.ParseUint(port, 10, 16)
		if err != nil || p == 0 {
			return Endpoint{}, &EndpointError{}
		}
	}
	loopbackHTTP := u.Scheme == "http"
	if loopbackHTTP && (ipErr != nil || ip.Is4In6() || !ip.IsLoopback()) {
		return Endpoint{}, &EndpointError{}
	}

	// Check decoded paths as well as the original so intermediaries that
	// unescape a path more than once cannot introduce a dot segment.
	path := u.Path
	for i := 0; ; i++ {
		if strings.ContainsAny(path, "\\?#") || hasWhitespaceOrControl(path) {
			return Endpoint{}, &EndpointError{}
		}
		for segment := range strings.SplitSeq(path, "/") {
			if segment == "." || segment == ".." {
				return Endpoint{}, &EndpointError{}
			}
		}
		if !strings.Contains(path, "%") {
			break
		}
		path, err = url.PathUnescape(path)
		if err != nil || i == maxDecodePasses {
			return Endpoint{}, &EndpointError{}
		}
	}

	summary := u.Scheme + "://" + u.Host
	return Endpoint{baseURI: summary + strings.TrimRight(u.EscapedPath(), "/"), summary: summary, loopbackHTTP: loopbackHTTP}, nil
}

func validHostname(host string) bool {
	host = strings.TrimSuffix(host, ".")
	if host == "" || len(host) > 253 {
		return false
	}
	for label := range strings.SplitSeq(host, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := range len(label) {
			c := label[i]
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-') {
				return false
			}
		}
	}
	return true
}

// SafeSummary returns the scheme and authority, omitting any base path.
func (e Endpoint) SafeSummary() string { return e.summary }

// BaseURI returns the validated URI, including any base path.
func (e Endpoint) BaseURI() string { return e.baseURI }

// IsLoopbackHTTP reports whether the endpoint uses HTTP on numeric loopback.
func (e Endpoint) IsLoopbackHTTP() bool { return e.loopbackHTTP }

// String returns [Endpoint.SafeSummary].
func (e Endpoint) String() string { return e.SafeSummary() }

// GoString returns [Endpoint.SafeSummary] for Go-syntax formatting.
func (e Endpoint) GoString() string { return e.String() }

// Format writes [Endpoint.SafeSummary] for any formatting verb.
func (e Endpoint) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(e.String())) }

// LogValue returns [Endpoint.SafeSummary] for structured logging.
func (e Endpoint) LogValue() slog.Value { return slog.StringValue(e.String()) }
