# Twilio sender threat model

The sender handles Twilio account and API credentials, recipient and sender addresses,
notification content, template variables, and callback, media, or TwiML URLs. An HTTP
peer can control its status, headers, and body. Queue consumers may receive malformed
envelopes. Endpoint and HTTP client overrides are trusted application configuration.

- **Credential forwarding.** The default endpoint uses HTTPS. Endpoint validation
  permits cleartext only at numeric loopback IPs, where the package-owned transport
  bypasses proxies. A validated account SID supplies the only variable path segment
  after the configured base. Redirect locations are removed before the HTTP client
  handles them, and all 3xx responses fail. Custom HTTPS endpoints and custom HTTP
  transports receive the same credentials as Twilio and must be trusted.
- **Credential and personal data disclosure.** Secrets refuse JSON serialization.
  Credential, client, endpoint and configuration diagnostics omit sensitive values.
  Peer and transport text goes through fixed phrase allowlists. Transport errors
  preserve recognized cancellation causes without retaining raw errors.
  Notifications, fake records, and successful response bodies contain application
  data and require the same access controls as the original notification. Explicit
  credential accessors are intended for authentication integrations.
- **Resource exhaustion.** The built-in transport uses connection and request
  deadlines, bounded response headers, and disables idle connection reuse.
  Reads stop after 1 MiB plus one byte. Envelope JSON has a 1 MiB limit and a maximum
  nesting depth of 32. Retry-After accepts one header and caps its delay at 24 hours.
- **Unauthorized sends and duplicate delivery.** The caller authorizes the target,
  content, and optional URLs. The sender passes the URLs to Twilio for its service
  to use without fetching them locally. Each send performs one POST without an
  application retry. A timeout can occur after Twilio accepts it. Applications
  must decide whether to retry and protect against duplicate delivery.
