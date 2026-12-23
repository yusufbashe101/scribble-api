
variable "vpc_id" {
  type = string
}

variable "alb_security_group_id" {
  type = string
}

variable "execution_role_arn" {
  type = string
}

variable "image_uri" {
  type = string
}

variable "aws_region" {
  type    = string
  default = "eu-west-1"
}

variable "target_group_arn" {
  type = string
}

variable "private_subnet_ids" {
  type = list(string)
}
