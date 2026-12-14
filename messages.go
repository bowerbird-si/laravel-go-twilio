package twilio

import (
	"encoding/json"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

const (
	// CallStatusCanceled is PHP TwilioCallMessage::STATUS_CANCELED.
	CallStatusCanceled = "canceled"
	// CallStatusCompleted is PHP TwilioCallMessage::STATUS_COMPLETED.
	CallStatusCompleted = "completed"
)

type smsData struct {
	Content              string   `json:"content,omitempty"`
	From                 string   `json:"from,omitempty"`
	StatusCallback       string   `json:"statusCallback,omitempty"`
	StatusCallbackMethod string   `json:"statusCallbackMethod,omitempty"`
	MessagingServiceSID  string   `json:"messagingServiceSID,omitempty"`
	Sender               string   `json:"sender,omitempty"`
	ApplicationSID       string   `json:"applicationSID,omitempty"`
	ForceDelivery        bool     `json:"forceDelivery,omitempty"`
	MaxPrice             float64  `json:"maxPrice,omitempty"`
	ProvideFeedback      bool     `json:"provideFeedback,omitempty"`
	ValidityPeriod       int      `json:"validityPeriod,omitempty"`
	Attempt              int      `json:"attempt,omitempty"`
	ContentRetention     string   `json:"contentRetention,omitempty"`
	AddressRetention     string   `json:"addressRetention,omitempty"`
	SmartEncoded         bool     `json:"smartEncoded,omitempty"`
	PersistentAction     []string `json:"persistentAction,omitempty"`
	ScheduleType         string   `json:"scheduleType,omitempty"`
	SendAt               string   `json:"sendAt,omitempty"`
	SendAsMms            bool     `json:"sendAsMms,omitempty"`
	RiskCheck            string   `json:"riskCheck,omitempty"`
}

// SmsMessage is an immutable PHP TwilioSmsMessage builder. For example,
// use [NewSmsMessage] and chain calls to set message options.
type SmsMessage struct {
	data smsData
}

// NewSmsMessage creates an SMS message, like PHP TwilioSmsMessage::create().
func NewSmsMessage(content string) SmsMessage {
	return SmsMessage{data: smsData{Content: content}}
}

// Sms creates a PHP TwilioSmsMessage, for example Sms("Delivery confirmed").
func Sms(content string) SmsMessage { return NewSmsMessage(content) }

// Content sets the body, like PHP TwilioMessage::content().
func (m SmsMessage) Content(value string) SmsMessage {
	m.data.Content = value
	return m
}

// From sets the sender address, like PHP TwilioMessage::from().
func (m SmsMessage) From(value string) SmsMessage {
	m.data.From = value
	return m
}

// StatusCallback sets the status callback URL, like PHP TwilioMessage::statusCallback().
func (m SmsMessage) StatusCallback(value string) SmsMessage {
	m.data.StatusCallback = value
	return m
}

// StatusCallbackMethod stores the callback method for message snapshots, like PHP TwilioMessage::statusCallbackMethod().
func (m SmsMessage) StatusCallbackMethod(value string) SmsMessage {
	m.data.StatusCallbackMethod = value
	return m
}

// MessagingServiceSID sets the messaging service SID, like PHP TwilioSmsMessage::messagingServiceSid().
func (m SmsMessage) MessagingServiceSID(value string) SmsMessage {
	m.data.MessagingServiceSID = value
	return m
}

// Sender sets the alphanumeric sender, like PHP TwilioSmsMessage::sender().
func (m SmsMessage) Sender(value string) SmsMessage {
	m.data.Sender = value
	return m
}

// ApplicationSID sets the status callback application SID, like PHP TwilioSmsMessage::applicationSid().
func (m SmsMessage) ApplicationSID(value string) SmsMessage {
	m.data.ApplicationSID = value
	return m
}

// ForceDelivery sets the force delivery option, like PHP TwilioSmsMessage::forceDelivery().
func (m SmsMessage) ForceDelivery(value bool) SmsMessage {
	m.data.ForceDelivery = value
	return m
}

// MaxPrice sets the maximum price in USD, like PHP TwilioSmsMessage::maxPrice().
func (m SmsMessage) MaxPrice(value float64) SmsMessage {
	m.data.MaxPrice = value
	return m
}

// ProvideFeedback sets whether delivery feedback is requested, like PHP TwilioSmsMessage::provideFeedback().
func (m SmsMessage) ProvideFeedback(value bool) SmsMessage {
	m.data.ProvideFeedback = value
	return m
}

// ValidityPeriod sets the validity period in seconds, like PHP TwilioSmsMessage::validityPeriod().
func (m SmsMessage) ValidityPeriod(value int) SmsMessage {
	m.data.ValidityPeriod = value
	return m
}

// Attempt sets the send attempt count, like PHP TwilioSmsMessage::attempt().
func (m SmsMessage) Attempt(value int) SmsMessage {
	m.data.Attempt = value
	return m
}

// ContentRetention sets the content retention policy, like PHP TwilioSmsMessage::contentRetention().
func (m SmsMessage) ContentRetention(value string) SmsMessage {
	m.data.ContentRetention = value
	return m
}

// AddressRetention sets the address retention policy, like PHP TwilioSmsMessage::addressRetention().
func (m SmsMessage) AddressRetention(value string) SmsMessage {
	m.data.AddressRetention = value
	return m
}

// SmartEncoded sets whether Twilio can replace similar Unicode characters, like PHP TwilioSmsMessage::smartEncoded().
func (m SmsMessage) SmartEncoded(value bool) SmsMessage {
	m.data.SmartEncoded = value
	return m
}

// PersistentAction sets the list of persistent actions for rich channels, like PHP TwilioSmsMessage::persistentAction().
func (m SmsMessage) PersistentAction(value ...string) SmsMessage {
	m.data.PersistentAction = slices.Clone(value)
	return m
}

// ScheduleType sets the scheduling mode, like PHP TwilioSmsMessage::scheduleType().
func (m SmsMessage) ScheduleType(value string) SmsMessage {
	m.data.ScheduleType = value
	return m
}

// SendAt sets the scheduled send time, like PHP TwilioSmsMessage::sendAt().
func (m SmsMessage) SendAt(value string) SmsMessage {
	m.data.SendAt = value
	return m
}

// SendAsMms sets whether to send as MMS, like PHP TwilioSmsMessage::sendAsMms().
func (m SmsMessage) SendAsMms(value bool) SmsMessage {
	m.data.SendAsMms = value
	return m
}

// RiskCheck sets the risk check option, like PHP TwilioSmsMessage::riskCheck().
func (m SmsMessage) RiskCheck(value string) SmsMessage {
	m.data.RiskCheck = value
	return m
}

type mmsData struct {
	smsData
	MediaURL string `json:"mediaUrl,omitempty"`
}

// MmsMessage is an immutable PHP TwilioMmsMessage builder. For example,
// use [NewMmsMessage] and chain calls to set message options.
type MmsMessage struct {
	data mmsData
}

// NewMmsMessage creates an MMS message, like PHP TwilioMmsMessage::create().
func NewMmsMessage(content string) MmsMessage {
	return MmsMessage{data: mmsData{smsData: smsData{Content: content}}}
}

// Content sets the body, like PHP TwilioMessage::content().
func (m MmsMessage) Content(value string) MmsMessage {
	m.data.Content = value
	return m
}

// From sets the sender address, like PHP TwilioMessage::from().
func (m MmsMessage) From(value string) MmsMessage {
	m.data.From = value
	return m
}

// StatusCallback sets the status callback URL, like PHP TwilioMessage::statusCallback().
func (m MmsMessage) StatusCallback(value string) MmsMessage {
	m.data.StatusCallback = value
	return m
}

// StatusCallbackMethod stores the callback method for message snapshots, like PHP TwilioMessage::statusCallbackMethod().
func (m MmsMessage) StatusCallbackMethod(value string) MmsMessage {
	m.data.StatusCallbackMethod = value
	return m
}

// MessagingServiceSID sets the messaging service SID, like PHP TwilioSmsMessage::messagingServiceSid().
func (m MmsMessage) MessagingServiceSID(value string) MmsMessage {
	m.data.MessagingServiceSID = value
	return m
}

// Sender sets the alphanumeric sender, like PHP TwilioSmsMessage::sender().
func (m MmsMessage) Sender(value string) MmsMessage {
	m.data.Sender = value
	return m
}

// ApplicationSID sets the status callback application SID, like PHP TwilioSmsMessage::applicationSid().
func (m MmsMessage) ApplicationSID(value string) MmsMessage {
	m.data.ApplicationSID = value
	return m
}

// ForceDelivery sets the force delivery option, like PHP TwilioSmsMessage::forceDelivery().
func (m MmsMessage) ForceDelivery(value bool) MmsMessage {
	m.data.ForceDelivery = value
	return m
}

// MaxPrice sets the maximum price in USD, like PHP TwilioSmsMessage::maxPrice().
func (m MmsMessage) MaxPrice(value float64) MmsMessage {
	m.data.MaxPrice = value
	return m
}

// ProvideFeedback sets whether delivery feedback is requested, like PHP TwilioSmsMessage::provideFeedback().
func (m MmsMessage) ProvideFeedback(value bool) MmsMessage {
	m.data.ProvideFeedback = value
	return m
}

// ValidityPeriod sets the validity period in seconds, like PHP TwilioSmsMessage::validityPeriod().
func (m MmsMessage) ValidityPeriod(value int) MmsMessage {
	m.data.ValidityPeriod = value
	return m
}

// Attempt sets the send attempt count, like PHP TwilioSmsMessage::attempt().
func (m MmsMessage) Attempt(value int) MmsMessage {
	m.data.Attempt = value
	return m
}

// ContentRetention sets the content retention policy, like PHP TwilioSmsMessage::contentRetention().
func (m MmsMessage) ContentRetention(value string) MmsMessage {
	m.data.ContentRetention = value
	return m
}

// AddressRetention sets the address retention policy, like PHP TwilioSmsMessage::addressRetention().
func (m MmsMessage) AddressRetention(value string) MmsMessage {
	m.data.AddressRetention = value
	return m
}

// SmartEncoded sets whether Twilio can replace similar Unicode characters, like PHP TwilioSmsMessage::smartEncoded().
func (m MmsMessage) SmartEncoded(value bool) MmsMessage {
	m.data.SmartEncoded = value
	return m
}

// PersistentAction sets the list of persistent actions for rich channels, like PHP TwilioSmsMessage::persistentAction().
func (m MmsMessage) PersistentAction(value ...string) MmsMessage {
	m.data.PersistentAction = slices.Clone(value)
	return m
}

// ScheduleType sets the scheduling mode, like PHP TwilioSmsMessage::scheduleType().
func (m MmsMessage) ScheduleType(value string) MmsMessage {
	m.data.ScheduleType = value
	return m
}

// SendAt sets the scheduled send time, like PHP TwilioSmsMessage::sendAt().
func (m MmsMessage) SendAt(value string) MmsMessage {
	m.data.SendAt = value
	return m
}

// SendAsMms sets whether to send as MMS, like PHP TwilioSmsMessage::sendAsMms().
func (m MmsMessage) SendAsMms(value bool) MmsMessage {
	m.data.SendAsMms = value
	return m
}

// RiskCheck sets the risk check option, like PHP TwilioSmsMessage::riskCheck().
func (m MmsMessage) RiskCheck(value string) MmsMessage {
	m.data.RiskCheck = value
	return m
}

// MediaURL sets the media URL, like PHP TwilioMmsMessage::mediaUrl().
func (m MmsMessage) MediaURL(value string) MmsMessage {
	m.data.MediaURL = value
	return m
}

type templateData struct {
	smsData
	ContentSID       string `json:"contentSid,omitempty"`
	ContentVariables string `json:"contentVariables,omitempty"`
	invalidVariables bool
}

// ContentTemplateMessage is an immutable PHP TwilioContentTemplateMessage builder. For example,
// use [NewContentTemplateMessage] and chain calls to set message options.
type ContentTemplateMessage struct {
	data templateData
}

// NewContentTemplateMessage creates a content template message, like PHP TwilioContentTemplateMessage::create().
func NewContentTemplateMessage() ContentTemplateMessage {
	return ContentTemplateMessage{}
}

// Content sets the body, like PHP TwilioMessage::content().
func (m ContentTemplateMessage) Content(value string) ContentTemplateMessage {
	m.data.Content = value
	return m
}

// From sets the sender address, like PHP TwilioMessage::from().
func (m ContentTemplateMessage) From(value string) ContentTemplateMessage {
	m.data.From = value
	return m
}

// StatusCallback sets the status callback URL, like PHP TwilioMessage::statusCallback().
func (m ContentTemplateMessage) StatusCallback(value string) ContentTemplateMessage {
	m.data.StatusCallback = value
	return m
}

// StatusCallbackMethod stores the callback method for message snapshots, like PHP TwilioMessage::statusCallbackMethod().
func (m ContentTemplateMessage) StatusCallbackMethod(value string) ContentTemplateMessage {
	m.data.StatusCallbackMethod = value
	return m
}

// MessagingServiceSID sets the messaging service SID, like PHP TwilioSmsMessage::messagingServiceSid().
func (m ContentTemplateMessage) MessagingServiceSID(value string) ContentTemplateMessage {
	m.data.MessagingServiceSID = value
	return m
}

// Sender sets the alphanumeric sender, like PHP TwilioSmsMessage::sender().
func (m ContentTemplateMessage) Sender(value string) ContentTemplateMessage {
	m.data.Sender = value
	return m
}

// ApplicationSID sets the status callback application SID, like PHP TwilioSmsMessage::applicationSid().
func (m ContentTemplateMessage) ApplicationSID(value string) ContentTemplateMessage {
	m.data.ApplicationSID = value
	return m
}

// ForceDelivery sets the force delivery option, like PHP TwilioSmsMessage::forceDelivery().
func (m ContentTemplateMessage) ForceDelivery(value bool) ContentTemplateMessage {
	m.data.ForceDelivery = value
	return m
}

// MaxPrice sets the maximum price in USD, like PHP TwilioSmsMessage::maxPrice().
func (m ContentTemplateMessage) MaxPrice(value float64) ContentTemplateMessage {
	m.data.MaxPrice = value
	return m
}

// ProvideFeedback sets whether delivery feedback is requested, like PHP TwilioSmsMessage::provideFeedback().
func (m ContentTemplateMessage) ProvideFeedback(value bool) ContentTemplateMessage {
	m.data.ProvideFeedback = value
	return m
}

// ValidityPeriod sets the validity period in seconds, like PHP TwilioSmsMessage::validityPeriod().
func (m ContentTemplateMessage) ValidityPeriod(value int) ContentTemplateMessage {
	m.data.ValidityPeriod = value
	return m
}

// Attempt sets the send attempt count, like PHP TwilioSmsMessage::attempt().
func (m ContentTemplateMessage) Attempt(value int) ContentTemplateMessage {
	m.data.Attempt = value
	return m
}

// ContentRetention sets the content retention policy, like PHP TwilioSmsMessage::contentRetention().
func (m ContentTemplateMessage) ContentRetention(value string) ContentTemplateMessage {
	m.data.ContentRetention = value
	return m
}

// AddressRetention sets the address retention policy, like PHP TwilioSmsMessage::addressRetention().
func (m ContentTemplateMessage) AddressRetention(value string) ContentTemplateMessage {
	m.data.AddressRetention = value
	return m
}

// SmartEncoded sets whether Twilio can replace similar Unicode characters, like PHP TwilioSmsMessage::smartEncoded().
func (m ContentTemplateMessage) SmartEncoded(value bool) ContentTemplateMessage {
	m.data.SmartEncoded = value
	return m
}

// PersistentAction sets the list of persistent actions for rich channels, like PHP TwilioSmsMessage::persistentAction().
func (m ContentTemplateMessage) PersistentAction(value ...string) ContentTemplateMessage {
	m.data.PersistentAction = slices.Clone(value)
	return m
}

// ScheduleType sets the scheduling mode, like PHP TwilioSmsMessage::scheduleType().
func (m ContentTemplateMessage) ScheduleType(value string) ContentTemplateMessage {
	m.data.ScheduleType = value
	return m
}

// SendAt sets the scheduled send time, like PHP TwilioSmsMessage::sendAt().
func (m ContentTemplateMessage) SendAt(value string) ContentTemplateMessage {
	m.data.SendAt = value
	return m
}

// SendAsMms sets whether to send as MMS, like PHP TwilioSmsMessage::sendAsMms().
func (m ContentTemplateMessage) SendAsMms(value bool) ContentTemplateMessage {
	m.data.SendAsMms = value
	return m
}

// RiskCheck sets the risk check option, like PHP TwilioSmsMessage::riskCheck().
func (m ContentTemplateMessage) RiskCheck(value string) ContentTemplateMessage {
	m.data.RiskCheck = value
	return m
}

// ContentSID sets the content template SID, like PHP TwilioContentTemplateMessage::contentSid().
func (m ContentTemplateMessage) ContentSID(value string) ContentTemplateMessage {
	m.data.ContentSID = value
	return m
}

// Mms creates a PHP TwilioMmsMessage with the given body.
func Mms(content string) MmsMessage { return NewMmsMessage(content) }

// ContentTemplate creates a PHP TwilioContentTemplateMessage with a template SID.
func ContentTemplate(contentSID string) ContentTemplateMessage {
	return NewContentTemplateMessage().ContentSID(contentSID)
}

// ContentVariables sets template substitutions, like PHP
// TwilioContentTemplateMessage::contentVariables(). For example, pass
// map[string]any{"1": "Jane Van Placeholder"}. Values must be JSON encodable.
func (m ContentTemplateMessage) ContentVariables(values map[string]any) ContentTemplateMessage {
	data, err := json.Marshal(values)
	if err != nil {
		m.data.ContentVariables = ""
		m.data.invalidVariables = true
		return m
	}
	return m.ContentVariablesJSON(string(data))
}

// ContentVariablesJSON sets the encoded PHP contentVariables value. For example,
// pass a JSON object such as `{"1":"Jane Van Placeholder"}`.
func (m ContentTemplateMessage) ContentVariablesJSON(value string) ContentTemplateMessage {
	m.data.ContentVariables = value
	m.data.invalidVariables = false
	return m
}

type callData struct {
	Content              string `json:"url,omitempty"`
	From                 string `json:"from,omitempty"`
	StatusCallback       string `json:"statusCallback,omitempty"`
	StatusCallbackMethod string `json:"statusCallbackMethod,omitempty"`
	Method               string `json:"method,omitempty"`
	Status               string `json:"status,omitempty"`
	FallbackURL          string `json:"fallbackUrl,omitempty"`
	FallbackMethod       string `json:"fallbackMethod,omitempty"`
}

// CallMessage is an immutable PHP TwilioCallMessage builder. For example,
// use [NewCallMessage] and chain calls to set message options.
type CallMessage struct {
	data callData
}

// NewCallMessage creates a voice call, like PHP TwilioCallMessage::create().
func NewCallMessage(url string) CallMessage {
	return CallMessage{data: callData{Content: url}}
}

// Call creates a PHP TwilioCallMessage with the given TwiML URL.
func Call(url string) CallMessage { return NewCallMessage(url) }

// URL sets the TwiML URL, like PHP TwilioCallMessage::url().
func (m CallMessage) URL(url string) CallMessage { return m.Content(url) }

// GetFrom returns the sender address, like PHP TwilioCallMessage::getFrom().
func (m CallMessage) GetFrom() string { return m.data.From }

// Content sets the TwiML URL, like PHP TwilioMessage::content().
func (m CallMessage) Content(value string) CallMessage {
	m.data.Content = value
	return m
}

// From sets the sender address, like PHP TwilioMessage::from().
func (m CallMessage) From(value string) CallMessage {
	m.data.From = value
	return m
}

// StatusCallback sets the status callback URL, like PHP TwilioMessage::statusCallback().
func (m CallMessage) StatusCallback(value string) CallMessage {
	m.data.StatusCallback = value
	return m
}

// StatusCallbackMethod sets the callback HTTP method, like PHP TwilioMessage::statusCallbackMethod().
func (m CallMessage) StatusCallbackMethod(value string) CallMessage {
	m.data.StatusCallbackMethod = value
	return m
}

// Method sets the HTTP method for the TwiML URL, like PHP TwilioCallMessage::method().
func (m CallMessage) Method(value string) CallMessage {
	m.data.Method = value
	return m
}

// Status stores the call status for message snapshots, like PHP TwilioCallMessage::status().
func (m CallMessage) Status(value string) CallMessage {
	m.data.Status = value
	return m
}

// FallbackURL sets the fallback TwiML URL, like PHP TwilioCallMessage::fallbackUrl().
func (m CallMessage) FallbackURL(value string) CallMessage {
	m.data.FallbackURL = value
	return m
}

// FallbackMethod sets the fallback HTTP method, like PHP TwilioCallMessage::fallbackMethod().
func (m CallMessage) FallbackMethod(value string) CallMessage {
	m.data.FallbackMethod = value
	return m
}

// GetFrom returns the explicit or alphanumeric sender, like PHP TwilioSmsMessage::getFrom().
func (m SmsMessage) GetFrom() string { return m.data.getFrom() }

// GetMessagingServiceSID returns the message's service SID, like PHP TwilioSmsMessage::getMessagingServiceSid().
func (m SmsMessage) GetMessagingServiceSID() string { return m.data.MessagingServiceSID }

// GetFrom returns the explicit or alphanumeric sender, like PHP TwilioSmsMessage::getFrom().
func (m MmsMessage) GetFrom() string { return m.data.getFrom() }

// GetMessagingServiceSID returns the message's service SID, like PHP TwilioSmsMessage::getMessagingServiceSid().
func (m MmsMessage) GetMessagingServiceSID() string { return m.data.MessagingServiceSID }

// GetFrom returns the explicit or alphanumeric sender, like PHP TwilioSmsMessage::getFrom().
func (m ContentTemplateMessage) GetFrom() string { return m.data.getFrom() }

// GetMessagingServiceSID returns the message's service SID, like PHP TwilioSmsMessage::getMessagingServiceSid().
func (m ContentTemplateMessage) GetMessagingServiceSID() string { return m.data.MessagingServiceSID }

func (m smsData) getFrom() string {
	if phpString(m.From) {
		return m.From
	}
	return m.Sender
}

// ToFormValues encodes SMS parameters as the PHP SDK's Messages create request.
func (m SmsMessage) ToFormValues(to string, cfg Config, useAlphanumericSender bool) (url.Values, error) {
	return m.data.toFormValues(to, cfg, useAlphanumericSender)
}

// ToFormValues encodes MMS parameters as the PHP SDK's Messages create request.
func (m MmsMessage) ToFormValues(to string, cfg Config, useAlphanumericSender bool) (url.Values, error) {
	vals, err := m.data.toFormValues(to, cfg, useAlphanumericSender)
	if err != nil {
		return nil, err
	}
	setOptional(vals, "MediaUrl", m.data.MediaURL)
	return vals, nil
}

// ToFormValues encodes template parameters as the PHP SDK's Messages create request.
func (m ContentTemplateMessage) ToFormValues(to string, cfg Config, useAlphanumericSender bool) (url.Values, error) {
	if !m.data.validVariables() {
		return nil, &ValidationError{sentinel: ErrInvalidMessage}
	}
	vals, err := m.data.toFormValues(to, cfg, useAlphanumericSender)
	if err != nil {
		return nil, err
	}
	setOptional(vals, "ContentSid", m.data.ContentSID)
	setOptional(vals, "ContentVariables", m.data.ContentVariables)
	return vals, nil
}

func (m templateData) validVariables() bool {
	if m.invalidVariables {
		return false
	}
	if !phpString(m.ContentVariables) {
		return true
	}
	return boundedJSON(m.ContentVariables) && json.Valid([]byte(m.ContentVariables))
}

func (m smsData) toFormValues(to string, cfg Config, useAlphanumericSender bool) (url.Values, error) {
	if phpString(cfg.DebugTo) {
		to = cfg.DebugTo
	}
	if strings.TrimSpace(to) == "" {
		return nil, &ValidationError{sentinel: ErrInvalidReceiver}
	}
	from := firstPHPString(m.getFrom(), cfg.From)
	if useAlphanumericSender && phpString(cfg.AlphanumericSender) {
		from = cfg.AlphanumericSender
	}
	service := firstPHPString(m.MessagingServiceSID, cfg.SMSServiceSID)
	if !phpString(from) && !phpString(service) {
		return nil, &ValidationError{sentinel: ErrMissingFrom}
	}
	if math.IsNaN(m.MaxPrice) || math.IsInf(m.MaxPrice, 0) {
		return nil, &ValidationError{sentinel: ErrInvalidMessage}
	}
	vals := url.Values{"To": {to}, "Body": {phpTrim(m.Content)}}
	setOptional(vals, "From", from)
	setOptional(vals, "MessagingServiceSid", service)
	setOptional(vals, "StatusCallback", m.StatusCallback)
	// The PHP SDK accepts statusCallbackMethod as an option on the message
	// builder but omits it from the Messages create form.
	setOptional(vals, "ApplicationSid", m.ApplicationSID)
	setOptional(vals, "ContentRetention", m.ContentRetention)
	setOptional(vals, "AddressRetention", m.AddressRetention)
	setOptional(vals, "ScheduleType", m.ScheduleType)
	setOptional(vals, "SendAt", m.SendAt)
	setOptional(vals, "RiskCheck", m.RiskCheck)
	if m.MaxPrice != 0 {
		vals.Set("MaxPrice", strconv.FormatFloat(m.MaxPrice, 'f', -1, 64))
	}
	if m.ValidityPeriod != 0 {
		vals.Set("ValidityPeriod", strconv.Itoa(m.ValidityPeriod))
	}
	if m.Attempt != 0 {
		vals.Set("Attempt", strconv.Itoa(m.Attempt))
	}
	for _, action := range m.PersistentAction {
		vals.Add("PersistentAction", action)
	}
	setTrue(vals, "ShortenUrls", cfg.ShortenURLs)
	setTrue(vals, "ForceDelivery", m.ForceDelivery)
	setTrue(vals, "ProvideFeedback", m.ProvideFeedback)
	setTrue(vals, "SmartEncoded", m.SmartEncoded)
	setTrue(vals, "SendAsMms", m.SendAsMms)
	return vals, nil
}

// ToFormValues encodes voice parameters as the PHP SDK's Calls create request.
func (m CallMessage) ToFormValues(to string, cfg Config) (url.Values, error) {
	if cfg.HasDebugTo || cfg.DebugTo != "" {
		to = cfg.DebugTo
	} else if strings.TrimSpace(to) == "" {
		return nil, &ValidationError{sentinel: ErrInvalidReceiver}
	}
	from := firstPHPString(m.data.From, cfg.From)
	if !phpString(from) {
		return nil, &ValidationError{sentinel: ErrMissingFrom}
	}
	vals := url.Values{"To": {to}, "From": {from}, "Url": {phpTrim(m.data.Content)}}
	setOptional(vals, "StatusCallback", m.data.StatusCallback)
	setOptional(vals, "StatusCallbackMethod", m.data.StatusCallbackMethod)
	setOptional(vals, "Method", m.data.Method)
	// The PHP SDK omits Status from the Calls create form.
	setOptional(vals, "FallbackUrl", m.data.FallbackURL)
	setOptional(vals, "FallbackMethod", m.data.FallbackMethod)
	return vals, nil
}

func phpTrim(value string) string { return strings.Trim(value, " \n\r\t\v\x00") }

func phpString(value string) bool { return value != "" && value != "0" }

func firstPHPString(value, fallback string) string {
	if phpString(value) {
		return value
	}
	return fallback
}

func setOptional(vals url.Values, key, value string) {
	if phpString(value) {
		vals.Set(key, value)
	}
}

func setTrue(vals url.Values, key string, enabled bool) {
	if enabled {
		vals.Set(key, "true")
	}
}
