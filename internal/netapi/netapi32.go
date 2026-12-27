//go:build windows

package netapi

import (
	"fmt"
	"strings"

	"golang.org/x/sys/windows"
)

var (
	dll                  = windows.NewLazySystemDLL("netapi32.dll")
	procNetFileEnum      = dll.NewProc("NetFileEnum")
	procNetFileClose     = dll.NewProc("NetFileClose")
	procNetApiBufferFree = dll.NewProc("NetApiBufferFree")
	procNetSessionEnum   = dll.NewProc("NetSessionEnum")
)

const (
	errorMoreData = 234
	pageChunk     = 64 * 1024
)

func serverPtr(server string) (*uint16, error) {
	raw := strings.TrimSpace(server)
	if raw == "" {
		return nil, nil
	}
	s := strings.TrimLeft(raw, `\`)
	if s == "" || strings.ContainsAny(s, `\/`) {
		return nil, fmt.Errorf("netapi: invalid server name %q", server)
	}
	return windows.UTF16PtrFromString(`\\` + s)
}
