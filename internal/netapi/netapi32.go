//go:build windows

package netapi

import "golang.org/x/sys/windows"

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
	if server == "" {
		return nil, nil
	}
	return windows.UTF16PtrFromString(`\\` + server)
}
