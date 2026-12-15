package netapi

import "fmt"

// Error carries the raw Win32 return code; localization happens in the UI layer.
type Error struct {
	Op   string
	Code uint32
}

func (e *Error) Error() string { return fmt.Sprintf("%s failed: win32 code %d", e.Op, e.Code) }
