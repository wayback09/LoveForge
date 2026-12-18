package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/loveforge/loveforge/internal/project"
	"github.com/loveforge/loveforge/internal/undo"
)

func (a *App) inspector(c *ui.Context) {
	t := c.Theme()
	if len(a.selSet) > 1 && a.tab == 0 {
		a.bulkInspector(c)
		return
	}
	// The inspector follows the left sidebar context so it never shows
	// stale scene properties while browsing other panels.
	switch a.leftTab {
	case 1:
		a.tilesContext(c)
		return
	case 2:
		if tpl := a.templateByID(a.selTemplate); tpl != nil {
			a.objectContext(c, tpl)
			return
		}
	case 3:
		a.spriteContext(c)
		return
	case 4:
		a.assetContext(c)
		return
	}
	if e := a.selectedEntityPtr(); e != nil {
		a.entityInspector(c, e)
		return
	}
	if tr := a.selectedTriggerPtr(); tr != nil {
		a.triggerInspector(c, tr)
		return
	}
	ui.Text(c, "Inspector").Bold().FontSize(14)
	if a.scene == nil {
		ui.Text(c, "No scene selected.").FontSize(12).TextColor(t.TextMuted)
		return
	}
	a.sceneInspector(c)
}

func (a *App) entityInspector(c *ui.Context, e *project.Entity) {
	t := c.Theme()
	res := a.resolved(e)
	ui.Text(c, "Entity").FontSize(11).TextColor(t.TextMuted)
	ui.Text(c, shorten(e.Name, 30)).Bold().FontSize(16).SingleLine()
	if e.Template != "" {
		ui.Text(c, "Template: "+e.Template).FontSize(11).TextColor(t.TextMuted)
		if res != nil && (e.W <= 0 || e.Sprite == nil) {
			ui.Text(c, "This instance inherits its size, sprite and movement preset from the template. Customize it to override them per instance.").FontSize(11).TextColor(t.TextMuted).Wrap()
			if ui.Button(c, "Customize in this scene").Clicked() {
				a.customizeEntity(e)
			}
		}
	}
	ui.Box(c).Height(4)

	textField(c, "ID", &e.ID, func() { a.dirty = true })
	textField(c, "Name", &e.Name, func() { a.dirty = true; a.canvasDirty = true })
	a.numberRow(c, "Position", &e.X, &e.Y)
	// Show inherited dimensions (template/sprite) instead of 0; editing a
	// field writes an explicit override on this instance.
	dispW, dispH := e.W, e.H
	if res != nil {
		if dispW <= 0 {
			dispW = res.W
		}
		if dispH <= 0 {
			dispH = res.H
		}
	}
	a.numberRow(c, "Size", &dispW, &dispH)
	e.W, e.H = dispW, dispH
	if res != nil && (e.W <= 0 || e.H <= 0) {
		ui.Textf(c, "Runtime size: %.0f x %.0f", res.W, res.H).FontSize(11).TextColor(t.TextMuted)
	}

	ui.Box(c).Height(4)
	section(c, "Movement preset")
	preset := e.Preset
	if preset.Type == "" {
		preset.Type = "none"
		if res != nil && res.Preset.Type != "" {
			preset = res.Preset
		}
	}
	// Display inherited preset values (not zeros) for unset fields.
	if res != nil && res.Preset.Type != "" {
		if preset.Speed == 0 {
			preset.Speed = res.Preset.Speed
		}
		if preset.Accel == 0 {
			preset.Accel = res.Preset.Accel
		}
		if preset.Friction == 0 {
			preset.Friction = res.Preset.Friction
		}
		if preset.Gravity == 0 {
			preset.Gravity = res.Preset.Gravity
		}
		if preset.JumpSpeed == 0 {
			preset.JumpSpeed = res.Preset.JumpSpeed
		}
		if preset.CoyoteTime == 0 {
			preset.CoyoteTime = res.Preset.CoyoteTime
		}
		if preset.JumpBuffer == 0 {
			preset.JumpBuffer = res.Preset.JumpBuffer
		}
		if preset.MaxFall == 0 {
			preset.MaxFall = res.Preset.MaxFall
		}
		if res.Preset.EightWay {
			preset.EightWay = true
		}
	}
	types := []string{"none", "top_down_rpg", "platformer"}
	changed := false
	ui.Select(c, &preset.Type, types).Label("Preset").OnChange(func() { changed = true })
	if changed {
		e.Preset = preset
		a.dirty = true
	}
	switch preset.Type {
	case "top_down_rpg":
		ui.Toggle(c, &preset.EightWay, "Eight-way movement").OnChange(func() { e.Preset = preset; a.dirty = true })
		numberField(c, "Speed", &preset.Speed, func() { e.Preset = preset; a.dirty = true })
		numberField(c, "Acceleration", &preset.Accel, func() { e.Preset = preset; a.dirty = true })
		numberField(c, "Friction", &preset.Friction, func() { e.Preset = preset; a.dirty = true })
	case "platformer":
		numberField(c, "Speed", &preset.Speed, func() { e.Preset = preset; a.dirty = true })
		numberField(c, "Acceleration", &preset.Accel, func() { e.Preset = preset; a.dirty = true })
		numberField(c, "Friction", &preset.Friction, func() { e.Preset = preset; a.dirty = true })
		numberField(c, "Gravity", &preset.Gravity, func() { e.Preset = preset; a.dirty = true })
		numberField(c, "Jump speed", &preset.JumpSpeed, func() { e.Preset = preset; a.dirty = true })
		numberField(c, "Coyote time", &preset.CoyoteTime, func() { e.Preset = preset; a.dirty = true })
		numberField(c, "Jump buffer", &preset.JumpBuffer, func() { e.Preset = preset; a.dirty = true })
		numberField(c, "Max fall", &preset.MaxFall, func() { e.Preset = preset; a.dirty = true })
	}

	ui.Box(c).Height(4)
	section(c, "Behaviors")
	a.behaviorsEditor(c, e)

	ui.Box(c).Height(4)
	section(c, "Tags")
	tags := strings.Join(e.Tags, ", ")
	ui.TextInput(c, &tags).Label("Tags, comma separated").OnChange(func() {
		e.Tags = splitCSV(tags)
		a.dirty = true
	})

	ui.Box(c).Height(4)
	section(c, "Event sheets")
	a.eventsChecklist(c, &e.Events, "entity")

	ui.Box(c).Height(4)
	section(c, "Variables")
	a.propertiesEditor(c, &e.Properties, e.ID)
}

