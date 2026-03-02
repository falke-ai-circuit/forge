---
Blueprint: forge-architecture
Version: 1.0
Status: DRAFT
Created: 2026-03-02
---

# FORGE Architecture

## Stack

- **Go 1.24+** — Backend, single binary target
- **SQLite** — modernc.org/sqlite (pure Go, no CGO)
- **React 18 + Vite** — Frontend, TypeScript
- **go:embed** — Static file embedding
- **Chi router** — lightweight HTTP routing

## Directory Structure

```
/root/dev/forge/
├── main.go                    # Entry: embed frontend, init DB, start server
├── go.mod                     # module forge
├── go.sum                     # dependencies
├── internal/
│   ├── db/
│   │   ├── sqlite.go          # Connection + migrations
│   │   └── schema.sql         # Table definitions
│   ├── api/
│   │   ├── routes.go          # Route registration
│   │   ├── middleware.go      # Auth, logging, CORS
│   │   ├── projects.go        # Project handlers
│   │   ├── tasks.go           # Task CRUD + kanban ops
│   │   ├── dependencies.go    # Task dependency graph
│   │   ├── todos.go           # Personal todos
│   │   ├── templates.go       # Task/project templates
│   │   ├── analytics.go       # Charts data endpoints
│   │   ├── auth.go            # OAuth + API key auth
│   │   └── websocket.go       # Real-time updates
│   ├── models/
│   │   ├── project.go
│   │   ├── task.go
│   │   ├── dependency.go
│   │   ├── todo.go
│   │   ├── template.go
│   │   └── user.go
│   ├── services/
│   │   ├── kanban.go          # Kanban business logic
│   │   ├── analytics.go       # Metrics calculations
│   │   ├── telegram.go        # Telegram bot polling
│   │   └── chatbot.go         # AI chatbot handler
│   └── config/
│       └── config.go          # Env/config management
├── frontend/                  # React source
│   ├── src/
│   │   ├── App.tsx
│   │   ├── main.tsx
│   │   ├── theme/
│   │   │   ├── ThemeProvider.tsx
│   │   │   ├── dark.ts        # Dark theme tokens
│   │   │   └── light.ts       # Light theme tokens
│   │   ├── components/
│   │   │   ├── KanbanBoard.tsx
│   │   │   ├── KanbanColumn.tsx
│   │   │   ├── TaskCard.tsx
│   │   │   ├── DependencyGraph.tsx
│   │   │   ├── TrendCharts.tsx
│   │   │   ├── ChatbotPanel.tsx
│   │   │   ├── TemplateManager.tsx
│   │   │   ├── TodoList.tsx
│   │   │   ├── Header.tsx
│   │   │   └── ThemeToggle.tsx
│   │   ├── pages/
│   │   │   ├── Dashboard.tsx
│   │   │   ├── Projects.tsx
│   │   │   ├── ProjectDetail.tsx
│   │   │   ├── Tasks.tsx
│   │   │   └── Settings.tsx
│   │   ├── hooks/
│   │   ├── services/
│   │   │   └── api.ts         # API client
│   │   └── types/
│   │       └── index.ts       # Shared TypeScript types
│   ├── package.json
│   ├── vite.config.ts
│   └── tsconfig.json
├── static/                    # Built frontend (go:embed target)
│   ├── index.html
│   ├── assets/
│   └── ...
└── .project/
    └── blueprints/
```

## Database Schema

