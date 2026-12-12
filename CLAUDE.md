# infercost — AI FinOps engine (product name: KubeCostAI)

GPU/LLM cost attribution for Kubernetes: a Go agent collects per-pod GPU telemetry, ships it to a
Go gRPC/HTTP backend backed by ClickHouse, surfaced on a Next.js dashboard. Public repo on the
**mohsenhe** GitHub. Parent rules apply first: `~/repos/CLAUDE.md` (account handling,
Discord-driven session style). The only repo under `~/repos` with CI configured.

## Naming gotcha (don't "fix" the mismatch)
The repo/GitHub name is still **`infercost`**, but the product and code were rebranded to
**KubeCostAI** in a DMCA response (commit `7ac1842`, "rebrand InferCost to KubeCostAI"). Since
that commit: Go module paths are `github.com/kubecostai/agent` and `github.com/kubecostai/backend`,
env vars are `KUBECOSTAI_*`, binaries are `kubecostai-agent`/`kubecostai-server`, and the Helm
chart is `deploy/helm/kubecostai`. Only the git remote/dir name and the pre-rebrand
`docs/plans/2026-02-16-*.md` docs still say "InferCost" — that's historical, not a bug.

## Layout
- `agent/` — Go module `github.com/kubecostai/agent` (go 1.24.0). `cmd/agent/main.go` entrypoint;
  `internal/{collector,watcher,shipper,config}` — collects GPU telemetry and ships it to the
  backend over gRPC.
- `backend/` — Go module `github.com/kubecostai/backend` (go 1.24.1). `cmd/server/main.go`
  entrypoint; `internal/{gateway,store,config}` — gRPC (`:50051`) + HTTP (`:8080`) server;
  `internal/store/schema.sql` is the ClickHouse schema (mounted into
  `docker-entrypoint-initdb.d` by `docker-compose.yml`).
- `dashboard/` — Next.js 16 / React 19 app (separate npm project, NOT part of `go.work`). Clerk
  auth (`next-auth`), shadcn/radix-ui components, recharts, TanStack table. See
  `dashboard/package.json` for scripts.
- `proto/telemetry/v1/telemetry.proto` — gRPC schema shared by agent/backend; regenerate with
  `scripts/generate-proto.sh` or `make proto` (needs `protoc` + Go plugins installed — not present
  by default on this box, `which protoc` currently fails).
- `deploy/helm/kubecostai/` — Helm chart (`Chart.yaml`, `values.yaml`).
- `docs/plans/` — design/plan docs, dated 2026-02-16, pre-dates the KubeCostAI rebrand.
- `go.work` (go 1.25.6) — workspace covering only `./agent` and `./backend`; `dashboard/` is a
  separate npm project, don't add it here or try `go build` from inside it.

## Build / test
- `make build-agent` / `make build-backend` → `bin/kubecostai-agent` / `bin/kubecostai-server`.
  `make all` builds both. `make test` runs `go test ./...` in both `agent/` and `backend/`.
  `make proto` regenerates protobuf code from `proto/telemetry/v1/*.proto`.
- Dashboard: `cd dashboard && npm run dev|build|start|lint` (no `make` target for it).
- `docker-compose up` — local dev stack: ClickHouse + backend + agent, agent runs with
  `KUBECOSTAI_MOCK_COLLECTOR=true` / `KUBECOSTAI_MOCK_GPU_COUNT=4` (no real GPUs needed locally),
  `KUBECOSTAI_API_KEY=dev-key` shared between agent and backend.
- Dockerfiles (`agent/Dockerfile`, `backend/Dockerfile`) build on `golang:1.23-alpine` with
  `CGO_ENABLED=0`, note this pins an older Go than the module's own `go.mod` (1.24.x) — matches
  what's currently checked in, don't "helpfully" bump without checking CI.

## CI (`.github/workflows/ci.yml`)
Runs on push/PR to `main` or `master`. Three independent jobs:
- `agent` — `go test -v -race ./...` then `go build ./cmd/agent` (Go 1.23, `actions/setup-go@v5`).
- `backend` — same pattern for `./cmd/server`.
- `dashboard` — `npm ci && npm run build` (Node 20), with
  `NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY`/`CLERK_SECRET_KEY` set to placeholder values just so the
  Next.js build succeeds without real Clerk credentials.
