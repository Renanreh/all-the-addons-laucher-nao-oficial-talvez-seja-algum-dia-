package ataupdate

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestUpdateFlow(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, 1, d, 0, 0, 0, 0, time.UTC) }
	files := []File{
		{ID: 1, ReleaseType: 1, FileName: "a1.mcaddon", URL: "u", Date: day(1), Available: true, GameVersions: []string{"1.21"}},
		{ID: 2, ReleaseType: 1, FileName: "a2.mcaddon", URL: "u", Date: day(2), Available: true, GameVersions: []string{"1.21"}},
		{ID: 3, ReleaseType: 3, FileName: "a3.mcaddon", URL: "u", Date: day(3), Available: true},
		{ID: 4, ReleaseType: 1, FileName: "a4.zip", URL: "u", Date: day(4), Available: true},
		{ID: 5, ReleaseType: 1, FileName: "a5.mcaddon", URL: "u", Date: day(5), Available: true, GameVersions: []string{"9.0"}},
	}
	path := filepath.Join(t.TempDir(), "x", "state.json")
	s, err := Load(path)
	if err != nil || s.Due(day(30)) {
		t.Fatal("empty state", err)
	}
	s.Track(Item{Instance: "A", ModID: 7, FileID: 1, ReleaseType: 1, Route: "import", FileName: "a1.mcaddon"})
	s.Track(Item{Instance: "a", ModID: 7, FileID: 1, ReleaseType: 1, Route: "import", FileName: "a1.mcaddon"})
	if len(s.Items) != 1 {
		t.Fatal("tracked twice")
	}
	s.LastCheck = day(10)
	if s.Due(day(14)) || !s.Due(day(15)) {
		t.Fatal("interval")
	}
	if err := Save(path, s); err != nil {
		t.Fatal(err)
	}
	if err := Save(path, s); err != nil {
		t.Fatal("second save", err)
	}
	installed := 0
	deps := Deps{
		Files:       func(int64) ([]File, error) { return files, nil },
		GameVersion: func(string) (string, bool) { return "1.21.90", true },
		Install:     func(Item, File) error { installed++; return nil },
	}
	updated, log, reached := Run(s.Items, deps)
	if !reached || installed != 1 || len(updated) != 1 || updated[0].FileID != 2 || len(log) != 1 {
		t.Fatalf("run: %v %v %d", updated, log, installed)
	}
	if again, _, _ := Run(updated, deps); len(again) != 0 {
		t.Fatal("updated again")
	}
	deps.Files = func(int64) ([]File, error) { return nil, errors.New("offline") }
	if _, _, reached := Run(s.Items, deps); reached {
		t.Fatal("offline counted as a check")
	}
}
