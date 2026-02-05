# Real-Time Manifest Masking Proxy

High-performance proxy that transforms HLS/DASH manifests with a **Data Plane** vs **Control Plane** architecture.

**Request flow:** Edge (Lua) → Orchestrator (Go) → Rule Engine (Python) → Transformer (C++).

## Components

| Layer | Tech | Role |
|-------|------|------|
| Edge | Lua / OpenResty | CIDR whitelist, header validation |
| Middleware | Go | Concurrency, orchestration, calls Python + C++ |
| Control Plane | Python / FastAPI | Masking rules per client (Redis/DB) |
| Data Plane | C++ | Manifest transformation (string_view, zero-copy) |

## Quick Start (Local with Docker Compose)

```bash
docker compose up -d
# Wait a few seconds for health checks, then test:
curl -H "User-ID: news-channel" http://localhost:8080/stream/playlist.m3u8
```

**If you get "Connection reset by peer"**: check edge logs: `docker compose logs edge`. Rebuild and restart: `docker compose up -d --build edge`.

---

## How to test this app

### 1. With Docker Compose (recommended first)

From the project root (PowerShell or WSL):

```bash
# Start everything
docker compose up -d

# Wait until all are running
docker compose ps

# Test the proxy (you should get an M3U8 manifest with SCTE-35 masked)
curl -H "User-ID: news-channel" http://localhost:8080/stream/playlist.m3u8

# Other clients: SCTE-35 left visible
curl -H "User-ID: sports-channel" http://localhost:8080/stream/playlist.m3u8
curl -H "User-ID: draftkings"     http://localhost:8080/stream/playlist.m3u8
```

**Debugging:**

```bash
docker compose logs edge          # Edge (OpenResty/Lua) errors
docker compose logs orchestrator  # Go proxy errors
docker compose logs control-plane # Python rules API
```

### 2. With Kubernetes

After `kubectl apply -k kubernetes/`, the edge service is `LoadBalancer`. Expose it or port-forward:

```bash
# Port-forward edge to localhost:8080
kubectl port-forward -n manifest-proxy svc/edge 8080:8080
# Then in another terminal:
curl -H "User-ID: news-channel" http://localhost:8080/stream/playlist.m3u8
```

Or use the LoadBalancer IP/hostname from `kubectl get svc -n manifest-proxy edge`.

## Deploy to Kubernetes

**Option A – Kustomize (no ArgoCD)**

```bash
# Build images (use minikube docker-env if using Minikube)
docker build -t control-plane:latest ./control_plane
docker build -t origin:latest ./origin
docker build -t orchestrator:latest ./go
docker build -t edge:latest ./edge

kubectl apply -k kubernetes/
```

Or run the script (Windows: `.\scripts\deploy.ps1`, Linux/Mac: `./scripts/deploy.sh`).

**Option B – ArgoCD (GitOps)**

1. Push this repo to Git and set `argocd/application.yaml` `spec.source.repoURL` to your repo.
2. Install ArgoCD, then: `kubectl apply -f argocd/application.yaml`.
3. ArgoCD will sync the `kubernetes/` directory and scale pods (HPA) when load spikes.

## Talking Points

1. **Memory (C++)**: `std::string_view` for parsing avoids heap fragmentation; protects P99 latency at scale.
2. **Concurrency (Go)**: Goroutines for parallel Python + origin fetches; non-blocking.
3. **Observability**: Lua (rejected CIDR), Go (throughput, P99), C++ (transform µs), Python (rule hits) → Grafana.

## License

MIT
