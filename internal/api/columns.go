package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"forge/internal/models"

	"github.com/go-chi/chi/v5"
)

// ListColumns returns all columns for a project with their tasks
func (h *Handler) listColumns(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")

	// First verify project exists
	var exists bool
	err := h.DB.Conn.QueryRow("SELECT 1 FROM projects WHERE id = ?", projectID).Scan(&exists)
	if err == sql.ErrNoRows {
		http.Error(w, "project not found", http.StatusNotFound)
		return
	}

	// Get columns ordered by position
	rows, err := h.DB.Conn.Query(`
		SELECT id, project_id, name, position, COALESCE(wip_limit, 0), created_at
		FROM kanban_columns
		WHERE project_id = ?
		ORDER BY position ASC
	`, projectID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	columns := []models.KanbanColumn{}
	for rows.Next() {
		var c models.KanbanColumn
		var wipLimit int
		err := rows.Scan(&c.ID, &c.ProjectID, &c.Name, &c.Position, &wipLimit, &c.CreatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if wipLimit > 0 {
			c.WIPLimit = &wipLimit
		}
		columns = append(columns, c)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(columns)
}

// CreateColumnRequest represents a request to create a column
type CreateColumnRequest struct {
	Name     string `json:"name"`
	Position int    `json:"position,omitempty"`
	WIPLimit *int   `json:"wipLimit,omitempty"`
}

// CreateColumn creates a new column in a project
func (h *Handler) createColumn(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")

	var req CreateColumnRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if req.Name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	// If position not specified, place at end
	if req.Position == 0 {
		var maxPos sql.NullInt64
		h.DB.Conn.QueryRow(`
			SELECT MAX(position) FROM kanban_columns WHERE project_id = ?
		`, projectID).Scan(&maxPos)
		if maxPos.Valid {
			req.Position = int(maxPos.Int64) + 1
		} else {
			req.Position = 0
		}
	}

	id := generateID()
	now := time.Now().UTC()

	_, err := h.DB.Conn.Exec(`
		INSERT INTO kanban_columns (id, project_id, name, position, wip_limit, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, id, projectID, req.Name, req.Position, req.WIPLimit, now)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	column := models.KanbanColumn{
		ID:        id,
		ProjectID: projectID,
		Name:      req.Name,
		Position:  req.Position,
		WIPLimit:  req.WIPLimit,
		CreatedAt: now,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(column)
}

// UpdateColumnRequest represents a request to update a column
type UpdateColumnRequest struct {
	Name     string `json:"name,omitempty"`
	Position int    `json:"position,omitempty"`
	WIPLimit *int   `json:"wipLimit,omitempty"`
}

// UpdateColumn updates a column
func (h *Handler) updateColumn(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "columnId")
	if id == "" {
		id = chi.URLParam(r, "id")
	}

	var req UpdateColumnRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err := h.DB.Conn.Exec(`
		UPDATE kanban_columns SET
			name = CASE WHEN ? != '' THEN ? ELSE name END,
			position = CASE WHEN ? >= 0 THEN ? ELSE position END,
			wip_limit = ?
		WHERE id = ?
	`, req.Name, req.Name, req.Position, req.Position, req.WIPLimit, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Return updated column
	var c models.KanbanColumn
	var wipLimit int
	err = h.DB.Conn.QueryRow(`
		SELECT id, project_id, name, position, COALESCE(wip_limit, 0), created_at
		FROM kanban_columns WHERE id = ?
	`, id).Scan(&c.ID, &c.ProjectID, &c.Name, &c.Position, &wipLimit, &c.CreatedAt)
	if err == sql.ErrNoRows {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if wipLimit > 0 {
		c.WIPLimit = &wipLimit
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}

// DeleteColumn deletes a column (tasks move to backlog)
func (h *Handler) deleteColumn(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "columnId")
	if id == "" {
		id = chi.URLParam(r, "id")
	}

	// Move tasks in this column to backlog (null column_id)
	_, err := h.DB.Conn.Exec(`
		UPDATE tasks SET column_id = NULL, status = 'backlog' WHERE column_id = ?
	`, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Delete the column
	_, err = h.DB.Conn.Exec(`DELETE FROM kanban_columns WHERE id = ?`, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
