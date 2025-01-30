package k3s

import (
    "fmt"
	
	"context"
	"strings"
    "io"
	"os"
	"time"

	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go/modules/k3s"
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
    "k8s.io/client-go/tools/clientcmd"
)

type k3sContainer struct{
    container  *k3s.K3sContainer
    ctx        context.Context
}
var k *k3sContainer
func TestRunCommand(t *testing.T) {
    t.Skip()
	t.Run("Successful Command", func(t *testing.T) {
        // TODO : FIX
        // echo only works on linux
        helmChartPath, err := filepath.Abs("../../infra/helm_charts/charts/backend")
		output, err := runCommand("helm", []string{"template", helmChartPath}, nil)
        t.Logf("helm output:\v%v ", output)
		require.NoError(t, err)
	})

	t.Run("Command with Error", func(t *testing.T) {
		_, err := runCommand("false", []string{}, nil)
		require.Error(t, err, "Expected command to fail")
	})
	
}

// rewrite since code changed
func TestLintAndBuildHelmChart(t *testing.T) {
    t.Skip()
	t.Run("Build Helm Chart", func(t *testing.T) {
		//helmChartPath, err := filepath.Abs("../../infra/helm_charts/charts/backend")
		//require.NoError(t, err)

		//output,err := lintAndBuildHelmChart(t, helmChartPath, "")
       // require.NoError(t, err)
		//assert.NotEmpty(t, output.String(), "Output should not be empty")
	})


}

// works
func TestRenderHelmTemplate(t *testing.T) {
    t.Skip()
    t.Run("Successful Render", func(t *testing.T) {
		name := "argo"
		path, dir := renderHelmTemplate(t,name)
		defer os.RemoveAll(dir)

		assert.FileExists(t, path, "Rendered Helm template file should exist")
        assert.Contains(t, path, dir, "Rendered path should be within the temp directory")
	})
}

// initialize k3scontainer struct
func TestInitK3sContainer(t *testing.T) {
	t.Skip()
    ctx := context.Background()
  //  ctx, k3sContainer,err := initK3sContainer()
  //  defer k3sContainer.Terminate(ctx)
   // assert.NoError(t, err, "K3s container should not fail")
  //  k.container = k3sContainer
   // k.ctx = ctx

	t.Run("Initialize K3s Container Successfully", func(t *testing.T) {
		// Assert that the container is running
        assert.NotNil(t,k.container)
		state, err := k.container.State(ctx)
		require.NoError(t, err)
		assert.True(t, state.Running, "K3s container should be running")
	})

	t.Run("Timeout During K3s Initialization", func(t *testing.T) {
        t.Skip()
		// Test a short timeout scenario to simulate timeout failure
		ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(1*time.Second))
		defer cancel()

		_, err := k3s.Run(ctx, dockerURL)
		assert.Error(t, err, "Expected error due to timeout during K3s initialization")
	})
}








func TestInitK8sClient(t *testing.T) {
	t.Skip()
    ctx := context.Background()
	t.Run("Initialize Kubernetes Client Successfully", func(t *testing.T) {
		k8sClient := initK8sClient(t, ctx, k.container)

		// Check if client can list namespaces, ensuring connectivity
		nsList, err := k8sClient.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
		require.NoError(t, err)
		assert.NotEmpty(t, nsList.Items, "Expected to find namespaces in the cluster")
	})

	t.Run("Invalid KubeConfig Data", func(t *testing.T) {
		kubeConfigYaml := []byte("invalid-config")
		_, err := clientcmd.RESTConfigFromKubeConfig(kubeConfigYaml)
		require.Error(t, err, "Expected an error due to invalid kubeconfig")
	})
}


func TestCreateNamespace(t *testing.T) {
	t.Skip()
    ctx := context.Background()
	t.Run("Create New Namespace", func(t *testing.T) {
		k8sClient := initK8sClient(t, ctx, k.container)
		createNamespace(ctx, k8sClient)

		// Verify namespace creation
		ns, err := k8sClient.CoreV1().Namespaces().Get(ctx, namespaceName, metav1.GetOptions{})
		require.NoError(t, err, "Expected to find created namespace")
		assert.Equal(t, namespaceName, ns.Name, "Namespace name should match")
	})

	t.Run("Namespace Already Exists", func(t *testing.T) {
		k8sClient := initK8sClient(t, ctx, k.container)
		// Attempt to create it again and expect errors
		err := createNamespace(ctx, k8sClient)
        assert.NotNil(t, err)
        assert.Error(t,err)
	})
}




func normalizePath(path string) string {
	// Normalize the path to use forward slashes for comparison
	return filepath.ToSlash(path)
}

