package collect

import (
	"context"
	"encoding/hex"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/lock"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/ipc"
)

// pointerName is the discovery pointer under the CSSA root (section 7,
// "Dashboard discovery").
const pointerName = "current.json"

// ErrUnavailable is Discover's answer when no live collector is found: no
// pointer, a pointer naming a dead instance, or an endpoint that does not
// answer (rows A13, A31 to A33, A37).
var ErrUnavailable = errors.New("collect: no live collector")

// Pointer is current.json (section 7; row A22): the primary collector's
// instance, its endpoint and the paths of its reader and control
// credentials.
type Pointer struct {
	InstanceID            string `json:"instanceId"`
	Endpoint              string `json:"endpoint"`
	ReaderCredentialPath  string `json:"readerCredentialPath"`
	ControlCredentialPath string `json:"controlCredentialPath"`
}

// writePointer writes <root>/current.json atomically (row A22): a private
// temporary file beside it, written and synced, then renamed over it. It is
// written only after the LOCK is held and the endpoint bound (rows A31,
// A36), so a pointer whose instance has no LOCK names a dead one.
func (c *Collector) writePointer() error {
	root := c.e.Root()
	c.mu.Lock()
	p := Pointer{InstanceID: filepath.Base(c.st.InstanceDir), Endpoint: c.endpoint,
		ReaderCredentialPath: filepath.Join(c.runDir(), "reader.json"), ControlCredentialPath: filepath.Join(c.runDir(), "control.json")}
	c.mu.Unlock()
	body, err := jsonv2.Marshal(p)
	if err != nil {
		return err
	}
	suffix, err := randomHex(8)
	if err != nil {
		return err
	}
	tmp := filepath.Join(root, pointerName+"."+suffix+".tmp")
	if err := createPrivate(tmp, body, c.onPointer); err != nil {
		return fmt.Errorf("collect: %s: %w", pointerName, err)
	}
	if err := c.renamePointer(tmp, filepath.Join(root, pointerName)); err != nil {
		discard(os.Remove(tmp))
		return fmt.Errorf("collect: %s: %w", pointerName, err)
	}
	return nil
}

// Rename retries: a dashboard reading current.json on Windows holds it open
// without FILE_SHARE_DELETE, which refuses the rename over it for as long as
// the read lasts (a sharing violation or access denied, as HFSC's
// retryableRemove treats them, fleet/hfsc/sys_windows.go).
const (
	renameAttempts = 20
	renamePause    = 25 * time.Millisecond
)

// renamePointer renames tmp over final, retrying a rename a reader's open
// handle refused up to renameAttempts times, renamePause apart.
func (c *Collector) renamePointer(tmp, final string) error {
	var err error
	for range renameAttempts {
		if err = os.Rename(tmp, final); err == nil || !retryableRename(err) {
			return err
		}
		if c.onRenameRetry != nil {
			c.onRenameRetry()
		}
		time.Sleep(renamePause)
	}
	return err
}

// Discover is a dashboard's discovery of the user's collector (section 7;
// rows A13, A22, A31 to A33, A37): it reads <root>/current.json, judges the
// named instance by its LOCK (absent or free is dead; held, or a LOCK the
// probe cannot open, is live), and dials a live one's endpoint. A dead
// instance is not dialed; a dial that fails is unavailable. The probe never
// waits and removes nothing. A dashboard then reads the credential files the
// pointer names.
func Discover(ctx context.Context, root string) (Pointer, error) {
	return discoverWith(ctx, root, ipc.Dial)
}

// discoverWith is Discover with its dial, a test seam.
func discoverWith(ctx context.Context, root string, dial func(context.Context, string) (net.Conn, error)) (Pointer, error) {
	b, err := os.ReadFile(filepath.Join(root, pointerName)) //nolint:gosec // G304: the user's own CSSA root
	if err != nil {
		return Pointer{}, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	var p Pointer
	if err := jsonv2.Unmarshal(b, &p, jsonv2.RejectUnknownMembers(true)); err != nil {
		return Pointer{}, fmt.Errorf("%w: %s: %w", ErrUnavailable, pointerName, err)
	}
	if id, err := hex.DecodeString(p.InstanceID); err != nil || len(id) != 16 || p.Endpoint == "" ||
		p.ReaderCredentialPath == "" || p.ControlCredentialPath == "" {
		return Pointer{}, fmt.Errorf("%w: %s is incomplete", ErrUnavailable, pointerName)
	}
	if lock.Dead(filepath.Join(root, "instances", p.InstanceID)) {
		return Pointer{}, fmt.Errorf("%w: instance %s is dead", ErrUnavailable, p.InstanceID)
	}
	nc, err := dial(ctx, p.Endpoint)
	if err != nil {
		return Pointer{}, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	discard(nc.Close())
	return p, nil
}
