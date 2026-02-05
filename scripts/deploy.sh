#!/usr/bin/env bash
# Build all images and deploy to Kubernetes (kustomize)
# For Minikube: eval $(minikube docker-env) && ./scripts/deploy.sh

set -e
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

echo "Building Docker images..."
docker build -t control-plane:latest ./control_plane
docker build -t origin:latest ./origin
docker build -t orchestrator:latest ./go
docker build -t edge:latest ./edge

echo "Deploying to Kubernetes..."
kubectl apply -k "$ROOT/kubernetes"

echo "Done. Check: kubectl get pods -n manifest-proxy"
