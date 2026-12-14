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

## Laravel adapter

- **Startup validation.** The adapter validates endpoint and timeout settings at
  registration. An enabled generated sender requires valid credentials in production.
  A non-production app can boot without credentials for testing, and its real
  sender reports the configuration error. Production rejects an injected test fake.
  Installing a replacement fake at runtime requires `APP_ENV=testing`. The fake is
  scoped to the application and receives message policy without credentials.
- **Routes and queued deliveries.** The adapter limits route JSON to 1 KiB and
  recipients to 128 characters and rejects control characters and line separators.
  Formatted routes redact the recipient. Route JSON carries the destination and
  sender preference because Laravel needs them to deliver the job. Laravel for Go
  encrypts the queued notification payload with the application's key.
- **Failure reporting.** The disabled channel bypasses delivery and failure events.
  Enabled deliveries dispatch failures before applying the ignored-code policy.
  Event formatting omits the destination and underlying error text. Trusted
  listeners can read the original recipient and error, so any custom sender and
  any listener that logs these fields must handle sensitive data appropriately.
  Direct service sends return the sender's error to the caller.
- **Diagnostics.** Adapter configuration and service formatting omits credentials,
  recipient overrides, and endpoint paths. Configuration JSON and text encode
  a redacted diagnostic.
