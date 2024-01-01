
variable "start_job_name" {
  type        = string
  description = "The name of the scheduled job to run"
  default     = "start-instances"
}

variable "start_job_description" {
  type        = string
  description = "Addition text to describe the job"
  default     = ""
}


variable "start_job_schedule" {
  type        = string
  description = "The job frequency, in cron syntax"
}

variable "start_topic" {
  type        = string
  description = "The Pub/Sub topic name for start event."
  default     = "start-instance-event"
}

variable "start_gke_function" {
  type = object({
    enabled               = bool
    service_account_email = optional(string)
    timeout               = optional(number)
    available_memory      = optional(string)
    max_instance_count    = optional(number)
    shutdown_taint_key    = optional(string)
    shutdown_taint_value  = optional(string)
  })
  description = "The start GKE function settings."
  default = {
    enabled = false
  }
}
