package signalhouse

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMaxQueueSecondsOnTheWireOnlyWhenSet(t *testing.T) {
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body = string(raw)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()
	client, err := NewClient(Config{APIKey: "test", BaseURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	to := []string{"15550000002"}

	for _, seconds := range []int{120, 0} {
		check := func(name, want string, err error) {
			if err != nil {
				t.Fatal(err)
			}
			if seconds == 0 && strings.Contains(body, "maxQueueSeconds") {
				t.Fatalf("%s: unset limit was sent: %s", name, body)
			}
			if seconds != 0 && !strings.Contains(body, want) {
				t.Fatalf("%s: missing %q in %s", name, want, body)
			}
		}
		_, err = client.Messages.SendSMS(ctx, SendSMSParams{SenderPhoneNumber: "15550000001", RecipientPhoneNumbers: to, MessageBody: "hi", MaxQueueSeconds: seconds}, nil)
		check("SMS", `"maxQueueSeconds":120`, err)
		_, err = client.Messages.SendMMS(ctx, SendMMSParams{SenderPhoneNumber: "15550000001", RecipientPhoneNumbers: to, MaxQueueSeconds: seconds}, nil)
		check("MMS", "name=\"maxQueueSeconds\"\r\n\r\n120\r\n", err)
		_, err = client.Messages.SendGroupMessage(ctx, SendGroupMessageParams{SenderPhoneNumber: "15550000001", RecipientPhoneNumbers: to, MaxQueueSeconds: seconds}, nil)
		check("group", "name=\"maxQueueSeconds\"\r\n\r\n120\r\n", err)
	}
}
