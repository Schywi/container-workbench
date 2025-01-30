
resource "aws_vpc" "main" {
  cidr_block = "10.0.0.0/16"
  enable_dns_hostnames = true

  tags =  {
    Name = "${var.cluster-name}"
    Environment = "${var.cluster-name}"
  }
}


# WHY?
resource "aws_internet_gateway" "gw" {
  vpc_id = "${aws_vpc.main.id}"

  tags  ={
    Name = "${var.cluster-name}"
    Environment = "${var.cluster-name}"
  }
}

resource "aws_route_table" "r" {
  vpc_id = "${aws_vpc.main.id}"

  route {
    cidr_block = "0.0.0.0/0"
    gateway_id = "${aws_internet_gateway.gw.id}"
  }

  depends_on = ["aws_internet_gateway.gw"]

  tags = {
    Name = "${var.cluster-name}"
    Environment = "${var.cluster-name}"
  }
}

resource "aws_route_table_association" "public" {
  subnet_id = "${aws_subnet.public.id}"
  route_table_id = "${aws_route_table.r.id}"
}

resource "aws_subnet" "public" {
  vpc_id = "${aws_vpc.main.id}"
  cidr_block = "10.0.100.0/24"
  availability_zone = "${var.region}${var.az}"

  map_public_ip_on_launch = false #CKV_AWS_130 coorect false
  
  tags = {
    Name = "${var.cluster-name}"
    Environment = "${var.cluster-name}"
  }
}

resource "aws_network_acl" "block_http_from_web" {
  vpc_id = "${aws_vpc.main.id}"

  ingress {
    protocol   = "tcp"
    rule_no    = 100
    action     = "block"
    cidr_block = "0.0.0.0/0" ## "10.3.0.0/18"
    from_port  = 80
    to_port    = 80
  }

}
resource "aws_security_group" "kubernetes" {
  name = "${var.cluster-name}"
  description = "Allow inbound ssh traffic"
  vpc_id = "${aws_vpc.main.id}"

  tags = {
    Name = "${var.cluster-name}"
    Environment = "${var.cluster-name}"
  }
}

resource "aws_vpc" "issue_vpc" {
  cidr_block = "10.0.0.0/16"
}

resource "aws_default_security_group" "default" {
  ## CKV2_AWS_12: Restricts all inbound and outbound traffic.
  vpc_id = "${aws_vpc.main.id}"
}


#CKV_AWS_23 - aws_vpc_security_group_ingress_rule work with description
resource "aws_security_group_rule" "allow_all_from_self" {
  description =  "Allows all inbound traffic from instances within the same security group."
  type            = "ingress"
  from_port       = 0
  to_port         = 0
  protocol        = "-1"
  source_security_group_id = "${aws_security_group.kubernetes.id}"

  security_group_id = "${aws_security_group.kubernetes.id}"
}


resource "aws_security_group_rule" "allow_ssh_from_admin" {
  description = "Allows inbound SSH (TCP port 22) traffic from a specified list of admin IP addresses."
  type            = "ingress"
  from_port       = 22
  to_port         = 22
  protocol        = "tcp"
  cidr_blocks     = "${split(",", var.admin-cidr-blocks)}"

  security_group_id = "${aws_security_group.kubernetes.id}"
}

resource "aws_security_group_rule" "allow_k8s_from_admin" {
  description = "Allows inbound traffic to the Kubernetes API server (TCP port 6443) from a specified list of admin IP addresses."
  type            = "ingress"
  from_port       = 6443
  to_port         = 6443
  protocol        = "tcp"
  cidr_blocks     = "${split(",", var.admin-cidr-blocks)}"

  security_group_id = "${aws_security_group.kubernetes.id}"
}

resource "aws_security_group_rule" "allow_https_from_web" {
  description = "Allows inbound HTTPS (TCP port 443) traffic from any IP address."
  type            = "ingress"
  from_port       = 443
  to_port         = 443
  protocol        = "tcp"
  cidr_blocks     = ["0.0.0.0/0"]

  security_group_id = "${aws_security_group.kubernetes.id}"
}

# Incorrect , it should now allow unsecured connections
 # resource "aws_security_group_rule" "allow_http_from_web" {
  # description = "Allows inbound HTTP (TCP port 80) traffic from any IP address."
  # type            = "ingress"
  # from_port       = 80
  # to_port         = 80
  # protocol        = "tcp"
  # cidr_blocks     = ["0.0.0.0/0"]

  # security_group_id = "${aws_security_group.kubernetes.id}"
# }



resource "aws_security_group_rule" "allow_all_out" {
  description = "Allows all outbound traffic to any IP address."
  type            = "egress"
  from_port       = 0
  to_port         = 0
  protocol        = "-1"
  cidr_blocks     = ["0.0.0.0/0"]

  security_group_id = "${aws_security_group.kubernetes.id}"
}
