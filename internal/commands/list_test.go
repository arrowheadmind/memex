package commands

import (
	"slices"
	"testing"
	"time"

	"github.com/arrowheadmind/memex/internal/entry"
	"github.com/arrowheadmind/memex/internal/store"
)

func TestSortList(t *testing.T) {
	mk := func(id, created string) *store.Entry {
		d, _ := time.Parse(time.DateOnly, created)
		return &store.Entry{File: store.File{ID: id, Path: "rules/" + id + ".md"}, Fields: entry.Fields{"created": d}}
	}
	ids := func(sel []*store.Entry) []string {
		var out []string
		for _, en := range sel {
			out = append(out, en.ID)
		}
		return out
	}
	entries := func() []*store.Entry {
		return []*store.Entry{mk("a", "2026-01-15"), mk("z", "2026-01-15"), mk("m", "2026-01-15"),
			mk("old1", "2026-01-10"), mk("old2", "2026-01-10"), mk("lone", "2026-01-12")}
	}
	order := map[string]int{"rules/a.md": 3, "rules/z.md": 1, "rules/old1.md": 9, "rules/old2.md": 8}
	var asked []string
	var askedSince time.Time
	added := func(paths []string, since time.Time) map[string]int {
		asked, askedSince = paths, since
		out := map[string]int{}
		for _, p := range paths {
			if n, ok := order[p]; ok {
				out[p] = n
			}
		}
		return out
	}
	sel := entries()
	sortList(sel, 0, added)
	if want := []string{"m", "z", "a", "lone", "old2", "old1"}; !slices.Equal(ids(sel), want) {
		t.Errorf("order %v, want %v", ids(sel), want)
	}
	if want := []string{"rules/a.md", "rules/m.md", "rules/z.md", "rules/old1.md", "rules/old2.md"}; !slices.Equal(asked, want) || askedSince.Format(time.DateOnly) != "2026-01-10" {
		t.Errorf("asked %v since %v", asked, askedSince)
	}
	// Only the groups that reach into the limit are asked about; the rest stay in id order.
	sel = entries()
	sortList(sel, 2, added)
	if want := []string{"m", "z", "a", "lone", "old1", "old2"}; !slices.Equal(ids(sel), want) {
		t.Errorf("limit 2: order %v, want %v", ids(sel), want)
	}
	if want := []string{"rules/a.md", "rules/m.md", "rules/z.md"}; !slices.Equal(asked, want) {
		t.Errorf("limit 2: asked %v", asked)
	}
	// Without git history the order is by id.
	sel = entries()
	sortList(sel, 0, func([]string, time.Time) map[string]int { return nil })
	if want := []string{"a", "m", "z", "lone", "old1", "old2"}; !slices.Equal(ids(sel), want) {
		t.Errorf("no history: order %v, want %v", ids(sel), want)
	}
}