func (a *App) customizeEntity(e *project.Entity) {
	res := a.resolved(e)
	if res == nil {
		return
	}
	cp := deepEntity(res)
	if cp.Sprite != nil {
		cp.Sprite.Image = res.Sprite.Image
	}
	e.W, e.H = cp.W, cp.H
	e.Preset = cp.Preset
	e.Kind = cp.Kind
	if e.Sprite == nil {
		e.Sprite = cp.Sprite
	}
	if e.Name == "" {
		e.Name = cp.Name
	}
	a.dirty = true
	a.canvasDirty = true
	a.status = "Customized " + e.ID
}

func (a *App) triggerInspector(c *ui.Context, tr *project.Trigger) {
	t := c.Theme()
	ui.Text(c, "Trigger").FontSize(11).TextColor(t.TextMuted)
	ui.Text(c, tr.Name).Bold().FontSize(16)
	textField(c, "ID", &tr.ID, func() {
		a.selectedTrigger = tr.ID
		a.dirty = true
		a.canvasDirty = true
	})
	textField(c, "Name", &tr.Name, func() { a.dirty = true })
	a.numberRow(c, "Position", &tr.X, &tr.Y)
	a.numberRow(c, "Size", &tr.W, &tr.H)
	textField(c, "Signal", &tr.Event, func() { a.dirty = true })
	ui.Toggle(c, &tr.Once, "Fire once").OnChange(func() { a.dirty = true })
	enabled := tr.Enabled == nil || *tr.Enabled
	ui.Toggle(c, &enabled, "Enabled").OnChange(func() {
		v := enabled
		tr.Enabled = &v
		a.dirty = true
	})
	ui.Box(c).Height(8)
	if ui.Button(c, "Delete trigger").Clicked() {
		a.selectedTrigger = tr.ID
		a.deleteSelected()
	}
	ui.Text(c, "Attach an event block with the Trigger Enter trigger and this trigger's ID.").FontSize(11).TextColor(t.TextMuted).Wrap()
}

