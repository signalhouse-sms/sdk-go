package signalhouse

import (
	"context"
	"net/url"
	"reflect"
	"testing"
)

func TestInsightReportQuery(t *testing.T) {
	server, last := newCaptureServer(t)
	client, err := NewClient(Config{APIKey: "test", BaseURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	if _, err := client.Insights.GetInsightReport(ctx, GetInsightReportParams{GroupID: "G0000001", Level: "campaign", ID: "CABC123", WindowDays: "30"}, &RequestOptions{Token: "session"}); err != nil {
		t.Fatal(err)
	}
	if last.method != "GET" || last.uri != "/insights?groupId=G0000001&id=CABC123&level=campaign&windowDays=30" {
		t.Fatalf("report contract: %s %s", last.method, last.uri)
	}
	if got := last.header.Get("Authorization"); got != "Bearer session" {
		t.Fatalf("Authorization = %q, want the request token", got)
	}

	if _, err := client.Insights.GetInsightReport(ctx, GetInsightReportParams{GroupID: "G0000001", Level: "account"}, nil); err != nil {
		t.Fatal(err)
	}
	if last.uri != "/insights?groupId=G0000001&level=account" {
		t.Fatalf("account report uri = %s", last.uri)
	}

	if _, err := client.Insights.GetInsightReport(ctx, GetInsightReportParams{GroupID: "G0000001", Level: "account", WindowDays: "7", StartDate: "2026-12-01", EndDate: "2026-12-07", DateBounds: "day"}, nil); err != nil {
		t.Fatal(err)
	}
	if last.uri != "/insights?dateBounds=day&endDate=2026-12-07&groupId=G0000001&level=account&startDate=2026-12-01&windowDays=7" {
		t.Fatalf("dated report uri = %s", last.uri)
	}

	*last = captured{}
	_, err = client.Insights.GetInsightReport(ctx, GetInsightReportParams{GroupID: "G0000001"}, nil)
	if validation, ok := err.(*ValidationError); !ok || validation.Field != "level" {
		t.Fatalf("got %v, want a missing level error", err)
	}
	if last.method != "" {
		t.Fatalf("request sent: %s %s", last.method, last.uri)
	}
}

func TestReplyInsightsQuery(t *testing.T) {
	server, last := newCaptureServer(t)
	client, err := NewClient(Config{APIKey: "test", BaseURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	params := GetReplyInsightsParams{
		GroupID:     "G0000001",
		StartDate:   "2026-12-01",
		EndDate:     "2026-12-07",
		DateBounds:  "exact",
		SubgroupID:  "S0000001",
		BrandID:     "BABC123",
		CampaignID:  "CABC123,CDEF456",
		PhoneNumber: "+15555550100",
		Carrier:     []string{"AT&T Wireless", "Carrier, Inc."},
		Channel:     "tenDLC,tollFree",
		Region:      "US",
	}
	if _, err := client.Insights.GetReplyInsights(context.Background(), params, nil); err != nil {
		t.Fatal(err)
	}
	parsed, err := url.ParseRequestURI(last.uri)
	if err != nil {
		t.Fatal(err)
	}
	if last.method != "GET" || parsed.Path != "/insights/replies" {
		t.Fatalf("replies contract: %s %s", last.method, last.uri)
	}
	want := url.Values{
		"groupId":     {"G0000001"},
		"startDate":   {"2026-12-01"},
		"endDate":     {"2026-12-07"},
		"dateBounds":  {"exact"},
		"subgroupId":  {"S0000001"},
		"brandId":     {"BABC123"},
		"campaignId":  {"CABC123,CDEF456"},
		"phoneNumber": {"+15555550100"},
		"carrier":     {"AT&T Wireless", "Carrier, Inc."},
		"channel":     {"tenDLC,tollFree"},
		"region":      {"US"},
	}
	if got := parsed.Query(); !reflect.DeepEqual(got, want) {
		t.Fatalf("replies query = %v, want %v", got, want)
	}
}

func TestMessageInsightQuery(t *testing.T) {
	server, last := newCaptureServer(t)
	client, err := NewClient(Config{APIKey: "test", BaseURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	if _, err := client.Insights.GetMessageInsight(ctx, GetMessageInsightParams{GroupID: "G0000001", ID: "6750f1c2a1b2c3d4e5f60718"}, nil); err != nil {
		t.Fatal(err)
	}
	if last.method != "GET" || last.uri != "/insights/message?groupId=G0000001&id=6750f1c2a1b2c3d4e5f60718" {
		t.Fatalf("message contract: %s %s", last.method, last.uri)
	}

	*last = captured{}
	_, err = client.Insights.GetMessageInsight(ctx, GetMessageInsightParams{GroupID: "G0000001"}, nil)
	if validation, ok := err.(*ValidationError); !ok || validation.Field != "id" {
		t.Fatalf("got %v, want a missing id error", err)
	}
	if last.method != "" {
		t.Fatalf("request sent: %s %s", last.method, last.uri)
	}
}

func TestVoiceInsightsQuery(t *testing.T) {
	server, last := newCaptureServer(t)
	client, err := NewClient(Config{APIKey: "test", BaseURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	if _, err := client.Insights.GetVoiceInsights(ctx, GetVoiceInsightsParams{
		GroupID:           "G0000001",
		StartDate:         "2026-12-08",
		EndDate:           "2026-12-14",
		PreviousStartDate: "2026-12-01",
		PreviousEndDate:   "2026-12-07",
		Direction:         "OUTBOUND",
		CallSource:        "AI_VOICE,WEBRTC",
		SubgroupID:        "S0000001",
		Number:            "+15555550100",
		Carrier:           "AT&T Wireless",
	}, nil); err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(last.uri)
	if err != nil {
		t.Fatal(err)
	}
	if last.method != "GET" || parsed.Path != "/insights/voice" {
		t.Fatalf("voice contract: %s %s", last.method, last.uri)
	}
	want := url.Values{
		"groupId":           {"G0000001"},
		"startDate":         {"2026-12-08"},
		"endDate":           {"2026-12-14"},
		"previousStartDate": {"2026-12-01"},
		"previousEndDate":   {"2026-12-07"},
		"direction":         {"OUTBOUND"},
		"callSource":        {"AI_VOICE,WEBRTC"},
		"subgroupId":        {"S0000001"},
		"number":            {"+15555550100"},
		"carrier":           {"AT&T Wireless"},
	}
	if got := parsed.Query(); !reflect.DeepEqual(got, want) {
		t.Fatalf("voice query = %v, want %v", got, want)
	}
}