```sql
-- Users (from OAuth or API key creation)
CREATE TABLE users (
    id TEXT PRIMARY KEY,
    email TEXT UNIQUE NOT NULL,
    name TEXT,
    provider TEXT, -- google, github, api_key
    provider_id TEXT,
    api_key_hash TEXT, -- for API key auth
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- API Keys for chatbot/service access
CREATE TABLE api_keys (
    id TEXT PRIMARY KEY,
    user_id TEXT REFERENCES users(id) ON DELETE CASCADE,
    name TEXT,
    key_hash TEXT UNIQUE NOT NULL,
    scopes TEXT, -- JSON array: ["read", "write", "chatbot"]
    last_used_at DATETIME,
    expires_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Projects
CREATE TABLE projects (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    owner_id TEXT REFERENCES users(id),
    status TEXT DEFAULT 'active', -- active, archived, deleted
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Project members
CREATE TABLE project_members (
    project_id TEXT REFERENCES projects(id) ON DELETE CASCADE,
    user_id TEXT REFERENCES users(id) ON DELETE CASCADE,
    role TEXT DEFAULT 'member', -- owner, member
    joined_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (project_id, user_id)
);

-- Kanban columns
CREATE TABLE kanban_columns (
    id TEXT PRIMARY KEY,
    project_id TEXT REFERENCES projects(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    position INTEGER NOT NULL,
    wip_limit INTEGER, -- optional WIP limit
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Tasks
CREATE TABLE tasks (
    id TEXT PRIMARY KEY,
    project_id TEXT REFERENCES projects(id) ON DELETE CASCADE,
    column_id TEXT REFERENCES kanban_columns(id) ON DELETE SET NULL,
    title TEXT NOT NULL,
    description TEXT,
    priority INTEGER DEFAULT 0, -- 0=low, 1=medium, 2=high, 3=critical
    status TEXT DEFAULT 'backlog', -- backlog, todo, in_progress, review, done
    assignee_id TEXT REFERENCES users(id),
    due_date DATETIME,
    position INTEGER NOT NULL, -- order in column
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    completed_at DATETIME
);

-- Task dependencies (blocking relationships)
CREATE TABLE task_dependencies (
    id TEXT PRIMARY KEY,
    task_id TEXT REFERENCES tasks(id) ON DELETE CASCADE,
    depends_on_task_id TEXT REFERENCES tasks(id) ON DELETE CASCADE,
    type TEXT DEFAULT 'blocks', -- blocks, relates_to
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(task_id, depends_on_task_id)
);

-- Todos (personal, not project-scoped)
CREATE TABLE todos (
    id TEXT PRIMARY KEY,
    user_id TEXT REFERENCES users(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    completed BOOLEAN DEFAULT FALSE,
    due_date DATETIME,
    position INTEGER,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    completed_at DATETIME
);

-- Templates
CREATE TABLE templates (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    type TEXT NOT NULL, -- task, project
    created_by TEXT REFERENCES users(id),
    content JSON NOT NULL, -- serialized template data
    is_public BOOLEAN DEFAULT FALSE,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Activity log (for analytics)
CREATE TABLE activity_log (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id TEXT REFERENCES users(id),
    entity_type TEXT, -- task, project, etc.
    entity_id TEXT,
    action TEXT, -- created, updated, moved, completed
    metadata JSON,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

## API Route Table

### Auth
| Method | Path | Description |
|--------|------|-------------|
| POST | /api/auth/oauth/:provider/start | Start OAuth flow |
| GET | /api/auth/oauth/:provider/callback | OAuth callback |
| POST | /api/auth/apikey | Create API key (auth'd users only) |
| DELETE | /api/auth/apikey/:id | Revoke API key |
| GET | /api/auth/me | Current user info |

### Projects
| Method | Path | Description |
|--------|------|-------------|
| GET | /api/projects | List user's projects |
| POST | /api/projects | Create project |
| GET | /api/projects/:id | Get project details |
| PUT | /api/projects/:id | Update project |
| DELETE | /api/projects/:id | Archive/delete project |

### Kanban / Tasks
| Method | Path | Description |
|--------|------|-------------|
| GET | /api/projects/:id/columns | Get kanban columns |
| POST | /api/projects/:id/columns | Add column |
| PUT | /api/columns/:id | Update column |
| DELETE | /api/columns/:id | Delete column |
| GET | /api/projects/:id/tasks | List project tasks |
| POST | /api/projects/:id/tasks | Create task |
| GET | /api/tasks/:id | Get task details |
| PUT | /api/tasks/:id | Update task |
| DELETE | /api/tasks/:id | Delete task |
| POST | /api/tasks/:id/move | Move task to column (with position) |
| POST | /api/tasks/:id/dependencies | Add dependency |
| DELETE | /api/tasks/:id/dependencies/:dep_id | Remove dependency |
| GET | /api/tasks/:id/dependencies | Get dependency graph |

### Todos
| Method | Path | Description |
|--------|------|-------------|
| GET | /api/todos | List user's todos |
| POST | /api/todos | Create todo |
| PUT | /api/todos/:id | Update todo |
| DELETE | /api/todos/:id | Delete todo |
| POST | /api/todos/:id/toggle | Toggle completion |

### Templates
| Method | Path | Description |
|--------|------|-------------|
| GET | /api/templates | List templates |
| POST | /api/templates | Create template |
| GET | /api/templates/:id | Get template |
| POST | /api/templates/:id/apply | Apply template to project |

### Analytics
| Method | Path | Description |
|--------|------|-------------|
| GET | /api/projects/:id/analytics/velocity | Velocity chart data |
| GET | /api/projects/:id/analytics/burndown | Burndown data |
| GET | /api/projects/:id/analytics/throughput | Task completion rate |
| GET | /api/dashboard | Dashboard summary (all projects) |

### Chatbot (Auth Required)
| Method | Path | Description |
|--------|------|-------------|
| POST | /api/chat/query | Natural language task query |
| POST | /api/chat/todo | Create todo via chat |
| GET | /api/chat/history | Chat history |

## Authentication

### OAuth2 Flow
1. Frontend redirects to `/api/auth/oauth/google/start`
2. Backend redirects to Google/GitHub OAuth
3. Callback creates/updates user, sets JWT cookie
4. Frontend reads cookie for auth state

### API Key Flow
1. User creates API key via Settings
2. Key displayed once (hashed stored)
3. Requests include `Authorization: Bearer forge_<key>`
4. Middleware validates hash, attaches user

### Scope System
- `read` — Read-only access
- `write` — Full CRUD
- `chatbot` — Access to chatbot endpoints
- `admin` — User management

## Gotchas

1. **go:embed requires `static/` at build time** — Build frontend before `go build`
2. **SQLite WAL mode** — Enable for better concurrency
3. **Chi middleware order** — Logger before Recovery, Auth last
4. **CORS** — Allow credentials for cookie auth
5. **API key prefix** — Use `forge_` prefix for easy detection
