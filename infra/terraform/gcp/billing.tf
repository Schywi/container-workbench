# SEE - https://cloud.google.com/billing/docs/how-to/notify

# Budget Creation
resource "google_billing_budget" "my_budget" {
  # Define your budget details here
  # ...
}


resource "google_pubsub_topic" "billing_topic" {
  project                    = var.project_id
  name                       = var.start_topic
  labels                     = var.topic_labels
  kms_key_name               = var.topic_kms_key_name
  message_retention_duration = var.topic_message_retention_duration
}

# Configure Budget Notification
resource "google_billing_budget_alert" "budget_alert" {
  budget_id      = google_billing_budget.my_budget.id
  topic          = google_pubsub_topic.billing_topic.id
  # Other configurations
}

# Cloud Function
resource "google_cloudfunctions_function" "billing_function" {
  name        = "billing-function"
  runtime     = "python37"
  entry_point = "main_function"
  # Other configurations

  # Deploy the function code
  source_archive_bucket = "your-bucket"
  source_archive_object = "function-code.zip"

  # Configure trigger
  trigger { 
    # Set up the Pub/Sub trigger
    trigger_type = "pubsub"
    resource     = google_pubsub_topic.billing_topic.id
    # Other trigger configurations
  }
}
