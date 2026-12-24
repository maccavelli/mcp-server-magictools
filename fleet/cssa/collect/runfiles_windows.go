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
