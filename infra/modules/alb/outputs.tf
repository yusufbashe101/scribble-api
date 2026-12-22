output "alb_arn" {
  value = aws_lb.scribble.arn
}

output "alb_dns_name" {
  value = aws_lb.scribble.dns_name
}

output "alb_zone_id" {
  value = aws_lb.scribble.zone_id
}

output "alb_security_group_id" {
  value = aws_security_group.alb.id
}

output "target_group_arn" {
  value = aws_lb_target_group.scribble.arn
}