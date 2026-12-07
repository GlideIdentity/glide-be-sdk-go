package magicalauth

import (
	"encoding/json"
	"slices"
)

// UseCase represents the authentication use case.
type UseCase string

const (
	// UseCaseGetPhoneNumber retrieves the device's phone number.
	UseCaseGetPhoneNumber UseCase = "GetPhoneNumber"

	// UseCaseVerifyPhoneNumber verifies a provided phone number matches the device.
	UseCaseVerifyPhoneNumber UseCase = "VerifyPhoneNumber"
)

// AuthenticationStrategy represents the authentication strategy returned by the API.
type AuthenticationStrategy string

const (
	StrategyTS43    AuthenticationStrategy = "ts43"
	StrategyLink    AuthenticationStrategy = "link"
	StrategyDesktop AuthenticationStrategy = "desktop"
	StrategyPasskey AuthenticationStrategy = "passkey"
	StrategyCall    AuthenticationStrategy = "call"
)

// ProtocolType represents the protocol used for authentication.
type ProtocolType string

const (
	ProtocolTS43    ProtocolType = "ts43"
	ProtocolLink    ProtocolType = "link"
	ProtocolDesktop ProtocolType = "desktop"
	ProtocolCall    ProtocolType = "call"
)

// SessionStatus represents the status of a verification session.
type SessionStatus string

const (
	StatusPending           SessionStatus = "pending"
	StatusScanned           SessionStatus = "scanned"
	StatusPendingCompletion SessionStatus = "pending_completion"
	StatusCompleted         SessionStatus = "completed"
	StatusFailed            SessionStatus = "failed"
)

// RiskLevel represents the SIM swap risk level.
type RiskLevel string

const (
	RiskLevelHigh    RiskLevel = "RISK_LEVEL_HIGH"
	RiskLevelMedium  RiskLevel = "RISK_LEVEL_MEDIUM"
	RiskLevelLow     RiskLevel = "RISK_LEVEL_LOW"
	RiskLevelUnknown RiskLevel = "RISK_LEVEL_UNKNOWN"
)

// SimSwapFailureReason represents why a SIM swap check failed.
type SimSwapFailureReason string

const (
	SimSwapReasonTimeout           SimSwapFailureReason = "timeout"
	SimSwapReasonCarrierNotSupport SimSwapFailureReason = "carrier_not_supported"
	SimSwapReasonDisabled          SimSwapFailureReason = "disabled"
	SimSwapReasonError             SimSwapFailureReason = "error"
)

// Theme represents the UI theme for authentication flows.
//
// Free-form string (max 32 characters). ThemeDark and ThemeLight cover the
// built-in palettes; callers can also pass any custom theme identifier
// understood by their downstream surfaces. The aggregator forwards the
// value verbatim without server-side translation.
type Theme string

const (
	ThemeDark  Theme = "dark"
	ThemeLight Theme = "light"
)

// LinkType represents the link strategy dispatch override.
// Only applies to Link authentication strategy; ignored for TS43/Desktop.
type LinkType string

const (
	LinkTypeAppClip  LinkType = "app_clip"
	LinkTypeAppLink  LinkType = "app_link"
	LinkTypeHeadless LinkType = "headless"
	LinkTypeWebLink  LinkType = "web_link"
)

// PLMN represents Mobile Country Code and Mobile Network Code.
type PLMN struct {
	MCC string `json:"mcc"`
	MNC string `json:"mnc"`
}

// ClientInfo contains client information for strategy selection.
//
// IMPORTANT: The UserAgent field MUST be the actual browser's navigator.userAgent
// from the end-user's device, NOT the server's user agent. The SDK runs on your
// backend, but this value must come from your frontend (e.g., passed via your API).
type ClientInfo struct {
	// UserAgent is the end-user's browser user agent string (REQUIRED).
	// Must be captured from the frontend via navigator.userAgent.
	UserAgent string `json:"user_agent"`
	// Platform is the platform identifier from the end-user's browser (optional).
	Platform string `json:"platform,omitempty"`
	// PrivacyMode is the browsing privacy mode from the end-user's browser (optional).
	PrivacyMode string `json:"privacy_mode,omitempty"`
	// Model is the device model from the `model` UA client hint (optional).
	// Forward it whenever the browser provides it: prepare and eligibility use
	// it to hold back device models a carrier is currently failing on.
	Model string `json:"model,omitempty"`
	// PlatformVersion is the OS version from the `platformVersion` UA client
	// hint (optional). Analytics only; never affects strategy selection.
	PlatformVersion string `json:"platform_version,omitempty"`
}

// ConsentData contains user consent information.
type ConsentData struct {
	ConsentText string `json:"consent_text"`
	PolicyLink  string `json:"policy_link"`
	PolicyText  string `json:"policy_text,omitempty"`
}

