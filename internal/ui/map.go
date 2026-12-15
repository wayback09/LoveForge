package ui

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/loveforge/loveforge/internal/project"
	"github.com/loveforge/loveforge/internal/tilemap"
	"github.com/loveforge/loveforge/internal/undo"
)

// viewportState is saved for the pointer handlers.
type viewportState struct {
	rect ui.Rect
	dst  ui.Rect
}

func (a *App) mapPanel(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Fill().Gap(0).Children(func() {
		// Map toolbar.
		ui.Row(c).Padding(6, 8).Gap(6).AlignItems(ui.Center).Wrap().Background(t.Surface).Border(0, t.Border).Children(func() {
			if a.scene == nil {
				ui.Text(c, "No scene").TextColor(t.TextMuted)
				return
			}
			ui.Text(c, shorten(a.scene.Name, 18)).Bold()
			ui.Text(c, fmt.Sprintf("%dx%d", a.scene.Size.Width, a.scene.Size.Height)).FontSize(12).TextColor(t.TextMuted)
			ui.Spacer(c)
			if ui.Button(c, "-").Label("Zoom out").Width(24).Clicked() {
				a.zoomOut()
			}
			ui.Textf(c, "%.0f%%", a.zoom*100).FontSize(12).Width(36)
			if ui.Button(c, "+").Label("Zoom in").Width(24).Clicked() {
				a.zoomIn()
			}
			if ui.Button(c, "Fit").Clicked() {
				a.fitView()
			}
			ui.Toggle(c, &a.showGrid, "Grid").Label("Show grid")
			ui.Toggle(c, &a.snap, "Snap")
			ui.Toggle(c, &a.showCollision, "Hitboxes")
			ui.Toggle(c, &a.showCollisionLayer, "Collision")
		})
		a.mapViewport(c)
	})
}

func (a *App) zoomIn() {
	if a.zoom < 8 {
		a.zoom *= 1.25
		if a.zoom > 8 {
			a.zoom = 8
		}
		a.canvasDirty = true
	}
}

func (a *App) zoomOut() {
	if a.zoom > 0.25 {
		a.zoom /= 1.25
		if a.zoom < 0.25 {
			a.zoom = 0.25
		}
		a.canvasDirty = true
	}
}

// fitView zooms the map to fit the visible viewport.
func (a *App) fitView() {
	if a.scene == nil {
		return
	}
	w := float32(a.scene.Size.Width * a.scene.TileSize)
	h := float32(a.scene.Size.Height * a.scene.TileSize)
	availW, availH := float32(680), float32(500)
	if a.viewRect.W > 80 && a.viewRect.H > 80 {
		availW, availH = a.viewRect.W-48, a.viewRect.H-48
	}
	a.zoom = fitZoom(w, h, availW, availH)
	a.panX, a.panY = 0, 0
	a.canvasDirty = true
}

// fitZoom picks the largest pleasant zoom level that fits w x h in the
// available viewport.
func fitZoom(w, h, availW, availH float32) float32 {
	if w <= 0 || h <= 0 || availW <= 0 || availH <= 0 {
		return 1
	}
	fit := float32(math.Min(float64(availW/w), float64(availH/h)))
	steps := []float32{4, 3, 2, 1.5, 1.25, 1, 0.75, 0.5, 0.25}
	for _, z := range steps {
		if fit >= z {
			return z
		}
	}
	return 0.25
}

func (a *App) mapViewport(c *ui.Context) {
	th := c.Theme()
	if a.scene == nil {
		ui.Box(c).Grow(1).Center().Background(th.Background).Children(func() {
			ui.Text(c, "Open or create a project to start drawing.").TextColor(th.TextMuted)
		})
		return
	}
	vp := ui.Box(c).Grow(1).Clip().Background(ui.RGB(18, 20, 30)).Cursor(ui.CursorCrosshair)
	vp.Draw(func(p *ui.Painter, r ui.Rect) { a.drawMap(p, r) })
	vp.HitTest(func(x, y float32, r ui.Rect) bool { return true })
	a.handleMapPointer(vp)
}

// mapDst returns where the scene's pixels land in r.
func (a *App) mapDst(r ui.Rect) ui.Rect {
	ts := float32(a.scene.TileSize)
	w := float32(a.scene.Size.Width) * ts * a.zoom
	h := float32(a.scene.Size.Height) * ts * a.zoom
	x := r.X + (r.W-w)/2 + a.panX
	y := r.Y + (r.H-h)/2 + a.panY
	return ui.Rect{X: x, Y: y, W: w, H: h}
}

