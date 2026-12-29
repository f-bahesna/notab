package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// cacheTTL is how long stored data is shown without asking GitHub again.
const cacheTTL = 5 * time.Minute

// cache stores GitHub responses on disk. An empty dir disables it. The files can
// hold private code, so only the current user may read them.
type cache struct{ dir string }

func defaultCache() cache {
	dir, err := os.UserCacheDir()
	if err != nil {
		return cache{}
	}
	return cache{filepath.Join(dir, "notab")}
}

type listEntry struct {
	FetchedAt time.Time
	PRs       []summary
}

type detailEntry struct {
	FetchedAt time.Time
	UpdatedAt time.Time // the list's "updated" time when this was fetched
	Repo      string
	Diff      string
	Detail    detail
}

func listFile(repo string) string {
	return "list_" + strings.ReplaceAll(repo, "/", "_") + ".json"
}

func detailFile(repo string, number int) string {
	return strings.ReplaceAll(repo, "/", "_") + "_" + itoa(number) + ".json"
}

// load reads a cached file into v. A missing or damaged file is a cache miss.
func (c cache) load(name string, v any) bool {
	if c.dir == "" {
		return false
	}
	data, err := os.ReadFile(filepath.Join(c.dir, name))
	return err == nil && json.Unmarshal(data, v) == nil
}

// save is best effort: without a cache notab only gets slower. It writes to a
// temporary file first so a reader never sees a half written one.
func (c cache) save(name string, v any) {
	data, err := json.Marshal(v)
	if c.dir == "" || err != nil || os.MkdirAll(c.dir, 0o700) != nil {
		return
	}
	tmp, err := os.CreateTemp(c.dir, "tmp-*") // created with mode 0600
	if err != nil {
		return
	}
	defer func() { _ = os.Remove(tmp.Name()) }() // no-op after a successful rename
	_, writeErr := tmp.Write(data)
	if closeErr := tmp.Close(); writeErr == nil && closeErr == nil {
		_ = os.Rename(tmp.Name(), filepath.Join(c.dir, name))
	}
}
