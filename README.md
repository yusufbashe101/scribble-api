# Scribble API

A containerised REST API built with Go and deployed to AWS ECS Fargate using Docker, Terraform and GitHub Actions.

## Architecture

![Scribble API Architecture](architecture.png)

## Tech Stack

- **Application:** Go, REST API
- **Containerisation:** Docker
- **AWS:** ECS Fargate, ECR, VPC, ALB, IAM, Route 53
- **Infrastructure:** Terraform (modular architecture)
- **CI/CD:** GitHub Actions, AWS OIDC
- **Security:** HTTPS with AWS Certificate Manager

## Features

- Create and retrieve notes through REST endpoints.
- Automated Docker builds and deployments to ECS.
- Custom domain with HTTPS.
- Infrastructure provisioned using Terraform.

## Live Application

**URL:** https://scribbleapi.online

**Health check:** https://scribbleapi.online/health

## Terraform Modules

- VPC
- ALB
- ECS
- ECR
- Route 53
- IAM

## Project Structure

```text
scribble-api/
├── app/
├── infra/
│   └── modules/
│       ├── vpc/
│       ├── alb/
│       ├── ecs/
│       ├── ecr/
│       ├── route53/
│       └── iam/
└── .github/
    └── workflows/
```

## Deployment

GitHub Actions automates the deployment process:

1. Build Docker image.
2. Authenticate with AWS using OIDC.
3. Push image to Amazon ECR.
4. Deploy updated container to ECS.

## Author

**Yusuf Bashe** | DevOps Engineering Project

[GitHub Profile](https://github.com/yusufbashe101)
