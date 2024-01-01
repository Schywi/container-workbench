locals {
  scheduled_project = coalesce(var.scheduled_resource_filter.project, var.project_id)
  pubsub_message    = jsonencode({ project = local.scheduled_project, labels = var.scheduled_resource_filter.labels })
}

resource "random_id" "bucket_prefix" {
  byte_length = 8
}

resource "google_storage_bucket" "default" {
  name                        = "gcf-source-${random_id.bucket_prefix.hex}"
  project                     = var.project_id
  location                    = var.region
  uniform_bucket_level_access = true
}

// has specific variables values depending on start or stop
module "gke_start_instancec" {
  source = "../modules/usecase/start-gke.tf"
  pubsub_settings = local.pubsub_settings
  scheduler_settings = local.scheduler_settings
  function_settings_start = local.function_settings_start
}

module "gke_stop_instancec" {
  source = "../modules/usecase/stop-gke.tf"
   pubsub_settings = local.pubsub_settings
  scheduler_settings = local.scheduler_settings
  function_settings_start = local.function_settings_start
}