func (a *App) sceneInspector(c *ui.Context) {
	t := c.Theme()
	ui.Text(c, shorten(a.scene.Name, 30)).Bold().FontSize(16).SingleLine()
	textField(c, "Scene ID", &a.scene.ID, func() { a.dirty = true })
	textField(c, "Name", &a.scene.Name, func() { a.dirty = true })
	w := float64(a.scene.Size.Width)
	h := float64(a.scene.Size.Height)
	changed := false
	labelRow(c, "Width", func() {
		if ui.NumberInput(c, &w, 4, 512, 1).Label("Width").Grow(1).Changed() {
			changed = true
		}
	})
	labelRow(c, "Height", func() {
		if ui.NumberInput(c, &h, 4, 512, 1).Label("Height").Grow(1).Changed() {
			changed = true
		}
	})
	if changed && (int(w) != a.scene.Size.Width || int(h) != a.scene.Size.Height) {
		a.resizeScene(int(w), int(h))
	}
	labelRow(c, "Background", func() {
		bg := a.scene.Background
		ui.TextInput(c, &bg).Label("Background color").Grow(1).OnChange(func() {
			a.scene.Background = bg
			a.dirty = true
			a.canvasDirty = true
		})
		if col, ok := parseColor(bg); ok {
			ui.Box(c).Size(26, 26).Background(col).Border(1, t.Border).Radius(4)
		}
	})

	ui.Box(c).Height(4)
	section(c, "Scene events")
	a.eventsChecklist(c, &a.scene.Events, "scene")

	ui.Box(c).Height(4)
	section(c, "Lighting")
	dark := a.scene.Darkness
	labelRow(c, "Darkness", func() {
		if ui.NumberInput(c, &dark, 0, 0.95, 0.05).Label("Scene darkness").Grow(1).Changed() {
			a.scene.Darkness = dark
			a.dirty = true
			a.canvasDirty = true
		}
	})
	ui.Text(c, "Darkness dims the scene; entities with a Light behavior glow through it.").FontSize(11).TextColor(t.TextMuted).Wrap()

	section(c, "Camera")
	follow := a.scene.Camera.Follow
	followOpts := append([]string{""}, a.entityIDs()...)
	if !contains(followOpts, follow) {
		followOpts = append(followOpts, follow)
	}
	labelRow(c, "Follow", func() {
		if ui.Select(c, &follow, followOpts).Label("Follow entity").Grow(1).Changed() {
			a.scene.Camera.Follow = follow
			a.dirty = true
		}
	})
	smooth := a.scene.Camera.Smooth
	labelRow(c, "Smoothing", func() {
		if ui.NumberInput(c, &smooth, 0, 60, 0.5).Label("Smoothing").Grow(1).Changed() {
			a.scene.Camera.Smooth = smooth
			a.dirty = true
		}
	})
	ui.Toggle(c, &a.scene.Camera.Clamp, "Clamp").Label("Clamp camera to scene").OnChange(func() { a.dirty = true })
	zoom := a.scene.Camera.Zoom
	labelRow(c, "Camera zoom", func() {
		if ui.NumberInput(c, &zoom, 0.25, 4, 0.25).Label("Zoom").Grow(1).Changed() {
			a.scene.Camera.Zoom = zoom
			a.dirty = true
		}
	})

	ui.Box(c).Height(4)
	section(c, "Project")
	start := a.proj.StartScene == a.scenePath
	ui.Toggle(c, &start, "Start scene").OnChange(func() {
		if start {
			a.proj.StartScene = a.scenePath
		} else if a.proj.StartScene == a.scenePath {
			a.proj.StartScene = ""
		}
		a.dirty = true
	})
	ui.Text(c, "Project variables").FontSize(12).Bold()
	a.propertiesEditor(c, &a.proj.Variables, "project")

	ui.Box(c).Height(4)
	section(c, "Danger zone")
	ui.Row(c).Gap(6).Children(func() {
		if ui.Button(c, "Delete scene").Clicked() {
			a.deleteScene()
		}
		if ui.Button(c, "Duplicate scene").Clicked() {
			a.duplicateScene()
		}
	})
}

func (a *App) eventsChecklist(c *ui.Context, list *[]string, scope string) {
	t := c.Theme()
	a.loadSheets()
	shown := 0
	for _, rel := range a.sheets {
		s, err := a.proj.LoadSheet(rel)
		if err != nil || s.Scope != scope {
			continue
		}
		shown++
		id := project.SheetIDFromPath(rel)
		on := contains(*list, id)
		ui.Toggle(c, &on, id).OnChange(func() {
			if on {
				if !contains(*list, id) {
					*list = append(*list, id)
				}
			} else {
				out := (*list)[:0]
				for _, v := range *list {
					if v != id {
						out = append(out, v)
					}
				}
				*list = out
			}
			a.dirty = true
		})
	}
	if shown == 0 {
		ui.Text(c, "No "+scope+" event sheets yet. Create one in the Events tab.").FontSize(11).TextColor(t.TextMuted).Wrap()
	}
}

