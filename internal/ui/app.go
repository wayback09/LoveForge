// Package ui is LoveForge's native editor, drawn with MyGo.
package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/loveforge/loveforge/internal/compiler"
	"github.com/loveforge/loveforge/internal/console"
	"github.com/loveforge/loveforge/internal/exporter"
	"github.com/loveforge/loveforge/internal/project"
	"github.com/loveforge/loveforge/internal/runner"
	"github.com/loveforge/loveforge/internal/undo"
	"github.com/loveforge/loveforge/templates"
)

// Tool is the active map editing tool.
type Tool string

const (
	ToolSelect  Tool = "select"
	ToolBrush   Tool = "brush"
	ToolBucket  Tool = "bucket"
	ToolRect    Tool = "rect"
	ToolEraser  Tool = "eraser"
	ToolPick    Tool = "eyedropper"
	ToolStamp   Tool = "stamp"
	ToolTrigger Tool = "trigger"
)

// App is the editor session.
type App struct {
	win *mygo.Window

	proj *project.Project

	scene     *project.Scene
	scenePath string
	scenes    []string
	tileset   *project.Tileset
	tilesets  map[string]*project.Tileset
	images    *imageCache

	layer              int
	tool               Tool
	tileID             int
	terrainID          string
	autotile           bool
	stampSize          int
	zoom               float32
	panX, panY         float32
	showGrid           bool
	showCollision      bool
	showCollisionLayer bool
	snap               bool
	placeTemplate      string
	selTemplate        string
	selClip            string
	selCell            int
	selSlice           int
	previewPlaying     bool
	previewPaused      bool
	previewElapsed     time.Duration
	previewStart       time.Time
	pvScale            float32
	pvPadX, pvPadY     float32
	pvImgW, pvImgH     int
	sheetFilter        string
	assets             []string
	selectedAsset      string
	assetFilter        string

	selectedEntity  string
	selectedTrigger string
	selSet          map[string]bool
	boxActive       bool
	boxMoved        bool
	boxX0, boxY0    float64
	boxX1, boxY1    float64
	dragOrig        map[string][2]float64
	showDebugger    bool
	debugLines      []string
	debugScene      string
	debugReadAt     time.Time
	selectedTile    int
	addingProp      bool
	newPropKey      string
	newPropValue    string
	sceneVarsOpen   bool

	undo    *undo.Stack
	console *console.Console
	runner  *runner.Runner
	love    string
	running bool

	dirty       bool
	status      string
	tab         int // 0 map, 1 events
	leftTab     int // 0 world, 1 tiles
	showConsole bool

	// Events editor.
	sheets      []string
	sheet       *project.EventSheet
	sheetPath   string
	block       int
	sheetDirty  bool
	sheetMsg    string
	sheetMsgErr bool

	settings       appSettings
	settingsForm   appSettings
	themeCache     *ui.Theme
	themeCacheName string
	confirmMsg     string
	confirmFn      func()

	// Dialog models.
	dlgNew      bool
	dlgSettings bool
	dlgConfirm  bool
	dlgProject  bool
	dlgExport   bool
	dlgScene    bool
	dlgWelcome  bool
	newName     string
	newDir      string
	newTemplate string
	exportForm  ExportForm
	exportTab   int
	sceneForm   SceneForm

	watchCancel                context.CancelFunc
	watchMu                    sync.Mutex
	lastPaint                  cell
	painting                   bool
	rectStart                  cell
	triggerStart               cell
	lastStrokeX                int
	lastStrokeY                int
	strokeChanges              map[int]cellChange
	collisionValue             int
	dragOffX, dragOffY         float64
	lastWorldX, lastWorldY     float64
	dragMoved                  bool
	dragEntitiesBefore         []project.Entity
	dragTriggersBefore         []project.Trigger
	lastPointerX, lastPointerY float32
	panActive                  bool

	canvas      *ui.Canvas
	canvasDirty bool
	viewRect    ui.Rect
}

type cell struct{ x, y int }

// ExportForm holds export dialog fields.
type ExportForm struct {
	Targets       string
	OutDir        string
	LoveZip       string
	LoveBin       string
	LibsDir       string
	AppImage      string
	LinuxIcon     string
	Icon          string
	Rcedit        string
	AndroidDir    string
	SDK           string
	NDK           string
	Keystore      string
	Alias         string
	AllowUnsigned bool
	Busy          bool
	Log           []string
}

// SceneForm holds new-scene dialog fields.
type SceneForm struct {
	ID   string
	Name string
	W    float64
	H    float64
	Tile float64
}

