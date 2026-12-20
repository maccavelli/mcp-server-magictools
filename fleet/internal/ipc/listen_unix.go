//go:build unix

package ipc

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"

	"golang.org/x/sys/unix"
)

func closeListener(ln net.Listener) {
	if ln == nil {
		return
	}
	if err := ln.Close(); err != nil {
		return
	}
}

func closeFile(f *os.File) {
	if f == nil {
		return
	}
	if err := f.Close(); err != nil {
		return
	}
}

func removeFile(name string) {
	if err := os.Remove(name); err != nil && !os.IsNotExist(err) {
		return
	}
}

func pathLimit() int {
	if runtime.GOOS == "darwin" {
		return 103
	}
	return 108
}

func bindEndpoint(cfg Config) (*Listener, error) {
	if cfg.Dir == "" {
		return nil, errors.New("ipc: instance directory is empty")
	}
	runDir := filepath.Join(cfg.Dir, "run")
	if err := mkdir0700(runDir); err != nil {
		return nil, err
	}
	sock := filepath.Join(runDir, "broker.sock")
	bound := runDir
	if len(sock) > pathLimit() {
		temp, err := os.MkdirTemp(os.TempDir(), "hfsc-")
		if err != nil {
			return nil, err
		}
		if err := os.Chmod(temp, 0o700); err != nil { //nolint:gosec // G302: the socket directory is 0700 by 0044-MADR section 7, not 0600
			return nil, err
		}
		sock = filepath.Join(temp, "broker.sock")
		bound = temp
		if len(sock) > pathLimit() {
			return nil, fmt.Errorf("ipc: socket path still exceeds the platform limit")
		}
	}
	ln, err := net.Listen("unix", sock)
	if err != nil {
		return nil, err
	}
	if err := checkDir(bound); err != nil {
		closeListener(ln)
		return nil, err
	}
	endpoint := filepath.Join(runDir, "endpoint")
	if err := writeAtomic(endpoint, []byte(bound)); err != nil {
		closeListener(ln)
		return nil, err
	}
	return &Listener{ln: ln, cfg: cfg, bound: bound, addr: sock, endpoint: endpoint}, nil
}

func mkdir0700(path string) error {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return err
	}
	return os.Chmod(path, 0o700) //nolint:gosec // G302: the socket directory is 0700 by 0044-MADR section 7, not 0600
}

func checkDir(path string) error {
	var st unix.Stat_t
	if err := unix.Lstat(path, &st); err != nil {
		return err
	}
	if st.Mode&unix.S_IFMT == unix.S_IFLNK {
		return errors.New("ipc: socket directory is a symbolic link")
	}
	if st.Mode&0o777 != 0o700 {
		return fmt.Errorf("ipc: socket directory mode is %o, want 0700", st.Mode&0o777)
	}
	if int(st.Uid) != os.Getuid() {
		return errors.New("ipc: socket directory has another owner")
	}
	return nil
}

func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".endpoint-*")
	if err != nil {
		return err
	}
	name := f.Name()
	ok := false
	defer func() {
		if !ok {
			removeFile(name)
		}
	}()
	if _, err := f.Write(data); err != nil {
		closeFile(f)
		return err
	}
	if err := f.Sync(); err != nil {
		closeFile(f)
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		return err
	}
	ok = true
	return nil
}

func dialEndpoint(ctx context.Context, endpoint string) (net.Conn, error) {
	var d net.Dialer
	return d.DialContext(ctx, "unix", endpoint)
}

func platformCreds(conn net.Conn) (creds, error) {
	uc, ok := conn.(*net.UnixConn)
	if !ok {
		return creds{}, errors.New("ipc: peer is not a unix connection")
	}
	raw, err := uc.SyscallConn()
	if err != nil {
		return creds{}, err
	}
	var out creds
	var gerr error
	if err := raw.Control(func(fd uintptr) {
		out, gerr = peerCredsFD(int(fd))
	}); err != nil {
		return creds{}, err
	}
	return out, gerr
}
