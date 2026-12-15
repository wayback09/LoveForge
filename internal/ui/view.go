package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/loveforge/loveforge/internal/console"
	"github.com/loveforge/loveforge/internal/project"
	"github.com/loveforge/loveforge/internal/runner"
	"github.com/loveforge/loveforge/templates"
)

func (a *App) view(c *ui.Context) {
	c.SetTheme(a.accentTheme())
	t := c.Theme()
	a.shortcuts(c)
	ui.Column(c).Fill().Background(t.Background).Gap(0).Children(func() {
		a.header(c)
		if a.proj == nil {
			a.welcome(c)
		} else {
			a.toolbar(c)
			if a.tab == 1 {
				a.eventsWorkspace(c)
			} else {
				ui.Row(c).Grow(1).AlignItems(ui.Stretch).Gap(0).Children(func() {
					a.leftPanel(c)
					ui.Column(c).Grow(1).Background(t.Background).Children(func() {
						a.mapPanel(c)
					})
					a.rightPanel(c)
				})
			}
			if a.showDebugger {
				a.debuggerPanel(c)
			} else if a.showConsole {
				a.consolePanel(c)
			} else {
				a.statusBar(c)
			}
		}
	})
	a.dialogs(c)
}

func (a *App) header(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).Padding(10, 8).Gap(10).AlignItems(ui.Center).Wrap().Background(ui.RGB(23, 26, 40)).BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		ui.Text(c, "LoveForge").Bold().FontSize(17).TextColor(ui.RGB(232, 92, 118))
		ui.Text(c, "LÖVE 11.5 game maker").FontSize(11).TextColor(t.TextMuted)
		if a.proj != nil {
			ui.Text(c, "/").TextColor(t.TextMuted)
			ui.Text(c, shorten(a.proj.Name, 26)).Bold().SingleLine()
			if a.dirty {
				ui.Text(c, "unsaved").FontSize(11).TextColor(ui.RGB(238, 202, 92))
			}
		}
		ui.Spacer(c)
		if a.proj != nil {
			if ui.Button(c, "New").Label("New project").Clicked() {
				a.openDialogSoon(func() {
					a.dlgNew = true
					a.newName = "My Game"
					a.newDir = ""
				})
			}
			if ui.Button(c, "Open").Label("Open project").Clicked() {
				a.pickOpenProject()
			}
			if ui.Button(c, "Save").Label("Save (Ctrl+S)").Clicked() {
				a.saveAndReload()
			}
			if ui.Button(c, "Scene").Label("Scene settings").Clicked() {
				a.openDialogSoon(a.openSceneDialog)
			}
			if ui.Button(c, "⚙").Label("Project settings").Clicked() {
				a.openDialogSoon(func() { a.dlgProject = true })
			}
			if ui.PrimaryButton(c, "Export").Label("Export builds").Clicked() {
				a.exportForm.OutDir = "dist"
				a.openDialogSoon(func() { a.dlgExport = true })
			}
		}
		if a.proj == nil {
			if ui.PrimaryButton(c, "New Project").Clicked() {
				a.openDialogSoon(func() {
					a.dlgNew = true
					a.newName = "My Game"
					a.newDir = ""
				})
			}
			if ui.Button(c, "Open Project").Clicked() {
				a.pickOpenProject()
			}
		}
		if ui.Button(c, "☰").Label("App settings").Clicked() {
			a.openDialogSoon(func() {
				a.settingsForm = a.settings
				a.dlgSettings = true
			})
		}
		ui.Toggle(c, &a.showDebugger, "Dbg").Label("Debugger")
		ui.Toggle(c, &a.showConsole, "Console")
	})
}

