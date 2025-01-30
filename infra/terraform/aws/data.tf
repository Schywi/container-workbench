data "template_file" "nginx-ingress-nodeport-manifest" {
  count  = "${var.nginx-ingress-enabled}"
  template = "${file("manifests/nginx-ingress-nodeport.yaml.tmpl")}"
  vars = {
    nginx_ingress_domain = "${var.nginx-ingress-domain}"
  }
}


data "template_file" "cluster-autoscaler-manifest" {
  template = "${file("manifests/cluster-autoscaler-autodiscover.yaml.tmpl")}"
  vars = {
    cluster_name = "${var.cluster-name}"
    cluster_region = "${var.region}"
  }
}

data "template_file" "cert-manager-issuer-manifest" {
  template = "${file("manifests/cert-manager-issuer.yaml.tmpl")}"
  vars = {
    cert_manager_email = "${var.cert-manager-email}"
  }
}


data "template_file" "master-userdata" {
  template = "${file("master.sh")}"

  vars = {
    k8stoken = "${local.k8stoken}"
    clustername = "${var.cluster-name}"
    s3bucket = "${aws_s3_bucket.s3-bucket.id}"
    backupcron = "${var.backup-cron-expression}"
    k8sversion = "${var.kubernetes-version}"
    backupenabled = "${var.backup-enabled}"
    certmanagerenabled = "${var.cert-manager-enabled}"
  }
}

data "template_file" "worker-userdata" {
  template = "${file("worker.sh")}"

  vars = {
    k8stoken = "${local.k8stoken}"
    masterIP = "10.0.100.4"
    k8sversion = "${var.kubernetes-version}"
  }
}

data "aws_ami" "latest_ami" {
  filter {
    name   = "name"
    values = ["ubuntu/images/hvm-instance/ubuntu-bionic-18.04-amd64-server-*"]
  }

  most_recent = true
  owners      = ["099720109477"] # Ubuntu
}
