package state

import (
	"fmt"
	"testing"
	"time"
)

// TestStoreKeysBySchema is row S25 (record pass 14; owner ruling "Key by
// (schemaId, entity) (Recommended)"): one entity value under two schemas is
// two entities; the list is sorted by schema, then entity; and row P8's
// tie-break compares the schema first, then the entity.
func TestStoreKeysBySchema(t *testing.T) {
	s := New(8, Producer)
	a, b := ent("shared", 1, 0), ent("shared", 1, 0)
	b.SchemaID = "provider.availability"
	for _, e := range []Entity{b, a} {
		if _, err := s.Put(e, t0); err != nil {
			t.Errorf("FAIL %s/%s, revision 1: %v", e.SchemaID, e.Key, err)
		}
	}
	var got []string
	for _, v := range s.List(t0) {
		got = append(got, v.SchemaID+"/"+v.Key)
	}
	if fmt.Sprint(got) != "[peer.connection/shared provider.availability/shared]" {
		t.Errorf("FAIL entities %v, want one per schema, sorted by schema", got)
	}
	// P8 at the cap with two expired entities of equal time: the lower
	// (schemaId, entity) is evicted. By entity alone ("a" < "z") the other
	// would go.
	now := t0.Add(time.Minute)
	q := New(2, Producer)
	x, y := ent("z", 1, 0), ent("a", 1, 0)
	x.SchemaID, y.SchemaID = "a.schema", "b.schema"
	x.ExpiresAt, y.ExpiresAt = t0, t0
	for _, e := range []Entity{x, y} {
		if _, err := q.Put(e, now); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := q.Put(ent("new", 1, 1), now); err != nil {
		t.Fatal(err)
	}
	got = got[:0]
	for _, v := range q.List(now) {
		got = append(got, v.SchemaID+"/"+v.Key)
	}
	if fmt.Sprint(got) != "[b.schema/a peer.connection/new]" {
		t.Errorf("FAIL after the tie-break: %v, want a.schema/z evicted", got)
	}
}