func (a *App) drawMap(p *ui.Painter, r ui.Rect) {
	if a.scene == nil {
		return
	}
	a.viewRect = r
	needW := a.scene.Size.Width * a.scene.TileSize
	needH := a.scene.Size.Height * a.scene.TileSize
	if needW <= 0 || needH <= 0 {
		return
	}
	if a.canvas == nil {
		a.canvas = ui.NewCanvas(needW, needH)
		a.canvas.Bitmap().Pixelated()
		a.canvasDirty = true
	}
	if w, h := a.canvas.Size(); w != needW || h != needH {
		a.canvas = ui.NewCanvas(needW, needH)
		a.canvas.Bitmap().Pixelated()
		a.canvasDirty = true
	}
	if a.canvasDirty {
		a.canvas.Draw(p, func(cp *ui.Painter) { a.paintScene(cp) })
		a.canvasDirty = false
	}
	dst := a.mapDst(r)
	p.Clip(r, 0, func() {
		// Drop shadow around the map page.
		p.Shadow(ui.Rect{X: dst.X - 2, Y: dst.Y + 2, W: dst.W + 4, H: dst.H + 4}, 4, 0, 4, 16, 0.35, ui.RGBA(0, 0, 0, 0.55))
		p.Image(a.canvas.Bitmap(), dst, ui.FillBox)
		if a.showGrid && a.zoom >= 1 {
			a.drawGrid(p, dst)
		}
		if a.showCollision {
			a.drawHitboxes(p, dst)
		}
		a.drawSelectionOverlays(p, dst)
	})
}

func (a *App) drawGrid(p *ui.Painter, dst ui.Rect) {
	tw := float32(a.scene.TileSize) * a.zoom
	if tw < 4 {
		return
	}
	col := ui.RGBA(255, 255, 255, 0.07)
	for x := 0; x <= a.scene.Size.Width; x++ {
		sx := dst.X + float32(x)*tw
		if sx < dst.X-1 || sx > dst.X+dst.W+1 {
			continue
		}
		p.Line(sx, dst.Y, sx, dst.Y+dst.H, 1, col)
	}
	for y := 0; y <= a.scene.Size.Height; y++ {
		sy := dst.Y + float32(y)*tw
		p.Line(dst.X, sy, dst.X+dst.W, sy, 1, col)
	}
	p.Stroke(dst, ui.RGBA(255, 255, 255, 0.18), 0, 1)
}

// paintScene draws tiles, collision cells, triggers and entities into the
// cached canvas, in scene pixels.
func (a *App) paintScene(p *ui.Painter) {
	s := a.scene
	ts := float32(s.TileSize)
	bg := ui.RGB(20, 22, 37)
	if s.Background != "" {
		if c, ok := parseColor(s.Background); ok {
			bg = c
		}
	}
	p.Fill(ui.Rect{W: float32(s.Size.Width) * ts, H: float32(s.Size.Height) * ts}, bg, 0)

	for li := range s.Layers {
		l := &s.Layers[li]
		if !l.Visible {
			continue
		}
		if l.Type == "collision" {
			if a.showCollisionLayer {
				a.paintCollisionCells(p, l, ts)
			}
			continue
		}
		if l.Tileset == "" {
			continue
		}
		tileset := a.tilesets[l.Tileset]
		if tileset == nil {
			continue
		}
		img, err := a.images.get(tileset.Image)
		if err != nil || img == nil {
			continue
		}
		cols := tileset.Columns
		if cols <= 0 {
			cols = 1
		}
		opacity := float32(l.Opacity)
		if opacity <= 0 {
			opacity = 1
		}
		for y := 0; y < s.Size.Height; y++ {
			for x := 0; x < s.Size.Width; x++ {
				id := l.Data[y*s.Size.Width+x]
				if id <= 0 {
					continue
				}
				idx := id - 1
				sx := float32((idx%cols)*tileset.TileWidth + tileset.Margin)
				sy := float32((idx/cols)*tileset.TileHeight + tileset.Margin)
				src := ui.Rect{X: sx, Y: sy, W: float32(tileset.TileWidth), H: float32(tileset.TileHeight)}
				dst := ui.Rect{X: float32(x) * ts, Y: float32(y) * ts, W: ts, H: ts}
				opt := ui.ImageOptions{}
				if opacity < 1 {
					opt.Tint = ui.RGBA(255, 255, 255, opacity)
				}
				p.ImageRegion(img, src, dst, opt)
			}
		}
	}

	// Trigger zones.
	for _, t := range s.Triggers {
		r := ui.Rect{X: float32(t.X), Y: float32(t.Y), W: float32(t.W), H: float32(t.H)}
		p.Fill(r, ui.RGBA(86, 208, 182, 0.16), 2)
		p.Stroke(r, ui.RGBA(86, 208, 182, 0.75), 2, 1)
	}

	// Entities.
	for i := range s.Entities {
		e := a.resolved(&s.Entities[i])
		if e == nil {
			continue
		}
		a.paintEntity(p, e, ts)
	}
	a.canvasDirty = false
}

func (a *App) paintCollisionCells(p *ui.Painter, l *project.Layer, ts float32) {
	for y := 0; y < a.scene.Size.Height; y++ {
		for x := 0; x < a.scene.Size.Width; x++ {
			v := l.Data[y*a.scene.Size.Width+x]
			if v == project.CollisionEmpty {
				continue
			}
			var col ui.Color
			switch v {
			case project.CollisionSolid:
				col = ui.RGBA(232, 92, 118, 0.42)
			case project.CollisionOneWay:
				col = ui.RGBA(238, 202, 92, 0.40)
			case project.CollisionHazard:
				col = ui.RGBA(247, 122, 48, 0.48)
			default:
				col = ui.RGBA(160, 120, 255, 0.40)
			}
			p.Fill(ui.Rect{X: float32(x) * ts, Y: float32(y) * ts, W: ts, H: ts}, col, 0)
		}
	}
}

