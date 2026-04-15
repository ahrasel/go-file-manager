package service

import (
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ahrasel/go-file-manager/internal/domain"
	fsrepo "github.com/ahrasel/go-file-manager/internal/repository/fs"
	"github.com/ahrasel/go-file-manager/internal/security"
)

type FileService struct {
	repo     fsrepo.Repository
	resolver *security.PathResolver
}

func NewFileService(repo fsrepo.Repository, resolver *security.PathResolver) *FileService {
	return &FileService{repo: repo, resolver: resolver}
}

func (s *FileService) List(path string, page, pageSize int) (domain.ListResult, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 100
	}
	if pageSize > 500 {
		pageSize = 500
	}

	resolved, apiPath, err := s.resolver.ResolveUserPath(path)
	if err != nil {
		return domain.ListResult{}, err
	}

	entries, err := s.repo.ReadDir(resolved)
	if err != nil {
		return domain.ListResult{}, err
	}

	items := make([]domain.FileEntry, 0, len(entries))
	for _, entry := range entries {
		if !s.resolver.AllowHiddenFiles() && strings.HasPrefix(entry.Name(), ".") {
			continue
		}

		entryPath := filepath.Join(resolved, entry.Name())
		info, statErr := s.repo.Stat(entryPath)
		if statErr != nil {
			continue
		}

		relEntryPath := strings.TrimPrefix(filepath.ToSlash(filepath.Join(strings.TrimPrefix(apiPath, "/"), entry.Name())), "/")
		items = append(items, domain.FileEntry{
			Name:         entry.Name(),
			Path:         "/" + relEntryPath,
			IsDir:        info.IsDir(),
			Size:         info.Size(),
			Type:         fileType(entry.Name(), info.IsDir()),
			LastModified: info.ModTime(),
		})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].IsDir != items[j].IsDir {
			return items[i].IsDir
		}
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})

	total := len(items)
	start := (page - 1) * pageSize
	if start >= total {
		return domain.ListResult{Items: []domain.FileEntry{}, Path: apiPath, Page: page, PageSize: pageSize, TotalItems: total}, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}

	return domain.ListResult{Items: items[start:end], Path: apiPath, Page: page, PageSize: pageSize, TotalItems: total}, nil
}

func (s *FileService) Search(path, query string, limit int) (domain.SearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return domain.SearchResult{}, fmt.Errorf("search query is required")
	}
	if limit <= 0 {
		limit = 500
	}
	if limit > 5000 {
		limit = 5000
	}

	resolved, apiPath, err := s.resolver.ResolveUserPath(path)
	if err != nil {
		return domain.SearchResult{}, err
	}

	needle := strings.ToLower(query)
	items := make([]domain.FileEntry, 0, limit)
	limitReached := fmt.Errorf("limit reached")

	walkErr := filepath.WalkDir(resolved, func(current string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}

		if current == resolved {
			return nil
		}

		name := entry.Name()
		if !s.resolver.AllowHiddenFiles() && strings.HasPrefix(name, ".") {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if !strings.Contains(strings.ToLower(name), needle) {
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return nil
		}

		relToRoot, err := filepath.Rel(s.resolver.RootPath(), current)
		if err != nil {
			return nil
		}
		apiEntryPath := "/" + strings.TrimPrefix(filepath.ToSlash(relToRoot), "/")

		items = append(items, domain.FileEntry{
			Name:         name,
			Path:         apiEntryPath,
			IsDir:        info.IsDir(),
			Size:         info.Size(),
			Type:         fileType(name, info.IsDir()),
			LastModified: info.ModTime(),
		})

		if len(items) >= limit {
			return limitReached
		}

		return nil
	})

	if walkErr != nil && walkErr != limitReached {
		return domain.SearchResult{}, walkErr
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].IsDir != items[j].IsDir {
			return items[i].IsDir
		}
		return strings.ToLower(items[i].Path) < strings.ToLower(items[j].Path)
	})

	return domain.SearchResult{
		Items:      items,
		Path:       apiPath,
		Query:      query,
		TotalItems: len(items),
	}, nil
}

func (s *FileService) CreateFolder(path, name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("folder name is required")
	}
	if strings.Contains(name, "/") || strings.Contains(name, "\\") {
		return fmt.Errorf("invalid folder name")
	}

	parentResolved, _, err := s.resolver.ResolveUserPath(path)
	if err != nil {
		return err
	}
	if !s.resolver.AllowHiddenFiles() && strings.HasPrefix(name, ".") {
		return fmt.Errorf("hidden files are not allowed")
	}

	return s.repo.Mkdir(filepath.Join(parentResolved, name))
}

