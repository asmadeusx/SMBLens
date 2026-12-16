package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/user"
	"strconv"
	"strings"
	"time"

	"smblens/internal/journal"
	"smblens/internal/netapi"
	"smblens/internal/smb"
	"smblens/internal/store"
	"smblens/internal/updater"
	"smblens/internal/version"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx        context.Context
	journalErr error
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	store.Init()
	if err := journal.InitDB(); err != nil {
		a.journalErr = err
		fmt.Fprintf(os.Stderr, "journal init error: %v\n", err)
		return
	}
	if _, err := journal.Purge(store.Load().RetentionDays); err != nil {
		fmt.Fprintf(os.Stderr, "journal purge error: %v\n", err)
	}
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
	Closed       int           `json:"closed"`
	Failed       int           `json:"failed"`
	Skipped      int           `json:"skipped"`
	Results      []CloseResult `json:"results"`
	JournalError string        `json:"journal_error,omitempty"`
}

// ListFiles returns all open files from the specified server
func (a *App) ListFiles(server string) ([]FileRow, error) {
	files, err := netapi.EnumOpenFiles(server)
	if err != nil {
		return nil, err
	}

	// Client info is enrichment only: if sessions are unavailable,
	// the file list must still work (Client empty -> "—" in UI).
	clients, sessErr := netapi.ClientsByUser(server)
	if sessErr != nil {
		fmt.Fprintf(os.Stderr, "sessions enum error: %v\n", sessErr)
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
			Client: clients[strings.ToLower(f.User)],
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

	// Write to journal: closed/failed results + skipped items for a full audit trail
	locksByID := make(map[uint32]int, len(plan.Ready))
	for _, f := range plan.Ready {
		locksByID[f.Key.ID] = int(f.Locks)
	}
	journalItems := make([]journal.Item, 0, len(report.Results)+report.Skipped)
	for _, r := range report.Results {
		journalItems = append(journalItems, journal.Item{
			ID: r.ID, Path: r.Path, User: r.User,
			Locks: locksByID[r.ID], Status: r.Status, Error: r.Error,
		})
	}
	for _, k := range plan.Gone {
		journalItems = append(journalItems, journal.Item{ID: k.ID, Path: k.Path, User: k.User, Status: "skipped"})
	}
	for _, k := range plan.Stale {
		journalItems = append(journalItems, journal.Item{ID: k.ID, Path: k.Path, User: k.User, Status: "skipped"})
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
		report.JournalError = err.Error() // visible in the result modal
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
	if a.journalErr != nil {
		return nil, a.journalErr
	}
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

	result := make([]JournalEntry, 0, len(entries))
	for _, e := range entries {
		items := make([]JournalItem, 0, len(e.Items))
		for _, item := range e.Items {
			items = append(items, JournalItem{
				ID: item.ID, Path: item.Path, User: item.User,
				Locks: item.Locks, Status: item.Status, Error: item.Error,
			})
		}
		result = append(result, JournalEntry{
			Timestamp: e.Timestamp, Server: e.Server, Operator: e.Operator,
			Reason: e.Reason, Attempted: e.Attempted, Closed: e.Closed,
			Failed: e.Failed, Skipped: e.Skipped, Items: items,
		})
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

// ExportJSON shows a save dialog and writes the given rows as pretty JSON.
func (a *App) ExportJSON(rows []FileRow) (string, error) {
	if len(rows) == 0 {
		return "", nil
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export JSON",
		DefaultFilename: fmt.Sprintf("smblens_%s.json", time.Now().Format("2006-01-02_15-04")),
		Filters:         []runtime.FileFilter{{DisplayName: "JSON files", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	data, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal json: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return "", err
	}
	return path, nil
}

// GetRetentionDays returns the configured journal retention (0 = never purge).
func (a *App) GetRetentionDays() (int, error) {
	return store.Load().RetentionDays, nil
}

// SetRetentionDays updates retention and applies it immediately.
func (a *App) SetRetentionDays(days int) (int64, error) {
	s := store.Load()
	s.RetentionDays = days
	if err := store.Save(s); err != nil {
		return 0, err
	}
	return journal.Purge(days)
}

// ClearJournal removes all journal entries; returns deleted count.
func (a *App) ClearJournal() (int64, error) {
	return journal.Clear()
}

// CheckForUpdate queries GitHub for the newest release and returns the comparison.
// Any network / parse error is returned; frontend hides the badge in that case.
func (a *App) CheckForUpdate() (updater.Result, error) {
	return updater.Latest(version.Version)
}

// getOperator returns the current Windows username
func getOperator() string {
	u, err := user.Current()
	if err != nil {
		return "unknown"
	}
	return u.Username
}

// ExportJournalJSON shows a save dialog and writes journal entries as pretty JSON.
func (a *App) ExportJournalJSON(server string) (string, error) {
	entries, err := journal.ReadEntriesByServer(server, 0)
	if err != nil {
		return "", err
	}
	if len(entries) == 0 {
		return "", nil
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export Journal JSON",
		DefaultFilename: fmt.Sprintf("smblens_journal_%s.json", time.Now().Format("2006-01-02_15-04")),
		Filters:         []runtime.FileFilter{{DisplayName: "JSON files", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal json: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return "", err
	}
	return path, nil
}
