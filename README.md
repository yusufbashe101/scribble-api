# Scribble API – AWS ECS Fargate Deployment

A containerised REST API built with Go and deployed to AWS using Docker, Amazon ECS Fargate, Amazon ECR, Terraform and an Application Load Balancer.

This project demonstrates practical experience with containerisation, Infrastructure as Code, AWS networking and cloud deployment.

## Architecture

![AWS Architecture](architecture.png)

## Technologies Used

| Technology | Purpose |
|---|---|
| Go | REST API development |
| Docker | Application containerisation |
| AWS ECS Fargate | Running the application |
| Amazon ECR | Docker image storage |
| Application Load Balancer | Routing HTTP traffic |
| Amazon VPC | Cloud networking |
| Terraform | Infrastructure as Code |
| AWS IAM | Identity and access management |
| CloudWatch | Container logging |
| GitHub Actions | CI/CD workflow integration |

## Application Features

| Endpoint | Method | Description |
|---|---|---|
| `/` | GET | API homepage |
| `/health` | GET | Application health check |
| `/api/notes` | GET | Retrieve notes |
| `/api/notes` | POST | Create a note |

## AWS Infrastructure

The infrastructure was provisioned using Terraform and includes:

- Custom VPC (`10.0.0.0/16`)
- Two public subnets across separate Availability Zones
- Internet Gateway and public routing
- Security Groups controlling ALB and ECS traffic
- ECS Cluster, Task Definition and Fargate Service
- Amazon ECR repository
- Application Load Balancer and Target Group
- CloudWatch Log Group
- IAM execution role and permissions

## Deployment Process

1. Developed the REST API using Go.
2. Created a multi-stage Dockerfile.
3. Built and tested the Docker image locally.
4. Pushed the image to Amazon ECR.
5. Provisioned AWS infrastructure using Terraform.
6. Deployed the application to Amazon ECS Fargate.
7. Configured an Application Load Balancer.
8. Verified the live application through its health endpoint.

## Live Application

**Health endpoint:**

[Open Scribble API Health Check](http://scribble-alb-952996102.eu-west-1.elb.amazonaws.com/health)

Expected response:

```json
{
  "status": "ok"
}
```

## Deployment Screenshots

### Live API Health Check

![API Health Check](api-health.png)

### ECS Deployment

![ECS Deployment](ecs-deployment.png)

## CI/CD

A GitHub Actions workflow has been created to integrate GitHub with AWS using OpenID Connect (OIDC).

The planned pipeline includes:

- Triggering on pushes to `main`.
- Authenticating with AWS through OIDC.
- Building and pushing Docker images to ECR.
- Updating the ECS service.

**Status:** AWS OIDC authentication and fully automated deployment are still being finalised. The current application deployment was completed manually and successfully verified.

## Project Structure

```text
scribble-api/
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
├── architecture.png
├── api-health.png
├── ecs-deployment.png
├── .gitignore
└── README.md
```

## Key Outcomes

- Containerised and deployed a Go REST API.
- Provisioned AWS infrastructure using Terraform.
- Deployed a Fargate application behind an Application Load Balancer.
- Configured VPC networking, routing and security groups.
- Managed container images using Amazon ECR.
- Configured CloudWatch logging.
- Verified a live application deployment on AWS.

## Author

**Yusuf Bashe**  
DevOps Engineering Project

[GitHub Profile](https://github.com/yusufbashe101)