// Run is the editor entry point installed into the CLI.
func Run() error {
	loaded := loadSettingsFrom(settingsPath())
	a := &App{
		settings:           loaded,
		console:            console.New(4000),
		undo:               undo.New(),
		tool:               ToolBrush,
		tileID:             1,
		stampSize:          1,
		collisionValue:     project.CollisionSolid,
		zoom:               1,
		showGrid:           true,
		snap:               true,
		showCollision:      false,
		showCollisionLayer: false,
		tab:                0,
		newTemplate:        "blank",
		layer:              0,
	}
	a.exportForm.Targets = "love"
	a.exportForm.OutDir = "dist"
	a.undo.OnChange = func() { a.canvasDirty = true }
	a.console.OnOutput = func(console.Line) {
		if a.win != nil {
			a.win.Update(func() {})
		}
	}
	a.newDir = ""
	a.tool = Tool(loaded.DefaultTool)
	a.showGrid = loaded.ShowGrid
	a.snap = loaded.Snap
	a.console.Add(console.System, "LoveForge 1.1.0 - LÖVE 11.5 editor")
	a.console.Printf("settings: accent=%s tool=%s love=%q", loaded.Accent, loaded.DefaultTool, loaded.LovePath)
	if loaded.LovePath != "" {
		if st, err := os.Stat(loaded.LovePath); err == nil && !st.IsDir() {
			a.love = loaded.LovePath
			a.console.Printf("LÖVE: %s (settings)", a.love)
		}
	}
	if a.love == "" {
		if love, err := runner.FindLove(); err == nil {
			a.love = love
			if v, err := runner.Version(love); err == nil {
				a.console.Printf("LÖVE: %s (%s)", love, v)
			}
		} else {
			a.console.Add(console.Warn, err.Error())
		}
	}
	a.runner = runner.New(a.console)

	mygo.App.SetName("LoveForge")
	mygo.App.SetVersion("1.1.0")
	mygo.App.WhenReady(func() {
		winW, winH, winX, winY := 1280, 820, 0, 0
		if loaded.WindowW > 0 && loaded.WindowH > 0 {
			// Restore size only: saved positions use a different origin
			// than WindowOptions X/Y and landed windows off-screen.
			winW, winH = loaded.WindowW, loaded.WindowH
		}
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:     "LoveForge",
			Width:     winW,
			Height:    winH,
			X:         winX,
			Y:         winY,
			MinWidth:  900,
			MinHeight: 560,
			Content:   ui.View(a.view),
		})
		a.win.OnClose(func(*mygo.CloseEvent) {
			b := a.win.Bounds()
			a.settings.WindowX, a.settings.WindowY = b.X, b.Y
			a.settings.WindowW, a.settings.WindowH = b.Width, b.Height
			a.saveSettings()
			a.stop()
			a.stopWatcher()
		})
		// Open a project when launched from its directory.
		if wd, err := os.Getwd(); err == nil {
			if _, err := os.Stat(filepath.Join(wd, "project.json")); err == nil {
				a.openProject(wd)
			}
		}
		if a.proj == nil {
			a.dlgWelcome = true
		}
	})
	return mygo.App.Run()
}

// openDialogSoon shows a modal on a later update. Opening a modal from the
// same pointer event that clicked the button that triggers it can leave
// the modal's buttons unable to receive clicks; the short delay lets the
// opening press finish first. Keyboard shortcuts can open modals directly.
func (a *App) openDialogSoon(fn func()) {
	go func() {
		time.Sleep(80 * time.Millisecond)
		a.win.Update(fn)
	}()
}

func (a *App) undoEdit() {
	label, _ := a.undo.Labels()
	if a.undo.Undo() {
		a.dirty = true
		a.canvasDirty = true
		if label != "" {
			a.status = "Undid " + label
		}
	}
}

func (a *App) redoEdit() {
	_, label := a.undo.Labels()
	if a.undo.Redo() {
		a.dirty = true
		a.canvasDirty = true
		if label != "" {
			a.status = "Redid " + label
		}
	}
}

func (a *App) logf(format string, args ...any) {
	a.status = fmt.Sprintf(format, args...)
	a.console.Printf(format, args...)
}

func (a *App) errorf(format string, args ...any) {
	a.status = "Error: " + fmt.Sprintf(format, args...)
	a.console.Add(console.Error, a.status)
}

