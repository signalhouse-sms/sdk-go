package signalhouse

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

func TestVoiceWebhookEndpointRequests(t *testing.T) {
	server, last := newCaptureServer(t)
	client, err := NewClient(Config{APIKey: "test", BaseURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	webhooks := client.Voice.Webhooks
	const id = "11111111-1111-4111-8111-111111111111"
	const base = "/voice/api/v1/webhooks/endpoints"
	disabled := false
	endpoint := VoiceWebhookEndpointParams{
		Name:       "Call log",
		URL:        "https://hooks.example.com/voice",
		EventTypes: []string{"call.completed", "call.missed"},
	}
	// body is the JSON the server decoded, re-marshaled with sorted keys: "null" when the
	// request had none.
	cases := []struct {
		name   string
		method string
		uri    string
		body   string
		call   func() (*Response, error)
	}{
		{"CreateEndpoint", "POST", base, `{"eventTypes":["call.completed","call.missed"],"name":"Call log","url":"https://hooks.example.com/voice"}`, func() (*Response, error) {
			return webhooks.CreateEndpoint(ctx, endpoint, nil)
		}},
		{"CreateEndpoint with every field", "POST", base, `{"eventTypes":["recording.ready"],"failoverUrl":"https://backup.example.com/voice","name":"Recordings","timeoutSeconds":15,"url":"https://hooks.example.com/voice"}`, func() (*Response, error) {
			return webhooks.CreateEndpoint(ctx, VoiceWebhookEndpointParams{
				Name:           "Recordings",
				URL:            "https://hooks.example.com/voice",
				FailoverURL:    "https://backup.example.com/voice",
				EventTypes:     []string{"recording.ready"},
				TimeoutSeconds: 15,
			}, nil)
		}},
		{"ListEndpoints", "GET", base, "null", func() (*Response, error) {
			return webhooks.ListEndpoints(ctx, nil)
		}},
		{"GetEndpoint", "GET", base + "/" + id, "null", func() (*Response, error) {
			return webhooks.GetEndpoint(ctx, id, nil)
		}},
		{"GetEndpoint encodes the id", "GET", base + "/a%2Fb", "null", func() (*Response, error) {
			return webhooks.GetEndpoint(ctx, "a/b", nil)
		}},
		{"UpdateEndpoint sends only the fields set", "PUT", base + "/" + id, `{"enabled":false}`, func() (*Response, error) {
			return webhooks.UpdateEndpoint(ctx, id, VoiceWebhookEndpointUpdateParams{Enabled: &disabled}, nil)
		}},
		{"UpdateEndpoint clears the failover URL", "PUT", base + "/" + id, `{"eventTypes":["call.completed"],"failoverUrl":null,"timeoutSeconds":20}`, func() (*Response, error) {
			return webhooks.UpdateEndpoint(ctx, id, VoiceWebhookEndpointUpdateParams{
				FailoverURL:      "https://ignored.example.com",
				ClearFailoverURL: true,
				EventTypes:       []string{"call.completed"},
				TimeoutSeconds:   20,
			}, nil)
		}},
		{"RotateEndpointSecret sends an empty JSON body", "POST", base + "/" + id + "/rotate-secret", "{}", func() (*Response, error) {
			return webhooks.RotateEndpointSecret(ctx, id, nil)
		}},
		{"DeleteEndpoint", "DELETE", base + "/" + id, "null", func() (*Response, error) {
			return webhooks.DeleteEndpoint(ctx, id, nil)
		}},
	}
	for _, c := range cases {
		if _, err := c.call(); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		body, _ := json.Marshal(last.body)
		if last.method != c.method || last.uri != c.uri || string(body) != c.body {
			t.Errorf("%s: got %s %s %s, want %s %s %s", c.name, last.method, last.uri, body, c.method, c.uri, c.body)
		}
	}
}

func TestVoiceWebhookDeliveriesQuery(t *testing.T) {
	server, last := newCaptureServer(t)
	client, err := NewClient(Config{APIKey: "test", BaseURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	const id = "11111111-1111-4111-8111-111111111111"
	const base = "/voice/api/v1/webhooks/deliveries"
	cases := []struct {
		name   string
		uri    string
		params ListVoiceWebhookDeliveriesParams
	}{
		{"no filters", base, ListVoiceWebhookDeliveriesParams{}},
		// buildQueryString sorts the keys.
		{"every filter as snake_case", base + "?endpoint_id=" + id + "&event_id=evt-1&limit=50&page=2", ListVoiceWebhookDeliveriesParams{
			EndpointID: id,
			EventID:    "evt-1",
			Page:       "2",
			Limit:      "50",
		}},
	}
	for _, c := range cases {
		if _, err := client.Voice.Webhooks.ListDeliveries(ctx, c.params, nil); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if last.method != "GET" || last.uri != c.uri {
			t.Errorf("%s: got %s %s, want GET %s", c.name, last.method, last.uri, c.uri)
		}
	}
}

func TestVoiceWebhookRequiredInputs(t *testing.T) {
	client, err := NewClient(Config{APIKey: "test", BaseURL: "http://127.0.0.1:1"})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	webhooks := client.Voice.Webhooks
	checks := []struct {
		name string
		call func() (*Response, error)
	}{
		{"CreateEndpoint without a name", func() (*Response, error) {
			return webhooks.CreateEndpoint(ctx, VoiceWebhookEndpointParams{URL: "https://hooks.example.com/voice"}, nil)
		}},
		{"CreateEndpoint without a url", func() (*Response, error) {
			return webhooks.CreateEndpoint(ctx, VoiceWebhookEndpointParams{Name: "Call log"}, nil)
		}},
		{"GetEndpoint without an id", func() (*Response, error) {
			return webhooks.GetEndpoint(ctx, "", nil)
		}},
		{"UpdateEndpoint without an id", func() (*Response, error) {
			return webhooks.UpdateEndpoint(ctx, "", VoiceWebhookEndpointUpdateParams{Name: "Renamed"}, nil)
		}},
		{"DeleteEndpoint without an id", func() (*Response, error) {
			return webhooks.DeleteEndpoint(ctx, "", nil)
		}},
		{"RotateEndpointSecret without an id", func() (*Response, error) {
			return webhooks.RotateEndpointSecret(ctx, "", nil)
		}},
	}
	for _, c := range checks {
		var validation *ValidationError
		if _, err := c.call(); !errors.As(err, &validation) {
			t.Errorf("%s: got %v, want a ValidationError before sending", c.name, err)
		}
	}
}
