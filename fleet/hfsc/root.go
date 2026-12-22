package hfsc

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
)

// validNamespace matches ^[a-z0-9][a-z0-9-]{0,62}$ (section 4).
func validNamespace(ns string) bool {
	if ns == "" || len(ns) > 63 || ns[0] == '-' {
		return false
	}
	for i := 0; i < len(ns); i++ {
		c := ns[i]
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
			return false
		}
	}
	return true
}

// rootEnv is DefaultRoot's view of the process environment; tests replace it.
type rootEnv struct {
	cacheDir func() (string, error)
	homeDir  func() (string, error)
	tempDir  func() string
	current  func() (*user.User, error)
	probe    func(dir string) error
}

// osRootEnv is the one place the module reads the environment for the root
// (section 2, row L1).
func osRootEnv() rootEnv {
	return rootEnv{
		cacheDir: os.UserCacheDir,
		homeDir:  os.UserHomeDir,
		tempDir:  os.TempDir,
		current:  user.Current,
		probe:    probeWritable,
	}
}

// DefaultRoot returns <os.UserCacheDir()>/<namespace>/hfsc, falling back to
// ~/.cache/<namespace>/hfsc and then to os.TempDir()/<namespace>-<userTag>/hfsc
// (durability ephemeral), as section 4 decides. The first candidate that
// passes a write probe wins (row S9). It is the only function in the module
// that reads the environment.
func DefaultRoot(namespace string) (root string, d Durability, err error) {
	return resolveRoot(namespace, osRootEnv())
}

func resolveRoot(namespace string, env rootEnv) (string, Durability, error) {
	if !validNamespace(namespace) {
		return "", "", fmt.Errorf("%w: namespace %q", ErrInvalid, namespace)
	}
	type candidate struct {
		dir string
		d   Durability
	}
	var tried []candidate
	if base, err := env.cacheDir(); err == nil && base != "" {
		tried = append(tried, candidate{filepath.Join(base, namespace, "hfsc"), DurabilityProcess})
	}
	if home, err := env.homeDir(); err == nil && home != "" {
		tried = append(tried, candidate{filepath.Join(home, ".cache", namespace, "hfsc"), DurabilityProcess})
	}
	if u, err := env.current(); err == nil && u.Uid != "" {
		sum := sha256.Sum256([]byte(u.Uid))
		tag := hex.EncodeToString(sum[:])[:12]
		tried = append(tried, candidate{filepath.Join(env.tempDir(), namespace+"-"+tag, "hfsc"), DurabilityEphemeral})
	}
	var errs []error
	for _, c := range tried {
		err := env.probe(c.dir)
		if err == nil {
			return c.dir, c.d, nil
		}
		errs = append(errs, err)
	}
	return "", "", fmt.Errorf("hfsc: no writable root: %w", errors.Join(errs...))
}

// probeWritable creates dir (0700) if needed and proves a file can be created
// and removed in it.
func probeWritable(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".probe-*")
	if err != nil {
		return err
	}
	name := f.Name()
	cerr := f.Close()
	rerr := os.Remove(name)
	return errors.Join(cerr, rerr)
}
