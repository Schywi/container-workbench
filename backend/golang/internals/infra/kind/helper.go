package kind

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/cenkalti/backoff/v4"
	"k8s.io/client-go/tools/clientcmd"
	"sigs.k8s.io/kind/pkg/apis/config/v1alpha4"
	"sigs.k8s.io/kind/pkg/cluster"
	"sigs.k8s.io/yaml"
)

// prepareClusterConfig prepares the Kind cluster configuration
func (cm *ClusterManager) prepareClusterConfig(cfg ClusterConfig) (*v1alpha4.Cluster, error) {
	var kindConfig *v1alpha4.Cluster
	var err error

	if cfg.ConfigPath != "" {
		kindConfig, err = cm.loadClusterConfig(cfg.ConfigPath)
		if err != nil {
			return nil, fmt.Errorf("failed to load config: %w", err)
		}
	} else {
		kindConfig = &v1alpha4.Cluster{}
	}

	// Configure API server port if specified
	if cfg.APIServerPort > 0 {
		kindConfig.Networking.APIServerPort = int32(cfg.APIServerPort)
	}

	return kindConfig, nil
}

// createKindCluster creates the Kind cluster with timeout
func (cm *ClusterManager) createKindCluster(ctx context.Context, name string, config *v1alpha4.Cluster, timeout time.Duration) error {
	if timeout <= 0 {
		timeout = time.Minute
	}

	options := []cluster.CreateOption{
		cluster.CreateWithV1Alpha4Config(config),
		cluster.CreateWithDisplayUsage(true),
		cluster.CreateWithDisplaySalutation(true),
		cluster.CreateWithWaitForReady(timeout),
	}

	createCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	resultCh := make(chan error, 1)
	go func() {
		cm.mutex.Lock()
		defer cm.mutex.Unlock()
		resultCh <- cm.provider.Create(name, options...)
	}()

	select {
	case err := <-resultCh:
		if err != nil {
			return fmt.Errorf("failed to create cluster: %w", err)
		}
		return nil
	case <-createCtx.Done():
		return fmt.Errorf("failed to create cluster %s: %w", name, createCtx.Err())
	}
}

// setupKubeConfig sets up the kubeconfig for the cluster
func (cm *ClusterManager) setupKubeConfig(clusterName string) (string, string, error) {
	kubeConfigPath := filepath.Join(cm.kubeconfDir, fmt.Sprintf("%s.yaml", clusterName))

	if err := cm.provider.ExportKubeConfig(clusterName, kubeConfigPath, false); err != nil {
		return "", "", fmt.Errorf("failed to export kubeconfig: %w", err)
	}

	// Set context name
	contextName := fmt.Sprintf("kind-%s", clusterName)
	if err := cm.setupKubectlContext(kubeConfigPath, clusterName, contextName); err != nil {
		cm.logger.Printf("Warning: failed to set kubectl context: %v", err)
	}

	return kubeConfigPath, contextName, nil
}

func (cm *ClusterManager) getClusterAPIServerURL(kubeConfigPath string) (string, error) {
	cfg, err := clientcmd.LoadFromFile(kubeConfigPath)
	if err != nil {
		return "", fmt.Errorf("failed to read kubeconfig: %w", err)
	}

	if cfg.CurrentContext != "" {
		if contextCfg, ok := cfg.Contexts[cfg.CurrentContext]; ok {
			if clusterCfg, ok := cfg.Clusters[contextCfg.Cluster]; ok && clusterCfg != nil && clusterCfg.Server != "" {
				return clusterCfg.Server, nil
			}
		}
	}

	for _, clusterCfg := range cfg.Clusters {
		if clusterCfg != nil && clusterCfg.Server != "" {
			return clusterCfg.Server, nil
		}
	}

	return "", fmt.Errorf("no API server URL found in kubeconfig %s", kubeConfigPath)
}

// runPostCreationSteps runs all post-creation steps for the cluster
func (cm *ClusterManager) runPostCreationSteps(ctx context.Context, clusterInfo ClusterInfo, cfg ClusterConfig) error {
	// Run setup script if provided
	if cfg.SetupScript != "" {
		if err := cm.runSetupScript(clusterInfo.KubeConfigPath, cfg.SetupScript); err != nil {
			return err
		}
	}

	// Apply Kubernetes manifests if provided
	if cfg.ManifestPath != "" {
		if err := cm.applyManifests(clusterInfo.KubeConfigPath, cfg.ManifestPath); err != nil {
			return err
		}
	}

	// Wait for resources to be ready
	if err := cm.waitForClusterReady(clusterInfo.KubeConfigPath); err != nil {
		cm.logger.Printf("Warning: resources may not be fully ready in cluster %s: %v", cfg.Name, err)
	}

	// Run tests if package is specified
	if cfg.TestPackage != "" {
		if err := cm.runTests(clusterInfo.KubeConfigPath, cfg.TestPackage); err != nil {
			return err
		}
	}

	return nil
}

