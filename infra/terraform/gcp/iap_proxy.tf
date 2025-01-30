# the resources here are only created
# if enable_private_endpoint = "true"

data "google_netblock_ip_ranges" "iap-forwarders" {
  range_type = "iap-forwarders"
}


resource "google_compute_subnetwork" "iap_subnet" {
  count                    = var.enable_private_endpoint ? 1 : 0
  name                     = "${var.gke_cluster_name}-iap-subnet"
  ip_cidr_range            = var.iap_proxy_ip_cidr
  network                  = google_compute_network.k8s_vpc.id
  private_ip_google_access = "true"
  # private_ipv6_google_access = "ENABLE_BIDIRECTIONAL_ACCESS_TO_GOOGLE" - Not supported 
  region = var.region

  log_config {
    aggregation_interval = "INTERVAL_10_MIN"
    flow_sampling        = 0.8
    metadata             = "INCLUDE_ALL_METADATA"
  }
}

resource "google_compute_firewall" "iap_tcp_forwarding" {
  count   = var.enable_private_endpoint ? 1 : 0
  name    = "allow-ingress-from-iap"
  network = google_compute_network.k8s_vpc.id

  direction = "INGRESS"

  allow {
    protocol = "tcp"
    ports    = ["22", "8888"] # 8888 = tinyproxy port
  }

  # https://cloud.google.com/iap/docs/using-tcp-forwarding
  source_ranges = data.google_netblock_ip_ranges.iap-forwarders.cidr_blocks_ipv4
  target_tags   = ["iap"]
}

## Create a specific serviceacccount instead of using the default compute engine one
## Allow start and stop of compute instance
resource "google_project_iam_binding" "iap_proxy_service_account_binding" {
  project = var.project_id
  role    = "roles/compute.instanceAdmin"
  members = [
    "serviceAccount:service-890414029300@compute-system.iam.gserviceaccount.com",
  ]
}


resource "google_compute_resource_policy" "iap-scheduler" {
  name        = "gce-policy"
  region      = var.region
  description = "Start and stop instances"
  instance_schedule_policy {
    vm_start_schedule {
      schedule = var.start_schedule
    }
    vm_stop_schedule {
      schedule = var.stop_schedule
    }
    time_zone = var.time_zone
  }
}


resource "google_compute_instance" "iap-proxy" {
  #checkov:skip=CKV_GCP_38:CSEK is overkill
  count        = var.enable_private_endpoint ? 1 : 0
  name         = "gke-iap-proxy"
  machine_type = "e2-micro"
  zone         = var.zone


  # only in compute engine do not work in preemptible
  resource_policies = [
    google_compute_resource_policy.iap-scheduler.id
  ]
  # https://docs.prismacloud.io/en/enterprise-edition/policy-reference/google-cloud-policies/google-cloud-networking-policies/bc-gcp-networking-8
  metadata = {
    block-project-ssh-keys = true
  }

  tags = ["iap"]
  # https://docs.prismacloud.io/en/enterprise-edition/policy-reference/google-cloud-policies/google-cloud-general-policies/bc-gcp-general-y
  shielded_instance_config {
    enable_integrity_monitoring = true
    enable_vtpm                 = true
    enable_secure_boot          = true
  }

  boot_disk {
    initialize_params {
      image = "debian-cloud/debian-11"
    }
  }

  # because we're setting a count on the iap_subnet,
  # we now have to reference it with an index as well
  # why ? does it have a vpn connection?
  network_interface {
    network    = google_compute_network.k8s_vpc.id
    subnetwork = google_compute_subnetwork.iap_subnet[count.index].name
  }

  metadata_startup_script = file("../../scripts/terraform-startup.sh")

  depends_on = [
    google_compute_router_nat.k8s_vpc_router_nat,
  ]
}