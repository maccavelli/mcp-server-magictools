//go:build windows

package collect

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

// privateSDDL is a protected DACL granting full access to the current user
// only: no inherited entry and no other trustee (section 7; row A20).
func privateSDDL() (string, error) {
	tok := windows.GetCurrentProcessToken()
	u, err := tok.GetTokenUser()
	if err != nil {
		return "", err
	}
	return "D:P(A;;FA;;;" + u.User.Sid.String() + ")", nil
}

// privateAttributes is the security attributes of privateSDDL.
func privateAttributes() (*windows.SecurityAttributes, error) {
	sddl, err := privateSDDL()
	if err != nil {
		return nil, err
	}
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return nil, err
	}
	sa := &windows.SecurityAttributes{SecurityDescriptor: sd}
	sa.Length = uint32(unsafe.Sizeof(*sa))
	return sa, nil
}

// checkPrivateDACL fails unless path's DACL is protected (it inherits no
// entry) and holds exactly one entry, an allow entry for the current user:
// the DACL privateSDDL gives (row A20, record pass 34).
func checkPrivateDACL(path string) error {
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	ctl, _, err := sd.Control()
	if err != nil {
		return err
	}
	if ctl&windows.SE_DACL_PROTECTED == 0 {
		return fmt.Errorf("%s's DACL inherits entries", path)
	}
	acl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	if acl == nil || acl.AceCount != 1 {
		return fmt.Errorf("%s's DACL is not one entry", path)
	}
	var ace *windows.ACCESS_ALLOWED_ACE
	if err := windows.GetAce(acl, 0, &ace); err != nil {
		return err
	}
	if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE {
		return fmt.Errorf("%s's DACL entry does not allow", path)
	}
	u, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return err
	}
	sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart)) //nolint:gosec // G103: the ACE's SID begins at SidStart (ACCESS_ALLOWED_ACE's layout)
	if !sid.Equals(u.User.Sid) {
		return fmt.Errorf("%s's DACL entry is another user's", path)
	}
	return nil
}

// ensureRunDir makes the run directory with the user-private DACL, or checks
// the one that exists: a directory, not a reparse point, whose DACL is the
// user-private one. One that is not fails closed; its DACL is never changed
// (row A20).
func ensureRunDir(dir string) error {
	sa, err := privateAttributes()
	if err != nil {
		return err
	}
	p, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	if err := windows.CreateDirectory(p, sa); err != nil && !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return err
	}
	fi, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !fi.IsDir() || fi.Mode()&fs.ModeSymlink != 0 {
		return fmt.Errorf("%s is not a directory", dir)
	}
	return checkPrivateDACL(dir)
}

// retryableRename reports a rename refused because a reader holds the target
// open without FILE_SHARE_DELETE (row A22): a sharing violation or access
// denied, as HFSC's retryableRemove treats a refused delete.
func retryableRename(err error) bool {
	return errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_ACCESS_DENIED)
}

// renameInfoClass is the information class posixRename passes to
// SetFileInformationByHandle: FileRenameInfoEx. A test sets a class the OS
// does not know, so the refusal an older Windows gives is seen natively.
var renameInfoClass uint32 = windows.FileRenameInfoEx

// fileRenameInfo is winbase.h's FILE_RENAME_INFO with its Flags union member;
// FileName is the first UTF-16 unit of a name that runs past the struct.
type fileRenameInfo struct {
	Flags          uint32
	RootDirectory  windows.Handle
	FileNameLength uint32
	FileName       [1]uint16
}

// posixRenameFlags are FILE_RENAME_FLAG_REPLACE_IF_EXISTS and
// FILE_RENAME_FLAG_POSIX_SEMANTICS (0x1 and 0x2 in winbase.h), which x/sys
// names by their NT equivalents of the same values.
const posixRenameFlags = windows.FILE_RENAME_REPLACE_IF_EXISTS | windows.FILE_RENAME_POSIX_SEMANTICS

// posixRenameRefused reports a refusal of FileRenameInfoEx or of POSIX
// semantics themselves, not of this rename: an OS without the class
// (ERROR_INVALID_PARAMETER), or a file system without POSIX semantics such as
// FAT (ERROR_NOT_SUPPORTED, ERROR_INVALID_FUNCTION).
func posixRenameRefused(err error) bool {
	return errors.Is(err, windows.ERROR_INVALID_PARAMETER) || errors.Is(err, windows.ERROR_NOT_SUPPORTED) ||
		errors.Is(err, windows.ERROR_INVALID_FUNCTION)
}

// replaceFile renames tmp over final (row K9, 2026-12-27): with POSIX
// semantics, so a reader holding final open with FILE_SHARE_DELETE, as
// Discover does, does not refuse it. When the OS or the file system refuses
// POSIX semantics, fellBack is told and the plain rename (MoveFileEx) is
// tried, which such a reader refuses; renamePointer's bounded retry then
// applies as before the ruling.
func replaceFile(tmp, final string, fellBack func()) error {
	err := posixRename(tmp, final)
	if err == nil || !posixRenameRefused(err) {
		return err
	}
	if fellBack != nil {
		fellBack()
	}
	return os.Rename(tmp, final)
}

// posixRename opens tmp for delete access and renames it over final with
// SetFileInformationByHandle, FileRenameInfoEx and posixRenameFlags.
func posixRename(tmp, final string) error {
	fail := func(err error) error { return &os.LinkError{Op: "rename", Old: tmp, New: final, Err: err} }
	from, err := windows.UTF16PtrFromString(tmp)
	if err != nil {
		return fail(err)
	}
	to, err := windows.UTF16FromString(final)
	if err != nil {
		return fail(err)
	}
	h, err := windows.CreateFile(from, windows.DELETE|windows.SYNCHRONIZE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING,
		windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return fail(err)
	}
	defer func() { discard(windows.CloseHandle(h)) }()
	// The buffer is FILE_RENAME_INFO followed by the rest of the name and its
	// NUL, in uint64 units so the struct's handle member is aligned.
	var info fileRenameInfo
	size := max(unsafe.Offsetof(info.FileName)+uintptr(len(to))*2, unsafe.Sizeof(info))
	buf := make([]uint64, (size+7)/8)
	ri := (*fileRenameInfo)(unsafe.Pointer(&buf[0])) //nolint:gosec // G103: FILE_RENAME_INFO over a buffer sized for its name

	ri.Flags = posixRenameFlags
	ri.FileNameLength = uint32(2 * (len(to) - 1)) //nolint:gosec // G115: a path's length in bytes, far below 4 GiB

	copy(unsafe.Slice(&ri.FileName[0], len(to)), to) //nolint:gosec // G103: the name runs on inside buf

	err = windows.SetFileInformationByHandle(h, renameInfoClass, (*byte)(unsafe.Pointer(ri)), uint32(size)) //nolint:gosec // G103, G115: the buffer above and its size
	if err != nil {
		return fail(err)
	}
	return nil
}

// createPrivate creates path with CREATE_NEW (O_CREAT|O_EXCL) and the
// user-private DACL set at creation, then writes data: an existing file fails
// closed, and the DACL is never changed after the write (row A20). created, a
// test seam, sees the file just opened.
func createPrivate(path string, data []byte, created func(string)) error {
	sa, err := privateAttributes()
	if err != nil {
		return err
	}
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	h, err := windows.CreateFile(p, windows.GENERIC_WRITE, 0, sa, windows.CREATE_NEW, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(h), path)
	if created != nil {
		created(path)
	}
	_, werr := f.Write(data)
	if werr == nil {
		werr = f.Sync()
	}
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		discard(os.Remove(path))
		return werr
	}
	return nil
}
