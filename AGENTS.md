# AGENTS.md

## Cursor Cloud specific instructions

### Overview

Markdown to PDF Converter — a stateless web app with a Go backend (Gin + chromedp) and React frontend (Vite + Bun). No database required.

### Services

| Service | Port | Start Command |
|---------|------|---------------|
| Backend (Go API) | 8080 | `cd backend && go run ./cmd/api/main.go` |
| Frontend (Vite dev) | 5173 | `cd frontend && bun run dev` |

The frontend proxies `/api` to `http://localhost:8080` via Vite config.

### Prerequisites

- **Go 1.24** — required by `go.mod`. The update script installs it.
- **Bun** — required for frontend. The update script installs it.
- **Chrome/Chromium** — must be in PATH for the backend's `chromedp` PDF generation. Pre-installed on Cloud VMs as `google-chrome`.
- **golangci-lint v1.x** — the `.golangci.yml` uses v1 config format (no `version` field). Do NOT install v2.

### Backend setup

The backend requires a `.env` file in `backend/`. Copy from `backend/.env.example` if missing:
```
cp backend/.env.example backend/.env
```

### Commands (see README for full list)

- **Frontend lint**: `bun run lint` (Biome)
- **Frontend test**: `bun run test:run` (Vitest)
- **Frontend build**: `vite build` works; `bun run build` (`tsc -b && vite build`) has a pre-existing TS type error because Vitest 4's `test` config property doesn't extend Vite's `UserConfigExport` in `tsc -b` project-reference mode
- **Backend lint**: `golangci-lint run ./...` (from `backend/`)
- **Backend test**: `go test ./...` (from `backend/`)

### Docker Compose

`docker compose up --build` runs the full stack (backend on :8080, frontend/nginx on :80). The nginx config proxies `/api/` to the backend container.

### Gotchas

- `golangci-lint` must be v1.x (e.g. v1.64.8). The `.golangci.yml` config lacks the `version` field required by v2.
- `bun run build` fails on `tsc -b` due to a pre-existing type issue with Vitest 4 config in `vite.config.ts`. Use `npx vite build` directly if you only need the build output.
- The backend uses headless Chrome via `chromedp`. If Chrome is missing, PDF generation will fail silently or error out.
- Backend Dockerfile had `libxext1` (non-existent on Bullseye) — fixed to `libxext6`.
- Frontend Dockerfile referenced `bun.lockb*` but the lockfile is `bun.lock` (text v2 format) — fixed to `bun.lock* bun.lockb*`.
- Frontend Dockerfile ran `bun run build` which calls `tsc -b && vite build` — fails on tsc. Fixed to `bunx vite build`.
