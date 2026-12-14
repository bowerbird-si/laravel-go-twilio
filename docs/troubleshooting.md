# Troubleshooting

Diagnose and resolve authentication, routing, form validation, HTTP delivery, and testing errors in `laravel-go-twilio`.

## `twilio: missing authentication configuration` (`ErrMissingConfig`)

**Symptom:** Application boot (in `APP_ENV=production`) or `Client` creation fails with `errors.Is(err, twilio.ErrMissingConfig)`.

**Cause:** Neither API Key Auth (`TWILIO_USERNAME`, `TWILIO_PASSWORD`, `TWILIO_ACCOUNT_SID`) nor Token Auth (`TWILIO_ACCOUNT_SID`, `TWILIO_AUTH_TOKEN`) is complete while `TWILIO_ENABLED` is true.

**Fix:** Set `TWILIO_ACCOUNT_SID` plus either `TWILIO_AUTH_TOKEN` or both `TWILIO_USERNAME` and `TWILIO_PASSWORD`.

## `twilio: invalid account SID` (`ErrInvalidAccountSID`)

**Symptom:** `ParseAccountSID` or application boot fails with `errors.Is(err, twilio.ErrInvalidAccountSID)`.

**Cause:** The Account SID does not match `AC` followed by 32 ASCII hexadecimal characters.

**Fix:** Check `TWILIO_ACCOUNT_SID` for extra whitespace, missing prefix, or truncated characters.

## `twilio: missing sender` (`ErrMissingFrom`)

**Symptom:** Sending an SMS, MMS, Content Template, or voice call fails with `errors.Is(err, twilio.ErrMissingFrom)`.

**Cause:** For SMS/MMS/Content Template, neither `From` (`TWILIO_FROM`, message `From`, or alphanumeric sender) nor `MessagingServiceSid` (`TWILIO_SMS_SERVICE_SID` or message `MessagingServiceSID`) is set. For voice calls, `From` is always required (`MessagingServiceSid` does not apply to calls).

**Fix:** Set `TWILIO_FROM` or call `.From(...)` (or set `TWILIO_SMS_SERVICE_SID` for messaging).

## `twilio: invalid receiver` (`ErrInvalidReceiver`)

**Symptom:** `notification.Send` dispatches `NotificationFailed` and returns `errors.Is(err, twilio.ErrInvalidReceiver)`.

**Cause:** The recipient did not return a non-empty phone number from `Notifiable.TwilioRoute()` or `PhoneNumber() string`, and no `notification.Routes` entry was supplied for `"twilio"`.

**Fix:** Implement `TwilioRoute() laraveltwilio.Route` returning `laraveltwilio.To(phone)` or pass `notification.Routes{laraveltwilio.ChannelName: laraveltwilio.To(phone)}`.

## `Twilio responded with an error` (`*HTTPError` / `ErrHTTPError`)

**Symptom:** Delivery fails with `*twilio.HTTPError` (`errors.Is(err, twilio.ErrHTTPError)`), or succeeds silently while firing `NotificationFailed`.

**Cause:** Twilio returned a 4xx or 5xx JSON error with numeric `.Code` (for example `21211` invalid `To`, `20003` authentication failure, `20429` rate limit). Default `IgnoredErrorCodes` (`21608, 21211, 21614, 21408`) fire `NotificationFailed` and suppress the error return. Unrecognized error descriptions are replaced with `WithheldDescription`.

**Fix:** Inspect `httpErr.StatusCode`, `httpErr.Code`, and `httpErr.RetryAfter` (when `httpErr.HasRetryAfter` is true). Adjust `TWILIO_IGNORED_ERROR_CODES` if you want those codes returned as errors instead of suppressed.

## `unexpected redirect rejected` (`*CommunicationError`)

**Symptom:** Delivery fails with `errors.Is(err, twilio.ErrCommunication)` and message `unexpected redirect rejected`.

**Cause:** The configured `TWILIO_BASE_URI` endpoint returned an HTTP `3xx` redirect. The client never follows redirects so Basic Auth credentials cannot be forwarded to another host.

**Fix:** Point `TWILIO_BASE_URI` at the canonical `https://api.twilio.com` (or your final HTTPS gateway URL).

## `testing fake can only be installed in APP_ENV=testing`

**Symptom:** `InstallFake()` returns an error or `Fake(client)` panics.

**Cause:** The application is not running in `APP_ENV=testing`, or a `*twiliotest.Fake` was configured on `Config.Sender` in `APP_ENV=production`.

**Fix:** Set `APP_ENV=testing` in test environment options.
