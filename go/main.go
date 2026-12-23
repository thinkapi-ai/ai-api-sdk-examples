package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type GatewayClient struct {
	APIRoot string
	APIKey  string
	HTTP    *http.Client
}

func NewGatewayClient(apiRoot, apiKey string) *GatewayClient {
	clean := strings.TrimRight(strings.TrimSpace(apiRoot), "/")
	clean = strings.TrimSuffix(clean, "/v1beta")
	clean = strings.TrimSuffix(clean, "/v1")
	return &GatewayClient{
		APIRoot: strings.TrimRight(clean, "/"),
		APIKey:  strings.TrimSpace(apiKey),
		HTTP:    &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *GatewayClient) Do(method, path string, headers map[string]string, payload any) (int, string, []byte, error) {
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return 0, "", nil, err
		}
		body = bytes.NewReader(raw)
	}

	req, err := http.NewRequest(method, c.APIRoot+path, body)
	if err != nil {
		return 0, "", nil, err
	}
	req.Header.Set("User-Agent", "thinkapi-go-example/0.1.0")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, "", nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, resp.Header.Get("X-Request-Id"), nil, err
	}
	return resp.StatusCode, resp.Header.Get("X-Request-Id"), respBody, nil
}

func (c *GatewayClient) CallMode(mode, model, prompt string) (int, string, []byte, error) {
	switch mode {
	case "usage":
		return c.Do(http.MethodGet, "/v1/usage", map[string]string{
			"Authorization": "Bearer " + c.APIKey,
		}, nil)
	case "models":
		return c.Do(http.MethodGet, "/v1/models", map[string]string{
			"Authorization": "Bearer " + c.APIKey,
		}, nil)
	case "openai":
		return c.Do(http.MethodPost, "/v1/responses", map[string]string{
			"Authorization": "Bearer " + c.APIKey,
		}, map[string]any{
			"model":             model,
			"input":             prompt,
			"max_output_tokens": 256,
		})
	case "anthropic":
		return c.Do(http.MethodPost, "/v1/messages", map[string]string{
			"x-api-key":         c.APIKey,
			"anthropic-version": "2023-06-01",
		}, map[string]any{
			"model":      model,
			"max_tokens": 256,
			"messages":   []map[string]string{{"role": "user", "content": prompt}},
		})
	case "gemini":
		path := "/v1beta/models/" + url.PathEscape(model) + ":generateContent"
		return c.Do(http.MethodPost, path, map[string]string{
			"x-goog-api-key": c.APIKey,
		}, map[string]any{
			"contents": []map[string]any{
				{"parts": []map[string]string{{"text": prompt}}},
			},
			"generationConfig": map[string]int{"maxOutputTokens": 256},
		})
	default:
		return 0, "", nil, fmt.Errorf("unsupported mode %q (expected usage|models|openai|anthropic|gemini)", mode)
	}
}

func main() {
	mode := flag.String("mode", "usage", "mode: usage | models | openai | anthropic | gemini")
	model := flag.String("model", os.Getenv("THINKAPI_MODEL"), "model ID (required for openai|anthropic|gemini)")
	prompt := flag.String("prompt", "Compute 19 + 23 and explain briefly.", "prompt text")
	flag.Parse()

	apiRoot := os.Getenv("THINKAPI_API_ROOT")
	apiKey := os.Getenv("THINKAPI_API_KEY")
	if apiRoot == "" || apiKey == "" {
		fmt.Fprintln(os.Stderr, "Error: export THINKAPI_API_ROOT and THINKAPI_API_KEY first.")
		os.Exit(2)
	}
	if (*mode == "openai" || *mode == "anthropic" || *mode == "gemini") && *model == "" {
		fmt.Fprintln(os.Stderr, "Error: -model (or THINKAPI_MODEL) is required for chat modes.")
		os.Exit(2)
	}

	client := NewGatewayClient(apiRoot, apiKey)
	status, reqID, body, err := client.CallMode(*mode, *model, *prompt)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Request error: %v\n", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "HTTP %d | X-Request-Id: %s\n", status, reqID)
	fmt.Println(string(body))
	if status < 200 || status >= 300 {
		os.Exit(1)
	}
}
