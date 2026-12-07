package signalhouse

import (
	"context"
	"encoding/json"
	"net/url"
)

// VoiceWebhooksService handles voice webhook API calls — the endpoints the
// Voice service sends call, recording and conference events to.
//
// Events cover every call on the account, however the number is routed
// (softphone, forwarding, call flows, programmable call control). Each delivery
// is signed exactly like the messaging API's webhooks: X-SignalHouse-Signature
// is the hex HMAC-SHA256 of "<X-SignalHouse-Timestamp>.<raw body>", keyed with
// the endpoint's signing secret. Wraps the Voice service's
// /voice/api/v1/webhooks surface. Access via client.Voice.Webhooks.
type VoiceWebhooksService struct {
	client *Client
}

// VoiceWebhookEndpointParams is the body for CreateEndpoint. Name, URL and
// EventTypes are required.
type VoiceWebhookEndpointParams struct {
	// Name is a label for the endpoint, 1-255 characters.
	Name string `json:"name"`
	// URL is where to send events: a public http(s) URL.
	URL string `json:"url"`
	// FailoverURL is tried when URL doesn't accept an event; a delivery there
	// counts as delivered.
	FailoverURL string `json:"failoverUrl,omitempty"`
	// EventTypes are the events to send, e.g. "call.completed", "call.missed",
	// "recording.ready". Call events: call.ringing, call.answered,
	// call.completed, call.failed, call.busy, call.no_answer, call.canceled,
	// call.missed. Also gather.ended, recording.ready, recording.completed,
	// transcription.completed, conference.created,
	// conference.participant.joined, conference.participant.left,
	// conference.ended.
	EventTypes []string `json:"eventTypes"`
	// TimeoutSeconds is how long to wait for a response (1-60, default 30; at
	// most 10 are used per attempt). Zero leaves it unset.
	TimeoutSeconds int `json:"timeoutSeconds,omitempty"`
}

// VoiceWebhookEndpointUpdateParams is the body for UpdateEndpoint. Every field
// is optional; only the fields set change.
type VoiceWebhookEndpointUpdateParams struct {
	// Name is a new label.
	Name string
	// URL is a new URL.
	URL string
	// FailoverURL is a new failover URL.
	FailoverURL string
	// ClearFailoverURL sends failoverUrl: null to remove the failover URL; it
	// overrides FailoverURL.
	ClearFailoverURL bool
	// EventTypes are the events to send (replaces the list); nil keeps it.
	EventTypes []string
	// Enabled set to false stops deliveries without deleting the endpoint.
	Enabled *bool
	// TimeoutSeconds is how long to wait for a response (1-60). Zero leaves it
	// unchanged.
	TimeoutSeconds int
}

// MarshalJSON encodes the update body with the camelCase keys the Voice
// service expects, leaving out every unset field and writing an explicit null
// for failoverUrl when ClearFailoverURL is set.
func (p VoiceWebhookEndpointUpdateParams) MarshalJSON() ([]byte, error) {
	body := map[string]interface{}{}
	if p.Name != "" {
		body["name"] = p.Name
	}
	if p.URL != "" {
		body["url"] = p.URL
	}
	if p.ClearFailoverURL {
		body["failoverUrl"] = nil
	} else if p.FailoverURL != "" {
		body["failoverUrl"] = p.FailoverURL
	}
	if p.EventTypes != nil {
		body["eventTypes"] = p.EventTypes
	}
	if p.Enabled != nil {
		body["enabled"] = *p.Enabled
	}
	if p.TimeoutSeconds != 0 {
		body["timeoutSeconds"] = p.TimeoutSeconds
	}
	return json.Marshal(body)
}

// ListVoiceWebhookDeliveriesParams filters ListDeliveries. All fields are
// optional; Page and Limit are strings to match this SDK's query-param
// convention.
type ListVoiceWebhookDeliveriesParams struct {
	// EndpointID returns only deliveries to this endpoint. Sent as endpoint_id.
	EndpointID string
	// EventID returns only attempts for this event (the meta.event_id of a
	// delivery). Sent as event_id.
	EventID string
	// Page is the page number (1-indexed) as a string. Defaults server-side to "1".
	Page string
	// Limit is the page size (1-100) as a string. Defaults server-side to "20".
	Limit string
}

// emptyVoiceWebhookBody is sent where a webhook endpoint takes no input. The
// client always declares JSON, and the Voice service rejects a JSON request
// with no body.
var emptyVoiceWebhookBody = map[string]interface{}{}

