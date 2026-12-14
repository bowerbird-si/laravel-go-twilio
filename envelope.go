package twilio

import (
	"bytes"
	"encoding/json"
	"net/url"
)

// MaxEnvelopeJSONBytes is the largest supported JSON notification envelope.
const MaxEnvelopeJSONBytes = 1 << 20

const maxEnvelopeDepth = 32

// MessageKind identifies the PHP TwilioMessage subtype in an [Envelope].
type MessageKind string

const (
	// KindSMS identifies a PHP TwilioSmsMessage.
	KindSMS MessageKind = "sms"
	// KindMMS identifies a PHP TwilioMmsMessage.
	KindMMS MessageKind = "mms"
	// KindContentTemplate identifies a PHP TwilioContentTemplateMessage.
	KindContentTemplate MessageKind = "content_template"
	// KindCall identifies a PHP TwilioCallMessage.
	KindCall MessageKind = "call"
)

// Envelope is an immutable value holding a PHP TwilioMessage equivalent.
// For example, call [TextEnvelope] to wrap a plain-text SMS.
type Envelope struct {
	kind    MessageKind
	message any
}

// EnvelopeFromSms wraps a PHP TwilioSmsMessage equivalent for dispatch.
func EnvelopeFromSms(m SmsMessage) Envelope { return Envelope{KindSMS, m} }

// EnvelopeFromMms wraps a PHP TwilioMmsMessage equivalent for dispatch.
func EnvelopeFromMms(m MmsMessage) Envelope { return Envelope{KindMMS, m} }

// EnvelopeFromContentTemplate wraps a PHP TwilioContentTemplateMessage equivalent.
func EnvelopeFromContentTemplate(m ContentTemplateMessage) Envelope {
	return Envelope{KindContentTemplate, m}
}

// EnvelopeFromCall wraps a PHP TwilioCallMessage equivalent for dispatch.
func EnvelopeFromCall(m CallMessage) Envelope { return Envelope{KindCall, m} }

// TextEnvelope creates an SMS from text, like PHP TwilioChannel::send().
func TextEnvelope(content string) Envelope { return EnvelopeFromSms(Sms(content)) }

// IsZero reports whether the envelope contains no message.
func (e Envelope) IsZero() bool { return e.kind == "" }

// Kind returns the PHP message subtype carried by the envelope.
func (e Envelope) Kind() MessageKind { return e.kind }

// ToFormValues builds the wire form for the envelope's PHP message subtype.
func (e Envelope) ToFormValues(to string, cfg Config, useAlphanumericSender bool) (url.Values, error) {
	switch m := e.message.(type) {
	case SmsMessage:
		return m.ToFormValues(to, cfg, useAlphanumericSender)
	case MmsMessage:
		return m.ToFormValues(to, cfg, useAlphanumericSender)
	case ContentTemplateMessage:
		return m.ToFormValues(to, cfg, useAlphanumericSender)
	case CallMessage:
		return m.ToFormValues(to, cfg)
	default:
		return nil, &ValidationError{sentinel: ErrInvalidMessage}
	}
}

type envelopeJSON[M any] struct {
	Kind    MessageKind `json:"kind"`
	Message M           `json:"message"`
}

// MarshalJSON encodes an envelope for a queue. Only message options and kind
// are included. A zero envelope encodes as null.
func (e Envelope) MarshalJSON() ([]byte, error) {
	var message any
	switch m := e.message.(type) {
	case SmsMessage:
		message = m.data
	case MmsMessage:
		message = m.data
	case ContentTemplateMessage:
		if !m.data.validVariables() {
			return nil, &ValidationError{sentinel: ErrInvalidMessage}
		}
		message = m.data
	case CallMessage:
		message = m.data
	default:
		return []byte("null"), nil
	}
	data, err := json.Marshal(envelopeJSON[any]{Kind: e.kind, Message: message})
	if err != nil || len(data) > MaxEnvelopeJSONBytes {
		return nil, &ValidationError{sentinel: ErrInvalidMessage}
	}
	return data, nil
}

// UnmarshalJSON decodes a bounded queue envelope with at most 32 nesting levels.
// Invalid input leaves the receiver unchanged.
func (e *Envelope) UnmarshalJSON(data []byte) error {
	if len(data) > MaxEnvelopeJSONBytes || !boundedJSON(string(data)) {
		return &ValidationError{sentinel: ErrInvalidMessage}
	}
	if bytes.Equal(bytes.Trim(data, " \t\r\n"), []byte("null")) {
		*e = Envelope{}
		return nil
	}

	var encoded envelopeJSON[json.RawMessage]
	if !decodeEnvelopeJSON(data, &encoded) || len(encoded.Message) == 0 || encoded.Message[0] != '{' {
		return &ValidationError{sentinel: ErrInvalidMessage}
	}

	switch encoded.Kind {
	case KindSMS:
		var message smsData
		if decodeEnvelopeJSON(encoded.Message, &message) {
			*e = EnvelopeFromSms(SmsMessage{data: message})
			return nil
		}
	case KindMMS:
		var message mmsData
		if decodeEnvelopeJSON(encoded.Message, &message) {
			*e = EnvelopeFromMms(MmsMessage{data: message})
			return nil
		}
	case KindContentTemplate:
		var message templateData
		if decodeEnvelopeJSON(encoded.Message, &message) && message.validVariables() {
			*e = EnvelopeFromContentTemplate(ContentTemplateMessage{data: message})
			return nil
		}
	case KindCall:
		var message callData
		if decodeEnvelopeJSON(encoded.Message, &message) {
			*e = EnvelopeFromCall(CallMessage{data: message})
			return nil
		}
	}
	return &ValidationError{sentinel: ErrInvalidMessage}
}

func decodeEnvelopeJSON(data []byte, target any) bool {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	decoder.DisallowUnknownFields()
	return json.Valid(data) && decoder.Decode(target) == nil
}

// boundedJSON checks size and nesting before passing input to the JSON decoder.
// The decoder checks syntax, including matching delimiters.
func boundedJSON(data string) bool {
	if len(data) > MaxEnvelopeJSONBytes {
		return false
	}
	depth := 0
	inString := false
	for i := 0; i < len(data); i++ {
		c := data[i]
		if inString {
			switch c {
			case '\\':
				i++
			case '"':
				inString = false
			}
			continue
		}
		switch c {
		case '"':
			inString = true
		case '{', '[':
			depth++
			if depth > maxEnvelopeDepth {
				return false
			}
		case '}', ']':
			depth--
			if depth < 0 {
				return false
			}
		}
	}
	return depth == 0 && !inString
}
