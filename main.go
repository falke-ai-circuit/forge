package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"

	"forge/internal/api"
	"forge/internal/config"
	"forge/internal/db"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

//go:embed all:static
var staticFiles embed.FS

func main() {
	cfg := config.Load()
	log.Printf("FORGE starting with DB: %s", cfg.DBPath)

	database, err := db.New(cfg.DBPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()
	log.Println("Database initialized successfully")

	handler := api.NewHandler(database)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)
	r.Use(middleware.RequestID)

	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			next.ServeHTTP(w, r)
		})
	})

	r.Route("/api", func(r chi.Router) {
		handler.Routes(r)
	})

	// Serve embedded React SPA with SPA fallback
	sub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatalf("Failed to sub static FS: %v", err)
	}

	// Custom SPA handler: strip leading slash, empty path -> index.html, file not found -> index.html
	r.Get("/*", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		// Strip leading slash for file server
		if path == "/" {
			path = ""
		} else if len(path) > 0 && path[0] == '/' {
			path = path[1:]
		}

		// Try to open the file
		file, err := sub.Open(path)
		if err != nil {
			// File not found - serve index.html for SPA fallback
			path = "index.html"
			file, err = sub.Open(path)
			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
			file.Close()
			r.URL.Path = "/"
		} else {
			file.Close()
		}

		// Serve the file
		http.FileServer(http.FS(sub)).ServeHTTP(w, r)
	})

	log.Printf("FORGE server starting on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}
