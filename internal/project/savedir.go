package project

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// Identity returns the project's LÖVE save-directory identity: the
// t.identity value from conf.lua, falling back to the project slug.
func (p *Project) Identity() string {
	if data, err := os.ReadFile(filepath.Join(p.Root, "conf.lua")); err == nil {
		if m := identityRE.FindSubmatch(data); m != nil {
			if id := strings.TrimSpace(string(m[1])); id != "" {
				return id
			}
		}
	}
	if p.Slug != "" {
		return p.Slug
	}
	return "loveforge-game"
}

var identityRE = regexp.MustCompile(`t\.identity\s*=\s*"([^"]+)"`)

// SaveDirForOS returns LÖVE's per-OS save directory for an identity,
// mirroring love.filesystem's convention:
//
//	Linux:   $XDG_DATA_HOME/love/<id>        (or ~/.local/share/love/<id>)
//	Windows: %APPDATA%/LOVE/<id>
//	macOS:   ~/Library/Application Support/LOVE/<id>
//
// getenv supplies environment variables (os.Getenv in production).
func SaveDirForOS(goos, identity string, getenv func(string) string) string {
	home := getenv("HOME")
	if goos == "windows" {
		if appdata := getenv("APPDATA"); appdata != "" {
			return filepath.Join(appdata, "LOVE", identity)
		}
		return filepath.Join(home, "AppData", "Roaming", "LOVE", identity)
	}
	if goos == "darwin" {
		return filepath.Join(home, "Library", "Application Support", "LOVE", identity)
	}
	// linux and everything else
	if xdg := getenv("XDG_DATA_HOME"); xdg != "" {
		return filepath.Join(xdg, "love", identity)
	}
	return filepath.Join(home, ".local", "share", "love", identity)
}

// SaveDir returns this project's LÖVE save directory on the host OS.
func (p *Project) SaveDir() string {
	return SaveDirForOS(runtime.GOOS, p.Identity(), os.Getenv)
}

// StateDir is the loveforge-state directory inside the save dir, where the
// editor writes reload markers and the runtime writes debug dumps. Using
// the save dir (instead of the project folder) works for fused exports
// launched from anywhere.
func (p *Project) StateDir() string {
	return filepath.Join(p.SaveDir(), ReloadDir)
}