// openProject loads a project directory and its start scene.
func (a *App) openProject(root string) {
	root, err := filepath.Abs(root)
	if err != nil {
		a.errorf("%v", err)
		return
	}
	p, err := project.Load(root)
	if err != nil {
		a.errorf("open %s: %v", root, err)
		return
	}
	if err := p.EnsureDirs(); err != nil {
		a.errorf("prepare directories: %v", err)
		return
	}
	a.stopWatcher()
	a.addRecent(root)
	a.proj = p
	a.images = newImageCache(root)
	a.tilesets = map[string]*project.Tileset{}
	a.canvas = nil
	a.canvasDirty = true
	a.undo.Reset()
	a.dirty = false
	a.sheet = nil
	a.sheetPath = ""
	a.sheets = nil
	a.selectedEntity = ""
	a.selectedTrigger = ""
	a.layer = 0
	a.scenes, err = p.ListScenes()
	if err != nil {
		a.errorf("list scenes: %v", err)
	}
	if len(a.scenes) == 0 {
		sc := project.NewScene("start", "Start", 30, 17, p.TileSize)
		if err := p.SaveScene("scenes/start.json", sc); err != nil {
			a.errorf("create start scene: %v", err)
		}
		a.scenes = []string{"scenes/start.json"}
	}
	start := p.StartScene
	if start == "" || !contains(a.scenes, start) {
		start = a.scenes[0]
	}
	a.loadScene(start)
	if a.win != nil {
		a.win.SetTitle("LoveForge - " + p.Name)
	}
	a.startWatch()
	a.logf("Opened %s (%s)", p.Name, p.Slug)
}

func (a *App) closeProject() {
	a.stopWatcher()
	if a.runner != nil {
		_ = a.runner.Stop()
	}
	a.proj = nil
	a.scene = nil
	a.scenePath = ""
	a.scenes = nil
	a.sheet = nil
	a.images = nil
	a.canvas = nil
	a.running = false
	a.dlgWelcome = true
	if a.win != nil {
		a.win.SetTitle("LoveForge")
	}
}

func (a *App) loadScene(rel string) {
	if a.proj == nil {
		return
	}
	if a.dirty && a.scene != nil {
		if err := a.saveAll(); err != nil {
			a.errorf("%v", err)
			return
		}
	}
	s, err := a.proj.LoadScene(rel)
	if err != nil {
		a.errorf("load %s: %v", rel, err)
		return
	}
	a.scene = s
	a.scenePath = rel
	a.selectedEntity = ""
	a.selectedTrigger = ""
	a.selectedTile = 0
	a.layer = 0
	ts := float32(s.TileSize)
	a.zoom = fitZoom(float32(s.Size.Width)*ts, float32(s.Size.Height)*ts, 680, 500)
	a.panX, a.panY = 0, 0
	a.canvas = nil
	a.canvasDirty = true
	a.dirty = false
	a.loadTilesets()
	a.logf("Scene %s", s.Name)
}

func (a *App) loadTilesets() {
	a.tileset = nil
	if a.scene == nil || a.proj == nil {
		return
	}
	for _, l := range a.scene.Layers {
		if l.Type != "tile" || l.Tileset == "" {
			continue
		}
		if _, ok := a.tilesets[l.Tileset]; !ok {
			t, err := a.proj.LoadTileset(l.Tileset)
			if err != nil {
				a.errorf("tileset %s: %v", l.Tileset, err)
				continue
			}
			a.tilesets[l.Tileset] = t
		}
	}
	if a.currentLayer() != nil && a.currentLayer().Tileset != "" {
		a.tileset = a.tilesets[a.currentLayer().Tileset]
	}
	if a.tileset != nil && a.terrainID == "" && len(a.tileset.Terrains) > 0 {
		a.terrainID = a.tileset.Terrains[0].ID
	}
}

func (a *App) currentLayer() *project.Layer {
	if a.scene == nil || a.layer < 0 || a.layer >= len(a.scene.Layers) {
		return nil
	}
	return &a.scene.Layers[a.layer]
}

func (a *App) currentTileset() *project.Tileset {
	l := a.currentLayer()
	if l == nil || l.Tileset == "" {
		return nil
	}
	return a.tilesets[l.Tileset]
}

func (a *App) currentTerrain() *project.Terrain {
	t := a.currentTileset()
	if t == nil {
		return nil
	}
	for i := range t.Terrains {
		if t.Terrains[i].ID == a.terrainID {
			return &t.Terrains[i]
		}
	}
	if len(t.Terrains) > 0 {
		return &t.Terrains[0]
	}
	return nil
}

