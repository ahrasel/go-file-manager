package domain

import "time"

type FileEntry struct {
	Name         string    `json:"name"`
	Path         string    `json:"path"`
	IsDir        bool      `json:"isDir"`
	Size         int64     `json:"size"`
	Type         string    `json:"type"`
	LastModified time.Time `json:"lastModified"`
}

type ListResult struct {
	Items      []FileEntry `json:"items"`
	Path       string      `json:"path"`
	Page       int         `json:"page"`
	PageSize   int         `json:"pageSize"`
	TotalItems int         `json:"totalItems"`
}

type SearchResult struct {
	Items      []FileEntry `json:"items"`
	Path       string      `json:"path"`
	Query      string      `json:"query"`
	TotalItems int         `json:"totalItems"`
}

type RenameRequest struct {
	Path    string `json:"path"`
	NewName string `json:"newName"`
}

type MoveRequest struct {
	SourcePath      string `json:"sourcePath"`
	DestinationPath string `json:"destinationPath"`
}

type FolderRequest struct {
	Path string `json:"path"`
	Name string `json:"name"`
}
