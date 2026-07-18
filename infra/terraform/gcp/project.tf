## Do not work unless with organization - https://registry.terraform.io/providers/hashicorp/google/latest/docs/resources/google_project.html
## https://registry.terraform.io/providers/hashicorp/google/latest/docs/data-sources/billing_account
# import {
# to = google_project.my_project
# id = var.project_id
#}

# resource "google_project" "my_project" {
#name       = "containers-foundation"
#project_id = var.project_id

#billing_account = var.billing_account_id
#auto_create_network   = false
#}

resource "google_project_iam_audit_config" "project_good_audit" {
  project = var.project_id
  service = "allServices"
  audit_log_config {
    log_type = "ADMIN_READ"
  }
  audit_log_config {
    log_type = "DATA_READ"
  }
  audit_log_config {
    log_type = "DATA_WRITE"
  }
}


resource "google_project_service" "cloudscheduler_project" {
  project = var.project_id
  service = "cloudscheduler.googleapis.com"

 lifecycle {
    prevent_destroy = true
  }
  disable_dependent_services = true
}

resource "google_project_service" "compute_engine_project" {
  project = var.project_id
  service = "compute.googleapis.com"

 lifecycle {
    prevent_destroy = true
  }
  disable_dependent_services = true
}

resource "google_project_service" "monitoring_project" {
  project = var.project_id
  service = "logging.googleapis.com"

  disable_dependent_services = true
   lifecycle {
    prevent_destroy = true
  }
}
resource "google_project_service" "container_project" {
  project = var.project_id
  service = "container.googleapis.com"

 lifecycle {
    prevent_destroy = true
  }
  disable_dependent_services = true
}

resource "google_project_service" "cloudfunctions_project" {
  project = var.project_id
  service = "cloudfunctions.googleapis.com"

  disable_dependent_services = true
   lifecycle {
    prevent_destroy = true
  }
}

resource "google_project_service" "cloudbuild_project" {
  project = var.project_id
  service = "cloudbuild.googleapis.com"

  disable_dependent_services = true
   lifecycle {
    prevent_destroy = true
  }
}

resource "google_project_service" "eventarc_project" {
  project = var.project_id
  service = "eventarc.googleapis.com"

  disable_dependent_services = true
   lifecycle {
    prevent_destroy = true
  }
}

resource "google_project_service" "cloudrun_project" {
  project = var.project_id
  service = "run.googleapis.com"

  disable_dependent_services = true
   lifecycle {
    prevent_destroy = true
  }
}


resource "google_logging_project_bucket_config" "basic" {
 # count = var.exclude_log_bucket ? 0 : 1
  project        = var.project_id
  location       = "global"
  retention_days = 30
  bucket_id      = "custom-bucket"
  lifecycle {
    prevent_destroy = true
  }
}
