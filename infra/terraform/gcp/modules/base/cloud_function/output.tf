
output "function_name" {
  description = "Name of the created Cloud Function"
  value       = google_cloudfunctions2_function.default.name
}

output "function_project" {
  description = "Project ID of the Cloud Function"
  value       = google_cloudfunctions2_function.default.project
}

output "function_location" {
  description = "Location of the Cloud Function"
  value       = google_cloudfunctions2_function.default.location
}

output "function_description" {
  description = "Description of the Cloud Function"
  value       = google_cloudfunctions2_function.default.description
}

output "function_runtime" {
  description = "Runtime of the Cloud Function"
  value       = google_cloudfunctions2_function.default.runtime
}

output "function_entry_point" {
  description = "Entry point of the Cloud Function"
  value       = google_cloudfunctions2_function.default.entry_point
}

output "function_source_bucket" {
  description = "Source bucket of the Cloud Function"
  value       = google_cloudfunctions2_function.default.build_config[0].source[0].storage_source[0].bucket
}

output "function_min_instance_count" {
  description = "Minimum instance count of the Cloud Function"
  value       = google_cloudfunctions2_function.default.service_config[0].min_instance_count
}

output "function_max_instance_count" {
  description = "Maximum instance count of the Cloud Function"
  value       = google_cloudfunctions2_function.default.service_config[0].max_instance_count
}

output "function_available_memory" {
  description = "Available memory of the Cloud Function"
  value       = google_cloudfunctions2_function.default.service_config[0].available_memory
}

output "function_timeout" {
  description = "Timeout of the Cloud Function"
  value       = google_cloudfunctions2_function.default.service_config[0].timeout_seconds
}

output "function_ingress_settings" {
  description = "Ingress settings of the Cloud Function"
  value       = google_cloudfunctions2_function.default.service_config[0].ingress_settings
}

output "function_service_account_email" {
  description = "Service account email of the Cloud Function"
  value       = google_cloudfunctions2_function.default.service_config[0].service_account_email
}

output "function_event_type" {
  description = "Event type of the Cloud Function"
  value       = google_cloudfunctions2_function.default.event_trigger[0].event_type
}

output "function_trigger_region" {
  description = "Trigger region of the Cloud Function"
  value       = google_cloudfunctions2_function.default.event_trigger[0].trigger_region
}

output "function_pubsub_topic" {
  description = "Pub/Sub topic of the Cloud Function"
  value       = google_cloudfunctions2_function.default.event_trigger[0].pubsub_topic
}

output "function_labels" {
  description = "Labels of the Cloud Function"
  value       = google_cloudfunctions2_function.default.labels
}
