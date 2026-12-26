package commands

import (
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/unix"

	"github.com/arrowheadmind/memex/internal/config"
	"github.com/arrowheadmind/memex/internal/jsonx"
	"github.com/arrowheadmind/memex/internal/store"
)

// maxSeen is the size in bytes above which the record starts a new file (SPEC §3.4).
const maxSeen = 50_000_000

// recordSeen appends one line for each entry the command printed to the record of SPEC §3.4,
// when the operator has turned it on. It is called after the output, and a failure is silent: the record must never cost a reader
// the entries.
func (e *Env) recordSeen(cfg *config.Config, command, root string, entries []*store.Entry) {
	if !cfg.RecordSeen || len(entries) == 0 {
		return
	}
	path := config.SeenPath(e.Getenv, root)
	if path == "" {
		return
	}
	now := jsonx.String(e.Now().UTC().Format(time.RFC3339))
	var lines []byte
	for _, en := range entries {
		lines = append(lines, jsonx.Encode(jsonx.Object{
			{Key: "time", Value: now},
			{Key: "command", Value: jsonx.String(command)},
			{Key: "path", Value: jsonx.String(en.Path)},
			{Key: "store", Value: jsonx.String(root)},
		})...)
	}
	if os.MkdirAll(filepath.Dir(path), 0o700) != nil {
		return
	}
	f, err := openSeen(path)
	if err == nil && setAside(f, path) {
		f.Close()
		f, err = openSeen(path)
	}
	if err != nil {
		return
	}
	defer f.Close()
	// One write in append mode: the lines of commands running at the same time do not mix.
	f.Write(lines)
}

func openSeen(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
}

// setAside renames the record at path, open as f, over the older one when it is too large, and
// reports whether path has to be opened again. Of the commands that find the same file too large,
// only one may rename: a second rename would put the new file over the full one.
func setAside(f *os.File, path string) bool {
	full, err := f.Stat()
	if err != nil || full.Size() <= maxSeen {
		return false
	}
	if unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB) != nil {
		return false // another command is renaming it: the lines go to the file that is open
	}
	if now, err := os.Stat(path); err != nil || !os.SameFile(full, now) {
		return true
	}
	return os.Rename(path, path+".1") == nil
}
