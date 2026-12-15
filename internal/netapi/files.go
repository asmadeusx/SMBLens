//go:build windows

package netapi

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// File is a raw open-file record as returned by NetFileEnum (level 3).
type File struct {
	ID          uint32
	Permissions uint32
	Locks       uint32
	Path        string
	User        string
}

// EnumOpenFiles reads all SMB open files from server ("" = local), paging via resume handle.
func EnumOpenFiles(server string) ([]File, error) {
	srv, err := serverPtr(server)
	if err != nil {
		return nil, err
	}
	var out []File
	var resume uintptr
	for {
		var buf *byte
		var read, total uint32
		r1, _, _ := procNetFileEnum.Call(
			uintptr(unsafe.Pointer(srv)), 0, 0, 3,
			uintptr(unsafe.Pointer(&buf)), pageChunk,
			uintptr(unsafe.Pointer(&read)), uintptr(unsafe.Pointer(&total)),
			uintptr(unsafe.Pointer(&resume)))
		rc := uint32(r1)
		if rc != 0 && rc != errorMoreData {
			return nil, &Error{Op: "NetFileEnum", Code: rc}
		}
		if buf != nil {
			size := unsafe.Sizeof(fileInfo3{})
			for i := 0; i < int(read); i++ {
				fi := (*fileInfo3)(unsafe.Pointer(uintptr(unsafe.Pointer(buf)) + uintptr(i)*size))
				out = append(out, File{
					ID:          fi.ID,
					Permissions: fi.Permissions,
					Locks:       fi.NumLocks,
					Path:        windows.UTF16PtrToString(fi.Pathname),
					User:        windows.UTF16PtrToString(fi.Username),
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

// CloseOpenFile forcibly closes an open file by ID on server ("" = local).
func CloseOpenFile(server string, fileID uint32) error {
	srv, err := serverPtr(server)
	if err != nil {
		return err
	}
	r1, _, _ := procNetFileClose.Call(uintptr(unsafe.Pointer(srv)), uintptr(fileID))
	if rc := uint32(r1); rc != 0 {
		return &Error{Op: "NetFileClose", Code: rc}
	}
	return nil
}
