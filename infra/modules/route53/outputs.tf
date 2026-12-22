output "hosted_zone_id" {
  value = aws_route53_zone.main.zone_id
}

output "api_record_name" {
  value = aws_route53_record.api.name
}

output "name_servers" {
  value = aws_route53_zone.main.name_servers
}