resource "aws_spot_instance_request" "master" {
  ami           = "${data.aws_ami.latest_ami.id}"
  instance_type = "${var.master-instance-type}"
  subnet_id = "${aws_subnet.public.id}"
  user_data = "${data.template_file.master-userdata.rendered}"
  key_name = "${var.k8s-ssh-key}"
  iam_instance_profile   = "${aws_iam_instance_profile.profile.name}"
  vpc_security_group_ids = ["${aws_security_group.kubernetes.id}"]
  spot_price = "${var.master-spot-price}"
  valid_until = "9999-12-25T12:00:00Z"
  wait_for_fulfillment = true
  private_ip = "10.0.100.4"

  depends_on = ["aws_internet_gateway.gw"]

  # CKV_AWS_79: Can lead to potential errors 
   metadata_options {
       http_endpoint = "enabled"
       http_tokens   = "required"
  }

  tags = {
    Name = "${var.cluster-name}-master"
    Environment = "${var.cluster-name}"
  }

  lifecycle {
    ignore_changes = [
      "ami"
    ]
  }
}

# Spot ASG for workers
resource "aws_launch_template" "worker" {
  iam_instance_profile        = { name = "${aws_iam_instance_profile.profile.name}" }
  image_id                    = "${data.aws_ami.latest_ami.id}"
  name                        = "${var.cluster-name}-worker"
  vpc_security_group_ids      = ["${aws_security_group.kubernetes.id}"]
  key_name                    = "${var.k8s-ssh-key}"
  instance_type               = "${var.worker-instance-type}"
  user_data                   = "${base64encode(data.template_file.worker-userdata.rendered)}"
  ebs_optimized               = false
  instance_market_options {
    market_type = "spot"
    spot_options {
      max_price = "${var.worker-spot-price}"
    }
  }
}

resource "aws_autoscaling_group" "worker" {
  max_size             = "${var.max-worker-count}"
  min_size             = "${var.min-worker-count}"
  name                 = "${var.cluster-name}-worker"
  vpc_zone_identifier  = ["${aws_subnet.public.id}"]

  launch_template {
    id = "${aws_launch_template.worker.id}"
    version = "$$Latest"
  }

  tag {
    key                 = "Name"
    value               = "${var.cluster-name}-worker"
    propagate_at_launch = true
  }

  tag {
    key                 = "Environment"
    value               = "${var.cluster-name}"
    propagate_at_launch = true
  }

  tag {
    key                 = "kubernetes.io/cluster/${var.cluster-name}"
    value               = "owned"
    propagate_at_launch = true
  }

  tag {
    key                 = "k8s.io/cluster-autoscaler/enabled"
    value               = "true"
    propagate_at_launch = true
  }
}