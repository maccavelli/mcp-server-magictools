//go:build windows

package ipc

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os/user"
	"strings"
	"time"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

// defaultPipeBuffer is the named-pipe buffer. go-winio's zero means a write
// waits for a reader. 128 KiB lets a small write complete before Accept reads.
const defaultPipeBuffer = 128 << 10

func bindEndpoint(cfg Config) (*Listener, error) {
	generation := cfg.Generation
	if len(generation) == 0 {
		generation = make([]byte, 16)
		if _, err := rand.Read(generation); err != nil {
			return nil, err
		}
	}
	name, err := endpointPipeName(cfg.Namespace, cfg.EndpointName, cfg.Instance, generation)
	if err != nil {
		return nil, err
	}
	sddl, err := currentUserSDDL()
	if err != nil {
		return nil, err
	}
	ln, err := listenPipe(name, sddl)
	if err != nil {
		return nil, err
	}
	return &Listener{ln: ln, cfg: cfg, addr: name}, nil
}

// pipeName is HFSC's pipe name: endpointPipeName with an empty name.
func pipeName(namespace, instance string, generation []byte) (string, error) {
	return endpointPipeName(namespace, "", instance, generation)
}

// endpointPipeName is <namespace>-<infix>-<instance>-<generation>, the infix
// hfsc for an empty name and the name otherwise (0044 row G78).
func endpointPipeName(namespace, name, instance string, generation []byte) (string, error) {
	if namespace == "" || instance == "" || strings.ContainsAny(namespace, `\/`) || strings.ContainsAny(instance, `\/`) {
		return "", errors.New("ipc: pipe name parts are empty or contain a separator")
	}
	if len(generation) != 16 {
		return "", errors.New("ipc: generation must be 16 bytes")
	}
	infix := "hfsc"
	if name != "" {
		infix = name
	}
	return `\\.\pipe\` + namespace + "-" + infix + "-" + instance + "-" + hex.EncodeToString(generation), nil
}

func currentUserSDDL() (string, error) {
	u, err := user.Current()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("D:(A;;GA;;;%s)", u.Uid), nil
}

// listenPipe creates the pipe. A name that is already taken is a startup
// error. The call is not repeated under a new name.
func listenPipe(name, sddl string) (net.Listener, error) {
	ln, err := winio.ListenPipe(name, &winio.PipeConfig{
		SecurityDescriptor: sddl,
		MessageMode:        false,
		InputBufferSize:    defaultPipeBuffer,
		OutputBufferSize:   defaultPipeBuffer,
	})
	if err != nil {
		return nil, fmt.Errorf("ipc: listen pipe: %w", err)
	}
	return ln, nil
}

func dialEndpoint(ctx context.Context, endpoint string) (net.Conn, error) {
	var cancel context.CancelFunc
	if _, ok := ctx.Deadline(); !ok {
		ctx, cancel = context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
	}
	return winio.DialPipeContext(ctx, endpoint)
}

func platformCreds(conn net.Conn) (creds, error) {
	fd, ok := conn.(interface{ Fd() uintptr })
	if !ok {
		return creds{UID: -1}, nil
	}
	var pid uint32
	out := creds{UID: -1}
	if windows.GetNamedPipeClientProcessId(windows.Handle(fd.Fd()), &pid) == nil {
		out.PID = int(pid)
	}
	return out, nil
}