func (a *App) paintEntity(p *ui.Painter, e *project.Entity, ts float32) {
	if e.Sprite != nil && e.Sprite.Image != "" {
		img, err := a.images.get(e.Sprite.Image)
		if err == nil && img != nil {
			fw := e.Sprite.FrameWidth
			fh := e.Sprite.FrameHeight
			if fw <= 0 {
				fw = 16
			}
			if fh <= 0 {
				fh = 16
			}
			frame := 1
			if anim, ok := e.Sprite.Animations[e.Sprite.Default]; ok && len(anim.Frames) > 0 {
				frame = anim.Frames[0]
			}
			cols := 1
			if img != nil {
				// Spritesheets are square frames; infer columns from width.
				cols = int(math.Max(1, float64(imageWidth(img)/fw)))
			}
			if frame < 1 {
				frame = 1
			}
			ix, iy := (frame-1)%cols, (frame-1)/cols
			src := ui.Rect{X: float32(ix * fw), Y: float32(iy * fh), W: float32(fw), H: float32(fh)}
			dst := ui.Rect{X: float32(e.X + e.Sprite.OffsetX), Y: float32(e.Y + e.Sprite.OffsetY), W: float32(fw), H: float32(fh)}
			p.ImageRegion(img, src, dst, ui.ImageOptions{})
			return
		}
	}
	col := entityColor(e)
	w := float32(e.W)
	h := float32(e.H)
	if w <= 0 {
		w = ts
	}
	if h <= 0 {
		h = ts
	}
	r := ui.Rect{X: float32(e.X), Y: float32(e.Y), W: w, H: h}
	p.Fill(r, col, 2)
	p.Stroke(r, ui.RGBA(255, 255, 255, 0.55), 2, 1)
	if w >= 24 {
		p.Text(r.X+2, r.Y+1, e.ID, 8, ui.RGBA(255, 255, 255, 0.85))
	}
}

func imageWidth(b *ui.Bitmap) int {
	w, _ := b.Size()
	return w
}

func entityColor(e *project.Entity) ui.Color {
	for _, tag := range e.Tags {
		switch tag {
		case "player":
			return ui.RGBA(74, 158, 235, 0.75)
		case "enemy":
			return ui.RGBA(226, 96, 96, 0.75)
		case "npc":
			return ui.RGBA(238, 190, 92, 0.75)
		case "item":
			return ui.RGBA(86, 208, 182, 0.75)
		}
	}
	return ui.RGBA(170, 150, 230, 0.75)
}

// drawHitboxes outlines each entity's collision box in scene space.
func (a *App) drawHitboxes(p *ui.Painter, dst ui.Rect) {
	for i := range a.scene.Entities {
		e := a.resolved(&a.scene.Entities[i])
		if e == nil {
			continue
		}
		w, h := e.W, e.H
		if w <= 0 && e.Sprite != nil {
			w = float64(e.Sprite.FrameWidth)
		}
		if h <= 0 && e.Sprite != nil {
			h = float64(e.Sprite.FrameHeight)
		}
		if w <= 0 || h <= 0 {
			continue
		}
		r := ui.Rect{X: dst.X + float32(e.X)*a.zoom, Y: dst.Y + float32(e.Y)*a.zoom,
			W: float32(w) * a.zoom, H: float32(h) * a.zoom}
		p.Fill(r, ui.RGBA(86, 208, 182, 0.08), 0)
		p.Stroke(r, ui.RGBA(86, 208, 182, 0.85), 0, 1)
	}
}

