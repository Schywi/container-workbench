

module "gke_start_instance_scheduler" {
  source            = "../base/scheduler"
  scheduler_settings =  var.scheduler_settings
}

module "gke_start_instance_pubsub_topic" {
  source = "../base/pub_sub"
  pubsub_settings                    = var.pubsub_settings
}
 
module "function_start_gke_node_pools" {
  source                   = "./modules/pubsub-function"
  function_settings  =  vars.function_settings_start
}
