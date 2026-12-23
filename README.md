# Scribble API

A containerised REST API built with Go and deployed to AWS ECS Fargate using Docker, Terraform and GitHub Actions.

## Architecture

![Scribble API Architecture](architecture.png)

## Repository Structure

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
        
## Tech Stack

- **Application:** Go, REST API
- **Containerisation:** Docker
- **Cloud:** AWS ECS Fargate, ECR, VPC, ALB, IAM, Route 53
- **Infrastructure as Code:** Terraform
- **Automation:** GitHub Actions, AWS OIDC
- **Security:** AWS Certificate Manager, HTTPS
- **State Management:** Amazon S3

## Live Application

- **API:** https://scribbleapi.online
- **Health Check:** https://scribbleapi.online/health

## Features

- Create and retrieve notes through REST endpoints.
- Docker containerisation with automated image builds.
- ECS Fargate deployment with rolling updates.
- Modular Terraform infrastructure.
- Custom domain with HTTPS.
- Remote Terraform state configuration using S3.

## Getting Started

### Prerequisites

- Git
- Docker Desktop
- Terraform
- AWS account and AWS CLI

### Clone the Repository

```bash
git clone https://github.com/yusufbashe101/scribble-api.git
cd scribble-api
```

## Local Development

### Build the Docker Image

```bash
docker build -t scribble-api ./app
```

### Run the Container

```bash
docker run -p 8080:8080 scribble-api
```

### Check Application Health

```bash
curl http://localhost:8080/health
```

*Note: These local Docker commands assume the application uses port 8080 and the Dockerfile is located directly inside `app`. Adjust if your actual configuration differs.*

## AWS Infrastructure & Terraform

The AWS environment is provisioned using Terraform, with reusable modules to organise the infrastructure.

### Root Configuration

- `main.tf` – Connects the infrastructure modules.
- `variables.tf` – Defines configurable input variables.
- `outputs.tf` – Exposes infrastructure outputs.
- `provider.tf` – Configures the AWS provider and S3 remote backend.

### Infrastructure Modules

- VPC – Networking and subnets.
- ALB – Load balancing and traffic routing.
- ECS – Fargate cluster and service.
- ECR – Container image repository.
- IAM – Roles and permissions.
- Route 53 – Domain configuration.

### Terraform Commands

Run these commands from the `infra` directory:

```bash
terraform init
terraform validate
terraform plan
terraform apply
```

Terraform is also configured to use an S3 backend for remote state management.

## CI/CD & GitHub Actions

GitHub Actions automates the application deployment process and provides a separate workflow for infrastructure changes.

### Application Deployment – `deploy.yml`

Triggered by pushes to the `main` branch.

1. Checks out the repository.
2. Builds the Docker image.
3. Authenticates with AWS using OIDC.
4. Pushes the image to Amazon ECR.
5. Updates the ECS service with the latest application version.

**Status:** Successfully tested.

### Infrastructure Workflow – `terraform.yml`

Designed to automate:

1. Terraform initialisation.
2. Formatting and validation.
3. Infrastructure planning.
4. Infrastructure deployment.

**Status:** Workflow configured; AWS OIDC authentication troubleshooting remains outstanding.


## Author

**Yusuf Bashe** | DevOps Engineering Project
