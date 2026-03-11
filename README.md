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

# Pods endpoint
{"namespace":"interview","pod_count":2,"pods":[{"name":"interview-service-xxx","namespace":"interview","status":"Running","ready":true,"ip":"10.244.1.5","node":"interview-cluster-worker","start_time":"2024-01-01T12:00:00Z"}],"timestamp":"2024-01-01T12:00:00Z"}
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

| Endpoint  | Method | Description                            |
|-----------|--------|----------------------------------------|
| `/`       | GET    | Welcome message                        |
| `/health` | GET    | Health check (liveness/readiness)      |
| `/info`   | GET    | Application information                |
| `/pods`   | GET    | List pods in namespace (requires RBAC) |

## Environment-Specific Deployments (Kustomize)

This project supports environment-specific deployments using Kustomize overlays.

### Environment Differences

| Setting         | Dev       | Staging   | Prod       |
|-----------------|-----------|-----------|------------|
| Replicas        | 1         | 2         | 3          |
| CPU request     | 50m       | 100m      | 200m       |
| Memory request  | 32Mi      | 64Mi      | 128Mi      |
| LOG_LEVEL       | debug     | info      | warn       |
| NetworkPolicy   | No        | No        | Yes        |
| PDB             | No        | No        | Yes        |
| HPA             | No        | No        | Yes (3-10) |

### Deploy to an Environment

```bash
# Deploy to dev (1 replica, debug logging)
kubectl apply -k kustomize/overlays/dev

# Deploy to staging (2 replicas, info logging)
kubectl apply -k kustomize/overlays/staging

# Deploy to prod (3 replicas, warn logging + NetworkPolicy, PDB, HPA)
kubectl apply -k kustomize/overlays/prod
```

### Preview Before Applying

```bash
# See what will be created
kubectl kustomize kustomize/overlays/dev

# Diff against current state
kubectl diff -k kustomize/overlays/dev
```

### Switch Environments

```bash
# Delete current deployment
kubectl delete -f k8s/
# Or delete kustomize deployment
kubectl delete -k kustomize/overlays/dev

# Deploy new environment
kubectl apply -k kustomize/overlays/staging
```

### Verify Environment

Check the startup logs to see which environment is deployed:

```bash
kubectl logs -n interview -l app=interview-service | head -10
```

Example output:
```
========================================
  Application: interview-service
  Version:     1.0.0
  Environment: staging
  Log Level:   info
  Hostname:    staging-interview-service-xxx
  Port:        8080
========================================
```