func (a *App) drawSelectionOverlays(p *ui.Painter, dst ui.Rect) {
	if a.scene == nil {
		return
	}
	ts := float32(a.scene.TileSize) * a.zoom
	if e := a.selectedEntityPtr(); e != nil && e.Sprite != nil {
		r := ui.Rect{X: dst.X + float32(e.X)*a.zoom, Y: dst.Y + float32(e.Y)*a.zoom,
			W: float32(maxFloat(e.W, float64(e.Sprite.FrameWidth))) * a.zoom,
			H: float32(maxFloat(e.H, float64(e.Sprite.FrameHeight))) * a.zoom}
		p.Stroke(r, ui.RGB(86, 208, 182), 0, 2)
	} else if e := a.selectedEntityPtr(); e != nil {
		r := ui.Rect{X: dst.X + float32(e.X)*a.zoom, Y: dst.Y + float32(e.Y)*a.zoom, W: float32(e.W) * a.zoom, H: float32(e.H) * a.zoom}
		p.Stroke(r, ui.RGB(86, 208, 182), 0, 2)
	}
	if t := a.selectedTriggerPtr(); t != nil {
		r := ui.Rect{X: dst.X + float32(t.X)*a.zoom, Y: dst.Y + float32(t.Y)*a.zoom, W: float32(t.W) * a.zoom, H: float32(t.H) * a.zoom}
		p.Stroke(r, ui.RGB(238, 202, 92), 0, 2)
	}
	for id := range a.selSet {
		if id == a.selectedEntity {
			continue
		}
		for i := range a.scene.Entities {
			ent := &a.scene.Entities[i]
			if ent.ID != id {
				continue
			}
			res := a.resolved(ent)
			w, h := float64(16), float64(16)
			if res != nil {
				w, h = res.W, res.H
				if w <= 0 && res.Sprite != nil {
					w = float64(res.Sprite.FrameWidth)
				}
				if h <= 0 && res.Sprite != nil {
					h = float64(res.Sprite.FrameHeight)
				}
			}
			r := ui.Rect{X: dst.X + float32(ent.X)*a.zoom, Y: dst.Y + float32(ent.Y)*a.zoom,
				W: float32(w) * a.zoom, H: float32(h) * a.zoom}
			p.Stroke(r, ui.RGB(86, 208, 182), 0, 2)
			break
		}
	}
	if a.boxActive && a.boxMoved && a.selectedEntityPtr() == nil && a.selectedTriggerPtr() == nil {
		x0, x1 := minFloat(a.boxX0, a.boxX1), maxFloat(a.boxX0, a.boxX1)
		y0, y1 := minFloat(a.boxY0, a.boxY1), maxFloat(a.boxY0, a.boxY1)
		r := ui.Rect{X: dst.X + float32(x0)*a.zoom, Y: dst.Y + float32(y0)*a.zoom,
			W: float32(x1-x0) * a.zoom, H: float32(y1-y0) * a.zoom}
		p.Fill(r, ui.RGBA(86, 208, 182, 0.12), 0)
		p.Stroke(r, ui.RGBA(86, 208, 182, 0.9), 0, 1)
	}
	if a.rectStart.x >= 0 && a.painting && (a.tool == ToolRect || a.tool == ToolTrigger) {
		x0, y0 := minInt(a.rectStart.x, a.lastPaint.x), minInt(a.rectStart.y, a.lastPaint.y)
		x1, y1 := maxInt(a.rectStart.x, a.lastPaint.x), maxInt(a.rectStart.y, a.lastPaint.y)
		col := ui.RGBA(86, 208, 182, 0.9)
		if a.tool == ToolRect {
			col = ui.RGBA(74, 158, 235, 0.9)
		}
		p.Fill(ui.Rect{X: dst.X + float32(x0)*ts, Y: dst.Y + float32(y0)*ts,
			W: float32(x1-x0+1) * ts, H: float32(y1-y0+1) * ts}, ui.RGBA(86, 208, 182, 0.12), 0)
		p.Stroke(ui.Rect{X: dst.X + float32(x0)*ts, Y: dst.Y + float32(y0)*ts,
			W: float32(x1-x0+1) * ts, H: float32(y1-y0+1) * ts}, col, 0, 2)
	}
}

func (a *App) handleMapPointer(vp ui.Element) {
	x, y, over := vp.PointerPosition()
	btn, pressed := vp.PressedButton()
	a.handleViewportPointer(vp, x, y, over, btn, pressed)
}

// handleViewportPointer turns pointer input into paint edits. It reads the
// element's current bounds for wheel-less panning and drag gestures.
func (a *App) handleViewportPointer(vp ui.Element, x, y float32, over bool, btn int, pressed bool) {
	if a.scene == nil {
		a.painting = false
		return
	}
	r := vp.Bounds()
	if r.W <= 0 || r.H <= 0 {
		return
	}
	// The bounds are in window coordinates, while PointerPosition is local.
	r = ui.Rect{W: r.W, H: r.H}
	dst := a.mapDst(r)
	if !pressed {
		if a.painting {
			a.finishStroke()
		}
		a.painting = false
		a.panActive = false
		return
	}
	worldX := (x - dst.X) / a.zoom
	worldY := (y - dst.Y) / a.zoom
	tx := int(math.Floor(float64(worldX / float32(a.scene.TileSize))))
	ty := int(math.Floor(float64(worldY / float32(a.scene.TileSize))))
	a.lastPaint = cell{tx, ty}
	a.lastWorldX, a.lastWorldY = float64(worldX), float64(worldY)

	if pressed && btn == 2 {
		// Middle-drag pans. Dragged only reports the primary button, so
		// use the pointer's own movement.
		if !a.panActive {
			a.panActive = true
			a.lastPointerX, a.lastPointerY = x, y
			return
		}
		a.panX += x - a.lastPointerX
		a.panY += y - a.lastPointerY
		a.lastPointerX, a.lastPointerY = x, y
		return
	}
	if btn != 0 {
		return
	}
	if !over {
		return
	}
	if !a.painting {
		a.painting = true
		a.beginStroke(tx, ty)
		return
	}
	a.continueStroke(tx, ty)
}

