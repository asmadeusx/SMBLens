package main

import (
	"context"

	"smblens/internal/netapi"
	"smblens/internal/smb"
	"smblens/internal/version"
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

// FileKeyJSON is the JSON-safe counterpart of smb.FileKey for frontend bindings.
type FileKeyJSON struct {
	ID   uint32 `json:"id"`
	Path string `json:"path"`
	User string `json:"user"`
}

// CloseResult represents the outcome of a single close attempt
type CloseResult struct {
	ID      uint32 `json:"id"`
	Path    string `json:"path"`
	User    string `json:"user"`
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
	Status  string `json:"status"` // "closed" | "failed"
}

// CloseReport represents the overall result of a close operation
type CloseReport struct {
	Closed  int           `json:"closed"`
	Failed  int           `json:"failed"`
	Skipped int           `json:"skipped"`
	Results []CloseResult `json:"results"`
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

// CloseFiles closes selected files with revalidation against a fresh snapshot.
// Takes JSON-safe keys from the frontend, converts to smb.FileKey internally.
func (a *App) CloseFiles(server string, keys []FileKeyJSON) (CloseReport, error) {
	report := CloseReport{}

	smbKeys := make([]smb.FileKey, len(keys))
	for i, k := range keys {
		smbKeys[i] = smb.FileKey{
			ID:   k.ID,
			Path: k.Path,
			User: k.User,
		}
	}

	plan, err := smb.BuildPlan(a.ctx, server, smbKeys)
	if err != nil {
		return report, err
	}

	results := smb.ExecutePlan(a.ctx, server, plan)

	for _, r := range results {
		cr := CloseResult{
			ID:   r.Key.ID,
			Path: r.Key.Path,
			User: r.Key.User,
		}
		if r.Err == nil {
			cr.Success = true
			cr.Status = "closed"
			report.Closed++
		} else {
			cr.Success = false
			cr.Error = r.Err.Error()
			cr.Status = "failed"
			report.Failed++
		}
		report.Results = append(report.Results, cr)
	}

	// Gone + Stale were revalidated out and never executed
	report.Skipped = len(plan.Gone) + len(plan.Stale)

	return report, nil
}

// GetVersion returns the current application version.
func (a *App) GetVersion() string {
	return version.Version
}
