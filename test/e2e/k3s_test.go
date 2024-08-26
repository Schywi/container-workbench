package e2e

import (
    "fmt"
	
	"context"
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

func TestLintAndBuildHelmChart(t *testing.T) {
    t.Skip()
	t.Run("Build Helm Chart", func(t *testing.T) {
		helmChartPath, err := filepath.Abs("../../infra/helm_charts/charts/backend")
		require.NoError(t, err)

		output,err := lintAndBuildHelmChart(t, helmChartPath)
        require.NoError(t, err)
		assert.NotEmpty(t, output.String(), "Output should not be empty")
	})


}

// works
func TestRenderHelmTemplate(t *testing.T) {
    t.Skip()
    t.Run("Successful Render", func(t *testing.T) {
		path, dir := renderHelmTemplate(t)
		defer os.RemoveAll(dir)

		assert.FileExists(t, path, "Rendered Helm template file should exist")
        assert.Contains(t, path, dir, "Rendered path should be within the temp directory")
	})
}

// initialize k3scontainer struct
func TestInitK3sContainer(t *testing.T) {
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

// TODO:
// Add Opentelimetry
// Try to reach or ping containers created
// Check for status of containers or resources created
// Add Invalid helm chart to see if it get caught
// Add redis and postgress helm charts
// Create configmap and secret to connect Backend chart with redis and postgress
// Create argoCD chart to deploy backend
// After database are already working inside the cluster - add e2e of session page to test the container back and frontend
// Change backend code to allow using the secret envs.
// CHECK https://www.arthurkoziel.com/setting-up-argocd-with-helm/ 
// CHECK https://medium.com/@qdrddr/argocd-app-with-helm-from-oci-repo-e52066647d99
// Create webhook to update the argocd when github triggers the action - https://argo-cd.readthedocs.io/en/stable/operator-manual/webhook/
// Add Github Authentication to argoCd https://argo-cd.readthedocs.io/en/stable/user-guide/private-repositories/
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



func TestWithHelmManifest(t *testing.T) {
    ctx := context.Background()
	manifestName := "argocd"
    path := withManifest(t,ctx,k.container,manifestName)
    t.Run("WithManifest", func(t *testing.T) {
        assert.Contains(t, normalizePath(path),  normalizePath(k3sManifests+manifestName+".yaml"), "Target manifest path should contain k3sManifests path")
	})

    // do not work if required namespaces not exist
    count,data, err := k.container.Exec(ctx, []string{"kubectl", "apply", "-f", path})
    
    if b, err := io.ReadAll(data); err == nil {
        t.Logf("kubectl apply output: %s", string(b))
        fmt.Print("ContainerExec","Count", count , "Data", string(b))
    } 

    if err != nil {
        t.Fatal(err)
    }
}



