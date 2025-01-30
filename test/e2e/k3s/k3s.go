package k3s

import (
	"bytes"
	"context"
	"fmt"
	"os"
	//"strings"

	"os/exec"
	"path/filepath"
	"testing"
	"text/template"
	"time"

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


// Creates a temporary directory and returns its path
func createTempDir(t *testing.T) string {
    dir, err := os.MkdirTemp("", "helm-manifests")
    t.Logf("createTempDir: %s", dir)
    checkError(t, err, "Failed to create temporary directory")
    return dir
}

// Renders Helm values if required by the chart
func renderHelmValuesIfNeeded(t *testing.T, chartName, tempDir string) string {
    if chartName == "argocd" {
        values := createTemplate()
        envs := getEnvs()
        valuesPath, err := insertHelmValues(values, envs, tempDir)
        if valuesPath == "" {
            checkError(t, err, "Failed to insert Helm values")
        }
        return valuesPath
    }
    return ""
}

// Constructs the Helm chart path
func getHelmChartPath(t *testing.T, chartName string) string {
    helmChartPath, err := filepath.Abs(baseChartPath + chartName)
    t.Logf("getHelmChartPath: %s", helmChartPath)
    checkError(t, err, "Failed to resolve Helm chart path")
    return helmChartPath
}

// Writes Helm output to a file in the specified directory
func writeHelmOutputToFile(t *testing.T, output bytes.Buffer, dir, fileName string) string {
    path := filepath.Join(dir, fileName+".yaml")
    err := os.WriteFile(path, output.Bytes(), os.ModeTemporary)
    t.Logf("writeHelmOutputToFile: %s", path)
    checkError(t, err, "Failed to write Helm output to file")
    return path
}

// Lints and builds the Helm chart with optional values
func lintAndBuildHelmChart(t *testing.T, chartPath string, valuesPath string) bytes.Buffer {
    t.Log("lintAndBuildHelmChart input: ", chartPath )
    lintCmd := exec.Command("helm", "lint", chartPath)
    lintOutput, err := lintCmd.CombinedOutput()
    t.Log("helm lint output: ", string(lintOutput))
    
    checkError(t, err, "Helm lint failed")

    args := []string{"template", chartPath, "--include-crds"}
    if valuesPath != "" {
        args = append(args, "-f", valuesPath)
    }

    helmOutput, err := runCommand("helm", args, nil)
    checkError(t, err, "Failed to run helm template")

    return helmOutput
}

// Main function that orchestrates the Helm template rendering
func renderHelmTemplate(t *testing.T, chartName string) (string, string) {
    tempDir := createTempDir(t)
    t.Log("renderHelmTemplate-tempDir: ", tempDir)
    valuesPath := renderHelmValuesIfNeeded(t, chartName, tempDir)
    t.Log("renderHelmTemplate-valuesPath: ", valuesPath)
    helmChartPath := getHelmChartPath(t, chartName)
    t.Log("renderHelmTemplate-helmChartPath:", helmChartPath)
    helmOutput := lintAndBuildHelmChart(t, helmChartPath, valuesPath)

    outputPath := writeHelmOutputToFile(t, helmOutput, tempDir, chartName)

    return outputPath, tempDir
}

// Error handling is simplified and reused through this function
func checkError(t *testing.T, err error, message string) {
    if err != nil {
        t.Fatalf("%s: %v", message, err)
    }
}


  // Create a temporary directory and file for the YAML output
  // insert helm values to file
func insertHelmValues(values string , envs map[string]string, tempPath string) (string,error){
    tmpl, err := template.New("values").Parse(values)
	if err != nil {
		return "",fmt.Errorf("Error parsing template: %v", err)
	}
  
	path := filepath.Join(tempPath, "values.yaml")
	file, err := os.Create(path)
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