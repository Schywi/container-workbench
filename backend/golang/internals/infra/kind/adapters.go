package kind

import (
	"os"
	"os/exec"

	"sigs.k8s.io/kind/pkg/cluster"
)

// DefaultCommandRunner implements CommandRunner interface
type DefaultCommandRunner struct{}

// RunWithEnv executes a shell command with the given environment
func (r *DefaultCommandRunner) RunWithEnv(env []string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = env
	return cmd.Run()
}

// KindProviderAdapter adapts cluster.Provider to KindProvider interface
type KindProviderAdapter struct {
	provider *cluster.Provider
}

// Create creates a Kind cluster
func (a *KindProviderAdapter) Create(name string, options ...cluster.CreateOption) error {
	return a.provider.Create(name, options...)
}

// Delete deletes a Kind cluster
func (a *KindProviderAdapter) Delete(name, kubeConfigPath string) error {
	return a.provider.Delete(name, kubeConfigPath)
}

// ExportKubeConfig exports a kubeconfig for a Kind cluster
func (a *KindProviderAdapter) ExportKubeConfig(name, kubeConfigPath string, internal bool) error {
	return a.provider.ExportKubeConfig(name, kubeConfigPath, internal)
}

// List lists all Kind clusters
func (a *KindProviderAdapter) List() ([]string, error) {
	return a.provider.List()
}
