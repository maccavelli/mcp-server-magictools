package cssatest

import (
	"bufio"
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/query"
)

// Run is one captured run: every stored record a reader returned, in the
// order of its ring (per source and channel), and the descriptors each
// source had registered, by source. A Run is the harness's record; Save and
// Load write and read it as JSON lines, and Check replays it against
// Confirmation's invariants (0046-MADR, "Confirmation"; 0038 C7).
type Run struct {
	Records     []query.StoredRecord
	Descriptors map[string][]cssa.DescriptorID
}

// pageLimit is the records page size Capture reads with (A.4's limit cap).
const pageLimit = 500

// Capture reads every record of every source r reports, both channels, page
// by page from the oldest, into a Run. descriptors is each source's
// registered descriptors, which the third invariant reads; nil means none
// recorded, so any metric record is a violation.
func Capture(ctx context.Context, r query.Reader, descriptors map[string][]cssa.DescriptorID) (Run, error) {
	run := Run{Descriptors: descriptors}
	sources, err := r.Sources(ctx)
	if err != nil {
		return Run{}, err
	}
	for _, s := range sources {
		name := s.ManagedServer
		if name == "" {
			name = s.Source.ServiceName
		}
		for _, ch := range []string{query.ChannelDefault, query.ChannelLogs} {
			var cur query.Cursor
			for {
				p, err := r.Records(ctx, query.RecordsQuery{Cursor: cur, Source: name, Channel: ch, Limit: pageLimit})
				if err != nil {
					return Run{}, fmt.Errorf("cssatest: records of %s/%s: %w", name, ch, err)
				}
				for _, rec := range p.Records {
					if rec.ManagedServer == "" {
						rec.ManagedServer = name
					}
					if rec.Channel == "" {
						rec.Channel = ch
					}
					run.Records = append(run.Records, rec)
				}
				if len(p.Records) == 0 || p.Next == "" || p.Next == cur {
					break
				}
				cur = p.Next
			}
		}
	}
	return run, nil
}

// Violation is one broken invariant: which, and the record that broke it.
type Violation struct {
	Invariant string
	Detail    string
}

func (v Violation) String() string { return v.Invariant + ": " + v.Detail }

// The invariants Check names (0046-MADR, "Confirmation").
const (
	InvariantSeq        = "seq-monotonic"    // per instance and channel
	InvariantHistogram  = "histogram-count"  // bucket counts sum to count
	InvariantDescriptor = "descriptor-known" // no metric without its descriptor
	InvariantCursor     = "cursor-monotonic" // ring positions per source and channel
)

type ringKey struct{ source, channel string }
type seqKey struct{ instance, channel string }

// seqOf is a stored record's seq: the stored member, or the wire record's.
func seqOf(r query.StoredRecord) (uint64, bool) {
	if r.Seq != nil {
		return *r.Seq, true
	}
	if r.Kind == cssa.KindLog && r.InstanceID == "" {
		return 0, false // a captured stderr line carries none
	}
	return r.Record.Seq, true
}

// Check replays run against Confirmation's invariants and returns every
// violation, in record order; none for a run that holds them:
//
//   - seqs increase strictly per instance and channel;
//   - a histogram's bucket counts sum to its count;
//   - no metric record names a descriptor its source did not register;
//   - ring positions increase strictly per source and channel, across
//     instance boundaries (a cursor names a position, never a seq).
func Check(run Run) []Violation {
	var out []Violation
	lastSeq := map[seqKey]uint64{}
	lastPos := map[ringKey]uint64{}
	seenPos := map[ringKey]bool{}
	for i, r := range run.Records {
		at := fmt.Sprintf("record %d (%s/%s position %d)", i, r.ManagedServer, r.Channel, r.Position)
		rk := ringKey{r.ManagedServer, r.Channel}
		if seenPos[rk] && r.Position <= lastPos[rk] {
			out = append(out, Violation{InvariantCursor, fmt.Sprintf("%s after position %d", at, lastPos[rk])})
		}
		seenPos[rk], lastPos[rk] = true, r.Position
		if seq, ok := seqOf(r); ok && r.InstanceID != "" {
			sk := seqKey{r.InstanceID, r.Channel}
			if prev, seen := lastSeq[sk]; seen && seq <= prev {
				out = append(out, Violation{InvariantSeq, fmt.Sprintf("%s: seq %d after %d for instance %s", at, seq, prev, r.InstanceID)})
			}
			lastSeq[sk] = seq
		}
		m := r.Metric
		if m == nil {
			continue
		}
		if !slices.Contains(run.Descriptors[r.ManagedServer], m.DescriptorID) {
			out = append(out, Violation{InvariantDescriptor, fmt.Sprintf("%s: descriptor %s not registered", at, m.DescriptorID)})
		}
		if h := m.Histogram; h != nil {
			var sum uint64
			for _, c := range h.BucketCounts {
				sum += c
			}
			if sum != h.Count {
				out = append(out, Violation{InvariantHistogram, fmt.Sprintf("%s: buckets sum to %d, count %d", at, sum, h.Count)})
			}
		}
	}
	return out
}

// header is a saved run's first line.
type header struct {
	Descriptors map[string][]cssa.DescriptorID `json:"descriptors"`
}

// Save writes run as JSON lines: a header with the descriptors, then one
// stored record per line, so a failing run can be kept and replayed.
func Save(w io.Writer, run Run) error {
	enc := jsontext.NewEncoder(w)
	if err := jsonv2.MarshalEncode(enc, header{Descriptors: run.Descriptors}); err != nil {
		return err
	}
	for _, r := range run.Records {
		if err := jsonv2.MarshalEncode(enc, r); err != nil {
			return err
		}
	}
	return nil
}

// Load reads a run Save wrote.
func Load(r io.Reader) (Run, error) {
	dec := jsontext.NewDecoder(bufio.NewReader(r))
	var h header
	if err := jsonv2.UnmarshalDecode(dec, &h); err != nil {
		return Run{}, fmt.Errorf("cssatest: run header: %w", err)
	}
	run := Run{Descriptors: h.Descriptors}
	for {
		var rec query.StoredRecord
		err := jsonv2.UnmarshalDecode(dec, &rec)
		if errors.Is(err, io.EOF) {
			return run, nil
		}
		if err != nil {
			return Run{}, fmt.Errorf("cssatest: run record %d: %w", len(run.Records), err)
		}
		run.Records = append(run.Records, rec)
	}
}
