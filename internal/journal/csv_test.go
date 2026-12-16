package journal

import (
	"strings"
	"testing"
	"time"
)

func TestCSVBytesBOMAndRows(t *testing.T) {
	entries := []Entry{{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Server:    "srv", Operator: `DOM\User`, Reason: `a,b`,
		Attempted: 1, Closed: 1,
		Items: []Item{{ID: 7, Path: `C:\x "q".txt`, User: "u", Status: "closed"}},
	}}
	data := CSVBytes(entries)
	if !strings.HasPrefix(string(data), "\xEF\xBB\xBF") {
		t.Fatal("missing UTF-8 BOM")
	}
	s := string(data)
	if !strings.Contains(s, `"a,b"`) {
		t.Fatal("reason with comma not quoted")
	}
	if !strings.Contains(s, `"C:\x ""q"".txt"`) {
		t.Fatal("path with quotes not escaped")
	}
}
