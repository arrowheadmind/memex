package store

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/arrowheadmind/memex/internal/gitx"
)

func TestAddedOrder(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	root := t.TempDir()
	setGitEnv(t, t.TempDir())
	g := gitx.New(root, 0)
	run := func(args ...string) {
		t.Helper()
		if _, err := g.Run(args...); err != nil {
			t.Fatal(err)
		}
	}
	put := func(p string) {
		t.Helper()
		os.MkdirAll(filepath.Join(root, filepath.Dir(p)), 0o755)
		if err := os.WriteFile(filepath.Join(root, p), []byte(p), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	paths := []string{"rules/a.md", "rules/b.md", "rules/c.md", "tasks/d.md", "rules/new.md"}
	run("init", "-q")
	if got, err := AddedOrder(g, paths, time.Time{}); err != nil || len(got) != 0 {
		t.Fatalf("no commits: %v, %v", got, err)
	}
	put("rules/b.md")
	put("tasks/d.md")
	run("add", "-A")
	run("commit", "-q", "-m", "1") // b and d in one commit
	put("rules/a.md")
	run("add", "-A")
	run("commit", "-q", "-m", "2")
	run("commit", "-q", "--allow-empty", "-m", "3")
	run("rm", "-q", "rules/b.md")
	run("commit", "-q", "-m", "4")
	put("rules/b.md")
	put("rules/c.md")
	run("add", "-A")
	run("commit", "-q", "-m", "5") // b again, and c
	put("rules/a.md.bak")          // an edit elsewhere does not move a
	put("rules/new.md")            // not committed: absent
	want := map[string]int{"rules/b.md": 0, "rules/c.md": 0, "rules/a.md": 1, "tasks/d.md": 2}
	for _, since := range []time.Time{{}, time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)} {
		got, err := AddedOrder(g, paths, since)
		if err != nil || !maps.Equal(got, want) {
			t.Errorf("since %v: %v, %v; want %v", since, got, err, want)
		}
	}
}
