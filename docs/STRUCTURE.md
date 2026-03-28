# Project Structure

```
dev-env-platform/
│
├── cli/                                    # devctl binary — the developer-facing tool
│   ├── main.go                             # Entry point → cmd.Execute()
│   ├── cmd/
│   │   ├── root.go                         # Root command, global flags, Viper config
│   │   │                                   #   --backend-url  (env: DEVCTL_BACKEND_URL)
│   │   │                                   #   --token        (env: DEVCTL_TOKEN)
│   │   │                                   #   --output       table | json
│   │   ├── up.go                           # devctl up --template=<name> [--timeout=30m]
│   │   │                                   #   Validates template → POST /environments
│   │   │                                   #   Polls /status every 3s until Ready
│   │   ├── down.go                         # devctl down [--name=<env>]
│   │   │                                   #   DELETE /environments/{name}
│   │   ├── status.go                       # devctl status [--name=<env>] [--watch]
│   │   │                                   #   --watch refreshes every 5s
│   │   ├── list_templates.go               # devctl list-templates [--output=json]
│   │   ├── version.go                      # devctl version  (set via ldflags at build)
│   │   ├── up_test.go                      # Unit tests: validateTemplate, getEnvStatus
│   │   └── down_test.go                    # Unit tests: runDown against mock HTTP server
│   ├── Dockerfile                          # Multi-stage Alpine build → ~12MB image
│   ├── Makefile                            # build, test, lint, install targets
│   └── go.mod                             # cobra, viper, spinner, fatih/color
│
├── backend/                                # devctl-backend — REST API + K8s orchestrator
│   ├── main.go                             # Init K8s client → NewRouter → ListenAndServe
│   ├── internal/
│   │   │
│   │   ├── api/
│   │   │   ├── server.go                   # Chi router wiring + middleware stack
│   │   │   │                               #   middleware: Recoverer → Logger → Auth
│   │   │   │                               #   routes: /healthz, /api/v1/...
│   │   │   │
│   │   │   ├── handlers/
│   │   │   │   ├── environments.go         # K8sBackend interface + 3 handlers:
│   │   │   │   │                           #   POST   /api/v1/environments       → 202
│   │   │   │   │                           #   DELETE /api/v1/environments/{name} → 204
│   │   │   │   │                           #   GET    /api/v1/environments/{name}/status → 200
│   │   │   │   │                           #   Apply order: pvc→quota→cm→svc→deploy→ingress
│   │   │   │   ├── templates.go            # GET /api/v1/templates → 200
│   │   │   │   ├── environments_test.go    # 10 handler tests (no cluster required)
│   │   │   │   ├── templates_test.go       # 2 handler tests
│   │   │   │   └── mock_k8s_test.go        # mockK8s — implements K8sBackend interface
│   │   │   │
│   │   │   └── middleware/
│   │   │       ├── auth.go                 # Bearer token check (optional, dev-friendly)
│   │   │       └── logging.go              # Request logging: method, path, status, duration
│   │   │
│   │   ├── k8s/
│   │   │   ├── client.go                   # NewClient: in-cluster config → kubeconfig fallback
│   │   │   ├── namespace.go                # CreateNamespace  (labels + TTL annotation)
│   │   │   │                               # DeleteNamespace  (idempotent — ignores NotFound)
│   │   │   │                               # ListManagedNamespaces (label: devctl.io/managed=true)
│   │   │   ├── manifests.go                # ApplyDeployment, ApplyService, ApplyConfigMap
│   │   │   │                               # ApplyResourceQuota, ApplyIngress, ApplyPVC
│   │   │   │                               # All are create-or-update (PVC: create-or-skip)
│   │   │   ├── status.go                   # GetEnvironmentStatus:
│   │   │   │                               #   list pods → aggregate phases
│   │   │   │                               #   detects CrashLoopBackOff
│   │   │   │                               #   returns Provisioning | Ready | Error
│   │   │   └── ingress.go                  # GetIngressURL: first host from Ingress rules
│   │   │
│   │   ├── templates/
│   │   │   ├── loader.go                   # Embedded FS (compile-time), ListTemplates,
│   │   │   │                               # LoadTemplate, TemplateExists, WalkTemplate
│   │   │   ├── renderer.go                 # BuildVars → TemplateVars struct
│   │   │   │                               # RenderFile, RenderTemplate (text/template)
│   │   │   │                               # Available vars: .Username .Namespace .EnvName
│   │   │   │                               #                 .Template .TTL .IngressHost
│   │   │   │
│   │   │   └── templates/                  # Embedded at compile time (//go:embed all:templates)
│   │   │       │
│   │   │       ├── mern/                   # MongoDB + Express + React
│   │   │       │   ├── template.yaml       # Metadata: name, version, services list
│   │   │       │   ├── namespace.yaml.tmpl
│   │   │       │   ├── resourcequota.yaml.tmpl
│   │   │       │   ├── ingress.yaml.tmpl   # → express:3000
│   │   │       │   ├── mongodb/
│   │   │       │   │   ├── deployment.yaml.tmpl  # health: tcpSocket:27017, PVC mount
│   │   │       │   │   ├── pvc.yaml.tmpl         # 1Gi ReadWriteOnce → /data/db
│   │   │       │   │   └── service.yaml.tmpl     # ClusterIP :27017
│   │   │       │   ├── express/
│   │   │       │   │   ├── deployment.yaml.tmpl  # health: httpGet /api/health:3000
│   │   │       │   │   ├── configmap.yaml.tmpl   # PORT=3000, MONGO_URI
│   │   │       │   │   └── service.yaml.tmpl     # ClusterIP :3000
│   │   │       │   └── react/
│   │   │       │       ├── deployment.yaml.tmpl  # health: httpGet /:80
│   │   │       │       ├── configmap.yaml.tmpl   # nginx config
│   │   │       │       └── service.yaml.tmpl     # ClusterIP :80
│   │   │       │
│   │   │       ├── react/                  # Standalone React SPA (nginx)
│   │   │       │   ├── template.yaml
│   │   │       │   ├── namespace.yaml.tmpl
│   │   │       │   ├── resourcequota.yaml.tmpl
│   │   │       │   ├── ingress.yaml.tmpl
│   │   │       │   └── react/
│   │   │       │       ├── deployment.yaml.tmpl  # health: httpGet /:80
│   │   │       │       └── service.yaml.tmpl
│   │   │       │
│   │   │       └── go-api/                 # Go REST API + PostgreSQL
│   │   │           ├── template.yaml
│   │   │           ├── namespace.yaml.tmpl
│   │   │           ├── resourcequota.yaml.tmpl
│   │   │           ├── ingress.yaml.tmpl   # → api:8080
│   │   │           ├── postgres/
│   │   │           │   ├── deployment.yaml.tmpl  # health: exec pg_isready, PVC mount
│   │   │           │   ├── pvc.yaml.tmpl         # 1Gi ReadWriteOnce → /var/lib/postgresql/data
│   │   │           │   ├── configmap.yaml.tmpl   # POSTGRES_DB/USER/PASSWORD
│   │   │           │   └── service.yaml.tmpl     # ClusterIP :5432
│   │   │           └── api/
│   │   │               ├── deployment.yaml.tmpl  # health: httpGet /health:8080
│   │   │               ├── configmap.yaml.tmpl   # DATABASE_URL
│   │   │               └── service.yaml.tmpl     # ClusterIP :8080
│   │   │
│   │   └── models/
│   │       ├── environment.go              # EnvironmentStatus enum (Provisioning/Ready/Error/Terminating)
│   │       │                               # CreateEnvRequest, CreateEnvResponse
│   │       │                               # EnvironmentStatusResponse, ServiceStatus
│   │       └── template.go                 # Template, Service structs (YAML tags)
│   │
│   ├── Dockerfile                          # Multi-stage Alpine build → ~15MB image
│   ├── Makefile                            # build, test, lint, docker-build
│   └── go.mod                             # chi, client-go, yaml, k8s api/apimachinery
│
├── k8s-manifests/                          # Static manifests applied once during bootstrap
│   ├── backend/
│   │   ├── deployment.yaml                 # devctl-backend: 1 replica, liveness/readiness
│   │   ├── service.yaml                    # ClusterIP :8080 in devctl-system namespace
│   │   ├── serviceaccount.yaml             # devctl-backend service account
│   │   ├── clusterrole.yaml                # RBAC: full access to namespaces, pods,
│   │   │                                   #   services, deployments, ingresses, pvcs
│   │   └── clusterrolebinding.yaml         # Binds SA → ClusterRole
│   └── system/
│       └── cronjob-cleanup.yaml            # Schedule: */5 * * * *
│                                           # Queries devctl.io/managed=true namespaces
│                                           # Parses devctl.io/expires annotation (RFC3339)
│                                           # Deletes expired namespaces via kubectl
│
├── terraform/                              # Cluster provisioning — run once
│   ├── main.tf                             # kind provider + helm provider
│   │                                       # Calls kind-cluster module
│   │                                       # Deploys ingress-nginx Helm chart (v4.9.1)
│   ├── variables.tf                        # cluster_name, node_count, install_ingress
│   ├── outputs.tf                          # kubeconfig_path, cluster_name, cluster_endpoint
│   └── modules/
│       └── kind-cluster/
│           ├── main.tf                     # kind_cluster resource
│           │                               #   portMappings: 80→80, 443→443
│           │                               #   kubeadmConfigPatches: ingress-ready=true label
│           ├── variables.tf
│           └── outputs.tf
│
├── scripts/                                # Bash helpers — all use set -euo pipefail
│   ├── setup.sh                            # Full bootstrap (5 steps):
│   │                                       #   1. Check prereqs (terraform/kubectl/docker)
│   │                                       #   2. terraform apply → Kind cluster
│   │                                       #   3. Wait for ingress-nginx pod ready
│   │                                       #   4. Deploy backend + RBAC + CronJob
│   │                                       #   5. Print next steps
│   ├── teardown.sh                         # Full cleanup (3 steps):
│   │                                       #   1. Delete all dev-* namespaces
│   │                                       #   2. Delete devctl-system namespace
│   │                                       #   3. terraform destroy
│   ├── install-devctl.sh                   # go build → /usr/local/bin/devctl
│   ├── dev.sh                              # go mod tidy && go run . (hot-reload backend)
│   └── integration-test.sh                 # 9-step E2E against a live cluster:
│                                           #   health → list-templates → create → verify NS
│                                           #   → check quota → wait Ready → status → down
│                                           #   → verify NS deleted
│
├── docs/
│   ├── architecture.png                    # Architecture diagram (1024×1024)
│   ├── demo.html                           # Animated terminal demo — open in browser
│   ├── STRUCTURE.md                        # This file
│   └── DEPLOYMENT.md                       # Step-by-step deployment guide
│
├── .github/
│   └── workflows/
│       ├── ci.yml                          # Triggers: push to main/develop, PRs to main
│       │                                   #   jobs: lint-test-cli, lint-test-backend,
│       │                                   #         validate-manifests, build-cli,
│       │                                   #         build-backend-image
│       └── release.yml                     # Triggers: git tag v*
│                                           #   jobs: release-cli (GoReleaser multiplatform)
│                                           #         release-backend (Docker → GHCR)
│
├── .goreleaser.yaml                        # Builds: linux/darwin/windows amd64+arm64
│                                           # Archives, checksums, GitHub Release
├── docker-compose.yml                      # Backend service (mounts ~/.kube/config)
│                                           # CLI service (profile: cli, one-shot)
└── README.md
```

