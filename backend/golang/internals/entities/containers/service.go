package containers

import (
	"context"
	"fmt"
	"time"
)

type Service interface {
	PutPresignedURL(ctx context.Context, sessionID string) (string, error)
	GenerateKnativeServiceName() (string, error)
	AssignPodToSession(ctx context.Context, sessionID string, duration time.Duration, containerID string) (string, error)
	DetachPodFromSession(ctx context.Context, sessionID string, containerSessionID int64, containerID string) error
	ProcessSessionData(ctx context.Context, sessionID string, req *SessionPayload) (int64, error)
}

type service struct {
	repo Repository
	hook CompletionHook
}

func NewService(repo Repository, hook CompletionHook) *service {
	return &service{repo: repo, hook: hook}
}

func (s *service) PutPresignedURL(ctx context.Context, sessionID string) (string, error) {
	expiry := 1 * time.Hour
	return s.repo.PutPresignedURL(ctx, sessionID, expiry)
}

func (s *service) GenerateKnativeServiceName() (string, error) {
	return s.repo.GenerateKnativeServiceName()
}

func (s *service) AssignPodToSession(ctx context.Context, sessionID string, duration time.Duration, containerID string) (string, error) {
	if duration <= 0 {
		return "", fmt.Errorf("invalid duration, must be positive")
	}

	container, err := s.repo.CheckAvailableContainer(ctx)
	if err != nil {
		return "", err
	}

	if container == nil {
		_, err = s.repo.CreateContainer(ctx, containerID)
		if err != nil {
			return "", err
		}

		container, err = s.repo.CheckAvailableContainer(ctx)
		if err != nil || container == nil {
			return "", fmt.Errorf("failed to retrieve newly created container")
		}
	}

	startTime := time.Now()
	endTime := startTime.Add(duration)

	if _, err := s.repo.BookContainer(ctx, container.ContainerID, sessionID, startTime, endTime); err != nil {
		return "", err
	}

	return container.ServiceURL, nil
}

func (s *service) DetachPodFromSession(ctx context.Context, sessionID string, containerSessionID int64, containerID string) error {
	sessionCompleted, err := s.repo.VerifySessionCompletion(ctx, containerSessionID, sessionID)
	if err != nil {
		return fmt.Errorf("error verifying session completion: %w", err)
	}

	if !sessionCompleted {
		return fmt.Errorf("session not yet completed, cannot delete container")
	}

	if err := s.repo.DeleteContainer(ctx, containerID); err != nil {
		return fmt.Errorf("error deleting container: %w", err)
	}

	return nil
}

func (s *service) ProcessSessionData(ctx context.Context, sessionID string, req *SessionPayload) (int64, error) {
	sessionRecord, err := s.repo.FindSessionBySessionID(ctx, sessionID)
	if err != nil {
		return 0, fmt.Errorf("failed to find session: %w", err)
	}
	if sessionRecord == nil {
		return 0, fmt.Errorf("session not found")
	}

	sessionData := sessionRecord.Data
	if sessionData == nil {
		sessionData = &SessionData{
			SessionID:          sessionID,
			ContainerSessionID: sessionRecord.ID,
		}
	}

	sessionData.Elements = req.Elements
	sessionData.State = req.State

	if err := s.repo.WithTx(ctx, func(txRepo Repository) error {
		if sessionData.ID == 0 {
			newID, err := txRepo.InsertSessionData(ctx, sessionData)
			if err != nil {
				return fmt.Errorf("failed to save session data: %w", err)
			}
			sessionData.ID = newID
		} else {
			if _, err := txRepo.UpdateSessionData(ctx, sessionData); err != nil {
				return fmt.Errorf("failed to update session data: %w", err)
			}
		}

		updated, err := txRepo.UpdateSessionCompletion(ctx, sessionRecord.ID, sessionID)
		if err != nil {
			return fmt.Errorf("failed to update session status: %w", err)
		}
		if !updated {
			return fmt.Errorf("failed to update session status")
		}

		return nil
	}); err != nil {
		return 0, err
	}

	if s.hook != nil {
		if err := s.hook.Process(ctx, sessionID); err != nil {
			return 0, fmt.Errorf("failed to process completion hook: %w", err)
		}
	}

	return sessionRecord.ID, nil
}
