package test

import (
	"fmt"
	"testing"

	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/assert"
)

func TestTerraformGoogleStorageBucketObject(t *testing.T) {
	t.Parallel()
 
	// Check if bucket exist
	terraformOptions := &terraform.Options{
		// The path to where our Terraform code is located
		TerraformDir: "./path/to/your/terraform/code",
		Vars: map[string]interface{}{
			"name":       "example",
			"source_dir": "./path/to/your/source/directory",
			"bucket_name": fmt.Sprintf("bucket-name-%s", strings.ToLower(random.UniqueId())),
		},
	}

	// Terraform Init and Apply
	defer terraform.Destroy(t, terraformOptions)
	terraform.InitAndApply(t, terraformOptions)

	// Get outputs
	outputArchiveFilePath := terraform.Output(t, terraformOptions, "archive_file_output_path")
	outputArchiveFileMD5 := terraform.Output(t, terraformOptions, "archive_file_output_md5")
	outputStorageBucketObjectName := terraform.Output(t, terraformOptions, "storage_bucket_object_name")

	// Validate outputs
	expectedArchiveFilePath := fmt.Sprintf("/tmp/%s/function-source.zip", terraformOptions.Vars["name"])
	expectedStorageBucketObjectName := fmt.Sprintf("%s/function-source-%s.zip", terraformOptions.Vars["name"], outputArchiveFileMD5)

	assert.Equal(t, expectedArchiveFilePath, outputArchiveFilePath)
	assert.NotEmpty(t, outputArchiveFileMD5)
	assert.Equal(t, expectedStorageBucketObjectName, outputStorageBucketObjectName)
}
