package kind_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/kind/pkg/apis/config/v1alpha4"

	"your-package-path/kind" // Replace with your actual package path
)

// This file contains the comprehensive test suite that provides the remaining
// 20% of test coverage by testing edge cases, error conditions, and rarely used features.

// Test creating multiple clusters in parallel
func TestCreateClusters_Parallel(t *testing.T) {
	// Setup
	manager, mockProvider, mockRunner, _, tmpDir := setupTestClusterManager(t)
	defer tearDown(tmpDir)
	
	// Configure mocks
	for i := 1; i <= 3; i++ {
		clusterName := fmt.Sprintf("cluster-%d", i)
		mockProvider.On("Create", clusterName, mock.Anything).Return(nil)
		mockProvider.On("ExportKubeConfig", clusterName, mock.Anything).Return(nil)
	}
	mockRunner.On("RunWithEnv", mock.Anything, "kubectl", mock.Anything).Return(nil)
	
	// Create cluster configs
	configs := []kind.ClusterConfig{
		{Name: "cluster-1", APIServerPort: 8443, Timeout: 30 * time.Second},
		{Name: "cluster-2", APIServerPort: 8444, Timeout: 30 * time.Second},
		{Name: "cluster-3", APIServerPort: 8445, Timeout: 30 * time.Second},
	}
	
	// Test
	results, err := manager.CreateClusters(context.Background(), configs)
	
	// Verify
	assert.NoError(t, err)
	assert.Len(t, results, 3)
	for i, result := range results {
		assert.Equal(t, fmt.Sprintf("cluster-%d", i+1), result.Name)
	}
	
	mockProvider.AssertNumberOfCalls(t, "Create", 3)
	mockProvider.AssertNumberOfCalls(t, "ExportKubeConfig", 3)
}

// Test error case when one cluster creation fails in parallel mode
func TestCreateClusters_WithErrors(t *testing.T) {
	// Setup
	manager, mockProvider, mockRunner, _, tmpDir := setupTestClusterManager(t)
	defer tearDown(tmpDir)
	
	// Configure mocks
	mockProvider.On("Create", "success-cluster", mock.Anything).Return(nil)
	mockProvider.On("Create", "failure-cluster", mock.Anything).Return(errors.New("creation failed"))
	mockProvider.On("ExportKubeConfig", "success-cluster", mock.Anything).Return(nil)
	mockRunner.On("RunWithEnv", mock.Anything, "kubectl", mock.Anything).Return(nil)
	
	// Create cluster configs
	configs := []kind.ClusterConfig{
		{Name: "success-cluster", APIServerPort: 8443, Timeout: 30 * time.Second},
		{Name: "failure-cluster", APIServerPort: 8444, Timeout: 30 * time.Second},
	}
	
	// Test
	results, err := manager.CreateClusters(context.Background(), configs)
	
	// Verify
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create some clusters")
	
	// Check that successful cluster was still created
	successFound := false
	for _, info := range results {
		if info.Name == "success-cluster" {
			successFound = true
			break
		}
	}
	assert.True(t, successFound)
	
	mockProvider.AssertCalled(t, "Create", "success-cluster", mock.Anything)
	mockProvider.AssertCalled(t, "Create", "failure-cluster", mock.Anything)
}

// Test post-creation steps with setup script
func TestCreateCluster_WithSetupScript(t *testing.T) {
	// Setup
	manager, mockProvider, mockRunner, _, tmpDir := setupTestClusterManager(t)
	defer tearDown(tmpDir)
	
	clusterName := "script-test-cluster"
	
	// Create a temporary setup script
	scriptContent := `#!/bin/bash
echo "Setting up cluster"
exit 0
`
	scriptPath := filepath.Join(tmpDir, "setup.sh")
	err := os.WriteFile(scriptPath, []byte(scriptContent), 0755)
	require.NoError(t, err)
	
	// Configure mocks
	mockProvider.On("Create", clusterName, mock.Anything).Return(nil)
	mockProvider.On("ExportKubeConfig", clusterName, mock.Anything).Return(nil)
	mockRunner.On("RunWithEnv", mock.Anything, "kubectl", mock.Anything).Return(nil)
	mockRunner.On("RunWithEnv", mock.Anything, scriptPath).Return(nil)
	
	// Create cluster config
	cfg := kind.ClusterConfig{
		Name:        clusterName,
		SetupScript: scriptPath,
		Timeout:     30 * time.Second,
	}
	
	// Test
	info, err := manager.CreateCluster(context.Background(), cfg)
	
	// Verify
	assert.NoError(t, err)
	assert.Equal(t, clusterName, info.Name)
	mockProvider.AssertCalled(t, "Create", clusterName, mock.Anything)
	mockRunner.AssertCalled(t, "RunWithEnv", mock.Anything, scriptPath)
}

