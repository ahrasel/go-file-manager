package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/ahrasel/go-file-manager/internal/config"
	httpHandler "github.com/ahrasel/go-file-manager/internal/handler/http"
	fsrepo "github.com/ahrasel/go-file-manager/internal/repository/fs"
	"github.com/ahrasel/go-file-manager/internal/security"
	"github.com/ahrasel/go-file-manager/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	resolver, err := security.NewPathResolver(cfg.RootPath, cfg.AllowHiddenFiles)
	if err != nil {
		log.Fatalf("path resolver error: %v", err)
	}

	repo := fsrepo.NewLocalRepository()
	svc := service.NewFileService(repo, resolver)
	h := httpHandler.NewHandler(svc, cfg.MaxUploadBytes)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors)

	r.Route("/api", func(api chi.Router) {
		if cfg.AuthEnabled {
			api.Use(httpHandler.BasicAuthMiddleware(cfg.AuthUsername, cfg.AuthPassword))
		}

		api.Get("/files", h.ListFiles)
		api.Post("/upload", h.UploadFile)
		api.Post("/folder", h.CreateFolder)
		api.Put("/rename", h.Rename)
		api.Delete("/delete", h.Delete)
		api.Post("/move", h.Move)
		api.Get("/download", h.Download)
		api.Get("/preview", h.Preview)
	})

	spaHandler := setupSPAHandler(cfg.StaticDir)
	r.Get("/*", spaHandler)
	r.Get("/", spaHandler)

	log.Printf("server running on :%s, root path: %s", cfg.Port, cfg.RootPath)
	if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func setupSPAHandler(staticDir string) http.HandlerFunc {
	disk := http.Dir(staticDir)
	if _, err := os.Stat(staticDir); err == nil {
		fileServer := http.FileServer(disk)
		return func(w http.ResponseWriter, r *http.Request) {
			path := filepath.Clean(r.URL.Path)
			if path == "/" {
				http.ServeFile(w, r, filepath.Join(staticDir, "index.html"))
				return
			}
			if _, err := os.Stat(filepath.Join(staticDir, path)); err == nil {
				fileServer.ServeHTTP(w, r)
				return
			}
			http.ServeFile(w, r, filepath.Join(staticDir, "index.html"))
		}
	}

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("Frontend assets not found. Build web app into ./web/dist."))
	}
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
