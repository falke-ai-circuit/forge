---
Blueprint: forge-overview
Version: 1.0
Status: DRAFT
Created: 2026-03-02
---

# FORGE — Project Management Platform

## Overview

FORGE is a self-hosted project management application designed for technical teams who want kanban workflows, dependency tracking, and AI-assisted task monitoring without the bloat of enterprise tools.

**Core Philosophy:**
- Single binary deployment (Go + embedded React)
- Dark-first UI (light mode secondary)
- SQLite for zero-config setup
- API-first design (chatbot consumes same API)
- No SaaS lock-in, full data ownership

## Tech Stack Rationale

| Layer | Choice | Why |
|-------|--------|-----|
| Backend | Go 1.24 | Single binary, fast, embeddable |
| Database | SQLite (modernc) | Zero config, pure Go, single file |
| Frontend | React + Vite | Modern, fast HMR, small bundles |
| UI Library | Tailwind + Headless UI | Utility-first, accessible |
| Charts | Recharts | React-native, customizable |
| Drag-Drop | @hello-pangea/dnd | Maintained fork of react-beautiful-dnd |
| Auth | OAuth2 (Google/GitHub) + API Keys | Flexible, no password management |
| AI | OpenAI-compatible API | Provider-agnostic |

## Feature Priority

### P0 — MVP Core
1. **Kanban Board** — Column-based task management with drag-drop
2. **REST API** — Complete CRUD for all resources

### P1 — Foundation
3. **Graphs/Trends** — Velocity, burndown, completion metrics
4. **Monitoring Dashboard** — At-a-glance project health
5. **Todo List** — Personal task tracking outside kanban

### P2 — Enhancement
6. **Templates** — Reusable task and project templates
7. **Chatbot Integration** — Auth-gated AI for task queries (see forge-chatbot.md for scope limits)
8. **Telegram Bot** — Notifications and quick actions

## Anti-Features

These are intentionally excluded to maintain focus:
- ❌ Time tracking (use external tools)
- ❌ Invoicing/billing
- ❌ Video conferencing
- ❌ Email integration (beyond notifications)
- ❌ Complex permission systems (simple owner/member)

## Success Metrics

- Single binary < 50MB
- Cold start < 1 second
- First paint < 2 seconds
- API response < 100ms (p95)
