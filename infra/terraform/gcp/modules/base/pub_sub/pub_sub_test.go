package test

import (
	"testing"
	"time"

	"github.com/gruntwork-io/terratest/modules/gcp"
	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/assert"
)

func TestGooglePubSubTopic(t *testing.T) {
	t.Parallel()

	// Path to the Terraform directory
	terraformDir := "../path/to/your/terraform/code"

	// Define the input variables
	projectID := "your-project-id"
	topicName := "your-topic-name"
	topicLabels := map[string]string{"key1": "value1", "key2": "value2"}
	kmsKeyName := "your-kms-key-name"
	messageRetentionDuration := "your-message-retention-duration"

	// Configure Terraform options
	terraformOptions := &terraform.Options{
		// Set the path to the Terraform code
		TerraformDir: terraformDir,

		// Variables to pass to the Terraform code
		Vars: map[string]interface{}{
			"project_id":                    projectID,
			"topic_name":                    topicName,
			"topic_labels":                  topicLabels,
			"topic_kms_key_name":            kmsKeyName,
			"topic_message_retention_duration": messageRetentionDuration,
		},
	}

	// At the end of the test, run `terraform destroy` to clean up any resources that were created
	defer terraform.Destroy(t, terraformOptions)

	// Deploy the Terraform code
	terraform.InitAndApply(t, terraformOptions)

	// Get outputs from Terraform
	actualTopicName := terraform.Output(t, terraformOptions, "topic_name")
	actualTopicLabels := terraform.OutputMap(t, terraformOptions, "topic_labels")
	actualKMSKeyName := terraform.Output(t, terraformOptions, "topic_kms_key_name")
	actualMessageRetentionDuration := terraform.Output(t, terraformOptions, "message_retention_duration")

	// Get Pub/Sub topic details from GCP
	topic := gcp.GetPubSubTopic(t, projectID, topicName)

	// Assertions to verify resource attributes
	assert.Equal(t, topicName, actualTopicName)
	assert.Equal(t, topicLabels, actualTopicLabels)
	assert.Equal(t, kmsKeyName, actualKMSKeyName)
	assert.Equal(t, messageRetentionDuration, actualMessageRetentionDuration)

	// Add more assertions as needed to validate the Pub/Sub topic's properties
}