func (a *App) toolbar(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).Padding(8, 6).Gap(6).AlignItems(ui.Center).Background(t.Surface).BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Wrap().Children(func() {
		tabBg := func(active bool) ui.Color {
			if active {
				return t.Accent
			}
			return t.Surface
		}
		ui.Button(c, "Map").Background(tabBg(a.tab == 0)).TextColor(textOn(a.tab == 0, t)).OnClick(func() { a.tab = 0 })
		ui.Button(c, "Events").Background(tabBg(a.tab == 1)).TextColor(textOn(a.tab == 1, t)).OnClick(func() { a.tab = 1; a.loadSheets() })
		ui.Box(c).Width(1).Height(22).Background(t.Border)
		if ui.Button(c, "↩").Label("Undo").Disabled(!a.undo.CanUndo()).Clicked() {
			a.undoEdit()
		}
		if ui.Button(c, "↪").Label("Redo").Disabled(!a.undo.CanRedo()).Clicked() {
			a.redoEdit()
		}
		ui.Box(c).Width(1).Height(22).Background(t.Border)
		playLabel := "▶"
		if a.runner != nil && a.runner.Running() {
			playLabel = "↻"
		}
		if ui.PrimaryButton(c, playLabel).Label("Play / hot restart").Clicked() {
			a.play()
		}
		if ui.Button(c, "■").Label("Stop playtest").Disabled(a.runner == nil || !a.runner.Running()).Clicked() {
			a.stop()
		}
		if ui.Button(c, "▷").Label("Play current scene").Clicked() {
			a.playScene()
		}
		// Fixed-width slot: playtest controls never shift when state changes.
		runText := ""
		runColor := t.TextMuted
		if a.runner != nil && a.runner.Running() {
			runText = "● running"
			runColor = ui.RGB(86, 208, 182)
		}
		ui.Text(c, runText).FontSize(11).TextColor(runColor).Width(72)
		ui.Box(c).Width(1).Height(22).Background(t.Border)
		if a.tab == 0 {
			tools := []struct {
				t Tool
				s string
			}{{ToolSelect, "↖"}, {ToolBrush, "✎"}, {ToolBucket, "Fill"}, {ToolRect, "▢"}, {ToolEraser, "⌫"}, {ToolPick, "Pick"}, {ToolStamp, "Stamp"}, {ToolTrigger, "▭"}}
			for _, tt := range tools {
				active := a.tool == tt.t
				b := ui.Button(c, tt.s).Background(tabBg(active)).TextColor(textOn(active, t))
				switch tt.t {
				case ToolSelect:
					b = b.Label("Select / drag entities")
				case ToolBrush:
					b = b.Label("Brush")
				case ToolBucket:
					b = b.Label("Bucket fill")
				case ToolRect:
					b = b.Label("Rectangle paint")
				case ToolEraser:
					b = b.Label("Eraser")
				case ToolPick:
					b = b.Label("Eyedropper")
				case ToolStamp:
					b = b.Label("Stamp")
				case ToolTrigger:
					b = b.Label("Draw trigger rectangle")
				}
				if b.Clicked() {
					a.tool = tt.t
				}
			}
		}
	})
}

func textOn(active bool, t *ui.Theme) ui.Color {
	if active {
		return t.AccentText
	}
	return t.Text
}

func (a *App) leftPanel(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Width(286).FillHeight().Padding(8).Gap(8).Background(ui.RGB(24, 27, 41)).BorderWidth(0, 0, 0, 1).BorderColor(t.Border).Children(func() {
		ui.Row(c).Gap(4).Children(func() {
			for i, label := range []string{"World", "Tiles", "Objects", "Sprite", "Assets"} {
				active := a.leftTab == i
				b := ui.Button(c, label).Grow(1).FontSize(10).Padding(6, 2)
				if active {
					b = b.Background(t.Accent).TextColor(t.AccentText)
				}
				if b.Clicked() {
					a.leftTab = i
					if i == 4 {
						a.refreshAssets()
					}
				}
			}
		})
		ui.Scroll(c).Grow(1).Basis(0).Children(func() {
			ui.Column(c).Gap(8).Children(func() {
				switch a.leftTab {
				case 1:
					a.tilePanel(c)
				case 2:
					a.objectsPanel(c)
				case 3:
					a.spritePanel(c)
				case 4:
					a.assetsPanel(c)
				default:
					a.worldPanel(c)
				}
			})
		})
	})
}

