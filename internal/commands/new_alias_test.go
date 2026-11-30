package commands

import (
	"reflect"
	"testing"

	"github.com/arrowheadmind/memex/internal/entry"
	"github.com/arrowheadmind/memex/internal/spec"
	"github.com/arrowheadmind/memex/internal/store"
)

func TestJournalLinkRefusals(t *testing.T) {
	target := &store.Entry{File: store.File{ID: "2026-01-10-target", Type: spec.LookupType("rule")},
		Fields: entry.Fields{"aliases": []string{"notes/target.md", "shared"}}}
	other := &store.Entry{File: store.File{ID: "2026-01-10-other", Type: spec.LookupType("rule")},
		Fields: entry.Fields{"aliases": []string{"shared"}}}
	p := &prepared{typ: spec.LookupType("journal"), id: "2026-01-15-journal",
		fields: entry.Fields{"aliases": []string{"notes/self.md"}},
		body: "[[notes/target.md]]\n`[[notes/target.md]]`\n```\n[[notes/target.md]]\n```\n[[shared]]\n[[notes/self.md]]\n[[2026-01-10-target]]\n" +
			"[[rules/2026-01-10-target.md]] [[tasks/gone-entry]] [[journal/2026-01-15-journal]]\n" +
			"[[ -f x ]] [[links]] [[2026-01-10-nope]] `[[tasks/gone-entry]]`\n"}
	want := []linkRefusal{
		{target: "notes/target.md", line: 1, id: "2026-01-10-target"},
		{target: "notes/self.md", line: 7, id: "2026-01-15-journal"},
		{target: "rules/2026-01-10-target.md", line: 9, id: "2026-01-10-target", broken: true},
		{target: "tasks/gone-entry", line: 9, broken: true},
		{target: "journal/2026-01-15-journal", line: 9, id: "2026-01-15-journal", broken: true},
	}
	if got := journalLinkRefusals(p, []*store.Entry{target, other}); !reflect.DeepEqual(got, want) {
		t.Fatalf("journalLinkRefusals() = %#v, want %#v", got, want)
	}
	p.typ = spec.LookupType("rule")
	if got := journalLinkRefusals(p, []*store.Entry{target}); got != nil {
		t.Fatalf("rule link refusals = %#v, want nil", got)
	}
}

func TestLinkRefusalMessage(t *testing.T) {
	for _, c := range []struct {
		r    linkRefusal
		want string
	}{
		{linkRefusal{target: "a.md", line: 2, id: "2026-01-10-a"}, "memex: [[a.md]] on line 2 of the body resolves through an alias; a journal body cannot change once it is committed, so link [[2026-01-10-a]] instead"},
		{linkRefusal{target: "tasks/a", line: 3, id: "2026-01-10-a", broken: true}, "memex: [[tasks/a]] on line 3 of the body names no entry; a journal body cannot change once it is committed, so link [[2026-01-10-a]] instead"},
		{linkRefusal{target: "tasks/a", line: 4, broken: true}, "memex: [[tasks/a]] on line 4 of the body names no entry; a journal body cannot change once it is committed, so link the id of an entry, or put it in backticks if it is not a link"},
	} {
		if got := c.r.message(); got != c.want {
			t.Errorf("message() = %q, want %q", got, c.want)
		}
	}
}
