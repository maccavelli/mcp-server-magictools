// Package latest is CSSA's latest-record table (0046 row S35): per source,
// the newest stored record of each entity and of each series, as its ring
// stored it, so a snapshot answers with A.2 stored records even after the
// ring has evicted them (row D6: last state kept). It holds ring records and
// no cssa type (row X5).
//
// A kept record is charged as its ring charges it (ring.Cost). A source's
// table has a byte budget, nested in the gateway's total: a new key whose
// record would take either over its limit is refused and counted, as row P4
// refuses a key over its count cap; a replacement for a key already kept is
// always kept, its old charge freed first, even past the limit.
package latest

import (
	"errors"
	"slices"
	"strings"
	"sync"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/ring"
)

// The budgets of row S35.
const (
	// SourceBytes is a source's budget: 2 MiB.
	SourceBytes = 2 << 20
	// GatewayBytes is the gateway's total over its sources: 32 MiB.
	GatewayBytes = 32 << 20
)

// ErrBudget is a new key whose record would take its source, or the
// gateway, over its budget (3007, as row P4).
var ErrBudget = errors.New("latest: budget reached")

// Budget is a byte budget, optionally nested in a parent (the gateway's
// total). Safe for concurrent use.
type Budget struct {
	mu     sync.Mutex
	limit  int64
	used   int64
	parent *Budget
}

// NewBudget returns a budget of limit bytes inside parent (nil for none).
func NewBudget(limit int64, parent *Budget) *Budget { return &Budget{limit: limit, parent: parent} }

// Used is the bytes charged.
func (b *Budget) Used() int64 {
	if b == nil {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.used
}

// charge adds n, refusing when this budget or a parent would go over its
// limit, unless force is set.
func (b *Budget) charge(n int64, force bool) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !force && b.used+n > b.limit {
		return false
	}
	if b.parent != nil && !b.parent.charge(n, force) {
		return false
	}
	b.used += n
	return true
}

func (b *Budget) release(n int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.used -= n
	if b.parent != nil {
		b.parent.release(n)
	}
}

// Key names an entity, by its schema and entity value (row S25), or a series,
// by its series key.
type Key struct {
	Series string
	Schema string
	Entity string
}

// Entity is an entity's key.
func Entity(schema, entity string) Key { return Key{Schema: schema, Entity: entity} }

// Series is a series' key.
func Series(key string) Key { return Key{Series: key} }

func (k Key) isSeries() bool { return k.Series != "" }

// Item is one kept record with its key.
type Item struct {
	Key    Key
	Record ring.Record
}

type entry struct {
	rec ring.Record
	// held is false for a key admitted and not yet put: reads skip it.
	held bool
	// revision orders an entity's records; place (Unix nanoseconds) a
	// series' (its placement time, row D7).
	revision uint64
	place    int64
	cost     int64
}

// Table is one source's latest records. Safe for concurrent use.
type Table struct {
	mu       sync.Mutex
	budget   *Budget
	entries  map[Key]*entry
	overflow int64
}

// New returns a table charging b.
func New(b *Budget) *Table { return &Table{budget: b, entries: map[Key]*entry{}} }

// Admit makes room for k's record of cost bytes before the store that puts
// it: a key already present is admitted at no charge; a new one is charged
// now, held empty until its Put, or refused with ErrBudget and counted. fresh
// reports a new key, which Cancel drops when the store does not put it.
func (t *Table) Admit(k Key, cost int) (fresh bool, err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, ok := t.entries[k]; ok {
		return false, nil
	}
	if !t.budget.charge(int64(cost), false) {
		t.overflow++
		return false, ErrBudget
	}
	t.entries[k] = &entry{cost: int64(cost)}
	return true, nil
}

// Cancel drops k when it is still held empty: a store that admitted k and
// then refused its record.
func (t *Table) Cancel(k Key) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if e, ok := t.entries[k]; ok && !e.held {
		t.budget.release(e.cost)
		delete(t.entries, k)
	}
}

// PutEntity keeps rec as entity k's record unless a record of a greater
// revision is kept.
func (t *Table) PutEntity(k Key, rec ring.Record, revision uint64) {
	t.put(k, rec, func(e *entry) bool { return !e.held || revision >= e.revision }, func(e *entry) { e.revision = revision })
}

// PutSeries keeps rec as series k's record unless a record placed later is
// kept; on equal placement the later position wins.
func (t *Table) PutSeries(k Key, rec ring.Record, place int64) {
	t.put(k, rec, func(e *entry) bool {
		return !e.held || place > e.place || (place == e.place && rec.Position >= e.rec.Position)
	}, func(e *entry) { e.place = place })
}

// put replaces k's record when newer says so: the old charge is freed and
// the new one charged, past the budget if need be (row S35's residual). A
// key never admitted is charged the same way.
func (t *Table) put(k Key, rec ring.Record, newer func(*entry) bool, set func(*entry)) {
	t.mu.Lock()
	defer t.mu.Unlock()
	e := t.entries[k]
	if e == nil {
		e = &entry{}
		t.entries[k] = e
	} else if !newer(e) {
		return
	}
	cost := int64(ring.Cost(len(rec.Body), rec.InstanceID))
	t.budget.release(e.cost)
	t.budget.charge(cost, true)
	e.rec, e.held, e.cost = rec, true, cost
	set(e)
}

// Drop removes k and frees its charge.
func (t *Table) Drop(k Key) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if e, ok := t.entries[k]; ok {
		t.budget.release(e.cost)
		delete(t.entries, k)
	}
}

// Clear removes every key and frees their charges: the source's stores are
// released (row D26).
func (t *Table) Clear() {
	t.mu.Lock()
	defer t.mu.Unlock()
	for k, e := range t.entries {
		t.budget.release(e.cost)
		delete(t.entries, k)
	}
}

// Bytes is the table's charge.
func (t *Table) Bytes() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	n := int64(0)
	for _, e := range t.entries {
		n += e.cost
	}
	return int(n)
}

// Overflow counts new keys refused at the budget (row P4).
func (t *Table) Overflow() int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.overflow
}

// Entities returns the entities' kept records, ordered by schema, then
// entity (row S25).
func (t *Table) Entities() []Item {
	out := t.items(false)
	slices.SortFunc(out, func(a, b Item) int {
		if a.Key.Schema != b.Key.Schema {
			return strings.Compare(a.Key.Schema, b.Key.Schema)
		}
		return strings.Compare(a.Key.Entity, b.Key.Entity)
	})
	return out
}

// SeriesRecords returns the series' kept records, ordered by series key.
func (t *Table) SeriesRecords() []Item {
	out := t.items(true)
	slices.SortFunc(out, func(a, b Item) int { return strings.Compare(a.Key.Series, b.Key.Series) })
	return out
}

func (t *Table) items(series bool) []Item {
	t.mu.Lock()
	defer t.mu.Unlock()
	var out []Item
	for k, e := range t.entries {
		if e.held && k.isSeries() == series {
			out = append(out, Item{Key: k, Record: e.rec})
		}
	}
	return out
}
