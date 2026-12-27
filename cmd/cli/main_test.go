package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMatchRow(t *testing.T) {
	row := fileRow{ID: 1, Path: `C:\Share\Report.xlsx`, User: `DOM\Ivanov`, Locks: 2}
	cases := []struct {
		name   string
		user   string
		path   string
		locked bool
		want   bool
	}{
		{"all", "", "", false, true},
		{"user_match_case", "ivanov", "", false, true},
		{"user_miss", "petrov", "", false, false},
		{"path_match_case", "", "report", false, true},
		{"path_miss", "", "*.doc", false, false},
		{"locked_true", "", "", true, true},
		{"user_and_path", "IVANOV", `share\report`, false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := matchRow(row, c.user, c.path, c.locked); got != c.want {
				t.Fatalf("matchRow = %v, want %v", got, c.want)
			}
		})
	}
	noLocks := fileRow{ID: 2, Path: `C:\x.txt`, User: "u", Locks: 0}
	if matchRow(noLocks, "", "", true) {
		t.Fatal("locked filter should exclude rows without locks")
	}
}

func TestWriteOutFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.txt")
	if err := writeOut([]byte("payload"), path); err != nil {
		t.Fatalf("writeOut: %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "payload" {
		t.Fatalf("read back = %q, %v", got, err)
	}
}
