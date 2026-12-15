package ui

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/loveforge/loveforge/internal/project"
)

// --- Layers: reorder / rename / lock / opacity (GDevelop Layers panel) ---

func (a *App) moveLayer(i, dir int) {
	if a.scene == nil {
		return
	}
	j := i + dir
	if j < 0 || j >= len(a.scene.Layers) {
		return
	}
	before := snapshotLayers(a.scene)
	a.scene.Layers[i], a.scene.Layers[j] = a.scene.Layers[j], a.scene.Layers[i]
	a.layer = j
	a.pushLayersSnapshot("Reorder layer", a.scene, before)
	a.dirty = true
	a.canvasDirty = true
}

func (a *App) layerControls(c *ui.Context, i int) {
	l := &a.scene.Layers[i]
	ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
		lockLabel := "Lock"
		if l.Locked {
			lockLabel = "Unlocked"
		}
		if ui.Button(c, lockLabel).Label("Lock layer").Clicked() {
			l.Locked = !l.Locked
			a.dirty = true
			a.canvasDirty = true
		}
		if ui.Button(c, "↑").Label("Move layer up").Disabled(i == 0).Clicked() {
			a.moveLayer(i, -1)
		}
		if ui.Button(c, "↓").Label("Move layer down").Disabled(i == len(a.scene.Layers)-1).Clicked() {
			a.moveLayer(i, 1)
		}
	})
	ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
		name := l.Name
		ui.TextInput(c, &name).Label("Layer name").Width(128).OnChange(func() {
			l.Name = name
			a.dirty = true
			a.canvasDirty = true
		})
		op := l.Opacity
		if ui.NumberInput(c, &op, 0, 1, 0.1).Label("Opacity").Width(100).Changed() {
			l.Opacity = op
			a.dirty = true
			a.canvasDirty = true
		}
	})
}

// --- Tileset flag editor (GDevelop hitboxes / Godot TileSet editor) ---

func tileDefOf(ts *project.Tileset, id int) *project.TileDef {
	for i := range ts.Tiles {
		if ts.Tiles[i].ID == id {
			return &ts.Tiles[i]
		}
	}
	ts.Tiles = append(ts.Tiles, project.TileDef{ID: id})
	return &ts.Tiles[len(ts.Tiles)-1]
}

func (a *App) tileFlagsEditor(c *ui.Context) {
	ts := a.currentTileset()
	if ts == nil || a.tileID <= 0 {
		return
	}
	def := tileDefOf(ts, a.tileID)
	section(c, fmt.Sprintf("Tile %d flags", a.tileID))
	name := def.Name
	textField(c, "Tile name", &name, func() { def.Name = name; a.dirty = true })
	ui.Toggle(c, &def.Solid, "Solid").OnChange(func() { a.dirty = true })
	ui.Toggle(c, &def.OneWay, "One-way").OnChange(func() { a.dirty = true })
	ui.Toggle(c, &def.Hazard, "Hazard").OnChange(func() { a.dirty = true })
	ui.Toggle(c, &def.Trigger, "Trigger cell").OnChange(func() { a.dirty = true })
	if ui.Button(c, "Save tileset").Clicked() {
		rel := ts.Path
		l := a.currentLayer()
		if l != nil && l.Tileset != "" {
			rel = l.Tileset
		}
		if rel == "" {
			a.errorf("tileset has no path to save to")
			return
		}
		if err := a.proj.SaveTileset(rel, ts); err != nil {
			a.errorf("save tileset: %v", err)
			return
		}
		a.logf("Saved tileset %s", rel)
	}
}

// --- Objects panel: templates + click-to-place (GDevelop Objects panel) ---