func (a *App) selectedEntityPtr() *project.Entity {
	if a.scene == nil {
		return nil
	}
	for i := range a.scene.Entities {
		if a.scene.Entities[i].ID == a.selectedEntity {
			return &a.scene.Entities[i]
		}
	}
	return nil
}

func (a *App) selectedTriggerPtr() *project.Trigger {
	if a.scene == nil {
		return nil
	}
	for i := range a.scene.Triggers {
		if a.scene.Triggers[i].ID == a.selectedTrigger {
			return &a.scene.Triggers[i]
		}
	}
	return nil
}

func (a *App) template(id string) *project.Entity {
	if a.proj == nil {
		return nil
	}
	for i := range a.proj.Templates {
		if a.proj.Templates[i].ID == id {
			return &a.proj.Templates[i]
		}
	}
	return nil
}

// resolved returns the entity a template instance becomes at runtime.
func (a *App) resolved(e *project.Entity) *project.Entity {
	if e == nil || e.Template == "" {
		return e
	}
	t := a.template(e.Template)
	if t == nil {
		return e
	}
	cp := *t
	if e.Name != "" {
		cp.Name = e.Name
	}
	if e.X != 0 || e.Y != 0 {
		cp.X, cp.Y = e.X, e.Y
	}
	cp.ID = e.ID
	cp.Template = e.Template
	if len(e.Events) > 0 {
		cp.Events = e.Events
	}
	if len(e.Tags) > 0 {
		cp.Tags = e.Tags
	}
	if len(e.Properties) > 0 {
		if cp.Properties == nil {
			cp.Properties = map[string]any{}
		}
		for k, v := range e.Properties {
			cp.Properties[k] = v
		}
	}
	if e.Preset.Type != "" {
		cp.Preset = e.Preset
	}
	return &cp
}

func (a *App) markDirty(label string) {
	a.dirty = true
	if a.scene != nil {
		a.canvasDirty = true
	}
	if label != "" {
		a.status = label
	}
}

// saveAll writes the current scene, project and compiled events.
func (a *App) saveAll() error {
	if a.proj == nil {
		return nil
	}
	if a.scene != nil && a.scenePath != "" {
		if err := a.proj.SaveScene(a.scenePath, a.scene); err != nil {
			return fmt.Errorf("save scene: %w", err)
		}
	}
	if err := a.proj.SaveProject(); err != nil {
		return fmt.Errorf("save project: %w", err)
	}
	if a.settings.AutoCompile {
		if _, err := compiler.CompileProject(a.proj); err != nil {
			return fmt.Errorf("compile events: %w", err)
		}
	}
	a.dirty = false
	a.sheetDirty = false
	a.status = "Saved"
	return nil
}

func (a *App) saveAndReload() {
	if err := a.saveAll(); err != nil {
		a.errorf("%v", err)
		return
	}
	if a.runner != nil && a.runner.Running() {
		if err := a.runner.Notify(runner.ReloadAll); err != nil {
			a.errorf("hot reload: %v", err)
		}
	}
	a.logf("Saved and compiled")
}

func (a *App) play() {
	if a.proj == nil {
		return
	}
	if err := a.saveAll(); err != nil {
		a.errorf("%v", err)
		return
	}
	if !a.settings.AutoCompile {
		if _, err := compiler.CompileProject(a.proj); err != nil {
			a.errorf("compile events: %v", err)
			return
		}
	}
	if a.runner.Running() {
		_ = a.runner.Notify(runner.ReloadRestart)
		return
	}
	if err := a.runner.Start(a.proj, a.love); err != nil {
		a.errorf("play: %v", err)
		return
	}
	a.running = true
	a.logf("Playtest running")
}

// playScene previews the current scene without changing the project's
// start scene (GDevelop's "play from scene").
func (a *App) playScene() {
	if a.proj == nil || a.scenePath == "" {
		return
	}
	if err := a.saveAll(); err != nil {
		a.errorf("%v", err)
		return
	}
	if !a.settings.AutoCompile {
		if _, err := compiler.CompileProject(a.proj); err != nil {
			a.errorf("compile events: %v", err)
			return
		}
	}
	if a.runner.Running() {
		a.stop()
	}
	a.runner.StartScene = a.scenePath
	if err := a.runner.Start(a.proj, a.love); err != nil {
		a.errorf("play scene: %v", err)
		return
	}
	a.running = true
	a.logf("Playtest (scene %s)", a.scenePath)
}

