package e2e

import (
    "bytes"
	"context"
	"fmt"
	"os"
    "os/exec"
	"path/filepath"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	kwait "k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/k3s"
	"github.com/testcontainers/testcontainers-go/wait"
)

// need to install manually helm and kubeconform
const (
   k3sManifests = "/var/lib/rancher/k3s/server/manifests/"
   namespaceName = "backend"
)

func TestWithHelmManifest(t *testing.T) {
    ctx , container := initK3sContainer(t)
    k8s := initK8sClient(t,ctx,container)
    createNamespaces(t,ctx,k8s)
  
    manifestPath := withManifest(t,ctx,container)
    // do not work if required namespaces not exist
    count,data, err := container.Exec(ctx, []string{"kubectl", "apply", "-f", manifestPath})
    fmt.Print("ContainerExec","Count", count , "Data", data)
    if err != nil {
        t.Fatal(err)
    }

    // Clean up the container
    defer func() {
        if err := container.Terminate(ctx); err != nil {
            t.Fatal(err)
        }
    }()
}

func createNamespaces(t *testing.T, ctx context.Context , k8s *kubernetes.Clientset ){
    namespace := &corev1.Namespace{
        ObjectMeta: metav1.ObjectMeta{
            Name: namespaceName,
        },
    }
    
    _, err := k8s.CoreV1().Namespaces().Create(ctx, namespace, metav1.CreateOptions{})
    if err != nil {
        t.Fatalf("failed to create namespace: %v", err)
    }
    nCreated, err = k8s.CoreV1().Namespaces().Get(ctx, namespaceName, metav1.GetOptions{})

    
}
func initK3sContainer(t *testing.T) (ctx context.Context , container *k3s.K3sContainer ){
    ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(3*time.Minute))
    defer cancel()

    k3sContainer, err := k3s.Run(ctx, "docker.io/rancher/k3s:v1.27.1-k3s1")
    if err != nil {
        t.Fatal(err)
    }
    

    // Clean up the container
    defer func() {
        if err := k3sContainer.Terminate(ctx); err != nil {
            t.Fatal(err)
        }
    }()
    return  ctx, k3sContainer
}

func initK8sClient(t *testing.T, ctx context.Context , container *k3s.K3sContainer) (*kubernetes.Clientset) {
    kubeConfigYaml, err := container.GetKubeConfig(ctx)
    if err != nil {
        t.Fatal(err)
    }

    restcfg, err := clientcmd.RESTConfigFromKubeConfig(kubeConfigYaml)
    if err != nil {
        t.Fatal(err)
    }

    k8s, err := kubernetes.NewForConfig(restcfg)
    if err != nil {
        t.Fatal(err)
    }
    return k8s

}


// Copy temp files to a container
// only works for one chart "backend"
func withManifest(t *testing.T,ctx context.Context , container *k3s.K3sContainer)string{
    localPath := renderHelmTemplate(t,ctx,container)
    targetManifestPath := filepath.Join(k3sManifests, filepath.Base(localPath))
	err := container.CopyFileToContainer(ctx, localPath, targetManifestPath , int64(os.ModePerm))
	if err != nil {
		t.Fatal(err)
	}
    return targetManifestPath
}

// RunCommand executes a command and returns its output and any error encountered
func runCommand(command string, args []string, input *bytes.Buffer) (bytes.Buffer, error) {
	cmd := exec.Command(command, args...)
	if input != nil {
		cmd.Stdin = input
	}
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	err := cmd.Run()
	return output, err
}

// The Helm commands below are running in the current terminal and not inside the cluster or container."
func validateAndBuildHelmChart(t *testing.T, path string) bytes.Buffer{
    // This could be removed; you could use the lint package from helm instead.
    lintCmd := exec.Command("helm", "lint", path)
    lintOutput, err := lintCmd.CombinedOutput()
    t.Logf("helm lint output:\n%s", lintOutput)
    if err != nil {
        t.Fatalf("helm lint failed: %s\nOutput: %s", err, lintOutput)
    }
   
    // Run helm template command
	helmOutput, err := runCommand("helm", []string{"template", path}, nil)
	if err != nil {
		t.Fatalf("Failed to run helm template: %v\nOutput: %s", err, helmOutput.String())
	}

	// Run kubeconform command with helm template output
    // This could be removed; you could use the kubeconfig validator package instead.
	kubeconformOutput, err := runCommand("kubeconform", []string{"-strict"}, &helmOutput)
	if err != nil {
		t.Fatalf("Failed to run kubeconform: %v\nOutput: %s", err, kubeconformOutput.String())
	}
    return helmOutput
}
// Create a temporary directory and file to store the generated valid Helm template
func renderHelmTemplate(t *testing.T,ctx context.Context , container *k3s.K3sContainer) string {
      helmChartPath, err :=  filepath.Abs("../../infra/helm_charts/charts/backend")
      if err != nil {
          t.Fatal(err)
      }
      dir, err := os.MkdirTemp("","helm-manifests")
      defer os.RemoveAll(dir)

      fmt.Println("Temp dir name:", dir)
      if err != nil {
          fmt.Println("Temp dir name err", err)
          //t.Fatal(err)
      }
      path := filepath.Join(dir, "backend.yaml")
      output := validateAndBuildHelmChart(t, helmChartPath)
      err = os.WriteFile(path, output.Bytes(), os.ModeTemporary)
      if err != nil {
          t.Fatal(err)
      }
      return path
}

