output "topic_name" {
	value = google_pubsub_topic.default.name
  }
  
  output "topic_labels" {
	value = google_pubsub_topic.default.labels
  }
  
  output "topic_kms_key_name" {
	value = google_pubsub_topic.default.kms_key_name
  }
  
  output "message_retention_duration" {
	value = google_pubsub_topic.default.message_retention_duration
  }
  