func (a *App) worldPanel(c *ui.Context) {
	t := c.Theme()
	section(c, "Scenes")
	ui.Column(c).Gap(2).Children(func() {
		for _, rel := range a.scenes {
			name := sceneName(a.proj, rel)
			active := rel == a.scenePath
			b := ui.Button(c, name).FillWidth().AlignItems(ui.Start)
			if active {
				b = b.Background(t.Accent).TextColor(t.AccentText)
			}
			if b.Label(rel).Clicked() {
				a.loadScene(rel)
			}
		}
	})
	ui.Row(c).Gap(4).Children(func() {
		if ui.Button(c, "+ Scene").Grow(1).Clicked() {
			a.openDialogSoon(a.openSceneDialog)
		}
		if ui.Button(c, "Duplicate").Grow(1).Clicked() {
			a.duplicateScene()
		}
	})

	section(c, "Layers")
	ui.Column(c).Gap(2).Children(func() {
		if a.scene != nil {
			for i := range a.scene.Layers {
				l := &a.scene.Layers[i]
				active := i == a.layer
				row := ui.Row(c).Gap(4).Padding(2).AlignItems(ui.Center)
				if active {
					row = row.Background(t.SurfacePressed)
				}
				row.Children(func() {
					ui.Checkbox(c, &l.Visible, "").Label(l.Name).OnChange(func() {
						a.canvasDirty = true
						a.dirty = true
					})
					name := l.Name
					if ui.Button(c, name).Label(l.ID).Grow(1).AlignItems(ui.Start).Clicked() {
						a.layer = i
						a.loadTilesets()
					}
				})
				if active {
					a.layerControls(c, i)
				}
			}
		}
	})
	ui.Row(c).Gap(4).Children(func() {
		if ui.Button(c, "+ Tile").Clicked() {
			a.addLayer("tile")
		}
		if ui.Button(c, "+ Collision").Clicked() {
			a.addLayer("collision")
		}
		if ui.Button(c, "×").Label("Delete layer").Disabled(a.scene == nil || len(a.scene.Layers) <= 1).Clicked() {
			a.deleteLayer()
		}
	})

	section(c, "Entities")
	ui.Column(c).Gap(2).Children(func() {
		if a.scene != nil {
			for i := range a.scene.Entities {
				e := &a.scene.Entities[i]
				res := a.resolved(e)
				label := e.Name
				if res != nil && label == "" {
					label = res.Name
				}
				icon := "●"
				if res != nil {
					for _, tag := range res.Tags {
						switch tag {
						case "player":
							icon = "☺"
						case "enemy":
							icon = "!"
						case "npc":
							icon = "☺"
						case "item":
							icon = "◆"
						}
					}
				}
				active := e.ID == a.selectedEntity || a.selSet[e.ID]
				b := ui.Button(c, icon+" "+label).Label(e.ID).FillWidth().AlignItems(ui.Start)
				if active {
					b = b.Background(t.Accent).TextColor(t.AccentText)
				}
				if b.Clicked() {
					mods := b.ClickModifiers()
					if mods&ui.Shift != 0 || mods&ui.Cmd != 0 {
						if a.selSet == nil {
							a.selSet = map[string]bool{}
						}
						if a.selSet[e.ID] {
							delete(a.selSet, e.ID)
						} else {
							a.selSet[e.ID] = true
						}
						a.selectedEntity = e.ID
					} else {
						a.selSet = map[string]bool{e.ID: true}
						a.selectedEntity = e.ID
					}
					a.selectedTrigger = ""
					a.canvasDirty = true
				}
			}
			for _, tr := range a.scene.Triggers {
				active := tr.ID == a.selectedTrigger
				b := ui.Button(c, "▭ "+tr.Name).Label(tr.ID).FillWidth().AlignItems(ui.Start)
				if active {
					b = b.Background(t.Accent).TextColor(t.AccentText)
				}
				if b.Clicked() {
					a.selectedTrigger = tr.ID
					a.selectedEntity = ""
				}
			}
		}
	})
	ui.Row(c).Gap(4).Children(func() {
		if ui.Button(c, "+ Entity").Grow(1).Clicked() {
			a.addEntity()
		}
		if ui.Button(c, "+ Trigger").Grow(1).Clicked() {
			a.addTrigger()
		}
	})
}

