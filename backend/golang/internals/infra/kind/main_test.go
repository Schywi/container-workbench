package kind

import (
        "context"
      
        "os"
        "testing"
        "time"

        "yourproject/infra/kind"
        "github.com/stretchr/testify/assert"
        "os/exec"


	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/kind/pkg/apis/config/v1alpha4"
         
)

func TestIntegrationCreateClusters(t *testing.T) {
        // Create a temporary directory for kubeconfigs
        tmpDir, err := os.MkdirTemp("", "kind-integration-test")
        if err != nil {
                t.Fatalf("Failed to create temp dir: %v", err)
        }
        defer os.RemoveAll(tmpDir)

        // Create the cluster manager
        manager, err := kind.NewClusterManager(tmpDir)
        if err != nil {
                t.Fatalf("Failed to create cluster manager: %v", err)
        }

        // Define cluster configurations
        clusters := []kind.ClusterConfig{
                {
                        Name:          "integration-test-1",
                        APIServerPort: 6443,
                        Timeout:       5 * time.Minute,
                },
                {
                        Name:          "integration-test-2",
                        APIServerPort: 6444,
                        Timeout:       5 * time.Minute,
                },
        }

        // Create clusters
        clusterInfos, err := manager.CreateClusters(context.Background(), clusters)
        if err != nil {
                t.Fatalf("Failed to create clusters: %v", err)
        }

        // Verify cluster creation
        assert.Len(t, clusterInfos, 2)
        assert.Equal(t, "integration-test-1", clusterInfos[0].Name)
        assert.Equal(t, "integration-test-2", clusterInfos[1].Name)

        // Verify kubeconfig files
        for _, info := range clusterInfos {
                _, err := os.Stat(info.KubeConfigPath)
                assert.NoError(t, err)
        }

        //Verify context
        for _, info := range clusterInfos {
                cmd := exec.Command("kubectl", "--kubeconfig", info.KubeConfigPath, "config", "current-context")
                out, err := cmd.CombinedOutput()
                assert.NoError(t,err)
                assert.Equal(t, info.Context+"\n", string(out))
        }

        // Cleanup
        for _, cfg := range clusters {
                err := manager.DeleteCluster(cfg.Name)
                assert.NoError(t, err)
        }
}

func TestIntegrationRunScriptsAndManifests(t *testing.T) {
        // Create a temporary directory for kubeconfigs
        tmpDir, err := os.MkdirTemp("", "kind-integration-test")
        if err != nil {
                t.Fatalf("Failed to create temp dir: %v", err)
        }
        defer os.RemoveAll(tmpDir)

        // Create the cluster manager
        manager, err := kind.NewClusterManager(tmpDir)
        if err != nil {
                t.Fatalf("Failed to create cluster manager: %v", err)
        }

        // Create a temporary setup script
        tmpScript, err := os.CreateTemp("", "setup-script.sh")
        if err != nil {
                t.Fatalf("Failed to create temp script: %v", err)
        }
        defer os.Remove(tmpScript.Name())
        tmpScript.WriteString("#!/bin/bash\nkubectl create namespace test-ns")
        tmpScript.Chmod(0755)

        // create a temporary manifest file.
        tmpManifest, err := os.CreateTemp("", "manifest.yaml")
        if err != nil {
                t.Fatalf("Failed to create temp manifest: %v", err)
        }
        defer os.Remove(tmpManifest.Name())
        tmpManifest.WriteString(`apiVersion: v1
kind: Pod
metadata:
  name: test-pod
  namespace: test-ns
spec:
  containers:
  - name: nginx
    image: nginx
`)

        // Define cluster configuration
        cluster := kind.ClusterConfig{
                Name:          "integration-test-3",
                APIServerPort: 6445,
                Timeout:       5 * time.Minute,
                SetupScript:   tmpScript.Name(),
                ManifestPath: tmpManifest.Name(),
        }

        // Create cluster
        clusterInfo, err := manager.CreateCluster(context.Background(), cluster)
        if err != nil {
                t.Fatalf("Failed to create cluster: %v", err)
        }

        // Verify namespace and pod creation
        cmd := exec.Command("kubectl", "--kubeconfig", clusterInfo.KubeConfigPath, "get", "namespace", "test-ns")
        err = cmd.Run()
        assert.NoError(t, err)

        cmd = exec.Command("kubectl", "--kubeconfig", clusterInfo.KubeConfigPath, "get", "pod", "test-pod", "-n", "test-ns")
        err = cmd.Run()
        assert.NoError(t, err)

        // Cleanup
        err = manager.DeleteCluster(cluster.Name)
        assert.NoError(t, err)
}

 

