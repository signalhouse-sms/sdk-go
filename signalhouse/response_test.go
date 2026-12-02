package signalhouse

import (
	"encoding/json"
	"testing"
)

func TestNewResponseWithoutOptions(t *testing.T) {
	resp := NewResponse(true, 204)
	if !resp.Success || resp.Status != 204 || resp.Data != nil || resp.Error != "" || resp.Details != nil {
		t.Fatalf("NewResponse(true, 204) = %+v", resp)
	}
}

func TestNewResponseSuccessWithData(t *testing.T) {
	resp := NewResponse(true, 200, WithData(json.RawMessage(`{"id":"B1"}`)))
	if !resp.Success || resp.Status != 200 || string(resp.Data) != `{"id":"B1"}` || resp.Error != "" || resp.Details != nil {
		t.Fatalf("NewResponse success = %+v", resp)
	}
}

func TestNewResponseFailureWithErrorAndDetails(t *testing.T) {
	resp := NewResponse(false, 429,
		WithError("Connector cap exceeded"),
		WithDetails(json.RawMessage(`{"code":"CONNECTOR_CAP_EXCEEDED","retryAfterSeconds":30}`)))
	if resp.Success || resp.Status != 429 || resp.Data != nil || resp.Error != "Connector cap exceeded" {
		t.Fatalf("NewResponse failure = %+v", resp)
	}
	var details struct {
		Code              string `json:"code"`
		RetryAfterSeconds int    `json:"retryAfterSeconds"`
	}
	if err := json.Unmarshal(resp.Details, &details); err != nil || details.Code != "CONNECTOR_CAP_EXCEEDED" || details.RetryAfterSeconds != 30 {
		t.Fatalf("details = %s (%v)", resp.Details, err)
	}
}

func TestNewResponseAppliesOptionsInOrder(t *testing.T) {
	resp := NewResponse(false, 400, WithError("first"), WithError("second"))
	if resp.Error != "second" {
		t.Fatalf("Error = %q, want the last option's value", resp.Error)
	}
}