// PrepareOptions contains advanced/optional configuration for prepare requests.
type PrepareOptions struct {
	ParentSessionID    string   `json:"parent_session_id,omitempty"`
	Theme              Theme    `json:"theme,omitempty"`
	LinkType           LinkType `json:"link_type,omitempty"`
	SimSwapMaxAgeHours *int     `json:"sim_swap_max_age_hours,omitempty"`

	// On Desktop (QR), set on the parent prepare; the phone inherits it.
	// The outcome comes back as BiometricVerification on verify / get-phone.
	Biometric *bool `json:"biometric,omitempty"`

	// NetworkOrigin carries the server-observed network origin of the requesting
	// device. Stamp it on BOTH prepares to enable the same-network check
	// (NetworkCheck): on the desktop/parent prepare it is persisted on the
	// session, and on the companion/child prepare (carrying ParentSessionID) it
	// is compared against the parent's stored IP. Derive the IP server-side --
	// never trust a client-supplied value.
	NetworkOrigin *NetworkOrigin `json:"network_origin,omitempty"`

	// MobileCompanionPassthrough is opaque JSON forwarded to the branded mobile
	// companion app and rendered there. Object only, <=16KB.
	MobileCompanionPassthrough json.RawMessage `json:"mobile_companion_passthrough,omitempty"`

	// CompletionRedirectURL is where to send the browser once authentication
	// completes. It selects one of the completion_redirect_urls registered on
	// your application; matching is exact per RFC 6749 3.1.2 and an unregistered
	// value is rejected.
	//
	// Stamp it server-side from your own deployment's configured origin -- never
	// from the request Host header or any other client-controllable input. If
	// your application registers more than one completion URL, always send it:
	// when omitted the aggregator falls back to the first registered URL, so the
	// browser can land on another deployment's completion page.
	CompletionRedirectURL string `json:"completion_redirect_url,omitempty"`

	// Passkey requests a passkey challenge for Origin; required with StepUp.
	Passkey *PasskeyOption `json:"passkey,omitempty"`
	// StepUp binds the session to Action; verify with Client.VerifyStepUp.
	StepUp *StepUpOption `json:"step_up,omitempty"`
	Call   *CallOptions  `json:"call,omitempty"`

	// BlockFailingNumbers (verify only) refuses a number whose completion hint
	// is CompletionHintFailing or CompletionHintClientUnsupported with 422
	// CARRIER_NOT_ELIGIBLE, details.reason "number_recently_failed". Already on
	// when the application has blocking enabled in the developer portal.
	BlockFailingNumbers *bool `json:"block_failing_numbers,omitempty"`

	// WebhookURL makes the session async: verify may return a
	// pending result (VerifyPhoneNumberResponse.IsPending) and the final result is delivered as a signed
	// verification.completed webhook to this https URL (max 2048 chars).
	WebhookURL string `json:"webhook_url,omitempty"`
}

// CompletionHint is how this customer's last flow for the number ended, on
// eligibility and verify prepares that carry a phone number. A value outside
// the constants below is kept as sent.
type CompletionHint string

const (
	// CompletionHintProven means the last flow completed and verified.
	CompletionHintProven CompletionHint = "proven"
	// CompletionHintCarrierProven means the carrier verified the number but
	// browser device binding has not completed.
	CompletionHintCarrierProven CompletionHint = "carrier_proven"
	// CompletionHintFailing means the last flow failed or was abandoned after handoff.
	CompletionHintFailing CompletionHint = "failing"
	// CompletionHintClientUnsupported means the last prepare was refused for
	// private browsing or an unsupported browser.
	CompletionHintClientUnsupported CompletionHint = "client_unsupported"
	// CompletionHintUnknown means there is no usable record.
	CompletionHintUnknown CompletionHint = "unknown"
)

// Values of CompanionDeviceBinding.Type.
const (
	CompanionDeviceBindingTypeECDSAP256 = "ecdsa_p256"
	CompanionDeviceBindingTypeToken     = "token"
)

// CompanionDeviceBinding is proof that a desktop QR companion (child) prepare
// comes from the browser that first claimed the parent session (the spec's
// DeviceBinding). The web SDK sends it on prepares that carry
// Options.ParentSessionID; forward it unchanged. A later child prepare for the
// same parent proceeds only with the same binding; any other binding, or
// none, gets 409 QR_ALREADY_SCANNED.
//
// Type selects the variant: CompanionDeviceBindingTypeECDSAP256 carries
// PublicKey, Iat, Nonce and Signature; CompanionDeviceBindingTypeToken carries Token.
type CompanionDeviceBinding struct {
	V    int    `json:"v"`
	Type string `json:"type"`
	// PublicKey is base64url (no padding) of the 65-byte uncompressed P-256 point.
	PublicKey string `json:"public_key,omitempty"`
	// Iat is Unix seconds; must be within 120 seconds of the server clock.
	Iat int64 `json:"iat,omitempty"`
	// Nonce is base64url of 16 random bytes; each nonce is accepted once.
	Nonce string `json:"nonce,omitempty"`
	// Signature is base64url of the raw 64-byte r||s ECDSA SHA-256 signature
	// over "glide-claim:v1|<parent_session_id>|<iat>|<nonce>".
	Signature string `json:"signature,omitempty"`
	// Token is base64url of 32 random bytes.
	Token string `json:"token,omitempty"`

	// Extra holds keys not modeled above; they are sent back unchanged so a
	// newer browser binding survives forwarding through an older SDK.
	Extra map[string]json.RawMessage `json:"-"`
}

var companionDeviceBindingKeys = []string{"v", "type", "public_key", "iat", "nonce", "signature", "token"}

func (b *CompanionDeviceBinding) UnmarshalJSON(data []byte) error {
	type alias CompanionDeviceBinding
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	for _, k := range companionDeviceBindingKeys {
		delete(all, k)
	}
	*b = CompanionDeviceBinding(a)
	b.Extra = nil
	if len(all) > 0 {
		b.Extra = all
	}
	return nil
}