func (a *App) beginStroke(tx, ty int) {
	a.rectStart = cell{tx, ty}
	a.triggerStart = cell{tx, ty}
	a.lastStrokeX, a.lastStrokeY = tx, ty
	switch a.tool {
	case ToolSelect:
		// Track a possible box-select marquee (used when the press misses
		// every entity; a plain click on empty space clears the set).
		if a.snap {
			ts0 := float64(a.scene.TileSize)
			a.boxX0, a.boxY0 = float64(tx)*ts0, float64(ty)*ts0
		} else {
			a.boxX0, a.boxY0 = a.lastWorldX, a.lastWorldY
		}
		a.boxX1, a.boxY1 = a.boxX0, a.boxY0
		a.boxActive = true
		a.boxMoved = false
		if a.placeTemplate != "" {
			id := a.placeTemplate
			a.placeTemplate = ""
			a.placeEntityFromTemplate(id, tx, ty)
			a.painting = false
			return
		}
		a.selectAt(tx, ty)
		if e := a.selectedEntityPtr(); e != nil {
			if !a.selSet[e.ID] {
				a.selSet = map[string]bool{e.ID: true}
			}
			a.dragOrig = map[string][2]float64{}
			for i := range a.scene.Entities {
				ent := &a.scene.Entities[i]
				if a.selSet[ent.ID] {
					a.dragOrig[ent.ID] = [2]float64{ent.X, ent.Y}
				}
			}
		} else if a.selectedTriggerPtr() != nil {
			a.selSet = nil
			a.dragOrig = nil
		}
		if a.scene != nil {
			a.dragEntitiesBefore, a.dragTriggersBefore = snapshotScene(a.scene)
			a.dragMoved = false
			ts := float64(a.scene.TileSize)
			if e := a.selectedEntityPtr(); e != nil {
				if a.snap {
					a.dragOffX = float64(tx)*ts - e.X
					a.dragOffY = float64(ty)*ts - e.Y
				} else {
					a.dragOffX = a.lastWorldX - e.X
					a.dragOffY = a.lastWorldY - e.Y
				}
			} else if tr := a.selectedTriggerPtr(); tr != nil {
				if a.snap {
					a.dragOffX = float64(tx)*ts - tr.X
					a.dragOffY = float64(ty)*ts - tr.Y
				} else {
					a.dragOffX = a.lastWorldX - tr.X
					a.dragOffY = a.lastWorldY - tr.Y
				}
			}
		}
	case ToolBrush, ToolEraser, ToolStamp:
		a.strokeChanges = map[int]cellChange{}
		a.paintCells(tx, ty, tx, ty)
	case ToolBucket:
		a.strokeChanges = map[int]cellChange{}
		a.bucketAt(tx, ty)
		a.finishStroke()
		a.painting = false
	case ToolRect:
		// Preview until release.
	case ToolPick:
		a.pickAt(tx, ty)
		a.painting = false
	case ToolTrigger:
		// Preview until release.
	}
}

func (a *App) continueStroke(tx, ty int) {
	switch a.tool {
	case ToolBrush, ToolEraser, ToolStamp:
		a.paintCells(a.lastStrokeX, a.lastStrokeY, tx, ty)
	case ToolSelect:
		if a.selectedEntityPtr() == nil && a.selectedTriggerPtr() == nil {
			// Box-select marquee over empty space.
			if a.snap {
				ts0 := float64(a.scene.TileSize)
				a.boxX1, a.boxY1 = float64(tx)*ts0, float64(ty)*ts0
			} else {
				a.boxX1, a.boxY1 = a.lastWorldX, a.lastWorldY
			}
			if a.boxX1 != a.boxX0 || a.boxY1 != a.boxY0 {
				a.boxMoved = true
				a.canvasDirty = true
			}
			break
		}
		if a.scene != nil && (a.snap && (tx != a.lastStrokeX || ty != a.lastStrokeY) || !a.snap) {
			ts := float64(a.scene.TileSize)
			if e := a.selectedEntityPtr(); e != nil {
				var nx, ny float64
				if a.snap {
					nx, ny = float64(tx)*ts-a.dragOffX, float64(ty)*ts-a.dragOffY
				} else {
					nx, ny = a.lastWorldX-a.dragOffX, a.lastWorldY-a.dragOffY
				}
				if orig, ok := a.dragOrig[e.ID]; ok && len(a.selSet) > 1 {
					dx, dy := nx-orig[0], ny-orig[1]
					for i := range a.scene.Entities {
						ent := &a.scene.Entities[i]
						if o, ok := a.dragOrig[ent.ID]; ok {
							ent.X, ent.Y = o[0]+dx, o[1]+dy
						}
					}
				} else {
					e.X, e.Y = nx, ny
				}
				a.dirty = true
				a.canvasDirty = true
				a.dragMoved = true
				a.status = fmt.Sprintf("Moved %s to %.0f, %.0f", e.ID, e.X, e.Y)
			} else if tr := a.selectedTriggerPtr(); tr != nil {
				if a.snap {
					tr.X = float64(tx)*ts - a.dragOffX
					tr.Y = float64(ty)*ts - a.dragOffY
				} else {
					tr.X = a.lastWorldX - a.dragOffX
					tr.Y = a.lastWorldY - a.dragOffY
				}
				a.dirty = true
				a.canvasDirty = true
				a.dragMoved = true
			}
		}
	case ToolRect, ToolTrigger:
		// Preview.
	}
	a.lastStrokeX, a.lastStrokeY = tx, ty
}

