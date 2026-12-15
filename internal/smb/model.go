package smb

import "fmt"

// FileKey uniquely identifies an open file for revalidation.
// ID alone is insufficient: NetAPI reuses IDs after close.
type FileKey struct {
	ID   uint32
	Path string
	User string
}

func (k FileKey) String() string {
	return fmt.Sprintf("FileKey{%d, %q, %q}", k.ID, k.Path, k.User)
}

// OpenFile is the enriched SMB open-file record (post-UNC mapping in phase 3).
type OpenFile struct {
	Key         FileKey
	Permissions uint32
	Locks       uint32
}
