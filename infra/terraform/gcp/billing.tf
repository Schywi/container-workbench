data "google_billing_account" "acct" {
  display_name = "My Billing Account"
  open         = true
}

## Do not work unless with organization - https://registry.terraform.io/providers/hashicorp/google/latest/docs/resources/google_project.html
## https://registry.terraform.io/providers/hashicorp/google/latest/docs/data-sources/billing_account
resource "google_project" "my_project" {
  name       = "My Project"
  project_id = var.project_id
  org_id     = "1234567"

  billing_account = data.google_billing_account.acct.id
  auto_create_network   = false
}

resource "google_project_iam_audit_config" "project_good_audit" {
  project = google_project.my_project.id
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


#https://cloud.google.com/billing/docs/how-to/notify
resource "google_monitoring_notification_channel" "basic" {
  display_name = "Test Notification Channel"
  type         = "pubsub"
  labels = {
    "channel_name" = "#billing"
  }
  force_delete = false
}

resource "google_pubsub_topic" "billing_topic" {
  project                    = var.project_id
  name                       = var.start_topic
  labels                     = var.topic_labels
  kms_key_name               = var.topic_kms_key_name
  message_retention_duration = var.topic_message_retention_duration
}


module "terraform-google-billing-budget" {
  source  = "./module/billing"
  display_name    = "billing-alert"
  billing_account = data.google_billing_account.acct.id

  amount = {
    specified_amount = {
      currency_code = "USD"
      units         = 6
    }
  }

  threshold_rules = [
    {
      threshold_percent = 8.0
    },
    {
      threshold_percent = 1.0
      spend_basis       = "FORECASTED_SPEND"
    }
  ]

  notifications = {
  pubsub_topic                     = google_pubsub_topic.billing_topic.id
  monitoring_notification_channels = [
    "projects/${google_project.my_project.name}/example-alert-notification",
  ]

  disable_default_iam_recipients   = true
}

module_timeouts = {
  google_billing_budget = {
    create = "4m"
    update = "4m"
    delete = "4m"
  }
}
module_depends_on = [
  google_monitoring_notification_channel.basic
]
}


# this has no function , why? 
# for fine-grained-access and least privilege (one sa per logic)
resource "google_service_account" "billing_sa" {
  count = var.gke_function_config.enabled && var.gke_function_config.create_service_account ? 1 : 0

  account_id   = var.gke_function_config.service_account_id
  display_name = "Service Account for  billing"
  project      = var.project_id
}

## Grant permission to Cloud Function
resource "google_billing_account_iam_binding" "editor" {
  billing_account_id = "00AA00-000AAA-00AA0A"

  # https://cloud.google.com/billing/docs/how-to/modify-project#disable_billing_for_a_project
  role               = "roles/billing.admin" #"roles/billing.viewer"
  members   = [  
    "serviceAccount:${local.trigger_sa_email}"
  ]
}


module "billing_function" {
  count                 = var.gke_function_config.enabled ? 1 : 0
  source                = "./module/pubsub-function"
  name                  = "billing_function"
  project_id            = var.project_id
  description           = "Function triggered when billing limit is reached"
  bucket_name           = google_storage_bucket.default.name
  source_dir            = "${path.module}/../functions/billing"
  location              = var.region
  entry_point           = "stopResources"
  runtime               = "python"
  pubsub_topic          = google_pubsub_topic.billing_topic.id
  service_account_email = google_service_account.billing_sa

  timeout               = var.gke_function_config.timeout
  available_memory      = var.gke_function_config.available_memory
  max_instance_count    = var.gke_function_config.max_instance_count
  environment_variables = {
    SHUTDOWN_TAINT_KEY   = var.gke_function_config.shutdown_taint_key
    SHUTDOWN_TAINT_VALUE = var.gke_function_config.shutdown_taint_value
  }
  function_labels               = var.function_labels
  trigger_service_account_email = local.trigger_sa_email
}