func (a *App) templateByID(id string) *project.Entity {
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

func (a *App) newTemplateObject() {
	if a.proj == nil {
		return
	}
	ids := map[string]bool{}
	for _, t := range a.proj.Templates {
		ids[t.ID] = true
	}
	id := "object"
	for n := 2; ids[id]; n++ {
		id = fmt.Sprintf("object-%d", n)
	}
	a.proj.Templates = append(a.proj.Templates, project.Entity{
		ID: id, Name: "New Object", Kind: "prop", W: 16, H: 16,
		Preset: project.Preset{Type: "none"},
	})
	a.selTemplate = id
	a.dirty = true
	name := "New Object"
	a.status = "Created object " + id + " — edit it below, then Place it on the map"
	_ = name
}

func (a *App) placeEntityFromTemplate(id string, tx, ty int) {
	tpl := a.templateByID(id)
	if tpl == nil || a.scene == nil {
		return
	}
	ts := float64(a.scene.TileSize)
	e := *deepEntity(tpl)
	e.Template = tpl.ID
	e.ID = a.uniqueEntityID(tpl)
	if e.Name == "" {
		e.Name = e.ID
	}
	e.X, e.Y = float64(tx)*ts, float64(ty)*ts
	beforeE, beforeT := snapshotScene(a.scene)
	a.scene.Entities = append(a.scene.Entities, e)
	a.pushSceneSnapshot("Place entity", a.scene, beforeE, beforeT)
	a.selectedEntity = e.ID
	a.selectedTrigger = ""
	a.dirty = true
	a.canvasDirty = true
	a.status = "Placed " + e.ID
}

func (a *App) objectsPanel(c *ui.Context) {
	t := c.Theme()
	section(c, "Objects (templates)")
	if a.proj == nil || len(a.proj.Templates) == 0 {
		ui.Text(c, "No object templates yet. Add one, edit it, then Place instances on the map.").FontSize(11).TextColor(t.TextMuted).Wrap()
	} else {
		for i := range a.proj.Templates {
			tpl := &a.proj.Templates[i]
			label := tpl.Name
			if label == "" {
				label = tpl.ID
			}
			active := tpl.ID == a.selTemplate
			row := ui.Row(c).Gap(4).AlignItems(ui.Center)
			row.Children(func() {
				b := ui.Button(c, label).Label(tpl.ID).Grow(1).AlignItems(ui.Start)
				if active {
					b = b.Background(t.Accent).TextColor(t.AccentText)
				}
				if b.Clicked() {
					a.selTemplate = tpl.ID
				}
				arming := a.placeTemplate == tpl.ID
				pb := ui.Button(c, "Place")
				if arming {
					pb = pb.Background(t.Accent).TextColor(t.AccentText)
				}
				if pb.Label("Place on map").Clicked() {
					if arming {
						a.placeTemplate = ""
						a.status = "Placement cancelled"
					} else {
						a.placeTemplate = tpl.ID
						a.tool = ToolSelect
						a.status = "Placing " + tpl.ID + " — click the map to drop it"
					}
				}
			})
			if tpl.Kind != "" {
				ui.Text(c, tpl.Kind+" · "+tpl.ID).FontSize(10).TextColor(t.TextMuted)
			}
		}
	}
	if ui.Button(c, "+ Object").FillWidth().Clicked() {
		a.newTemplateObject()
	}
	if tpl := a.templateByID(a.selTemplate); tpl != nil {
		ui.Divider(c)
		section(c, "Object inspector")
		textField(c, "Name", &tpl.Name, func() { a.dirty = true })
		textField(c, "Kind", &tpl.Kind, func() { a.dirty = true })
		w, h := tpl.W, tpl.H
		a.numberRow(c, "Size", &w, &h)
		tpl.W, tpl.H = w, h
		pt := tpl.Preset.Type
		if pt == "" {
			pt = "none"
		}
		types := []string{"none", "top_down_rpg", "platformer"}
		if ui.Select(c, &pt, types).Label("Movement preset").Changed() {
			tpl.Preset.Type = pt
			a.dirty = true
		}
		switch tpl.Preset.Type {
		case "top_down_rpg":
			ui.Toggle(c, &tpl.Preset.EightWay, "Eight-way").OnChange(func() { a.dirty = true })
			numberField(c, "Speed", &tpl.Preset.Speed, func() { a.dirty = true })
			numberField(c, "Acceleration", &tpl.Preset.Accel, func() { a.dirty = true })
			numberField(c, "Friction", &tpl.Preset.Friction, func() { a.dirty = true })
		case "platformer":
			numberField(c, "Speed", &tpl.Preset.Speed, func() { a.dirty = true })
			numberField(c, "Gravity", &tpl.Preset.Gravity, func() { a.dirty = true })
			numberField(c, "Jump speed", &tpl.Preset.JumpSpeed, func() { a.dirty = true })
			numberField(c, "Coyote time", &tpl.Preset.CoyoteTime, func() { a.dirty = true })
		}
		ui.Text(c, "Behaviors").FontSize(12).Bold()
		a.behaviorsEditor(c, tpl)
		if tpl.Sprite == nil {
			tpl.Sprite = &project.Sprite{FrameWidth: 16, FrameHeight: 16}
		}
		textField(c, "Sprite image", &tpl.Sprite.Image, func() { a.dirty = true; a.canvasDirty = true })
		fw := float64(tpl.Sprite.FrameWidth)
		fh := float64(tpl.Sprite.FrameHeight)
		a.numberRow(c, "Frame size", &fw, &fh)
		tpl.Sprite.FrameWidth, tpl.Sprite.FrameHeight = int(fw), int(fh)
		tags := strings.Join(tpl.Tags, ", ")
		ui.TextInput(c, &tags).Label("Tags, comma separated").OnChange(func() {
			tpl.Tags = splitCSV(tags)
			a.dirty = true
		})
		if ui.Button(c, "Delete object").Clicked() {
			for i := range a.proj.Templates {
				if a.proj.Templates[i].ID == tpl.ID {
					a.proj.Templates = append(a.proj.Templates[:i], a.proj.Templates[i+1:]...)
					break
				}
			}
			a.selTemplate = ""
			a.dirty = true
		}
	}
}

// --- Assets browser (Godot FileSystem dock) ---

func (a *App) refreshAssets() {
	a.assets = nil
	if a.proj == nil {
		return
	}
	root := filepath.Join(a.proj.Root, "assets")
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if rel, err := filepath.Rel(a.proj.Root, path); err == nil {
			a.assets = append(a.assets, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(a.assets)
}

func (a *App) importAsset() {
	if a.proj == nil {
		return
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: "Import asset into project", Parent: a.win})
		if err != nil || len(paths) == 0 {
			return
		}
		src := paths[0]
		dstDir := filepath.Join(a.proj.Root, "assets", "imported")
		_ = os.MkdirAll(dstDir, 0o755)
		dst := filepath.Join(dstDir, filepath.Base(src))
		in, err := os.Open(src)
		if err != nil {
			a.win.Update(func() { a.errorf("import: %v", err) })
			return
		}
		defer in.Close()
		out, err := os.Create(dst)
		if err != nil {
			a.win.Update(func() { a.errorf("import: %v", err) })
			return
		}
		_, err = io.Copy(out, in)
		_ = out.Close()
		a.win.Update(func() {
			if err != nil {
				a.errorf("import: %v", err)
				return
			}
			a.refreshAssets()
			a.logf("Imported %s", filepath.ToSlash(filepath.Join("assets", "imported", filepath.Base(src))))
		})
	}()
}

func (a *App) assetsPanel(c *ui.Context) {
	t := c.Theme()
	section(c, "Assets")
	filter := a.assetFilter
	ui.TextInput(c, &filter).Label("Filter assets").FillWidth().OnChange(func() { a.assetFilter = filter })
	shown := 0
	for _, rel := range a.assets {
		if a.assetFilter != "" && !strings.Contains(strings.ToLower(rel), strings.ToLower(a.assetFilter)) {
			continue
		}
		shown++
		r := rel
		if ui.Button(c, filepath.Base(rel)).Label(rel).FillWidth().AlignItems(ui.Start).Clicked() {
			a.status = r
		}
	}
	if shown == 0 {
		ui.Text(c, "No assets match. Import one below.").FontSize(11).TextColor(t.TextMuted).Wrap()
	}
	if ui.Button(c, "Import…").Label("Import file into assets").FillWidth().Clicked() {
		a.importAsset()
	}
	ui.Text(c, "Imported files land in assets/imported/. Click a file to copy its project path into the status bar.").FontSize(11).TextColor(t.TextMuted).Wrap()
}

// --- Behaviors editor (shared by entity + template inspectors) ---

func (a *App) behaviorsEditor(c *ui.Context, e *project.Entity) {
	for bi := range e.Behaviors {
		b := &e.Behaviors[bi]
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			typ := b.Type
			if ui.Select(c, &typ, project.BehaviorKinds).Label("Behavior type").Width(120).Changed() {
				b.Type = typ
				a.dirty = true
			}
			switch b.Type {
			case "patrol":
				numberField(c, "Speed", &b.Speed, func() { a.dirty = true })
				numberField(c, "Distance", &b.Distance, func() { a.dirty = true })
			case "bob":
				numberField(c, "Amount", &b.Amount, func() { a.dirty = true })
				numberField(c, "Period", &b.Period, func() { a.dirty = true })
			case "spin":
				numberField(c, "Deg/sec", &b.Speed, func() { a.dirty = true })
			case "health_regen":
				numberField(c, "HP/sec", &b.Speed, func() { a.dirty = true })
			}
			if ui.Button(c, "Remove").Clicked() {
				e.Behaviors = append(e.Behaviors[:bi], e.Behaviors[bi+1:]...)
				a.dirty = true
				return
			}
		})
	}
	if ui.Button(c, "+ Behavior").Clicked() {
		e.Behaviors = append(e.Behaviors, project.Behavior{Type: "patrol", Speed: 40, Distance: 48})
		a.dirty = true
	}
}

