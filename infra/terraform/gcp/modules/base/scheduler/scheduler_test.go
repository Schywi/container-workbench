package test

import (
	"testing"

	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/assert"
)

func TestScheduledJob(t *testing.T) {
	t.Parallel()

	// Define Terraform options with the path to your Terraform code and variables
	terraformOptions := &terraform.Options{
		TerraformDir: "../path/to/your/terraform/code",
		Vars: map[string]interface{}{
			"job_name":              "your-job-name",
			"job_description":       "your-job-description",
			// Add other variables as needed
		},
	}

	// Clean up resources at the end of the test
	defer terraform.Destroy(t, terraformOptions)

	// Initialize and apply Terraform configuration
	terraform.InitAndApply(t, terraformOptions)

	// Get output values from the deployed infrastructure
	jobID := terraform.Output(t, terraformOptions, "job_id")
	jobName := terraform.Output(t, terraformOptions, "job_name")
	// Get other output values similarly

	// Add assertions to check if the output values match expectations
	assert.Equal(t, "expected-job-id", jobID)
	assert.Equal(t, "expected-job-name", jobName)
	// Add other assertions as needed
}
