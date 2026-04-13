package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	fsrepo "github.com/ahrasel/go-file-manager/internal/repository/fs"
	"github.com/ahrasel/go-file-manager/internal/security"
)

func buildService(t *testing.T) (*FileService, string) {
	t.Helper()
	root := t.TempDir()
	resolver, err := security.NewPathResolver(root, false)
	if err != nil {
		t.Fatalf("resolver error: %v", err)
	}
	repo := fsrepo.NewLocalRepository()
	return NewFileService(repo, resolver), root
}

func TestUploadAndList(t *testing.T) {
	svc, _ := buildService(t)
	if err := svc.Upload("/", "hello.txt", strings.NewReader("hello world")); err != nil {
		t.Fatalf("upload failed: %v", err)
	}

	result, err := svc.List("/", 1, 100)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(result.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(result.Items))
	}
	if result.Items[0].Name != "hello.txt" {
		t.Fatalf("unexpected file: %s", result.Items[0].Name)
	}
}

func TestDelete(t *testing.T) {
	svc, root := buildService(t)
	if err := os.WriteFile(filepath.Join(root, "delete-me.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("seed file failed: %v", err)
	}
	if err := svc.Delete("/delete-me.txt"); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "delete-me.txt")); !os.IsNotExist(err) {
		t.Fatalf("expected file removed")
	}
}

func TestMove(t *testing.T) {
	svc, root := buildService(t)
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("seed file failed: %v", err)
	}
	if err := svc.Move("/a.txt", "/folder/a.txt"); err != nil {
		t.Fatalf("move failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "folder", "a.txt")); err != nil {
		t.Fatalf("expected moved file: %v", err)
	}
}

func TestList_HiddenEntriesFilteredWhenDisabled(t *testing.T) {
	svc, root := buildService(t)
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte("secret"), 0o644); err != nil {
		t.Fatalf("seed hidden file failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "visible.txt"), []byte("ok"), 0o644); err != nil {
		t.Fatalf("seed visible file failed: %v", err)
	}

	result, err := svc.List("/", 1, 100)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(result.Items) != 1 || result.Items[0].Name != "visible.txt" {
		t.Fatalf("expected only visible item, got %+v", result.Items)
	}
}

func TestCreateFolder_BlocksHiddenWhenDisabled(t *testing.T) {
	svc, _ := buildService(t)
	err := svc.CreateFolder("/", ".hidden")
	if err == nil {
		t.Fatalf("expected hidden folder create to fail")
	}
}
