
resource "google_pubsub_topic" "default" {
  project                    = var.project_id
  name                       = var.topic_name
  labels                     = var.topic_labels
  kms_key_name               = var.topic_kms_key_name
  message_retention_duration = var.topic_message_retention_duration
}
