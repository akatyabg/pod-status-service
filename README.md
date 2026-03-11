# Infrastructure Engineer Interview Exercise

This repository contains a simple Go web service with Kubernetes deployment configurations for use in an infrastructure engineer interview.

## Prerequisites

- Docker installed and running
- Kind (Kubernetes in Docker) installed
- kubectl installed

### Installing Prerequisites (macOS)

```bash
# Install Kind
brew install kind

# Install kubectl
brew install kubectl
```

## Setup Instructions

### 1. Create the Kind Cluster

```bash
# Create the cluster with the provided configuration
kind create cluster --config kind-config.yaml

# Verify the cluster is running
kubectl cluster-info --context kind-interview-cluster

# Check nodes are ready
kubectl get nodes
```

### 2. Build the Docker Image

```bash
# Build the Docker image
docker build -t interview-service:latest .

# Verify the image was created
docker images | grep interview-service


```

### 3. Load the Image into Kind

Kind runs its own container registry, so we need to load our image into it:

```bash
# Load the image into the Kind cluster
kind load docker-image interview-service:latest --name interview-cluster
```

### 4. Deploy to Kubernetes

Apply the Kubernetes manifests in the correct order:

```bash
# Create the namespace first
kubectl apply -f k8s/namespace.yaml

# Create the ConfigMap
kubectl apply -f k8s/configmap.yaml

# Create the Deployment
kubectl apply -f k8s/deployment.yaml

# Create the Service
kubectl apply -f k8s/service.yaml
```

Or apply all at once:

```bash
kubectl apply -f k8s/
```

### 5. Verify the Deployment

```bash
# Check pods are running
kubectl get pods -n interview

# Check service is created
kubectl get svc -n interview

# Check deployment status
kubectl get deployment -n interview

# View pod logs
kubectl logs -n interview -l app=interview-service
```

### 6. Test the Service

The service is exposed on NodePort 30080:

```bash
# Test the root endpoint
curl http://localhost:30080/

# Test the health endpoint
curl http://localhost:30080/health

# Test the info endpoint
curl http://localhost:30080/info

# Get pods
curl http://localhost:30080/pods

```

Expected responses:

```bash
# Root endpoint
Welcome to the Interview Service!

# Health endpoint
{"status":"healthy","timestamp":"2024-01-01T12:00:00Z","version":"1.0.0"}

# Info endpoint
{"app_name":"interview-service","environment":"production","hostname":"interview-service-xxx","version":"1.0.0"}
```

# 7. Rebuild and redeploy
```bash
  docker build -t interview-service:latest .
  
  kind load docker-image interview-service:latest --name interview-cluster
  
  kubectl apply -f k8s/
  
  # Restart the pods to pick up the new image:
  kubectl rollout restart deployment/interview-service -n interview

  # Wait for pods to be ready, then test again:
  kubectl get pods -n interview -w


```
## Cleanup

```bash
# Delete all resources
kubectl delete -f k8s/

# Delete the Kind cluster
kind delete cluster --name interview-cluster
```


## Application Endpoints

| Endpoint  | Method | Description                    |
|-----------|--------|--------------------------------|
| `/`       | GET    | Welcome message                |
| `/health` | GET    | Health check (liveness/readiness) |
| `/info`   | GET    | Application information        |

## Configuration

The application is configured via environment variables defined in the ConfigMap:

| Variable      | Description              | Default           |
|---------------|--------------------------|-------------------|
| `APP_NAME`    | Application name         | interview-service |
| `APP_ENV`     | Environment name         | development       |
| `APP_PORT`    | Port to listen on        | 8080              |
| `APP_VERSION` | Application version      | 1.0.0             |

## Interview Notes

This setup provides a foundation for testing infrastructure engineering skills:

- Kubernetes resource management
- Docker image building
- Debugging container and pod issues
- Understanding of probes and health checks
- Service networking
- ConfigMap and environment variable usage
- Resource limits and requests
- Security contexts
