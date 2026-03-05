package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"forge/internal/db"
	"forge/internal/models"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	DB *db.DB
}

func NewHandler(database *db.DB) *Handler {
	return &Handler{DB: database}
}

func (h *Handler) Routes(r chi.Router) {
	r.Get("/health", h.healthHandler)

	// Global analytics endpoint
	r.Get("/analytics", h.getGlobalAnalytics)

	// Chat endpoint
	r.Post("/chat", h.chatHandler)

	r.Route("/projects", func(r chi.Router) {
		r.Get("/", h.listProjects)
		r.Post("/", h.createProject)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.getProject)
			r.Put("/", h.updateProject)
			r.Delete("/", h.deleteProject)
			r.Route("/columns", func(r chi.Router) {
				r.Get("/", h.listColumns)
				r.Post("/", h.createColumn)
			})
			r.Get("/tasks", h.listProjectTasks)
			r.Post("/tasks", h.createTask)
			r.Get("/analytics", h.getProjectAnalytics)
		})
	})
	r.Route("/tasks", func(r chi.Router) {
		r.Get("/{id}", h.getTask)
		r.Put("/{id}", h.updateTask)
		r.Delete("/{id}", h.deleteTask)
		r.Post("/{id}/move", h.moveTask)
		r.Get("/{id}/dependencies", h.listTaskDependencies)
		r.Post("/{id}/dependencies", h.addTaskDependency)
		r.Get("/{id}/dependents", h.getTaskDependents)
		r.Delete("/{id}/dependencies/{dependsOnId}", h.removeTaskDependency)
	})
	r.Route("/projects/{projectId}/columns/{columnId}", func(r chi.Router) {
		r.Put("/", h.updateColumn)
		r.Delete("/", h.deleteColumn)
	})
	r.Get("/dashboard", h.getDashboardStats)
}

func (h *Handler) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}

func (h *Handler) listProjects(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Conn.Query(`
		SELECT id, name, COALESCE(description,''), COALESCE(owner_id,''), status, created_at, updated_at
		FROM projects
		ORDER BY created_at DESC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	projects := []models.Project{}
	for rows.Next() {
		var p models.Project
		var ownerID string
		err := rows.Scan(&p.ID, &p.Name, &p.Description, &ownerID, &p.Status, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if ownerID != "" {
			p.OwnerID = &ownerID
		}
		projects = append(projects, p)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(projects)
}

func (h *Handler) createProject(w http.ResponseWriter, r *http.Request) {
	var req models.CreateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if req.Name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	id := generateID()
	now := time.Now().UTC()

	_, err := h.DB.Conn.Exec(`
		INSERT INTO projects (id, name, description, status, created_at, updated_at)
		VALUES (?, ?, ?, 'active', ?, ?)
	`, id, req.Name, req.Description, now, now)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	p := models.Project{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
		Status:      "active",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(p)
}

func (h *Handler) getProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var p models.Project
	var ownerID sql.NullString
	err := h.DB.Conn.QueryRow(`
		SELECT id, name, COALESCE(description,''), owner_id, status, created_at, updated_at
		FROM projects WHERE id = ?
	`, id).Scan(&p.ID, &p.Name, &p.Description, &ownerID, &p.Status, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if ownerID.Valid {
		p.OwnerID = &ownerID.String
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func (h *Handler) updateProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req models.UpdateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	now := time.Now().UTC()
	_, err := h.DB.Conn.Exec(`
		UPDATE projects SET
			name = CASE WHEN ? != '' THEN ? ELSE name END,
			description = CASE WHEN ? != '' THEN ? ELSE description END,
			status = CASE WHEN ? != '' THEN ? ELSE status END,
			updated_at = ?
		WHERE id = ?
	`, req.Name, req.Name, req.Description, req.Description, req.Status, req.Status, now, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.getProject(w, r)
}

func (h *Handler) deleteProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	_, err := h.DB.Conn.Exec(`DELETE FROM projects WHERE id = ?`, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
