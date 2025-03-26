package main

import (
	 
	"log"
	"os"
	"os/exec"
	"time"
 
	"sigs.k8s.io/kind/pkg/cluster"
        kindlog "sigs.k8s.io/kind/pkg/log"
	 
)

func main() {
	mlopsPath := "mnt/DATA/artisy/backend/mlops/kserve/"
	mlopScript := "mnt/DATA/artisy/backend/golang/internals/infra/kind/scripts/kserve.sh"
	
	// Create KServe cluster
	createCluster("kserve-cluster", "", mlopScript, mlopsPath+"inference.yaml")
	log.Println("All tests completed!")
}

func createCluster(clusterName, configYAML, shellScript, manifestYAML string) {
	 
        stdLogger := log.New(os.Stdout, "[kind] ", log.LstdFlags)

	// Wrap it in our kindLogger so it implements kindlog.Logger.
	logger := &kindLogger{logger: stdLogger}
	provider := cluster.NewProvider(cluster.ProviderWithLogger(logger))
        kubeconfigPath, err := provider.KubeConfig(clusterName, false)
        if err != nil {
        log.Fatalf("Failed to get kubeconfig for cluster %s: %v", clusterName, err)
        }
        // delete the cluster if it already existis
        provider.Delete(clusterName, kubeconfigPath)
        return

	// Create raw config from the config YAML file
	//rawConfig, err := os.ReadFile(configYAML)
	//if err != nil {
	//	log.Fatalf("Failed to read config file: %v", err)
	//}

	// Create Kind cluster with raw config
        // cluster.CreateWithRawConfig(rawConfig)
	if err := provider.Create(clusterName); err != nil {
		log.Fatalf("Failed to create cluster %s: %v", clusterName, err)
	}
	//defer provider.Delete(clusterName, kubeconfigPath)

	// Run shell script
        // Are you sure this will run on the cluster?
        // Maybe we do not need it if he helm is running locally
	// setup := "mnt/DATA/artisy/backend/golang/internals/infra/kind/scripts/helm.sh"
	//runCommand("./" + setup) // setup scripts
        log.Printf("Shell script: %v", shellScript)
	runCommand("./" + shellScript)
        runCommand("kubectl cluster-info --context ", "kind-"+clusterName)
        time.Sleep(60 * time.Second) 
	// Apply Kubernetes manifests
	runCommand("kubectl", "apply", "-f", manifestYAML)
	time.Sleep(10 * time.Second) // Wait for resources to be ready

	// Run tests (e.g., go test)
	//runCommand("go", "test", "-v", "./your-test-package")
}

func runCommand(name string, args ...string) {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("Failed to run command: %v", err)
	}
}




// kindLogger wraps a standard log.Logger and implements kindlog.Logger.
type kindLogger struct {
	logger *log.Logger
}

func (k *kindLogger) Warn(message string) {
	k.logger.Println("WARN: " + message)
}

func (k *kindLogger) Warnf(format string, args ...interface{}) {
	k.logger.Printf("WARN: "+format, args...)
}

func (k *kindLogger) Error(message string) {
	k.logger.Println("ERROR: " + message)
}

func (k *kindLogger) Errorf(format string, args ...interface{}) {
	k.logger.Printf("ERROR: "+format, args...)
}

// V returns an InfoLogger for the given level.
// For simplicity, this implementation always returns an enabled infoLogger.
func (k *kindLogger) V(level kindlog.Level) kindlog.InfoLogger {
	return &infoLogger{logger: k.logger, enabled: true}
}

// infoLogger implements kindlog.InfoLogger.
type infoLogger struct {
	logger  *log.Logger
	enabled bool
}

func (i *infoLogger) Info(message string) {
	i.logger.Println("INFO: " + message)
}

func (i *infoLogger) Infof(format string, args ...interface{}) {
	i.logger.Printf("INFO: "+format, args...)
}

func (i *infoLogger) Enabled() bool {
	return i.enabled
}