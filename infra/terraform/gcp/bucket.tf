
resource "random_id" "bucket_prefix" {
  byte_length = 8
}

# A gcs bucket to store logs in
resource "google_storage_bucket" "logging-bucket" {
  #checkov:skip=CKV_GCP_78:If enabled become expensive
  name = "gcf-logging-${random_id.bucket_prefix.hex}"
  #checkov:skip=CKV_GCP_62:This is  already the logging bucket
  project                     = var.project_id
  location                    = var.region
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"

  # retention_policy {
  # retention_period = 604800
  # is_locked = true
  # }
}

resource "google_storage_bucket_iam_binding" "logging_policy" {
  bucket = google_storage_bucket.logging-bucket.name
  role   = "roles/storage.objectViewer" # Grants permission to create object only

  members = [
    "serviceAccount:${local.trigger_sa_email}"
  ]

  depends_on = [google_storage_bucket.logging-bucket]
}



resource "google_logging_project_sink" "instance-sink" {
  name        = "my-instance-sink"
  description = "This logs all activity related to our 'gcg-source-bucket-logging' instance"
  destination = "storage.googleapis.com/${google_storage_bucket.logging-bucket.name}"
  # filter      = "resource.type = gce_instance AND resource.labels.instance_id = \"${google_compute_instance.my-logged-instance.instance_id}\""

  unique_writer_identity = true
}

# Because our sink uses a unique_writer, we must grant that writer access to the bucket.
resource "google_project_iam_binding" "gcs-bucket-writer" {
  project = var.project_id
  role    = "roles/storage.objectCreator"

  members = [
    google_logging_project_sink.instance-sink.writer_identity,
  ]
}



# main bucket
resource "google_storage_bucket" "default" {
  name                        = "gcf-source-${random_id.bucket_prefix.hex}"
  project                     = var.project_id
  location                    = var.region
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"

  versioning {
    enabled = true
  }
  logging {
    log_bucket = "custom-bucket" #there is an error need to create manually or 
    # with shell script the log bucket see project_log_bucket
  }



}

resource "google_storage_bucket_iam_binding" "bucket_update" {
  bucket = google_storage_bucket.default.name
  role   = "roles/storage.objectAdmin" # Grants permission to update the bucket

  members = [
    "serviceAccount:${local.trigger_sa_email}"
  ]

  depends_on = [google_storage_bucket.default]
}