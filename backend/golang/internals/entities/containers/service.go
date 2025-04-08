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
    PutPresignedURL(ctx context.Context,  userID int64) (string, error) 

    GenerateKnativeServiceName() (string,error)
    AssignPodToUser(ctx context.Context, userID int64, duration time.Duration,containerID string ) (string, error) 
    DetachPodFromUser(ctx context.Context, userID int64,containerSessionID int64, containerID string) error
    ProcessExcalidrawSessionData(ctx context.Context, userID int64, req *ExcalidrawData ) (int64,error)
}

 
type service struct {
    repo Repository
}

func NewService(repo Repository) *service {
    return &service{repo: repo}
}

func (s *service) PutPresignedURL(ctx context.Context,  userID int64) (string, error) {
    sessionID := int64(1) // Default session ID
    expiry := 1 * time.Hour
 
	prefix := fmt.Sprintf("%d/%d", userID, sessionID)
    return s.repo.PutPresignedURL(ctx, prefix, expiry)
}

func (s *service) GenerateKnativeServiceName() (string, error) {
    return s.repo.GenerateKnativeServiceName()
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
    if _,err := s.repo.BookContainer(ctx, container.ContainerID, userID, startTime, endTime); err != nil {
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
func  (s *service) ProcessExcalidrawSessionData(ctx context.Context, userID int64, req *ExcalidrawData) (int64,error) {
	// , file *multipart.FileHeader 
     containerSession, err := s.repo.FindContainerSessionByUserID(ctx, userID) // or FindContainerSessionByID
     if err != nil {
         return 0,fmt.Errorf("failed to find container session: %w", err)
     }
 
    excalidraw := containerSession.ExcalidrawSessionData
    excalidraw.Elements = req.Elements
    excalidraw.State = req.State

  //  excalidraw.ImageUrl = s.saveFileToObjectStorage(file)
    if err != nil {
		return 0,fmt.Errorf("failed to save image to object storage: %w", err)
	}

    if _,err := s.repo.UpdateExcalidrawSessionData(ctx, excalidraw); err != nil {
        return 0,fmt.Errorf("failed to update excalidraw session data: %w", err)
    }

	// Update the ContainerSession status to "Completed".
    updated, err := s.repo.UpdateContainerSessionCompletion(ctx, containerSession.ID, userID)
	if err != nil || !updated {
		return 0,fmt.Errorf("failed to update container session status: %w", err)
	}

	// Simulate processing delay and detach the container.
//	time.Sleep(2 * time.Second)
    // There is a problem with knative we need to debug it
	//if err := s.DetachPodFromUser(ctx, userID, containerSession.ID, containerSession.ContainerID); err != nil {
	//	return 0,fmt.Errorf("failed to detach container: %w", err)
	//}

	return containerSession.ID, nil
}

// SaveFileToObjectStorage is a mock function that simulates saving a file to Kubernetes object storage.
// Replace this with the actual implementation when available.
func (s *service)  saveFileToObjectStorage(file *multipart.FileHeader) error {
	log.Printf("Mock: Saving file %s to object storage...", file.Filename)
	time.Sleep(1 * time.Second) // Simulate processing delay.
	return nil
}

 
