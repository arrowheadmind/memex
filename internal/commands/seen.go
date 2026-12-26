package commands

import (
	"os"
	"path/filepath"
	"time"

	"github.com/arrowheadmind/memex/internal/config"
	"github.com/arrowheadmind/memex/internal/jsonx"
	"github.com/arrowheadmind/memex/internal/store"
)

// recordSeen appends one line for each entry the command printed to the record of SPEC §3.4.
// It is called after the output, and a failure is silent: the record must never cost a reader
// the entries.
func (e *Env) recordSeen(command, root string, entries []*store.Entry) {
	path := config.SeenPath(e.Getenv, root)
	if path == "" || len(entries) == 0 {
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
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	// One write in append mode: the lines of commands running at the same time do not mix.
	f.Write(lines)
}