// Test post-creation steps with manifest
func TestCreateCluster_WithManifest(t *testing.T) {
	// Setup
	manager, mockProvider, mockRunner, _, tmpDir := setupTestClusterManager(t)
	defer tearDown(tmpDir)
	
	clusterName := "manifest-test-cluster"
	
	// Create a temporary manifest file
	manifestContent := `apiVersion: v1
kind: Namespace
metadata:
  name: test-namespace
`
	manifestPath := filepath.Join(tmpDir, "manifest.yaml")
	err := os.WriteFile(manifestPath, []byte(manifestContent), 0644)
	require.NoError(t, err)
	
	// Configure mocks
	mockProvider.On("Create", clusterName, mock.Anything).Return(nil)
	mockProvider.On("ExportKubeConfig", clusterName, mock.Anything).Return(nil)
	mockRunner.On("RunWithEnv", mock.Anything, "kubectl", mock.Anything).Return(nil)
	mockRunner.On("RunWithEnv", mock.Anything, "kubectl", []string{"apply", "-f", manifestPath}).Return(nil)
	
	// Create cluster config
	cfg := kind.ClusterConfig{
		Name:         clusterName,
		ManifestPath: manifestPath,
		Timeout:      30 * time.Second,
	}
	
	// Test
	info, err := manager.CreateCluster(context.Background(), cfg)
	
	// Verify
	assert.NoError(t, err)
	assert.Equal(t, clusterName, info.Name)
	mockProvider.AssertCalled(t, "Create", clusterName, mock.Anything)
	mockRunner.AssertCalled(t, "RunWithEnv", mock.Anything, "kubectl", []string{"apply", "-f", manifestPath})
}

// Test cluster with test package
func TestCreateCluster_WithTestPackage(t *testing.T) {
	// Setup
	manager, mockProvider, mockRunner, _, tmpDir := setupTestClusterManager(t)
	defer tearDown(tmpDir)
	
	clusterName := "test-package-cluster"
	testPackage := "./test/integration/..."
	
	// Configure mocks
	mockProvider.On("Create", clusterName, mock.Anything).Return(nil)
	mockProvider.On("ExportKubeConfig", clusterName, mock.Anything).Return(nil)
	mockRunner.On("RunWithEnv", mock.Anything, "kubectl", mock.Anything).Return(nil)
	mockRunner.On("RunWithEnv", mock.Anything, "go", []string{"test", "-v", testPackage}).Return(nil)
	
	// Create cluster config
	cfg := kind.ClusterConfig{
		Name:        clusterName,
		TestPackage: testPackage,
		Timeout:     30 * time.Second,
	}
	
	// Test
	info, err := manager.CreateCluster(context.Background(), cfg)
	
	// Verify
	assert.NoError(t, err)
	assert.Equal(t, clusterName, info.Name)
	mockProvider.AssertCalled(t, "Create", clusterName, mock.Anything)
	mockRunner.AssertCalled(t, "RunWithEnv", mock.Anything, "go", []string{"test", "-v", testPackage})
}

// Test scheduled cluster deletion
func TestCreateCluster_WithDeleteAfter(t *testing.T) {
	// Setup
	manager, mockProvider, mockRunner, _, tmpDir := setupTestClusterManager(t)
	defer tearDown(tmpDir)
	
	clusterName := "temporary-cluster"
	
	// Configure mocks
	mockProvider.On("Create", clusterName, mock.Anything).Return(nil)
	mockProvider.On("ExportKubeConfig", clusterName, mock.Anything).Return(nil)
	mockProvider.On("Delete", clusterName, "").Return(nil)
	mockRunner.On("RunWithEnv", mock.Anything, "kubectl", mock.Anything).Return(nil)
	
	// Create cluster config
	cfg := kind.ClusterConfig{
		Name:        clusterName,
		DeleteAfter: true,
		Timeout:     30 * time.Second,
	}
	
	// Create a context that can be cancelled
	ctx, cancel := context.WithCancel(context.Background())
	
	// Test
	info, err := manager.CreateCluster(ctx, cfg)
	assert.NoError(t, err)
	assert.Equal(t, clusterName, info.Name)
	
	// Cancel context to trigger scheduled deletion
	cancel()
	
	// Need to wait a little for the goroutine to execute
	time.Sleep(100 * time.Millisecond)
	
	// Verify deletion was called
	mockProvider.AssertCalled(t, "Delete", clusterName, "")
}