func (a *App) finishStroke() {
	if a.scene == nil {
		return
	}
	switch a.tool {
	case ToolBrush, ToolEraser, ToolStamp:
		a.commitStroke()
	case ToolRect:
		a.strokeChanges = map[int]cellChange{}
		a.paintCells(a.rectStart.x, a.rectStart.y, a.lastPaint.x, a.lastPaint.y)
		a.commitStroke()
	case ToolTrigger:
		a.createTrigger(a.rectStart, a.lastPaint)
	case ToolSelect:
		if a.boxActive && a.selectedEntityPtr() == nil && a.selectedTriggerPtr() == nil {
			if a.boxMoved {
				a.selectInBox()
			} else {
				a.selSet = nil
			}
		}
		a.boxActive = false
		a.boxMoved = false
		a.dragOrig = nil
		if a.dragMoved && a.scene != nil {
			a.pushSceneSnapshot("Move", a.scene, a.dragEntitiesBefore, a.dragTriggersBefore)
			a.dragMoved = false
		}
	case ToolBucket:
		a.commitStroke()
	}
	a.rectStart = cell{-1000, -1000}
}

type cellChange struct{ before, after int }

// strokeChanges collects one undoable edit, keyed by cell.
// lastStrokeX/Y track the previous brush sample.
// strokeChanges is declared in the App struct below through this field set.

func (a *App) paintCells(x0, y0, x1, y1 int) {
	l := a.currentLayer()
	if l == nil || l.Locked {
		a.status = "Layer is locked"
		return
	}
	if a.tool == ToolTrigger {
		return
	}
	if l.Type == "collision" {
		v := a.collisionValue
		if a.tool == ToolEraser {
			v = project.CollisionEmpty
		}
		if a.tool == ToolPick {
			return
		}
		var changes []tilemap.Change
		if a.tool == ToolRect || a.tool == ToolStamp {
			changes = tilemap.Rect(l.Data, a.scene.Size.Width, a.scene.Size.Height, x0, y0, x1, y1, v)
		} else {
			changes = tilemap.Line(l.Data, a.scene.Size.Width, a.scene.Size.Height, x0, y0, x1, y1, v)
		}
		a.recordChanges(changes)
		a.canvasDirty = true
		a.markDirty("")
		return
	}
	if l.Type != "tile" {
		return
	}
	tileset := a.currentTileset()
	if tileset == nil {
		return
	}
	if a.tool == ToolPick {
		return
	}
	if a.tool == ToolStamp {
		a.stampAt(x0, y0)
		a.markDirty("")
		return
	}
	terrain := a.currentTerrain()
	if a.autotile && terrain != nil && a.tool != ToolEraser {
		a.autotileArea(tx0(x0, x1), ty0(y0, y1), tx1(x0, x1), ty1(y0, y1), terrain)
	} else {
		v := a.tileID
		if a.tool == ToolEraser {
			v = 0
		}
		if v > tileset.TileCount {
			v = tileset.TileCount
		}
		var changes []tilemap.Change
		if a.tool == ToolRect {
			changes = tilemap.Rect(l.Data, a.scene.Size.Width, a.scene.Size.Height, x0, y0, x1, y1, v)
		} else {
			changes = tilemap.Line(l.Data, a.scene.Size.Width, a.scene.Size.Height, x0, y0, x1, y1, v)
		}
		a.recordChanges(changes)
	}
	a.canvasDirty = true
	a.markDirty("")
}

func tx0(a, b int) int { return minInt(a, b) }
func ty0(a, b int) int { return minInt(a, b) }
func tx1(a, b int) int { return maxInt(a, b) }
func ty1(a, b int) int { return maxInt(a, b) }

func (a *App) stampAt(x, y int) {
	l := a.currentLayer()
	if l == nil || a.scene == nil {
		return
	}
	tileset := a.currentTileset()
	if tileset == nil {
		return
	}
	n := a.stampSize
	if n < 1 {
		n = 1
	}
	if n > 3 {
		n = 3
	}
	var changes []tilemap.Change
	for dy := 0; dy < n; dy++ {
		for dx := 0; dx < n; dx++ {
			id := a.tileID + dx + dy*n
			if id > tileset.TileCount {
				id = tileset.TileCount
			}
			changes = append(changes, tilemap.Paint(l.Data, a.scene.Size.Width, a.scene.Size.Height, x+dx, y+dy, id)...)
		}
	}
	a.recordChanges(changes)
}

