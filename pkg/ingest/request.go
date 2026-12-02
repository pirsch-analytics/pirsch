package ingest

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/pirsch-analytics/pirsch/v7/pkg/ingest/util"
	"github.com/pirsch-analytics/pirsch/v7/pkg/model"
)

var (
	logHeader = []string{
		"accept",
		"accept-language",
		"accept-encoding",
		"cache-control",
		"connection",
		"dnt",
		"sec-fetch-dest",
		"sec-fetch-mode",
		"sec-fetch-site",
		"sec-fetch-user",
		"sec-ch-ua",
		"sec-ch-ua-mobile",
		"sec-ch-ua-platform",
		"upgrade-insecure-requests",
		"x-requested-with",
		"content-type",
	}

	ignoreQuery = []string{
		"token",
		"access_token",
		"auth_token",
		"api_key",
		"apikey",
		"key",
		"secret",
		"client_secret",
		"password",
		"passwd",
		"pwd",
		"session_id",
		"sid",
		"jwt",
		"bearer",
		"refresh_token",
		"id_token",
		"code",
		"state",
		"nonce",
		"verifier",
		"code_verifier",
		"assertion",
		"samlresponse",
		"ticket",
		"reset_token",
		"reset_password",
		"reset_password_token",
		"confirmation_token",
		"confirm_token",
		"verification_token",
		"verify_token",
		"activation_token",
		"invite_token",
		"invitation_token",
		"magic_link",
		"magic_token",
		"otp",
		"totp",
		"card_number",
		"cc_number",
		"cvv",
		"cvc",
		"expiry",
		"exp_date",
		"iban",
		"bic",
		"router_number",
		"account_number",
		"payment_token",
		"email",
		"mail",
		"phone",
		"telephone",
		"tel",
		"mobile",
		"ssn",
		"dob",
		"birthdate",
		"birthday",
		"address",
		"zip",
		"postal_code",
		"first_name",
		"last_name",
		"full_name",
		"national_id",
		"passport",
		"ip_address",
		"debug",
		"trace",
		"admin",
		"sudo",
		"internal_token",
		"webhook_secret",
		"signing_key",
		"private_key",
	}
)

// Request is the data for a visitor request (page view or event).
type Request struct {
	// SiteID is the site ID.
	SiteID uint64

	// Salt is the current salt for the site used to generate the visitor ID (fingerprint).
	// The caller is responsible for rotating it. Visitors cannot be recognized anymore after the salt has been rotated twice.
	Salt string

	// PreviousSalt is the salt for the site that was used before the last rotation.
	// It's used to continue sessions that have been started before the salt has been rotated.
	// It can be left empty.
	PreviousSalt string

	// VisitorID is the visitor ID for the request.
	VisitorID uint64

	// SessionID is the session ID for the request.
	SessionID uint32

	// Request is the http.Request for the visitor.
	// This field is mandatory.
	Request *http.Request

	// Time overrides the time the page view should be recorded for at UTC.
	// By default, it will be set to the time the request is started to being processed by the Pipe.
	Time time.Time

	// Start is the time a visitor has first been seen for the session.
	Start time.Time

	// Hostname overrides the hostname and is used to check the Referrer.
	// If the referrer is the same as the hostname, it will be ignored.
	Hostname string

	// Path overrides the path.
	// If not set, it will be extracted from the Request.
	Path string

	// Query overrides the query parameters.
	// If not set, it will be extracted from the Request.
	Query string

	// PageViews is the number of page views for the session.
	PageViews uint16

	// IsBounce sets the session as bounced.
	IsBounce bool

	// Title sets the page title.
	Title string

	// Referrer overrides the referrer header.
	// If it is the same as the Hostname, it will be ignored.
	Referrer string

	// ScreenWidth is the screen width that will be translated to a screen class.
	ScreenWidth uint16

	// ScreenHeight is the screen height that will be translated to a screen class.
	ScreenHeight uint16

	// Tags are optional fields used to break down page views into segments.
	Tags map[string]string

	// EventName is optional.
	// If set, the Request will be stored as an event.
	EventName string

	// EventMetaData are optional event metadata fields.
	EventMetaData map[string]any

	// EventNonInteractive is an optional field marking the event as non-interactive.
	// A non-interactive event will keep the session marked as bounced.
	EventNonInteractive bool

	// DisableBotFilter disables all bot filters if set to true.
	DisableBotFilter bool

	// DisableStorage disables the storage of anything related to this request, such as session data, page views and events.
	// This can be used with the Pipe.Process method to check whether a request will be accepted.
	DisableStorage bool

	// MaxPageViews sets the maximum number of page views per session for this request
	// If the limit is reached, the request will be canceled.
	MaxPageViews uint16

	// Language is the language for the request.
	// This should be set by a PipeStep.
	Language string

	// CountryCode is the country ISO code for the request.
	// This should be set by a PipeStep.
	CountryCode string

	// Region is the region for the request.
	// This should be set by a PipeStep.
	Region string

	// City is the city for the request.
	// This should be set by a PipeStep.
	City string

	// ReferrerName is the referrer name (group) for the request.
	// This should be set by a PipeStep.
	ReferrerName string

	// ReferrerIcon is the referrer icon URL for the request.
	// This should be set by a PipeStep.
	ReferrerIcon string

	// OS is the OS for the request.
	// This should be set by a PipeStep.
	OS string

	// OSVersion is the OS version for the request.
	// This should be set by a PipeStep.
	OSVersion string

	// Browser is the browser for the request.
	// This should be set by a PipeStep.
	Browser string

	// BrowserVersion is the browser version for the request.
	// This should be set by a PipeStep.
	BrowserVersion string

	// BrowserRevision is the browser revision for the request.
	// This should be set by a PipeStep.
	BrowserRevision string

	// Platform is the platform for thist request.
	// This should be set by a PipeStep.
	Platform int8

	// ScreenClass is the screen class for the request.
	// This should be set by a PipeStep.
	ScreenClass string

	// IP is the IP for the request.
	// This should be set by a PipeStep.
	IP string

	// UserAgent is the User-Agent for the request.
	// This should be set by a PipeStep.
	UserAgent string

	// Headers is the list of headers for the request.
	// This will be extracted from the Request. Sensitive fields (like the cookie header) are ignored.
	Headers map[string]string

	// UTMSource is the UTM source for the request.
	// This should be set by a PipeStep.
	UTMSource string

	// UTMMedium is the UTM medium for the request.
	// This should be set by a PipeStep.
	UTMMedium string

	// UTMCampaign is the UTM campaign for the request.
	// This should be set by a PipeStep.
	UTMCampaign string

	// UTMContent is the UTM content for the request.
	// This should be set by a PipeStep.
	UTMContent string

	// UTMTerm is the UTM term for the request.
	// This should be set by a PipeStep.
	UTMTerm string

	// ClickID is the gclid (Google) or msclkid (Microsoft) click ID.
	ClickID string

	// Channel is the channel for the request.
	// This should be set by a PipeStep.
	Channel string

	// IsBot marks the request as a bot.
	// This should be set by a PipeStep.
	IsBot bool

	// BotReason is the reason why a request has been blocked for a bot.
	// This should be set by a PipeStep.
	BotReason string

	// DurationSeconds is the session duration or time on page.
	// This should be set by a PipeStep.
	DurationSeconds uint32

	// UpdateSession only updates the session if this is set to true and does not persist a page view/event.
	UpdateSession bool

	// Session is the latest session state.
	// This should be set by a PipeStep.
	Session *model.Session

	// CancelSession is the previous session state.
	// This should be set by a PipeStep.
	CancelSession *model.Session

	// LogRequest overwrites PipeOptions.LogRequest.
	LogRequest Optional[bool]

	// LogIP overwrites PipeOptions.LogIP.
	LogIP Optional[bool]

	cancelled bool
}

