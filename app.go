package main

import (
	"context"
	"fmt"
	"os"
	"os/user"
	"strconv"
	"strings"
	"time"

	"smblens/internal/journal"
	"smblens/internal/netapi"
	"smblens/internal/smb"
	"smblens/internal/version"

	"github.com/wailsapp/wails/v2/pkg/runtime"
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

// CloseFiles closes selected files with revalidation and logs to journal
func (a *App) CloseFiles(server string, keys []FileKeyJSON, reason string) (CloseReport, error) {
	report := CloseReport{Results: []CloseResult{}}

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

	report.Skipped = len(plan.Gone) + len(plan.Stale)

	// Write to journal
	journalItems := make([]journal.Item, len(report.Results))
	for i, r := range report.Results {
		journalItems[i] = journal.Item{
			ID:     r.ID,
			Path:   r.Path,
			User:   r.User,
			Status: r.Status,
			Error:  r.Error,
		}
	}

	journalEntry := journal.Entry{
		Server:    server,
		Operator:  getOperator(),
		Reason:    reason,
		Attempted: len(keys),
		Closed:    report.Closed,
		Failed:    report.Failed,
		Skipped:   report.Skipped,
		Items:     journalItems,
	}

	if err := journal.Append(journalEntry); err != nil {
		// Log error but don't fail the close operation
		fmt.Fprintf(os.Stderr, "journal append error: %v\n", err)
	}

	return report, nil
}

// GetVersion returns the current application version.
func (a *App) GetVersion() string {
	return version.Version
}

// ExportCSV shows a save dialog and writes the given rows as UTF-8 CSV (with BOM for Excel).
// Returns the saved path, or "" if the user cancelled.
func (a *App) ExportCSV(rows []FileRow) (string, error) {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export CSV",
		DefaultFilename: fmt.Sprintf("smblens_%s.csv", time.Now().Format("2006-01-02_15-04")),
		Filters:         []runtime.FileFilter{{DisplayName: "CSV files", Pattern: "*.csv"}},
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil // cancelled
	}

	var b strings.Builder
	b.WriteString("\xEF\xBB\xBF") // UTF-8 BOM for Excel
	b.WriteString(csvJoin([]string{"Path", "User", "Client", "Mode", "Locks", "ID"}))
	for _, r := range rows {
		b.WriteString(csvJoin([]string{r.Path, r.User, r.Client, r.Mode, strconv.Itoa(r.Locks), strconv.FormatUint(uint64(r.ID), 10)}))
	}
	if err := os.WriteFile(path, []byte(b.String()), 0644); err != nil {
		return "", err
	}
	return path, nil
}

// csvJoin builds one RFC-4180 CSV line.
func csvJoin(fields []string) string {
	out := make([]string, len(fields))
	for i, f := range fields {
		if strings.ContainsAny(f, ",\"\n\r") {
			f = `"` + strings.ReplaceAll(f, `"`, `""`) + `"`
		}
		out[i] = f
	}
	return strings.Join(out, ",") + "\r\n"
}

// JournalEntry is the frontend-safe counterpart of journal.Entry
type JournalEntry struct {
	Timestamp string        `json:"ts"`
	Server    string        `json:"server"`
	Operator  string        `json:"operator"`
	Reason    string        `json:"reason,omitempty"`
	Attempted int           `json:"attempted"`
	Closed    int           `json:"closed"`
	Failed    int           `json:"failed"`
	Skipped   int           `json:"skipped"`
	Items     []JournalItem `json:"items"`
}

// JournalItem is the frontend-safe counterpart of journal.Item
type JournalItem struct {
	ID     uint32 `json:"id"`
	Path   string `json:"path"`
	User   string `json:"user"`
	Locks  int    `json:"locks"`
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

// JournalStats is the frontend-safe counterpart of journal.Stats
type JournalStats struct {
	TotalOps     int `json:"total_ops"`
	TotalClosed  int `json:"total_closed"`
	TotalFailed  int `json:"total_failed"`
	TotalSkipped int `json:"total_skipped"`
}

// GetJournalEntries returns the last N journal entries, optionally filtered by server
func (a *App) GetJournalEntries(server string, limit int) ([]JournalEntry, error) {
	var entries []journal.Entry
	var err error

	if server != "" {
		entries, err = journal.ReadEntriesByServer(server, limit)
	} else {
		entries, err = journal.ReadEntries(limit)
	}

	if err != nil {
		return nil, err
	}

	result := make([]JournalEntry, len(entries))
	for i, e := range entries {
		items := make([]JournalItem, 0, len(e.Items))
		for j, item := range e.Items {
			items[j] = JournalItem{
				ID:     item.ID,
				Path:   item.Path,
				User:   item.User,
				Locks:  item.Locks,
				Status: item.Status,
				Error:  item.Error,
			}
		}
		result[i] = JournalEntry{
			Timestamp: e.Timestamp,
			Server:    e.Server,
			Operator:  e.Operator,
			Reason:    e.Reason,
			Attempted: e.Attempted,
			Closed:    e.Closed,
			Failed:    e.Failed,
			Skipped:   e.Skipped,
			Items:     items,
		}
	}

	return result, nil
}

// GetJournalStats returns journal statistics
func (a *App) GetJournalStats() (JournalStats, error) {
	stats, err := journal.GetStats()
	if err != nil {
		return JournalStats{}, err
	}
	return JournalStats{
		TotalOps:     stats.TotalOps,
		TotalClosed:  stats.TotalClosed,
		TotalFailed:  stats.TotalFailed,
		TotalSkipped: stats.TotalSkipped,
	}, nil
}

// ExportJournalCSV shows a save dialog and writes journal entries as CSV.
func (a *App) ExportJournalCSV(server string) (string, error) {
	entries, err := journal.ReadEntriesByServer(server, 0)
	if err != nil {
		return "", err
	}
	if len(entries) == 0 {
		return "", nil
	}

	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export Journal CSV",
		DefaultFilename: fmt.Sprintf("smblens_journal_%s.csv", time.Now().Format("2006-01-02_15-04")),
		Filters:         []runtime.FileFilter{{DisplayName: "CSV files", Pattern: "*.csv"}},
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil
	}

	var b strings.Builder
	b.WriteString("\xEF\xBB\xBF") // UTF-8 BOM
	b.WriteString(csvJoin([]string{"Timestamp", "Server", "Operator", "Reason", "Attempted", "Closed", "Failed", "Skipped", "ItemID", "ItemPath", "ItemUser", "ItemLocks", "ItemStatus", "ItemError"}))

	for _, e := range entries {
		base := []string{e.Timestamp, e.Server, e.Operator, e.Reason,
			strconv.Itoa(e.Attempted), strconv.Itoa(e.Closed),
			strconv.Itoa(e.Failed), strconv.Itoa(e.Skipped)}
		if len(e.Items) == 0 {
			row := append(base, "", "", "", "", "", "")
			b.WriteString(csvJoin(row))
		} else {
			for _, item := range e.Items {
				row := append(base,
					strconv.FormatUint(uint64(item.ID), 10),
					item.Path, item.User,
					strconv.Itoa(item.Locks), item.Status, item.Error)
				b.WriteString(csvJoin(row))
			}
		}
	}

	if err := os.WriteFile(path, []byte(b.String()), 0644); err != nil {
		return "", err
	}
	return path, nil
}

// getOperator returns the current Windows username
func getOperator() string {
	u, err := user.Current()
	if err != nil {
		return "unknown"
	}
	return u.Username
}
