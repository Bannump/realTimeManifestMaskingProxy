# Build all images and deploy to Kubernetes (kustomize)
# Usage: .\scripts\deploy.ps1
# For Minikube: minikube start; minikube docker-env | Invoke-Expression; .\scripts\deploy.ps1

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent (Split-Path -Parent $PSCommandPath)

Write-Host "Building Docker images..."
Set-Location $root
docker build -t control-plane:latest ./control_plane
docker build -t origin:latest ./origin
docker build -t orchestrator:latest ./go
docker build -t edge:latest ./edge

Write-Host "Deploying to Kubernetes..."
kubectl apply -k $root/kubernetes

Write-Host "Done. Check: kubectl get pods -n manifest-proxy"
