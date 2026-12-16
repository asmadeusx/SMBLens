//go:build windows

package netapi

import (
	"sort"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Session is a client session record from NetSessionEnum (level 10).
type Session struct {
	Client   string // client IP or hostname, without leading "\\"
	User     string
	Time     uint32 // seconds since session started
	IdleTime uint32 // seconds since last activity
}

// sessionInfo10 mirrors SESSION_INFO_10 on amd64: 8+8+4+4 = 24 bytes.
type sessionInfo10 struct {
	Cname    *uint16
	Username *uint16
	Time     uint32
	IdleTime uint32
}

// EnumSessions lists SMB sessions on server ("" = local), paging via resume handle.
func EnumSessions(server string) ([]Session, error) {
	srv, err := serverPtr(server)
	if err != nil {
		return nil, err
	}
	var out []Session
	var resume uintptr
	for {
		var buf *byte
		var read, total uint32
		r1, _, _ := procNetSessionEnum.Call(
			uintptr(unsafe.Pointer(srv)), 0, 0, 10,
			uintptr(unsafe.Pointer(&buf)), pageChunk,
			uintptr(unsafe.Pointer(&read)), uintptr(unsafe.Pointer(&total)),
			uintptr(unsafe.Pointer(&resume)))
		rc := uint32(r1)
		if rc != 0 && rc != errorMoreData {
			return nil, &Error{Op: "NetSessionEnum", Code: rc}
		}
		if buf != nil {
			size := unsafe.Sizeof(sessionInfo10{})
			for i := 0; i < int(read); i++ {
				si := (*sessionInfo10)(unsafe.Pointer(uintptr(unsafe.Pointer(buf)) + uintptr(i)*size))
				out = append(out, Session{
					Client:   strings.TrimPrefix(windows.UTF16PtrToString(si.Cname), `\\`),
					User:     windows.UTF16PtrToString(si.Username),
					Time:     si.Time,
					IdleTime: si.IdleTime,
				})
			}
			procNetApiBufferFree.Call(uintptr(unsafe.Pointer(buf)))
		}
		if rc != errorMoreData {
			break
		}
	}
	return out, nil
}

// ClientsByUser maps lowercase username -> joined unique client names (sorted).
func ClientsByUser(server string) (map[string]string, error) {
	sessions, err := EnumSessions(server)
	if err != nil {
		return nil, err
	}
	return joinClients(sessions), nil
}

// joinClients is the pure mapping logic (unit-testable).
func joinClients(sessions []Session) map[string]string {
	seen := make(map[string]map[string]bool)
	for _, s := range sessions {
		if s.Client == "" {
			continue
		}
		u := strings.ToLower(s.User)
		if seen[u] == nil {
			seen[u] = make(map[string]bool)
		}
		seen[u][s.Client] = true
	}
	out := make(map[string]string, len(seen))
	for u, set := range seen {
		names := make([]string, 0, len(set))
		for n := range set {
			names = append(names, n)
		}
		sort.Strings(names)
		out[u] = strings.Join(names, ", ")
	}
	return out
}