func (a *App) bucketAt(x, y int) {
	l := a.currentLayer()
	if l == nil || l.Locked {
		a.status = "Layer is locked"
		return
	}
	if l.Type == "collision" {
		a.recordChanges(tilemap.FloodFill(l.Data, a.scene.Size.Width, a.scene.Size.Height, x, y, a.collisionValue, -1))
		a.canvasDirty = true
		a.markDirty("")
		return
	}
	tileset := a.currentTileset()
	if tileset == nil {
		return
	}
	v := a.tileID
	if a.tool == ToolEraser {
		v = 0
	}
	changes := tilemap.FloodFill(l.Data, a.scene.Size.Width, a.scene.Size.Height, x, y, v, -1)
	a.recordChanges(changes)
	if a.autotile {
		if terrain := a.currentTerrain(); terrain != nil {
			members := terrainSet(terrain)
			seen := map[int]bool{}
			for _, ch := range changes {
				cx, cy := tilemap.XY(ch.Index, a.scene.Size.Width)
				for yy := cy - 1; yy <= cy+1; yy++ {
					for xx := cx - 1; xx <= cx+1; xx++ {
						if !tilemap.InBounds(xx, yy, a.scene.Size.Width, a.scene.Size.Height) {
							continue
						}
						i := tilemap.Index(xx, yy, a.scene.Size.Width)
						if seen[i] || !members[l.Data[i]] {
							continue
						}
						seen[i] = true
						mask := tilemap.TerrainMask(l.Data, a.scene.Size.Width, a.scene.Size.Height, xx, yy, members, terrain.Mode)
						next := tilemap.TerrainTile(terrain, mask)
						a.recordChanges(tilemap.Paint(l.Data, a.scene.Size.Width, a.scene.Size.Height, xx, yy, next))
					}
				}
			}
		}
	}
	a.canvasDirty = true
	a.markDirty("")
}

func (a *App) autotileArea(x0, y0, x1, y1 int, terrain *project.Terrain) {
	l := a.currentLayer()
	if l == nil || a.scene == nil {
		return
	}
	members := terrainSet(terrain)
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if !tilemap.InBounds(x, y, a.scene.Size.Width, a.scene.Size.Height) {
				continue
			}
			i := tilemap.Index(x, y, a.scene.Size.Width)
			// The brush paints membership cells; autotile then reshapes
			// each painted cell and its neighbours.
			next := tilemap.TerrainTile(terrain, 0)
			if la := a.currentLayer(); la != nil && members[l.Data[i]] {
				next = tilemap.TerrainTile(terrain, tilemap.TerrainMask(l.Data, a.scene.Size.Width, a.scene.Size.Height, x, y, members, terrain.Mode))
			}
			if l.Data[i] == 0 || !members[l.Data[i]] {
				next = tilemap.TerrainTile(terrain, 0)
			}
			a.recordChanges(tilemap.Paint(l.Data, a.scene.Size.Width, a.scene.Size.Height, x, y, next))
		}
	}
	// Reshape the ring around the stroke.
	for y := y0 - 1; y <= y1+1; y++ {
		for x := x0 - 1; x <= x1+1; x++ {
			if !tilemap.InBounds(x, y, a.scene.Size.Width, a.scene.Size.Height) {
				continue
			}
			i := tilemap.Index(x, y, a.scene.Size.Width)
			if !members[l.Data[i]] {
				continue
			}
			next := tilemap.TerrainTile(terrain, tilemap.TerrainMask(l.Data, a.scene.Size.Width, a.scene.Size.Height, x, y, members, terrain.Mode))
			a.recordChanges(tilemap.Paint(l.Data, a.scene.Size.Width, a.scene.Size.Height, x, y, next))
		}
	}
}

func terrainSet(t *project.Terrain) map[int]bool {
	m := map[int]bool{}
	for _, id := range t.Tiles {
		m[id] = true
	}
	return m
}

func (a *App) recordChanges(changes []tilemap.Change) {
	if len(changes) == 0 {
		return
	}
	if a.strokeChanges == nil {
		a.strokeChanges = map[int]cellChange{}
	}
	for _, ch := range changes {
		if existing, ok := a.strokeChanges[ch.Index]; ok {
			existing.after = ch.After
			a.strokeChanges[ch.Index] = existing
		} else {
			a.strokeChanges[ch.Index] = cellChange{before: ch.Before, after: ch.After}
		}
	}
}

func (a *App) commitStroke() {
	if a.scene == nil || len(a.strokeChanges) == 0 {
		a.strokeChanges = nil
		return
	}
	l := a.currentLayer()
	if l == nil {
		a.strokeChanges = nil
		return
	}
	changes := make([]tilemap.Change, 0, len(a.strokeChanges))
	for idx, ch := range a.strokeChanges {
		if ch.before != ch.after {
			changes = append(changes, tilemap.Change{Index: idx, Before: ch.before, After: ch.after})
		}
	}
	sort.Slice(changes, func(i, j int) bool { return changes[i].Index < changes[j].Index })
	a.strokeChanges = nil
	if len(changes) == 0 {
		return
	}
	data := l.Data
	a.undo.Push(&undo.Func{
		Name:   "Paint tiles",
		DoFn:   func() { tilemap.ApplyChanges(data, changes, false) },
		UndoFn: func() { tilemap.ApplyChanges(data, changes, true) },
	})
	a.canvasDirty = true
	a.markDirty(fmt.Sprintf("Painted %d tile(s)", len(changes)))
}

