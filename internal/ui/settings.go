package ui

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/egoist/mygo/ui"
	"github.com/loveforge/loveforge/internal/console"
	"github.com/loveforge/loveforge/internal/project"
	"github.com/loveforge/loveforge/internal/runner"
)

// appSettings are editor preferences, persisted outside any project at
// <UserConfigDir>/loveforge/settings.json. Project settings live in
// project.json; these are per-machine/per-user editor choices.
type appSettings struct {
	// LovePath overrides the LÖVE binary used for playtests/exports
	// (empty = LOVE env or PATH lookup).
	LovePath string `json:"lovePath,omitempty"`
	// DefaultTool is the active canvas tool at launch (brush default).
	DefaultTool string `json:"defaultTool,omitempty"`
	// ShowGrid and Snap are the map defaults at launch.
	ShowGrid bool `json:"showGrid"`
	Snap     bool `json:"snap"`
	// AutoCompile compiles event sheets on every save (default true).
	AutoCompile bool `json:"autoCompile"`
	// ConfirmDelete asks before destructive deletions (default true).
	ConfirmDelete bool `json:"confirmDelete"`
	// Accent names the accent preset: blue | rose | green | purple | orange.
	Accent string `json:"accent,omitempty"`
	// Window geometry restored on launch (0 = unset).
	WindowX, WindowY, WindowW, WindowH int
	// RecentProjects lists recently opened project dirs, newest first.
	RecentProjects []string `json:"recentProjects,omitempty"`
}

func defaultSettings() appSettings {
	return appSettings{
		DefaultTool:   "brush",
		ShowGrid:      true,
		Snap:          true,
		AutoCompile:   true,
		ConfirmDelete: true,
		Accent:        "blue",
	}
}

func settingsPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "loveforge", "settings.json")
}

func loadSettingsFrom(path string) appSettings {
	s := defaultSettings()
	data, err := os.ReadFile(path)
	if err == nil {
		_ = json.Unmarshal(data, &s) // partial files keep defaults
	}
	if s.Accent == "" {
		s.Accent = "blue"
	}
	if s.DefaultTool == "" {
		s.DefaultTool = "brush"
	}
	return s
}

func saveSettingsTo(path string, s appSettings) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return project.WriteFileAtomic(path, data, 0o644)
}

func (a *App) saveSettings() {
	if err := saveSettingsTo(settingsPath(), a.settings); err != nil {
		a.console.Add(console.Warn, "settings: "+err.Error())
	}
}

// addRecent records root at the front of the recent-projects list.
func (a *App) addRecent(root string) {
	root = filepath.Clean(root)
	out := []string{root}
	for _, r := range a.settings.RecentProjects {
		if r != root {
			out = append(out, r)
		}
	}
	if len(out) > 8 {
		out = out[:8]
	}
	a.settings.RecentProjects = out
	a.saveSettings()
}

// accentTheme returns the dark theme with the configured accent applied.
// Results are cached per accent name.
func (a *App) accentTheme() *ui.Theme {
	name := a.settings.Accent
	if a.themeCache != nil && a.themeCacheName == name {
		return a.themeCache
	}
	th := ui.DarkTheme()
	type rgb struct{ r, g, b uint8 }
	presets := map[string][3]rgb{
		"blue":   {{0x3b, 0x82, 0xf6}, {0x60, 0xa5, 0xfa}, {0x25, 0x63, 0xeb}},
		"rose":   {{0xf4, 0x3f, 0x5e}, {0xfb, 0x71, 0x85}, {0xe1, 0x1d, 0x48}},
		"green":  {{0x22, 0xc5, 0x5e}, {0x4a, 0xde, 0x80}, {0x16, 0xa3, 0x4a}},
		"purple": {{0xa8, 0x55, 0xf7}, {0xc0, 0x84, 0xfc}, {0x93, 0x3c, 0xf5}},
		"orange": {{0xf9, 0x73, 0x16}, {0xfb, 0x92, 0x3c}, {0xea, 0x58, 0x0c}},
	}
	p, ok := presets[name]
	if !ok {
		p = presets["blue"]
	}
	th.Accent = ui.RGB(p[0].r, p[0].g, p[0].b)
	th.AccentHover = ui.RGB(p[1].r, p[1].g, p[1].b)
	th.AccentPressed = ui.RGB(p[2].r, p[2].g, p[2].b)
	th.InactiveAccent = th.Accent
	a.themeCache = th
	a.themeCacheName = name
	return a.themeCache
}

var accentNames = []string{"blue", "rose", "green", "purple", "orange"}

// applySettings pushes settings into the live editor state.
func (a *App) applySettings() {
	if a.settings.LovePath != "" {
		if st, err := os.Stat(a.settings.LovePath); err == nil && !st.IsDir() {
			a.love = a.settings.LovePath
		} else {
			a.logf("settings: love path %s not usable, keeping %s", a.settings.LovePath, a.love)
		}
	} else if love, err := findLoveDefault(); err == nil {
		a.love = love
	}
	a.tool = Tool(a.settings.DefaultTool)
	a.showGrid = a.settings.ShowGrid
	a.snap = a.settings.Snap
	a.canvasDirty = true
	if a.win != nil && a.settings.WindowW > 0 && a.settings.WindowH > 0 {
		a.win.SetSize(a.settings.WindowW, a.settings.WindowH)
	}
}

func findLoveDefault() (string, error) {
	return runner.FindLove()
}

// requestDelete runs fn immediately unless confirmations are enabled, in
// which case it shows the confirm dialog first.
func (a *App) requestDelete(msg string, fn func()) {
	if !a.settings.ConfirmDelete {
		fn()
		return
	}
	a.confirmMsg = msg
	a.confirmFn = fn
	a.openDialogSoon(func() { a.dlgConfirm = true })
}