func (request *Request) validate() {
	if request.Request == nil {
		return
	}

	if request.Time.IsZero() {
		request.Time = time.Now().UTC()
	}

	if request.Hostname == "" {
		request.Hostname = request.Request.URL.Hostname()
	}

	if request.UserAgent == "" {
		request.UserAgent = strings.TrimSpace(request.Request.UserAgent())
	}

	request.Title = util.Shorten(request.Title, 512)
	request.Path = util.Shorten(request.Path, 2000)
	request.EventName = strings.TrimSpace(request.EventName)

	// change the path and re-assemble the URL if override is set
	if request.Path != "" {
		request.Request.URL.Path = request.Path
	} else {
		request.Path = request.Request.URL.Path
	}

	if request.Path == "" {
		request.Path = "/"
	}

	// extract the URL query if empty
	if request.Query == "" {
		kv := make([]string, 0)

		for k, v := range request.Request.URL.Query() {
			if len(v) > 0 {
				value := v[0]

				if slices.Contains(ignoreQuery, strings.ToLower(k)) {
					value = "(redacted)"
				}

				kv = append(kv, fmt.Sprintf("%s=%s", k, value))
			}
		}

		request.Query = strings.Join(kv, "&")
	}

	// extract headers
	request.Headers = make(map[string]string)

	for k, v := range request.Request.Header {
		if len(v) > 0 && slices.Contains(logHeader, strings.ToLower(k)) {
			request.Headers[k] = v[0]
		}
	}
}

func (request *Request) setRawFields() {
	if request.Request == nil {
		return
	}

	if request.Referrer == "" {
		request.Referrer = util.Shorten(strings.TrimSpace(request.Request.Header.Get("Referer")), 200)
	}

	query := request.Request.URL.Query()
	setIfEmpty := func(field *string, param string) {
		if *field == "" {
			*field = strings.TrimSpace(query.Get(param))
		}
	}
	setIfEmpty(&request.UTMSource, "utm_source")
	setIfEmpty(&request.UTMMedium, "utm_medium")
	setIfEmpty(&request.UTMCampaign, "utm_campaign")
	setIfEmpty(&request.UTMContent, "utm_content")
	setIfEmpty(&request.UTMTerm, "utm_term")
}
