package sync

import "testing"

func TestMergeUnread(t *testing.T) {
	cases := []struct {
		name                                     string
		serverUnseen, total, base, current, want int
		ok                                       bool
	}{
		{"no local change keeps server value", 3, 10, 3, 3, 3, true},
		{"last unread read during sync", 1, 10, 1, 0, 0, true},
		{"last unread deleted during sync", 1, 10, 1, 0, 0, true},
		{"local read plus new mail arrived", 2, 10, 1, 0, 1, true},
		{"local unread flip during sync", 0, 10, 0, 1, 1, true},
		{"floors at zero", 0, 10, 2, 0, 0, true},
		{"caps at total", 2, 2, 0, 5, 2, true},
		{"implausible server value rejected", 11, 10, 1, 1, 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := mergeUnread(c.serverUnseen, c.total, c.base, c.current)
			if ok != c.ok || got != c.want {
				t.Fatalf("mergeUnread(%d,%d,%d,%d) = (%d,%v), want (%d,%v)",
					c.serverUnseen, c.total, c.base, c.current, got, ok, c.want, c.ok)
			}
		})
	}
}
