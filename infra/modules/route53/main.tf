
resource "aws_route53_zone" "main" {
  name = var.domain_name

  tags = {
    Name = "scribble-api-zone"
  }
}

resource "aws_route53_record" "api" {
  zone_id = aws_route53_zone.main.zone_id
  name    = var.record_name
  type    = "A"

  alias {
    name                   = var.alb_dns_name
    zone_id                = var.alb_zone_id
    evaluate_target_health = true
  }
}

resource "aws_route53_record" "acm_validation" {
  zone_id = aws_route53_zone.main.zone_id
  name    = "_8774320bea54004250c3fe140503181c.scribbleapi.online"
  type    = "CNAME"
  ttl     = 300
  records = ["_4e8b1720206a49f27b022bcce17cbb84.wzccmgtwzk.acm-validations.aws"]
}
