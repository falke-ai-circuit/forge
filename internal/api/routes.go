// Package api handles HTTP routes and handlers
package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Routes sets up all API routes
func Routes(r chi.Router) {
	// Health check
	r.Get("/health", healthHandler)

	// TODO: Auth routes
	// r.Route("/auth", authRoutes)

	// TODO: Project routes
	// r.Route("/projects", projectRoutes)

	// TODO: Task routes
	// r.Route("/tasks", taskRoutes)

	// TODO: Todo routes
	// r.Route("/todos", todoRoutes)

	// TODO: Template routes
	// r.Route("/templates", templateRoutes)

	// TODO: Analytics routes
	// r.Route("/analytics", analyticsRoutes)

	// TODO: Chatbot routes (auth-gated)
	// r.Route("/chat", chatbotRoutes)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}

// TODO: Implement all route handlers