func (a *App) propertiesEditor(c *ui.Context, m *map[string]any, owner string) {
	t := c.Theme()
	if *m == nil {
		*m = map[string]any{}
	}
	keys := sortedKeys(*m)
	for _, k := range keys {
		if k == "" {
			continue
		}
		key := k
		val := (*m)[k]
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			ui.Text(c, key).FontSize(12).Width(92)
			switch v := val.(type) {
			case bool:
				b := v
				ui.Checkbox(c, &b, "").Grow(1).OnChange(func() {
					(*m)[key] = b
					a.dirty = true
				})
			case float64:
				n := v
				ui.NumberInput(c, &n, -1e9, 1e9, 1).Grow(1).OnChange(func() {
					(*m)[key] = n
					a.dirty = true
				})
			case int:
				n := float64(v)
				ui.NumberInput(c, &n, -1e9, 1e9, 1).Grow(1).OnChange(func() {
					(*m)[key] = n
					a.dirty = true
				})
			case string:
				s := v
				ui.TextInput(c, &s).Grow(1).OnChange(func() {
					(*m)[key] = s
					a.dirty = true
				})
			default:
				ui.Text(c, fmt.Sprint(v)).FontSize(11).TextColor(t.TextMuted)
			}
			if ui.Button(c, "x").Width(26).Clicked() {
				delete(*m, key)
				a.dirty = true
			}
		})
	}
	ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
		ui.TextInput(c, &a.newPropKey).Label("New variable").Width(110)
		ui.TextInput(c, &a.newPropValue).Label("Value").Width(90)
		if ui.Button(c, "Add").Disabled(strings.TrimSpace(a.newPropKey) == "").Clicked() {
			key := strings.TrimSpace(a.newPropKey)
			(*m)[key] = parseValue(a.newPropValue)
			a.newPropKey = ""
			a.newPropValue = ""
			a.dirty = true
			a.status = "Added " + owner + " variable " + key
		}
	})
}

func parseValue(s string) any {
	s = strings.TrimSpace(s)
	if s == "true" {
		return true
	}
	if s == "false" {
		return false
	}
	if n, err := strconv.ParseFloat(s, 64); err == nil {
		return n
	}
	return s
}

func textField(c *ui.Context, label string, value *string, onChange func()) {
	t := c.Theme()
	ui.Column(c).Gap(2).Children(func() {
		ui.Text(c, label).FontSize(11).TextColor(t.TextMuted)
		ui.TextInput(c, value).Label(label).FillWidth().OnChange(onChange)
	})
}

func labelRow(c *ui.Context, label string, body func()) {
	t := c.Theme()
	ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).FontSize(11).TextColor(t.TextMuted).Width(80)
		body()
	})
}

func numberField(c *ui.Context, label string, value *float64, onChange func()) {
	labelRow(c, label, func() {
		ui.NumberInput(c, value, -1e9, 1e9, 1).Label(label).Grow(1).OnChange(onChange)
	})
}

func (a *App) numberRow(c *ui.Context, label string, x, y *float64) {
	for _, f := range []struct {
		name string
		v    *float64
	}{{label + " X", x}, {label + " Y", y}} {
		f := f
		numberField(c, f.name, f.v, func() {
			a.dirty = true
			a.canvasDirty = true
		})
	}
}

func (a *App) entityIDs() []string {
	out := []string{}
	if a.scene == nil {
		return out
	}
	for _, e := range a.scene.Entities {
		out = append(out, e.ID)
	}
	return out
}

func splitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func deepEntity(e *project.Entity) *project.Entity {
	cp := *e
	if e.Sprite != nil {
		sp := *e.Sprite
		sp.Slices = append([]project.SpriteSlice(nil), e.Sprite.Slices...)
		sp.Animations = map[string]project.Animation{}
		for k, v := range e.Sprite.Animations {
			v.Frames = append([]int(nil), v.Frames...)
			v.FrameDurations = append([]float64(nil), v.FrameDurations...)
			v.Events = append([]project.AnimEvent(nil), v.Events...)
			sp.Animations[k] = v
		}
		cp.Sprite = &sp
	}
	cp.Events = append([]string(nil), e.Events...)
	cp.Tags = append([]string(nil), e.Tags...)
	if e.Properties != nil {
		cp.Properties = map[string]any{}
		for k, v := range e.Properties {
			cp.Properties[k] = v
		}
	}
	return &cp
}

