//go:build windows

package netapi

// fileInfo3 mirrors FILE_INFO_3 on amd64: 4+4+4 +4(pad) +8 +8 = 32 bytes.
type fileInfo3 struct {
	ID          uint32
	Permissions uint32
	NumLocks    uint32
	_           uint32
	Pathname    *uint16
	Username    *uint16
}

const (
	PermRead   = 0x1
	PermWrite  = 0x2
	PermCreate = 0x4
)
