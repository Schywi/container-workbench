variable "pubsub_settings" {
  type = object({
    project                    = string
    name                       = string
    labels                     = map(string)
    kms_key_name               = string
    message_retention_duration = string
  })
}


variable "scheduler_settings" {
  type = object({
    name        = string
    description = string
    project     = string
    region      = string
    schedule    = string
    time_zone   = string
    pubsub_topic_id = string
    pubsub_message = string
  })
}



variable "function_settings" {
  type = object({
    count                 = number
    enabled               = bool
    name                  = string
    project_id            = string
    description           = string
    bucket_name           = string
    source_dir            = string
    location              = string
    entry_point           = string
    pubsub_topic          = string
    service_account_email = string
    timeout               = string
    available_memory      = string
    max_instance_count    = string
    environment_variables = map(string)
    function_labels       = map(string)
  })
}

