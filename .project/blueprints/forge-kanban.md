---
Blueprint: forge-kanban
Version: 1.0
Status: DRAFT
Created: 2026-03-02
---

# FORGE Kanban Feature Blueprint

## Hierarchy

```
Project
└── Kanban Board
    ├── Column (e.g., "Backlog", "In Progress", "Done")
    │   └── Task Card
    │       ├── Title, Description
    │       ├── Priority (color-coded)
    │       ├── Assignee (avatar)
    │       ├── Due Date
    │       ├── Dependencies (blocking/blocked indicators)
    │       └── Tags/Labels
    └── Column
        └── Task Card
```

## Columns

Default columns for new project:
1. **Backlog** — Unprioritized work
2. **Todo** — Ready to start
3. **In Progress** — Active work
4. **Review** — Pending review
5. **Done** — Completed

Each column has:
- `name` — Display name (editable)
- `position` — Order left-to-right
- `wip_limit` — Optional max tasks (visual warning when exceeded)

## Task Card Data

```typescript
interface Task {
  id: string;
  projectId: string;
  columnId: string | null; // null = backlog without column
  title: string;
  description: string; // Markdown support
  priority: 0 | 1 | 2 | 3; // low, medium, high, critical
  status: 'backlog' | 'todo' | 'in_progress' | 'review' | 'done';
  assigneeId: string | null;
  assignee?: User; // populated
  dueDate: string | null; // ISO 8601
  position: number; // Sort order in column
  dependencies: Dependency[];
  blockedBy: TaskSummary[]; // tasks blocking this one
  blocking: TaskSummary[]; // tasks this one blocks
  createdAt: string;
  updatedAt: string;
  completedAt: string | null;
}

interface Dependency {
  id: string;
  taskId: string;
  dependsOnTaskId: string;
  type: 'blocks' | 'relates_to';
}
```

## Priority Levels

| Level | Color | Use Case |
|-------|-------|----------|
| 0 - Low | Gray | Nice-to-have, no deadline |
| 1 - Medium | Blue | Normal work |
| 2 - High | Orange | Important, time-sensitive |
| 3 - Critical | #ff0040 | Blocker, urgent fix needed |

## Status Flow

```
Backlog → Todo → In Progress → Review → Done
   ↑_________|     |_____________|
   (can move back)
```

Status changes automatically when:
- Task moved to "Done" column → status = done, completedAt = now
- Task moved out of "Done" → status = new column mapping, completedAt = null

## Dependencies

### Types
- **blocks** — Task A must complete before Task B can start
- **relates_to** — Soft link, informational only

### Visual Indicators
- Blocked task: Red border + "blocked" badge
- Blocking task: Yellow "blocking N tasks" badge
- Cycle detection: Prevent creating circular dependencies

### Dependency Graph API
```
GET /api/tasks/:id/dependencies
Response: {
  task: Task,
  upstream: TaskSummary[], // tasks this depends on
  downstream: TaskSummary[], // tasks depending on this
  graph: { nodes: Node[], edges: Edge[] } // for D3/Cytoscape render
}
```

## Drag & Drop Interaction

### User Flow
1. User drags card from Column A
2. Visual feedback: card lifts, drop zones highlight
3. User drops on Column B (or within column to reorder)
4. Optimistic UI update (immediate)
5. API call: `POST /api/tasks/:id/move`
6. On error: revert UI, show toast

### API: Move Task
```
POST /api/tasks/:id/move
Body: {
  columnId: string,      // Target column
  position: number,      // New position (0-indexed)
  retainOrder: boolean   // If true, shift others; if false, swap
}
Response: 200 + updated task with new position
```

### Position Algorithm
Use fractional indexing for O(1) moves:
- New position = (prev.position + next.position) / 2
- Rebalance when gaps get too small (triggered automatically)
- SQLite handles the transaction

## Kanban Board API Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/projects/:id/columns` | GET | List columns with tasks |
| `/api/projects/:id/columns` | POST | Create new column |
| `/api/columns/:id` | PUT | Rename, change WIP limit |
| `/api/columns/:id` | DELETE | Remove column (tasks → Backlog) |
| `/api/columns/:id/reorder` | POST | Move column left/right |
| `/api/tasks` | POST | Create task in column |
| `/api/tasks/:id/move` | POST | Move task between columns |
| `/api/tasks/:id/dependencies` | POST | Add dependency |
| `/api/tasks/:id/dependencies/:depId` | DELETE | Remove dependency |

## Real-Time Updates (WebSocket)

Channel: `/ws/projects/:id`

Events:
- `task:moved` — Someone moved a task
- `task:created` — New task added
- `task:updated` — Title/description changed
- `column:reordered` — Columns rearranged

Clients update local state on events to keep boards in sync.

## Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `N` | New task (in focused column) |
| `E` | Edit selected task |
| `M` | Move selected task |
| `1-5` | Set priority |
| `D` | Show dependency graph |
| `?` | Show shortcut help |
