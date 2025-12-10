#!/bin/bash

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Environment configuration
ENVIRONMENT=${1:-"staging"}
REGION="us-east-1"
CLUSTER_NAME="agentic-gateway-${ENVIRONMENT}"
NAMESPACE="agentic-platform"

echo -e "${GREEN}Starting deployment to ${ENVIRONMENT} environment${NC}"

# Function for error handling
error_exit() {
    echo -e "${RED}Error: $1${NC}" >&2
    exit 1
}

# Check prerequisites
check_prerequisites() {
    echo "Checking prerequisites..."
    
    # Check AWS CLI
    if ! command -v aws &> /dev/null; then
        error_exit "AWS CLI is not installed"
    fi
    
    # Check kubectl
    if ! command -v kubectl &> /dev/null; then
        error_exit "kubectl is not installed"
    fi
    
    # Check helm
    if ! command -v helm &> /dev/null; then
        error_exit "helm is not installed"
    fi
    
    echo -e "${GREEN}✓ All prerequisites met${NC}"
}

# Configure AWS and EKS
configure_aws() {
    echo "Configuring AWS for ${ENVIRONMENT}..."
    
    # Assume role if needed
    if [[ -n "$AWS_ROLE_ARN" ]]; then
        echo "Assuming role ${AWS_ROLE_ARN}"
        aws sts assume-role --role-arn "$AWS_ROLE_ARN" --role-session-name "agentic-deploy-${ENVIRONMENT}" > /tmp/creds.json
        export AWS_ACCESS_KEY_ID=$(jq -r '.Credentials.AccessKeyId' /tmp/creds.json)
        export AWS_SECRET_ACCESS_KEY=$(jq -r '.Credentials.SecretAccessKey' /tmp/creds.json)
        export AWS_SESSION_TOKEN=$(jq -r '.Credentials.SessionToken' /tmp/creds.json)
    fi
    
    # Update kubeconfig
    echo "Updating kubeconfig for cluster ${CLUSTER_NAME}"
    aws eks update-kubeconfig --region "$REGION" --name "$CLUSTER_NAME" || error_exit "Failed to update kubeconfig"
    
    echo -e "${GREEN}✓ AWS configured successfully${NC}"
}

# Build and push Docker images
build_images() {
    echo "Building Docker images..."
    
    # Get version from git or use timestamp
    VERSION=${VERSION:-$(git rev-parse --short HEAD)}
    if [[ -z "$VERSION" ]]; then
        VERSION=$(date +%Y%m%d%H%M%S)
    fi
    
    # Build and push each service
    SERVICES=("gateway-api" "policy-engine" "audit-logger" "dashboard")
    
    for SERVICE in "${SERVICES[@]}"; do
        echo "Building ${SERVICE}:${VERSION}"
        
        # Build Docker image
        docker build -t ${ECR_REPO}/${SERVICE}:${VERSION} ./${SERVICE} || error_exit "Failed to build ${SERVICE}"
        docker build -t ${ECR_REPO}/${SERVICE}:latest ./${SERVICE}
        
        # Push to ECR
        echo "Pushing ${SERVICE}:${VERSION} to ECR"
        docker push ${ECR_REPO}/${SERVICE}:${VERSION} || error_exit "Failed to push ${SERVICE}"
        docker push ${ECR_REPO}/${SERVICE}:latest
        
        echo -e "${GREEN}✓ ${SERVICE} image pushed successfully${NC}"
    done
    
    export DEPLOY_VERSION=$VERSION
}

# Deploy infrastructure with Terraform
deploy_infrastructure() {
    echo "Deploying infrastructure with Terraform..."
    
    cd terraform-mvp
    
    # Initialize Terraform
    terraform init -backend-config="environments/${ENVIRONMENT}/backend.tfvars" || error_exit "Terraform init failed"
    
    # Select workspace
    terraform workspace select ${ENVIRONMENT} || terraform workspace new ${ENVIRONMENT}
    
    # Plan and apply
    terraform plan -var-file="environments/${ENVIRONMENT}/terraform.tfvars" -out=tfplan
    terraform apply tfplan || error_exit "Terraform apply failed"
    
    cd ..
    echo -e "${GREEN}✓ Infrastructure deployed successfully${NC}"
}

