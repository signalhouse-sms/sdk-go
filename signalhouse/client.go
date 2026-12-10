// Package signalhouse provides a Go client for the SignalHouse API.
//
// Usage:
//
//	client, err := signalhouse.NewClient(signalhouse.Config{
//	    APIKey:  "your-api-key",
//	    BaseURL: "https://v2.signalhouse.io",
//	})
//	resp, err := client.Auth.Login(ctx, signalhouse.LoginParams{
//	    Email:    "user@example.com",
//	    Password: "secret",
//	})
package signalhouse

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Config holds the configuration for the SignalHouse SDK client.
type Config struct {
	// APIKey is the API key for authenticating requests.
	APIKey string
	// BaseURL is the base URL for the SignalHouse API (e.g., "https://v2.signalhouse.io").
	BaseURL string
	// EnableAdmin enables admin-only methods on domain services.
	EnableAdmin bool
	// HTTPClient is an optional custom HTTP client. If nil, http.DefaultClient is used.
	HTTPClient *http.Client
}

// Response is the standardized response returned by all SDK methods.
//
// To build one yourself, for example in a test fake, use NewResponse with WithData, WithError and WithDetails.
// Reading the fields works as before.
//
// Unkeyed (positional) composite literals of Response, such as Response{true, nil, 200, "", nil}, are deprecated
// and stop compiling in the next major release, when Response gains fields. Use NewResponse, or keyed fields
// (Response{Success: true, Status: 200}), instead.
type Response struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data,omitempty"`
	Status  int             `json:"status"`
	Error   string          `json:"error,omitempty"`
	// Details is the API error body's "details" value (an object or array) on a non-2xx response, nil when the
	// body has none. Unmarshal it to read fields such as code and retryAfterSeconds on a connector cap response.
	Details json.RawMessage `json:"details,omitempty"`
}

// ResponseOption sets an optional field on a Response built by NewResponse.
type ResponseOption func(*Response)

// NewResponse returns a Response with the given outcome and HTTP status, then applies opts in order.
//
//	signalhouse.NewResponse(true, 200, signalhouse.WithData(json.RawMessage(`{"id":"B1"}`)))
//	signalhouse.NewResponse(false, 400, signalhouse.WithError("Error message"))
func NewResponse(success bool, status int, opts ...ResponseOption) *Response {
	resp := &Response{Success: success, Status: status}
	for _, opt := range opts {
		opt(resp)
	}
	return resp
}

// WithData sets Response.Data, the raw JSON body.
func WithData(data json.RawMessage) ResponseOption {
	return func(r *Response) { r.Data = data }
}

// WithError sets Response.Error, the error message.
func WithError(message string) ResponseOption {
	return func(r *Response) { r.Error = message }
}

// WithDetails sets Response.Details, the API error body's "details" value.
func WithDetails(details json.RawMessage) ResponseOption {
	return func(r *Response) { r.Details = details }
}

// RequestOptions holds per-request overrides.
type RequestOptions struct {
	// Token overrides the default API key for this request.
	Token string
	// Headers are additional headers to include in the request.
	Headers map[string]string
	// IdempotencyKey is sent as the Idempotency-Key header; a retry with the same key and request replays the
	// first response instead of repeating it. net/http also treats a keyed request as safe to resend on a
	// dropped connection.
	IdempotencyKey string
}

// Client is the main SignalHouse SDK client. Access API domains via its exported fields.
type Client struct {
	baseURL     string
	apiKey      string
	enableAdmin bool
	httpClient  *http.Client

	Agents     *AgentsService
	Auth       *AuthService
	Billing    *BillingService
	Brands     *BrandsService
	Campaigns  *CampaignsService
	Compliance *ComplianceService
	Groups     *GroupsService
	Insights   *InsightsService
	Landings   *LandingsService
	Messages   *MessagesService
	// Templates is the message template API (/template).
	Templates *TemplatesService
	// Rcs groups RCS resources; client.Rcs.Agents is the RCS agent API (/rcs/agent) and client.Rcs.Messages the RCS messages.
	Rcs           *RcsService
	Notifications *NotificationsService
	Numbers       *NumbersService
	Registrations *RegistrationsService
	Onboarding    *OnboardingService
	Shortlinks    *ShortlinksService
	Subgroups     *SubgroupsService
	Subscriptions *SubscriptionsService
	Tickets       *TicketsService
	Users         *UsersService
	Verify        *VerifyService
	Voice         *VoiceService
	Webhooks      *WebhooksService
}

