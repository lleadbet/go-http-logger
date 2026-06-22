package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandleRequestReturnsEmptyDataForAnyPath(t *testing.T) {
	resetResponseStatus(t)

	req := httptest.NewRequest(http.MethodGet, "/anything/here?foo=bar", nil)
	rr := httptest.NewRecorder()

	handleRequest(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	var got responsePayload
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if got.Data == nil {
		t.Fatal("expected data to be an empty array, got nil")
	}
	if len(got.Data) != 0 {
		t.Fatalf("expected empty data array, got %d entries", len(got.Data))
	}
}

func TestHandleRequestAcceptsPostBody(t *testing.T) {
	resetResponseStatus(t)

	req := httptest.NewRequest(http.MethodPost, "/submit", strings.NewReader(`{"hello":"world"}`))
	rr := httptest.NewRecorder()

	handleRequest(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}
}

func TestHandleRequestCanSetResponseStatus(t *testing.T) {
	resetResponseStatus(t)

	setReq := httptest.NewRequest(http.MethodPost, "/status/set", strings.NewReader(`{"status":400}`))
	setRR := httptest.NewRecorder()

	handleRequest(setRR, setReq)

	if setRR.Code != http.StatusOK {
		t.Fatalf("expected status setter to return %d, got %d", http.StatusOK, setRR.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/anything", nil)
	rr := httptest.NewRecorder()

	handleRequest(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected configured status %d, got %d", http.StatusBadRequest, rr.Code)
	}

	var got responsePayload
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Data == nil || len(got.Data) != 0 {
		t.Fatalf("expected empty data array, got %#v", got.Data)
	}
}

func TestHandleRequestRejectsInvalidStatus(t *testing.T) {
	resetResponseStatus(t)

	req := httptest.NewRequest(http.MethodPost, "/status/set", strings.NewReader(`{"status":99}`))
	rr := httptest.NewRecorder()

	handleRequest(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestHandleRequestRejectsUnsupportedMethods(t *testing.T) {
	resetResponseStatus(t)

	req := httptest.NewRequest(http.MethodPut, "/submit", nil)
	rr := httptest.NewRecorder()

	handleRequest(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, rr.Code)
	}
}

func resetResponseStatus(t *testing.T) {
	t.Helper()

	responseStatusCode.Store(http.StatusOK)
	t.Cleanup(func() {
		responseStatusCode.Store(http.StatusOK)
	})
}
