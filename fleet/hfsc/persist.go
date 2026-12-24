package hfsc

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// pubRec is a publication record, pubs/<id>.json. Expiries are absolute, so a
// clock moved backwards never extends one (row R6). Source is the publication
// a derived publication came from (row G83): the one Derive was asked for, or
// the one sourceOf chose for a Publish with DerivedFrom; a derived record
// without it, written at fleet/v0.3.0, fails closed.
type pubRec struct {
	ID          PublicationID     `json:"id"`
	Digest      Digest            `json:"digest"`
	Size        int64             `json:"size"`
	Class       MediaClass        `json:"class"`
	MediaType   string            `json:"mediaType"`
	Name        string            `json:"name"`
	Audience    string            `json:"audience"`
	CreatedAt   time.Time         `json:"createdAt"`
	ExpiresAt   time.Time         `json:"expiresAt"`
	MaxExpiry   time.Time         `json:"maxExpiry"`
	TTLSeconds  int64             `json:"ttlSeconds"`
	Revoked     bool              `json:"revoked,omitempty"`
	DerivedFrom Digest            `json:"derivedFrom,omitempty"`
	Source      PublicationID     `json:"source,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
	Probe       Probe             `json:"probe"`
	// Pool is the pool the object is charged to, so recovery keeps a view in
	// its source's pool; absent in records written before row G51.
	Pool string `json:"pool,omitempty"`
}

func (p *pubRec) descriptor() Descriptor {
	d := Descriptor{MediaType: p.MediaType, Digest: p.Digest, Size: p.Size, Name: p.Name, Class: p.Class,
		CreatedAt: p.CreatedAt, ExpiresAt: p.ExpiresAt, Width: p.Probe.Width, Height: p.Probe.Height,
		Duration: p.Probe.Duration, Pages: p.Probe.Pages, Codec: p.Probe.Codec, Charset: p.Probe.Charset,
		DerivedFrom: p.DerivedFrom, Annotations: p.Annotations, Audience: p.Audience}
	if !p.Probe.DownloadOnly {
		switch p.Class {
		case ClassImage:
			d.Exports = []string{"image"}
		case ClassAudio:
			d.Exports = []string{"audio"}
		}
	}
	return d
}

func (p *pubRec) publication() Publication {
	return Publication{ID: p.ID, Descriptor: p.descriptor(), Audience: p.Audience, ExpiresAt: p.ExpiresAt, Revoked: p.Revoked}
}

// journalRec is journal/<operation-key>.json: the committing record and the
// terminal one.
type journalRec struct {
	Op        OperationKey `json:"operationKey"`
	State     State        `json:"state"`
	At        time.Time    `json:"at"`
	Upload    UploadID     `json:"uploadId"`
	Pub       pubRec       `json:"publication"`
	NoPub     bool         `json:"noPublication,omitempty"`
	Dedup     bool         `json:"deduplicated,omitempty"`
	PartSize  int64        `json:"partSize"`
	Committed time.Time    `json:"committed"`
}

// partsRec is an object's .parts record: its part digests and, from row G52,
// the media type and probe its first validated commit found. A record with no
// mediaType is untyped (written before G52); recovery migrates it.
type partsRec struct {
	PartSize  int64    `json:"partSize"`
	Parts     []string `json:"parts"`
	MediaType string   `json:"mediaType,omitempty"`
	Probe     *Probe   `json:"probe,omitempty"`
}

func (s *Store) receiptOf(j *journalRec) *Receipt {
	return &Receipt{Publication: j.Pub.publication(), UploadID: j.Upload, Committed: j.Committed, Durability: s.dur,
		Deduplicated: j.Dedup, PartSize: j.PartSize}
}

// writeFileAtomic writes rel through r: temp file, Sync, Rename, then a
// directory sync on Unix.
func writeFileAtomic(r *os.Root, rel string, data []byte) error {
	name := filepath.FromSlash(rel)
	tmp := name + ".tmp-" + newID()[:8]
	f, err := r.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, werr := f.Write(data)
	serr := f.Sync()
	cerr := f.Close()
	if err := errors.Join(werr, serr, cerr); err != nil {
		discard(r.Remove(tmp))
		return err
	}
	if err := r.Rename(tmp, name); err != nil {
		discard(r.Remove(tmp))
		return err
	}
	return syncDir(r, filepath.Dir(name))
}

func writeJSON(r *os.Root, rel string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return writeFileAtomic(r, rel, b)
}

// openLeaf opens rel for reading only when an Lstat shows a regular file, so
// os.Root's in-root symbolic-link following is never used (row S5).
func openLeaf(r *os.Root, rel string) (*os.File, fs.FileInfo, error) {
	name := filepath.FromSlash(rel)
	fi, err := r.Lstat(name)
	if err != nil {
		return nil, nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, nil, fmt.Errorf("%w: %s is not a regular file", ErrIntegrity, path.Base(rel))
	}
	f, err := r.Open(name)
	if err != nil {
		return nil, nil, err
	}
	return f, fi, nil
}

func readJSON(r *os.Root, rel string, v any, limit int64) error {
	f, fi, err := openLeaf(r, rel)
	if err != nil {
		return err
	}
	defer closeQuiet(f)
	if limit > 0 && fi.Size() > limit {
		return errors.New("hfsc: record too large")
	}
	b, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func listNames(r *os.Root, dir string) ([]string, error) {
	f, err := r.Open(filepath.FromSlash(dir))
	if err != nil {
		return nil, err
	}
	defer closeQuiet(f)
	names, err := f.Readdirnames(-1)
	slices.Sort(names)
	return names, err
}

// hashFile returns the digest, size and part digests of an object file.
func hashFile(r *os.Root, rel string, partSize int64) (Digest, int64, []string, error) {
	f, _, err := openLeaf(r, rel)
	if err != nil {
		return "", 0, nil, err
	}
	defer closeQuiet(f)
	whole := sha256.New()
	var parts []string
	var n int64
	buf := make([]byte, partSize)
	for {
		m, err := io.ReadFull(f, buf)
		if m > 0 {
			whole.Write(buf[:m])
			ps := sha256.Sum256(buf[:m])
			parts = append(parts, hex.EncodeToString(ps[:]))
			n += int64(m)
		}
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			break
		}
		if err != nil {
			return "", 0, nil, err
		}
	}
	return Digest("sha256:" + hex.EncodeToString(whole.Sum(nil))), n, parts, nil
}

// recover applies section 4's recovery at New: committing journal entries are
// completed when their object is present and verified and rolled back
// otherwise; staging files are deleted; the index is rebuilt from pubs/ and
// journal/ (row S7).
func (s *Store) recover(ctx context.Context) error {
	names, err := listNames(s.r, "journal")
	if err != nil {
		return err
	}
	now := s.clock()
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return err
		}
		rel := path.Join("journal", name)
		if !strings.HasSuffix(name, ".json") || !isHexID(strings.TrimSuffix(name, ".json")) {
			discard(s.r.Remove(filepath.FromSlash(rel)))
			continue
		}
		var j journalRec
		if err := readJSON(s.r, rel, &j, 1<<20); err != nil {
			continue
		}
		if j.State == StateCommitting {
			s.finishRecovered(&j)
		}
		if now.Sub(j.At) < journalKeep {
			s.journal[j.Op] = &j
		}
	}
	staged, err := listNames(s.r, "staging")
	if err != nil {
		return err
	}
	for _, name := range staged {
		discard(s.r.Remove(filepath.Join("staging", name)))
	}
	return s.rebuildIndex()
}

func (s *Store) finishRecovered(j *journalRec) {
	d := j.Pub.Digest
	got, size, parts, err := hashFile(s.r, objectRel(d), j.PartSize)
	if err != nil || got != d || size != j.Pub.Size {
		discard(s.r.Remove(filepath.FromSlash(stagingRel(j.Upload))))
		j.State = StateAborted
		discard(writeJSON(s.r, journalRel(j.Op), j))
		return
	}
	if _, err := s.r.Lstat(filepath.FromSlash(partsRel(d))); err != nil {
		probe := j.Pub.Probe
		probe.MediaType = j.Pub.MediaType
		discard(writeJSON(s.r, partsRel(d), partsRec{PartSize: j.PartSize, Parts: parts, MediaType: probe.MediaType, Probe: &probe}))
	}
	discard(s.r.Chmod(filepath.FromSlash(objectRel(d)), 0o400))
	discard(s.r.Remove(filepath.FromSlash(stagingRel(j.Upload))))
	if !j.NoPub {
		if err := writeJSON(s.r, pubRel(j.Pub.ID), &j.Pub); err != nil {
			return
		}
	}
	j.State = StateCommitted
	j.Committed = j.At
	discard(writeJSON(s.r, journalRel(j.Op), j))
}

func (s *Store) rebuildIndex() error {
	names, err := listNames(s.r, "pubs")
	if err != nil {
		return err
	}
	for _, name := range names {
		rel := path.Join("pubs", name)
		if !strings.HasSuffix(name, ".json") || !isHexID(strings.TrimSuffix(name, ".json")) {
			discard(s.r.Remove(filepath.FromSlash(rel)))
			continue
		}
		var p pubRec
		if err := readJSON(s.r, rel, &p, 1<<20); err != nil {
			continue
		}
		o := s.objects[p.Digest]
		if o == nil {
			fi, err := s.r.Lstat(filepath.FromSlash(objectRel(p.Digest)))
			if err != nil || !fi.Mode().IsRegular() {
				discard(s.r.Remove(filepath.FromSlash(rel)))
				continue
			}
			o = &objRec{size: fi.Size(), class: p.Class, pool: recoveredPool(p), audience: p.Audience}
			s.objects[p.Digest] = o
			s.charge(o)
		}
		o.refs++
		cp := p
		s.pubs[p.ID] = &cp
	}
	for d, o := range s.objects {
		s.recoverType(d, o)
	}
	return s.removeOrphanObjects()
}

// recoveredPool is the pool a recovered publication's object is charged to:
// its recorded Pool, or, when that is absent or names no pool of section 5,
// its class's (row G51).
func recoveredPool(p pubRec) string {
	switch p.Pool {
	case poolVideo, poolAudio, poolImage, poolOther:
		return p.Pool
	}
	return poolOf(p.Class)
}

// recoverType loads an object's type and probe from its .parts record. An
// untyped record (written before row G52) takes the type and probe of the
// object's earliest-created publication that has one, written back to
// .parts; with none the object stays untyped until a deduplicating commit
// types it. A .parts record that cannot be read is left as it is.
func (s *Store) recoverType(d Digest, o *objRec) {
	var pr partsRec
	if err := readJSON(s.r, partsRel(d), &pr, 64<<20); err != nil {
		return
	}
	if pr.MediaType != "" {
		if pr.Probe != nil {
			o.probe = *pr.Probe
		}
		o.probe.MediaType = pr.MediaType
		return
	}
	var first *pubRec
	for _, p := range s.pubs {
		if p.Digest != d || p.MediaType == "" {
			continue
		}
		if first == nil || p.CreatedAt.Before(first.CreatedAt) || (p.CreatedAt.Equal(first.CreatedAt) && p.ID < first.ID) {
			first = p
		}
	}
	if first == nil {
		return
	}
	probe := first.Probe
	probe.MediaType = first.MediaType
	pr.MediaType, pr.Probe = probe.MediaType, &probe
	if err := writeJSON(s.r, partsRel(d), pr); err != nil {
		return
	}
	o.probe = probe
}

func (s *Store) removeOrphanObjects() error {
	fans, err := listNames(s.r, "objects/sha256")
	if err != nil {
		return err
	}
	for _, fan := range fans {
		files, err := listNames(s.r, path.Join("objects", "sha256", fan))
		if err != nil {
			continue
		}
		for _, f := range files {
			d := Digest("sha256:" + strings.TrimSuffix(f, ".parts"))
			if s.objects[d] != nil {
				continue
			}
			rel := filepath.Join("objects", "sha256", fan, f)
			discard(s.r.Chmod(rel, 0o600))
			discard(s.r.Remove(rel))
		}
	}
	return nil
}

func (s *Store) charge(o *objRec) {
	s.committed += o.size
	s.pools[o.pool] += o.size
	if s.poolAud[o.pool] == nil {
		s.poolAud[o.pool] = map[string]int64{}
	}
	s.poolAud[o.pool][o.audience] += o.size
}

func (s *Store) uncharge(o *objRec) {
	s.committed -= o.size
	s.pools[o.pool] -= o.size
	if m := s.poolAud[o.pool]; m != nil {
		m[o.audience] -= o.size
		if m[o.audience] <= 0 {
			delete(m, o.audience)
		}
	}
}

// sweep removes expired and revoked publications (at most limit of them),
// then every object no unexpired publication, commit or live lease
// references; it also aborts orphaned uploads and forgets journal records past
// their 24 hours (section 5), and retries the spool files a remove could not
// delete (row G29).
func (s *Store) sweep(limit int) {
	now := s.clock()
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	var gone []*pubRec
	for _, p := range s.pubs {
		if p.Revoked || !now.Before(p.ExpiresAt) {
			gone = append(gone, p)
		}
	}
	slices.SortFunc(gone, func(a, b *pubRec) int { return a.ExpiresAt.Compare(b.ExpiresAt) })
	if len(gone) > limit {
		gone = gone[:limit]
	}
	for _, p := range gone {
		delete(s.pubs, p.ID)
		if o := s.objects[p.Digest]; o != nil {
			o.refs--
		}
	}
	var orphans []*upload
	for _, u := range s.uploads {
		if now.Sub(u.created) > u.pol.Deadline+orphanGrace {
			orphans = append(orphans, u)
		}
	}
	var oldJournal []OperationKey
	for op, j := range s.journal {
		if now.Sub(j.At) >= journalKeep {
			oldJournal = append(oldJournal, op)
			delete(s.journal, op)
		}
	}
	remove := s.removableLocked(now)
	s.mu.Unlock()
	for _, p := range gone {
		discard(s.r.Remove(filepath.FromSlash(pubRel(p.ID))))
		if !p.Revoked {
			s.emit(Event{Kind: EventExpired, Class: p.Class})
		}
	}
	for _, op := range oldJournal {
		discard(s.r.Remove(filepath.FromSlash(journalRel(op))))
	}
	for _, u := range orphans {
		u.mu.Lock()
		if u.state == StateReceiving {
			u.abortLocked(ErrExpired)
		}
		u.mu.Unlock()
	}
	for _, m := range remove {
		s.removeObject(m.d, m.o)
	}
	s.retrySpools()
	if len(gone)+len(remove) > 0 {
		s.log.Debug("hfsc: swept", "publications", len(gone), "objects", len(remove))
	}
}

// marked is an object a sweep marked removing: its digest and the very record
// it marked.
type marked struct {
	d Digest
	o *objRec
}

func (s *Store) removableLocked(now time.Time) []marked {
	live := map[*objRec]bool{}
	for o := range s.leases {
		if now.Before(o.leaseEnd) {
			live[o.rec] = true
		}
	}
	var out []marked
	for d, o := range s.objects {
		if o.refs <= 0 && o.committing == 0 && !live[o] && !o.removing && !now.Before(o.keepUntil) {
			o.removing = true
			out = append(out, marked{d, o})
		}
	}
	return out
}

// removeObject deletes an object's bytes and part digests. The read-only
// attribute is cleared first. A delete that fails for any reason but absence
// keeps the index entry and its quota charge, and a later sweep retries it;
// one refused because a handle is still open (a Windows sharing violation)
// is also counted pending (rows R9, L5). After the lock is retaken, only the
// record this sweep marked is removed from the index, and its own charge is
// the one returned (row S15). That record's part digests are removed under
// the same lock, as rollback does, so an identical Ingest that commits once
// the lock is released keeps the part digests it writes.
func (s *Store) removeObject(d Digest, o *objRec) {
	rel := filepath.FromSlash(objectRel(d))
	discard(s.r.Chmod(rel, 0o600))
	if s.h.beforeRemove != nil {
		s.h.beforeRemove(filepath.Join(s.instDir, rel))
	}
	err := s.r.Remove(rel)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		retry := retryableRemove(err)
		s.mu.Lock()
		o.removing, o.pendingRemove = false, retry
		class := o.class
		s.mu.Unlock()
		discard(s.r.Chmod(rel, 0o400))
		if !retry {
			s.log.Debug("hfsc: object delete failed; kept for a later sweep", "class", class)
		}
		return
	}
	s.mu.Lock()
	current := s.objects[d] == o
	if current {
		delete(s.objects, d)
		discard(s.r.Remove(filepath.FromSlash(partsRel(d))))
	}
	s.uncharge(o)
	class, size := o.class, o.size
	s.mu.Unlock()
	if s.h.afterUnindex != nil {
		s.h.afterUnindex()
	}
	s.emit(Event{Kind: EventSwept, Class: class, Bytes: size})
}
