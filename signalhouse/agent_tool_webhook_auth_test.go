package signalhouse

import (
	"context"
	"reflect"
	"testing"
)

func TestUpdateAgentToolWebhookAuth(t *testing.T) {
	server, last := newCaptureServer(t)
	client, err := NewClient(Config{APIKey: "test", BaseURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	webhookURL := "https://new.example.com/hook"
	auth := map[string]interface{}{"signingSecret": "s3cret"}
	cases := []struct {
		name string
		data UpdateAgentToolData
		body map[string]interface{}
	}{
		{"omits it when nil",
			UpdateAgentToolData{WebhookURL: &webhookURL},
			map[string]interface{}{"webhookUrl": webhookURL}},
		{"sends the credentials",
			UpdateAgentToolData{WebhookURL: &webhookURL, WebhookAuth: auth},
			map[string]interface{}{"webhookUrl": webhookURL, "webhookAuth": auth}},
		{"sends null to remove the credentials",
			UpdateAgentToolData{WebhookURL: &webhookURL, ClearWebhookAuth: true},
			map[string]interface{}{"webhookUrl": webhookURL, "webhookAuth": nil}},
		{"sends null when both are set",
			UpdateAgentToolData{WebhookAuth: auth, ClearWebhookAuth: true},
			map[string]interface{}{"webhookAuth": nil}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := client.Agents.UpdateAgentTool(context.Background(), UpdateAgentToolParams{ID: "AGT0000001", UpdateData: tc.data}, nil); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(last.body, tc.body) {
				t.Fatalf("body = %v, want %v", last.body, tc.body)
			}
		})
	}
}
