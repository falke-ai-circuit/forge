# FORGE — AKIS Framework v8.0
> Project Management Platform — Go backend, SQLite, chi router

## Project Overview
FORGE is a lightweight project/task management backend. REST API in Go, SQLite storage, chi router, embedded static frontend.

## Stack
- Backend: Go 1.22, chi v5, modernc/sqlite
- Frontend: Static HTML/JS embedded via go:embed
- Database: SQLite (local file)
- Port: :3001

## Project Structure
```
forge/
├── main.go                    # entry point, router setup
├── go.mod / go.sum
├── internal/
│   ├── api/                   # HTTP handlers
│   ├── config/                # env/config loading
│   ├── db/                    # SQLite connection + migrations
│   ├── models/                # data structs
│   └── services/              # business logic
├── static/                    # embedded frontend
└── CLAUDE.md (this file)
```

## Aesthetic (MANDATORY)
#ff0040 (red) on #0a0a0a (black). Sharp edges, no border-radius. Monospace font.
CSS variables: --bg:#0a0a0a --surface:#111111 --accent:#ff0040 --text:#e0e0e0 --border:rgba(255,0,64,0.3)

## AKIS Gates

### G0 — Framework Load
- Read this CLAUDE.md fully
- Check existing code before writing new
- go build ./... must pass before any new feature

### G1 — Context
- API-first: handlers return JSON, errors are structured
- SQLite only — no external DB dependency
- Embedded static: frontend lives in /static/, served via go:embed
- Config via env vars with defaults

### G2 — Design Before Code
- New endpoint: define route + handler signature before implementing
- New model: define struct + DB schema before writing handlers
- DB changes: write migration SQL before modifying structs

### G3 — Implementation Standards
- All handlers: func (h *Handler) Name(w http.ResponseWriter, r *http.Request)
- JSON response helper: write/reuse respondJSON(w, status, data)
- Errors: structured {"error": "message"} always
- No global state — pass dependencies via struct fields
- Context propagation: use r.Context() for cancellation

### G4 — Self-Review
- go vet ./... passes
- go build ./... passes
- No unused imports
- No hardcoded strings (use config or constants)

### G5 — Testing
- Table-driven tests for service layer
- httptest for handlers
- go test ./... must pass

### G6 — Documentation
- Handler comments: what endpoint, what it does
- Model comments: field purpose if non-obvious

### G7 — Delivery
- git add . && git commit -m "feat: ..."
- Verify: go build ./... && ./forge starts on :3001
- Report: what was built, what tested, whats next

## Key Rules
- go build clean at all times — broken build = stop, fix first
- SQLite transactions for multi-step writes
- Return 400 for bad input, 404 for not found, 500 for internal — never panic
