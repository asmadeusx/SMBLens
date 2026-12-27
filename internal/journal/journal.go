package journal

import (
	"bufio"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// Entry represents a single journal record
type Entry struct {
	Timestamp string `json:"ts"`
	Server    string `json:"server"`
	Operator  string `json:"operator"`
	Reason    string `json:"reason,omitempty"`
	Attempted int    `json:"attempted"`
	Closed    int    `json:"closed"`
	Failed    int    `json:"failed"`
	Skipped   int    `json:"skipped"`
	Items     []Item `json:"items"`
}

// Item represents a single file close attempt
type Item struct {
	ID         uint32 `json:"id"`
	Path       string `json:"path"`
	User       string `json:"user"`
	Locks      int    `json:"locks"`
	Status     string `json:"status"` // "closed" | "failed" | "skipped"
	Error      string `json:"error,omitempty"`
	SkipReason string `json:"skip_reason,omitempty"` // "gone" | "stale" | "canceled"
}

// Stats represents journal statistics
type Stats struct {
	TotalOps     int `json:"total_ops"`
	TotalClosed  int `json:"total_closed"`
	TotalFailed  int `json:"total_failed"`
	TotalSkipped int `json:"total_skipped"`
}

var (
	db     *sql.DB
	dbPath string
)

const schema = `
CREATE TABLE IF NOT EXISTS journal_entries (
	id        INTEGER PRIMARY KEY AUTOINCREMENT,
	ts        TEXT    NOT NULL,
	server    TEXT    NOT NULL,
	operator  TEXT    NOT NULL,
	reason    TEXT    NOT NULL DEFAULT '',
	attempted INTEGER NOT NULL,
	closed    INTEGER NOT NULL,
	failed    INTEGER NOT NULL,
	skipped   INTEGER NOT NULL,
	items     TEXT    NOT NULL DEFAULT '[]'
);
CREATE INDEX IF NOT EXISTS idx_journal_server ON journal_entries(server);
CREATE INDEX IF NOT EXISTS idx_journal_ts ON journal_entries(ts);
CREATE TABLE IF NOT EXISTS journal_events (
	id      INTEGER PRIMARY KEY AUTOINCREMENT,
	ts      TEXT NOT NULL,
	operator TEXT NOT NULL,
	event   TEXT NOT NULL,
	details TEXT NOT NULL DEFAULT ''
);
`

// Purge deletes entries older than the given number of days.
// days <= 0 disables purging. ts is fixed-format RFC3339 UTC,
// so lexicographic comparison == chronological.
func Purge(days int) (int64, error) {
	if db == nil {
		return 0, fmt.Errorf("journal: not initialized")
	}
	if days <= 0 {
		return 0, nil
	}
	cutoff := time.Now().UTC().AddDate(0, 0, -days).Format(time.RFC3339)
	res, err := db.Exec(`DELETE FROM journal_entries WHERE ts < ?`, cutoff)
	if err != nil {
		return 0, fmt.Errorf("journal: purge: %w", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// Clear removes all journal entries; returns the deleted count.
// The clear action itself is recorded in journal_events (never wiped by Clear).
func Clear() (int64, error) {
	if db == nil {
		return 0, fmt.Errorf("journal: not initialized")
	}
	tx, err := db.Begin()
	if err != nil {
		return 0, fmt.Errorf("journal: clear: %w", err)
	}
	defer tx.Rollback()
	res, err := tx.Exec(`DELETE FROM journal_entries`)
	if err != nil {
		return 0, fmt.Errorf("journal: clear: %w", err)
	}
	n, _ := res.RowsAffected()
	if _, err := tx.Exec(
		`INSERT INTO journal_events (ts, operator, event, details) VALUES (?, ?, 'cleared', ?)`,
		time.Now().UTC().Format(time.RFC3339), CurrentOperator(), fmt.Sprintf("deleted=%d", n)); err != nil {
		return 0, fmt.Errorf("journal: clear audit: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("journal: clear: %w", err)
	}
	return n, nil
}

// GetPath returns the active database file path (empty until InitDB succeeds).
func GetPath() string { return dbPath }

// InitDB opens (or creates) the SQLite journal next to SMBLens.exe.
// Falls back to %LOCALAPPDATA%\SMBLens only if the exe folder is unusable
// (e.g. read-only media). On first run it imports the legacy journal.jsonl.
func InitDB() error {
	var dirs []string
	if ex, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Dir(ex))
	}
	if la := os.Getenv("LOCALAPPDATA"); la != "" {
		dirs = append(dirs, filepath.Join(la, "SMBLens"))
	}
	if len(dirs) == 0 {
		dirs = append(dirs, os.TempDir())
	}

	var lastErr error
	for _, dir := range dirs {
		if err := openAt(dir); err != nil {
			lastErr = err
			continue
		}
		migrateLegacyJSONL()
		return nil
	}
	return fmt.Errorf("journal: init failed: %w", lastErr)
}

func openAt(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	p := filepath.Join(dir, "smblens_journal.db")
	d, err := sql.Open("sqlite", p)
	if err != nil {
		return err
	}
	// Single connection per process; CLI and GUI may still share the file,
	// so wait for locks instead of failing immediately.
	d.SetMaxOpenConns(1)
	if _, err := d.Exec(`PRAGMA busy_timeout=5000;`); err != nil {
		d.Close()
		return err
	}
	if _, err := d.Exec(`PRAGMA journal_mode=WAL;`); err != nil {
		d.Close()
		return err
	}
	if _, err := d.Exec(`PRAGMA synchronous=FULL;`); err != nil {
		d.Close()
		return err
	}
	if _, err := d.Exec(schema); err != nil {
		d.Close()
		return err
	}
	db, dbPath = d, p
	return nil
}

// Close checkpoints WAL and closes the database (call on app shutdown).
func Close() {
	if db != nil {
		db.Close()
		db = nil
	}
}

// Append adds one operation record. A single INSERT is atomic;
// WAL + synchronous=FULL guarantees it is on disk when Append returns.
func Append(entry Entry) error {
	if db == nil {
		return fmt.Errorf("journal: not initialized")
	}
	entry.Timestamp = time.Now().UTC().Format(time.RFC3339)
	if entry.Items == nil {
		entry.Items = []Item{}
	}
	itemsJSON, err := json.Marshal(entry.Items)
	if err != nil {
		return fmt.Errorf("journal: marshal items: %w", err)
	}
	_, err = db.Exec(
		`INSERT INTO journal_entries (ts, server, operator, reason, attempted, closed, failed, skipped, items)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		entry.Timestamp, entry.Server, entry.Operator, entry.Reason,
		entry.Attempted, entry.Closed, entry.Failed, entry.Skipped, string(itemsJSON))
	if err != nil {
		return fmt.Errorf("journal: insert: %w", err)
	}
	return nil
}

// ReadEntries returns the last N entries (newest first); limit <= 0 means all.
func ReadEntries(limit int) ([]Entry, error) { return queryEntries("", limit) }

// ReadEntriesByServer filters by server (case-insensitive); limit <= 0 means all.
func ReadEntriesByServer(server string, limit int) ([]Entry, error) {
	return queryEntries(server, limit)
}

func queryEntries(server string, limit int) ([]Entry, error) {
	if db == nil {
		return nil, fmt.Errorf("journal: not initialized")
	}
	q := `SELECT ts, server, operator, reason, attempted, closed, failed, skipped, items FROM journal_entries`
	var args []any
	if server != "" {
		q += ` WHERE server = ? COLLATE NOCASE`
		args = append(args, server)
	}
	q += ` ORDER BY id DESC`
	if limit > 0 {
		q += ` LIMIT ?`
		args = append(args, limit)
	}

	rows, err := db.Query(q, args...)
	if err != nil {
		return nil, fmt.Errorf("journal: query: %w", err)
	}
	defer rows.Close()

	entries := make([]Entry, 0)
	for rows.Next() {
		var e Entry
		var itemsJSON string
		if err := rows.Scan(&e.Timestamp, &e.Server, &e.Operator, &e.Reason,
			&e.Attempted, &e.Closed, &e.Failed, &e.Skipped, &itemsJSON); err != nil {
			return nil, fmt.Errorf("journal: scan: %w", err)
		}
		e.Items = []Item{}
		_ = json.Unmarshal([]byte(itemsJSON), &e.Items) // tolerate malformed items
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// GetStats returns aggregate counters over the whole journal.
func GetStats() (Stats, error) {
	if db == nil {
		return Stats{}, fmt.Errorf("journal: not initialized")
	}
	var s Stats
	err := db.QueryRow(`
		SELECT COUNT(*), COALESCE(SUM(closed),0), COALESCE(SUM(failed),0), COALESCE(SUM(skipped),0)
		FROM journal_entries`).Scan(&s.TotalOps, &s.TotalClosed, &s.TotalFailed, &s.TotalSkipped)
	if err != nil {
		return Stats{}, fmt.Errorf("journal: stats: %w", err)
	}
	return s, nil
}

// migrateLegacyJSONL imports %LOCALAPPDATA%\SMBLens\journal.jsonl once,
// into an empty database, then renames the old file to *.migrated (kept, not deleted).
func migrateLegacyJSONL() {
	la := os.Getenv("LOCALAPPDATA")
	if la == "" {
		return
	}
	old := filepath.Join(la, "SMBLens", "journal.jsonl")
	f, err := os.Open(old)
	if err != nil {
		return
	}
	var entries []Entry
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		var e Entry
		if json.Unmarshal(sc.Bytes(), &e) == nil {
			entries = append(entries, e)
		}
	}
	if err := sc.Err(); err != nil {
		f.Close()
		fmt.Fprintf(os.Stderr, "journal: legacy import aborted: %v\n", err)
		return // no partial import, no rename
	}
	f.Close() // close before rename (Windows)

	var n int64
	if err := db.QueryRow(`SELECT COUNT(*) FROM journal_entries`).Scan(&n); err != nil || n > 0 {
		return
	}
	tx, err := db.Begin()
	if err != nil {
		return
	}
	defer tx.Rollback()
	for _, e := range entries {
		if e.Timestamp == "" {
			e.Timestamp = time.Now().UTC().Format(time.RFC3339)
		}
		if e.Items == nil {
			e.Items = []Item{}
		}
		itemsJSON, _ := json.Marshal(e.Items)
		if _, err := tx.Exec(
			`INSERT INTO journal_entries (ts, server, operator, reason, attempted, closed, failed, skipped, items)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			e.Timestamp, e.Server, e.Operator, e.Reason,
			e.Attempted, e.Closed, e.Failed, e.Skipped, string(itemsJSON)); err != nil {
			return
		}
	}
	if tx.Commit() == nil {
		os.Rename(old, old+".migrated")
	}
}

// CurrentOperator returns the current OS username for audit records.
func CurrentOperator() string {
	u, err := user.Current()
	if err != nil {
		return "unknown"
	}
	return u.Username
}

// CSVLine builds one RFC-4180 CSV line.
func CSVLine(fields []string) string {
	out := make([]string, len(fields))
	for i, f := range fields {
		if strings.ContainsAny(f, ",\"\n\r") {
			f = `"` + strings.ReplaceAll(f, `"`, `""`) + `"`
		}
		out[i] = f
	}
	return strings.Join(out, ",") + "\r\n"
}

// CSVBytes renders entries as RFC-4180 CSV with UTF-8 BOM (Excel-friendly).
// One row per item; entries without items produce a single row with empty item columns.
func CSVBytes(entries []Entry) []byte {
	var b strings.Builder
	b.WriteString("\xEF\xBB\xBF")
	b.WriteString(CSVLine([]string{"Timestamp", "Server", "Operator", "Reason", "Attempted", "Closed", "Failed", "Skipped", "ItemID", "ItemPath", "ItemUser", "ItemLocks", "ItemStatus", "ItemError", "ItemSkipReason"}))
	for _, e := range entries {
		base := []string{e.Timestamp, e.Server, e.Operator, e.Reason,
			strconv.Itoa(e.Attempted), strconv.Itoa(e.Closed),
			strconv.Itoa(e.Failed), strconv.Itoa(e.Skipped)}
		if len(e.Items) == 0 {
			b.WriteString(CSVLine(append(base, "", "", "", "", "", "", "")))
			continue
		}
		for _, item := range e.Items {
			b.WriteString(CSVLine(append(base,
				strconv.FormatUint(uint64(item.ID), 10),
				item.Path, item.User,
				strconv.Itoa(item.Locks), item.Status, item.Error, item.SkipReason)))
		}
	}
	return []byte(b.String())
}

// JSONBytes renders entries as indented JSON.
func JSONBytes(entries []Entry) ([]byte, error) {
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("journal: marshal json: %w", err)
	}
	return append(data, '\n'), nil
}
