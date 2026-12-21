package signalhouse

import (
	"context"
	"testing"
)

// TestCnpCampaignTransport checks the method, path and query the customer CNP campaign list sends.
func TestCnpCampaignTransport(t *testing.T) {
	server, last := newCaptureServer(t)
	client, err := NewClient(Config{APIKey: testKey, BaseURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	calls := []struct {
		name   string
		method string
		uri    string
		call   func() (*Response, error)
	}{
		{"GetGroupCnpCampaigns with paging", "GET", "/campaign/cnp/group/G0000001?limit=50&page=2", func() (*Response, error) {
			return client.Campaigns.GetGroupCnpCampaigns(ctx, GetGroupCnpCampaignsParams{GroupID: "G0000001", Page: "2", Limit: "50"}, nil)
		}},
		{"GetGroupCnpCampaigns without paging", "GET", "/campaign/cnp/group/G%2F1", func() (*Response, error) {
			return client.Campaigns.GetGroupCnpCampaigns(ctx, GetGroupCnpCampaignsParams{GroupID: "G/1"}, nil)
		}},
	}
	for _, c := range calls {
		if _, err := c.call(); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if last.method != c.method || last.uri != c.uri {
			t.Errorf("%s: sent %s %s, want %s %s", c.name, last.method, last.uri, c.method, c.uri)
		}
		if last.body != nil {
			t.Errorf("%s: body %v, want none", c.name, last.body)
		}
	}
}

// TestCnpCampaignRequiredInputs checks that a missing group fails before any request is sent.
func TestCnpCampaignRequiredInputs(t *testing.T) {
	client, err := NewClient(Config{APIKey: testKey, BaseURL: "http://127.0.0.1:1"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Campaigns.GetGroupCnpCampaigns(context.Background(), GetGroupCnpCampaignsParams{}, nil)
	if validation, ok := err.(*ValidationError); !ok || validation.Field != "groupId" {
		t.Errorf("groupId: got %v", err)
	}
}