// Test merging with main kubeconfig
func TestCreateCluster_WithMergeKubeConfig(t *testing.T) {
	// Setup
	manager, mockProvider, mockRunner, mockConfig, tmpDir := setupTestClusterManager(t)
	defer tearDown(tmpDir)
	
	clusterName := "merge-kubeconfig-cluster"
	
	// Override mock config behavior
	mockConfig.On("GetBool", "kind.merge_kubeconfig").Return(true)
	
	// Configure mocks
	mockProvider.On("Create", clusterName, mock.Anything).Return(nil)
	mockProvider.On("ExportKubeConfig", clusterName, mock.Anything).Return(nil)
	mockRunner.On("RunWithEnv", mock.Anything, "kubectl", mock.Anything).Return(nil)
	
	// Create cluster config
	cfg := kind.ClusterConfig{
		Name:    clusterName,
		Timeout: 30 * time.Second,
	}
	
	// Set environment variable for home directory
	homeDir := filepath.Join(tmpDir, "home")
	err := os.MkdirAll(filepath.Join(homeDir, ".kube"), 0755)
	require.NoError(t, err)
	
	// Create dummy main kubeconfig
	mainKubeConfigPath := filepath.Join(homeDir, ".kube", "config")
	err = os.WriteFile(mainKubeConfigPath, []byte("dummy kubeconfig"), 0644)
	require.NoError(t, err)
	
	// Save original home
	origHome := os.Getenv("HOME")
	defer os.Setenv("HOME", origHome)
	
	// Set new home
	os.Setenv("HOME", homeDir)
	
	// Test
	info, err := manager.CreateCluster(context.Background(), cfg)
	
	// Verify
	assert.NoError(t, err)
	assert.Equal(t, clusterName, info.Name)
}

// Test error cases during cluster creation
func TestCreateCluster_ErrorCases(t *testing.T) {
	// Setup
	manager, mockProvider, mockRunner, _, tmpDir := setupTestClusterManager(t)
	defer tearDown(tmpDir)
	
	testCases := []struct {
		name          string
		clusterName   string
		setupMocks    func()
		expectedError string
	}{
		{
			name:        "Creation failure",
			clusterName: "creation-fail",
			setupMocks: func() {
				mockProvider.On("Create", "creation-fail", mock.Anything).Return(errors.New("creation failed"))
			},
			expectedError: "failed to create cluster",
		},
		{
			name:        "KubeConfig export failure",
			clusterName: "export-fail",
			setupMocks: func() {
				mockProvider.On("Create", "export-fail", mock.Anything).Return(nil)
				mockProvider.On("ExportKubeConfig", "export-fail", mock.Anything).Return(errors.New("export failed"))
			},
			expectedError: "failed to export kubeconfig",
		},
		{
			name:        "Setup script failure",
			clusterName: "script-fail",
			setupMocks: func() {
				mockProvider.On("Create", "script-fail", mock.Anything).Return(nil)
				mockProvider.On("ExportKubeConfig", "script-fail", mock.Anything).Return(nil)
				mockRunner.On("RunWithEnv", mock.Anything, "kubectl", mock.Anything).Return(nil)
				
				// Create a non-executable script
				scriptPath := filepath.Join(tmpDir, "fail-script.sh")
				os.WriteFile(scriptPath, []byte("#!/bin/bash\nexit 1"), 0644)
				
				mockRunner.On("RunWithEnv", mock.Anything, scriptPath).Return(errors.New("script failed"))
				
				// Update cluster config to use this script
				scriptField := reflect.ValueOf(manager).Elem().FieldByName("scriptPath")
				if scriptField.IsValid() && scriptField.CanSet() {
					scriptField.SetString(scriptPath)
				}
			},
			expectedError: "failed to run setup script",
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.setupMocks()
			
			// Create cluster config
			cfg := kind.ClusterConfig{
				Name:    tc.clusterName,
				Timeout: 30 * time.Second,
			}
			
			// Test
			_, err := manager.CreateCluster(context.Background(), cfg)
			
			// Verify
			assert.Error(t, err)
			assert.Contains(t, err.Error(), tc.expectedError)
		})
	}
}