func (a *App) pickAt(x, y int) {
	l := a.currentLayer()
	if l == nil || a.scene == nil || !tilemap.InBounds(x, y, a.scene.Size.Width, a.scene.Size.Height) {
		return
	}
	v := l.Data[y*a.scene.Size.Width+x]
	if l.Type == "collision" {
		a.collisionValue = v
		a.status = "Picked collision " + strconv.Itoa(v)
		return
	}
	a.tileID = v
	a.tool = ToolBrush
	a.status = fmt.Sprintf("Picked tile %d", v)
}

func (a *App) selectAt(tx, ty int) {
	if a.scene == nil {
		return
	}
	wx := (float64(tx) + 0.5) * float64(a.scene.TileSize)
	wy := (float64(ty) + 0.5) * float64(a.scene.TileSize)
	a.selectedTrigger = ""
	a.selectedEntity = ""
	// Entities first, topmost.
	for i := len(a.scene.Entities) - 1; i >= 0; i-- {
		e := a.resolved(&a.scene.Entities[i])
		if e == nil {
			continue
		}
		w, h := e.W, e.H
		if e.Sprite != nil {
			if w <= 0 {
				w = float64(e.Sprite.FrameWidth)
			}
			if h <= 0 {
				h = float64(e.Sprite.FrameHeight)
			}
		}
		if e.X <= wx && wx <= e.X+w && e.Y <= wy && wy <= e.Y+h {
			a.selectedEntity = e.ID
			a.status = "Selected " + e.Name
			return
		}
	}
	for i := range a.scene.Triggers {
		t := &a.scene.Triggers[i]
		if t.X <= wx && wx <= t.X+t.W && t.Y <= wy && wy <= t.Y+t.H {
			a.selectedTrigger = t.ID
			a.status = "Selected trigger " + t.Name
			return
		}
	}
	a.selectedTile = 0
	if a.scene != nil && a.scene.Size.Width > 0 {
		v := a.currentLayer()
		if v != nil {
			a.selectedTile = v.Data[ty*a.scene.Size.Width+tx]
		}
	}
}

func (a *App) createTrigger(a0, a1 cell) {
	if a.scene == nil {
		return
	}
	x0, y0 := minInt(a0.x, a1.x), minInt(a0.y, a1.y)
	x1, y1 := maxInt(a0.x, a1.x), maxInt(a0.y, a1.y)
	ts := float64(a.scene.TileSize)
	beforeE, beforeT := snapshotScene(a.scene)
	t := project.Trigger{
		ID:   a.uniqueTriggerID(),
		Name: "Trigger",
		X:    float64(x0) * ts,
		Y:    float64(y0) * ts,
		W:    float64(x1-x0+1) * ts,
		H:    float64(y1-y0+1) * ts,
	}
	a.scene.Triggers = append(a.scene.Triggers, t)
	a.pushSceneSnapshot("Create trigger", a.scene, beforeE, beforeT)
	a.selectedTrigger = t.ID
	a.selectedEntity = ""
	a.dirty = true
	a.canvasDirty = true
	a.status = "Created trigger " + t.ID
}

func (a *App) uniqueTriggerID() string {
	ids := map[string]bool{}
	if a.scene != nil {
		for _, t := range a.scene.Triggers {
			ids[t.ID] = true
		}
	}
	for i := 1; ; i++ {
		id := fmt.Sprintf("trigger-%d", i)
		if !ids[id] {
			return id
		}
	}
}

func parseColor(s string) (ui.Color, bool) {
	defer func() { _ = recover() }()
	return ui.Hex(s), true
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Used by events.go to quote values.
func quote(s string) string { return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"` }

// selectInBox selects every entity intersecting the marquee box.
func (a *App) selectInBox() {
	if a.scene == nil {
		return
	}
	x0, x1 := minFloat(a.boxX0, a.boxX1), maxFloat(a.boxX0, a.boxX1)
	y0, y1 := minFloat(a.boxY0, a.boxY1), maxFloat(a.boxY0, a.boxY1)
	a.selSet = map[string]bool{}
	a.selectedEntity = ""
	a.selectedTrigger = ""
	for i := range a.scene.Entities {
		ent := &a.scene.Entities[i]
		res := a.resolved(ent)
		w, h := ent.W, ent.H
		if res != nil {
			if w <= 0 {
				w = res.W
			}
			if h <= 0 {
				h = res.H
			}
		}
		if w <= 0 {
			w = 16
		}
		if h <= 0 {
			h = 16
		}
		if ent.X+w >= x0 && ent.X <= x1 && ent.Y+h >= y0 && ent.Y <= y1 {
			a.selSet[ent.ID] = true
			if a.selectedEntity == "" {
				a.selectedEntity = ent.ID
			}
		}
	}
	a.status = fmt.Sprintf("Selected %d entit(ies)", len(a.selSet))
	a.canvasDirty = true
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// shorten truncates s to n runes with an ellipsis (toolbar labels).
func shorten(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n < 4 {
		return string(r[:n])
	}
	return string(r[:n-1]) + "…"
}
