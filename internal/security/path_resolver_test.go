package security

import (
	"path/filepath"
	"testing"
)

func TestResolveUserPath_ValidPaths(t *testing.T) {
	root := t.TempDir()
	resolver, err := NewPathResolver(root, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cases := []string{"/", "/images/file.png", "/docs/report.pdf"}
	for _, tc := range cases {
		resolved, _, err := resolver.ResolveUserPath(tc)
		if err != nil {
			t.Fatalf("expected valid path %q, got error %v", tc, err)
		}
		if !isSubPath(root, resolved) {
			t.Fatalf("expected resolved path inside root: %s", resolved)
		}
	}
}

func TestResolveUserPath_InvalidPaths(t *testing.T) {
	root := t.TempDir()
	resolver, err := NewPathResolver(root, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cases := []string{"../../etc/passwd", "/etc/shadow", `C:\\Windows\\`}
	for _, tc := range cases {
		if _, _, err := resolver.ResolveUserPath(tc); err == nil {
			t.Fatalf("expected invalid path %q to fail", tc)
		}
	}
}

func TestResolveUserPath_HiddenBlocked(t *testing.T) {
	root := t.TempDir()
	resolver, err := NewPathResolver(root, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, _, err := resolver.ResolveUserPath("/.git/config"); err == nil {
		t.Fatalf("expected hidden path to fail")
	}
}

func TestResolveUserPath_HiddenAllowed(t *testing.T) {
	root := t.TempDir()
	resolver, err := NewPathResolver(root, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	resolved, _, err := resolver.ResolveUserPath("/.git/config")
	if err != nil {
		t.Fatalf("expected hidden path allowed: %v", err)
	}
	if filepath.Dir(resolved) == "" {
		t.Fatalf("expected non-empty resolved path")
	}
}