func (a *App) tilePanel(c *ui.Context) {
	t := c.Theme()
	section(c, "Tileset")
	l := a.currentLayer()
	if l != nil && l.Type == "collision" {
		ui.Text(c, "Collision layer active").FontSize(12).Bold()
		ui.Text(c, "Paint solid, one-way and hazard cells on the map. Trigger rectangles use the Trigger tool.").FontSize(11).TextColor(t.TextMuted).Wrap()
		a.collisionPicker(c)
		return
	}
	ts := a.currentTileset()
	if ts == nil {
		ui.Text(c, "Select a tile layer to browse its tileset.").FontSize(11).TextColor(t.TextMuted).Wrap()
		return
	}
	img, err := a.images.get(ts.Image)
	if err != nil {
		ui.Text(c, "Image missing: "+ts.Image).FontSize(11).TextColor(t.Danger).Wrap()
		return
	}
	ui.Text(c, ts.Name).Bold().FontSize(12)
	ui.Text(c, fmt.Sprintf("%s · %d tiles", ts.Image, ts.TileCount)).FontSize(10).TextColor(t.TextMuted)
	th := float32(27)
	ui.Row(c).Wrap().Gap(3).Children(func() {
		for i := 1; i <= ts.TileCount; i++ {
			id := i
			idx := id - 1
			col := idx % maxInt(ts.Columns, 1)
			row := idx / maxInt(ts.Columns, 1)
			src := ui.Rect{X: float32(col*ts.TileWidth + ts.Margin), Y: float32(row*ts.TileHeight + ts.Margin),
				W: float32(ts.TileWidth), H: float32(ts.TileHeight)}
			b := ui.Box(c).Size(th, th)
			if id == a.tileID {
				b = b.Border(2, t.Accent)
			} else {
				b = b.Border(1, t.Border)
			}
			b.Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, t.Surface, 2)
				p.ImageRegion(img, src, ui.Rect{X: r.X + 2, Y: r.Y + 2, W: r.W - 4, H: r.H - 4}, ui.ImageOptions{})
			})
			if b.Clicked() {
				a.tileID = id
				a.tool = ToolBrush
				a.status = fmt.Sprintf("Tile %d", id)
			}
		}
	})
	// Terrain controls.
	if len(ts.Terrains) > 0 {
		labels := []string{}
		for _, tr := range ts.Terrains {
			labels = append(labels, tr.ID)
		}
		cur := a.terrainID
		if cur == "" {
			cur = labels[0]
			a.terrainID = cur
		}
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "Terrain").FontSize(11).TextColor(t.TextMuted)
			if ui.Select(c, &cur, labels).Label("Terrain").Grow(1).Changed() {
				a.terrainID = cur
			}
		})
		ui.Toggle(c, &a.autotile, "Autotile 2x2/3x3")
	}
	ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "Stamp").FontSize(11).TextColor(t.TextMuted)
		labels := []string{"1 x 1", "2 x 2", "3 x 3"}
		cur := labels[clampInt(a.stampSize-1, 0, 2)]
		if ui.Select(c, &cur, labels).Label("Stamp size").Grow(1).Changed() {
			for i, l := range labels {
				if l == cur {
					a.stampSize = i + 1
				}
			}
		}
	})
	a.tileFlagsEditor(c)

}

