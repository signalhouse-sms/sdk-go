package signalhouse

import (
	"context"
	"reflect"
	"testing"
)

func TestAgentPauseExpectedSubgroup(t *testing.T) {
	server, last := newCaptureServer(t)
	client, err := NewClient(Config{APIKey: "test", BaseURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	const path = "/agent/pauses/sms/14195550100/19185550111"
	owner, empty := "S0000001", ""
	pause := func(data PauseAgentConversationData) (*Response, error) {
		return client.Agents.PauseAgentConversation(context.Background(), PauseAgentConversationParams{Channel: "sms", EndpointValue: "14195550100", ContactIdentifier: "19185550111", PauseData: data}, nil)
	}
	resume := func(expectedSubgroupID *string) (*Response, error) {
		return client.Agents.ResumeAgentConversation(context.Background(), ResumeAgentConversationParams{Channel: "sms", EndpointValue: "14195550100", ContactIdentifier: "19185550111", ExpectedSubgroupID: expectedSubgroupID}, nil)
	}
	cases := []struct {
		name   string
		call   func() (*Response, error)
		method string
		uri    string
		body   map[string]interface{}
	}{
		{"pause sends it in the body",
			func() (*Response, error) {
				return pause(PauseAgentConversationData{Reason: "human_reply", ExpectedSubgroupID: &owner})
			},
			"PUT", path, map[string]interface{}{"reason": "human_reply", "expectedSubgroupId": owner}},
		{"pause omits it when nil",
			func() (*Response, error) { return pause(PauseAgentConversationData{}) },
			"PUT", path, map[string]interface{}{}},
		{"pause sends an empty one, so the API refuses it",
			func() (*Response, error) { return pause(PauseAgentConversationData{ExpectedSubgroupID: &empty}) },
			"PUT", path, map[string]interface{}{"expectedSubgroupId": ""}},
		{"resume sends it in the query",
			func() (*Response, error) { return resume(&owner) },
			"DELETE", path + "?expectedSubgroupId=S0000001", nil},
		{"resume omits it when nil",
			func() (*Response, error) { return resume(nil) },
			"DELETE", path, nil},
		{"resume sends an empty one, so the API refuses it",
			func() (*Response, error) { return resume(&empty) },
			"DELETE", path + "?expectedSubgroupId=", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := c.call(); err != nil {
				t.Fatal(err)
			}
			if last.method != c.method || last.uri != c.uri {
				t.Fatalf("got %s %s, want %s %s", last.method, last.uri, c.method, c.uri)
			}
			if !reflect.DeepEqual(last.body, c.body) {
				t.Fatalf("body %v, want %v", last.body, c.body)
			}
		})
	}
}
