package containers

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type repoMock struct {
	putPresignedURLFn   func(ctx context.Context, prefix string, expiry time.Duration) (string, error)
	generateNameFn      func() (string, error)
	checkAvailableFn    func(ctx context.Context) (*Availability, error)
	checkStatusFn       func(ctx context.Context, status AvailabilityStatus) (*Availability, error)
	createContainerFn   func(ctx context.Context, containerID string) (string, error)
	bookContainerFn     func(ctx context.Context, containerID string, sessionID string, start time.Time, end time.Time) (int64, error)
	insertSessionFn     func(ctx context.Context, session *Session) (int64, error)
	checkOverlapFn      func(ctx context.Context, containerID string, startTime, endTime time.Time) (bool, error)
	updateStatusFn      func(ctx context.Context, containerID, status AvailabilityStatus) error
	deleteContainerFn   func(ctx context.Context, containerID string) error
	verifyCompletionFn  func(ctx context.Context, id int64, sessionID string) (bool, error)
	updateCompletionFn  func(ctx context.Context, id int64, sessionID string) (bool, error)
	checkDeletedFn      func(ctx context.Context) (*Availability, error)
	insertSessionDataFn func(ctx context.Context, sessionData *SessionData) (int64, error)
	findSessionFn       func(ctx context.Context, sessionID string) (*Session, error)
	updateSessionDataFn func(ctx context.Context, data *SessionData) (int64, error)
	withTxFn            func(ctx context.Context, fn func(Repository) error) error
}

func (m *repoMock) PutPresignedURL(ctx context.Context, prefix string, expiry time.Duration) (string, error) {
	if m.putPresignedURLFn == nil {
		return "", nil
	}
	return m.putPresignedURLFn(ctx, prefix, expiry)
}

func (m *repoMock) GenerateKnativeServiceName() (string, error) {
	if m.generateNameFn == nil {
		return "", nil
	}
	return m.generateNameFn()
}

func (m *repoMock) WithTx(ctx context.Context, fn func(Repository) error) error {
	if m.withTxFn != nil {
		return m.withTxFn(ctx, fn)
	}
	return fn(m)
}

func (m *repoMock) CheckAvailableContainer(ctx context.Context) (*Availability, error) {
	if m.checkAvailableFn == nil {
		return nil, nil
	}
	return m.checkAvailableFn(ctx)
}

func (m *repoMock) CheckContainerStatus(ctx context.Context, status AvailabilityStatus) (*Availability, error) {
	if m.checkStatusFn == nil {
		return nil, nil
	}
	return m.checkStatusFn(ctx, status)
}

func (m *repoMock) CreateContainer(ctx context.Context, containerID string) (string, error) {
	if m.createContainerFn == nil {
		return "", nil
	}
	return m.createContainerFn(ctx, containerID)
}

func (m *repoMock) BookContainer(ctx context.Context, containerID string, sessionID string, start time.Time, end time.Time) (int64, error) {
	if m.bookContainerFn == nil {
		return 0, nil
	}
	return m.bookContainerFn(ctx, containerID, sessionID, start, end)
}

func (m *repoMock) InsertSession(ctx context.Context, session *Session) (int64, error) {
	if m.insertSessionFn == nil {
		return 0, nil
	}
	return m.insertSessionFn(ctx, session)
}

func (m *repoMock) CheckOverlap(ctx context.Context, containerID string, startTime, endTime time.Time) (bool, error) {
	if m.checkOverlapFn == nil {
		return false, nil
	}
	return m.checkOverlapFn(ctx, containerID, startTime, endTime)
}

func (m *repoMock) UpdateContainerStatus(ctx context.Context, containerID, status AvailabilityStatus) error {
	if m.updateStatusFn == nil {
		return nil
	}
	return m.updateStatusFn(ctx, containerID, status)
}

func (m *repoMock) DeleteContainer(ctx context.Context, containerID string) error {
	if m.deleteContainerFn == nil {
		return nil
	}
	return m.deleteContainerFn(ctx, containerID)
}

func (m *repoMock) VerifySessionCompletion(ctx context.Context, id int64, sessionID string) (bool, error) {
	if m.verifyCompletionFn == nil {
		return false, nil
	}
	return m.verifyCompletionFn(ctx, id, sessionID)
}

func (m *repoMock) UpdateSessionCompletion(ctx context.Context, id int64, sessionID string) (bool, error) {
	if m.updateCompletionFn == nil {
		return false, nil
	}
	return m.updateCompletionFn(ctx, id, sessionID)
}

