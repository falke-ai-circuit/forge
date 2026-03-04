package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"forge/internal/models"

	"github.com/go-chi/chi/v5"
)

// listProjectTasks returns all tasks for a project
func (h *Handler) listProjectTasks(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")

	rows, err := h.DB.Conn.Query(`
		SELECT id, project_id, column_id, title, description, priority, status,
			assignee_id, due_date, position, created_at, updated_at, completed_at
		FROM tasks
		WHERE project_id = ?
		ORDER BY position ASC
	`, projectID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	tasks := []models.Task{}
	for rows.Next() {
		var t models.Task
		var dueDate, completedAt sql.NullTime
		var columnID, assigneeID sql.NullString
		err := rows.Scan(
			&t.ID, &t.ProjectID, &columnID, &t.Title, &t.Description,
			&t.Priority, &t.Status, &assigneeID, &dueDate, &t.Position,
			&t.CreatedAt, &t.UpdatedAt, &completedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if columnID.Valid {
			t.ColumnID = &columnID.String
		}
		if assigneeID.Valid {
			t.AssigneeID = &assigneeID.String
		}
		if dueDate.Valid {
			t.DueDate = &dueDate.Time
		}
		if completedAt.Valid {
			t.CompletedAt = &completedAt.Time
		}
		tasks = append(tasks, t)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

// createTask creates a new task
func (h *Handler) createTask(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")

	var req models.CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Title == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}

	// Get max position for the project
	var maxPosition int
	h.DB.Conn.QueryRow(`
		SELECT COALESCE(MAX(position), 0) FROM tasks WHERE project_id = ?
	`, projectID).Scan(&maxPosition)

	id := generateID()
	
	var dueDate *time.Time
	if req.DueDate != "" {
		parsed, err := time.Parse(time.RFC3339, req.DueDate)
		if err != nil {
			// Try parsing as date only
			parsed, err = time.Parse("2006-01-02", req.DueDate)
			if err != nil {
				http.Error(w, "invalid due_date format", http.StatusBadRequest)
				return
			}
		}
		dueDate = &parsed
	}

	var columnID *string
	if req.ColumnID != "" {
		columnID = &req.ColumnID
	}

	var assigneeID *string
	if req.AssigneeID != "" {
		assigneeID = &req.AssigneeID
	}

	_, err := h.DB.Conn.Exec(`
		INSERT INTO tasks (id, project_id, column_id, title, description, priority, status,
			assignee_id, due_date, position)
		VALUES (?, ?, ?, ?, ?, ?, 'backlog', ?, ?, ?)
	`, id, projectID, columnID, req.Title, req.Description, req.Priority,
		assigneeID, dueDate, maxPosition+1)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var task models.Task
	var retDueDate, retCompletedAt sql.NullTime
	var retColumnID, retAssigneeID sql.NullString
	err = h.DB.Conn.QueryRow(`
		SELECT id, project_id, column_id, title, description, priority, status,
			assignee_id, due_date, position, created_at, updated_at, completed_at
		FROM tasks WHERE id = ?
	`, id).Scan(
		&task.ID, &task.ProjectID, &retColumnID, &task.Title, &task.Description,
		&task.Priority, &task.Status, &retAssigneeID, &retDueDate, &task.Position,
		&task.CreatedAt, &task.UpdatedAt, &retCompletedAt)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if retColumnID.Valid {
		task.ColumnID = &retColumnID.String
	}
	if retAssigneeID.Valid {
		task.AssigneeID = &retAssigneeID.String
	}
	if retDueDate.Valid {
		task.DueDate = &retDueDate.Time
	}
	if retCompletedAt.Valid {
		task.CompletedAt = &retCompletedAt.Time
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(task)
}

// getTask returns a single task
func (h *Handler) getTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var task models.Task
	var dueDate, completedAt sql.NullTime
	var columnID, assigneeID sql.NullString
	err := h.DB.Conn.QueryRow(`
		SELECT id, project_id, column_id, title, description, priority, status,
			assignee_id, due_date, position, created_at, updated_at, completed_at
		FROM tasks WHERE id = ?
	`, id).Scan(
		&task.ID, &task.ProjectID, &columnID, &task.Title, &task.Description,
		&task.Priority, &task.Status, &assigneeID, &dueDate, &task.Position,
		&task.CreatedAt, &task.UpdatedAt, &completedAt)
	if err == sql.ErrNoRows {
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if columnID.Valid {
		task.ColumnID = &columnID.String
	}
	if assigneeID.Valid {
		task.AssigneeID = &assigneeID.String
	}
	if dueDate.Valid {
		task.DueDate = &dueDate.Time
	}
	if completedAt.Valid {
		task.CompletedAt = &completedAt.Time
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

// updateTask updates a task
func (h *Handler) updateTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req models.UpdateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var dueDate *time.Time
	if req.DueDate != "" {
		parsed, err := time.Parse(time.RFC3339, req.DueDate)
		if err != nil {
			parsed, err = time.Parse("2006-01-02", req.DueDate)
			if err != nil {
				http.Error(w, "invalid due_date format", http.StatusBadRequest)
				return
			}
		}
		dueDate = &parsed
	}

	var columnID interface{}
	if req.ColumnID != "" {
		columnID = req.ColumnID
	}

	var completedAt interface{}
	if req.Status == "done" {
		completedAt = time.Now()
	}

	_, err := h.DB.Conn.Exec(`
		UPDATE tasks SET
			title = COALESCE(NULLIF(?, ''), title),
			description = COALESCE(NULLIF(?, ''), description),
			priority = CASE WHEN ? IS NOT NULL THEN ? ELSE priority END,
			status = COALESCE(NULLIF(?, ''), status),
			column_id = COALESCE(?, column_id),
			position = CASE WHEN ? IS NOT NULL THEN ? ELSE position END,
			assignee_id = COALESCE(NULLIF(?, ''), assignee_id),
			due_date = COALESCE(?, due_date),
			completed_at = COALESCE(?, completed_at),
			updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, req.Title, req.Description, req.Priority, derefInt(req.Priority), req.Status,
		columnID, req.Position, derefInt(req.Position), req.AssigneeID, dueDate, completedAt, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var task models.Task
	var retDueDate, retCompletedAt sql.NullTime
	var retColumnID, retAssigneeID sql.NullString
	err = h.DB.Conn.QueryRow(`
		SELECT id, project_id, column_id, title, description, priority, status,
			assignee_id, due_date, position, created_at, updated_at, completed_at
		FROM tasks WHERE id = ?
	`, id).Scan(
		&task.ID, &task.ProjectID, &retColumnID, &task.Title, &task.Description,
		&task.Priority, &task.Status, &retAssigneeID, &retDueDate, &task.Position,
		&task.CreatedAt, &task.UpdatedAt, &retCompletedAt)
	if err == sql.ErrNoRows {
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if retColumnID.Valid {
		task.ColumnID = &retColumnID.String
	}
	if retAssigneeID.Valid {
		task.AssigneeID = &retAssigneeID.String
	}
	if retDueDate.Valid {
		task.DueDate = &retDueDate.Time
	}
	if retCompletedAt.Valid {
		task.CompletedAt = &retCompletedAt.Time
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

// deleteTask deletes a task
func (h *Handler) deleteTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	_, err := h.DB.Conn.Exec("DELETE FROM tasks WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// moveTask moves a task to a new column and position
func (h *Handler) moveTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req struct {
		ColumnID string `json:"columnId"`
		Position int    `json:"position"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Get the task to find its project
	var projectID string
	err := h.DB.Conn.QueryRow("SELECT project_id FROM tasks WHERE id = ?", id).Scan(&projectID)
	if err == sql.ErrNoRows {
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Update the task
	_, err = h.DB.Conn.Exec(`
		UPDATE tasks SET
			column_id = ?,
			position = ?,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, req.ColumnID, req.Position, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Reorder other tasks in the same column
	_, err = h.DB.Conn.Exec(`
		UPDATE tasks SET
			position = position + 1
		WHERE project_id = ? AND column_id = ? AND id != ? AND position >= ?
	`, projectID, req.ColumnID, id, req.Position)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
