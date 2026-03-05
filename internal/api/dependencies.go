package api

import (
	"encoding/json"
	"net/http"

	"forge/internal/models"

	"github.com/go-chi/chi/v5"
)

// addTaskDependency adds a dependency to a task
func (h *Handler) addTaskDependency(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")

	var req models.TaskDependencyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.DependsOnTaskID == "" {
		http.Error(w, "dependsOnTaskId is required", http.StatusBadRequest)
		return
	}

	// Check if the dependent task exists
	var exists bool
	h.DB.Conn.QueryRow("SELECT EXISTS(SELECT 1 FROM tasks WHERE id = ?)", req.DependsOnTaskID).Scan(&exists)
	if !exists {
		http.Error(w, "dependent task not found", http.StatusNotFound)
		return
	}

	// Check for circular dependency
	if taskID == req.DependsOnTaskID {
		http.Error(w, "a task cannot depend on itself", http.StatusBadRequest)
		return
	}

	// Check if dependency already exists
	h.DB.Conn.QueryRow("SELECT EXISTS(SELECT 1 FROM task_dependencies WHERE task_id = ? AND depends_on_task_id = ?)",
		taskID, req.DependsOnTaskID).Scan(&exists)
	if exists {
		http.Error(w, "dependency already exists", http.StatusConflict)
		return
	}

	depType := req.Type
	if depType == "" {
		depType = "blocks"
	}

	id := generateID()
	_, err := h.DB.Conn.Exec(`
		INSERT INTO task_dependencies (id, task_id, depends_on_task_id, type)
		VALUES (?, ?, ?, ?)
	`, id, taskID, req.DependsOnTaskID, depType)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	dep := models.TaskDependency{
		ID:              id,
		TaskID:          taskID,
		DependsOnTaskID: req.DependsOnTaskID,
		Type:            depType,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(dep)
}

// listTaskDependencies lists all dependencies for a task
func (h *Handler) listTaskDependencies(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")

	rows, err := h.DB.Conn.Query(`
		SELECT td.id, td.task_id, td.depends_on_task_id, td.type, td.created_at,
			t.title, t.status, t.priority
		FROM task_dependencies td
		JOIN tasks t ON td.depends_on_task_id = t.id
		WHERE td.task_id = ?
		ORDER BY td.created_at ASC
	`, taskID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	dependencies := []struct {
		models.TaskDependency
		DependsOnTaskTitle    string `json:"dependsOnTaskTitle"`
		DependsOnTaskStatus   string `json:"dependsOnTaskStatus"`
		DependsOnTaskPriority int    `json:"dependsOnTaskPriority"`
	}{}

	for rows.Next() {
		var d struct {
			models.TaskDependency
			DependsOnTaskTitle    string `json:"dependsOnTaskTitle"`
			DependsOnTaskStatus   string `json:"dependsOnTaskStatus"`
			DependsOnTaskPriority int    `json:"dependsOnTaskPriority"`
		}
		err := rows.Scan(&d.ID, &d.TaskID, &d.DependsOnTaskID, &d.Type, &d.CreatedAt,
			&d.DependsOnTaskTitle, &d.DependsOnTaskStatus, &d.DependsOnTaskPriority)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		dependencies = append(dependencies, d)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dependencies)
}

// removeTaskDependency removes a dependency from a task
func (h *Handler) removeTaskDependency(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")
	dependsOnTaskID := chi.URLParam(r, "dependsOnId")

	_, err := h.DB.Conn.Exec(`
		DELETE FROM task_dependencies
		WHERE task_id = ? AND depends_on_task_id = ?
	`, taskID, dependsOnTaskID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// getTaskDependents returns tasks that depend on this task (reverse dependencies)
func (h *Handler) getTaskDependents(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")

	rows, err := h.DB.Conn.Query(`
		SELECT td.id, td.task_id, td.depends_on_task_id, td.type, td.created_at,
			t.id, t.title, t.status, t.priority
		FROM task_dependencies td
		JOIN tasks t ON td.task_id = t.id
		WHERE td.depends_on_task_id = ?
		ORDER BY td.created_at ASC
	`, taskID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	dependents := []struct {
		models.TaskDependency
		TaskTitle   string `json:"taskTitle"`
		TaskStatus  string `json:"taskStatus"`
		TaskPriority int   `json:"taskPriority"`
	}{}

	for rows.Next() {
		var d struct {
			models.TaskDependency
			TaskTitle   string `json:"taskTitle"`
			TaskStatus  string `json:"taskStatus"`
			TaskPriority int   `json:"taskPriority"`
		}
		err := rows.Scan(&d.ID, &d.TaskID, &d.DependsOnTaskID, &d.Type, &d.CreatedAt,
			&d.TaskID, &d.TaskTitle, &d.TaskStatus, &d.TaskPriority)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		dependents = append(dependents, d)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dependents)
}