// Mock implementations for testing
type MockKindProvider struct {
	mock.Mock
}

func (m *MockKindProvider) Create(name string, options ...any) error {
	args := m.Called(name, options)
	return args.Error(0)
}

func (m *MockKindProvider) Delete(name, kubeConfigPath string) error {
	args := m.Called(name, kubeConfigPath)
	return args.Error(0)
}

func (m *MockKindProvider) ExportKubeConfig(name, kubeConfigPath string) error {
	args := m.Called(name, kubeConfigPath)
	return args.Error(0)
}

func (m *MockKindProvider) List() ([]string, error) {
	args := m.Called()
	return args.Get(0).([]string), args.Error(1)
}

type MockCommandRunner struct {
	mock.Mock
}

func (m *MockCommandRunner) RunWithEnv(env []string, name string, args ...string) error {
	callArgs := m.Called(env, name, args)
	return callArgs.Error(0)
}

type MockConfigProvider struct {
	mock.Mock
}

func (m *MockConfigProvider) GetString(key string) string {
	args := m.Called(key)
	return args.String(0)
}

func (m *MockConfigProvider) GetInt(key string) int {
	args := m.Called(key)
	return args.Int(0)
}

func (m *MockConfigProvider) GetBool(key string) bool {
	args := m.Called(key)
	return args.Bool(0)
}

func (m *MockConfigProvider) GetDuration(key string) time.Duration {
	args := m.Called(key)
	return args.Get(0).(time.Duration)
}

// Test setup
func setupTestClusterManager(t *testing.T) (
	*kind.ClusterManager,
	*MockKindProvider,
	*MockCommandRunner,
	*MockConfigProvider,
	string,
) {
	mockProvider := new(MockKindProvider)
	mockRunner := new(MockCommandRunner)
	mockConfig := new(MockConfigProvider)
	
	// Default behavior for config provider
	mockConfig.On("GetBool", "kind.merge_kubeconfig").Return(false).Maybe()
	mockConfig.On("GetDuration", "kind.wait_timeout").Return(10 * time.Second).Maybe()
	mockConfig.On("GetString", mock.Anything).Return("").Maybe()
	mockConfig.On("GetInt", mock.Anything).Return(0).Maybe()
	
	// Create a temporary directory for kubeconfigs
	tmpDir, err := os.MkdirTemp("", "kind-test-*")
	require.NoError(t, err, "Failed to create temp directory")
	
	// Create ClusterManager with mocks
	manager, err := kind.NewClusterManagerWithDeps(
		tmpDir,
		mockProvider,
		mockRunner,
		mockConfig,
		nil, // Use default logger
	)
	require.NoError(t, err, "Failed to create ClusterManager")
	
	return manager, mockProvider, mockRunner, mockConfig, tmpDir
}

// Clean up after tests
func tearDown(tmpDir string) {
	os.RemoveAll(tmpDir)
}

// ESSENTIAL TESTS (20% that provide 80% coverage)

// Test creating a single cluster with minimal configuration
func TestCreateCluster_Basic(t *testing.T) {
	// Setup
	manager, mockProvider, mockRunner, _, tmpDir := setupTestClusterManager(t)
	defer tearDown(tmpDir)
	
	clusterName := "test-cluster"
	
	// Configure mocks
	mockProvider.On("Create", clusterName, mock.Anything).Return(nil)
	mockProvider.On("ExportKubeConfig", clusterName, mock.Anything).Return(nil)
	mockRunner.On("RunWithEnv", mock.Anything, "kubectl", mock.Anything).Return(nil)
	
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
	assert.Contains(t, info.KubeConfigPath, clusterName)
	mockProvider.AssertCalled(t, "Create", clusterName, mock.Anything)
	mockProvider.AssertCalled(t, "ExportKubeConfig", clusterName, mock.Anything)
}

