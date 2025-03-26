package main
/*


import (
	"context"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

func main() {
	// Setup signal handling for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	// Handle Ctrl+C
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		log.Println("Received shutdown signal, cleaning up...")
		cancel()
	}()
	
	// Create kubeconfig directory in the user's home directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("Failed to get home directory: %v", err)
	}
	kubeconfDir := filepath.Join(homeDir, ".kube", "kind-configs")
	
	// Create cluster manager
	manager, err := NewClusterManager(kubeconfDir)
	if err != nil {
		log.Fatalf("Failed to create cluster manager: %v", err)
	}
	
	// Define cluster configurations
	clusters := []ClusterConfig{
		{
			Name:          "knative-cluster",
			ConfigPath:    "configs/knative-config.yaml",
			SetupScript:   "scripts/shell1.sh",
			ManifestPath:  "manifests/knative-manifest.yaml",
			APIServerPort: 6443,
			DeleteAfter:   false,
			TestPackage:   "./tests/knative",
			Timeout:       10 * time.Minute,
		},
		{
			Name:          "kserve-cluster",
			ConfigPath:    "configs/kserve-config.yaml",
			SetupScript:   "scripts/shell2.sh",
			ManifestPath:  "manifests/kserve-manifest.yaml",
			APIServerPort: 6444,
			DeleteAfter:   false,
			TestPackage:   "./tests/kserve",
			Timeout:       10 * time.Minute,
		},
		{
			Name:          "istio-cluster",
			ConfigPath:    "configs/istio-config.yaml",
			SetupScript:   "scripts/istio-setup.sh",
			ManifestPath:  "manifests/istio-manifest.yaml",
			APIServerPort: 6445,
			DeleteAfter:   false,
			Timeout:       15 * time.Minute,
		},
	}
	
	// Create all clusters in parallel
	log.Println("Creating clusters in parallel...")
	clusterInfos, err := manager.CreateClusters(ctx, clusters)
	if err != nil {
		log.Printf("Warning: Some clusters may not have been created properly: %v", err)
	}
	// Setup tmux session
	if err := createTmuxSession(clusterInfos); err != nil {
		log.Fatalf("Failed to create tmux session: %v", err)
}
	// Print information about created clusters
	log.Println("Created clusters:")
	for _, info := range clusterInfos {
		if info.Name != "" {
			log.Printf("- %s (API: %s, Context: %s)",
				info.Name, info.APIServerURL, info.Context)
			log.Printf(" KubeConfig: %s", info.KubeConfigPath)
			log.Printf(" Use: export KUBECONFIG=%s", info.KubeConfigPath)
			log.Printf(" Or: kubectl --context=%s get pods", info.Context)
		}
	}
	
	// Print all available contexts
	if err := manager.PrintContexts(); err != nil {
		log.Printf("Failed to print contexts: %v", err)
	}
	
	// Keep program running until interrupted
	log.Println("All clusters are ready. Press Ctrl+C to clean up and exit.")
	<-ctx.Done()
	
	// Clean up
	log.Println("Cleaning up clusters...")
	for _, cfg := range clusters {
		if err := manager.DeleteCluster(cfg.Name); err != nil {
			log.Printf("Failed to delete cluster %s: %v", cfg.Name, err)
		} else {
			log.Printf("Deleted cluster: %s", cfg.Name)
		}
	}
}


func main() {
	// Setup signal handling for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle Ctrl+C
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
			<-c
			log.Println("Received shutdown signal, cleaning up...")
			cancel()
	}()

	// Create cluster manager
	manager, err := kind.NewClusterManager("") // Use default kubeconfig dir
	if err != nil {
			log.Fatalf("Failed to create cluster manager: %v", err)
	}

	// Define cluster configurations
	clusters := []kind.ClusterConfig{
			{
					Name:          "knative-cluster",
					ConfigPath:    "configs/knative-config.yaml",
					SetupScript:   "scripts/shell1.sh",
					ManifestPath:  "manifests/knative-manifest.yaml",
					APIServerPort: 6443,
					DeleteAfter:   false,
					TestPackage:   "./tests/knative",
					Timeout:       10 * time.Minute,
			},
			{
					Name:          "kserve-cluster",
					ConfigPath:    "configs/kserve-config.yaml",
					SetupScript:   "scripts/shell2.sh",
					ManifestPath:  "manifests/kserve-manifest.yaml",
					APIServerPort: 6444,
					DeleteAfter:   false,
					TestPackage:   "./tests/kserve",
					Timeout:       10 * time.Minute,
			},
	}

	// Create all clusters in parallel
	log.Println("Creating clusters in parallel...")
	clusterInfos, err := manager.CreateClusters(ctx, clusters)
	if err != nil {
			log.Printf("Warning: Some clusters may not have been created properly: %v", err)
	}

	// Setup tmux session
	if err := createTmuxSession(clusterInfos); err != nil {
			log.Fatalf("Failed to create tmux session: %v", err)
	}

	// Print information about created clusters
	log.Println("Created clusters:")
	for _, info := range clusterInfos {
			if info.Name != "" {
					log.Printf("- %s (API: %s, Context: %s)", info.Name, info.APIServerURL, info.Context)
					log.Printf("  KubeConfig: %s", info.KubeConfigPath)
					log.Printf("  Use: export KUBECONFIG=%s", info.KubeConfigPath)
					log.Printf("  Or: kubectl --context=%s get pods", info.Context)
			}
	}

	// Print all available contexts
	if err := manager.PrintContexts(); err != nil {
			log.Printf("Failed to print contexts: %v", err)
	}

	// Keep program running until interrupted
	log.Println("All clusters are ready. Press Ctrl+C to clean up and exit.")
	<-ctx.Done()

	// Clean up
	log.Println("Cleaning up clusters...")
	for _, cfg := range clusters {
			if err := manager.DeleteCluster(cfg.Name); err != nil {
					log.Printf("Failed to delete cluster %s: %v", cfg.Name, err)
			} else {
					log.Printf("Deleted cluster: %s", cfg.Name)
			}
	}
}


*/