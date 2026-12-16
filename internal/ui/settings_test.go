package ui

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/loveforge/loveforge/internal/console"
)

func TestSettingsRoundtripAndDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "loveforge", "settings.json")

	// Missing file yields sane defaults.
	s := loadSettingsFrom(path)
	if !s.ShowGrid || !s.Snap || !s.AutoCompile || !s.ConfirmDelete {
		t.Fatalf("defaults not applied: %+v", s)
	}
	if s.Accent != "blue" || s.DefaultTool != "brush" {
		t.Fatalf("defaults accent/tool: %q %q", s.Accent, s.DefaultTool)
	}

	s.Accent = "rose"
	s.LovePath = "/usr/bin/love"
	s.WindowW, s.WindowH = 1600, 900
	if err := saveSettingsTo(path, s); err != nil {
		t.Fatal(err)
	}
	got := loadSettingsFrom(path)
	if got.Accent != "rose" || got.LovePath != "/usr/bin/love" || got.WindowW != 1600 {
		t.Fatalf("roundtrip mismatch: %+v", got)
	}
}

func TestAddRecentDedupesAndCaps(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := &App{console: console.New(16), settings: defaultSettings()}
	base := t.TempDir()
	proj := func(n string) string { return filepath.Join(base, n) }
	for i := 0; i < 10; i++ {
		a.addRecent(proj(fmt.Sprintf("proj-%d", i)))
	}
	if len(a.settings.RecentProjects) != 8 {
		t.Fatalf("recents len = %d, want 8", len(a.settings.RecentProjects))
	}
	if a.settings.RecentProjects[0] != proj("proj-9") {
		t.Fatalf("recents[0] = %q, want newest first", a.settings.RecentProjects[0])
	}
	a.addRecent(proj("proj-9"))
	count := 0
	for _, r := range a.settings.RecentProjects {
		if r == proj("proj-9") {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("duplicate recent kept: %d", count)
	}
	// Persisted.
	got := loadSettingsFrom(settingsPath())
	if len(got.RecentProjects) != 8 || got.RecentProjects[0] != proj("proj-9") {
		t.Fatalf("persisted recents mismatch: %v", got.RecentProjects)
	}
}
