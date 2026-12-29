// Package ataupdate keeps CurseForge addons installed through the launcher up
// to date. It has no network or game code so it can be tested on its own.
package ataupdate

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Interval is how often the launcher looks for new versions.
const Interval = 5 * 24 * time.Hour

// Item is an addon installed from CurseForge.
type Item struct {
	Instance     string   `json:"instance"`
	ModID        int64    `json:"modId"`
	FileID       int64    `json:"fileId"`
	ReleaseType  int64    `json:"releaseType"` // 1 release, 2 beta, 3 alpha
	Route        string   `json:"route"`       // "package" or "import"
	Player       string   `json:"player"`
	FileName     string   `json:"fileName"`
	GameVersions []string `json:"gameVersions"`
}

// File is a published file of a project.
type File struct {
	ID           int64
	ReleaseType  int64
	FileName     string
	URL          string
	Date         time.Time
	Available    bool
	GameVersions []string
}

// State is what is saved between runs.
type State struct {
	Disabled  bool      `json:"disabled"`
	LastCheck time.Time `json:"lastCheck"`
	Items     []Item    `json:"items"`
	Log       []string  `json:"log"`
}

// Load reads the state; a missing file is an empty state.
func Load(path string) (State, error) {
	var s State
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	return s, json.Unmarshal(b, &s)
}

// Save writes the state without leaving a half written file.
func Save(path string, s State) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func same(a, b Item) bool {
	return strings.EqualFold(a.Instance, b.Instance) && a.ModID == b.ModID && a.Player == b.Player
}

// Track records an installed addon, replacing an earlier record of it.
func (s *State) Track(item Item) {
	for i := range s.Items {
		if same(s.Items[i], item) {
			s.Items[i] = item
			return
		}
	}
	s.Items = append(s.Items, item)
}

// Due reports whether an automatic check should run now.
func (s State) Due(now time.Time) bool {
	return !s.Disabled && len(s.Items) > 0 && now.Sub(s.LastCheck) >= Interval
}

func ext(name string) string { return strings.ToLower(filepath.Ext(name)) }

func compatible(f File, item Item, game string) bool {
	if len(f.GameVersions) == 0 {
		return true
	}
	for _, v := range f.GameVersions {
		if game == v || strings.HasPrefix(game, v+".") {
			return true
		}
		for _, old := range item.GameVersions {
			if v == old {
				return true
			}
		}
	}
	return false
}

// Newest picks the file that should replace item, if any: newer than the
// installed one, same kind, no less stable and made for this game version.
func Newest(files []File, item Item, game string) (File, bool) {
	var installed time.Time
	for _, f := range files {
		if f.ID == item.FileID {
			installed = f.Date
		}
	}
	var best File
	found := false
	for _, f := range files {
		newer := f.ID > item.FileID
		if !installed.IsZero() {
			newer = f.Date.After(installed)
		}
		stable := item.ReleaseType == 0 || f.ReleaseType <= item.ReleaseType
		if f.ID == item.FileID || !newer || !stable || !f.Available || f.URL == "" ||
			ext(f.FileName) != ext(item.FileName) || !compatible(f, item, game) {
			continue
		}
		if !found || f.Date.After(best.Date) {
			best, found = f, true
		}
	}
	return best, found
}

// Deps are the actions a check needs.
type Deps struct {
	Files       func(modID int64) ([]File, error)
	GameVersion func(instance string) (string, bool) // false: instance is gone
	Install     func(item Item, file File) error
}

// Run checks every tracked addon and installs newer versions. It returns the
// updated items (new file recorded) and a line per thing that happened.
func Run(items []Item, deps Deps) (updated []Item, log []string, reached bool) {
	reached = len(items) == 0
	for _, item := range items {
		game, ok := deps.GameVersion(item.Instance)
		if !ok {
			reached = true
			continue
		}
		files, err := deps.Files(item.ModID)
		if err != nil {
			log = append(log, item.FileName+": sem resposta do CurseForge")
			continue
		}
		reached = true
		file, ok := Newest(files, item, game)
		if !ok {
			continue
		}
		if err := deps.Install(item, file); err != nil {
			log = append(log, item.FileName+": falhou ("+err.Error()+")")
			continue
		}
		log = append(log, item.FileName+" -> "+file.FileName+" ("+item.Instance+")")
		item.FileID, item.FileName, item.ReleaseType, item.GameVersions = file.ID, file.FileName, file.ReleaseType, file.GameVersions
		updated = append(updated, item)
	}
	return updated, log, reached
}
