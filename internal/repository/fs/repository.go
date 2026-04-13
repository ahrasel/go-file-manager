package fs

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

type Repository interface {
	ReadDir(path string) ([]fs.DirEntry, error)
	Stat(path string) (os.FileInfo, error)
	Mkdir(path string) error
	RemoveAll(path string) error
	Rename(oldPath, newPath string) error
	Open(path string) (*os.File, error)
	Create(path string) (*os.File, error)
	MkdirAll(path string) error
}

type LocalRepository struct{}

func NewLocalRepository() *LocalRepository {
	return &LocalRepository{}
}

func (r *LocalRepository) ReadDir(path string) ([]fs.DirEntry, error) {
	return os.ReadDir(path)
}

func (r *LocalRepository) Stat(path string) (os.FileInfo, error) {
	return os.Stat(path)
}

func (r *LocalRepository) Mkdir(path string) error {
	return os.Mkdir(path, 0o755)
}

func (r *LocalRepository) RemoveAll(path string) error {
	return os.RemoveAll(path)
}

func (r *LocalRepository) Rename(oldPath, newPath string) error {
	return os.Rename(oldPath, newPath)
}

func (r *LocalRepository) Open(path string) (*os.File, error) {
	return os.Open(path)
}

func (r *LocalRepository) Create(path string) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	return os.Create(path)
}

func (r *LocalRepository) MkdirAll(path string) error {
	return os.MkdirAll(path, 0o755)
}

func CopyStream(dst io.Writer, src io.Reader) (int64, error) {
	return io.Copy(dst, src)
}
