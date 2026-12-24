//go:build windows

package collect

import (
	"context"
	"os"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// notPrivate is "" for a file whose DACL is protected and grants the
// current user alone, else why not (row A20).
func notPrivate(path string) string {
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return err.Error()
	}
	ctl, _, err := sd.Control()
	if err != nil {
		return err.Error()
	}
	if ctl&windows.SE_DACL_PROTECTED == 0 {
		return "the DACL is not protected: it inherits"
	}
	acl, _, err := sd.DACL()
	if err != nil || acl == nil {
		return "no DACL"
	}
	if acl.AceCount != 1 {
		return "the DACL has more than one entry"
	}
	var ace *windows.ACCESS_ALLOWED_ACE
	if err := windows.GetAce(acl, 0, &ace); err != nil {
		return err.Error()
	}
	if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE {
		return "the entry does not allow"
	}
	u, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return err.Error()
	}
	sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
	if !sid.Equals(u.User.Sid) {
		return "the entry is not the current user's: " + sid.String()
	}
	return ""
}

// securityOf is path's owner and DACL as SDDL.
func securityOf(t *testing.T, path string) string {
	t.Helper()
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	return sd.String()
}

// runDirRefused makes the run directory with mk before the start, then
// checks the start fails closed, nothing is bound, and the directory's
// security descriptor is not changed (row A20).
func runDirRefused(t *testing.T, name string, mk func(dir string) error) {
	t.Helper()
	e := lockedEngine(t)
	c, err := New(e, Options{Namespace: "mcp-test"})
	if err != nil {
		t.Fatal(err)
	}
	if err := mk(c.runDir()); err != nil {
		t.Fatal(err)
	}
	if why := notPrivate(c.runDir()); why == "" {
		t.Fatalf("%s: the test's run directory is private already; the leg would show nothing", name)
	}
	before := securityOf(t, c.runDir())
	if err := c.Start(context.Background()); err == nil {
		t.Errorf("FAIL a start in a run directory with %s succeeded", name)
		_ = c.Shutdown(context.Background())
	}
	boundNothing(t, "a run directory with "+name, c)
	if after := securityOf(t, c.runDir()); after != before {
		t.Errorf("FAIL %s: the run directory's security descriptor was changed: %s, was %s", name, after, before)
	}
}

// runDirNotPrivate is row A20's directory leg on Windows (record pass 34): a
// run directory that exists with an inherited DACL is refused.
func runDirNotPrivate(t *testing.T) {
	t.Helper()
	runDirRefused(t, "an inherited DACL", func(dir string) error { return os.Mkdir(dir, 0o700) })
}

// mkdirSDDL makes dir with the security descriptor sddl.
func mkdirSDDL(dir, sddl string) error {
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return err
	}
	sa := &windows.SecurityAttributes{SecurityDescriptor: sd}
	sa.Length = uint32(unsafe.Sizeof(*sa))
	p, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	return windows.CreateDirectory(p, sa)
}

// TestRunDirDACLRefused is row A20's protected-DACL legs on Windows (the
// delta review of record pass 34): a run directory whose DACL is protected
// but names another trustee alone, or holds the current user's entry and a
// second one, is refused like an inherited one.
func TestRunDirDACLRefused(t *testing.T) {
	u, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	me := u.User.Sid.String()
	for name, sddl := range map[string]string{
		"a protected DACL naming another trustee": "D:P(A;OICI;FA;;;BA)",
		"a protected two-entry DACL":              "D:P(A;;FA;;;" + me + ")(A;;FA;;;BA)",
	} {
		t.Run(name, func(t *testing.T) {
			runDirRefused(t, name, func(dir string) error { return mkdirSDDL(dir, sddl) })
		})
	}
}