func (a *App) collisionPicker(c *ui.Context) {
	t := c.Theme()
	section(c, "Collision brush")
	labels := []string{"Empty", "Solid", "One-way", "Hazard", "Trigger cell"}
	cur := labels[clampInt(a.collisionValue, 0, len(labels)-1)]
	if ui.Select(c, &cur, labels).Label("Collision brush").Changed() {
		for i, l := range labels {
			if l == cur {
				a.collisionValue = i
			}
		}
	}
	ui.Text(c, "Solid blocks movement. One-way only blocks from above. Hazard is lethal. Trigger cells are reserved for event reactions.").FontSize(11).TextColor(t.TextMuted).Wrap()
}

func (a *App) rightPanel(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Width(300).FillHeight().Padding(10).Gap(8).Background(ui.RGB(24, 27, 41)).BorderWidth(0, 0, 0, 1).BorderColor(t.Border).Children(func() {
		if a.tab == 1 {
			ui.Text(c, "Event sheet").Bold().FontSize(14)
			if a.sheet == nil {
				ui.Text(c, "Choose a sheet on the left…").FontSize(11).TextColor(t.TextMuted).Wrap()
			} else {
				ui.Text(c, fmt.Sprintf("ID: %s", a.sheet.ID)).FontSize(12)
				ui.Text(c, fmt.Sprintf("Name: %s", a.sheet.Name)).FontSize(12)
				ui.Text(c, fmt.Sprintf("Scope: %s", a.sheet.Scope)).FontSize(12)
				ui.Text(c, fmt.Sprintf("Path: %s", a.sheetPath)).FontSize(12).Wrap()
				ui.Text(c, fmt.Sprintf("Blocks: %d", len(a.sheet.Blocks))).FontSize(12)
				if a.sheetDirty {
					ui.Text(c, "unsaved changes").FontSize(11).TextColor(ui.RGB(238, 202, 92))
				}
				if a.sheetMsg != "" {
					msgColor := t.Success
					if a.sheetMsgErr {
						msgColor = t.Danger
					}
					ui.Text(c, a.sheetMsg).FontSize(11).TextColor(msgColor).Wrap()
				}
			}
			return
		}
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Gap(8).Children(func() {
				a.inspector(c)
			})
		})
	})
}

func (a *App) consolePanel(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Height(170).Background(ui.RGB(15, 17, 27)).BorderWidth(0, 1, 0, 0).BorderColor(t.Border).Children(func() {
		ui.Row(c).Padding(6, 4).Gap(6).AlignItems(ui.Center).Background(ui.RGB(20, 23, 34)).Children(func() {
			ui.Text(c, "Console").Bold().FontSize(12)
			ui.Spacer(c)
			if ui.Button(c, "Clear").Clicked() {
				a.console.Clear()
			}
			if ui.Button(c, "Hide").Clicked() {
				a.showConsole = false
			}
		})
		lines, _ := a.console.Snapshot()
		if len(lines) > 400 {
			lines = lines[len(lines)-400:]
		}
		ui.ScrollBoth(c).Grow(1).Padding(6).Children(func() {
			ui.Column(c).Gap(1).Children(func() {
				for _, ln := range lines {
					col := ui.RGB(210, 214, 226)
					switch ln.Level {
					case console.Warn:
						col = ui.RGB(238, 202, 92)
					case console.Error:
						col = ui.RGB(238, 112, 112)
					case console.System:
						col = ui.RGB(120, 200, 230)
					}
					ui.Text(c, ln.At.Format("15:04:05")+"  "+ln.Text).FontSize(11).TextColor(col)
				}
			})
		})
	})
}

func (a *App) statusBar(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).Padding(8, 4).Gap(10).AlignItems(ui.Center).Background(ui.RGB(20, 23, 34)).BorderWidth(0, 1, 0, 0).BorderColor(t.Border).Children(func() {
		msg := a.status
		if msg == "" {
			msg = "Ready"
		}
		ui.Text(c, msg).FontSize(11).TextColor(t.TextMuted)
		ui.Spacer(c)
		if a.scene != nil {
			ui.Textf(c, "Tile %d,%d   Zoom %.0f%%", a.lastPaint.x, a.lastPaint.y, a.zoom*100).FontSize(11).TextColor(t.TextMuted)
		}
	})
}