func (m *repoMock) CheckDeletedContainer(ctx context.Context) (*Availability, error) {
	if m.checkDeletedFn == nil {
		return nil, nil
	}
	return m.checkDeletedFn(ctx)
}

func (m *repoMock) InsertSessionData(ctx context.Context, sessionData *SessionData) (int64, error) {
	if m.insertSessionDataFn == nil {
		return 0, nil
	}
	return m.insertSessionDataFn(ctx, sessionData)
}

func (m *repoMock) FindSessionBySessionID(ctx context.Context, sessionID string) (*Session, error) {
	if m.findSessionFn == nil {
		return nil, nil
	}
	return m.findSessionFn(ctx, sessionID)
}

func (m *repoMock) UpdateSessionData(ctx context.Context, data *SessionData) (int64, error) {
	if m.updateSessionDataFn == nil {
		return 0, nil
	}
	return m.updateSessionDataFn(ctx, data)
}

type completionHookMock struct {
	processFn func(ctx context.Context, sessionID string) error
}

func (m *completionHookMock) Process(ctx context.Context, sessionID string) error {
	if m.processFn == nil {
		return nil
	}
	return m.processFn(ctx, sessionID)
}

func TestServicePutPresignedURL(t *testing.T) {
	repo := &repoMock{
		putPresignedURLFn: func(_ context.Context, prefix string, expiry time.Duration) (string, error) {
			require.Equal(t, "session-123", prefix)
			require.Equal(t, time.Hour, expiry)
			return "https://example.test/upload", nil
		},
	}

	svc := NewService(repo, &completionHookMock{})
	url, err := svc.PutPresignedURL(context.Background(), "session-123")

	require.NoError(t, err)
	require.Equal(t, "https://example.test/upload", url)
}

func TestServiceAssignPodToSessionUsesAvailableContainer(t *testing.T) {
	booked := false
	repo := &repoMock{
		checkAvailableFn: func(_ context.Context) (*Availability, error) {
			return &Availability{
				ContainerID: "container-a",
				ServiceURL:  "https://container-a",
				Status:      StatusAvailable,
			}, nil
		},
		checkOverlapFn: func(_ context.Context, containerID string, startTime, endTime time.Time) (bool, error) {
			require.Equal(t, "container-a", containerID)
			require.True(t, endTime.After(startTime))
			return false, nil
		},
		bookContainerFn: func(_ context.Context, containerID string, sessionID string, start time.Time, end time.Time) (int64, error) {
			booked = true
			require.Equal(t, "container-a", containerID)
			require.Equal(t, "session-1", sessionID)
			require.True(t, end.After(start))
			return 99, nil
		},
	}

	svc := NewService(repo, &completionHookMock{})
	url, err := svc.AssignPodToSession(context.Background(), "session-1", 15*time.Minute, "generated-name")

	require.NoError(t, err)
	require.True(t, booked)
	require.Equal(t, "https://container-a", url)
}

func TestServiceAssignPodToSessionCreatesContainerWhenNoneAvailable(t *testing.T) {
	checkCalls := 0
	repo := &repoMock{
		checkAvailableFn: func(_ context.Context) (*Availability, error) {
			checkCalls++
			if checkCalls == 1 {
				return nil, nil
			}
			return &Availability{
				ContainerID: "container-b",
				ServiceURL:  "https://container-b",
				Status:      StatusAvailable,
			}, nil
		},
		createContainerFn: func(_ context.Context, containerID string) (string, error) {
			require.Equal(t, "container-b", containerID)
			return "https://container-b", nil
		},
		checkOverlapFn: func(_ context.Context, containerID string, startTime, endTime time.Time) (bool, error) {
			return false, nil
		},
		bookContainerFn: func(_ context.Context, containerID string, sessionID string, start time.Time, end time.Time) (int64, error) {
			return 100, nil
		},
	}

	svc := NewService(repo, &completionHookMock{})
	url, err := svc.AssignPodToSession(context.Background(), "session-2", 20*time.Minute, "container-b")

	require.NoError(t, err)
	require.Equal(t, "https://container-b", url)
	require.Equal(t, 2, checkCalls)
}

func TestServiceAssignPodToSessionRejectsOverlap(t *testing.T) {
	repo := &repoMock{
		checkAvailableFn: func(_ context.Context) (*Availability, error) {
			return &Availability{
				ContainerID: "container-c",
				ServiceURL:  "https://container-c",
				Status:      StatusAvailable,
			}, nil
		},
		bookContainerFn: func(_ context.Context, containerID string, sessionID string, start time.Time, end time.Time) (int64, error) {
			return 0, errors.New("container is already booked for this time interval")
		},
	}

	svc := NewService(repo, &completionHookMock{})
	_, err := svc.AssignPodToSession(context.Background(), "session-3", 20*time.Minute, "container-c")

	require.ErrorContains(t, err, "already booked")
}

