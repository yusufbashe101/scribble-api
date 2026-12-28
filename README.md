# Scribble API

A containerised REST API built with Go and deployed to AWS ECS Fargate using Docker, Terraform and GitHub Actions.

## Architecture

<img width="1536" height="1024" alt="updated architecture" src="https://github.com/user-attachments/assets/72628836-9240-4ea5-987f-e408d11abb90" />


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
```

## Tech Stack

- **Application:** Go, REST API
- **Containerisation:** Docker
- **Cloud:** AWS ECS Fargate, ECR, VPC, ALB, IAM, Route 53
- **Infrastructure as Code:** Terraform
- **Automation:** GitHub Actions, AWS OIDC
- **Security:** AWS Certificate Manager, HTTPS
- **State Management:** Amazon S3

## Live Application

- **API:** [https://scribbleapi.online](https://scribbleapi.online)
<img width="1912" height="1021" alt="scribble api website" src="https://github.com/user-attachments/assets/b3d8266b-8814-4625-a732-902bb72136b2" />
- **Health Check:** [https://scribbleapi.online/health](https://scribbleapi.online/health)

<img width="375" height="196" alt="Screenshot 2026-12-23 140116" src="https://github.com/user-attachments/assets/085de794-e50c-41b5-9cc0-64d587ae65de" />

## Features

- Create and retrieve notes through REST endpoints.
- Docker containerisation with automated image builds.
- ECS Fargate deployment with rolling updates.
- Modular Terraform infrastructure.
- Custom domain with HTTPS.
- Remote Terraform state configuration using S3.

### Docker Image Optimisation

Optimised the Docker image by applying Go build optimisations, including binary stripping and path trimming, while retaining the multi-stage build and minimal `scratch` runtime.

- Reduced image disk usage from **15.4 MB to 9.5 MB**.
- Achieved a **38.3% reduction** in Docker image disk usage.
- Reduced image content size from 5.57 MB to 2.86 MB.
- Verified the optimised container runs successfully.
- Passed application health checks through `/health`.
- Updated the Dockerfile and pushed the changes to GitHub.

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

## AWS Infrastructure & Terraform

The AWS environment is provisioned using reusable Terraform modules.

**Root configuration:**

- `main.tf` – Connects the infrastructure modules.
- `variables.tf` – Defines input variables.
- `outputs.tf` – Exposes infrastructure outputs.
- `provider.tf` – Configures AWS and the S3 backend.

**Infrastructure modules:**

- VPC – Networking and subnets.
- ALB – Load balancing and traffic routing.
- ECS – Fargate cluster and service.
- ECR – Container image repository.
- IAM – Roles and permissions.
- Route 53 – Domain configuration.

### Terraform Remote State Locking

Implemented native Terraform state locking through the Amazon S3 backend using Terraform's `use_lockfile` configuration.

- Enabled native S3 state locking to prevent concurrent Terraform operations.
- Configured the required S3 permissions for state and lock file management.
- Updated the GitHub Actions IAM role to support remote state locking through AWS OIDC authentication.
- Verified Terraform backend initialisation through GitHub Actions.

### Terraform Commands

Run from the `infra` directory:

```bash
terraform init
terraform validate
terraform plan
terraform apply
```

Terraform is configured to use Amazon S3 for remote state management.

## CI/CD & GitHub Actions

### Application Deployment – `deploy.yml`

Triggered by pushes to the `main` branch.

1. Checks out the repository.
2. Builds the Docker image.
3. Authenticates with AWS using OIDC.
4. Pushes the image to Amazon ECR.
5. Deploys the updated application to ECS.

**Status:** Successfully tested.

### Infrastructure Workflow – `terraform.yml`

Configured to automate:

1. Terraform initialisation.
2. Formatting and validation.
3. Infrastructure planning.
4. Infrastructure deployment.
 
<img width="1832" height="845" alt="terraform worflows" src="https://github.com/user-attachments/assets/3002a226-7a2e-4585-8b93-accacabdc470" />


**Status:** Configured; AWS OIDC authentication troubleshooting remains outstanding.

## Author

**Yusuf Bashe** | DevOps Engineering Project
