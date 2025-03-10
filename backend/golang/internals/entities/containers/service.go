package containers

import (
	"context"
	"fmt"
	"mime/multipart"
	"time"
    "log"
  
)

// Service defines the interface for container-related business logic
type Service interface {
    AssignPodToUser(ctx context.Context, userID int64, duration time.Duration,containerID string ) (string, error) 
    DetachPodFromUser(ctx context.Context, userID int64,containerSessionID int64, containerID string) error
	ProcessExcalidrawSessionData(ctx context.Context, req *ExcalidrawSessionDataRequest, file *multipart.FileHeader, userID int64) error
}

 
type service struct {
    repo Repository
}

func NewService(repo Repository) *service {
    return &service{repo: repo}
}

// AssignPodToUser handles the pod creation process
// ContainerID should be created using GenerateName from our knative package 
// The containerID will be created with the prefix already implemented
func (s *service) AssignPodToUser(ctx context.Context, userID int64, duration time.Duration,containerID string ) (string, error) {
    if duration <= 0 {
        return "", fmt.Errorf("invalid duration, must be positive")
    }

    container, err := s.repo.CheckAvailableContainer(ctx)
    if err != nil {
        return "", err
    }

    if container == nil{
        _, err = s.repo.CreateContainer(ctx, containerID) 
         if err != nil {
            return "", err
        }
        
         // Re-query for the newly created container
        container, err = s.repo.CheckAvailableContainer(ctx)
        if err != nil || container == nil {
            return "", fmt.Errorf("failed to retrieve newly created container")
        }
    }

    startTime := time.Now()
    endTime := startTime.Add(duration)

    isOverlapping, err := s.repo.CheckOverlap(ctx, container.ContainerID, startTime, endTime)
    if err != nil {
        return "", err
    }
    if isOverlapping {
        return "", fmt.Errorf("container is already booked for this time interval")
    }

    // Step 4: Book the container
    if err := s.repo.BookContainer(ctx, container.ContainerID, userID, startTime, endTime); err != nil {
        return "", err
    }

    return container.ServiceURL, nil
}

// maybe we don't need the to pass the ContainerID from ContainerAvailability model since with the UserID and ContainerSessionID
// we should be able to get the containerID, and it should not be possible to have multiple users using the same containerID at the same time
// also each containerSessionID should be unique
func (s *service) DetachPodFromUser(ctx context.Context, userID int64,containerSessionID int64, containerID string) error {
    // Step 1: Verify session completion
    
    
    sessionCompleted, err := s.repo.VerifyContainerSessionCompletion(ctx, containerSessionID, userID)
    if err != nil {
        return fmt.Errorf("error verifying session completion: %w", err)
    }

    if !sessionCompleted {
        return fmt.Errorf("session not yet completed, cannot delete container")
    }

    // Step 2: Delete the container (removes Knative service, marks as inactive)
    if err := s.repo.DeleteContainer(ctx, containerID); err != nil {
        return fmt.Errorf("error deleting container: %w", err)
    }

    return nil
}


 

 
// ProcessExcalidrawSessionData processes and saves Excalidraw session data.
//
// It performs the following steps:
//  1. Saves session data (elements and state) to the database.
//  2. Saves the uploaded file to object storage (mock implementation).
//  3. Updates the ContainerSession status to "Completed".
//  4. Detaches the container to free resources.
//
// Assumptions:
//  - dto.ExcalidrawSessionDataRequest contains ContainerSessionID, Elements, and State as strings (JSON encoded).
//  - The file is provided as a multipart.FileHeader.
//  - The functions SaveExcalidrawSessionData, UpdateContainerSessionStatus, and DetachContainer exist.
func  (s *service) ProcessExcalidrawSessionData(ctx context.Context, req *ExcalidrawSessionDataRequest, file *multipart.FileHeader , userID int64) error {
	// Save session data to the database.
	sessionData := ExcalidrawSessionData{
		ContainerSessionID: req.ContainerSessionID,
		Elements:           req.Elements,  
		State:              req.State,     
	}
    // need to write infra test
	if err := s.repo.SaveExcalidrawSessionData(ctx, &sessionData); err != nil {
		return fmt.Errorf("failed to save Excalidraw data: %w", err)
	}

	// Save the file (blob) to object storage.
	if err := s.saveFileToObjectStorage(file); err != nil {
		return fmt.Errorf("failed to save image to object storage: %w", err)
	}

	// Update the ContainerSession status to "Completed".
    updated, err := s.repo.UpdateContainerSessionCompletion(ctx, req.ContainerSessionID, userID)
	if err != nil || !updated {
		return fmt.Errorf("failed to update container session status: %w", err)
	}

	// Simulate processing delay and detach the container.
	time.Sleep(2 * time.Second)
    currentContainer, err := s.repo.CheckContainerStatus(ctx, StatusInUse)
    if  err != nil {
		return fmt.Errorf("failed to check container availability: %w", err)
	}
   
	if err := s.DetachPodFromUser(ctx, userID, req.ContainerSessionID, currentContainer.ContainerID); err != nil {
		return fmt.Errorf("failed to detach container: %w", err)
	}

	return nil
}

// SaveFileToObjectStorage is a mock function that simulates saving a file to Kubernetes object storage.
// Replace this with the actual implementation when available.
func (s *service)  saveFileToObjectStorage(file *multipart.FileHeader) error {
	log.Printf("Mock: Saving file %s to object storage...", file.Filename)
	time.Sleep(1 * time.Second) // Simulate processing delay.
	return nil
}

 
