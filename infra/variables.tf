variable "aws_region" {
  type    = string
  default = "eu-west-1"
}

variable "vpc_cidr" {
  type    = string
  default = "10.0.0.0/16"
}

variable "public_subnet_a_cidr" {
  type    = string
  default = "10.0.1.0/24"
}

variable "public_subnet_b_cidr" {
  type    = string
  default = "10.0.2.0/24"
}

variable "availability_zone_a" {
  type    = string
  default = "eu-west-1a"
}

variable "availability_zone_b" {
  type    = string
  default = "eu-west-1b"
}

variable "image_uri" {
  type    = string
  default = "981708386411.dkr.ecr.eu-west-1.amazonaws.com/scribble-api:day3"
}

variable "github_oidc_subject" {
  type = string
}
variable "enable_dns" {
  type    = bool
  default = false
}

variable "domain_name" {
  type    = string
  default = ""
}

variable "record_name" {
  type    = string
  default = ""
}