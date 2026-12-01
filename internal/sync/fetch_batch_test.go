package sync

import (
	"testing"

	"github.com/hkdb/aerion/internal/message"
)

func TestSelectBodyBatch(t *testing.T) {
	kb := func(n int) int { return n * 1024 }
	cands := []message.MessageWithSize{
		{ID: "a", Size: kb(100)},
		{ID: "b", Size: kb(100)},
		{ID: "c", Size: 0}, // unknown size → counted as 10 KB
		{ID: "d", Size: kb(100)},
	}
	none := map[string]struct{}{}

	t.Run("count limit", func(t *testing.T) {
		ids, _ := selectBodyBatch(cands, none, 2, 1<<30)
		if len(ids) != 2 || ids[0] != "a" || ids[1] != "b" {
			t.Fatalf("got %v, want [a b]", ids)
		}
	})

	t.Run("byte limit with unknown size", func(t *testing.T) {
		// 100 + 100 + 10 = 210 KB fits in 220 KB; d would push it over.
		ids, total := selectBodyBatch(cands, none, 50, int64(kb(220)))
		if len(ids) != 3 || ids[2] != "c" {
			t.Fatalf("got %v, want [a b c]", ids)
		}
		if total != int64(kb(210)) {
			t.Fatalf("total %d, want %d", total, kb(210))
		}
	})

	t.Run("oversized first message still taken", func(t *testing.T) {
		ids, _ := selectBodyBatch(cands, none, 50, int64(kb(50)))
		if len(ids) != 1 || ids[0] != "a" {
			t.Fatalf("got %v, want [a]", ids)
		}
	})

	t.Run("skips attempted", func(t *testing.T) {
		attempted := map[string]struct{}{"a": {}, "b": {}}
		ids, _ := selectBodyBatch(cands, attempted, 50, 1<<30)
		if len(ids) != 2 || ids[0] != "c" || ids[1] != "d" {
			t.Fatalf("got %v, want [c d]", ids)
		}
	})

	t.Run("all attempted yields nothing", func(t *testing.T) {
		attempted := map[string]struct{}{"a": {}, "b": {}, "c": {}, "d": {}}
		ids, total := selectBodyBatch(cands, attempted, 50, 1<<30)
		if len(ids) != 0 || total != 0 {
			t.Fatalf("got %v (%d bytes), want empty", ids, total)
		}
	})
}
