package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandleRequestReturnsEmptyDataForAnyPath(t *testing.T) {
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
	req := httptest.NewRequest(http.MethodPost, "/submit", strings.NewReader(`{"hello":"world"}`))
	rr := httptest.NewRecorder()

	handleRequest(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}
}

func TestHandleRequestRejectsUnsupportedMethods(t *testing.T) {
	req := httptest.NewRequest(http.MethodPut, "/submit", nil)
	rr := httptest.NewRecorder()

	handleRequest(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, rr.Code)
	}
}
