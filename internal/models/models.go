// Package models defines data structures matching the database schema
package models

import "time"

// User represents a system user
type User struct {
	ID          string    `json:"id"`
	Email       string    `json:"email"`
	Name        string    `json:"name"`
	Provider    string    `json:"provider,omitempty"`
	ProviderID  string    `json:"providerId,omitempty"`
	APIKeyHash  string    `json:"-"`
	CreatedAt   time.Time `json:"createdAt"`
}

// Project represents a project entity
type Project struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	OwnerID     *string    `json:"ownerId,omitempty"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	TaskCount   int       `json:"taskCount,omitempty"`
}

// KanbanColumn represents a column in the kanban board
type KanbanColumn struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"projectId"`
	Name      string    `json:"name"`
	Position  int       `json:"position"`
	WIPLimit  *int      `json:"wipLimit,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// Task represents a task entity
type Task struct {
	ID            string     `json:"id"`
	ProjectID     string     `json:"projectId"`
	ColumnID      *string    `json:"columnId,omitempty"`
	Title         string     `json:"title"`
	Description   string     `json:"description"`
	Priority      int        `json:"priority"`
	Status        string     `json:"status"`
	AssigneeID    *string    `json:"assigneeId,omitempty"`
	DueDate       *time.Time `json:"dueDate,omitempty"`
	Position      int        `json:"position"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
	CompletedAt   *time.Time `json:"completedAt,omitempty"`
}

// TaskDependency represents a dependency between tasks
type TaskDependency struct {
	ID                string    `json:"id"`
	TaskID            string    `json:"taskId"`
	DependsOnTaskID   string    `json:"dependsOnTaskId"`
	Type              string    `json:"type"`
	CreatedAt         time.Time `json:"createdAt"`
}

// Todo represents a personal todo item
type Todo struct {
	ID          string     `json:"id"`
	UserID      string     `json:"userId"`
	Title       string     `json:"title"`
	Completed   bool       `json:"completed"`
	DueDate     *time.Time `json:"dueDate,omitempty"`
	Position    int        `json:"position"`
	CreatedAt   time.Time  `json:"createdAt"`
	CompletedAt *time.Time `json:"completedAt,omitempty"`
}

// Template represents a reusable project/task template
type Template struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Type        string    `json:"type"`
	CreatedBy   string    `json:"createdBy,omitempty"`
	Content     JSONMap   `json:"content"`
	IsPublic    bool      `json:"isPublic"`
	CreatedAt   time.Time `json:"createdAt"`
}

// JSONMap is a generic JSON map for template content
type JSONMap map[string]interface{}

// CreateProjectRequest represents a request to create a project
type CreateProjectRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// UpdateProjectRequest represents a request to update a project
type UpdateProjectRequest struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	Status      string `json:"status,omitempty"`
}

// CreateTaskRequest represents a request to create a task
type CreateTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Priority    int    `json:"priority,omitempty"`
	ColumnID    string `json:"columnId,omitempty"`
	AssigneeID  string `json:"assigneeId,omitempty"`
	DueDate     string `json:"dueDate,omitempty"`
}

// UpdateTaskRequest represents a request to update a task
type UpdateTaskRequest struct {
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	Priority    *int   `json:"priority,omitempty"`
	Status      string `json:"status,omitempty"`
	ColumnID    string `json:"columnId,omitempty"`
	Position    *int   `json:"position,omitempty"`
	AssigneeID  string `json:"assigneeId,omitempty"`
	DueDate     string `json:"dueDate,omitempty"`
}

// DashboardStats represents dashboard statistics
type DashboardStats struct {
	ProjectCount int `json:"projectCount"`
	TaskCount    int `json:"taskCount"`
}

// AnalyticsStats represents analytics data for a project
type AnalyticsStats struct {
	ProjectID       string            `json:"projectId"`
	TotalTasks      int               `json:"totalTasks"`
	TasksByStatus   map[string]int    `json:"tasksByStatus"`
	TasksByPriority map[string]int    `json:"tasksByPriority"`
	Burndown        []BurndownPoint   `json:"burndown"`
}

// BurndownPoint represents a single point in burndown chart
type BurndownPoint struct {
	Date        string `json:"date"`
	OpenTasks   int    `json:"openTasks"`
	Completed   int    `json:"completed"`
}

// TaskDependencyRequest represents a request to add a dependency
type TaskDependencyRequest struct {
	DependsOnTaskID string `json:"dependsOnTaskId"`
	Type            string `json:"type,omitempty"`
}

// ChatRequest represents a chat message request
type ChatRequest struct {
	Message    string `json:"message"`
	ProjectID  string `json:"projectId,omitempty"`
	Context    string `json:"context,omitempty"`
}

// ChatResponse represents a chat response
type ChatResponse struct {
	Response string   `json:"response"`
	Tasks    []Task   `json:"tasks,omitempty"`
}
