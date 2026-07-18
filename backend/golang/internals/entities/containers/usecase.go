package containers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type CompletionHook interface {
	Process(ctx context.Context, sessionID string) error
}

type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

type completionHook struct {
	url    string
	client HTTPDoer
}

func NewCompletionHook() *completionHook {
	return NewCompletionHookWithClient(http.DefaultClient)
}

func NewCompletionHookWithClient(client HTTPDoer) *completionHook {
	url := os.Getenv("POST_COMPLETION_SERVICE_URL")
	if url == "" {
		url = "http://localhost:8077"
	}
	return &completionHook{url: url, client: client}
}

func (h *completionHook) Process(ctx context.Context, sessionID string) error {
	payload := map[string]string{
		"session_id": sessionID,
	}

	hookURL := h.url + "/process"
	if err := h.postJSON(ctx, hookURL, payload); err != nil {
		return fmt.Errorf("process completion hook error: %w", err)
	}
	return nil
}

func (h *completionHook) postJSON(ctx context.Context, url string, payload interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("failed to create request for %s: %w", url, err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := h.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to POST to %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("non-200 response from %s: %d, %s", url, resp.StatusCode, string(b))
	}

	if resp.ContentLength == 0 {
		return nil
	}

	var target interface{}
	if err := json.NewDecoder(resp.Body).Decode(&target); err != nil && err != io.EOF {
		return fmt.Errorf("failed to decode response from %s: %w", url, err)
	}
	return nil
}