func TestServiceProcessSessionDataUsesTransaction(t *testing.T) {
	session := &Session{
		ID:          55,
		ContainerID: "container-d",
		SessionID:   "session-555",
		Data: &SessionData{
			ID:        77,
			SessionID: "session-555",
			Elements:  "[]",
			State:     "{}",
		},
	}

	repo := &repoMock{}
	withTxCalled := false
	repo.withTxFn = func(_ context.Context, fn func(Repository) error) error {
		withTxCalled = true
		return fn(repo)
	}
	repo.findSessionFn = func(_ context.Context, sessionID string) (*Session, error) {
		require.Equal(t, "session-555", sessionID)
		return session, nil
	}
	repo.updateSessionDataFn = func(_ context.Context, data *SessionData) (int64, error) {
		require.Equal(t, `["rect"]`, data.Elements)
		require.Equal(t, `{"zoom":1}`, data.State)
		return 1, nil
	}
	repo.updateCompletionFn = func(_ context.Context, id int64, sessionID string) (bool, error) {
		require.Equal(t, int64(55), id)
		require.Equal(t, "session-555", sessionID)
		return true, nil
	}

	hookCalled := false
	hook := &completionHookMock{
		processFn: func(_ context.Context, sessionID string) error {
			hookCalled = true
			require.Equal(t, "session-555", sessionID)
			return nil
		},
	}

	svc := NewService(repo, hook)
	id, err := svc.ProcessSessionData(context.Background(), "session-555", &SessionPayload{
		Elements: `["rect"]`,
		State:    `{"zoom":1}`,
	})

	require.NoError(t, err)
	require.True(t, withTxCalled)
	require.Equal(t, int64(55), id)
	require.True(t, hookCalled)
}

func TestServiceProcessSessionDataUpdatesStateAndTriggersHook(t *testing.T) {
	session := &Session{
		ID:          55,
		ContainerID: "container-d",
		SessionID:   "session-555",
		Data: &SessionData{
			ID:        77,
			SessionID: "session-555",
			Elements:  "[]",
			State:     "{}",
		},
	}

	repo := &repoMock{
		findSessionFn: func(_ context.Context, sessionID string) (*Session, error) {
			require.Equal(t, "session-555", sessionID)
			return session, nil
		},
		updateSessionDataFn: func(_ context.Context, data *SessionData) (int64, error) {
			require.Equal(t, `["rect"]`, data.Elements)
			require.Equal(t, `{"zoom":1}`, data.State)
			return 1, nil
		},
		updateCompletionFn: func(_ context.Context, id int64, sessionID string) (bool, error) {
			require.Equal(t, int64(55), id)
			require.Equal(t, "session-555", sessionID)
			return true, nil
		},
	}

	hookCalled := false
	hook := &completionHookMock{
		processFn: func(_ context.Context, sessionID string) error {
			hookCalled = true
			require.Equal(t, "session-555", sessionID)
			return nil
		},
	}

	svc := NewService(repo, hook)
	id, err := svc.ProcessSessionData(context.Background(), "session-555", &SessionPayload{
		Elements: `["rect"]`,
		State:    `{"zoom":1}`,
	})

	require.NoError(t, err)
	require.Equal(t, int64(55), id)
	require.True(t, hookCalled)
}

func TestServiceProcessSessionDataPropagatesHookFailure(t *testing.T) {
	repo := &repoMock{
		findSessionFn: func(_ context.Context, sessionID string) (*Session, error) {
			return &Session{
				ID:          1,
				ContainerID: "container-e",
				SessionID:   sessionID,
				Data: &SessionData{
					ID:        2,
					SessionID: sessionID,
				},
			}, nil
		},
		updateSessionDataFn: func(_ context.Context, data *SessionData) (int64, error) {
			return 1, nil
		},
		updateCompletionFn: func(_ context.Context, id int64, sessionID string) (bool, error) {
			return true, nil
		},
	}

	svc := NewService(repo, &completionHookMock{
		processFn: func(_ context.Context, sessionID string) error {
			return errors.New("hook unavailable")
		},
	})

	_, err := svc.ProcessSessionData(context.Background(), "session-556", &SessionPayload{
		Elements: `[]`,
		State:    `{}`,
	})

	require.ErrorContains(t, err, "hook unavailable")
}
