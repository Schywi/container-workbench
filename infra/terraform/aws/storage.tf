resource "aws_s3_bucket" "s3-bucket" {
  bucket_prefix   = "${var.cluster-name}"
  force_destroy   = "true"

  tags {
    Environment = "${var.cluster-name}"
  }

  lifecycle_rule {
    id      = "etcd-backups"
    prefix  = "etcd-backups/"
    enabled = true

    expiration {
      days = 7
    }
  }
}


resource "aws_s3_bucket_object" "cluster-autoscaler-manifest" {
  count  = "${var.cluster-autoscaler-enabled}"
  bucket = "${aws_s3_bucket.s3-bucket.id}"
  key    = "manifests/cluster-autoscaler-autodiscover.yaml"
  content = "${data.template_file.cluster-autoscaler-manifest.rendered}"
  etag   = "${md5(data.template_file.cluster-autoscaler-manifest.rendered)}"
}

resource "aws_s3_bucket_object" "cert-manager-issuer-manifest" {
  count  = "${var.cert-manager-enabled}"
  bucket = "${aws_s3_bucket.s3-bucket.id}"
  key    = "manifests/cert-manager-issuer.yaml"
  content = "${data.template_file.cert-manager-issuer-manifest.rendered}"
  etag   = "${md5(data.template_file.cert-manager-issuer-manifest.rendered)}"
}

resource "aws_s3_bucket_object" "nginx-ingress-nodeport-manifest" {
  count  = "${var.nginx-ingress-enabled}"
  bucket = "${aws_s3_bucket.s3-bucket.id}"
  key    = "manifests/nginx-ingress-nodeport.yaml"
  content = "${data.template_file.nginx-ingress-nodeport-manifest.rendered}"
  etag   = "${md5(data.template_file.nginx-ingress-nodeport-manifest.rendered)}"
}

resource "aws_s3_bucket_object" "external-dns-manifest" {
  count  = "${var.external-dns-enabled}"
  bucket = "${aws_s3_bucket.s3-bucket.id}"
  key    = "manifests/external-dns.yaml"
  source = "manifests/external-dns.yaml"
  etag   = "${md5(file("manifests/external-dns.yaml"))}"
}

resource "aws_s3_bucket_object" "ebs-storage-class-manifest" {
  bucket = "${aws_s3_bucket.s3-bucket.id}"
  key    = "manifests/ebs-storage-class.yaml"
  source = "manifests/ebs-storage-class.yaml"
  etag   = "${md5(file("manifests/ebs-storage-class.yaml"))}"
}

resource "aws_s3_bucket_object" "nginx-ingress-manifest" {
  count  = "${var.nginx-ingress-enabled}"
  bucket = "${aws_s3_bucket.s3-bucket.id}"
  key    = "manifests/nginx-ingress-mandatory.yaml"
  source = "manifests/nginx-ingress-mandatory.yaml"
  etag   = "${md5(file("manifests/nginx-ingress-mandatory.yaml"))}"
}