package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// seenBox is a built memex, a store and a home of the test's own: the record of what memex
// shows must never reach the home of whoever runs the tests.
// Its config file turns the record on.
type seenBox struct{ bin, home, store, config string }

const (
	seenRuleA = "rules/2026-01-01-always-a.md"
	seenRuleB = "rules/2026-01-02-always-b.md"
	// seenResults is how many entries match "backup": more than 2000 characters hold.
	seenResults = 9
)

func seenResult(i int) string { return fmt.Sprintf("rules/2026-01-1%d-backup-%d.md", i, i) }

func newSeenBox(t *testing.T) seenBox {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	b := seenBox{filepath.Join(dir, "memex"), filepath.Join(dir, "home"), filepath.Join(dir, "store"), filepath.Join(dir, "config.toml")}
	if out, err := exec.Command("go", "build", "-o", b.bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	if err := os.MkdirAll(b.home, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b.config, []byte("record_seen = true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	put := func(path, text string) {
		p := filepath.Join(b.store, path)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	entry := func(title, more, summary string) string {
		return "+++\ntitle = \"" + title + "\"\nstatus = \"active\"\ncreated = 2026-01-01\nsummary = \"" +
			summary + "\"\n" + more + "+++\n\nA body.\n"
	}
	put("memex.toml", "format = 2\n")
	put(seenRuleA, entry("Always a", "always = true\n", "S"))
	put(seenRuleB, entry("Always b", "always = true\n", "S"))
	for i := range seenResults {
		put(seenResult(i), entry(fmt.Sprintf("Backup %d", i), "", strings.Repeat("long ", 50)+"end"))
	}
	return b
}

// run runs memex with only the given variables beside PATH, MEMEX_STORE and MEMEX_CONFIG.
func (b seenBox) run(t *testing.T, env []string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	var out, errb bytes.Buffer
	cmd := exec.Command(b.bin, args...)
	cmd.Dir = filepath.Dir(b.store)
	cmd.Env = append([]string{"PATH=" + os.Getenv("PATH"), "MEMEX_STORE=" + b.store, "MEMEX_CONFIG=" + b.config}, env...)
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	var ee *exec.ExitError
	if err != nil && !errors.As(err, &ee) {
		t.Error(err)
	}
	return out.String(), errb.String(), cmd.ProcessState.ExitCode()
}

func (b seenBox) atHome() []string { return []string{"HOME=" + b.home} }

func (b seenBox) file() string { return filepath.Join(b.home, ".local/state/memex/seen.jsonl") }

// seenPaths checks every line of the record at file and returns the paths, in file order.
func (b seenBox) seenPaths(t *testing.T, file, command string) []string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasSuffix(data, []byte("\n")) {
		t.Fatalf("the record does not end in a line end: %q", data)
	}
	var paths []string
	for line := range strings.Lines(string(data)) {
		var got map[string]string
		if err := json.Unmarshal([]byte(line), &got); err != nil {
			t.Fatalf("line %q: %v", line, err)
		}
		at, err := time.Parse("2006-01-02T15:04:05Z", got["time"])
		if err != nil || time.Since(at).Abs() > time.Hour {
			t.Errorf("time %q is not now in UTC to the second (%v)", got["time"], err)
		}
		if len(got) != 4 || got["command"] != command || got["store"] != b.store {
			t.Errorf("line %q, want time, path, command %q and store %q", line, command, b.store)
		}
		paths = append(paths, got["path"])
	}
	return paths
}

func wantPaths(t *testing.T, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("recorded %q\nwant %q", got, want)
	}
}

// TestSeenOffByDefault: without the setting, and with it false, nothing is made in the home.
func TestSeenOffByDefault(t *testing.T) {
	b := newSeenBox(t)
	for _, config := range []string{"", "record_seen = false\n"} {
		if err := os.WriteFile(b.config, []byte(config), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, args := range [][]string{{"preflight", "--no-sync", "backup"}, {"show", seenRuleA}} {
			if _, stderr, code := b.run(t, b.atHome(), args...); code != 0 {
				t.Fatalf("%q: exit %d, stderr %q", args, code, stderr)
			}
			if made, err := os.ReadDir(b.home); err != nil || len(made) != 0 {
				t.Errorf("config %q, %q: the home holds %v (%v)", config, args, made, err)
			}
		}
	}
}

func TestSeenPreflight(t *testing.T) {
	b := newSeenBox(t)
	out, stderr, code := b.run(t, b.atHome(), "preflight", "--no-sync", "--max-chars", "2000", "backup")
	if code != 0 || stderr != "" {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if !strings.Contains(out, "output budget reached: ") {
		t.Fatalf("no result was dropped, so the test shows nothing:\n%s", out)
	}
	want := []string{seenRuleA, seenRuleB}
	for i := range seenResults {
		if strings.Contains(out, seenResult(i)) {
			want = append(want, seenResult(i))
		}
	}
	if len(want) == 2 || len(want) == 2+seenResults {
		t.Fatalf("want some results printed and some dropped:\n%s", out)
	}
	wantPaths(t, b.seenPaths(t, b.file(), "preflight"), want)
	for path, mode := range map[string]os.FileMode{b.file(): 0o600, filepath.Dir(b.file()): 0o700} {
		if st, err := os.Stat(path); err != nil || st.Mode().Perm() != mode {
			t.Errorf("%s: mode %v, want %v (%v)", path, st.Mode().Perm(), mode, err)
		}
	}
}

func TestSeenPreflightWithoutQuery(t *testing.T) {
	b := newSeenBox(t)
	state := filepath.Join(b.home, "state")
	if _, stderr, code := b.run(t, append(b.atHome(), "XDG_STATE_HOME="+state), "preflight", "--no-sync"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	wantPaths(t, b.seenPaths(t, filepath.Join(state, "memex/seen.jsonl"), "preflight"), []string{seenRuleA, seenRuleB})
	if _, err := os.Stat(b.file()); !os.IsNotExist(err) {
		t.Errorf("XDG_STATE_HOME is set, and the file under HOME: %v", err)
	}
}

func TestSeenShow(t *testing.T) {
	b := newSeenBox(t)
	for _, option := range []string{"", "--path", "--json"} {
		t.Run("show"+option, func(t *testing.T) {
			os.RemoveAll(filepath.Join(b.home, ".local"))
			args := []string{"show", seenResult(1), "2026-09-09-zzzz", "2026-01-01-always-a"}
			if option != "" {
				args = append(args, option)
			}
			out, stderr, code := b.run(t, b.atHome(), args...)
			if code != 1 || out == "" || !strings.HasPrefix(stderr, "memex: no entry \"2026-09-09-zzzz\"") {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, out, stderr)
			}
			wantPaths(t, b.seenPaths(t, b.file(), "show"), []string{seenResult(1), seenRuleA})
		})
	}
}

// TestSeenNotWritten compares each command that cannot record with one that can: the output and
// the exit code are the same, and nothing is written in the store.
func TestSeenNotWritten(t *testing.T) {
	b := newSeenBox(t)
	dir := filepath.Dir(b.store)
	blocked, link := filepath.Join(dir, "blocked"), filepath.Join(dir, "link")
	// A file where the folder should be stops root too, which a mode does not.
	if err := os.WriteFile(blocked, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(b.store, link); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		env  []string
	}{
		{"a folder that cannot be made", []string{"XDG_STATE_HOME=" + blocked}},
		{"neither variable set", nil},
		{"a relative folder", []string{"XDG_STATE_HOME=state"}},
		{"inside the store", []string{"XDG_STATE_HOME=" + b.store + "/state"}},
		{"inside the store through a link", []string{"XDG_STATE_HOME=" + link + "/state"}},
	}
	for _, args := range [][]string{
		{"preflight", "--no-sync", "backup"},
		{"show", seenResult(1), "2026-09-09-zzzz"},
	} {
		out, stderr, code := b.run(t, b.atHome(), args...)
		b.seenPaths(t, b.file(), args[0])
		os.RemoveAll(filepath.Join(b.home, ".local"))
		for _, c := range cases {
			t.Run(args[0]+" "+c.name, func(t *testing.T) {
				o, e, n := b.run(t, c.env, args...)
				if o != out || e != stderr || n != code {
					t.Errorf("exit %d, stdout %q, stderr %q\nwant exit %d, stdout %q, stderr %q", n, o, e, code, out, stderr)
				}
				for _, p := range []string{filepath.Join(b.store, "state"), filepath.Join(dir, "state")} {
					if _, err := os.Lstat(p); !os.IsNotExist(err) {
						t.Errorf("%s was made (%v)", p, err)
					}
				}
			})
		}
	}
}

func TestSeenAtTheSameTime(t *testing.T) {
	b := newSeenBox(t)
	const runs = 20
	var wg sync.WaitGroup
	for range runs {
		wg.Go(func() { b.run(t, b.atHome(), "show", "--path", seenRuleA, seenRuleB) })
	}
	wg.Wait()
	want := slices.Repeat([]string{seenRuleA, seenRuleB}, runs)
	wantPaths(t, b.seenPaths(t, b.file(), "show"), want)
}

// TestSeenBound: at 50 MB the file still grows; above it, it takes the place of the older one,
// once, however many commands find it too large at the same time.
func TestSeenBound(t *testing.T) {
	const limit = 50_000_000
	b := newSeenBox(t)
	older := b.file() + ".1"
	size := func(path string) int64 {
		st, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		return st.Size()
	}
	if err := os.MkdirAll(filepath.Dir(b.file()), 0o700); err != nil {
		t.Fatal(err)
	}
	for path, text := range map[string]string{b.file(): "", older: "older\n"} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Truncate(b.file(), limit); err != nil {
		t.Fatal(err)
	}
	b.run(t, b.atHome(), "show", "--path", seenRuleA)
	full := size(b.file())
	if full <= limit || size(older) != int64(len("older\n")) {
		t.Fatalf("at the limit: the file has %d bytes, the older one %d", full, size(older))
	}
	line := full - limit

	const runs = 20
	var wg sync.WaitGroup
	for range runs {
		wg.Go(func() { b.run(t, b.atHome(), "show", "--path", seenRuleA) })
	}
	wg.Wait()
	if size(older) < full {
		t.Fatalf("the older file has %d bytes, want the %d of the full one", size(older), full)
	}
	// A command that finds another one renaming adds its line to the file it has open.
	if got, want := size(older)-full+size(b.file()), runs*line; got != want {
		t.Errorf("%d bytes recorded, want %d", got, want)
	}
	for _, path := range b.seenPaths(t, b.file(), "show") {
		if path != seenRuleA {
			t.Errorf("recorded %q", path)
		}
	}
}