// runSetupScript runs the setup script for the cluster
func (cm *ClusterManager) runSetupScript(kubeConfigPath, scriptPath string) error {
	cm.logger.Printf("Running setup script: %s", scriptPath)

	env := os.Environ()
	env = append(env, fmt.Sprintf("KUBECONFIG=%s", kubeConfigPath))

	if err := cm.runner.RunWithEnv(env, scriptPath); err != nil {
		return fmt.Errorf("failed to run setup script: %w", err)
	}

	return nil
}

// applyManifests applies Kubernetes manifests to the cluster
func (cm *ClusterManager) applyManifests(kubeConfigPath, manifestPath string) error {
	cm.logger.Printf("Applying manifests: %s", manifestPath)

	env := os.Environ()
	env = append(env, fmt.Sprintf("KUBECONFIG=%s", kubeConfigPath))

	if err := cm.runner.RunWithEnv(env, "kubectl", "apply", "-f", manifestPath); err != nil {
		return fmt.Errorf("failed to apply manifests: %w", err)
	}

	return nil
}

// runTests runs tests for the cluster
func (cm *ClusterManager) runTests(kubeConfigPath, testPackage string) error {
	cm.logger.Printf("Running tests in package: %s", testPackage)

	env := os.Environ()
	env = append(env, fmt.Sprintf("KUBECONFIG=%s", kubeConfigPath))

	if err := cm.runner.RunWithEnv(env, "go", "test", "-v", testPackage); err != nil {
		return fmt.Errorf("tests failed: %w", err)
	}

	return nil
}

// scheduleClusterDeletion schedules deletion of a cluster when context is cancelled
func (cm *ClusterManager) scheduleClusterDeletion(ctx context.Context, clusterName string) {
	<-ctx.Done()
	cm.logger.Printf("Deleting cluster: %s", clusterName)
	if err := cm.DeleteCluster(clusterName); err != nil {
		cm.logger.Printf("Failed to delete cluster %s: %v", clusterName, err)
	}
}

// setupKubectlContext configures kubectl context for a cluster
func (cm *ClusterManager) setupKubectlContext(kubeConfigPath, clusterName, contextName string) error {
	// Update context name in the kubeconfig file
	env := os.Environ()
	env = append(env, fmt.Sprintf("KUBECONFIG=%s", kubeConfigPath))

	// Rename the context
	renameErr := cm.runner.RunWithEnv(env, "kubectl", "config", "rename-context",
		fmt.Sprintf("kind-%s", clusterName), contextName)
	if renameErr != nil {
		return fmt.Errorf("failed to rename context: %w", renameErr)
	}

	// Add the context to the main kubeconfig if configured to do so
	if cm.config.GetBool("kind.merge_kubeconfig") {
		if err := cm.mergeWithMainKubeConfig(kubeConfigPath); err != nil {
			cm.logger.Printf("Warning: failed to merge with main kubeconfig: %v", err)
		}
	}

	return nil
}

// mergeWithMainKubeConfig merges the cluster kubeconfig with the main kubeconfig
func (cm *ClusterManager) mergeWithMainKubeConfig(kubeConfigPath string) error {
	mainKubeConfig := os.Getenv("KUBECONFIG")
	if mainKubeConfig == "" {
		mainKubeConfig = filepath.Join(os.Getenv("HOME"), ".kube", "config")
	}

	// Check if main kubeconfig exists
	if _, err := os.Stat(mainKubeConfig); err == nil {
		// Merge kubeconfigs
		tempKubeConfig := fmt.Sprintf("%s:%s", mainKubeConfig, kubeConfigPath)
		mergeEnv := os.Environ()
		mergeEnv = append(mergeEnv, fmt.Sprintf("KUBECONFIG=%s", tempKubeConfig))

		if err := cm.runner.RunWithEnv(mergeEnv, "kubectl", "config", "view",
			"--flatten", "--merge", "-o", "yaml"); err != nil {
			return fmt.Errorf("failed to merge kubeconfigs: %w", err)
		}
	}

	return nil
}

// loadClusterConfig loads a Kind cluster configuration from a file
func (cm *ClusterManager) loadClusterConfig(path string) (*v1alpha4.Cluster, error) {
	var cfg v1alpha4.Cluster
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	err = yaml.UnmarshalStrict(content, &cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &cfg, nil
}

// waitForClusterReady waits for the cluster to be ready with an exponential backoff
func (cm *ClusterManager) waitForClusterReady(kubeConfigPath string) error {
	backoffConfig := backoff.NewExponentialBackOff()
	backoffConfig.MaxElapsedTime = cm.config.GetDuration("kind.wait_timeout")
	if backoffConfig.MaxElapsedTime == 0 {
		backoffConfig.MaxElapsedTime = 2 * time.Minute
	}

	return backoff.Retry(func() error {
		env := os.Environ()
		env = append(env, fmt.Sprintf("KUBECONFIG=%s", kubeConfigPath))

		// Check if nodes are ready
		if err := cm.runner.RunWithEnv(env, "kubectl", "get", "nodes"); err != nil {
			return err
		}

		// Check if pods are ready
		return cm.runner.RunWithEnv(env, "kubectl", "get", "pods", "--all-namespaces")
	}, backoffConfig)
}
