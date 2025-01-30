provider "aws" {
  version    = "~> 1.48"
  access_key = "${var.access_key}"
  secret_key = "${var.secret_key}"
  region     = "${var.region}"
}

provider "template" {
  version    = "1.0.0"
}

provider "random" {
  version    = "2.0.0"
}












