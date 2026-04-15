package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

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

	r.Get("/api/public/config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]bool{"authEnabled": cfg.AuthEnabled})
	})

	r.Get("/api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"authEnabled": cfg.AuthEnabled,
			"method":      "POST",
		})
	})

	r.Post("/api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		if !cfg.AuthEnabled {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
			return
		}

		username, password, ok := extractLoginCredentials(r)
		if !ok {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte("invalid request"))
			return
		}

		if username != cfg.AuthUsername || password != cfg.AuthPassword {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte("unauthorized"))
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	})

	r.Route("/api", func(api chi.Router) {
		if cfg.AuthEnabled {
			api.Use(httpHandler.BasicAuthMiddleware(cfg.AuthUsername, cfg.AuthPassword))
		}

		api.Get("/files", h.ListFiles)
		api.Get("/search", h.SearchFiles)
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

func extractLoginCredentials(r *http.Request) (string, string, bool) {
	body, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(body))

	var payload struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := json.Unmarshal(body, &payload); err == nil && payload.Username != "" {
		return payload.Username, payload.Password, true
	}

	formValues, err := urlParseQueryOrForm(r, body)
	if err == nil {
		username := strings.TrimSpace(formValues.Get("username"))
		password := formValues.Get("password")
		if username != "" || password != "" {
			return username, password, true
		}
	}

	if user, pass, ok := r.BasicAuth(); ok {
		return user, pass, true
	}

	username := strings.TrimSpace(r.URL.Query().Get("username"))
	password := r.URL.Query().Get("password")
	if username != "" || password != "" {
		return username, password, true
	}

	return "", "", false
}

func urlParseQueryOrForm(r *http.Request, body []byte) (url.Values, error) {
	values, err := url.ParseQuery(string(body))
	if err == nil && len(values) > 0 {
		return values, nil
	}
	if err := r.ParseForm(); err == nil && len(r.PostForm) > 0 {
		return r.PostForm, nil
	}
	if err != nil {
		return url.Values{}, err
	}
	return url.Values{}, nil
}