# Deploy Kubernetes manifests
deploy_kubernetes() {
    echo "Deploying to Kubernetes..."
    
    # Create namespace if not exists
    kubectl get namespace ${NAMESPACE} || kubectl create namespace ${NAMESPACE}
    
    # Apply base manifests
    echo "Applying base manifests..."
    kubectl apply -f k8s-mvp/namespace.yaml
    kubectl apply -f k8s-mvp/network-policies.yaml
    
    # Deploy each component
    echo "Deploying gateway-api..."
    cat k8s-mvp/gateway-api/deployment.yaml | \
        sed "s|your-registry/agentic-gateway:1.0.0|${ECR_REPO}/gateway-api:${DEPLOY_VERSION}|g" | \
        kubectl apply -f -
    
    echo "Deploying policy-engine..."
    cat k8s-mvp/policy-engine/deployment.yaml | \
        sed "s|your-registry/policy-engine:1.0.0|${ECR_REPO}/policy-engine:${DEPLOY_VERSION}|g" | \
        kubectl apply -f -
    
    echo "Deploying audit-logger..."
    cat k8s-mvp/audit-logger/deployment.yaml | \
        sed "s|your-registry/audit-logger:1.0.0|${ECR_REPO}/audit-logger:${DEPLOY_VERSION}|g" | \
        kubectl apply -f -
    
    echo "Deploying dashboard..."
    cat k8s-mvp/dashboard/deployment.yaml | \
        sed "s|your-registry/dashboard:1.0.0|${ECR_REPO}/dashboard:${DEPLOY_VERSION}|g" | \
        kubectl apply -f -
    
    # Wait for deployments
    echo "Waiting for deployments to be ready..."
    kubectl wait --for=condition=available --timeout=300s deployment/agentic-gateway -n ${NAMESPACE}
    kubectl wait --for=condition=available --timeout=300s deployment/policy-engine -n ${NAMESPACE}
    
    echo -e "${GREEN}✓ Kubernetes deployment completed${NC}"
}

# Run health checks
health_check() {
    echo "Running health checks..."
    
    # Get gateway endpoint
    GATEWAY_ENDPOINT=$(kubectl get svc agentic-gateway -n ${NAMESPACE} -o jsonpath='{.status.loadBalancer.ingress[0].hostname}')
    
    if [[ -z "$GATEWAY_ENDPOINT" ]]; then
        GATEWAY_ENDPOINT=$(kubectl get svc agentic-gateway -n ${NAMESPACE} -o jsonpath='{.spec.clusterIP}')
    fi
    
    # Check health endpoint
    echo "Checking gateway health..."
    for i in {1..30}; do
        if curl -f http://${GATEWAY_ENDPOINT}:8080/health > /dev/null 2>&1; then
            echo -e "${GREEN}✓ Gateway is healthy${NC}"
            break
        fi
        
        if [[ $i -eq 30 ]]; then
            error_exit "Gateway health check failed after 30 attempts"
        fi
        
        sleep 5
    done
    
    # Check metrics endpoint
    echo "Checking metrics endpoint..."
    curl -f http://${GATEWAY_ENDPOINT}:9090/metrics > /dev/null 2>&1 || error_exit "Metrics endpoint not accessible"
    
    echo -e "${GREEN}✓ All health checks passed${NC}"
}

# Run smoke tests
smoke_tests() {
    echo "Running smoke tests..."
    
    GATEWAY_ENDPOINT=$(kubectl get svc agentic-gateway -n ${NAMESPACE} -o jsonpath='{.status.loadBalancer.ingress[0].hostname}')
    
    # Test intent submission
    echo "Testing intent submission..."
    RESPONSE=$(curl -s -X POST http://${GATEWAY_ENDPOINT}:8080/api/v1/intent \
        -H "Content-Type: application/json" \
        -d '{
            "action": "query",
            "entity": "users",
            "fields": ["id", "name"],
            "limit": 1
        }')
    
    if [[ $(echo $RESPONSE | jq -r '.status') != "processing" ]]; then
        error_exit "Smoke test failed: Intent submission"
    fi
    
    echo -e "${GREEN}✓ Smoke tests passed${NC}"
}

# Main deployment flow
main() {
    check_prerequisites
    configure_aws
    deploy_infrastructure
    build_images
    deploy_kubernetes
    health_check
    smoke_tests
    
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}Deployment to ${ENVIRONMENT} completed successfully!${NC}"
    echo -e "${GREEN}========================================${NC}"
}

# Run main function
main