func section(c *ui.Context, title string) {
	t := c.Theme()
	ui.Text(c, strings.ToUpper(title)).FontSize(10).Bold().TextColor(t.TextMuted).PaddingTop(1)
}

func sceneName(p *project.Project, rel string) string {
	if p == nil {
		return filepath.Base(rel)
	}
	s, err := p.LoadScene(rel)
	if err != nil {
		return filepath.Base(rel)
	}
	return s.Name
}

func (a *App) welcome(c *ui.Context) {
	t := c.Theme()
	ui.Box(c).Grow(1).Center().Background(t.Background).Children(func() {
		ui.Column(c).Width(560).Gap(12).Padding(28).Background(t.Surface).Border(1, t.Border).Radius(10).Children(func() {
			ui.Text(c, "LoveForge").Bold().FontSize(30).TextColor(ui.RGB(232, 92, 118))
			ui.Text(c, "Make 2D games for LÖVE 11.5 without leaving the editor.").FontSize(14).TextColor(t.TextMuted).Wrap()
			ui.Box(c).Height(8)
			ui.Text(c, "Start a project").Bold()
			ui.Row(c).Gap(8).Children(func() {
				if ui.PrimaryButton(c, "New from template").Clicked() {
					a.openDialogSoon(func() {
						a.dlgNew = true
						a.newName = "My Game"
						a.newDir = ""
					})
				}
				if ui.Button(c, "Open existing folder").Clicked() {
					a.pickOpenProject()
				}
			})
			if loaded, err := runner.FindLove(); err == nil {
				ui.Text(c, "LÖVE found: "+loaded).FontSize(11).TextColor(t.TextMuted)
			} else {
				ui.Text(c, "LÖVE not found - install 11.5 and put love on PATH.").FontSize(11).TextColor(ui.RGB(238, 202, 92))
			}
			ui.Box(c).Height(4)
			if len(a.settings.RecentProjects) > 0 {
				ui.Text(c, "Recent projects").Bold().FontSize(12)
				for _, root := range a.settings.RecentProjects {
					r := root
					name := r
					if _, err := os.Stat(filepath.Join(r, "project.json")); err == nil {
						if p, err := project.Load(r); err == nil {
							name = p.Name
						}
					}
					if ui.Button(c, name).Label(r).FillWidth().AlignItems(ui.Start).Clicked() {
						a.openProject(r)
					}
				}
				ui.Box(c).Height(4)
			}
			ui.Text(c, "Templates").Bold().FontSize(12)
			for _, id := range templates.Names() {
				ui.Text(c, "• "+templates.DisplayName(id)).FontSize(12)
			}
		})
	})
}

func (a *App) shortcuts(c *ui.Context) {
	c.OnWindowShortcut(ui.Cmd, ui.KeyS, func() { a.saveAndReload() })
	c.OnWindowShortcut(ui.Cmd|ui.Shift, ui.KeyS, func() { a.saveAndReload() })
	c.OnWindowShortcut(ui.Cmd, ui.KeyZ, func() { a.undoEdit() })
	c.OnWindowShortcut(ui.Cmd|ui.Shift, ui.KeyZ, func() { a.redoEdit() })
	c.OnWindowShortcut(ui.Cmd, ui.KeyY, func() { a.redoEdit() })
	c.OnWindowShortcut(ui.Cmd, ui.KeyN, func() {
		a.dlgNew = true
		a.newName = "My Game"
		a.newDir = ""
	})
	c.OnWindowShortcut(ui.Cmd, ui.KeyO, func() { a.pickOpenProject() })
	c.OnWindowShortcut(0, ui.KeyF5, func() { a.play() })
	c.OnWindowShortcut(ui.Shift, ui.KeyF5, func() { a.stop() })
	c.OnWindowShortcut(ui.Cmd, ui.KeyE, func() {
		a.exportForm.OutDir = "dist"
		a.dlgExport = true
	})
	c.OnWindowShortcut(0, ui.KeyEqual, func() { a.zoomIn() })
	c.OnWindowShortcut(0, ui.KeyMinus, func() { a.zoomOut() })
	c.OnWindowShortcut(0, ui.KeyDelete, func() { a.deleteSelected() })
}