// Test validation of cluster configuration
func TestClusterConfig_Validate(t *testing.T) {
	tests := []struct {
		name        string
		config      kind.ClusterConfig
		expectError bool
	}{
		{
			name: "Valid configuration",
			config: kind.ClusterConfig{
				Name:          "test-cluster",
				APIServerPort: 8443,
				Timeout:       30 * time.Second,
			},
			expectError: false,
		},
		{
			name: "Empty cluster name",
			config: kind.ClusterConfig{
				Name:    "",
				Timeout: 30 * time.Second,
			},
			expectError: true,
		},
		{
			name: "Invalid port number",
			config: kind.ClusterConfig{
				Name:          "test-cluster",
				APIServerPort: 80, // Less than 1024
				Timeout:       30 * time.Second,
			},
			expectError: true,
		},
		{
			name: "Non-existent config path",
			config: kind.ClusterConfig{
				Name:       "test-cluster",
				ConfigPath: "/non/existent/path/config.yaml",
				Timeout:    30 * time.Second,
			},
			expectError: true,
		},
	}
	
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.config.Validate()
			if tc.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// Test listing clusters
func TestListClusters(t *testing.T) {
	// Setup
	manager, mockProvider, _, _, tmpDir := setupTestClusterManager(t)
	defer tearDown(tmpDir)
	
	clusterNames := []string{"cluster1", "cluster2", "cluster3"}
	
	// Configure mocks
	mockProvider.On("List").Return(clusterNames, nil)
	
	// Test
	clusters, err := manager.ListClusters()
	
	// Verify
	assert.NoError(t, err)
	assert.Len(t, clusters, len(clusterNames))
	
	for i, cluster := range clusters {
		assert.Equal(t, clusterNames[i], cluster.Name)
		assert.Equal(t, filepath.Join(tmpDir, clusterNames[i]+".yaml"), cluster.KubeConfigPath)
		assert.Equal(t, "kind-"+clusterNames[i], cluster.Context)
		assert.Contains(t, cluster.APIServerURL, "localhost")
	}
}

// Test deleting a cluster
func TestDeleteCluster(t *testing.T) {
	// Setup
	manager, mockProvider, _, _, tmpDir := setupTestClusterManager(t)
	defer tearDown(tmpDir)
	
	clusterName := "test-cluster"
	
	// Configure mocks
	mockProvider.On("Delete", clusterName, "").Return(nil)
	
	// Test
	err := manager.DeleteCluster(clusterName)
	
	// Verify
	assert.NoError(t, err)
	mockProvider.AssertCalled(t, "Delete", clusterName, "")
}

// Test creating clusters with custom configuration
func TestCreateCluster_WithCustomConfig(t *testing.T) {
	// Setup
	manager, mockProvider, mockRunner, _, tmpDir := setupTestClusterManager(t)
	defer tearDown(tmpDir)
	
	clusterName := "test-custom-cluster"
	
	// Create a temporary config file
	configContent := `kind: Cluster
apiVersion: kind.x-k8s.io/v1alpha4
nodes:
- role: control-plane
- role: worker
- role: worker`
	
	configPath := filepath.Join(tmpDir, "kind-config.yaml")
	err := os.WriteFile(configPath, []byte(configContent), 0644)
	require.NoError(t, err)
	
	// Configure mocks
	mockProvider.On("Create", clusterName, mock.Anything).Return(nil)
	mockProvider.On("ExportKubeConfig", clusterName, mock.Anything).Return(nil)
	mockRunner.On("RunWithEnv", mock.Anything, "kubectl", mock.Anything).Return(nil)
	
	// Create cluster config
	cfg := kind.ClusterConfig{
		Name:          clusterName,
		ConfigPath:    configPath,
		APIServerPort: 8443,
		Timeout:       30 * time.Second,
	}
	
	// Test
	info, err := manager.CreateCluster(context.Background(), cfg)
	
	// Verify
	assert.NoError(t, err)
	assert.Equal(t, clusterName, info.Name)
	mockProvider.AssertCalled(t, "Create", clusterName, mock.Anything)
}