func (a *App) addEntity() {
	if a.scene == nil || a.proj == nil {
		return
	}
	var tpl *project.Entity
	if len(a.proj.Templates) > 0 {
		tpl = &a.proj.Templates[0]
		// Prefer a player template when placing the first entity.
		if len(a.scene.Entities) == 0 {
			for i := range a.proj.Templates {
				for _, tag := range a.proj.Templates[i].Tags {
					if tag == "player" {
						tpl = &a.proj.Templates[i]
					}
				}
			}
		}
	}
	ts := float64(a.scene.TileSize)
	e := project.Entity{X: ts * 2, Y: ts * 2, W: ts, H: ts, Kind: "prop"}
	if tpl != nil {
		cp := deepEntity(tpl)
		e = *cp
		e.Template = tpl.ID
	}
	e.ID = a.uniqueEntityID(tpl)
	if e.Name == "" {
		e.Name = e.ID
	}
	if e.X == 0 && e.Y == 0 {
		e.X, e.Y = ts*2, ts*2
	}
	beforeE, beforeT := snapshotScene(a.scene)
	a.scene.Entities = append(a.scene.Entities, e)
	a.pushSceneSnapshot("Add entity", a.scene, beforeE, beforeT)
	a.selectedEntity = e.ID
	a.selectedTrigger = ""
	a.dirty = true
	a.canvasDirty = true
	a.status = "Added entity " + e.ID
}

func (a *App) uniqueEntityID(tpl *project.Entity) string {
	base := "entity"
	if tpl != nil && tpl.ID != "" {
		base = tpl.ID
	}
	ids := map[string]bool{}
	for _, e := range a.scene.Entities {
		ids[e.ID] = true
	}
	if !ids[base] {
		return base
	}
	for i := 2; ; i++ {
		id := fmt.Sprintf("%s-%d", base, i)
		if !ids[id] {
			return id
		}
	}
}

func (a *App) addTrigger() {
	if a.scene == nil {
		return
	}
	ts := float64(a.scene.TileSize)
	beforeE, beforeT := snapshotScene(a.scene)
	t := project.Trigger{ID: a.uniqueTriggerID(), Name: "Trigger", X: ts * 2, Y: ts * 3, W: ts * 4, H: ts * 2}
	a.scene.Triggers = append(a.scene.Triggers, t)
	a.pushSceneSnapshot("Add trigger", a.scene, beforeE, beforeT)
	a.selectedTrigger = t.ID
	a.selectedEntity = ""
	a.dirty = true
	a.canvasDirty = true
}

func (a *App) addLayer(kind string) {
	if a.scene == nil {
		return
	}
	n := a.scene.Size.Width * a.scene.Size.Height
	name := "Tiles"
	id := "tiles"
	if kind == "collision" {
		name = "Collision"
		id = "collision"
	}
	ids := map[string]bool{}
	for _, l := range a.scene.Layers {
		ids[l.ID] = true
	}
	if ids[id] {
		for i := 2; ; i++ {
			cand := fmt.Sprintf("%s-%d", id, i)
			if !ids[cand] {
				id = cand
				break
			}
		}
	}
	before := snapshotLayers(a.scene)
	l := project.Layer{ID: id, Name: name, Type: kind, Visible: true, Opacity: 1, Data: make([]int, n)}
	if kind == "tile" {
		if ts := a.tilesets; ts != nil && len(a.scene.Layers) > 0 {
			for _, ex := range a.scene.Layers {
				if ex.Tileset != "" {
					l.Tileset = ex.Tileset
					break
				}
			}
		}
	}
	a.scene.Layers = append(a.scene.Layers, l)
	a.pushLayersSnapshot("Add layer", a.scene, before)
	a.layer = len(a.scene.Layers) - 1
	a.loadTilesets()
	a.dirty = true
	a.canvasDirty = true
}

func (a *App) deleteLayer() {
	name := ""
	if l := a.currentLayer(); l != nil {
		name = l.Name
	}
	a.requestDelete("Delete layer "+name+"? Its tiles will be lost (undoable until the editor restarts).", a.deleteLayerNow)
}