func (a *App) stop() {
	if a.runner != nil {
		if err := a.runner.Stop(); err != nil {
			a.errorf("stop: %v", err)
		}
	}
	a.running = false
	a.status = "Playtest stopped"
}

func (a *App) export() {
	if a.proj == nil {
		return
	}
	if err := a.saveAll(); err != nil {
		a.errorf("%v", err)
		return
	}
	targets := []string{}
	for _, t := range strings.Split(a.exportForm.Targets, ",") {
		t = strings.TrimSpace(strings.ToLower(t))
		if t != "" {
			targets = append(targets, t)
		}
	}
	opt := exporter.Options{
		OutDir:            a.exportForm.OutDir,
		Targets:           targets,
		LoveZip:           a.exportForm.LoveZip,
		LoveBinary:        a.exportForm.LoveBin,
		LibsDir:           a.exportForm.LibsDir,
		AppImageTool:      a.exportForm.AppImage,
		AppImageIcon:      a.exportForm.LinuxIcon,
		Icon:              a.exportForm.Icon,
		Rcedit:            a.exportForm.Rcedit,
		AndroidAndroidDir: a.exportForm.AndroidDir,
		AndroidSDK:        a.exportForm.SDK,
		AndroidNDK:        a.exportForm.NDK,
		AndroidKeystore:   a.exportForm.Keystore,
		AndroidAlias:      a.exportForm.Alias,
		AllowUnsigned:     a.exportForm.AllowUnsigned,
		Log: func(format string, args ...any) {
			line := fmt.Sprintf(format, args...)
			a.exportForm.Log = append(a.exportForm.Log, line)
			a.console.Printf("[export] %s", line)
		},
	}
	if opt.OutDir == "" {
		opt.OutDir = filepath.Join(a.proj.Root, "dist")
	} else if !filepath.IsAbs(opt.OutDir) {
		opt.OutDir = filepath.Join(a.proj.Root, opt.OutDir)
	}
	a.exportForm.Busy = true
	a.exportForm.Log = nil
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()
		rep, err := exporter.Export(ctx, a.proj, opt)
		a.win.Update(func() {
			a.exportForm.Busy = false
			if err != nil {
				a.errorf("export: %v", err)
				return
			}
			for _, art := range rep.Artifacts {
				a.exportForm.Log = append(a.exportForm.Log, "wrote "+art)
			}
			a.logf("Export finished: %d artifact(s)", len(rep.Artifacts))
		})
	}()
}

// createProject creates a starter project in the new-project dialog.
func (a *App) createProject() {
	name := strings.TrimSpace(a.newName)
	dir := strings.TrimSpace(a.newDir)
	if name == "" || dir == "" {
		a.errorf("project name and folder are required")
		return
	}
	if !filepath.IsAbs(dir) {
		if wd, err := os.Getwd(); err == nil {
			dir = filepath.Join(wd, dir)
		}
	}
	if err := templates.Create(a.newTemplate, dir, name, project.Slugify(name)); err != nil {
		a.errorf("create project: %v", err)
		return
	}
	a.dlgNew = false
	a.dlgWelcome = false
	a.openProject(dir)
}

func (a *App) newSheet() {
	if a.proj == nil {
		return
	}
	names := map[string]bool{}
	sheets, _ := a.proj.ListSheets()
	for _, rel := range sheets {
		names[project.SheetIDFromPath(rel)] = true
	}
	id := "events"
	for i := 1; names[id]; i++ {
		id = fmt.Sprintf("events-%d", i)
	}
	s := &project.EventSheet{
		Format: project.FormatVersion,
		ID:     id,
		Name:   "New events",
		Scope:  "scene",
		Blocks: []project.EventBlock{},
	}
	rel := "events/" + id + ".json"
	if err := a.proj.SaveSheet(rel, s); err != nil {
		a.errorf("create sheet: %v", err)
		return
	}
	a.loadSheet(rel)
}

func (a *App) loadSheets() {
	if a.proj == nil {
		return
	}
	sheets, err := a.proj.ListSheets()
	if err != nil {
		a.errorf("list events: %v", err)
		return
	}
	sort.Strings(sheets)
	a.sheets = sheets
}

func (a *App) loadSheet(rel string) {
	if a.proj == nil {
		return
	}
	s, err := a.proj.LoadSheet(rel)
	if err != nil {
		a.errorf("load %s: %v", rel, err)
		return
	}
	a.sheet = s
	a.sheetPath = rel
	a.block = 0
	a.sheetDirty = false
	a.tab = 1
	a.loadSheets()
}

