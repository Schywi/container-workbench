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
    "text/template"
    

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"

    "github.com/joho/godotenv"

	"github.com/testcontainers/testcontainers-go/modules/k3s"
    "github.com/yannh/kubeconform/pkg/validator"

)

// need to install manually helm and kubeconform
const (
   k3sManifests = "/var/lib/rancher/k3s/server/manifests/"
   namespaceName = "argocd"
   dockerURL = "docker.io/rancher/k3s:v1.27.1-k3s1"
   baseChartPath = "../../infra/helm_charts/charts/"
   envPath = "../.env"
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
func lintAndBuildHelmChart(t *testing.T, chartPath string, valuesPath string) (bytes.Buffer,error){
   
    // This could be removed; you could use the lint package from helm instead.
    lintCmd := exec.Command("helm", "lint", chartPath)
    lintOutput, err := lintCmd.CombinedOutput()
    t.Logf("helm lint output:\n%s", lintOutput)
    if err != nil {
        return bytes.Buffer{},fmt.Errorf("helm lint failed: %s\nOutput: %s", err, lintOutput)
    }
   
    // Run helm template command
    // Argocd chart need to have the env values updated first
	helmOutput, err := runCommand("helm", []string{"template", chartPath, "-f", valuesPath}, nil)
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
   // the string should be checked what if it's a wrong one?
      if name == ""{
        t.Fatal("Invalir manifest name") 
      }
      helmChartPath, err :=  filepath.Abs(baseChartPath + name)
      if err != nil {
          t.Fatal(err)
      }
      dir, err := os.MkdirTemp("","helm-manifests")
      if err != nil {
          fmt.Println("Temp dir name err", err)
      }
      path := filepath.Join(dir, name+".yaml")
   
      values := createTemplate()
      envs := getEnvs()
      valuesPath,err := insertHelmValues(values, envs,dir)
      if err != nil {t.Fatal(err)}

      output,err := lintAndBuildHelmChart(t, helmChartPath , valuesPath)
      if err != nil {t.Fatal(err)}
      err = os.WriteFile(path, output.Bytes(), os.ModeTemporary)
      if err != nil {t.Fatal(err)}

      err = validateHelmChart(path)
      if err != nil {t.Fatal(err)}
     
      return path, dir
}

  // Create a temporary directory and file for the YAML output
  // insert helm values to file
  // Check if it works
func insertHelmValues(values string , envs map[string]string, tempPath string) (string,error){
    tmpl, err := template.New("values").Parse(values)
	if err != nil {
		return "",fmt.Errorf("Error parsing template: %v", err)
	}
  
	path := filepath.Join(tempPath, "values.yaml")
	file, err := os.Create(tempPath)
	if err != nil {
		return "",fmt.Errorf("Error creating YAML file: %v", err)
	}
	defer file.Close()

	// Execute the template and write to the file
	err = tmpl.Execute(file, envs)
	if err != nil {
		return "",fmt.Errorf("Error executing template: %v", err)
	}
    return path,nil 
}

func loadEnv(filePath string) {
	if err := godotenv.Load(filePath); err != nil {
		fmt.Errorf("Error loading .env file: %v", err)
        panic(err)
	}
}

// getEnv retrieves the value of the specified environment variable or logs a fatal error if not set.
func getEnvs() map[string]string {
    loadEnv(envPath)
    envs := map[string]string{
		"GITHUB_URL":      os.Getenv("GITHUB_URL"),
		"GITHUB_TOKEN":    os.Getenv("GITHUB_TOKEN"),
		"GITHUB_USERNAME": os.Getenv("GITHUB_USERNAME"),
	}
    for _,env := range envs {
        if env == "" {
            err := "Environment variable %s not set"
            fmt.Errorf(err, env)
            panic(err)
        }
    }
    

	return envs
}

func createTemplate() string{
    return `env:
  GITHUB_URL: "{{ .GITHUB_URL }}"
  GITHUB_TOKEN: "{{ .GITHUB_TOKEN }}"
  GITHUB_USERNAME: "{{ .GITHUB_USERNAME }}"
`
}