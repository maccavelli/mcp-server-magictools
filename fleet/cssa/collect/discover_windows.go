//go:build windows

package collect

import (
	"io"
	"os"

	"golang.org/x/sys/windows"
)

// pointerShare is the share mode readPointerFile opens current.json with: read,
// write and delete, so a Discover read never refuses the collector's rename
// over the pointer (row K9). os.Open shares read and write only.
const pointerShare = windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE | windows.FILE_SHARE_DELETE

// openPointer opens the pointer at path for reading with every share mode.
func openPointer(path string) (*os.File, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ, pointerShare, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return os.NewFile(uintptr(h), path), nil
}

// readPointerFile reads the pointer at path with every share mode (row K9).
func readPointerFile(path string) ([]byte, error) {
	f, err := openPointer(path)
	if err != nil {
		return nil, err
	}
	defer func() { discard(f.Close()) }()
	return io.ReadAll(f)
}