func (a *App) pickOpenProject() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:     "Open LoveForge project",
			Directory: true,
			Parent:    a.win,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.win.Update(func() { a.openProject(paths[0]) })
	}()
}

func (a *App) deleteSelected() {
	a.requestDelete("Delete the selected item(s)? This is undoable after saving is not required — undo (Ctrl+Z) works until you save and restart.", a.deleteSelectedNow)
}

func (a *App) deleteSelectedNow() {
	if a.scene == nil {
		return
	}
	if len(a.selSet) > 1 {
		beforeE, beforeT := snapshotScene(a.scene)
		kept := a.scene.Entities[:0]
		for _, e := range a.scene.Entities {
			if !a.selSet[e.ID] {
				kept = append(kept, e)
			}
		}
		a.scene.Entities = kept
		a.pushSceneSnapshot("Delete entities", a.scene, beforeE, beforeT)
		a.selSet = nil
		a.selectedEntity = ""
		a.dirty = true
		a.canvasDirty = true
		return
	}
	if a.selectedEntity != "" {
		beforeE, beforeT := snapshotScene(a.scene)
		for i := range a.scene.Entities {
			if a.scene.Entities[i].ID == a.selectedEntity {
				a.scene.Entities = append(a.scene.Entities[:i], a.scene.Entities[i+1:]...)
				break
			}
		}
		a.pushSceneSnapshot("Delete entity", a.scene, beforeE, beforeT)
		a.selectedEntity = ""
		a.dirty = true
		a.canvasDirty = true
		return
	}
	if a.selectedTrigger != "" {
		beforeE, beforeT := snapshotScene(a.scene)
		for i := range a.scene.Triggers {
			if a.scene.Triggers[i].ID == a.selectedTrigger {
				a.scene.Triggers = append(a.scene.Triggers[:i], a.scene.Triggers[i+1:]...)
				break
			}
		}
		a.pushSceneSnapshot("Delete trigger", a.scene, beforeE, beforeT)
		a.selectedTrigger = ""
		a.dirty = true
		a.canvasDirty = true
	}
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func sortedKeys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// debuggerPanel shows the playtest runtime's live debug dump
// (loveforge-state/debug.json, written while LOVEFORGE_DEV=1).
func (a *App) debuggerPanel(c *ui.Context) {
	t := c.Theme()
	a.refreshDebug()
	ui.Column(c).Height(190).Background(ui.RGB(15, 17, 27)).BorderWidth(0, 1, 0, 0).BorderColor(t.Border).Children(func() {
		ui.Row(c).Padding(6, 4).Gap(6).AlignItems(ui.Center).Background(ui.RGB(20, 23, 34)).Children(func() {
			ui.Text(c, "Debugger").Bold().FontSize(12)
			ui.Text(c, "live playtest state").FontSize(11).TextColor(t.TextMuted)
			ui.Spacer(c)
			if ui.Button(c, "Hide").Clicked() {
				a.showDebugger = false
			}
		})
		runningScene := a.debugScene
		if runningScene == "" {
			runningScene = "—"
		}
		state := "stopped"
		if a.runner != nil && a.runner.Running() {
			state = "running"
		}
		ui.Text(c, fmt.Sprintf("Running scene: %s · Open in editor: %s · playtest %s", runningScene, a.scenePath, state)).FontSize(11).TextColor(t.TextMuted).PaddingLeft(8).PaddingTop(4)
		ui.Scroll(c).Grow(1).Padding(8).Children(func() {
			ui.Column(c).Gap(1).Children(func() {
				if len(a.debugLines) == 0 {
					ui.Text(c, "No debug data yet — press Play and the runtime will stream variables and entities here.").FontSize(11).TextColor(t.TextMuted)
				}
				for _, line := range a.debugLines {
					ui.Text(c, line).FontSize(11)
				}
			})
		})
	})
}
