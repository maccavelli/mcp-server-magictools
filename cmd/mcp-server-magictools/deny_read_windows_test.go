//go:build windows

package main

import (
	"errors"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// origDACLs keeps each path's original DACL between denyRead, restoreRead,
// and the cleanup denyRead registers. Tests in this package run sequentially.
var origDACLs = map[string]*windows.ACL{}

// currentDACL reads path's DACL. A file with no security descriptor, or no
// DACL, yields nil.
func currentDACL(t *testing.T, path string) *windows.ACL {
	t.Helper()
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatalf("read security descriptor: %v", err)
	}
	if sd == nil {
		return nil
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		t.Fatalf("read DACL: %v", err)
	}
	return dacl
}

// setDACL writes dacl as path's DACL. protected also sets
// PROTECTED_DACL_SECURITY_INFORMATION so inherited allow entries from the
// parent directory do not grant access past the deny.
func setDACL(t *testing.T, path string, dacl *windows.ACL, protected bool) {
	t.Helper()
	info := windows.SECURITY_INFORMATION(windows.DACL_SECURITY_INFORMATION)
	if protected {
		info |= windows.PROTECTED_DACL_SECURITY_INFORMATION
	}
	if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, info, nil, nil, dacl, nil); err != nil {
		t.Fatalf("set DACL: %v", err)
	}
}

// denyRead denies the current user read access to path and registers a
// restore of the original DACL with t.Cleanup. Row A3; see WP1a of the
// 0001 PLAN. Mode 0 on Windows only sets the read-only attribute, so the
// setup uses a deny-read access-control entry in a protected DACL instead.
// An elevated token's enabled SeBackupPrivilege/SeRestorePrivilege bypass
// the DACL through Go's os.Open (FILE_FLAG_BACKUP_SEMANTICS), so those
// privileges are disabled in the process token for the duration of the
// test and restored by the same cleanup. Tests in this package run
// sequentially and this test does not call t.Parallel, so no other test
// observes the disabled privileges.
func denyRead(t *testing.T, path string) {
	t.Helper()
	orig := currentDACL(t, path)
	origDACLs[path] = orig
	privUndo := disableBackupPrivileges(t)
	t.Cleanup(func() {
		if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION, nil, nil, orig, nil); err != nil {
			t.Errorf("restore DACL: %v", err)
		}
		delete(origDACLs, path)
		privUndo()
	})
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatalf("token user: %v", err)
	}
	deny := windows.EXPLICIT_ACCESS{
		AccessPermissions: windows.GENERIC_READ | windows.FILE_READ_DATA,
		AccessMode:        windows.DENY_ACCESS,
		Inheritance:       windows.NO_INHERITANCE,
		Trustee: windows.TRUSTEE{
			MultipleTrusteeOperation: windows.NO_MULTIPLE_TRUSTEE,
			TrusteeForm:              windows.TRUSTEE_IS_SID,
			TrusteeType:              windows.TRUSTEE_IS_USER,
			TrusteeValue:             windows.TrusteeValueFromSID(user.User.Sid),
		},
	}
	// SetEntriesInAcl places deny entries ahead of allow entries; the
	// protected DACL keeps the parent's inherited grants out.
	dacl, err := windows.ACLFromEntries([]windows.EXPLICIT_ACCESS{deny}, orig)
	if err != nil {
		t.Fatalf("build deny DACL: %v", err)
	}
	setDACL(t, path, dacl, true)
}

// restoreRead lifts the deny before the test reads the sentinel back, by
// re-applying the original DACL captured by denyRead.
func restoreRead(t *testing.T, path string) {
	t.Helper()
	orig, ok := origDACLs[path]
	if !ok {
		t.Fatalf("restoreRead without denyRead: %s", path)
	}
	setDACL(t, path, orig, false)
}

// disableBackupPrivileges disables SeBackupPrivilege and SeRestorePrivilege
// in the process token when they are enabled, and returns a function that
// re-enables exactly those it disabled. A token without them (a
// non-elevated CI runner) needs no change.
func disableBackupPrivileges(t *testing.T) func() {
	t.Helper()
	var tok windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_ADJUST_PRIVILEGES|windows.TOKEN_QUERY, &tok); err != nil {
		t.Fatalf("open process token: %v", err)
	}
	defer tok.Close()
	var enabled []windows.LUID
	for _, name := range []string{"SeBackupPrivilege", "SeRestorePrivilege"} {
		var luid windows.LUID
		if err := windows.LookupPrivilegeValue(nil, windows.StringToUTF16Ptr(name), &luid); err != nil {
			t.Fatalf("lookup %s: %v", name, err)
		}
		state := tokenPrivilegeState(t, tok, luid)
		if state&windows.SE_PRIVILEGE_ENABLED != 0 {
			enabled = append(enabled, luid)
		}
	}
	if len(enabled) == 0 {
		return func() {}
	}
	adjustPrivileges(t, tok, enabled, 0)
	return func() {
		var tok windows.Token
		if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_ADJUST_PRIVILEGES, &tok); err != nil {
			t.Errorf("reopen process token: %v", err)
			return
		}
		defer tok.Close()
		adjustPrivileges(t, tok, enabled, windows.SE_PRIVILEGE_ENABLED)
	}
}

// tokenPrivilegeState reads one privilege's attributes from tok. A
// privilege the token does not hold reads as 0.
func tokenPrivilegeState(t *testing.T, tok windows.Token, luid windows.LUID) uint32 {
	t.Helper()
	var n uint32
	err := windows.GetTokenInformation(tok, windows.TokenPrivileges, nil, 0, &n)
	if !errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) {
		t.Fatalf("token privileges size: %v", err)
	}
	buf := make([]byte, n)
	if err := windows.GetTokenInformation(tok, windows.TokenPrivileges, &buf[0], n, &n); err != nil {
		t.Fatalf("token privileges: %v", err)
	}
	privs := (*windows.Tokenprivileges)(unsafe.Pointer(&buf[0]))
	for _, p := range privs.AllPrivileges() {
		if p.Luid == luid {
			return p.Attributes
		}
	}
	return 0
}

// adjustPrivileges sets attrs on each luid in tok.
func adjustPrivileges(t *testing.T, tok windows.Token, luids []windows.LUID, attrs uint32) {
	t.Helper()
	// Tokenprivileges carries a [1] array; allocate enough for all entries.
	size := uint32(unsafe.Sizeof(windows.Tokenprivileges{})) + uint32(len(luids)-1)*uint32(unsafe.Sizeof(windows.LUIDAndAttributes{}))
	buf := make([]byte, size)
	state := (*windows.Tokenprivileges)(unsafe.Pointer(&buf[0]))
	state.PrivilegeCount = uint32(len(luids))
	entries := state.AllPrivileges()
	for i, luid := range luids {
		entries[i] = windows.LUIDAndAttributes{Luid: luid, Attributes: attrs}
	}
	if err := windows.AdjustTokenPrivileges(tok, false, state, uint32(len(buf)), nil, nil); err != nil {
		t.Fatalf("adjust token privileges: %v", err)
	}
}