func (s *FileService) Delete(path string) error {
	resolved, _, err := s.resolver.ResolveUserPath(path)
	if err != nil {
		return err
	}
	if resolved == s.resolver.RootPath() {
		return fmt.Errorf("cannot delete root directory")
	}
	return s.repo.RemoveAll(resolved)
}

func (s *FileService) Rename(path, newName string) error {
	if strings.TrimSpace(newName) == "" {
		return fmt.Errorf("newName is required")
	}
	if strings.Contains(newName, "/") || strings.Contains(newName, "\\") {
		return fmt.Errorf("invalid newName")
	}

	resolved, _, err := s.resolver.ResolveUserPath(path)
	if err != nil {
		return err
	}

	target := filepath.Join(filepath.Dir(resolved), newName)
	if _, _, err := s.resolver.ResolveUserPath("/" + strings.TrimPrefix(filepath.ToSlash(strings.TrimPrefix(target, s.resolver.RootPath())), "/")); err != nil {
		return err
	}
	return s.repo.Rename(resolved, target)
}

func (s *FileService) Move(sourcePath, destinationPath string) error {
	sourceResolved, _, err := s.resolver.ResolveUserPath(sourcePath)
	if err != nil {
		return err
	}
	destinationResolved, _, err := s.resolver.ResolveUserPath(destinationPath)
	if err != nil {
		return err
	}

	if err := s.repo.MkdirAll(filepath.Dir(destinationResolved)); err != nil {
		return err
	}
	return s.repo.Rename(sourceResolved, destinationResolved)
}

func (s *FileService) Upload(path, filename string, src io.Reader) error {
	if strings.TrimSpace(filename) == "" {
		return fmt.Errorf("filename is required")
	}
	if strings.Contains(filename, "/") || strings.Contains(filename, "\\") {
		return fmt.Errorf("invalid filename")
	}

	resolved, _, err := s.resolver.ResolveUserPath(path)
	if err != nil {
		return err
	}
	target := filepath.Join(resolved, filename)

	if _, _, err := s.resolver.ResolveUserPath("/" + strings.TrimPrefix(filepath.ToSlash(strings.TrimPrefix(target, s.resolver.RootPath())), "/")); err != nil {
		return err
	}

	dst, err := s.repo.Create(target)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = fsrepo.CopyStream(dst, src)
	return err
}

func (s *FileService) OpenForDownload(path string) (io.ReadCloser, string, error) {
	resolved, _, err := s.resolver.ResolveUserPath(path)
	if err != nil {
		return nil, "", err
	}
	f, err := s.repo.Open(resolved)
	if err != nil {
		return nil, "", err
	}
	return f, filepath.Base(resolved), nil
}

func (s *FileService) OpenForPreview(path string) (io.ReadCloser, string, error) {
	resolved, _, err := s.resolver.ResolveUserPath(path)
	if err != nil {
		return nil, "", err
	}
	f, err := s.repo.Open(resolved)
	if err != nil {
		return nil, "", err
	}
	contentType := mime.TypeByExtension(filepath.Ext(resolved))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return f, contentType, nil
}

func fileType(name string, isDir bool) string {
	if isDir {
		return "directory"
	}
	ext := strings.ToLower(filepath.Ext(name))
	if ext == "" {
		return "file"
	}
	contentType := mime.TypeByExtension(ext)
	if contentType == "" {
		return "file"
	}
	if strings.HasPrefix(contentType, "text/") {
		return "text"
	}
	if strings.HasPrefix(contentType, "image/") {
		return "image"
	}
	if contentType == "application/pdf" {
		return "pdf"
	}
	if strings.HasPrefix(contentType, "video/") {
		return "video"
	}
	if strings.HasPrefix(contentType, "audio/") {
		return "audio"
	}
	if contentType == "application/octet-stream" {
		return "file"
	}
	if strings.Contains(contentType, "json") || strings.Contains(contentType, "xml") {
		return "text"
	}
	return "file"
}

func IsPreviewable(contentType string) bool {
	return strings.HasPrefix(contentType, "image/") || strings.HasPrefix(contentType, "text/") || contentType == "application/pdf"
}

func DetectContentType(filename string, sample []byte) string {
	if byExt := mime.TypeByExtension(strings.ToLower(filepath.Ext(filename))); byExt != "" {
		return byExt
	}
	return http.DetectContentType(sample)
}
