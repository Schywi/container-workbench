variable "job_name" {}
variable "job_description" {}
variable "project_id" {}
variable "region" {}
variable "job_schedule" {}
variable "time_zone" {}
variable "pubsub_topic_id" {}
variable "pubsub_message" {}

resource "google_cloud_scheduler_job" "scheduled_job" {
  name        = var.job_name
  description = var.job_description
  project     = var.project_id
  region      = var.region
  schedule    = var.job_schedule
  time_zone   = var.time_zone

  pubsub_target {
    topic_name = var.pubsub_topic_id
    data       = base64encode(var.pubsub_message)
  }
}


output "job_id" {
  value = google_cloud_scheduler_job.scheduled_job.id
}

output "job_name" {
  value = google_cloud_scheduler_job.scheduled_job.name
}

output "job_description" {
  value = google_cloud_scheduler_job.scheduled_job.description
}

output "project_id" {
  value = google_cloud_scheduler_job.scheduled_job.project
}

output "region" {
  value = google_cloud_scheduler_job.scheduled_job.region
}

output "job_schedule" {
  value = google_cloud_scheduler_job.scheduled_job.schedule
}

output "time_zone" {
  value = google_cloud_scheduler_job.scheduled_job.time_zone
}

output "pubsub_topic_id" {
  value = google_cloud_scheduler_job.scheduled_job.pubsub_target.topic_name
}

output "pubsub_message" {
  value = google_cloud_scheduler_job.scheduled_job.pubsub_target.data
}
