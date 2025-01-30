
 #checkov:skip=CKV2_AWS_62:Not needed since we will not use event notifications now
  #checkov:skip=CKV_AWS_144:Expensive
  #checkov:skip=CKV_AWS_18:ExpNeed to create another bucket - log bucket
  #checkov:skip=CKV_AWS_21:Expensive
  #checkov:skip=CKV_AWS_145:Expensive
resource "aws_s3_bucket" "s3-bucket" {
  bucket_prefix   = "${var.cluster-name}"
  force_destroy   = "true"

  tags = {
    Environment = "${var.cluster-name}"
  }
}

 resource "aws_s3_bucket_public_access_block" "s3-block-public" {
   bucket = "${aws_s3_bucket.s3-bucket.id}"
   block_public_acls   = true
   block_public_policy = true
 }

resource "aws_s3_bucket_lifecycle_configuration" "s3-bucket-lifecycle" {
  bucket = "${aws_s3_bucket.s3-bucket.id}"

  rule {
    id  = "etcd-backups"
    status = "Enabled"

    filter {
      prefix  = "etcd-backups/"
    }

    expiration {
      days = 7
    }
  }
}

 #checkov:skip=CKV_AWS_186:Need to use CMK it's overkill
 # aws_s3_bucket_object is deprecated
resource "aws_s3_object" "cluster-autoscaler-manifest" {
  count  = "${var.cluster-autoscaler-enabled}"
  bucket = "${aws_s3_bucket.s3-bucket.id}"
  key    = "manifests/cluster-autoscaler-autodiscover.yaml"
  content = "${data.template_file.cluster-autoscaler-manifest.rendered}"
  etag   = "${md5(data.template_file.cluster-autoscaler-manifest.rendered)}"
}

#checkov:skip=CKV_AWS_186:Need to use CMK it's overkill
resource "aws_s3_object" "cert-manager-issuer-manifest" {
  count  = "${var.cert-manager-enabled}"
  bucket = "${aws_s3_bucket.s3-bucket.id}"
  key    = "manifests/cert-manager-issuer.yaml"
  content = "${data.template_file.cert-manager-issuer-manifest.rendered}"
  etag   = "${md5(data.template_file.cert-manager-issuer-manifest.rendered)}"
}

#checkov:skip=CKV_AWS_186:Need to use CMK it's overkill
resource "aws_s3_object" "nginx-ingress-nodeport-manifest" {
  count  = "${var.nginx-ingress-enabled}"
  bucket = "${aws_s3_bucket.s3-bucket.id}"
  key    = "manifests/nginx-ingress-nodeport.yaml"
  content = "${data.template_file.nginx-ingress-nodeport-manifest.rendered}"
  etag   = "${md5(data.template_file.nginx-ingress-nodeport-manifest.rendered)}"
}

#checkov:skip=CKV_AWS_186:Need to use CMK it's overkill
resource "aws_s3_object" "external-dns-manifest" {
  count  = "${var.external-dns-enabled}"
  bucket = "${aws_s3_bucket.s3-bucket.id}"
  key    = "manifests/external-dns.yaml"
  source = "manifests/external-dns.yaml"
  etag   = "${md5(file("manifests/external-dns.yaml"))}"
}

#checkov:skip=CKV_AWS_186:Need to use CMK it's overkill
resource "aws_s3_object" "ebs-storage-class-manifest" {
  bucket = "${aws_s3_bucket.s3-bucket.id}"
  key    = "manifests/ebs-storage-class.yaml"
  source = "manifests/ebs-storage-class.yaml"
  etag   = "${md5(file("manifests/ebs-storage-class.yaml"))}"
}

#checkov:skip=CKV_AWS_186:Need to use CMK it's overkill
resource "aws_s3_object" "nginx-ingress-manifest" {
  count  = "${var.nginx-ingress-enabled}"
  bucket = "${aws_s3_bucket.s3-bucket.id}"
  key    = "manifests/nginx-ingress-mandatory.yaml"
  source = "manifests/nginx-ingress-mandatory.yaml"
  etag   = "${md5(file("manifests/nginx-ingress-mandatory.yaml"))}"
}