func installArgoCD(t *testing.T,ctx context.Context , container *k3s.K3sContainer){
	// Whenever argoCD dependencys change 
	// run  helm repo add argo-cd https://argoproj.github.io/argo-helm
    // helm dep update charts/argo-cd/

	// helm template root-app/ | kubectl apply -f -
	// need to install argocd chart first
	// then install the root-app 
	manifestName := "root-app"
	path := withManifest(t,ctx,k.container,manifestName)
	count,data, err := k.container.Exec(ctx, []string{"kubectl", "apply", "-f", path})
	if err != nil {
        t.Fatal(err)
    }
    if b, err := io.ReadAll(data); err == nil {
        t.Logf("kubectl apply output: %s", string(b))
        fmt.Print("ContainerExec","Count", count , "Data", string(b))
    } 

	// Should check for the status of the applications argo-CD and root-app 
	// after it should delete the secrets created by helm
    _,data, err = k.container.Exec(ctx, []string{"kubectl", "delete", "secret", "-l", "owner=helm,name=argo-cd"})
	if b, err := io.ReadAll(data); err == nil {
        fmt.Print("ContainerExec","Delete", string(b))
    } 
}





func TestInsertHelmValues(t *testing.T) {
	t.Skip()
	tests := []struct {
		name           string
		templateStr    string
		envs           map[string]string
		expectedContent string
		expectedError  bool
	}{
		{ // works
			name:           "Success",
			templateStr:    `key: {{ .key }}`,
			envs:           map[string]string{"key": "value"},
			expectedContent: "key: value",
			expectedError:  false,
		},
		/*{
			name:           "Invalid Template",
			templateStr:    `key: {{ .key`, // Missing closing brace
			envs:           map[string]string{"key": "value"},
			expectedContent: "",
			expectedError:  true,
		},
		{
			name:           "Error Creating File",
			templateStr:    `key: {{ .key }}`,
			envs:           map[string]string{"key": "value"},
			expectedContent: "",
			expectedError:  true,
		},
	{
			name:           "Error Executing Template",
			templateStr:    `key: {{ .undefinedKey }}`,
			envs:           map[string]string{}, // Undefined variable
			expectedContent: "",
			expectedError:  true,
		},*/
	}

	// need to rewrite 
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.expectedError {
				// Temporarily change tempPath to an invalid path
				path, err := insertHelmValues(tt.templateStr, tt.envs, "/invalid/path")
				assert.Equal(t,"",path)
				assert.Error(t, err)
				assert.Empty(t, path)
				} else {
				tempDir := t.TempDir()
				path, err := insertHelmValues(tt.templateStr, tt.envs, tempDir)
				assert.NotEqual(t,"",path)
				assert.NoError(t, err)
				data, readErr := os.ReadFile(path)
				require.NoError(t, readErr)
				assert.Equal(t, tt.expectedContent, strings.TrimSpace(string(data)))
			}
		})
	}
}

func execCommandAndValidateOutput(t *testing.T, ctx context.Context, k *k3s.K3sContainer, args []string) {
	count, data, err := k.Exec(ctx, args)
    if err != nil {
        t.Fatalf("Failed to execute command: %v", err)
    }
	output, err := io.ReadAll(data)
	if err != nil {
        t.Fatalf("Failed to read command output: %v", err)
    }
	result := string(output)
	t.Logf("Command result %s",output)
	if strings.Contains(result, "error") || strings.Contains(result, "invalid") {
            t.Errorf("Error found in kubectl apply result")
    }
   
    t.Logf("Executed command: %v\nOutput count: %d\nOutput: %s\n", args, count, result)
}
// Need to apply argocd and root-app at least one time to make argocd manage itself
func TestWithHelmManifest(t *testing.T) {
	t.Skip()
    t.Logf("TestWithHElm")
	ctx := context.Background()
	// manifestName := "argocd"
    manifestName := "argocd"
    path := withManifest(t,ctx,k.container,manifestName)
    t.Run("WithManifest", func(t *testing.T) {
        assert.Contains(t, normalizePath(path),  normalizePath(k3sManifests+manifestName+".yaml"), "Target manifest path should contain k3sManifests path")
	})
	t.Logf("BeforeApply")
	 
	cApply := []string{"kubectl", "apply", "-f", path}
	execCommandAndValidateOutput(t,ctx,k.container,cApply)
	t.Logf("BeforeSecrets")
	
	time.Sleep(240*time.Second)
	manifestName = "rootapp"
    path = withManifest(t,ctx,k.container,manifestName)
    t.Run("WithManifest", func(t *testing.T) {
        assert.Contains(t, normalizePath(path),  normalizePath(k3sManifests+manifestName+".yaml"), "Target manifest path should contain k3sManifests path")
	})
	root:= []string{"kubectl", "apply", "-f", path}
	execCommandAndValidateOutput(t,ctx,k.container,root)
	fmt.Print("BeforeSecrets")

	time.Sleep(1200*time.Second)
	cGetall := []string{"kubectl", "get", "applications"}
	execCommandAndValidateOutput(t,ctx,k.container,cGetall)
	assert.True(t,false)
}