func (b CompanionDeviceBinding) MarshalJSON() ([]byte, error) {
	type alias CompanionDeviceBinding
	typed, err := json.Marshal(alias(b))
	if err != nil || len(b.Extra) == 0 {
		return typed, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(typed, &all); err != nil {
		return nil, err
	}
	for k, v := range b.Extra {
		if !slices.Contains(companionDeviceBindingKeys, k) {
			all[k] = v
		}
	}
	return json.Marshal(all)
}

// PasskeyOption enables the passkey factor on prepare.
type PasskeyOption struct {
	Enabled bool   `json:"enabled"`
	Origin  string `json:"origin"`
}

// StepUpOption is the action a step-up session approves.
type StepUpOption struct {
	Action map[string]string `json:"action"`
}

// PasskeyChallenge is the WebAuthn challenge returned by a passkey prepare.
type PasskeyChallenge struct {
	ChallengeKey string          `json:"challenge_key"`
	PublicKey    json.RawMessage `json:"public_key"`
}

// StepUpPrepared echoes the hash of the action a step-up session is bound to.
type StepUpPrepared struct {
	ActionHash string `json:"action_hash"`
}

// StepUpResult reports which step-up factors passed on verify.
type StepUpResult struct {
	Passkey    bool   `json:"passkey"`
	Carrier    bool   `json:"carrier"`
	ActionHash string `json:"action_hash"`
}

// NetworkOrigin is the server-observed network origin of a prepare request.
//
// The IP MUST be derived by your backend from the connection it actually sees
// (e.g. the left-most untrusted hop of a trusted X-Forwarded-For chain) -- never
// from a value the end-user's client supplies in the request body or a header it
// controls. The aggregator trusts this value as-is and uses it only to compute
// the same-network NetworkCheck.
type NetworkOrigin struct {
	// IP is the server-observed IP address (IPv4 or IPv6) of the requesting device.
	IP string `json:"ip,omitempty"`
}

// NetworkCheck is the egress-closeness comparison between the desktop (parent)
// and companion (child) server-observed IPs. Returned on the companion/child
// prepare response and on the parent's verify-phone-number and get-phone-number,
// only when the desktop prepare stamped NetworkOrigin.
//
// It is a SIGNAL for how close the two devices' public egress IPs are as seen by
// the server -- NOT proof of the same physical LAN (an identical egress IP can
// front an entire NAT/CGNAT or a whole city) -- and must never be used as a hard
// gate. The caller owns any threshold on PrefixBits.
type NetworkCheck struct {
	// Match is "same_ip", "same_subnet", "different" or "unknown". Branch on it;
	// on "unknown" Family and PrefixBits are absent.
	Match string `json:"match"`
	// Family is the IP family the comparison was performed in: "ipv4" or "ipv6".
	Family string `json:"family,omitempty"`
	// PrefixBits is the number of matching leading bits between the two egress IPs
	// (0..32 for ipv4, 0..128 for ipv6). Higher = closer egress; the maximum
	// (32 / 128) means an identical egress IP. A pointer because 0 is a real
	// reading (nothing in common), distinct from nil on "unknown".
	PrefixBits *int `json:"prefix_bits,omitempty"`
	// DesktopIP and CompanionIP are the egress addresses compared, for your own risk engine.
	DesktopIP   string `json:"desktop_ip,omitempty"`
	CompanionIP string `json:"companion_ip,omitempty"`
}

// SessionMetadataParentStrategy is session metadata on companion sessions of a call verification.
const SessionMetadataParentStrategy = "parent_strategy"

// SessionInfo contains session information from the API.
type SessionInfo struct {
	SessionKey   string            `json:"session_key"`
	Nonce        string            `json:"nonce,omitempty"`
	ProtocolType ProtocolType      `json:"protocol_type,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

// Challenge contains visual verification code for desktop-mobile QR authentication.
type Challenge struct {
	Pattern   string `json:"pattern,omitempty"`
	Color     string `json:"color,omitempty"`
	SessionID string `json:"session_id,omitempty"`
}

// ========================
// Strategy-Specific Data Types
// ========================

// TS43StrategyData contains TS43 protocol data for T-Mobile authentication.
type TS43StrategyData struct {
	Protocol string          `json:"protocol"` // e.g., "openid4vp-v1-unsigned"
	Data     TS43RequestData `json:"data"`
}

// TS43RequestData contains OpenID4VP request data for navigator.credentials.get.
type TS43RequestData struct {
	Nonce        string    `json:"nonce"`
	ResponseMode string    `json:"response_mode"`
	ResponseType string    `json:"response_type"`
	DCQLQuery    DCQLQuery `json:"dcql_query"`
}

// DCQLQuery contains the DCQL credential query.
type DCQLQuery struct {
	Credentials []DCQLCredential `json:"credentials"`
}

// DCQLCredential contains a DCQL credential request specification.
type DCQLCredential struct {
	ID     string             `json:"id"`
	Format string             `json:"format"`
	Meta   DCQLCredentialMeta `json:"meta"`
	Claims []string           `json:"claims,omitempty"`
}

// DCQLCredentialMeta contains credential metadata.
type DCQLCredentialMeta struct {
	VctValues                  []string `json:"vct_values"`
	CredentialAuthorizationJWT string   `json:"credential_authorization_jwt"`
}

// CallDeliveryPolicy is who sends the companion link.
type CallDeliveryPolicy string

const (
	CallDeliveryGlide    CallDeliveryPolicy = "glide"
	CallDeliveryCustomer CallDeliveryPolicy = "customer"
)

// CallPlatform is the contact-center platform handling the call.
type CallPlatform string

const (
	CallPlatformAmazonConnect CallPlatform = "amazon_connect"
	CallPlatformGenesysCloud  CallPlatform = "genesys_cloud"
	CallPlatformNiceCXone     CallPlatform = "nice_cxone"
)

// CallOptions configures a call authentication prepare.
type CallOptions struct {
	CalledNumber   string             `json:"called_number"`
	Delivery       CallDeliveryPolicy `json:"delivery,omitempty"`
	Account        string             `json:"account,omitempty"`
	Request        string             `json:"request,omitempty"`
	Queue          string             `json:"queue,omitempty"`
	Agent          string             `json:"agent,omitempty"`
	StartedAt      string             `json:"started_at,omitempty"`
	Platform       CallPlatform       `json:"platform,omitempty"`
	PlatformCallID string             `json:"platform_call_id,omitempty"`
}

// CallStrategyData is returned when authentication_strategy is call.
type CallStrategyData struct {
	URL       string        `json:"url"`
	StatusURL string        `json:"status_url"`
	Delivery  *CallDelivery `json:"delivery,omitempty"`
}

// CallDelivery is the companion-link delivery id and status.
type CallDelivery struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// CallRisk is the contact-center risk score on a call session.
type CallRisk struct {
	Score           int             `json:"score"`
	Band            string          `json:"band"`
	SettingsVersion int             `json:"settings_version"`
	Checks          []CallRiskCheck `json:"checks"`
}

// CallRiskCheck is one check in a CallRisk score.
type CallRiskCheck struct {
	Check   string `json:"check"`
	Outcome string `json:"outcome"`
	Points  int    `json:"points"`
}

// LiveCallInfo is the live-call check outcome on status and verify responses.
type LiveCallInfo struct {
	Checked     bool   `json:"checked"`
	Status      string `json:"status"`
	CarrierName string `json:"carrier_name,omitempty"`
	CheckedAt   string `json:"checked_at,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

// LinkStrategyData contains Link/OAuth strategy data for Verizon authentication.
type LinkStrategyData struct {
	URL       string            `json:"url"`                  // OAuth authorization URL
	ReturnURL string            `json:"return_url,omitempty"` // URL to return to after OAuth
	StatusURL string            `json:"status_url,omitempty"` // URL to poll for status
	Params    map[string]string `json:"params,omitempty"`     // Additional OAuth parameters
	FeCode    string            `json:"fe_code,omitempty"`    // Server-generated fe_code (when fe_hash was not provided)
	LinkType  LinkType          `json:"link_type,omitempty"`  // How the client SDK should complete the link flow
}

// DesktopStrategyData contains Desktop QR code strategy data for cross-device authentication.
type DesktopStrategyData struct {
	Protocol string        `json:"protocol"` // e.g., "qr-auth-v1"
	Data     DesktopQRData `json:"data"`
}

// DesktopQRData contains QR code and session binding information.
//
// A single universal QR/URL is returned: the Mobile Auth companion app detects
// the device at runtime and picks TS43 (Android) or Link (iOS).
type DesktopQRData struct {
	SessionID string     `json:"session_id"`
	QRImage   string     `json:"qr_image"`   // Base64-encoded PNG of the universal QR code (data URL).
	URL       string     `json:"url"`        // Universal mobile auth URL encoded in the QR.
	StatusURL string     `json:"status_url"` // URL to poll for authentication status.
	Challenge *Challenge `json:"challenge,omitempty"`
}

// SimSwapInfo contains SIM swap check results.
type SimSwapInfo struct {
	Checked     bool                 `json:"checked"`
	RiskLevel   RiskLevel            `json:"risk_level,omitempty"`
	AgeBand     string               `json:"age_band,omitempty"`
	CarrierName string               `json:"carrier_name,omitempty"`
	CheckedAt   string               `json:"checked_at,omitempty"`
	Swapped     *bool                `json:"swapped,omitempty"`
	MaxAgeHours int                  `json:"max_age_hours,omitempty"`
	Reason      SimSwapFailureReason `json:"reason,omitempty"`
}

// DeviceInfo contains information about the device that scanned the QR code.
type DeviceInfo struct {
	Type    string `json:"type"`              // Required: Device type/model
	OS      string `json:"os"`                // Required: Operating system and version
	Browser string `json:"browser,omitempty"` // Optional: Browser name and version
}

// EligibilityRequest represents a request to check authentication eligibility.
// ClientInfo is REQUIRED (with a non-blank UserAgent) and enforced by
// validateEligibilityRequest before the request is sent — the pointer type lets
// the SDK distinguish "omitted" from an empty struct and return a clear
// ValidationError rather than an avoidable server 400.
type EligibilityRequest struct {
	PhoneNumber string              `json:"phone_number,omitempty"`
	PLMN        *PLMN               `json:"plmn,omitempty"`
	ClientInfo  *ClientInfo         `json:"client_info,omitempty"`
	Options     *EligibilityOptions `json:"options,omitempty"`
}

// EligibilityOptions holds optional eligibility behaviour.
type EligibilityOptions struct {
	// BlockFailingNumbers answers Eligible=false with Reason
	// EligibilityReasonNumberRecentlyFailed when the number's completion hint is
	// CompletionHintFailing or CompletionHintClientUnsupported. Takes effect only
	// with PhoneNumber. Already on when the application has blocking enabled in
	// the developer portal.
	BlockFailingNumbers *bool `json:"block_failing_numbers,omitempty"`
}

// EligibilityReason is why a number is ineligible: Glide's own bounded
// vocabulary, never carrier wording (that is EligibilityResponse.CarrierReason).
// A value outside the constants below is kept as sent.
type EligibilityReason string

const (
	EligibilityReasonCarrierNotSupported       EligibilityReason = "carrier_not_supported"
	EligibilityReasonNotMobile                 EligibilityReason = "not_mobile"
	EligibilityReasonSubscriberNotEligible     EligibilityReason = "subscriber_not_eligible"
	EligibilityReasonCarrierUnavailable        EligibilityReason = "carrier_unavailable"
	EligibilityReasonIdentificationUnavailable EligibilityReason = "identification_unavailable"
	EligibilityReasonNumberRecentlyFailed      EligibilityReason = "number_recently_failed"
)

// Requirements describes the device that completes an option (always the phone).
// Typed fields cover the documented contract; Extra captures any future/unknown
// fields so the SDK never drops data and stays forward-compatible.
type Requirements struct {
	Target            *string `json:"target,omitempty"`              // "self" | "companion"
	AndroidMinVersion *int    `json:"android_min_version,omitempty"` // e.g. 14
	AndroidMinSDK     *int    `json:"android_min_sdk,omitempty"`     // e.g. 34
	IOSMinVersion     *int    `json:"ios_min_version,omitempty"`     // e.g. 14
	Biometric         *string `json:"biometric,omitempty"`           // "available" | "unavailable"

	// Extra holds any fields not modeled above (forward-compat).
	Extra map[string]any `json:"-"`
}

func (r *Requirements) UnmarshalJSON(b []byte) error {
	type alias Requirements
	var a alias
	if err := json.Unmarshal(b, &a); err != nil {
		return err
	}
	*r = Requirements(a)
	var all map[string]any
	if err := json.Unmarshal(b, &all); err != nil {
		return err
	}
	for _, k := range []string{"target", "android_min_version", "android_min_sdk", "ios_min_version", "biometric"} {
		delete(all, k)
	}
	if len(all) > 0 {
		r.Extra = all
	}
	return nil
}

// AvailableOption represents an available authentication strategy option.
type AvailableOption struct {
	AuthenticationStrategy string       `json:"authentication_strategy"`
	Name                   string       `json:"name"`
	Description            string       `json:"description"`
	AvailablePlatforms     []string     `json:"available_platforms"`
	Requirements           Requirements `json:"requirements"`
}

// EligibilityResponse represents the response from the eligibility check.
type EligibilityResponse struct {
	Eligible         bool              `json:"eligible"`
	AvailableOptions []AvailableOption `json:"available_options"`
	// CarrierName is the normalized carrier name for the resolved network.
	// Present only for callers the gateway has explicitly enabled to receive
	// carrier information (same per-app gate as /prepare); omitted otherwise and
	// whenever Eligible is false.
	CarrierName string `json:"carrier_name,omitempty"`
	// RequestID is the id of this request, the same value as the X-Request-ID
	// response header. Quote it to Glide support. Empty from servers older than
	// the release that added it.
	RequestID string `json:"request_id,omitempty"`
	// Reason is why the number is ineligible, when Eligible is false after a lookup.
	Reason EligibilityReason `json:"reason,omitempty"`
	// CompletionHint is how this customer's last flow for the number ended.
	// Present when the request carries PhoneNumber.
	CompletionHint CompletionHint `json:"completion_hint,omitempty"`
	// CarrierCode is the declining carrier's own error code, verbatim. Present
	// only on a decline by an integrated carrier that reports one. An open set:
	// never switch on it exhaustively.
	CarrierCode string `json:"carrier_code,omitempty"`
	// CarrierReason is the carrier's short human-readable explanation of a
	// decline. Free text for logs and support triage: never parse it or branch on it.
	CarrierReason string `json:"carrier_reason,omitempty"`
}

// PrepareRequest is the request for preparing authentication.
type PrepareRequest struct {
	PhoneNumber string       `json:"phone_number,omitempty"`
	PLMN        *PLMN        `json:"plmn,omitempty"`
	Nonce       string       `json:"nonce"`
	UseCase     UseCase      `json:"use_case"`
	ConsentData *ConsentData `json:"consent_data,omitempty"`
	// ClientInfo is REQUIRED. Must contain the end-user's browser user agent.
	ClientInfo ClientInfo      `json:"client_info"`
	Options    *PrepareOptions `json:"options,omitempty"`

	// AuthenticationStrategy optionally overrides the server's strategy selection.
	AuthenticationStrategy string `json:"authentication_strategy,omitempty"`
	// SessionTimeout optionally sets the session timeout in seconds (60-900).
	SessionTimeout *int `json:"session_timeout,omitempty"`

	// FeHash is set internally by the SDK (SHA256 hex of the generated fe_code).
	// Callers should NOT set this field directly.
	FeHash string `json:"fe_hash,omitempty"`

	// PublicKey is a base64-encoded x963 P-256 public key (65 bytes unencoded)
	// for native device binding (SE/TEE). Only used for native link protocol sessions.
	PublicKey string `json:"public_key,omitempty"`

	// DeviceBinding is the companion claim binding from the web SDK; forward
	// it unchanged on a child prepare.
	DeviceBinding *CompanionDeviceBinding `json:"device_binding,omitempty"`
}

// PrepareResponse is the response from preparing authentication.
type PrepareResponse struct {
	AuthenticationStrategy AuthenticationStrategy `json:"authentication_strategy"`
	Session                SessionInfo            `json:"session"`
	Data                   json.RawMessage        `json:"data"`
	Challenge              *Challenge             `json:"challenge,omitempty"`

	// SessionExpiresInSeconds is the effective TTL applied to this session, in
	// seconds. Equals the requested session_timeout when provided, otherwise the
	// server-configured default. Pointer type to distinguish "field absent"
	// (older server) from "TTL is 0" -- matches the Node SDK
	// (`number | undefined`) and the Java SDK (`Integer`).
	SessionExpiresInSeconds *int `json:"session_expires_in_seconds,omitempty"`

	// NetworkCheck is the egress-proximity comparison between the desktop
	// (parent) and companion (child) devices. Present only on the companion/child
	// prepare response (the request carrying Options.ParentSessionID), and only
	// when the desktop/parent prepare opted in by stamping Options.NetworkOrigin.
	// Nil for flows that do not opt in.
	NetworkCheck *NetworkCheck `json:"network_check,omitempty"`
	// MobileCompanionPassthrough echoes the opaque passthrough JSON stored on
	// the parent session, returned on the child (companion) prepare. Nil for
	// non-companion flows.
	MobileCompanionPassthrough json.RawMessage `json:"mobile_companion_passthrough,omitempty"`

	// CarrierName is the normalized carrier name for the resolved network.
	// Present only for callers the gateway has explicitly enabled to receive
	// carrier information (the same per-app gate as /eligibility). When gated
	// off, the field is omitted on the wire (omitempty), so it unmarshals to the
	// empty string here — preserving the privacy-by-default contract.
	CarrierName string `json:"carrier_name,omitempty"`

	// Biometric is "available" or "unavailable" on a TS43 prepare from an
	// Android client; empty otherwise. "unavailable" means Android Chrome below
	// 156, where biometric is never requested; verify returns UNSUPPORTED if biometric was requested at prepare.
	Biometric string `json:"biometric,omitempty"`

	// RequestID is the id of this request, the same value as the X-Request-ID
	// response header. Quote it to Glide support. Empty from servers older than
	// the release that added it. The session this creates is Session.SessionKey.
	RequestID string `json:"request_id,omitempty"`

	Passkey *PasskeyChallenge `json:"passkey,omitempty"`
	StepUp  *StepUpPrepared   `json:"step_up,omitempty"`

	Fallback *PrepareResponse `json:"fallback,omitempty"`

	// PasskeyEnrolment is true when the prepare asked for passkeys and a carrier
	// success on this session will return VerifyPhoneNumberResponse.PasskeyEnrolment.
	PasskeyEnrolment bool `json:"passkey_enrolment,omitempty"`

	// CompletionHint is how this customer's last flow for the number ended.
	// Verify prepares with a phone number only.
	CompletionHint CompletionHint `json:"completion_hint,omitempty"`
}

// VerifyPhoneNumberRequest is the request for verifying a phone number.
type VerifyPhoneNumberRequest struct {
	Session    SessionInfo `json:"session"`
	Credential string      `json:"credential"`
	FeCode     string      `json:"fe_code,omitempty"` // Required for device-bound link protocol sessions (web)
	// Signature is a base64-encoded DER ECDSA signature for native device binding.
	// The native app signs "{session_key}:{credential}" with its SE/TEE private key.
	Signature string `json:"signature,omitempty"`
	// PasskeyAssertion is the WebAuthn assertion JSON from the browser; required on a step-up session.
	PasskeyAssertion string `json:"passkey_assertion,omitempty"`
}

// BiometricVerification is the device biometric outcome, shared by the verify
// and get-phone responses and the verification record's biometric_verification
// claim. A value outside the constants below is kept as sent.
type BiometricVerification string

const (
	BiometricVerificationVerified     BiometricVerification = "VERIFIED"
	BiometricVerificationFailed       BiometricVerification = "FAILED"
	BiometricVerificationNotEnrolled  BiometricVerification = "NOT_ENROLLED"
	BiometricVerificationUnsupported  BiometricVerification = "UNSUPPORTED"
	BiometricVerificationNotRequested BiometricVerification = "NOT_REQUESTED"
)

// VerifyPhoneNumberResponse is the response from phone number verification.
type VerifyPhoneNumberResponse struct {
	// PhoneNumber and Verified are empty while Status is "pending".
	PhoneNumber string `json:"phone_number"`
	Verified    bool   `json:"verified"`
	// Status is "pending" while an async session's result is not ready
	// (HTTP 202); empty on a final result. See IsPending.
	Status string `json:"status,omitempty"`
	// RetryAfterMs is how long to wait before asking again, set while pending:
	// retry_after_ms, else the Retry-After header, else 1000.
	RetryAfterMs int `json:"retry_after_ms,omitempty"`
	// Nonce is the session's prepare nonce, equal to the record's nonce claim.
	// Empty from servers older than the release that added it.
	Nonce string `json:"nonce,omitempty"`
	Aud   string `json:"aud,omitempty"`
	// BiometricVerification equals the record's biometric_verification claim.
	BiometricVerification BiometricVerification `json:"biometric_verification,omitempty"`
	SimSwap               *SimSwapInfo          `json:"sim_swap,omitempty"`
	DeviceSwap            *DeviceSwapInfo       `json:"device_swap,omitempty"`
	LiveCall              *LiveCallInfo         `json:"live_call,omitempty"`
	Risk                  *CallRisk             `json:"risk,omitempty"`
	NetworkCheck          *NetworkCheck         `json:"network_check,omitempty"`
	PhoneNumberDetails    *PhoneNumberDetails   `json:"phone_number_details,omitempty"`
	// VerificationRecord is the Glide-signed compact JWS of this result. Check it
	// with Client.VerifyVerificationRecord before trusting it.
	VerificationRecord string `json:"verification_record,omitempty"`
	// VerificationRecordStatus is VerificationRecordStatusSigned or
	// VerificationRecordStatusUnavailable; empty from servers without records.
	VerificationRecordStatus string `json:"verification_record_status,omitempty"`
	// SessionKey is the session this response is about (the key prepare
	// returned), so a result can be stored or logged without the request.
	// Empty from servers older than the release that added it.
	SessionKey string `json:"session_key,omitempty"`
	// RequestID is the id of this request, the same value as the X-Request-ID
	// response header. Quote it to Glide support. Empty from servers older than
	// the release that added it.
	RequestID string `json:"request_id,omitempty"`

	Passkey string        `json:"passkey,omitempty"`
	StepUp  *StepUpResult `json:"step_up,omitempty"`
	// PasskeyEnrolment carries WebAuthn creation options after a carrier
	// verification on a prepare that asked for passkeys; forward it to the browser.
	PasskeyEnrolment *PasskeyChallenge `json:"passkey_enrolment,omitempty"`
}

// IsPending reports whether this is a pending result of an async session
// rather than a final one. Fetch the final result with Client.GetVerification
// or Client.WaitForVerification, or receive it as a verification.completed webhook.
func (r *VerifyPhoneNumberResponse) IsPending() bool {
	return r.Status == verificationStatusPending
}

// GetPhoneNumberRequest is the request for retrieving a phone number.
type GetPhoneNumberRequest struct {
	Session    SessionInfo `json:"session"`
	Credential string      `json:"credential"`
	FeCode     string      `json:"fe_code,omitempty"` // Required for device-bound link protocol sessions (web)
	// Signature is a base64-encoded DER ECDSA signature for native device binding.
	// The native app signs "{session_key}:{credential}" with its SE/TEE private key.
	Signature string `json:"signature,omitempty"`
}

// GetPhoneNumberResponse is the response from phone number retrieval.
type GetPhoneNumberResponse struct {
	PhoneNumber string `json:"phone_number"`
	// Nonce is the session's prepare nonce. Empty from servers older than the
	// release that added it.
	Nonce                 string                `json:"nonce,omitempty"`
	Aud                   string                `json:"aud,omitempty"`
	BiometricVerification BiometricVerification `json:"biometric_verification,omitempty"`
	SimSwap               *SimSwapInfo          `json:"sim_swap,omitempty"`
	DeviceSwap            *DeviceSwapInfo       `json:"device_swap,omitempty"`
	NetworkCheck          *NetworkCheck         `json:"network_check,omitempty"`
	PhoneNumberDetails    *PhoneNumberDetails   `json:"phone_number_details,omitempty"`
	// SessionKey is the session this response is about (the key prepare
	// returned), so a result can be stored or logged without the request.
	// Empty from servers older than the release that added it.
	SessionKey string `json:"session_key,omitempty"`
	// RequestID is the id of this request, the same value as the X-Request-ID
	// response header. Quote it to Glide support. Empty from servers older than
	// the release that added it.
	RequestID string `json:"request_id,omitempty"`
}

// ReportInvocationRequest is the request for reporting an invocation event.
type ReportInvocationRequest struct {
	SessionID string `json:"session_id"`
}

// ReportInvocationResponse is the response from reporting an invocation.
//
// The backend returns `{"success": true}` on 2xx. Invocation recording is
// idempotent — reporting the same session_id twice also returns
// `{"success": true}`.
type ReportInvocationResponse struct {
	Success bool `json:"success"`
	// SessionKey is the session this response is about (the key prepare
	// returned), so a result can be stored or logged without the request.
	// Empty from servers older than the release that added it.
	SessionKey string `json:"session_key,omitempty"`
	// RequestID is the id of this request, the same value as the X-Request-ID
	// response header. Quote it to Glide support. Empty from servers older than
	// the release that added it.
	RequestID string `json:"request_id,omitempty"`
}

// CompanionStage is a companion hand-off stage accepted by /stage. The server
// rejects any other value, including carrier step names.
type CompanionStage string

const (
	CompanionStageApproveClicked  CompanionStage = "approve_clicked"
	CompanionStageHandoffShown    CompanionStage = "handoff_shown"
	CompanionStageContinueClicked CompanionStage = "continue_clicked"
	CompanionStageAppClipReturned CompanionStage = "appclip_returned"
	CompanionStagePromptSlow      CompanionStage = "prompt_slow"
	CompanionStageTabHidden       CompanionStage = "tab_hidden"
	CompanionStageHandoffStalled  CompanionStage = "handoff_stalled"
	CompanionStageInvokeRetry     CompanionStage = "invoke_retry"
	CompanionStageHandoffClosed   CompanionStage = "handoff_closed"
	CompanionStageDeclined        CompanionStage = "declined"
	CompanionStageClientFailed    CompanionStage = "client_failed"
	CompanionStageAppUnavailable  CompanionStage = "app_unavailable"
)

// StageRequest reports one browser-observed hand-off stage of a companion
// (child) session.
type StageRequest struct {
	// SessionID is the child session key, the same field as report-invocation's.
	SessionID string `json:"session_id"`
	// Stage is the stage observed.
	Stage CompanionStage `json:"stage"`
	// Attempt is the 1-based occurrence index of this stage in the session, so
	// repeats stay distinct.
	Attempt int `json:"attempt"`
	// Reason is an optional client error code (^[A-Za-z0-9_.:-]{1,64}$),
	// recorded as the event's error code.
	Reason string `json:"reason,omitempty"`
}

// StageResponse is the response from reporting a stage.
type StageResponse struct {
	Success    bool   `json:"success"`
	SessionKey string `json:"session_key,omitempty"`
	RequestID  string `json:"request_id,omitempty"`
}

// StatusResponse is the response from checking session status.
// Note: This endpoint does NOT expose phone_number or verification results directly.
// Sensitive data is only returned via the protected verify/get-phone-number endpoints.
type StatusResponse struct {
	SessionKey     string                 `json:"session_key"`
	Status         SessionStatus          `json:"status"`
	Protocol       ProtocolType           `json:"protocol,omitempty"` // Optional: ts43, link, or desktop
	CreatedAt      string                 `json:"created_at"`
	LastUpdated    string                 `json:"last_updated"`
	DeviceInfo     *DeviceInfo            `json:"device_info,omitempty"`
	GraceExpiresAt string                 `json:"grace_expires_at,omitempty"`
	ScannedAt      string                 `json:"scanned_at,omitempty"`
	Stage          string                 `json:"stage,omitempty"`
	LiveCall       *LiveCallInfo          `json:"live_call,omitempty"`
	Risk           *CallRisk              `json:"risk,omitempty"`
	NetworkCheck   *NetworkCheck          `json:"network_check,omitempty"`
	Extra          map[string]interface{} `json:"extra,omitempty"` // Additional metadata (e.g., error reason)
	// RequestID is the id of this request, the same value as the X-Request-ID
	// response header. Quote it to Glide support. Empty from servers older than
	// the release that added it.
	RequestID string `json:"request_id,omitempty"`
}

// DeviceSwapInfo contains device swap (IMEI change) check results.
// Parallel to SimSwapInfo; only present when the carrier supports device swap detection.
type DeviceSwapInfo struct {
	Checked     bool      `json:"checked"`
	RiskLevel   RiskLevel `json:"risk_level,omitempty"`
	AgeBand     string    `json:"age_band,omitempty"`
	CarrierName string    `json:"carrier_name,omitempty"`
	CheckedAt   string    `json:"checked_at,omitempty"`
	Swapped     *bool     `json:"swapped,omitempty"`
	MaxAgeHours int       `json:"max_age_hours,omitempty"`
}

// PhoneNumberDetails contains parsed components of an E.164 phone number.
type PhoneNumberDetails struct {
	CountryCode    int    `json:"country_code"`
	NationalNumber string `json:"national_number"`
	RegionCode     string `json:"region_code"`
}

// PrepareResult extends PrepareResponse with SDK-generated device binding info.
// Returned by Client.Prepare instead of the raw PrepareResponse.
type PrepareResult struct {
	PrepareResponse

	// FeCode is the frontend binding code (64-char hex).
	// Populated when the strategy or its fallback is "link". The caller MUST set it as an
	// HttpOnly cookie for the link session (Fallback.Session when the fallback is link)
	// using BuildSetBindingCookieHeader.
	FeCode string `json:"-"`
}

// CompleteRequest is the request for completing device-bound authentication.
type CompleteRequest struct {
	SessionKey string `json:"session_key"`
	FeCode     string `json:"fe_code"`
	AggCode    string `json:"agg_code"`
	UserAgent  string `json:"user_agent,omitempty"`
}

// CompleteResponse is the response from completing device-bound authentication.
type CompleteResponse struct {
	Status string `json:"status"`
	// SessionKey is the session this response is about (the key prepare
	// returned), so a result can be stored or logged without the request.
	// Empty from servers older than the release that added it.
	SessionKey string `json:"session_key,omitempty"`
	// RequestID is the id of this request, the same value as the X-Request-ID
	// response header. Quote it to Glide support. Empty from servers older than
	// the release that added it.
	RequestID string `json:"request_id,omitempty"`
}

// DesktopWaitResponse is returned with HTTP 202 when a desktop QR session's
// wait timer expires before the mobile device completes authentication.
type DesktopWaitResponse struct {
	Status                  string `json:"status"`
	Message                 string `json:"message"`
	SessionKey              string `json:"session_key"`
	SessionStatus           string `json:"session_status"`
	Retry                   bool   `json:"retry"`
	SessionExpiresInSeconds int    `json:"session_expires_in_seconds"`
	// RequestID is the id of this request, the same value as the X-Request-ID
	// response header. Quote it to Glide support. Empty from servers older than
	// the release that added it.
	RequestID string `json:"request_id,omitempty"`
}

// VerificationResult is the outcome of an async verification, returned by
// Client.GetVerification and Client.WaitForVerification and carried in a
// verification.completed webhook. Status is approved, rejected, failed or
// expired; GetVerification also returns "pending" with RetryAfterMs set.
type VerificationResult struct {
	SessionKey string `json:"session_key"`
	Status     string `json:"status"`
	// PhoneNumber is the verified number (tel:+E.164 in the record).
	//
	// Deprecated: read the sub claim of VerificationRecord (Record.Claims.Sub).
	PhoneNumber string `json:"phone_number,omitempty"`
	// Verified reports whether the phone number matched the device.
	//
	// Deprecated: read the verified claim of VerificationRecord.
	Verified bool `json:"verified,omitempty"`
	// Nonce is the session's prepare nonce.
	//
	// Deprecated: read the nonce claim of VerificationRecord.
	Nonce string `json:"nonce,omitempty"`
	// LiveCall is the live-call check outcome.
	//
	// Deprecated: read the live_call claim of VerificationRecord.
	LiveCall *LiveCallInfo `json:"live_call,omitempty"`
	// SimSwap is the SIM swap check outcome.
	//
	// Deprecated: read the sim_swap claim of VerificationRecord.
	SimSwap *SimSwapInfo `json:"sim_swap,omitempty"`
	// DeviceSwap is the device swap check outcome.
	//
	// Deprecated: read the device_swap claim of VerificationRecord.
	DeviceSwap *DeviceSwapInfo `json:"device_swap,omitempty"`
	// PhoneNumberDetails is the parsed phone number.
	//
	// Deprecated: read the phone_number_details claim of VerificationRecord.
	PhoneNumberDetails *PhoneNumberDetails `json:"phone_number_details,omitempty"`
	// BiometricVerification is the device biometric outcome.
	//
	// Deprecated: read the biometric_verification claim of VerificationRecord.
	BiometricVerification BiometricVerification `json:"biometric_verification,omitempty"`
	// VerificationRecord is the Glide-signed compact JWS of this result, signed
	// fresh on every webhook attempt and every GET.
	VerificationRecord string `json:"verification_record,omitempty"`
	// VerificationRecordStatus is VerificationRecordStatusSigned or
	// VerificationRecordStatusUnavailable.
	VerificationRecordStatus string `json:"verification_record_status,omitempty"`
	// Error says why the verification failed or expired; nil otherwise.
	Error *ErrorResponse `json:"error,omitempty"`
	// RetryAfterMs is how long to wait before asking again, set only when
	// Status is "pending" (from the body, else the Retry-After header).
	RetryAfterMs int `json:"retry_after_ms,omitempty"`
	// Record holds the verified claims of VerificationRecord; nil when the
	// result carries no record.
	Record *VerifiedVerificationRecord `json:"-"`
}

// VerificationCompletedEvent is the payload of a verification.completed webhook.
type VerificationCompletedEvent struct {
	Type      string             `json:"type"`
	Timestamp string             `json:"timestamp"`
	Data      VerificationResult `json:"data"`
}

// BindingCookieOptions configures the device binding cookie.
type BindingCookieOptions struct {
	Domain string // Cookie domain (optional)
	Path   string // Cookie path (default: "/")
	Secure bool   // Secure flag (default: true; set false for local HTTP dev)
}

// tokenResponse is the internal response from the OAuth2 token endpoint.
type tokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

// ErrorResponse is the error body of the API, also carried as
// VerificationResult.Error. Requests that fail return it as an *APIError.
type ErrorResponse struct {
	Code         string         `json:"code"`
	Message      string         `json:"message"`
	Status       int            `json:"status,omitempty"`
	RequestID    string         `json:"request_id,omitempty"`
	SessionKey   string         `json:"session_key,omitempty"`
	Timestamp    string         `json:"timestamp,omitempty"`
	TraceID      string         `json:"trace_id,omitempty"`
	SpanID       string         `json:"span_id,omitempty"`
	Service      string         `json:"service,omitempty"`
	Details      map[string]any `json:"details,omitempty"`
	NetworkCheck *NetworkCheck  `json:"network_check,omitempty"`
	// Retryable, when set, says whether to retry: true means start a new
	// prepare and a new verification (never resend verify), false means do not retry.
	Retryable *bool `json:"retryable,omitempty"`
}

// errorResponse is the name the package's tests use for ErrorResponse.
type errorResponse = ErrorResponse

// DeletePasskeysRequest selects the passkeys to delete: every one for PhoneNumber on Origin.
type DeletePasskeysRequest struct {
	PhoneNumber string `json:"phone_number"`
	Origin      string `json:"origin"`
}

// DeletePasskeysResponse lists the deleted credential ids; empty when there were none.
type DeletePasskeysResponse struct {
	DeletedCredentialIDs []string `json:"deleted_credential_ids"`
	RequestID            string   `json:"request_id,omitempty"`
}

// oauthError is the OAuth2 error response.
type oauthError struct {
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description,omitempty"`
}
