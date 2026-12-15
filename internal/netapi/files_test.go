//go:build windows && amd64

package netapi

import (
	"testing"
	"unsafe"
)

func TestFileInfo3Layout(t *testing.T) {
	var fi fileInfo3
	if got := unsafe.Sizeof(fi); got != 32 {
		t.Fatalf("sizeof fileInfo3 = %d, want 32", got)
	}
	if got := unsafe.Offsetof(fi.Pathname); got != 16 {
		t.Fatalf("offset Pathname = %d, want 16", got)
	}
	if got := unsafe.Offsetof(fi.Username); got != 24 {
		t.Fatalf("offset Username = %d, want 24", got)
	}
}
