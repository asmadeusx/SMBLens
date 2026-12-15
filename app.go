package main

import (
	"context"

	"smblens/internal/netapi"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// FileRow represents an open file for the frontend
type FileRow struct {
	ID     uint32 `json:"id"`
	Path   string `json:"path"`
	User   string `json:"user"`
	Client string `json:"client"`
	Mode   string `json:"mode"`
	Locks  int    `json:"locks"`
}

// FileKeyJSON represents a file key from frontend (JSON-safe)
type FileKeyJSON struct {
	ID   uint32 `json:"id"`
	Path string `json:"path"`
	User string `json:"user"`
}

// ListFiles returns all open files from the specified server
func (a *App) ListFiles(server string) ([]FileRow, error) {
	files, err := netapi.EnumOpenFiles(server)
	if err != nil {
		return nil, err
	}

	rows := make([]FileRow, len(files))
	for i, f := range files {
		mode := "Read"
		if f.Permissions&netapi.PermWrite != 0 {
			mode = "Write+Read"
		}
		rows[i] = FileRow{
			ID:     f.ID,
			Path:   f.Path,
			User:   f.User,
			Client: "Windows", // default until sessions layer
			Mode:   mode,
			Locks:  int(f.Locks),
		}
	}
	return rows, nil
}
