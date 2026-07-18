package containers

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type roundTripFunc func(req *http.Request) (*http.Response, error)

func (fn roundTripFunc) Do(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func TestCompletionHookProcess(t *testing.T) {
	client := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "https://hooks.test/process", req.URL.String())
		body, err := io.ReadAll(req.Body)
		require.NoError(t, err)
		require.JSONEq(t, `{"session_id":"session-42"}`, string(body))

		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"ok":true}`)),
			Header:     make(http.Header),
		}, nil
	})

	hook := &completionHook{url: "https://hooks.test", client: client}
	err := hook.Process(context.Background(), "session-42")

	require.NoError(t, err)
}

func TestCompletionHookProcessReturnsHTTPFailure(t *testing.T) {
	client := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusBadGateway,
			Body:       io.NopCloser(strings.NewReader(`connector down`)),
			Header:     make(http.Header),
		}, nil
	})

	hook := &completionHook{url: "https://hooks.test", client: client}
	err := hook.Process(context.Background(), "session-43")

	require.ErrorContains(t, err, "non-200 response")
}

func TestCompletionHookProcessReturnsClientError(t *testing.T) {
	client := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("dial failed")
	})

	hook := &completionHook{url: "https://hooks.test", client: client}
	err := hook.Process(context.Background(), "session-44")

	require.ErrorContains(t, err, "dial failed")
}
