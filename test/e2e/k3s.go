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
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"

	"github.com/testcontainers/testcontainers-go/modules/k3s"
    "github.com/yannh/kubeconform/pkg/validator"

)

// need to install manually helm and kubeconform
const (
   k3sManifests = "/var/lib/rancher/k3s/server/manifests/"
   namespaceName = "argocd"
   dockerURL = "docker.io/rancher/k3s:v1.27.1-k3s1"
)

// Create the helm chart namespace if it not exist
func createNamespace(ctx context.Context , k8s *kubernetes.Clientset ) error{
    namespace := &corev1.Namespace{
        ObjectMeta: metav1.ObjectMeta{
            Name: namespaceName,
        },
    }
    
    _, err := k8s.CoreV1().Namespaces().Create(ctx, namespace, metav1.CreateOptions{})
    if err != nil {
        return fmt.Errorf("failed to create namespace: %v", err)
    }
    return nil
}

func initK3sContainer() (ctx context.Context , container *k3s.K3sContainer, err error ){
    ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(3*time.Minute))
    defer cancel()

    k3sContainer, err := k3s.Run(ctx, dockerURL)
    if err != nil {
       return nil,nil,err
    }
    
    return  ctx, k3sContainer, nil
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
func withManifest(t *testing.T,ctx context.Context , container *k3s.K3sContainer, name string) string{
    pFile,pDir := renderHelmTemplate(t, name)
    targetManifestPath := filepath.Join(k3sManifests, filepath.Base(pFile))
	err := container.CopyFileToContainer(ctx, pFile, targetManifestPath , int64(os.ModePerm))
	if err != nil {
		t.Fatal(err)
	}
    defer os.RemoveAll(pDir)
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
func lintAndBuildHelmChart(t *testing.T, path string) (bytes.Buffer,error){
    // This could be removed; you could use the lint package from helm instead.
    lintCmd := exec.Command("helm", "lint", path)
    lintOutput, err := lintCmd.CombinedOutput()
    t.Logf("helm lint output:\n%s", lintOutput)
    if err != nil {
        return bytes.Buffer{},fmt.Errorf("helm lint failed: %s\nOutput: %s", err, lintOutput)
    }
   
    // Run helm template command
	helmOutput, err := runCommand("helm", []string{"template", path}, nil)
	if err != nil {
		return bytes.Buffer{},fmt.Errorf("Failed to run helm template: %v\nOutput: %s", err, helmOutput.String())

	}

    return helmOutput, nil
}

// work with only one file
func validateHelmChart(filepath string) error{
    f, err := os.Open(filepath)
	if err != nil {
		return fmt.Errorf("failed opening %s: %s", filepath, err)
	}

	v, err := validator.New(nil, validator.Opts{Strict: true})
	if err != nil {
		return fmt.Errorf("failed initializing validator: %s", err)
	}
	for i, res := range v.Validate(filepath, f) { // A file might contain multiple resources
		// File starts with ---, the parser assumes a first empty resource
		if res.Status == validator.Invalid {
			return fmt.Errorf("resource %d in file %s is not valid: %s", i, filepath, res.Err)
		}
		if res.Status == validator.Error {
			return fmt.Errorf("error while processing resource %d in file %s: %s", i, filepath, res.Err)
		}
	}
    return nil
}


// Create a temporary directory and file to store the generated valid Helm template
func renderHelmTemplate(t *testing.T, name string) (string,string) {
      if name == ""{
        // the string should be checked what if it's a wrong one?
        t.Fatal("Invalir manifest name") 
      }
      helmChartPath, err :=  filepath.Abs("../../infra/helm_charts/charts/" + name)
      if err != nil {
          t.Fatal(err)
      }
      dir, err := os.MkdirTemp("","helm-manifests")
      //defer os.RemoveAll(dir)
      
      fmt.Println("Temp dir name:", dir)
      if err != nil {
          fmt.Println("Temp dir name err", err)
          //t.Fatal(err)
      }
      path := filepath.Join(dir, name+".yaml")
      fmt.Println("Temp dir name:", path)
      output,err := lintAndBuildHelmChart(t, helmChartPath)
      if err != nil {
        t.Fatal(err)
     }
      err = os.WriteFile(path, output.Bytes(), os.ModeTemporary)
      if err != nil {
        t.Fatal(err)
     }

      err = validateHelmChart(path)
      if err != nil {
        t.Fatal(err)
     }
     
      return path, dir
}