// CreateEndpoint registers an endpoint. The response includes its signing
// secret, shown only here and on RotateEndpointSecret.
// Returns { success, data: { id, name, url, failoverUrl, eventTypes, enabled,
// timeoutSeconds, signingSecret, createdAt, updatedAt } } (201).
// POST /voice/api/v1/webhooks/endpoints
func (s *VoiceWebhooksService) CreateEndpoint(ctx context.Context, params VoiceWebhookEndpointParams, opts *RequestOptions) (*Response, error) {
	if err := require(map[string]string{"name": params.Name, "url": params.URL}); err != nil {
		return nil, err
	}
	return s.client.doJSON(ctx, "POST", "/voice/api/v1/webhooks/endpoints", params, opts)
}

// ListEndpoints returns the account's endpoints (without signing secrets).
// Returns { success, data: [{ id, name, url, failoverUrl, eventTypes, enabled,
// timeoutSeconds, deliveryCount, createdAt, updatedAt }] }.
// GET /voice/api/v1/webhooks/endpoints
func (s *VoiceWebhooksService) ListEndpoints(ctx context.Context, opts *RequestOptions) (*Response, error) {
	return s.client.doJSON(ctx, "GET", "/voice/api/v1/webhooks/endpoints", nil, opts)
}

// GetEndpoint returns one endpoint and its 20 most recent delivery attempts
// (without its signing secret).
// Returns { success, data: { ...endpoint, deliveries: [{ id, eventId, attempt,
// responseStatus, deliveredAt }] } }.
// GET /voice/api/v1/webhooks/endpoints/:id
func (s *VoiceWebhooksService) GetEndpoint(ctx context.Context, id string, opts *RequestOptions) (*Response, error) {
	if err := require(map[string]string{"id": id}); err != nil {
		return nil, err
	}
	return s.client.doJSON(ctx, "GET", "/voice/api/v1/webhooks/endpoints/"+url.PathEscape(id), nil, opts)
}

// UpdateEndpoint changes an endpoint. Only the fields given change.
// Returns { success, data: { ...endpoint } }.
// PUT /voice/api/v1/webhooks/endpoints/:id
func (s *VoiceWebhooksService) UpdateEndpoint(ctx context.Context, id string, params VoiceWebhookEndpointUpdateParams, opts *RequestOptions) (*Response, error) {
	if err := require(map[string]string{"id": id}); err != nil {
		return nil, err
	}
	return s.client.doJSON(ctx, "PUT", "/voice/api/v1/webhooks/endpoints/"+url.PathEscape(id), params, opts)
}

// DeleteEndpoint deletes an endpoint and its delivery history.
// Returns { success, data: { deleted: true } }.
// DELETE /voice/api/v1/webhooks/endpoints/:id
func (s *VoiceWebhooksService) DeleteEndpoint(ctx context.Context, id string, opts *RequestOptions) (*Response, error) {
	if err := require(map[string]string{"id": id}); err != nil {
		return nil, err
	}
	return s.client.doJSON(ctx, "DELETE", "/voice/api/v1/webhooks/endpoints/"+url.PathEscape(id), nil, opts)
}

// RotateEndpointSecret replaces an endpoint's signing secret. The old secret
// stops working immediately. Sends an empty JSON body.
// Returns { success, data: { id, name, signingSecret } }.
// POST /voice/api/v1/webhooks/endpoints/:id/rotate-secret
func (s *VoiceWebhooksService) RotateEndpointSecret(ctx context.Context, id string, opts *RequestOptions) (*Response, error) {
	if err := require(map[string]string{"id": id}); err != nil {
		return nil, err
	}
	return s.client.doJSON(ctx, "POST", "/voice/api/v1/webhooks/endpoints/"+url.PathEscape(id)+"/rotate-secret", emptyVoiceWebhookBody, opts)
}

// ListDeliveries returns delivery attempts, newest first: the request sent and
// the response received. Filters are sent as the snake_case query parameters
// endpoint_id, event_id, page and limit; unset ones are left out.
// Returns { success, data: [{ id, webhookEndpointId, eventId, attempt,
// requestHeaders, requestBody, responseStatus, responseBody, deliveredAt,
// webhookEndpoint }], page, limit, total }.
// GET /voice/api/v1/webhooks/deliveries
func (s *VoiceWebhooksService) ListDeliveries(ctx context.Context, params ListVoiceWebhookDeliveriesParams, opts *RequestOptions) (*Response, error) {
	qs := buildQueryString(map[string]string{
		"endpoint_id": params.EndpointID,
		"event_id":    params.EventID,
		"page":        params.Page,
		"limit":       params.Limit,
	})
	return s.client.doJSON(ctx, "GET", "/voice/api/v1/webhooks/deliveries"+qs, nil, opts)
}
