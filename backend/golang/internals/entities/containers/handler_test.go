package containers

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

type serviceMock struct {
	putPresignedURLFn            func(ctx context.Context, sessionID string) (string, error)
	generateKnativeServiceNameFn func() (string, error)
	assignPodToSessionFn         func(ctx context.Context, sessionID string, duration time.Duration, containerID string) (string, error)
	detachPodFromSessionFn       func(ctx context.Context, sessionID string, containerSessionID int64, containerID string) error
	processSessionDataFn         func(ctx context.Context, sessionID string, req *SessionPayload) (int64, error)
}

func (m *serviceMock) PutPresignedURL(ctx context.Context, sessionID string) (string, error) {
	if m.putPresignedURLFn == nil {
		return "", nil
	}
	return m.putPresignedURLFn(ctx, sessionID)
}

func (m *serviceMock) GenerateKnativeServiceName() (string, error) {
	if m.generateKnativeServiceNameFn == nil {
		return "", nil
	}
	return m.generateKnativeServiceNameFn()
}

func (m *serviceMock) AssignPodToSession(ctx context.Context, sessionID string, duration time.Duration, containerID string) (string, error) {
	if m.assignPodToSessionFn == nil {
		return "", nil
	}
	return m.assignPodToSessionFn(ctx, sessionID, duration, containerID)
}

func (m *serviceMock) DetachPodFromSession(ctx context.Context, sessionID string, containerSessionID int64, containerID string) error {
	if m.detachPodFromSessionFn == nil {
		return nil
	}
	return m.detachPodFromSessionFn(ctx, sessionID, containerSessionID, containerID)
}

func (m *serviceMock) ProcessSessionData(ctx context.Context, sessionID string, req *SessionPayload) (int64, error) {
	if m.processSessionDataFn == nil {
		return 0, nil
	}
	return m.processSessionDataFn(ctx, sessionID, req)
}

func TestHandlerPutPresignedURL(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewHandler(&serviceMock{
		putPresignedURLFn: func(_ context.Context, sessionID string) (string, error) {
			require.Equal(t, "session-abc", sessionID)
			return "https://upload.test/object", nil
		},
	}, time.Minute, validator.New())

	req := httptest.NewRequest(http.MethodPost, "/container/presigned-upload", nil)
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = req
	ctx.Set("sessionID", "session-abc")

	h.PutPresignedURL()(ctx)

	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"url":"https://upload.test/object"}`, rec.Body.String())
}

func TestHandlerSaveSessionData(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewHandler(&serviceMock{
		processSessionDataFn: func(_ context.Context, sessionID string, req *SessionPayload) (int64, error) {
			require.Equal(t, "session-xyz", sessionID)
			require.Equal(t, `[{"id":"a"}]`, req.Elements)
			require.Equal(t, `{"zoom":2}`, req.State)
			return 7, nil
		},
	}, time.Minute, validator.New())

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	require.NoError(t, writer.WriteField("sessionData", `{"elements":[{"id":"a"}],"state":{"zoom":2}}`))
	require.NoError(t, writer.Close())

	req := httptest.NewRequest(http.MethodPost, "/container/save", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = req
	ctx.Set("sessionID", "session-xyz")

	h.SaveSessionData()(ctx)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "loadContainer", rec.Header().Get("HX-Trigger"))
	require.JSONEq(t, `{"message":"Session data saved successfully"}`, rec.Body.String())
}