func (a *App) deleteLayerNow() {
	if a.scene == nil || len(a.scene.Layers) <= 1 {
		return
	}
	i := a.layer
	if i < 0 || i >= len(a.scene.Layers) {
		return
	}
	before := snapshotLayers(a.scene)
	a.scene.Layers = append(a.scene.Layers[:i], a.scene.Layers[i+1:]...)
	a.pushLayersSnapshot("Delete layer", a.scene, before)
	if a.layer >= len(a.scene.Layers) {
		a.layer = len(a.scene.Layers) - 1
	}
	a.loadTilesets()
	a.dirty = true
	a.canvasDirty = true
}

func (a *App) resizeScene(w, h int) {
	if a.scene == nil || w <= 0 || h <= 0 {
		return
	}
	oldW, oldH := a.scene.Size.Width, a.scene.Size.Height
	beforeLayers := snapshotLayers(a.scene)
	for i := range a.scene.Layers {
		data := make([]int, w*h)
		for y := 0; y < minInt(oldH, h); y++ {
			for x := 0; x < minInt(oldW, w); x++ {
				data[y*w+x] = a.scene.Layers[i].Data[y*oldW+x]
			}
		}
		a.scene.Layers[i].Data = data
	}
	a.scene.Size.Width, a.scene.Size.Height = w, h
	afterLayers := snapshotLayers(a.scene)
	s := a.scene
	a.undo.Push(&undo.Func{
		Name: "Resize scene",
		DoFn: func() {
			s.Size.Width, s.Size.Height = w, h
			s.Layers = afterLayers
			a.dirty = true
			a.canvasDirty = true
		},
		UndoFn: func() {
			s.Size.Width, s.Size.Height = oldW, oldH
			s.Layers = beforeLayers
			a.dirty = true
			a.canvasDirty = true
		},
	})
	a.canvas = nil
	a.canvasDirty = true
	a.dirty = true
}

func (a *App) duplicateScene() {
	if a.scene == nil || a.proj == nil {
		return
	}
	id := a.scene.ID + "-copy"
	names := map[string]bool{}
	for _, rel := range a.scenes {
		names[project.SheetIDFromPath(rel)] = true
	}
	for i := 2; names[id]; i++ {
		id = fmt.Sprintf("%s-copy-%d", a.scene.ID, i)
	}
	cp := *a.scene
	cp.ID = id
	cp.Name = a.scene.Name + " copy"
	cp.Path = ""
	cp.Layers = append([]project.Layer(nil), a.scene.Layers...)
	for i := range cp.Layers {
		cp.Layers[i].Data = append([]int(nil), a.scene.Layers[i].Data...)
	}
	cp.Entities = append([]project.Entity(nil), a.scene.Entities...)
	cp.Triggers = append([]project.Trigger(nil), a.scene.Triggers...)
	cp.Events = append([]string(nil), a.scene.Events...)
	rel := "scenes/" + id + ".json"
	if err := a.proj.SaveScene(rel, &cp); err != nil {
		a.errorf("duplicate scene: %v", err)
		return
	}
	a.scenes = append(a.scenes, rel)
	a.loadScene(rel)
}

func (a *App) deleteScene() {
	name := ""
	if a.scene != nil {
		name = a.scene.Name
	}
	a.requestDelete("Delete scene "+name+" and its scene file?", a.deleteSceneNow)
}

func (a *App) deleteSceneNow() {
	if a.scene == nil || a.scenePath == "" {
		return
	}
	if len(a.scenes) <= 1 {
		a.errorf("A project needs at least one scene")
		return
	}
	abs := filepath.Join(a.proj.Root, filepath.FromSlash(a.scenePath))
	if err := os.Remove(abs); err != nil {
		a.errorf("delete scene: %v", err)
		return
	}
	old := a.scenePath
	a.scenes = nil
	for _, rel := range mustListScenes(a.proj) {
		if rel != old {
			a.scenes = append(a.scenes, rel)
		}
	}
	if a.proj.StartScene == old {
		a.proj.StartScene = a.scenes[0]
		a.dirty = true
	}
	a.scene = nil
	a.scenePath = ""
	if len(a.scenes) > 0 {
		a.loadScene(a.scenes[0])
	}
}

func mustListScenes(p *project.Project) []string {
	scenes, err := p.ListScenes()
	if err != nil {
		return nil
	}
	return scenes
}

func (a *App) openSceneDialog() {
	a.sceneForm = SceneForm{ID: "scene", Name: "New scene", W: 30, H: 17, Tile: 16}
	if a.proj != nil {
		a.sceneForm.Tile = float64(a.proj.TileSize)
	}
	a.dlgScene = true
}
