package security

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var windowsDrivePattern = regexp.MustCompile(`^[a-zA-Z]:`)

var blockedUnixTopLevel = map[string]struct{}{
	"bin": {}, "boot": {}, "dev": {}, "etc": {}, "home": {}, "lib": {}, "lib64": {},
	"media": {}, "mnt": {}, "opt": {}, "proc": {}, "root": {}, "run": {}, "sbin": {},
	"srv": {}, "sys": {}, "tmp": {}, "usr": {}, "var": {},
}

type PathResolver struct {
	rootPath         string
	allowHiddenFiles bool
}

func NewPathResolver(rootPath string, allowHiddenFiles bool) (*PathResolver, error) {
	absRoot, err := filepath.Abs(rootPath)
	if err != nil {
		return nil, fmt.Errorf("resolve root path: %w", err)
	}
	absRoot = filepath.Clean(absRoot)
	if absRoot == "." || absRoot == string(filepath.Separator) {
		return nil, fmt.Errorf("invalid ROOT_PATH")
	}

	if err := os.MkdirAll(absRoot, 0o755); err != nil {
		return nil, fmt.Errorf("create root path: %w", err)
	}

	return &PathResolver{rootPath: absRoot, allowHiddenFiles: allowHiddenFiles}, nil
}

func (p *PathResolver) RootPath() string {
	return p.rootPath
}

func (p *PathResolver) AllowHiddenFiles() bool {
	return p.allowHiddenFiles
}

func (p *PathResolver) ResolveUserPath(userPath string) (string, string, error) {
	relPath, err := p.normalizeUserPath(userPath)
	if err != nil {
		return "", "", err
	}

	resolved := filepath.Clean(filepath.Join(p.rootPath, relPath))
	if !isSubPath(p.rootPath, resolved) {
		return "", "", fmt.Errorf("forbidden path")
	}

	if err := p.rejectSymlinkPath(resolved); err != nil {
		return "", "", err
	}

	return resolved, toAPIPath(relPath), nil
}

func (p *PathResolver) normalizeUserPath(userPath string) (string, error) {
	original := strings.TrimSpace(userPath)
	trimmed := original
	if trimmed == "" {
		trimmed = "/"
	}

	if windowsDrivePattern.MatchString(trimmed) {
		return "", fmt.Errorf("windows drive paths are not allowed")
	}
	if strings.Contains(trimmed, "\\") {
		return "", fmt.Errorf("backslash paths are not allowed")
	}
	if hasTraversalSegment(trimmed) {
		return "", fmt.Errorf("path traversal is not allowed")
	}

	if strings.HasPrefix(original, "/") {
		first := firstSegment(original)
		if _, blocked := blockedUnixTopLevel[first]; blocked {
			return "", fmt.Errorf("absolute unix system paths are not allowed")
		}
	}

	clean := filepath.Clean("/" + trimmed)
	rel := strings.TrimPrefix(filepath.ToSlash(clean), "/")

	if rel == "." {
		rel = ""
	}

	if !p.allowHiddenFiles && containsHiddenSegment(rel) {
		return "", fmt.Errorf("hidden files are not allowed")
	}

	return rel, nil
}

func hasTraversalSegment(p string) bool {
	parts := strings.Split(strings.ReplaceAll(p, "\\", "/"), "/")
	for _, part := range parts {
		if part == ".." {
			return true
		}
	}
	return false
}

func firstSegment(p string) string {
	parts := strings.Split(strings.TrimPrefix(strings.ReplaceAll(p, "\\", "/"), "/"), "/")
	if len(parts) == 0 {
		return ""
	}
	return parts[0]
}

func (p *PathResolver) rejectSymlinkPath(absPath string) error {
	if !isSubPath(p.rootPath, absPath) {
		return fmt.Errorf("forbidden path")
	}

	rel, err := filepath.Rel(p.rootPath, absPath)
	if err != nil {
		return fmt.Errorf("resolve relative path: %w", err)
	}
	if rel == "." {
		return nil
	}

	parts := strings.Split(filepath.ToSlash(rel), "/")
	current := p.rootPath
	for _, part := range parts {
		if part == "" || part == "." {
			continue
		}
		current = filepath.Join(current, part)
		info, lerr := os.Lstat(current)
		if lerr != nil {
			if os.IsNotExist(lerr) {
				return nil
			}
			return fmt.Errorf("stat path: %w", lerr)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlinks are not allowed")
		}
	}
	return nil
}

func containsHiddenSegment(relPath string) bool {
	if relPath == "" {
		return false
	}
	parts := strings.Split(filepath.ToSlash(relPath), "/")
	for _, part := range parts {
		if strings.HasPrefix(part, ".") && part != "." && part != ".." {
			return true
		}
	}
	return false
}

func isSubPath(root, target string) bool {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	rel = filepath.ToSlash(rel)
	return rel == "." || (!strings.HasPrefix(rel, "../") && rel != "..")
}

func toAPIPath(relPath string) string {
	if relPath == "" {
		return "/"
	}
	return "/" + filepath.ToSlash(relPath)
}
