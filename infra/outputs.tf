
output "vpc_id" {
  value = module.vpc.vpc_id
}

output "alb_dns_name" {
  value = module.alb.alb_dns_name
}

output "api_url" {
  value = "http://${module.alb.alb_dns_name}"
}

output "ecs_cluster_name" {
  value = module.ecs.cluster_name
}

output "ecs_service_name" {
  value = module.ecs.service_name
}

output "ecr_repository_url" {
  value = module.ecr.repository_url
}

output "ecs_execution_role_arn" {
  value = module.iam.ecs_execution_role_arn
}

output "github_actions_role_arn" {
  value = module.iam.github_actions_role_arn
}

output "route53_nameservers" {
  value = try(module.route53[0].name_servers, [])
}
