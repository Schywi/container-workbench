# ----------------------------------------------------------------------------------------------------------------------
# REQUIRED PARAMETERS
# These variables must be set when using this module.
# ----------------------------------------------------------------------------------------------------------------------

variable "billing_account" {
  type        = string
  description = "(Required) ID of the billing account to set a budget on."
}

variable "amount" {
  type        = any
  description = "(Required) The budgeted amount for each usage period."
  # type = object({
  #   specified_amount = optional(object({
  #     currency_code = optional(string)
  #     units         = optional(number)
  #     nanos         = optional(number)
  #   }))
  #   last_period_amount = optional(bool)
  # })

  #NOTE: try() can be removed once proper typing is available (tf 1.3), see above
  #https://registry.terraform.io/providers/hashicorp/google/latest/docs/resources/billing_budget#last_period_amount
  validation {
    condition     = try(var.amount.last_period_amount, null) != false
    error_message = "`last_period_amount` cannot be false (it can be either unset or `true`)"
  }

  #The provider throws `Error: Invalid combination of arguments` if `amount {}` is empty, the error message can be confusing hence this validation
  validation {
    condition     = length(var.amount) > 0
    error_message = "The argument `amount` is required, but the block is empty."
  }
}

# ----------------------------------------------------------------------------------------------------------------------
# OPTIONAL PARAMETERS
# These variables have defaults, but may be overridden.
# ----------------------------------------------------------------------------------------------------------------------

variable "threshold_rules" {
  type = any
  # type = list(object({
  #   # (Required) Send an alert when this threshold is exceeded. This is a 1.0-based percentage, so 0.5 = 50%. Must be >= 0.
  #   threshold_percent = number
  #   # Optional) The type of basis used to determine if spend has passed the threshold. Default value is `CURRENT_SPEND`. Possible values are `CURRENT_SPEND` and `FORECASTED_SPEND`.
  #   spend_basis = optional(string)
  # }))
  description = "(Optional) Rules that trigger alerts (notifications of thresholds being crossed) when spend exceeds the specified percentages of the budget."
  default     = []
}

variable "display_name" {
  type        = string
  description = "(Optional) The name of the budget that will be displayed in the GCP console. Must be <= 60 chars."
  default     = null
}


variable "notifications" {
  type = any
  # type = object({
  #   # (Optional) The name of the Cloud Pub/Sub topic where budget related messages will be published, in the form `projects/{project_id}/topics/{topic_id}`. Updates are sent at regular intervals to the topic.
  #   pubsub_topic = optional(string)
  #   #(Optional) The schema version of the notification. It represents the JSON schema as defined in https://cloud.google.com/billing/docs/how-to/budgets#notification_format.
  #   schema_version = optional(string)
  #   # (Optional) The full resource name of a monitoring notification channel in the form `projects/{project_id}/notificationChannels/{channel_id}`. A maximum of 5 channels are allowed.
  #   monitoring_notification_channels = optional(set(string))
  #   # (Optional) Boolean. When set to true, disables default notifications sent when a threshold is exceeded. Default recipients are those with Billing Account Administrators and Billing Account Users IAM roles for the target account.
  #   disable_default_iam_recipients = optional(bool)
  # })
  description = "(Optional) Defines notifications that are sent on every update to the billing account's spend, regardless of the thresholds defined using threshold rules."
  default     = null
}


# ----------------------------------------------------------------------------------------------------------------------
# MODULE CONFIGURATION PARAMETERS
# These variables are used to configure the module.
# ----------------------------------------------------------------------------------------------------------------------

variable "module_enabled" {
  type        = bool
  description = "(Optional) Whether to create resources within the module or not."
  default     = true
}

variable "module_timeouts" {
  description = "(Optional) How long certain operations (per resource type) are allowed to take before being considered to have failed."
  type        = any
  # type = object({
  #   google_billing_budget = optional(object({
  #     create = optional(string)
  #     update = optional(string)
  #     delete = optional(string)
  #   }))
  # })
  default = {}
}

variable "module_depends_on" {
  type        = any
  description = "(Optional) A list of external resources the module depends on."
  default     = []
}