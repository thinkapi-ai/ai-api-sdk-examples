package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGatewayClientModes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Request-Id", "0123456789abcdef0123456789abcdef")

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/usage":
			if r.Header.Get("Authorization") != "Bearer sk-ThinkAPI_test" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"balance_usd":10}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/models":
			_, _ = w.Write([]byte(`{"data":[{"id":"gpt-5.2"}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/responses":
			_, _ = w.Write([]byte(`{"output_text":"ok"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/messages":
			if r.Header.Get("x-api-key") != "sk-ThinkAPI_test" || r.Header.Get("anthropic-version") != "2023-06-01" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"claude-ok"}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1beta/models/gemini-2.5-pro:generateContent":
			if r.Header.Get("x-goog-api-key") != "sk-ThinkAPI_test" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"gemini-ok"}]}}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	// Intentionally pass /v1 suffix to verify normalization
	client := NewGatewayClient(srv.URL+"/v1", "sk-ThinkAPI_test")
	for _, tc := range []struct {
		mode  string
		model string
	}{
		{"usage", ""},
		{"models", ""},
		{"openai", "gpt-5.2"},
		{"anthropic", "claude-sonnet-4-5"},
		{"gemini", "gemini-2.5-pro"},
	} {
		status, reqID, _, err := client.CallMode(tc.mode, tc.model, "hello")
		if err != nil {
			t.Fatalf("mode %s failed: %v", tc.mode, err)
		}
		if status != http.StatusOK {
			t.Fatalf("mode %s expected 200, got %d", tc.mode, status)
		}
		if reqID == "" {
			t.Fatalf("mode %s expected X-Request-Id header", tc.mode)
		}
	}
}
