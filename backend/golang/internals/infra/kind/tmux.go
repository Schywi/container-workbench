package kind

import (
	"fmt"
	"os/exec"
)

// createTmuxSession creates a tmux session for managing clusters
func createTmuxSession(clusterInfos []ClusterInfo) error {
	sessionName := "kind-clusters"
	// Check if the session already exists
	err := exec.Command("tmux", "has-session", "-t", sessionName).Run()
	if err == nil {
		return fmt.Errorf("tmux session %s already exists", sessionName)
	}

	// Create a new tmux session
	if err := exec.Command("tmux", "new-session", "-d", "-s", sessionName, "-n", clusterInfos[0].Name).Run(); err != nil {
		return fmt.Errorf("failed to create tmux session: %w", err)
	}

	// Setup windows for each cluster
	for i, info := range clusterInfos {
		windowTarget := fmt.Sprintf("%s:%d", sessionName, i)
		if i > 0 {
			if err := exec.Command("tmux", "new-window", "-t", sessionName, "-n", info.Name).Run(); err != nil {
				return fmt.Errorf("failed to create tmux window for %s: %w", info.Name, err)
			}
		}

		// Set KUBECONFIG and run kubectl get nodes
		commands := []string{
			fmt.Sprintf("export KUBECONFIG=%s", info.KubeConfigPath),
			"kubectl get nodes",
		}
		for _, cmd := range commands {
			if err := exec.Command("tmux", "send-keys", "-t", sessionName, cmd, "C-m").Run(); err != nil {
				return fmt.Errorf("failed to send command to tmux window %s: %w", windowTarget, err)
			}
		}
	}

	// Attach to the session
	return exec.Command("tmux", "attach-session", "-t", sessionName).Run()
}

// stopTmuxSession stops and kills the tmux session
func stopTmuxSession() error {
	sessionName := "kind-clusters"
	// Check if session exists before attempting to kill
	if err := exec.Command("tmux", "has-session", "-t", sessionName).Run(); err != nil {
		return fmt.Errorf("tmux session %s does not exist", sessionName)
	}

	// Kill the session
	if err := exec.Command("tmux", "kill-session", "-t", sessionName).Run(); err != nil {
		return fmt.Errorf("failed to kill tmux session %s: %w", sessionName, err)
	}
	return nil
}