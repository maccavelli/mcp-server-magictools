package heap

import (
	"math/rand"
	"slices"
	"testing"
)

type Int int

func (i Int) Less(j Int) bool {
	return i < j
}

func TestHeap(t *testing.T) {
	h := Heap[Int]{}

	for i := 0; i < 20; i++ {
		h.Push(Int(rand.Int() % 100))
	}

	if got := h.Len(); got != 20 {
		t.Fatalf("Len = %d, want 20", got)
	}

	var inOrder []Int
	for h.Len() > 0 {
		inOrder = append(inOrder, h.Pop())
	}

	if !slices.IsSorted(inOrder) {
		t.Errorf("Heap did not return sorted elements: %+v", inOrder)
	}
}

// TestHeap_MaxAndPopLast is the IDX-1 regression: Max()/PopLast() must operate on
// the true maximum, not data[len-1] (an arbitrary leaf in a min-heap).
func TestHeap_MaxAndPopLast(t *testing.T) {
	for trial := 0; trial < 200; trial++ {
		h := Heap[Int]{}
		n := 1 + rand.Intn(30)
		vals := make([]Int, 0, n)
		for i := 0; i < n; i++ {
			v := Int(rand.Intn(1000))
			vals = append(vals, v)
			h.Push(v)
		}
		want := slices.Max(vals)
		if got := h.Max(); got != want {
			t.Fatalf("Max must be the true maximum: got %v, want %v", got, want)
		}
		if got, wantMin := h.Min(), slices.Min(vals); got != wantMin {
			t.Fatalf("Min must be the true minimum: got %v, want %v", got, wantMin)
		}

		got := h.PopLast()
		if got != want {
			t.Fatalf("PopLast must remove and return the true maximum: got %v, want %v", got, want)
		}
		if gotLen := h.Len(); gotLen != n-1 {
			t.Fatalf("Len after PopLast = %d, want %d", gotLen, n-1)
		}

		// Remaining elements: the multiset minus one instance of the max; heap
		// invariant intact (Pop still yields ascending order).
		var rest []Int
		for h.Len() > 0 {
			rest = append(rest, h.Pop())
		}
		if !slices.IsSorted(rest) {
			t.Fatalf("heap invariant broken after PopLast: %v", rest)
		}
	}
}
