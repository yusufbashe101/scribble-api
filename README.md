# Scribble API – AWS ECS Fargate Deployment

A containerised REST API deployed on AWS using Docker, Amazon ECS Fargate, Amazon ECR, Terraform and an Application Load Balancer.

This project demonstrates the deployment of a Go application using Infrastructure as Code, containerisation and AWS cloud infrastructure.

## Architecture
![AWS Architecture](architecture.png)

```mermaid
flowchart TD
    A[User / Browser] --> B[Application Load Balancer]
    B --> C[ECS Fargate Service]
    C --> D[Scribble API Container]
    D --> E[Go REST API]
    
    F[Docker Image] --> G[Amazon ECR]
    G --> C
    
    H[Terraform] --> I[AWS Infrastructure]
    I --> B
    I --> C
    I --> G
    
    C --> J[CloudWatch Logs]
```

## Technologies Used

| Technology | Purpose |
|---|---|
| AWS ECS Fargate | Runs the containerised application |
| Amazon ECR | Stores Docker images |
| Application Load Balancer | Routes incoming HTTP traffic |
| Amazon VPC | Provides network isolation |
| AWS IAM | Manages permissions and access |
| Terraform | Provisions AWS infrastructure |
| Docker | Builds and packages the application |
| GitHub Actions | CI/CD workflow integration |
| Go | Application development |
| CloudWatch | Container logging |

## Application Features

The API is built using Go and exposes the following endpoints:

| Endpoint | Method | Description |
|---|---|---|
| `/` | GET | Returns the API homepage |
| `/health` | GET | Returns application health status |
| `/api/notes` | GET | Retrieves notes |
| `/api/notes` | POST | Creates a note |

## AWS Infrastructure

The infrastructure is provisioned using Terraform and includes:

- Custom AWS VPC (`10.0.0.0/16`)
- Two public subnets across separate Availability Zones
- Internet Gateway and public routing
- Security Groups controlling traffic between the ALB and ECS
- ECS Cluster running Fargate tasks
- ECS Task Definition and ECS Service
- Amazon ECR repository
- Application Load Balancer and Target Group
- CloudWatch Log Group
- IAM execution role and permissions

## Deployment Process

1. Developed the REST API using Go.
2. Created a multi-stage Dockerfile to containerise the application.
3. Built and tested the Docker image locally.
4. Created an Amazon ECR repository and pushed the image.
5. Provisioned the AWS infrastructure using Terraform.
6. Deployed the application to Amazon ECS Fargate.
7. Configured an Application Load Balancer to route HTTP traffic to the ECS service.
8. Verified the deployment using the application's health endpoint.

## CI/CD

A GitHub Actions workflow is included in the repository to integrate GitHub with AWS using OpenID Connect (OIDC).

The intended pipeline is to:

- Trigger on pushes to the `main` branch.
- Authenticate with AWS using OIDC.
- Build the Docker image.
- Push the image to Amazon ECR.
- Update the ECS service with the latest deployment.

The AWS OIDC authentication and fully automated deployment are still being finalised. The current application deployment has been completed and verified manually.

## Health Check

The application is accessible through the AWS Application Load Balancer.

**Live health endpoint:**

http://scribble-alb-952996102.eu-west-1.elb.amazonaws.com/health

Expected response:

```json
{
  "status": "ok"
}
```

## Project Structure

```text
scribble-project/
│
├── app/
│   ├── Dockerfile
│   ├── go.mod
│   └── main.go
│
├── terraform/
│   ├── main.tf
│   └── .terraform.lock.hcl
│
├── .github/
│   └── workflows/
│       └── deploy.yml
│
└── .gitignore
```

## Key Outcomes

- Containerised a Go REST API using Docker.
- Deployed a containerised application to AWS ECS Fargate.
- Provisioned cloud infrastructure using Terraform.
- Configured an Application Load Balancer and target group.
- Published Docker images to Amazon ECR.
- Configured IAM roles and explored GitHub Actions OIDC authentication.
- Successfully verified the live application through its AWS load balancer.

## Author

**Yusuf Bashe**  
DevOps Engineering Project

GitHub: https://github.com/yusufbashe101
