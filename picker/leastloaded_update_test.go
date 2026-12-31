package picker

import (
	"testing"

	"github.com/bufbuild/httplb/conn"
	"github.com/bufbuild/httplb/internal/conns"
)

// A connection added by update's fast path must be sifted into place like any
// other heap push. Before the fix it was appended with h.Push, which only
// appends: with every existing connection holding one in-flight request, the
// new idle connection stayed at the bottom and the next Pick handed back a busy
// one.
func TestLeastLoadedUpdatePushPath(t *testing.T) {
	t.Parallel()

	all := func(ids ...string) conn.Conns {
		c := make([]conn.Conn, len(ids))
		for i, id := range ids {
			c[i] = dummyConn{id: id}
		}
		return conns.FromSlice(c)
	}

	heap := newConnHeap(all("a", "b", "c", "d", "e", "f"))
	for i := range 6 {
		heap.acquire(uint64(i + 1))
	}

	// One addition, no removals: the branch that used to skip the sift-up.
	heap.update(all("a", "b", "c", "d", "e", "f", "g"))

	for i, item := range *heap {
		if i == 0 {
			continue
		}
		if parent := (*heap)[(i-1)/2]; parent.load > item.load {
			t.Fatalf("heap invariant broken at index %d: parent load %d > child load %d", i, parent.load, item.load)
		}
	}

	if got := connID(heap.acquire(7).conn); got != "g" {
		t.Fatalf("first pick after update = %q, want the only idle connection %q", got, "g")
	}
}
