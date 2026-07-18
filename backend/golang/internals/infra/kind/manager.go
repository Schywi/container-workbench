package kind

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"

	"sigs.k8s.io/kind/pkg/cluster"
)

// ClusterManager handles Kind cluster operations
type ClusterManager struct {
	provider    KindProvider
	runner      CommandRunner
	config      ConfigProvider
	logger      *log.Logger
	kubeconfDir string
	mutex       sync.RWMutex
}

// NewClusterManager creates a new ClusterManager with default dependencies
func NewClusterManager(kubeconfDir string) (*ClusterManager, error) {
	return NewClusterManagerWithDeps(
		kubeconfDir,
		&KindProviderAdapter{provider: cluster.NewProvider()},
		&DefaultCommandRunner{},
		initDefaultConfig(),
		log.New(os.Stdout, "[kind] ", log.LstdFlags),
	)
}

// NewClusterManagerWithDeps creates a new ClusterManager with injected dependencies
func NewClusterManagerWithDeps(
	kubeconfDir string,
	provider KindProvider,
	runner CommandRunner,
	config ConfigProvider,
	logger *log.Logger,
) (*ClusterManager, error) {
	// Use environment variable for kubeconfig dir if set
	if envDir := os.Getenv("KIND_KUBECONFIG_DIR"); envDir != "" && kubeconfDir == "" {
		kubeconfDir = envDir
	}

	// Use default if still empty
	if kubeconfDir == "" {
		kubeconfDir = filepath.Join(os.TempDir(), "kind-kubeconfigs")
	}

	if err := os.MkdirAll(kubeconfDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create kubeconfig directory: %w", err)
	}

	return &ClusterManager{
		provider:    provider,
		runner:      runner,
		config:      config,
		logger:      logger,
		kubeconfDir: kubeconfDir,
	}, nil
}

// CreateClusters creates multiple Kind clusters in parallel based on the provided configurations
func (cm *ClusterManager) CreateClusters(ctx context.Context, configs []ClusterConfig) ([]ClusterInfo, error) {
	var wg sync.WaitGroup
	results := make([]ClusterInfo, len(configs))
	errChan := make(chan error, len(configs))

	// Start a goroutine for each cluster
	for i, cfg := range configs {
		wg.Add(1)
		go func(index int, config ClusterConfig) {
			defer wg.Done()
			clusterInfo, err := cm.CreateCluster(ctx, config)
			if err != nil {
				errChan <- fmt.Errorf("failed to create cluster %s: %w", config.Name, err)
				return
			}

			// Use mutex to safely update results
			cm.mutex.Lock()
			results[index] = clusterInfo
			cm.mutex.Unlock()
		}(i, cfg)
	}

	// Wait for all goroutines to complete
	wg.Wait()
	close(errChan)

	// Collect any errors
	var errList []string
	for err := range errChan {
		if err != nil {
			errList = append(errList, err.Error())
		}
	}

	if len(errList) > 0 {
		return results, fmt.Errorf("failed to create some clusters: %v", errList)
	}

	return results, nil
}

// CreateCluster creates a single Kind cluster
func (cm *ClusterManager) CreateCluster(ctx context.Context, cfg ClusterConfig) (ClusterInfo, error) {
	var clusterInfo ClusterInfo

	// Validate config
	if err := cfg.Validate(); err != nil {
		return clusterInfo, fmt.Errorf("invalid cluster config: %w", err)
	}

	cm.logger.Printf("Creating cluster: %s", cfg.Name)

	// Create the cluster
	config, err := cm.prepareClusterConfig(cfg) // most of the code is bad
	if err != nil {
		return clusterInfo, err
	}

	if err := cm.createKindCluster(ctx, cfg.Name, config, cfg.Timeout); err != nil {
		return clusterInfo, err
	}

	// Setup kubeconfig
	kubeConfigPath, contextName, err := cm.setupKubeConfig(cfg.Name)
	if err != nil {
		return clusterInfo, err
	}

	clusterInfo = ClusterInfo{
		Name:           cfg.Name,
		KubeConfigPath: kubeConfigPath,
		Context:        contextName,
	}

	apiServerURL, err := cm.getClusterAPIServerURL(kubeConfigPath)
	if err != nil {
		return clusterInfo, err
	}
	clusterInfo.APIServerURL = apiServerURL

	// Run post-creation steps
	if err := cm.runPostCreationSteps(ctx, clusterInfo, cfg); err != nil {
		return clusterInfo, err
	}

	// Schedule deletion if configured
	if cfg.DeleteAfter {
		go cm.scheduleClusterDeletion(ctx, cfg.Name)
	}

	return clusterInfo, nil
}

// DeleteCluster deletes a Kind cluster
func (cm *ClusterManager) DeleteCluster(name string) error {
	cm.mutex.Lock()
	defer cm.mutex.Unlock()
	return cm.provider.Delete(name, "")
}

// ListClusters returns information about all Kind clusters
func (cm *ClusterManager) ListClusters() ([]ClusterInfo, error) {
	cm.mutex.RLock() // Use read lock since we're not modifying anything
	clusterNames, err := cm.provider.List()
	cm.mutex.RUnlock()

	if err != nil {
		return nil, fmt.Errorf("failed to list clusters: %w", err)
	}

	var clusters []ClusterInfo
	for _, name := range clusterNames {
		kubeConfigPath := filepath.Join(cm.kubeconfDir, fmt.Sprintf("%s.yaml", name))
		contextName := fmt.Sprintf("kind-%s", name)

		apiServerURL, err := cm.getClusterAPIServerURL(kubeConfigPath)
		if err != nil {
			cm.logger.Printf("Warning: failed to determine API server URL for cluster %s: %v", name, err)
		}

		clusters = append(clusters, ClusterInfo{
			Name:           name,
			KubeConfigPath: kubeConfigPath,
			APIServerURL:   apiServerURL,
			Context:        contextName,
		})
	}

	return clusters, nil
}

// PrintContexts prints all available kubectl contexts for the created clusters
func (cm *ClusterManager) PrintContexts() error {
	clusters, err := cm.ListClusters()
	if err != nil {
		return err
	}

	cm.logger.Println("Available kubectl contexts:")
	for _, cluster := range clusters {
		cm.logger.Printf("- %s (kubeconfig: %s)", cluster.Context, cluster.KubeConfigPath)
		cm.logger.Printf("  Use: export KUBECONFIG=%s", cluster.KubeConfigPath)
		cm.logger.Printf("  Or: kubectl --context=%s get pods", cluster.Context)
	}

	return nil
}
