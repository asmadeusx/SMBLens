//go:build windows

package netapi

import "testing"

func TestServerPtr(t *testing.T) {
	ptr, err := serverPtr("")
	if err != nil || ptr != nil {
		t.Fatalf("empty server: ptr=%v err=%v", ptr, err)
	}
	ptr, err = serverPtr("  srv  ")
	if err != nil || ptr == nil {
		t.Fatalf("trimmed server: ptr=%v err=%v", ptr, err)
	}
	ptr, err = serverPtr(`\\srv`)
	if err != nil || ptr == nil {
		t.Fatalf("UNC server: ptr=%v err=%v", ptr, err)
	}
	for _, bad := range []string{`srv\share`, `\\`, `srv/share`} {
		if _, err := serverPtr(bad); err == nil {
			t.Fatalf("serverPtr(%q) expected error", bad)
		}
	}
}
