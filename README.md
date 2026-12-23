# Scribble API

A containerised REST API built with Go and deployed to AWS ECS Fargate using Docker, Terraform and GitHub Actions.

## Architecture

![Scribble API Architecture](architecture.png)

## Tech Stack

- **Application:** Go, REST API
- **Containerisation:** Docker
- **AWS:** ECS Fargate, ECR, VPC, ALB, IAM, Route 53
- **Infrastructure:** Terraform
- **CI/CD:** GitHub Actions, AWS OIDC
- **Security:** HTTPS with AWS Certificate Manager
- **Remote State:** Amazon S3

## Features

- Create and retrieve notes through REST endpoints.
- Automated Docker builds and ECS deployments.
- Modular AWS infrastructure provisioned with Terraform.
- Custom domain with HTTPS.
- Remote Terraform state management.

## Live Application

- **Application:** https://scribbleapi.online
- **Health Check:** https://scribbleapi.online/health

## Terraform Infrastructure

Infrastructure is managed through reusable Terraform modules.

**Root configuration:**
- `main.tf` – Connects the infrastructure modules.
- `variables.tf` – Defines input variables.
- `outputs.tf` – Exposes infrastructure outputs.
- `provider.tf` – Configures AWS and the S3 backend.

**Modules:** VPC, ALB, ECS, ECR, IAM and Route 53.

## GitHub Actions & CI/CD

**Application deployment (`deploy.yml`):**

1. Builds the Docker image.
2. Authenticates with AWS using OIDC.
3. Pushes the image to ECR.
4. Deploys the updated application to ECS.

**Status:** Successfully tested.

**Terraform workflow (`terraform.yml`):**

Configured to format, initialise, validate, plan and apply infrastructure changes.

**Status:** Configured; AWS OIDC authentication still requires troubleshooting.

## Project Structure

```text
scribble-api/
├── app/
├── infra/
│   ├── main.tf
│   ├── variables.tf
│   ├── outputs.tf
│   ├── provider.tf
│   └── modules/
│       ├── vpc/
│       ├── alb/
│       ├── ecs/
│       ├── ecr/
│       ├── iam/
│       └── route53/
└── .github/
    └── workflows/
        ├── deploy.yml
        └── terraform.yml
```

## Author

**Yusuf Bashe** | DevOps Engineering Project




