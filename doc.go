// Package twilio sends SMS, MMS, Content Template messages, and voice calls
// through the Twilio REST API. It ports laravel-notification-channels/twilio
// without a Laravel dependency.
//
// Use [NewConfig] and [NewClient] to construct a sender, then build a message
// with [Sms], [Mms], [ContentTemplate], or [Call]. Use [Envelope] to serialize
// message options for a queue and [Sender] to inject a sender in a test.
package twilio