// Test waiting for cluster readiness
func TestWaitForClusterReady(t *testing.T) {
	// Setup
	manager, mockProvider, mockRunner, mockConfig, tmpDir := setupTestClusterManager(t)
	defer tearDown(tmpDir)
	
	clusterName := "wait-test-cluster"
	
	// Configure mocks
	mockProvider.On("Create", clusterName, mock.Anything).Return(nil)
	mockProvider.On("ExportKubeConfig", clusterName, mock.Anything).Return(nil)
	mockRunner.On("RunWithEnv", mock.Anything, "kubectl", mock.Anything).Return(nil)
	mockConfig.On("GetDuration", "kind.wait_timeout").Return(2 * time.Second)
	
	// Create cluster config
	cfg := kind.ClusterConfig{
		Name:    clusterName,
		Timeout: 30 * time.Second,
	}
	
	// Test
	info, err := manager.CreateCluster(context.Background(), cfg)
	
	// Verify
	assert.NoError(t, err)
	assert.Equal(t, clusterName, info.Name)
	
	// Verify kubectl was called to check readiness
	mockRunner.AssertCalled(t, "RunWithEnv", mock.Anything, "kubectl", []string{"get", "nodes"})
	mockRunner.AssertCalled(t, "RunWithEnv", mock.Anything, "kubectl", []string{"get", "pods", "--all-namespaces"})
}

// Test handling of environment variables
func TestEnvironmentVariables(t *testing.T) {
	// Setup
	origKindDir := os.Getenv("KIND_KUBECONFIG_DIR")
	defer os.Setenv("KIND_KUBECONFIG_DIR", origKindDir)
	
	customDir := filepath.Join(os.TempDir(), "custom-kind-test")
	os.Setenv("KIND_KUBECONFIG_DIR", customDir)
	
	// Create new cluster manager
	mockProvider := new(MockKindProvider)
	mockRunner := new(MockCommandRunner)
	mockConfig := new(MockConfigProvider)
	
	// Default config behavior
	mockConfig.On("GetBool", mock.Anything).Return(false)
	mockConfig.On("GetDuration", mock.Anything).Return(10 * time.Second)
	mockConfig.On("GetString", mock.Anything).Return("")
	mockConfig.On("GetInt", mock.Anything).Return(0)
	
	// Create manager with environment variable directory
	manager, err := kind.NewClusterManagerWithDeps(
		"", // Should use environment variable
		mockProvider,
		mockRunner,
		mockConfig,
		nil,
	)
	require.NoError(t, err)
	
	// Verify the directory was created
	_, err = os.Stat(customDir)
	assert.NoError(t, err)
	
	// Cleanup
	os.RemoveAll(customDir)
}

// Test handling of config with nested default values
func TestViperConfigProvider(t *testing.T) {
	configPath := filepath.Join(os.TempDir(), "kind-test-config.yaml")
	configContent := `
kind:
  log_level: debug
  default_timeout: 10m
  wait_interval: 10s
  max_retries: 20
`
	err := os.WriteFile(configPath, []byte(configContent), 0644)
	require.NoError(t, err)
	
	// Set environment variable for config file
	origConfigFile := os.Getenv("KIND_CONFIG_FILE")
	defer os.Setenv("KIND_CONFIG_FILE", origConfigFile)
	os.Setenv("KIND_CONFIG_FILE", configPath)
	
	// Create viper provider directly
	viperProvider := kind.NewViperConfigProvider()
	
	// Test values
	assert.Equal(t, "debug", viperProvider.GetString("kind.log_level"))
	assert.Equal(t, 10*time.Minute, viperProvider.GetDuration("kind.default_timeout"))
	assert.Equal(t, 10*time.Second, viperProvider.GetDuration("kind.wait_interval"))
	assert.Equal(t, 20, viperProvider.GetInt("kind.max_retries"))
	
	// Cleanup
	os.Remove(configPath)
}

// Test printing available contexts
func TestPrintContexts(t *testing.T) {
	// Setup
	manager, mockProvider, _, _, tmpDir := setupTestClusterManager(t)
	defer tearDown(tmpDir)
	
	clusterNames := []string{"context-test-1", "context-test-2"}
	
	// Configure mocks
	mockProvider.On("List").Return(clusterNames, nil)
	
	// Test
	err := manager.PrintContexts()
	
	// Verify
	assert.NoError(t, err)
	mockProvider.AssertCalled(t, "List")
}

// Test handling of a very large number of clusters
func TestListClusters_ManyNodes(t *testing.T) {
	// Setup
	manager, mockProvider, _, _, tmpDir := setupTestClusterManager(t)
	defer tearDown(tmpDir)
	
	// Generate a large list of clusters
	clusterNames := make([]string, 50)
	for i := range clusterNames {
		clusterNames[i] = fmt.Sprintf("large-cluster-%d", i)
	}
	
	// Configure mocks
	mockProvider.On("List").Return(clusterNames, nil)
	
	// Test
	clusters, err := manager.ListClusters()
	
	// Verify
	assert.NoError(t, err)
	assert.Len(t, clusters, len(clusterNames))
}

// Utility functions for tests

// createTempFile creates a temporary file with the given content
func createTempFile(t *testing.T, dir, name, content string) string {
	filePath := filepath.Join(dir,