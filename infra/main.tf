
module "vpc" {
  source = "./modules/vpc"

  vpc_cidr              = var.vpc_cidr
  public_subnet_a_cidr  = var.public_subnet_a_cidr
  public_subnet_b_cidr  = var.public_subnet_b_cidr
  availability_zone_a   = var.availability_zone_a
  availability_zone_b   = var.availability_zone_b
}

module "iam" {
  source = "./modules/iam"

  github_oidc_subject = var.github_oidc_subject
}

module "alb" {
  source = "./modules/alb"

  vpc_id = module.vpc.vpc_id

  public_subnet_ids = [
    module.vpc.public_subnet_a_id,
    module.vpc.public_subnet_b_id
  ]
}

module "ecr" {
  source = "./modules/ecr"
}

module "ecs" {
  source = "./modules/ecs"

  vpc_id                = module.vpc.vpc_id
  alb_security_group_id = module.alb.alb_security_group_id
  execution_role_arn    = module.iam.ecs_execution_role_arn
  image_uri             = var.image_uri
  aws_region            = var.aws_region
  target_group_arn      = module.alb.target_group_arn

  public_subnet_ids = [
    module.vpc.public_subnet_a_id,
    module.vpc.public_subnet_b_id
  ]

  depends_on = [module.iam]
}

module "route53" {
  count  = var.enable_dns ? 1 : 0
  source = "./modules/route53"

  domain_name  = var.domain_name
  record_name  = var.record_name
  alb_dns_name = module.alb.alb_dns_name
  alb_zone_id  = module.alb.alb_zone_id
}
