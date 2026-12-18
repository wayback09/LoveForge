package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func envOf(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestSaveDirForOS(t *testing.T) {
	linux := SaveDirForOS("linux", "my-game", envOf(map[string]string{"HOME": "/home/u"}))
	if want := filepath.Join("/home/u", ".local", "share", "love", "my-game"); linux != want {
		t.Errorf("linux = %q, want %q", linux, want)
	}
	xdg := SaveDirForOS("linux", "my-game", envOf(map[string]string{"HOME": "/home/u", "XDG_DATA_HOME": "/xdg/data"}))
	if want := filepath.Join("/xdg/data", "love", "my-game"); xdg != want {
		t.Errorf("linux xdg = %q, want %q", xdg, want)
	}
	win := SaveDirForOS("windows", "my-game", envOf(map[string]string{"APPDATA": `C:\Users\u\AppData\Roaming`}))
	if !strings.HasSuffix(win, filepath.Join("LOVE", "my-game")) {
		t.Errorf("windows = %q", win)
	}
	mac := SaveDirForOS("darwin", "my-game", envOf(map[string]string{"HOME": "/Users/u"}))
	if want := filepath.Join("/Users/u", "Library", "Application Support", "LOVE", "my-game"); mac != want {
		t.Errorf("darwin = %q, want %q", mac, want)
	}
}

func TestIdentityFromConf(t *testing.T) {
	p := &Project{Root: t.TempDir(), Slug: "fallback-game"}
	if err := os.WriteFile(filepath.Join(p.Root, "conf.lua"), []byte("function love.conf(t)\n t.identity = \"my-game\"\nend\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := p.Identity(); got != "my-game" {
		t.Errorf("Identity() = %q, want my-game", got)
	}
	p2 := &Project{Root: t.TempDir(), Slug: "fallback-game"}
	if got := p2.Identity(); got != "fallback-game" {
		t.Errorf("Identity() fallback = %q", got)
	}
}
