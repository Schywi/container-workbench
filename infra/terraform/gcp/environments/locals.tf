locals {
  pubsub_settings = {
    project                    = var.project_id
    name                       = var.stop_topic
    labels                     = var.topic_labels
    kms_key_name               = var.topic_kms_key_name
    message_retention_duration = var.topic_message_retention_duration
  }

 scheduler_settings = {
        name             = var.start_job_name
        description      = var.start_job_description
        project          = var.project_id
        region           = var.region
        schedule         = var.start_job_schedule
        time_zone        = var.time_zone
        pubsub_topic_id  = var.pubsub_topic_id 
        pubsub_message   = var.pubsub_message
    }


 function_settings_start  = {
    count                    = var.function_settings_start.enabled ? 1 : 0
    enabled               = lookup(var.start_gke_function, "enabled", false)
    name                  = "start-gke-node-pools"
    project_id            = var.project_id
    description           = "Function for starting GKE node pools"
    bucket_name           = google_storage_bucket.default.name
    source_dir            = "${path.module}/../functions/gke"
    location              = var.region
    entry_point           = "startInstances"
    pubsub_topic          = google_pubsub_topic.start_topic.id
    service_account_email = var.start_gke_function.service_account_email
    timeout               = var.start_gke_function.timeout
    available_memory      = var.start_gke_function.available_memory
    max_instance_count    = var.start_gke_function.max_instance_count
    environment_variables = {
      SHUTDOWN_TAINT_KEY   = var.start_gke_function.shutdown_taint_key
      SHUTDOWN_TAINT_VALUE = var.start_gke_function.shutdown_taint_value
    }
    function_labels       = var.function_labels
  }

}




