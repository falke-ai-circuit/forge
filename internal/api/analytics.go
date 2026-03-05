package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"forge/internal/models"

	"github.com/go-chi/chi/v5"
)

// getGlobalAnalytics returns aggregate analytics across all projects
func (h *Handler) getGlobalAnalytics(w http.ResponseWriter, r *http.Request) {
	// Get total task count across all projects
	var totalTasks int
	h.DB.Conn.QueryRow("SELECT COUNT(*) FROM tasks").Scan(&totalTasks)

	// Get tasks by status across all projects
	statusCounts := make(map[string]int)
	statuses := []string{"backlog", "todo", "in_progress", "review", "done"}
	for _, status := range statuses {
		var count int
		h.DB.Conn.QueryRow("SELECT COUNT(*) FROM tasks WHERE status = ?", status).Scan(&count)
		statusCounts[status] = count
	}

	// Get tasks by priority across all projects
	priorityCounts := make(map[string]int)
	priorities := []string{"low", "medium", "high", "critical"}
	for i, priority := range priorities {
		var count int
		h.DB.Conn.QueryRow("SELECT COUNT(*) FROM tasks WHERE priority = ?", i).Scan(&count)
		priorityCounts[priority] = count
	}

	stats := struct {
		TotalTasks      int            `json:"totalTasks"`
		TasksByStatus   map[string]int `json:"tasksByStatus"`
		TasksByPriority map[string]int `json:"tasksByPriority"`
	}{
		TotalTasks:      totalTasks,
		TasksByStatus:   statusCounts,
		TasksByPriority: priorityCounts,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// getProjectAnalytics returns project analytics data
func (h *Handler) getProjectAnalytics(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")

	// Get total task count
	var totalTasks int
	h.DB.Conn.QueryRow("SELECT COUNT(*) FROM tasks WHERE project_id = ?", projectID).Scan(&totalTasks)

	// Get tasks by status
	statusCounts := make(map[string]int)
	statuses := []string{"backlog", "todo", "in_progress", "review", "done"}
	for _, status := range statuses {
		var count int
		h.DB.Conn.QueryRow("SELECT COUNT(*) FROM tasks WHERE project_id = ? AND status = ?", projectID, status).Scan(&count)
		statusCounts[status] = count
	}

	// Get tasks by priority
	priorityCounts := make(map[string]int)
	priorities := []string{"low", "medium", "high", "critical"}
	for i, priority := range priorities {
		var count int
		h.DB.Conn.QueryRow("SELECT COUNT(*) FROM tasks WHERE project_id = ? AND priority = ?", projectID, i).Scan(&count)
		priorityCounts[priority] = count
	}

	// Calculate burndown data for last 30 days
	burndown := h.calculateBurndown(projectID, 30)

	stats := models.AnalyticsStats{
		ProjectID:       projectID,
		TotalTasks:      totalTasks,
		TasksByStatus:   statusCounts,
		TasksByPriority: priorityCounts,
		Burndown:        burndown,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// calculateBurndown calculates burndown data for the last N days
func (h *Handler) calculateBurndown(projectID string, days int) []models.BurndownPoint {
	burndown := []models.BurndownPoint{}

	// Get project creation date
	var createdAt time.Time
	h.DB.Conn.QueryRow("SELECT created_at FROM projects WHERE id = ?", projectID).Scan(&createdAt)

	startDate := time.Now().AddDate(0, 0, -days)
	if createdAt.After(startDate) {
		startDate = createdAt
	}

	// Get all tasks for the project
	rows, err := h.DB.Conn.Query(`
		SELECT created_at, completed_at FROM tasks WHERE project_id = ?
	`, projectID)
	if err != nil {
		return burndown
	}
	defer rows.Close()

	type taskMeta struct {
		CreatedAt   time.Time
		CompletedAt *time.Time
	}

	var tasks []taskMeta
	for rows.Next() {
		var t taskMeta
		var completedAt sql.NullTime
		rows.Scan(&t.CreatedAt, &completedAt)
		if completedAt.Valid {
			t.CompletedAt = &completedAt.Time
		}
		tasks = append(tasks, t)
	}

	totalTaskCount := len(tasks)

	// Generate burndown points for each day
	for d := 0; d <= days; d++ {
		date := startDate.AddDate(0, 0, d)
		dateStr := date.Format("2006-01-02")

		// Count completed tasks as of this date
		completed := 0
		for _, t := range tasks {
			if t.CompletedAt != nil && t.CompletedAt.Before(date.Add(24*time.Hour)) {
				completed++
			}
		}

		createdBefore := 0
		for _, t := range tasks {
			if t.CreatedAt.Before(date.Add(24 * time.Hour)) {
				createdBefore++
			}
		}

		openTasks := createdBefore - completed

		burndown = append(burndown, models.BurndownPoint{
			Date:      dateStr,
			OpenTasks: openTasks,
			Completed: completed,
		})
	}

	// Update the first point to show total initial tasks
	if len(burndown) > 0 {
		burndown[0].OpenTasks = totalTaskCount
	}

	return burndown
}

// getDashboardStats returns aggregate stats across all projects
func (h *Handler) getDashboardStats(w http.ResponseWriter, r *http.Request) {
	var projectCount, taskCount int
	h.DB.Conn.QueryRow("SELECT COUNT(*) FROM projects").Scan(&projectCount)
	h.DB.Conn.QueryRow("SELECT COUNT(*) FROM tasks").Scan(&taskCount)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.DashboardStats{
		ProjectCount: projectCount,
		TaskCount:    taskCount,
	})
}
