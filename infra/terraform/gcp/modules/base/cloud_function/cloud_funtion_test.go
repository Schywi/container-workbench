// main_test.go
package test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gruntwork-io/terratest/modules/gcp"
	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/assert"
)

func TestCloudFunctionCreation(t *testing.T) {
	t.Parallel()

	terraformOptions := &terraform.Options{
		// Path to the Terraform code directory
		TerraformDir: "../path_to_terraform_code_directory",
		// Variables for Terraform
		Vars: map[string]interface{}{
			"name":                   "test-function",
			"project_id":             "your-project-id",
			"location":               "us-central1",
			"runtime":                "nodejs14",
			// Add other variables as needed
		},
		// Retryable errors to handle common retryable errors in Terraform testing
		RetryableTerraformErrors: map[string]string{
			"Error applying plan": "Example of a retryable error message",
		},
	}

	// Defer destroy of Terraform resources
	defer terraform.Destroy(t, terraformOptions)

	// Initialize and apply Terraform configuration
	terraform.InitAndApply(t, terraformOptions)

	// Run Terraform output to get Cloud Function details
	functionName := terraform.Output(t, terraformOptions, "function_name")
	functionProject := terraform.Output(t, terraformOptions, "function_project")
	// Add other output variables needed for validation

	// Validate the Cloud Function details
	assert.Equal(t, "test-function", functionName)
	assert.Equal(t, "your-project-id", functionProject)
	// Add assertions for other output variables
}
