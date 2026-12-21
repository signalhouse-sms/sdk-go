package signalhouse

import (
	"context"
	"reflect"
	"testing"
)

func TestAgentReplyHours(t *testing.T) {
	server, last := newCaptureServer(t)
	client, err := NewClient(Config{APIKey: "test", BaseURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		data UpsertAgentChannelSettingData
		body map[string]interface{}
	}{
		{"omits it when nil", UpsertAgentChannelSettingData{}, map[string]interface{}{}},
		{"sends the hours",
			UpsertAgentChannelSettingData{ReplyHours: &AgentReplyHours{Start: "09:00", End: "17:00", Days: []string{"monday"}}},
			map[string]interface{}{"replyHours": map[string]interface{}{"start": "09:00", "end": "17:00", "days": []interface{}{"monday"}}}},
		{"sends null for the zero value",
			UpsertAgentChannelSettingData{ReplyHours: &AgentReplyHours{}},
			map[string]interface{}{"replyHours": nil}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := client.Agents.UpsertAgentChannelSetting(context.Background(), UpsertAgentChannelSettingParams{AgentProfileID: "AGP0000001", Channel: "sms", SettingData: tc.data}, nil); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(last.body, tc.body) {
				t.Fatalf("body = %v, want %v", last.body, tc.body)
			}
		})
	}
}