---

## Key Design Decisions

### Why embedded templates?

Templates live inside `backend/internal/templates/templates/` and are compiled into the binary with `//go:embed`. This means:
- The backend binary is fully self-contained — no filesystem dependency at runtime
- Templates are versioned alongside code — no drift between binary and template files
- Works identically inside a Docker container and on a developer laptop

### Why the K8sBackend interface?

`handlers/environments.go` defines a `K8sBackend` interface instead of depending directly on `*k8s.Client`. This allows:
- Unit testing all handlers with `mockK8s` — no real cluster needed
- Swapping the implementation (e.g. for a fake/in-memory backend)
- Clear boundary between HTTP logic and Kubernetes logic

### Manifest apply order

Resources are applied in dependency order to avoid race conditions:

```
pvc → resourcequota → configmap → service → deployment → ingress
```

PVCs must exist before Deployments that mount them. ConfigMaps must exist before Deployments that reference them via `envFrom`.

### TTL mechanism

No database is required. The TTL is stored as an RFC3339 timestamp in a namespace annotation:

```yaml
annotations:
  devctl.io/expires: "2024-01-15T11:00:00Z"
```

The CronJob reads this annotation every 5 minutes and deletes expired namespaces. The backend never needs to track state.

---

## Adding a New Template

1. Create a directory under `backend/internal/templates/templates/<name>/`
2. Add `template.yaml` with name, version, and services list
3. Add `namespace.yaml.tmpl`, `resourcequota.yaml.tmpl`, `ingress.yaml.tmpl`
4. Add per-service subdirectories with `deployment.yaml.tmpl`, `service.yaml.tmpl`, optionally `configmap.yaml.tmpl` and `pvc.yaml.tmpl`
5. Use `{{.Username}}`, `{{.Namespace}}`, `{{.EnvName}}`, `{{.IngressHost}}`, `{{.TTL}}` as template vars
6. Rebuild the backend — templates are embedded at compile time
