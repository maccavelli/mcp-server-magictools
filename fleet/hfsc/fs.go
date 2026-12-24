package hfsc

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"slices"
	"time"
)

// FS returns a read-only view keyed by publication ID. Open takes a read
// lease and fs.File.Close releases it; ReadDir(".") lists the unexpired
// publications as of a snapshot taken at the call; an expired name is
// fs.ErrNotExist (section 4).
func (s *Store) FS() fs.FS { return storeFS{s: s} }

const opOpen = "open"

type storeFS struct{ s *Store }

func (f storeFS) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: opOpen, Path: name, Err: fs.ErrInvalid}
	}
	if name == "." {
		return f.s.dirFile(), nil
	}
	o, err := f.s.Open(context.Background(), PublicationID(name))
	if err != nil {
		if errors.Is(err, ErrBusy) || errors.Is(err, ErrClosed) {
			return nil, &fs.PathError{Op: opOpen, Path: name, Err: err}
		}
		return nil, &fs.PathError{Op: opOpen, Path: name, Err: fs.ErrNotExist}
	}
	h, ok := o.(*object)
	if !ok {
		discard(o.Close())
		return nil, &fs.PathError{Op: opOpen, Path: name, Err: fs.ErrInvalid}
	}
	return &fsFile{object: h, name: name}, nil
}

type fileInfo struct {
	name    string
	size    int64
	modTime time.Time
	dir     bool
}

func (i fileInfo) Name() string { return i.name }
func (i fileInfo) Size() int64  { return i.size }
func (i fileInfo) Mode() fs.FileMode {
	if i.dir {
		return fs.ModeDir | 0o555
	}
	return 0o444
}
func (i fileInfo) ModTime() time.Time         { return i.modTime }
func (i fileInfo) IsDir() bool                { return i.dir }
func (i fileInfo) Sys() any                   { return nil }
func (i fileInfo) Type() fs.FileMode          { return i.Mode().Type() }
func (i fileInfo) Info() (fs.FileInfo, error) { return i, nil }
func (i fileInfo) String() string             { return fs.FormatFileInfo(i) }

type fsFile struct {
	*object
	name string
}

func (f *fsFile) Stat() (fs.FileInfo, error) {
	return fileInfo{name: f.name, size: f.size, modTime: f.desc.CreatedAt}, nil
}

func (s *Store) dirFile() *dirFile {
	s.mu.Lock()
	now := s.clock()
	var entries []fileInfo
	for _, p := range s.pubs {
		// Row G82: a view whose source cannot be read is not listed.
		if _, ok := s.readableLocked(p, now); ok {
			entries = append(entries, fileInfo{name: string(p.ID), size: p.Size, modTime: p.CreatedAt})
		}
	}
	s.mu.Unlock()
	slices.SortFunc(entries, func(a, b fileInfo) int {
		switch {
		case a.name < b.name:
			return -1
		case a.name > b.name:
			return 1
		}
		return 0
	})
	return &dirFile{entries: entries}
}

type dirFile struct {
	entries []fileInfo
	pos     int
}

func (d *dirFile) Stat() (fs.FileInfo, error) {
	return fileInfo{name: ".", dir: true}, nil
}

func (d *dirFile) Read([]byte) (int, error) {
	return 0, &fs.PathError{Op: "read", Path: ".", Err: fs.ErrInvalid}
}

func (d *dirFile) Close() error { return nil }

func (d *dirFile) ReadDir(n int) ([]fs.DirEntry, error) {
	rest := d.entries[d.pos:]
	if n > 0 && len(rest) == 0 {
		return nil, io.EOF
	}
	if n > 0 && len(rest) > n {
		rest = rest[:n]
	}
	d.pos += len(rest)
	out := make([]fs.DirEntry, len(rest))
	for i, e := range rest {
		out[i] = e
	}
	return out, nil
}
