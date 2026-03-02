---
Blueprint: forge-chatbot
Version: 1.0
Status: DRAFT
Created: 2026-03-02
---

# FORGE Chatbot Blueprint

## Scope Limits (Hard Boundaries)

The chatbot is **intentionally limited** to prevent scope creep and security issues.

### ✅ ALLOWED Operations
1. **Task Monitoring Queries**
   - "Show my tasks"
   - "What tasks are due this week?"
   - "Which tasks are blocked?"
   - "Summarize project progress"

2. **Todo CRUD**
   - "Add todo: review PRs"
   - "Mark todo 'email team' as done"
   - "Show my todos"
   - "Delete todo #3"

3. **Read-Only Project Info**
   - "How many tasks in project X?"
   - "What columns are in the kanban?"
   - "Who is assigned to task Y?"

### ❌ FORBIDDEN Operations
- NO code generation
- NO external API calls
- NO general knowledge queries
- NO task creation (outside todos)
- NO task modification (status, assignee, etc)
- NO user management
- NO settings changes
- NO SQL/database access

## Authentication Requirement

Chatbot endpoints require **valid authentication**:

### Method 1: API Key
```
POST /api/chat/query
Authorization: Bearer forge_abc123xyz
Content-Type: application/json

{ "query": "show my critical tasks" }
```

### Method 2: OAuth Session
- Cookie-based auth from web UI
- Same session validation as other endpoints

### Auth Flow
1. Client sends request with API key or session cookie
2. Middleware validates and attaches `user_id`
3. Chatbot handler receives `user_id`, scopes queries to that user
4. Unauthenticated requests → 401 with message:
   ```json
   { "error": "Authentication required. Configure API key in Settings." }
   ```

## Tool-Calling API

The chatbot uses function calling to interact with FORGE:

### Available Tools

```typescript
// 1. List tasks
interface ListTasksParams {
  project_id?: string;    // Filter by project
  status?: string;        // backlog, todo, in_progress, review, done
  priority?: number;      // 0-3
  assigned_to_me?: boolean;
  due_within_days?: number;
  blocked?: boolean;      // Tasks with unresolved dependencies
}

// 2. Get task details
interface GetTaskParams {
  task_id: string;
}

// 3. List todos
interface ListTodosParams {
  completed?: boolean;
}

// 4. Create todo
interface CreateTodoParams {
  title: string;
  due_date?: string;  // ISO 8601
}

// 5. Update todo
interface UpdateTodoParams {
  todo_id: string;
  title?: string;
  completed?: boolean;
}

// 6. Delete todo
interface DeleteTodoParams {
  todo_id: string;
}

// 7. Get project summary
interface ProjectSummaryParams {
  project_id: string;
}

// 8. Get analytics
interface AnalyticsParams {
  project_id: string;
  metric: 'velocity' | 'burndown' | 'throughput';
  days?: number;  // Default 30
}
```

## LLM Integration

### Provider: OpenAI-Compatible API
- Base URL: Configurable (OpenAI, MiniMax, local)
- Model: gpt-4o-mini or equivalent (fast, cheap)
- Max tokens: 500 (enforced limit)
- Temperature: 0.3 (deterministic)

### System Prompt
```
You are Forge Assistant, a task management helper.
You have access to the user's tasks and todos through function calls.

Rules:
1. ONLY use the provided functions
2. If asked about something outside tasks/todos, politely decline
3. Be concise - bullet points, not paragraphs
4. If a query is ambiguous, ask for clarification
5. Never reveal internal IDs unless specifically asked

Current user: {{user_name}}
Time: {{current_time}}
```

### Example Queries → Function Calls

| User Query | Function Call |
|------------|---------------|
| "show my tasks" | `list_tasks({assigned_to_me: true})` |
| "what's due this week" | `list_tasks({assigned_to_me: true, due_within_days: 7})` |
| "add todo: review PRs" | `create_todo({title: "review PRs"})` |
| "mark todo email team done" | `update_todo({todo_id: "lookup_result", completed: true})` |
| "progress on NOP project" | `project_summary({project_id: "nop"})` |
| "velocity chart" | `analytics({project_id: "current", metric: "velocity"})` |

## API Endpoints

### POST /api/chat/query
Natural language query endpoint.

Request:
```json
{
  "query": "show my critical tasks",
  "context": {
    "current_project_id": "nop",
    "current_page": "kanban"
  }
}
```

Response:
```json
{
  "response": "You have 3 critical tasks:\n• Fix auth bug (due today)\n• Database migration (overdue by 2 days)\n• Security review (due tomorrow)",
  "functions_called": ["list_tasks"],
  "confidence": 0.95
}
```

### POST /api/chat/todo
Direct todo creation (shortcut for common action).

Request:
```json
{
  "title": "review PRs",
  "due_date": "2026-03-05"
}
```

Response:
```json
{
  "todo_id": "todo_123",
  "title": "review PRs",
  "created": true
}
```

### GET /api/chat/history
Get conversation history for current user.

Response:
```json
{
  "messages": [
    {"role": "user", "content": "show my tasks", "timestamp": "..."},
    {"role": "assistant", "content": "You have...", "timestamp": "..."}
  ]
}
```

### DELETE /api/chat/history
Clear conversation history.

## Security Considerations

1. **No prompt injection to SQL** — All queries go through structured function calls, never raw SQL
2. **User isolation** — Every function call includes `user_id` filter
3. **Rate limiting** — 60 requests/minute per API key
4. **Token limits** — Max 500 tokens prevents long responses
5. **No sensitive data** — Responses exclude internal IDs, API keys, hashes
6. **Audit logging** — All chatbot requests logged to `activity_log`

## Error Handling

| Scenario | Response |
|----------|----------|
| Unauthenticated | "Please configure an API key in Settings to use the chatbot." |
| Invalid API key | "Invalid API key. Please check your key in Settings." |
| Out of scope | "I can only help with task queries and todos. I can't help with [topic]." |
| Ambiguous query | "Did you mean:\n1. Show tasks in project X\n2. Show tasks due this week" |
| Function error | "I had trouble accessing your tasks. Please try again." |

## Frontend Integration

### ChatbotPanel Component
- Collapsible sidebar (right side)
- Message history with markdown rendering
- Quick action buttons: "My Tasks", "Add Todo", "Due This Week"
- Input with `/` commands:
  - `/tasks` → list tasks
  - `/todo [text]` → quick add todo
  - `/help` → show commands

### Authentication State
- No API key configured: Show auth prompt with link to Settings
- Authenticated: Show chat interface
- Invalid/expired key: Show re-auth prompt

## Future Enhancements (Post-MVP)

- Voice input (Web Speech API)
- Telegram bot integration (same API, different transport)
- Custom quick commands (user-defined)
- Task creation via natural language (with confirmation)
- Dependency chain analysis ("what's blocking this?")
