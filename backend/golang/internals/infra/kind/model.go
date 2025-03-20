package kind

import (
	"fmt"
	"os"
	"time"

	"github.com/go-playground/validator/v10"
)

// Custom validation function to check if a file exists.
func fileExists(fl validator.FieldLevel) bool {
	if fl.Field().String() == "" {
		return true // Ignore empty fields, use "required" tag for mandatory fields
	}
	_, err := os.Stat(fl.Field().String())
	return !os.IsNotExist(err)
}

// ClusterConfig holds configuration for a Kind cluster.
type ClusterConfig struct {
	Name          string        `validate:"required"`
	ConfigPath    string        `validate:"omitempty,fileexists"`
	SetupScript   string        `validate:"omitempty,fileexists"`
	ManifestPath  string        `validate:"omitempty,fileexists"`
	APIServerPort int           `validate:"omitempty,min=1024,max=65535"`
	DeleteAfter   bool
	TestPackage   string
	Timeout       time.Duration `validate:"required"`
}

// Validate checks if the cluster configuration is valid.
func (c *ClusterConfig) Validate() error {
	validate := validator.New()
	validate.RegisterValidation("fileexists", fileExists)

	if err := validate.Struct(c); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}
	return nil
}

// ClusterInfo contains information about a created cluster.
type ClusterInfo struct {
	Name           string
	KubeConfigPath string
	APIServerURL   string
	Context        string
}