func (a *App) saveSheet() {
	if a.proj == nil || a.sheet == nil || a.sheetPath == "" {
		return
	}
	if err := a.proj.SaveSheet(a.sheetPath, a.sheet); err != nil {
		a.errorf("save events: %v", err)
		a.sheetMsg = fmt.Sprintf("save events: %v", err)
		a.sheetMsgErr = true
		return
	}
	if _, err := compiler.CompileProject(a.proj); err != nil {
		a.errorf("compile events: %v", err)
		a.sheetMsg = fmt.Sprintf("compile events: %v", err)
		a.sheetMsgErr = true
		return
	}
	a.sheetDirty = false
	a.sheetMsg = "Saved & compiled ✓"
	a.sheetMsgErr = false
	a.logf("Saved event sheet %s", a.sheet.Name)
	if a.runner != nil && a.runner.Running() {
		_ = a.runner.Notify(runner.ReloadScripts)
	}
}

func (a *App) startWatch() {
	if a.proj == nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.watchCancel = cancel
	w, err := mygo.WatchFiles(ctx, a.proj.Root, mygo.FileWatchOptions{
		Recursive: true,
		Ignore: func(path string, isDir bool) bool {
			if !isDir {
				return false
			}
			base := filepath.Base(path)
			return base == ".git" || base == ".loveforge" || base == "loveforge-state" || base == "dist"
		},
	})
	if err != nil {
		a.console.Add(console.Warn, "file watcher: "+err.Error())
		return
	}
	go func() {
		for {
			events, err := w.Next(ctx)
			if err != nil {
				return
			}
			if a.runner == nil || !a.runner.Running() {
				continue
			}
			mode := runner.ReloadScripts
			for _, ev := range events {
				p := strings.ReplaceAll(ev.Path, "\\", "/")
				switch {
				case strings.HasPrefix(p, "scenes/"):
					mode = runner.ReloadScene
				case strings.HasPrefix(p, "runtime/"), strings.HasPrefix(p, "assets/"):
					if mode != runner.ReloadScene {
						mode = runner.ReloadAll
					}
				case strings.HasPrefix(p, "events/"), strings.HasPrefix(p, "scripts/events/"):
					// Scripts reload below covers the compiled modules.
				}
			}
			_ = a.runner.Notify(mode)
		}
	}()
}

func (a *App) stopWatcher() {
	a.watchMu.Lock()
	defer a.watchMu.Unlock()
	if a.watchCancel != nil {
		a.watchCancel()
		a.watchCancel = nil
	}
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// refreshDebug re-reads loveforge-state/debug.json at most twice a second
// while the debugger panel is visible.
func (a *App) refreshDebug() {
	if a.proj == nil || time.Since(a.debugReadAt) < 500*time.Millisecond {
		return
	}
	a.debugReadAt = time.Now()
	data, err := os.ReadFile(filepath.Join(a.proj.StateDir(), "debug.json"))
	if err != nil {
		// Legacy location (pre-save-dir builds): project-local state dir.
		data, err = os.ReadFile(filepath.Join(a.proj.Root, project.ReloadDir, "debug.json"))
		if err != nil {
			return
		}
	}
	var dump struct {
		FPS      float64        `json:"fps"`
		Time     float64        `json:"time"`
		Scene    string         `json:"scene"`
		Vars     map[string]any `json:"vars"`
		Entities []struct {
			ID       string  `json:"id"`
			X        float64 `json:"x"`
			Y        float64 `json:"y"`
			VX       float64 `json:"vx"`
			VY       float64 `json:"vy"`
			Dead     bool    `json:"dead"`
			OnGround bool    `json:"onGround"`
		} `json:"entities"`
	}
	if err := json.Unmarshal(data, &dump); err != nil {
		return
	}
	a.debugScene = dump.Scene
	lines := []string{fmt.Sprintf("scene %s · %.0f fps · t=%.1fs", dump.Scene, dump.FPS, dump.Time)}
	keys := make([]string, 0, len(dump.Vars))
	for k := range dump.Vars {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		lines = append(lines, fmt.Sprintf("var %s = %v", k, dump.Vars[k]))
	}
	for _, e := range dump.Entities {
		state := "alive"
		if e.Dead {
			state = "dead"
		}
		lines = append(lines, fmt.Sprintf("entity %-16s x=%6.0f y=%6.0f vx=%6.0f vy=%6.0f ground=%v %s", e.ID, e.X, e.Y, e.VX, e.VY, e.OnGround, state))
	}
	a.debugLines = lines
}
