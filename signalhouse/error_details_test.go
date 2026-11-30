package signalhouse

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// errorDetailsResponse sends one request to a server that answers with the given status and body.
func errorDetailsResponse(t *testing.T, status int, body string) *Response {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	client, err := NewClient(Config{APIKey: "test", BaseURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(context.Background(), "GET", server.URL+"/x", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.executeRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestErrorDetails(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		code   string
		retry  float64
	}{
		{"429 cap exceeded", 429, `{"error":"Connector cap exceeded","details":{"code":"CONNECTOR_CAP_EXCEEDED","cap":"hourly","limit":100,"retryAfterSeconds":1800}}`, "CONNECTOR_CAP_EXCEEDED", 1800},
		{"503 cap unavailable", 503, `{"error":"Cap check unavailable","details":{"code":"CONNECTOR_CAP_UNAVAILABLE","retryAfterSeconds":30}}`, "CONNECTOR_CAP_UNAVAILABLE", 30},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := errorDetailsResponse(t, c.status, c.body)
			if resp.Success || resp.Status != c.status {
				t.Fatalf("envelope: %+v", resp)
			}
			if resp.Error != c.body {
				t.Fatalf("error string must stay the raw body, got %q", resp.Error)
			}
			var details map[string]any
			if err := json.Unmarshal(resp.Details, &details); err != nil {
				t.Fatal(err)
			}
			if details["code"] != c.code || details["retryAfterSeconds"] != c.retry {
				t.Fatalf("details: %v", details)
			}
		})
	}

	resp := errorDetailsResponse(t, 400, `{"error":"Bad thing"}`)
	if resp.Error != `{"error":"Bad thing"}` || resp.Details != nil {
		t.Fatalf("no-details body: %+v", resp)
	}
}
