package journal

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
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
	ID     uint32 `json:"id"`
	Path   string `json:"path"`
	User   string `json:"user"`
	Locks  int    `json:"locks"`
	Status string `json:"status"` // "closed", "failed", "skipped"
	Error  string `json:"error,omitempty"`
}

// Stats represents journal statistics
type Stats struct {
	TotalOps     int `json:"total_ops"`
	TotalClosed  int `json:"total_closed"`
	TotalFailed  int `json:"total_failed"`
	TotalSkipped int `json:"total_skipped"`
}

// GetPath returns the journal file path
func GetPath() string {
	appData := os.Getenv("LOCALAPPDATA")
	if appData == "" {
		appData = os.TempDir()
	}
	dir := filepath.Join(appData, "SMBLens")
	os.MkdirAll(dir, 0755)
	return filepath.Join(dir, "journal.jsonl")
}

// Append adds a new entry to the journal
func Append(entry Entry) error {
	entry.Timestamp = time.Now().UTC().Format(time.RFC3339)

	f, err := os.OpenFile(GetPath(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("open journal: %w", err)
	}
	defer f.Close()

	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("marshal entry: %w", err)
	}

	if _, err := f.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("write entry: %w", err)
	}

	return nil
}

// ReadEntries reads the last N entries from the journal
func ReadEntries(limit int) ([]Entry, error) {
	path := GetPath()
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []Entry{}, nil
		}
		return nil, fmt.Errorf("open journal: %w", err)
	}
	defer f.Close()

	var entries []Entry
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024) // 1MB buffer for large lines

	for scanner.Scan() {
		var entry Entry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			continue // skip malformed lines
		}
		entries = append(entries, entry)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read journal: %w", err)
	}

	// Return last N entries
	if limit > 0 && len(entries) > limit {
		entries = entries[len(entries)-limit:]
	}

	return entries, nil
}

// ReadEntriesByServer reads entries for a specific server
func ReadEntriesByServer(server string, limit int) ([]Entry, error) {
	all, err := ReadEntries(0)
	if err != nil {
		return nil, err
	}

	var filtered []Entry
	for _, e := range all {
		if e.Server == server {
			filtered = append(filtered, e)
		}
	}

	if limit > 0 && len(filtered) > limit {
		filtered = filtered[len(filtered)-limit:]
	}

	return filtered, nil
}

// GetStats returns journal statistics
func GetStats() (Stats, error) {
	entries, err := ReadEntries(0)
	if err != nil {
		return Stats{}, err
	}

	var stats Stats
	stats.TotalOps = len(entries)
	for _, e := range entries {
		stats.TotalClosed += e.Closed
		stats.TotalFailed += e.Failed
		stats.TotalSkipped += e.Skipped
	}

	return stats, nil
}