// --- Bulk inspector for multi-selected entities ---

func (a *App) bulkInspector(c *ui.Context) {
	t := c.Theme()
	ui.Text(c, fmt.Sprintf("%d entities selected", len(a.selSet))).Bold().FontSize(16)
	ui.Text(c, "Bulk actions apply to every selected entity. Drag any of them on the map to move the group.").FontSize(11).TextColor(t.TextMuted).Wrap()
	types := []string{"none", "top_down_rpg", "platformer"}
	pt := "none"
	if ui.Select(c, &pt, types).Label("Set movement preset").Changed() {
		for i := range a.scene.Entities {
			if a.selSet[a.scene.Entities[i].ID] {
				a.scene.Entities[i].Preset.Type = pt
			}
		}
		a.dirty = true
		a.canvasDirty = true
	}
	ui.Row(c).Gap(6).Children(func() {
		if ui.Button(c, "Duplicate all").Clicked() {
			a.duplicateSelected()
		}
		if ui.Button(c, "Delete all").Clicked() {
			a.deleteSelected()
		}
	})
	if ui.Button(c, "Clear selection").Clicked() {
		a.selSet = nil
		a.selectedEntity = ""
		a.canvasDirty = true
	}
}

func (a *App) duplicateSelected() {
	if a.scene == nil || len(a.selSet) == 0 {
		return
	}
	beforeE, beforeT := snapshotScene(a.scene)
	newSet := map[string]bool{}
	var first string
	for i := range a.scene.Entities {
		src := &a.scene.Entities[i]
		if !a.selSet[src.ID] {
			continue
		}
		cp := deepEntity(src)
		cp.ID = a.uniqueEntityID(src)
		cp.X += 16
		cp.Y += 16
		if cp.Name == "" {
			cp.Name = cp.ID
		}
		a.scene.Entities = append(a.scene.Entities, *cp)
		newSet[cp.ID] = true
		if first == "" {
			first = cp.ID
		}
	}
	a.pushSceneSnapshot("Duplicate entities", a.scene, beforeE, beforeT)
	a.selSet = newSet
	a.selectedEntity = first
	a.dirty = true
	a.canvasDirty = true
	a.status = fmt.Sprintf("Duplicated %d entit(ies)", len(newSet))
}
