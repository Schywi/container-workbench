package kind

import (
	"fmt"
	"os/exec"
)

type tmuxRunner interface {
	Run(name string, args ...string) error
}

type execTmuxRunner struct{}

func (execTmuxRunner) Run(name string, args ...string) error {
	return exec.Command(name, args...).Run()
}

// createTmuxSession creates a tmux session for managing clusters
func createTmuxSession(clusterInfos []ClusterInfo) error {
	return createTmuxSessionWithRunner(execTmuxRunner{}, clusterInfos)
}

func createTmuxSessionWithRunner(runner tmuxRunner, clusterInfos []ClusterInfo) error {
	sessionName := "kind-clusters"
	if len(clusterInfos) == 0 {
		return fmt.Errorf("at least one cluster is required to create a tmux session")
	}

	if err := runner.Run("tmux", "has-session", "-t", sessionName); err == nil {
		return fmt.Errorf("tmux session %s already exists", sessionName)
	}

	if err := runner.Run("tmux", "new-session", "-d", "-s", sessionName, "-n", clusterInfos[0].Name); err != nil {
		return fmt.Errorf("failed to create tmux session: %w", err)
	}

	for i, info := range clusterInfos {
		windowTarget := fmt.Sprintf("%s:%d", sessionName, i)
		if i > 0 {
			if err := runner.Run("tmux", "new-window", "-t", sessionName, "-n", info.Name); err != nil {
				return fmt.Errorf("failed to create tmux window for %s: %w", info.Name, err)
			}
		}

		commands := []string{
			fmt.Sprintf("export KUBECONFIG=%s", info.KubeConfigPath),
			"kubectl get nodes",
		}
		for _, cmd := range commands {
			if err := runner.Run("tmux", "send-keys", "-t", windowTarget, cmd, "C-m"); err != nil {
				return fmt.Errorf("failed to send command to tmux window %s: %w", windowTarget, err)
			}
		}
	}

	return runner.Run("tmux", "attach-session", "-t", sessionName)
}

// stopTmuxSession stops and kills the tmux session
func stopTmuxSession() error {
	return stopTmuxSessionWithRunner(execTmuxRunner{})
}

func stopTmuxSessionWithRunner(runner tmuxRunner) error {
	sessionName := "kind-clusters"
	if err := runner.Run("tmux", "has-session", "-t", sessionName); err != nil {
		return fmt.Errorf("tmux session %s does not exist", sessionName)
	}

	if err := runner.Run("tmux", "kill-session", "-t", sessionName); err != nil {
		return fmt.Errorf("failed to kill tmux session %s: %w", sessionName, err)
	}
	return nil
}
