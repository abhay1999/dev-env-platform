# DevTool — One-Click Dev Environment Platform

Spin up full development environments with a single command. No more "works on my machine."

```bash
devctl up --template=mern
# → Environment ready at http://abhay-mern.dev.local
```

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                   Developer Laptop                       │
│                                                         │
│  devctl CLI  ──HTTP──►  devctl Backend (Go API)         │
│                              │                          │
│                              │ client-go                │
│                              ▼                          │
│          ┌───────────── Kind Cluster ────────────────┐  │
│          │                                           │  │
│          │  namespace: dev-<username>                │  │
│          │  ┌──────────┐ ┌─────────┐ ┌──────────┐   │  │
│          │  │ mongodb  │ │ express │ │  react   │   │  │
│          │  └──────────┘ └────┬────┘ └─────┬────┘   │  │
│          │               Ingress (nginx)    │        │  │
│          │          <username>-mern.dev.local        │  │
│          └───────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────┘
```

## Prerequisites

- [Go 1.23+](https://golang.org/dl/)
- [Docker](https://docs.docker.com/get-docker/)
- [kubectl](https://kubernetes.io/docs/tasks/tools/)
- [Terraform 1.5+](https://developer.hashicorp.com/terraform/install)
- [kind](https://kind.sigs.k8s.io/docs/user/quick-start/#installation) (installed automatically by Terraform)

## Quick Start

### 1. Bootstrap the cluster

```bash
./scripts/setup.sh
```

This will:
- Provision a local Kind cluster via Terraform
- Install ingress-nginx
- Deploy the devctl backend

### 2. Install the CLI

```bash
./scripts/install-devctl.sh
devctl version   # devctl v0.1.0
```

### 3. Spin up an environment

```bash
# Start backend port-forward (in a separate terminal):
kubectl port-forward -n devctl-system svc/devctl-backend 8080:8080

# Create a MERN environment:
devctl up --template=mern

# Add to /etc/hosts:
# 127.0.0.1   <your-username>-mern.dev.local
```

### 4. Check status

```bash
devctl status
devctl status --watch   # live refresh every 5s
```

### 5. Tear down

```bash
devctl down
```

## Available Templates

| Template | Services | Description |
|---|---|---|
| `mern` | MongoDB, Express, React, Nginx | Full-stack JavaScript environment |
| `react` | React, Nginx | React SPA development |
| `go-api` | Go API, PostgreSQL | Go REST API with database |

```bash
devctl list-templates
```

## CLI Reference

```
devctl up --template=<name> [--timeout=30m] [--username=<user>]
devctl down [--name=<env>]
devctl status [--name=<env>] [--watch]
devctl list-templates [--output=json]
devctl version
```

### Global flags

| Flag | Env | Default | Description |
|---|---|---|---|
| `--backend-url` | `DEVCTL_BACKEND_URL` | `http://localhost:8080` | Backend API URL |
| `--token` | `DEVCTL_TOKEN` | _(none)_ | Auth token |
| `--output` | — | `table` | Output format: `table` or `json` |

## Project Structure

```
dev-env-platform/
├── cli/                   # Go CLI (devctl binary)
│   └── cmd/               # Cobra commands: up, down, status, list-templates
├── backend/               # Go REST API
│   └── internal/
│       ├── api/           # HTTP handlers, middleware, chi router
│       ├── k8s/           # Kubernetes client-go wrappers
│       ├── templates/     # Template loader, renderer, embedded YAML files
│       └── models/        # Shared structs
├── k8s-manifests/
│   ├── backend/           # RBAC, Deployment, Service for the backend
│   └── system/            # CronJob for auto-cleanup of expired namespaces
├── terraform/             # Kind cluster provisioning + ingress-nginx via Helm
├── scripts/               # Bootstrap, teardown, install, integration-test
└── .github/workflows/     # CI (lint+test) and Release (goreleaser + Docker push)
```

## Backend API

```
POST   /api/v1/environments              Create environment (returns 202)
DELETE /api/v1/environments/{name}       Destroy environment (returns 204)
GET    /api/v1/environments/{name}/status  Get phase + service statuses
GET    /api/v1/templates                 List available templates
GET    /healthz                          Health check
```

## Auto Teardown

Environments are tagged with a TTL (default: 30 minutes). A CronJob runs every 5 minutes and automatically deletes expired namespaces — no backend state needed.

```bash
# Create with custom TTL
devctl up --template=react --timeout=2h
```

## Development

```bash
# Run backend locally (requires kubeconfig pointing at Kind cluster)
./scripts/dev.sh

# Run tests
cd backend && make test
cd cli && make test

# Run integration tests (requires running cluster + backend)
DEVCTL_BACKEND_URL=http://localhost:8080 ./scripts/integration-test.sh
```

## Namespace Isolation

Each user gets an isolated Kubernetes namespace (`dev-<username>`) with:
- Resource quotas (CPU/memory limits)
- Separate ingress routing (`<username>-<template>.dev.local`)
- TTL-based auto cleanup
- Label-based management (`devctl.io/managed=true`)

## Demo Flow

```bash
devctl up --template=mern
# [1/4] Validating template 'mern'... ok
# [2/4] Creating namespace 'dev-abhay'...
# [3/4] Deploying services: mongodb, express, react...
# [4/4] Waiting for environment to be ready...
# Environment is ready!
#   URL:      http://abhay-mern.dev.local
#   Namespace: dev-abhay
#   TTL:      30m

devctl status
# Environment: dev-abhay
# Phase:       Ready
# URL:         http://abhay-mern.dev.local
# Services:
#   ✓ mongodb   Running
#   ✓ express   Running
#   ✓ react     Running

devctl down
# Tearing down environment 'dev-abhay'...
# Environment 'dev-abhay' has been destroyed.
```

## Roadmap

- [x] CLI (`up`, `down`, `status`, `list-templates`)
- [x] Kubernetes namespace isolation + resource quotas
- [x] Auto teardown via TTL + CronJob
- [x] Templates: MERN, React, Go+PostgreSQL
- [x] GitHub Actions CI + release pipeline
- [ ] Web UI dashboard
- [ ] Multi-cloud support (EKS, GKE)
- [ ] Secrets management (Vault integration)
- [ ] Logging & monitoring (Loki + Grafana)
