---
Blueprint: forge-ui
Version: 1.0
Status: DRAFT
Created: 2026-03-02
---

# FORGE UI/UX Blueprint

## Theme System

### Dark Theme (Default)
- Background: #0a0a0a
- Card: #111111
- Border: #222222
- Text: #e0e0e0
- Accent: #ff0040

### Light Theme
- Background: #f5f5f5
- Card: #ffffff
- Border: #dddddd
- Text: #1a1a1a
- Accent: #cc0033

## ASCII Mockup: Dashboard

+-------------------------------------------------------------+
|  FORGE                                [+] [⚙] [☀] [User ▼] |
+-------------------------------------------------------------+
|                                                             |
|  Dashboard                              [+ New Project]     |
|                                                             |
|  +-------------+  +-------------+  +-------------+         |
|  | 12          |  | 47          |  | 3           |         |
|  | Active      |  | Completed   |  | Critical    |         |
|  | This Week   |  | This Month  |  | Blocked     |         |
|  +-------------+  +-------------+  +-------------+         |
|                                                             |
|  +---------------------------+  +------------------------+ |
|  | Velocity Trend            |  | Project Health         | |
|  +---------------------------+  +------------------------+ |
|                                                             |
+-------------------------------------------------------------+

## ASCII Mockup: Kanban Board

+-------------------------------------------------------------+
|  FORGE -> NOP Project                 [+] [⚙] [☀] [User ▼] |
+-------------------------------------------------------------+
|                                                             |
|  [Board] [Analytics] [Settings]        [+ Add Task]         |
|                                                             |
|  +-----------+ +-----------+ +-----------+ +-----------+   |
|  | BACKLOG   | | TODO      | | IN PROG   | | DONE      |   |
|  | (5)       | | (3)       | | (2)       | | (12)      |   |
|  +-----------+ +-----------+ +-----------+ +-----------+   |
|  | [🔴]      | | [🟠]      | | [⚪]      | | [🟢]      |   |
|  | Auth bug  | | Refactor  | | API docs  | | Setup CI  |   |
|  | blocked   | |           | | Goran     | | Done      |   |
|  +-----------+ +-----------+ +-----------+ +-----------+   |
|  | [⚪]      | | [⚪]      | | [🔴]      | | [🟢]      |   |
|  | Add tests | | Design    | | Critical  | | Deploy    |   |
|  |           | | icons     | | bugfix    | | v1.0      |   |
|  +-----------+ +-----------+ +-----------+ +-----------+   |
|                                                             |
+-------------------------------------------------------------+

## ASCII Mockup: Task Detail Modal

+--------------------------------------------------+
|  Edit Task                          [X]          |
+--------------------------------------------------+
|                                                  |
|  Title: [Fix authentication bug in API    ]      |
|                                                  |
|  Description:                                    |
|  +------------------------------------------+    |
|  | Users report 401 errors after token      |    |
|  | refresh. Need to investigate JWT         |    |
|  | validation middleware.                   |    |
|  +------------------------------------------+    |
|                                                  |
|  Priority: (•) Low  ( ) Med  ( ) High  (🔴) Crit|
|                                                  |
|  Assignee: [👤 Goran Jovic            ▼]         |
|                                                  |
|  Due Date: [2026-03-15                📅]        |
|                                                  |
|  Dependencies:                                   |
|  [🔴 #42 - Setup auth middleware] [×]            |
|  [🟠 #38 - Configure JWT secrets] [×]            |
|  [+ Add Dependency]                              |
|                                                  |
|  ┌─────────────────┐  ┌─────────────────┐       |
|  │   [Cancel]      │  │   [Save Task]   │       |
|  └─────────────────┘  └─────────────────┘       |
|                                                  |
+--------------------------------------------------+

## ASCII Mockup: Chatbot Panel (Auth-Gated)

+--------------------------------------------------+
|  ◈ Forge Assistant                    [_] [X]    |
+--------------------------------------------------+
|  🔒 API Key Authentication Required              |
|  Configure in Settings to enable chatbot         |
|  [Go to Settings]                                |
+--------------------------------------------------+
|  OR when authenticated:                          |
|                                                  |
|  +------------------------------------------+    |
|  | 🤖 How can I help with your tasks?       |    |
|  +------------------------------------------+    |
|                                                  |
|  You: show my critical tasks                     |
|  +------------------------------------------+    |
|  | 🤖 You have 3 critical tasks:            |    |
|  | • Fix auth bug (due today)               |    |
|  | • Database migration (overdue)           |    |
|  | • Security patch review                  |    |
|  +------------------------------------------+    |
|                                                  |
|  You: add todo - review PRs                      |
|  +------------------------------------------+    |
|  | 🤖 Added to your todos: "Review PRs"     |    |
|  +------------------------------------------+    |
|                                                  |
|  [Type a command...                    ] [Send] |
+--------------------------------------------------+

## ASCII Mockup: Settings Page

+-------------------------------------------------------------+
|  FORGE -> Settings                      [+] [⚙] [☀] [User ▼]|
+-------------------------------------------------------------+
|                                                             |
|  ┌──────────┐  ┌───────────────────────────────────────┐   |
|  │ General  │  │  Appearance                           │   |
|  │ Account  │  │                                       │   |
|  │ Projects │  │  Theme:  (•) Dark   ( ) Light         │   |
|  │ API Keys │  │                                       │   |
|  │ Notif    │  │  Accent Color: [ff0040]              │   |
|  │ Telegram │  │                                       │   │
|  └──────────┘  │  ┌─────────────────────────────┐     │   │
|                │  │  Preview Card               │     │   │
|                │  │  ┌─────────────────────┐    │     │   │
|                │  │  │ Sample Task Content │    │     │   │
|                │  │  └─────────────────────┘    │     │   │
|                │  └─────────────────────────────┘     │   │
|                │                                       │   │
|                │  API Keys                             │   │
|                │  ┌─────────────────────────────────┐  │   │
|                │  │ Name      │ Key Prefix │ Actions│  │   │
|                │  │ Development forge_dev... [Revoke]│  │   │
|                │  │ Chatbot   forge_chat.. [Revoke]│  │   │
|                │  └─────────────────────────────────┘  │   │
|                │  [+ Generate New API Key]             │   │
|                │                                       │   │
|                │  OAuth Providers                      │   │
|                │  [Connect Google]  [Connect GitHub]   │   │
|                │                                       │   │
|                └───────────────────────────────────────┘   │
|                                                             |
+-------------------------------------------------------------+

## Component Specifications

### ThemeProvider
- Props: `defaultTheme: 'dark' | 'light'`
- Context: `ThemeContext` with `theme`, `setTheme`, `toggleTheme()`
- Persist: localStorage 'forge-theme'
- Apply: CSS variables on `:root`

### Header
- Fixed top, 64px height
- Left: Logo + Breadcrumb (Project name)
- Right: Notifications, Settings, ThemeToggle, UserMenu
- Border-bottom: 1px solid var(--border)

### KanbanBoard
- Horizontal scroll container
- Column width: 300px fixed
- Gap: 16px between columns
- Background: subtle gradient

### TaskCard
- Border-left: 3px solid (priority color)
- Hover: lift shadow, scale(1.02)
- Drag: rotate(3deg), opacity 0.9
- Blocked badge: red pulse animation

### ChatbotPanel
- Slide-in from right (400px width)
- Collapsible to floating button
- Message bubbles: user right, bot left
- Input: fixed at bottom
