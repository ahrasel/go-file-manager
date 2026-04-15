package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	stdhttp "net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ahrasel/go-file-manager/internal/domain"
	"github.com/ahrasel/go-file-manager/internal/service"
)

type Handler struct {
	service        *service.FileService
	maxUploadBytes int64
}

func NewHandler(service *service.FileService, maxUploadBytes int64) *Handler {
	return &Handler{service: service, maxUploadBytes: maxUploadBytes}
}

func (h *Handler) ListFiles(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	page := parseIntOrDefault(r.URL.Query().Get("page"), 1)
	pageSize := parseIntOrDefault(r.URL.Query().Get("pageSize"), 100)
	path := r.URL.Query().Get("path")

	result, err := h.service.List(path, page, pageSize)
	if err != nil {
		writeError(w, mapErrorToStatus(err), err)
		return
	}
	writeJSON(w, stdhttp.StatusOK, result)
}

func (h *Handler) SearchFiles(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	path := r.URL.Query().Get("path")
	query := r.URL.Query().Get("q")
	limit := parseIntOrDefault(r.URL.Query().Get("limit"), 500)

	result, err := h.service.Search(path, query, limit)
	if err != nil {
		writeError(w, mapErrorToStatus(err), err)
		return
	}

	writeJSON(w, stdhttp.StatusOK, result)
}

func (h *Handler) CreateFolder(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	var req domain.FolderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, stdhttp.StatusBadRequest, err)
		return
	}
	if err := h.service.CreateFolder(req.Path, req.Name); err != nil {
		writeError(w, mapErrorToStatus(err), err)
		return
	}
	writeJSON(w, stdhttp.StatusCreated, map[string]string{"status": "ok"})
}

func (h *Handler) UploadFile(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	r.Body = stdhttp.MaxBytesReader(w, r.Body, h.maxUploadBytes)
	if err := r.ParseMultipartForm(h.maxUploadBytes); err != nil {
		writeError(w, stdhttp.StatusBadRequest, err)
		return
	}

	path := r.FormValue("path")
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		one := r.MultipartForm.File["file"]
		files = append(files, one...)
	}
	if len(files) == 0 {
		writeError(w, stdhttp.StatusBadRequest, fmt.Errorf("missing file payload"))
		return
	}

	for _, fileHeader := range files {
		f, err := fileHeader.Open()
		if err != nil {
			writeError(w, stdhttp.StatusBadRequest, err)
			return
		}
		if err := h.service.Upload(path, filepath.Base(fileHeader.Filename), f); err != nil {
			f.Close()
			writeError(w, mapErrorToStatus(err), err)
			return
		}
		f.Close()
	}

	writeJSON(w, stdhttp.StatusCreated, map[string]string{"status": "ok"})
}

func (h *Handler) Rename(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	var req domain.RenameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, stdhttp.StatusBadRequest, err)
		return
	}
	if err := h.service.Rename(req.Path, req.NewName); err != nil {
		writeError(w, mapErrorToStatus(err), err)
		return
	}
	writeJSON(w, stdhttp.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) Delete(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	path := r.URL.Query().Get("path")
	if strings.TrimSpace(path) == "" {
		writeError(w, stdhttp.StatusBadRequest, fmt.Errorf("path is required"))
		return
	}
	if err := h.service.Delete(path); err != nil {
		writeError(w, mapErrorToStatus(err), err)
		return
	}
	writeJSON(w, stdhttp.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) Move(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	var req domain.MoveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, stdhttp.StatusBadRequest, err)
		return
	}
	if err := h.service.Move(req.SourcePath, req.DestinationPath); err != nil {
		writeError(w, mapErrorToStatus(err), err)
		return
	}
	writeJSON(w, stdhttp.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) Download(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	path := r.URL.Query().Get("path")
	file, name, err := h.service.OpenForDownload(path)
	if err != nil {
		writeError(w, mapErrorToStatus(err), err)
		return
	}
	defer file.Close()

	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
	w.Header().Set("Content-Type", "application/octet-stream")
	w.WriteHeader(stdhttp.StatusOK)
	_, _ = io.Copy(w, file)
}

func (h *Handler) Preview(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	path := r.URL.Query().Get("path")
	file, contentType, err := h.service.OpenForPreview(path)
	if err != nil {
		writeError(w, mapErrorToStatus(err), err)
		return
	}
	defer file.Close()

	if !service.IsPreviewable(contentType) {
		writeError(w, stdhttp.StatusUnsupportedMediaType, fmt.Errorf("file type is not previewable"))
		return
	}

	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(stdhttp.StatusOK)
	_, _ = io.Copy(w, file)
}

func writeJSON(w stdhttp.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w stdhttp.ResponseWriter, status int, err error) {
	if status < 400 {
		status = stdhttp.StatusBadRequest
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func parseIntOrDefault(v string, fallback int) int {
	i, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return i
}

func mapErrorToStatus(err error) int {
	if err == nil {
		return stdhttp.StatusBadRequest
	}
	if errors.Is(err, os.ErrNotExist) {
		return stdhttp.StatusNotFound
	}

	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "forbidden") ||
		strings.Contains(msg, "traversal") ||
		strings.Contains(msg, "symlink") ||
		strings.Contains(msg, "hidden") {
		return stdhttp.StatusForbidden
	}

	return stdhttp.StatusBadRequest
}