// NewClient creates a new SignalHouse SDK client with the provided configuration.
func NewClient(cfg Config) (*Client, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("API key is required to initialize SignalHouse SDK")
	}
	if cfg.BaseURL == "" {
		return nil, fmt.Errorf("base URL is required to initialize SignalHouse SDK")
	}

	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	c := &Client{
		baseURL:     strings.TrimRight(cfg.BaseURL, "/"),
		apiKey:      cfg.APIKey,
		enableAdmin: cfg.EnableAdmin,
		httpClient:  httpClient,
	}

	c.Agents = &AgentsService{client: c}
	c.Auth = &AuthService{client: c}
	c.Billing = &BillingService{client: c}
	c.Brands = &BrandsService{client: c}
	c.Campaigns = &CampaignsService{client: c, enableAdmin: cfg.EnableAdmin}
	c.Compliance = &ComplianceService{client: c}
	c.Groups = &GroupsService{client: c, enableAdmin: cfg.EnableAdmin}
	c.Insights = &InsightsService{client: c}
	c.Landings = &LandingsService{client: c}
	c.Messages = &MessagesService{client: c}
	c.Templates = &TemplatesService{client: c}
	c.Rcs = &RcsService{client: c}
	c.Rcs.Agents = &RcsAgentsService{client: c}
	c.Rcs.Messages = &RcsMessagesService{client: c}
	c.Notifications = &NotificationsService{client: c}
	c.Numbers = &NumbersService{client: c, enableAdmin: cfg.EnableAdmin}
	c.Registrations = &RegistrationsService{client: c, enableAdmin: cfg.EnableAdmin}
	c.Onboarding = &OnboardingService{client: c, enableAdmin: cfg.EnableAdmin}
	c.Shortlinks = &ShortlinksService{client: c}
	c.Subgroups = &SubgroupsService{client: c}
	c.Subscriptions = &SubscriptionsService{client: c, enableAdmin: cfg.EnableAdmin}
	c.Tickets = &TicketsService{client: c, enableAdmin: cfg.EnableAdmin}
	c.Users = &UsersService{client: c, enableAdmin: cfg.EnableAdmin}
	c.Verify = &VerifyService{client: c}
	c.Voice = &VoiceService{client: c}
	c.Voice.SipTrunks = &VoiceSipTrunksService{client: c}
	c.Voice.SipProfiles = &VoiceSipProfilesService{client: c}
	c.Voice.ProgrammableVoiceProfiles = &VoiceProgrammableVoiceProfilesService{client: c}
	c.Voice.NumberRoutes = &VoiceNumberRoutesService{client: c}
	c.Voice.CallFlows = &VoiceCallFlowsService{client: c}
	c.Voice.Calls = &VoiceCallsService{client: c}
	c.Voice.CallLogs = &VoiceCallLogsService{client: c}
	c.Voice.Analytics = &VoiceAnalyticsService{client: c}
	c.Voice.GlobalVoiceSettings = &VoiceGlobalVoiceSettingsService{client: c}
	c.Voice.Tokens = &VoiceTokensService{client: c}
	c.Voice.PushCredentials = &VoicePushCredentialsService{client: c}
	c.Voice.PushDevices = &VoicePushDevicesService{client: c}
	c.Voice.Webhooks = &VoiceWebhooksService{client: c}
	c.Webhooks = &WebhooksService{client: c}

	// Initialize admin sub-services when enabled
	if cfg.EnableAdmin {
		c.Campaigns.Admin = &CampaignsAdminService{client: c}
		c.Groups.Admin = &GroupsAdminService{client: c}
		c.Subscriptions.Admin = &SubscriptionsAdminService{client: c}
		c.Users.Admin = &UsersAdminService{client: c}
		c.Auth.Admin = &AuthAdminService{client: c}
		c.Numbers.Admin = &NumbersAdminService{client: c}
		c.Registrations.Admin = &RegistrationsAdminService{client: c}
		c.Onboarding.Admin = &OnboardingAdminService{client: c}
		c.Tickets.Admin = &TicketsAdminService{client: c}
	}

	return c, nil
}

