package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const maxLoggedBodyBytes int64 = 1 << 20 // 1 MiB

type responsePayload struct {
	Data []any `json:"data"`
}

type requestLog struct {
	Timestamp     string              `json:"timestamp"`
	Method        string              `json:"method"`
	Path          string              `json:"path"`
	RawQuery      string              `json:"raw_query,omitempty"`
	Query         map[string][]string `json:"query,omitempty"`
	Headers       map[string][]string `json:"headers,omitempty"`
	RemoteAddr    string              `json:"remote_addr"`
	ContentType   string              `json:"content_type,omitempty"`
	ContentBytes  int64               `json:"content_bytes"`
	Body          string              `json:"body,omitempty"`
	BodyTruncated bool                `json:"body_truncated,omitempty"`
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", handleRequest)

	addr := ":" + port
	log.Printf("listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func handleRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, truncated, err := readLoggedBody(r.Body)
	if err != nil {
		log.Printf("failed to read request body: %v", err)
		http.Error(w, "failed to read request body", http.StatusBadRequest)
		return
	}

	logIncomingRequest(r, body, truncated)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(responsePayload{Data: []any{}}); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}

func readLoggedBody(body io.ReadCloser) (string, bool, error) {
	defer body.Close()

	limited := io.LimitReader(body, maxLoggedBodyBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return "", false, err
	}

	truncated := int64(len(data)) > maxLoggedBodyBytes
	if truncated {
		data = data[:maxLoggedBodyBytes]
	}

	return string(data), truncated, nil
}

func logIncomingRequest(r *http.Request, body string, truncated bool) {
	entry := requestLog{
		Timestamp:     time.Now().UTC().Format(time.RFC3339Nano),
		Method:        r.Method,
		Path:          r.URL.Path,
		RawQuery:      r.URL.RawQuery,
		Query:         r.URL.Query(),
		Headers:       r.Header,
		RemoteAddr:    r.RemoteAddr,
		ContentType:   r.Header.Get("Content-Type"),
		ContentBytes:  r.ContentLength,
		Body:          body,
		BodyTruncated: truncated,
	}

	data, err := json.Marshal(entry)
	if err != nil {
		log.Printf("failed to marshal request log: %v", err)
		return
	}

	fmt.Println(string(data))
}
