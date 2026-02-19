# LedgerFlow Deployment Guide

This guide covers deploying LedgerFlow to production environments.

## Table of Contents

1. [AWS Deployment](#aws-deployment)
2. [GCP Deployment](#gcp-deployment)
3. [Azure Deployment](#azure-deployment)
4. [Configuration](#configuration)
5. [Monitoring](#monitoring)
6. [Backup & Recovery](#backup--recovery)

## AWS Deployment

### Architecture Overview

```
┌─────────────────────────────────────────┐
│  Route 53 (DNS)                         │
└──────────────────┬──────────────────────┘
                   │
┌──────────────────▼──────────────────────┐
│  CloudFront (CDN)                       │
└──────────────────┬──────────────────────┘
                   │
┌──────────────────▼──────────────────────┐
│  Application Load Balancer              │
│  (Port 80, 443 with SSL/TLS)           │
└──────────────────┬──────────────────────┘
         ┌─────────┼─────────┐
      ┌──▼──┐  ┌───▼──┐  ┌──▼──┐
      │ ECS │  │ ECS  │  │ ECS │ (Fargate)
      │ Pod │  │ Pod  │  │ Pod │ (Auto-scaling)
      └─────┘  └──────┘  └─────┘
         ┌─────────┴─────────┐
      ┌──▼──────────────────┐
      │  RDS PostgreSQL     │
      │  (Multi-AZ)         │
      │  (Read Replicas)    │
      └─────────────────────┘
```

### Step-by-Step AWS Deployment

#### 1. Build and Push Docker Image

```bash
# Authenticate with ECR
aws ecr get-login-password --region us-east-1 | docker login --username AWS --password-stdin YOUR_ACCOUNT_ID.dkr.ecr.us-east-1.amazonaws.com

# Build image
docker build -t ledgerflow:latest .

# Tag image
docker tag ledgerflow:latest YOUR_ACCOUNT_ID.dkr.ecr.us-east-1.amazonaws.com/ledgerflow:latest

# Push to ECR
docker push YOUR_ACCOUNT_ID.dkr.ecr.us-east-1.amazonaws.com/ledgerflow:latest
```

#### 2. Create RDS PostgreSQL Instance

```bash
aws rds create-db-instance \
  --db-instance-identifier ledgerflow-db \
  --engine postgres \
  --engine-version 15.4 \
  --db-instance-class db.t4g.small \
  --storage-type gp3 \
  --allocated-storage 100 \
  --master-username postgres \
  --master-user-password YOUR_SECURE_PASSWORD \
  --db-name ledgerflow \
  --vpc-security-group-ids sg-xxxxxxxx \
  --multi-az \
  --backup-retention-period 7 \
  --enable-cloudwatch-logs-exports postgresql \
  --enable-iam-database-authentication
```

#### 3. Create ECS Cluster

```bash
aws ecs create-cluster \
  --cluster-name ledgerflow-cluster \
  --capacity-providers FARGATE FARGATE_SPOT \
  --default-capacity-provider-strategy capacityProvider=FARGATE
```

#### 4. Create Task Definition

Create `ecs-task-definition.json`:

```json
{
  "family": "ledgerflow-task",
  "networkMode": "awsvpc",
  "requiresCompatibilities": ["FARGATE"],
  "cpu": "512",
  "memory": "1024",
  "containerDefinitions": [
    {
      "name": "ledgerflow",
      "image": "YOUR_ACCOUNT_ID.dkr.ecr.us-east-1.amazonaws.com/ledgerflow:latest",
      "portMappings": [
        {
          "containerPort": 8080,
          "hostPort": 8080,
          "protocol": "tcp"
        }
      ],
      "environment": [
        {
          "name": "SERVER_HOST",
          "value": "0.0.0.0"
        },
        {
          "name": "SERVER_PORT",
          "value": "8080"
        }
      ],
      "secrets": [
        {
          "name": "DB_HOST",
          "valueFrom": "arn:aws:secretsmanager:us-east-1:YOUR_ACCOUNT_ID:secret:ledgerflow/db-host"
        },
        {
          "name": "DB_PASSWORD",
          "valueFrom": "arn:aws:secretsmanager:us-east-1:YOUR_ACCOUNT_ID:secret:ledgerflow/db-password"
        }
      ],
      "logConfiguration": {
        "logDriver": "awslogs",
        "options": {
          "awslogs-group": "/ecs/ledgerflow",
          "awslogs-region": "us-east-1",
          "awslogs-stream-prefix": "ecs"
        }
      }
    }
  ]
}
```

Register task definition:

```bash
aws ecs register-task-definition \
  --cli-input-json file://ecs-task-definition.json
```

#### 5. Create ECS Service

```bash
aws ecs create-service \
  --cluster ledgerflow-cluster \
  --service-name ledgerflow-service \
  --task-definition ledgerflow-task \
  --desired-count 3 \
  --launch-type FARGATE \
  --network-configuration "awsvpcConfiguration={subnets=[subnet-xxx,subnet-yyy],securityGroups=[sg-zzz],assignPublicIp=DISABLED}" \
  --load-balancers targetGroupArn=arn:aws:elasticloadbalancing:us-east-1:YOUR_ACCOUNT_ID:targetgroup/ledgerflow/xxx,containerName=ledgerflow,containerPort=8080
```

#### 6. Configure Auto-Scaling

```bash
# Register scalable target
aws application-autoscaling register-scalable-target \
  --service-namespace ecs \
  --resource-id service/ledgerflow-cluster/ledgerflow-service \
  --scalable-dimension ecs:service:DesiredCount \
  --min-capacity 2 \
  --max-capacity 10

# Create scaling policy
aws application-autoscaling put-scaling-policy \
  --policy-name ledgerflow-scale-policy \
  --service-namespace ecs \
  --resource-id service/ledgerflow-cluster/ledgerflow-service \
  --scalable-dimension ecs:service:DesiredCount \
  --policy-type TargetTrackingScaling \
  --target-tracking-scaling-policy-configuration file://scaling-policy.json
```

#### 7. Setup Application Load Balancer

```bash
aws elbv2 create-load-balancer \
  --name ledgerflow-alb \
  --subnets subnet-xxx subnet-yyy \
  --security-groups sg-xxx \
  --scheme internet-facing \
  --type application \
  --ip-address-type ipv4

# Create target group
aws elbv2 create-target-group \
  --name ledgerflow-tg \
  --protocol HTTP \
  --port 8080 \
  --vpc-id vpc-xxx \
  --health-check-protocol HTTP \
  --health-check-path /api/v1/health \
  --health-check-interval-seconds 30 \
  --health-check-timeout-seconds 5 \
  --healthy-threshold-count 2 \
  --unhealthy-threshold-count 3
```

## GCP Deployment

### Architecture Overview

```
Cloud Load Balancing
      │
   Cloud Run (Serverless)
      │
   Cloud SQL (PostgreSQL)
```

### Step-by-Step GCP Deployment

#### 1. Build and Push to Artifact Registry

```bash
# Authenticate
gcloud auth configure-docker us-central1-docker.pkg.dev

# Build image
docker build -t us-central1-docker.pkg.dev/PROJECT_ID/docker-repo/ledgerflow .

# Push
docker push us-central1-docker.pkg.dev/PROJECT_ID/docker-repo/ledgerflow
```

#### 2. Create Cloud SQL Instance

```bash
gcloud sql instances create ledgerflow-db \
  --database-version POSTGRES_15 \
  --tier db-f1-micro \
  --region us-central1 \
  --backup \
  --backup-start-time 03:00 \
  --enable-bin-log
```

#### 3. Deploy to Cloud Run

```bash
gcloud run deploy ledgerflow \
  --image us-central1-docker.pkg.dev/PROJECT_ID/docker-repo/ledgerflow \
  --platform managed \
  --region us-central1 \
  --memory 512Mi \
  --cpu 1 \
  --timeout 300 \
  --set-env-vars DB_HOST=DB_PRIVATE_IP,DB_USER=postgres,DB_NAME=ledgerflow \
  --set-secrets DB_PASSWORD=ledgerflow-db-password:latest \
  --minimum-instances 1 \
  --maximum-instances 100 \
  --allow-unauthenticated
```

#### 4. Setup Cloud Load Balancing

```bash
# Create backend service
gcloud compute backend-services create ledgerflow-backend \
  --global \
  --protocol HTTP \
  --enable-cdn

# Create URL map
gcloud compute url-maps create ledgerflow-lb \
  --default-service ledgerflow-backend

# Create HTTP proxy
gcloud compute target-http-proxies create ledgerflow-proxy \
  --url-map ledgerflow-lb

# Create forwarding rule
gcloud compute forwarding-rules create ledgerflow-forwarding-rule \
  --global \
  --target-http-proxy ledgerflow-proxy \
  --address ledgerflow-ip \
  --ports 80
```

## Azure Deployment

### Step-by-Step Azure Deployment

#### 1. Create Container Registry

```bash
az acr create --resource-group ledgerflow-rg \
  --name ledgerflowacr \
  --sku Basic

# Build and push
az acr build --registry ledgerflowacr \
  --image ledgerflow:latest .
```

#### 2. Create PostgreSQL Server

```bash
az postgres server create \
  --resource-group ledgerflow-rg \
  --name ledgerflow-db \
  --location eastus \
  --admin-user postgres \
  --admin-password YOUR_SECURE_PASSWORD \
  --sku-name B_Gen5_1 \
  --storage-size 51200 \
  --backup-retention 7
```

#### 3. Deploy to App Service

```bash
# Create App Service Plan
az appservice plan create \
  --name ledgerflow-plan \
  --resource-group ledgerflow-rg \
  --is-linux \
  --sku P1V2

# Create Web App
az webapp create --resource-group ledgerflow-rg \
  --plan ledgerflow-plan \
  --name ledgerflow-api \
  --deployment-container-image-name ledgerflowacr.azurecr.io/ledgerflow:latest

# Configure container
az webapp config container set \
  --name ledgerflow-api \
  --resource-group ledgerflow-rg \
  --docker-custom-image-name ledgerflowacr.azurecr.io/ledgerflow:latest \
  --docker-registry-server-url https://ledgerflowacr.azurecr.io \
  --docker-registry-server-user <acr-username> \
  --docker-registry-server-password <acr-password>
```

## Configuration

### Environment Variables

```bash
# Server
export SERVER_HOST=0.0.0.0
export SERVER_PORT=8080

# Database
export DB_HOST=your-db-host.region.rds.amazonaws.com
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=your-secure-password
export DB_NAME=ledgerflow
export DB_SSLMODE=require

# Logging
export LOG_LEVEL=info
export LOG_FORMAT=json
```

### Secrets Management

**AWS Secrets Manager**:
```bash
aws secretsmanager create-secret \
  --name ledgerflow/db-password \
  --secret-string "your-secure-password"
```

**GCP Secret Manager**:
```bash
echo -n "your-secure-password" | gcloud secrets create ledgerflow-db-password --data-file=-
```

**Azure Key Vault**:
```bash
az keyvault secret set \
  --vault-name ledgerflow-kv \
  --name db-password \
  --value "your-secure-password"
```

## Monitoring

### Set Up CloudWatch (AWS)

```bash
# Create custom metrics
aws cloudwatch put-metric-alarm \
  --alarm-name ledgerflow-high-latency \
  --alarm-description "Alert when API latency is high" \
  --metric-name Latency \
  --namespace AWS/ApplicationELB \
  --statistic Average \
  --period 300 \
  --threshold 1000 \
  --comparison-operator GreaterThanThreshold
```

### Set Up Cloud Monitoring (GCP)

```bash
# Create alerting policy
gcloud alpha monitoring policies create \
  --notification-channels CHANNEL_ID \
  --display-name "LedgerFlow High Error Rate" \
  --condition-display-name "Error Rate > 5%" \
  --condition-threshold-value 5 \
  --condition-threshold-duration 60s
```

## Backup & Recovery

### Regular Backups

```bash
# AWS RDS automated backups
aws rds modify-db-instance \
  --db-instance-identifier ledgerflow-db \
  --backup-retention-period 30 \
  --preferred-backup-window "03:00-04:00"

# Manual snapshot
aws rds create-db-snapshot \
  --db-instance-identifier ledgerflow-db \
  --db-snapshot-identifier ledgerflow-snapshot-$(date +%Y%m%d)
```

### Disaster Recovery

```bash
# Restore from snapshot
aws rds restore-db-instance-from-db-snapshot \
  --db-instance-identifier ledgerflow-db-restored \
  --db-snapshot-identifier ledgerflow-snapshot-20240219
```

---

**Last updated**: February 2024