// require validates that all provided fields are non-empty.
func require(fields map[string]string) error {
	for name, value := range fields {
		if value == "" {
			return &ValidationError{Field: name}
		}
	}
	return nil
}

// requireAny validates that at least one value is non-empty.
func requireAny(fields map[string]string) error {
	for _, value := range fields {
		if value != "" {
			return nil
		}
	}
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	return &ValidationError{Field: strings.Join(names, " or ")}
}

// requireNonNil validates that values are non-nil.
func requireNonNil(fields map[string]interface{}) error {
	for name, value := range fields {
		if value == nil {
			return &ValidationError{Field: name}
		}
	}
	return nil
}

// buildQueryString builds a URL query string from key-value pairs, omitting empty values.
func buildQueryString(params map[string]string) string {
	return buildQueryStringRepeated(params, nil)
}

// buildQueryStringRepeated builds a URL query string like buildQueryString, and also sends each non-empty value in
// repeated as its own key, so a key such as "search" appears once per value.
func buildQueryStringRepeated(params map[string]string, repeated map[string][]string) string {
	q := url.Values{}
	for k, v := range params {
		if v != "" {
			q.Set(k, v)
		}
	}
	for k, values := range repeated {
		for _, v := range values {
			if v != "" {
				q.Add(k, v)
			}
		}
	}
	encoded := q.Encode()
	if encoded == "" {
		return ""
	}
	return "?" + encoded
}

// boolQueryValue formats an optional flag for buildQueryString: "true" or "false" when set, empty (left out) when nil.
func boolQueryValue(value *bool) string {
	if value == nil {
		return ""
	}
	return strconv.FormatBool(*value)
}

// doJSON performs a JSON API request and returns the standardized Response.
func (c *Client) doJSON(ctx context.Context, method, path string, body interface{}, opts *RequestOptions) (*Response, error) {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	c.setAuth(req, opts)

	return c.executeRequest(req)
}

// doMultipart performs a multipart form-data request and returns the standardized Response.
func (c *Client) doMultipart(ctx context.Context, method, path string, writeForm func(w *multipart.Writer) error, opts *RequestOptions) (*Response, error) {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	if err := writeForm(writer); err != nil {
		return nil, fmt.Errorf("failed to write multipart form: %w", err)
	}
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("failed to close multipart writer: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, &buf)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
	c.setAuth(req, opts)

	return c.executeRequest(req)
}

// setAuth sets the Authorization header on a request.
func (c *Client) setAuth(req *http.Request, opts *RequestOptions) {
	token := c.apiKey
	if opts != nil {
		if opts.Token != "" {
			token = opts.Token
		}
		for k, v := range opts.Headers {
			req.Header.Set(k, v)
		}
		if opts.IdempotencyKey != "" {
			req.Header.Set("Idempotency-Key", opts.IdempotencyKey)
		}
	}
	req.Header.Set("Authorization", "Bearer "+token)
}

// executeRequest sends the request and parses the response into a standardized Response.
func (c *Client) executeRequest(req *http.Request) (*Response, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return NewResponse(true, resp.StatusCode, WithData(json.RawMessage(respBody))), nil
	}

	// Try to extract error message from response body
	errMsg := string(respBody)
	var errResp struct {
		Message string          `json:"message"`
		Details json.RawMessage `json:"details"`
	}
	unmarshalErr := json.Unmarshal(respBody, &errResp)
	if unmarshalErr == nil && errResp.Message != "" {
		errMsg = errResp.Message
	}
	var details json.RawMessage
	if unmarshalErr == nil {
		details = errResp.Details
	}

	return NewResponse(false, resp.StatusCode, WithError(errMsg), WithDetails(details)), nil
}
