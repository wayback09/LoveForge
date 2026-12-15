package ui

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/loveforge/loveforge/internal/project"
)

// spriteTargetEntity returns the entity whose Sprite field the Sprite tab
// edits: the selected scene entity (customized on demand) or the Objects
// tab's selected template.
func (a *App) spriteTargetEntity() *project.Entity {
	if e := a.selectedEntityPtr(); e != nil {
		if e.Sprite == nil {
			if res := a.resolved(e); res != nil && res.Sprite != nil {
				e.Sprite = deepEntity(res).Sprite
			}
		}
		return e
	}
	return a.templateByID(a.selTemplate)
}

// frameRectFor returns the source rect (image pixels) for a 1-based frame
// index in grid mode, or the slice rect in packed mode.
func frameRectFor(sp *project.Sprite, imgW, imgH, idx int) ui.Rect {
	if len(sp.Slices) > 0 {
		if idx < 1 || idx > len(sp.Slices) {
			idx = 1
		}
		s := sp.Slices[idx-1]
		return ui.Rect{X: float32(s.X), Y: float32(s.Y), W: float32(s.W), H: float32(s.H)}
	}
	fw, fh := sp.FrameWidth, sp.FrameHeight
	if fw <= 0 {
		fw = 16
	}
	if fh <= 0 {
		fh = 16
	}
	cols := gridColumns(imgW, sp)
	col := (idx - 1) % cols
	row := (idx - 1) / cols
	return ui.Rect{
		X: float32(sp.Margin + col*(fw+sp.Spacing)),
		Y: float32(sp.Margin + row*(fh+sp.Spacing)),
		W: float32(fw), H: float32(fh),
	}
}

func gridColumns(imgW int, sp *project.Sprite) int {
	fw := sp.FrameWidth
	if fw <= 0 {
		fw = 16
	}
	cols := (imgW - sp.Margin + sp.Spacing) / (fw + sp.Spacing)
	if cols < 1 {
		cols = 1
	}
	return cols
}

func gridRows(imgH int, sp *project.Sprite) int {
	fh := sp.FrameHeight
	if fh <= 0 {
		fh = 16
	}
	rows := (imgH - sp.Margin + sp.Spacing) / (fh + sp.Spacing)
	if rows < 1 {
		rows = 1
	}
	return rows
}

// clipFrameAt returns the 1-based frame position of a clip at elapsed t.
func clipFrameAt(clip *project.Animation, elapsed time.Duration) int {
	n := len(clip.Frames)
	if n == 0 {
		return 1
	}
	left := elapsed.Seconds()
	idx := 0
	for i := 0; i < n; i++ {
		d := float64(0)
		if i < len(clip.FrameDurations) && clip.FrameDurations[i] > 0 {
			d = clip.FrameDurations[i]
		} else if clip.FPS > 0 {
			d = 1 / clip.FPS
		}
		if d <= 0 {
			return 1
		}
		if left < d {
			return i + 1
		}
		left -= d
		if i == n-1 {
			if !clip.Loop {
				return n
			}
			i = -1
		}
	}
	return idx + 1
}

func (a *App) launchPreviewTicker() {
	go func() {
		for a.previewPlaying {
			if a.leftTab != 3 {
				a.previewPlaying = false
				a.previewPaused = false
				a.previewElapsed = 0
				break
			}
			time.Sleep(33 * time.Millisecond)
			if a.win != nil {
				a.win.Update(func() {})
			}
		}
	}()
}

func (a *App) startPreview() {
	if a.previewPaused {
		a.previewStart = time.Now().Add(-a.previewElapsed)
		a.previewPaused = false
		a.previewPlaying = true
		a.launchPreviewTicker()
		return
	}
	if a.previewPlaying {
		return
	}
	a.previewPlaying = true
	a.previewPaused = false
	a.previewElapsed = 0
	a.previewStart = time.Now()
	a.launchPreviewTicker()
}

func (a *App) pausePreview() {
	if a.previewPlaying && !a.previewPaused {
		a.previewElapsed = time.Since(a.previewStart)
		a.previewPaused = true
	}
}

func (a *App) spritePanel(c *ui.Context) {
	t := c.Theme()
	section(c, "Sprite editor")
	e := a.spriteTargetEntity()
	if e == nil {
		ui.Text(c, "Select an entity on the map (or an object in the Objects tab) to edit its sprite, slices and animation clips.").FontSize(11).TextColor(t.TextMuted).Wrap()
		return
	}
	if e.Sprite == nil {
		ui.Text(c, e.ID+" has no sprite yet.").FontSize(12).TextColor(t.TextMuted)
		if ui.PrimaryButton(c, "Add sprite").Clicked() {
			e.Sprite = &project.Sprite{
				FrameWidth: 16, FrameHeight: 16,
				Animations: map[string]project.Animation{
					"idle": {Frames: []int{1}, FPS: 8, Loop: true},
				},
				Default: "idle",
			}
			a.selClip = "idle"
			a.dirty = true
			a.canvasDirty = true
		}
		return
	}
	sp := e.Sprite
	a.spritePreview(c, sp)
	textField(c, "Image", &sp.Image, func() { a.dirty = true; a.canvasDirty = true; a.images.clear() })

	// Slicing (grid mode fields; packed slices below).
	section(c, "Grid slicing")
	fw := float64(sp.FrameWidth)
	fh := float64(sp.FrameHeight)
	a.numberRow(c, "Frame", &fw, &fh)
	sp.FrameWidth, sp.FrameHeight = int(fw), int(fh)
	mg := float64(sp.Margin)
	spc := float64(sp.Spacing)
	a.numberRow(c, "Margin / Spacing", &mg, &spc)
	sp.Margin, sp.Spacing = int(mg), int(spc)
	if img, err := a.images.get(sp.Image); err == nil && img != nil {
		iw, ih := img.Size()
		ui.Text(c, fmt.Sprintf("Sheet %dx%d → %dx%d = %d cells", iw, ih, gridColumns(iw, sp), gridRows(ih, sp), gridColumns(iw, sp)*gridRows(ih, sp))).FontSize(11).TextColor(t.TextMuted)
	} else {
		ui.Text(c, "Image not loaded (check the path).").FontSize(11).TextColor(t.Danger)
	}
	px, py := sp.PivotX, sp.PivotY
	labelRow(c, "Pivot X", func() {
		if ui.NumberInput(c, &px, 0, 1, 0.05).Label("Pivot X").Grow(1).Changed() {
			sp.PivotX = px
			a.dirty = true
			a.canvasDirty = true
		}
	})
	labelRow(c, "Pivot Y", func() {
		if ui.NumberInput(c, &py, 0, 1, 0.05).Label("Pivot Y").Grow(1).Changed() {
			sp.PivotY = py
			a.dirty = true
			a.canvasDirty = true
		}
	})
	ui.Toggle(c, &sp.FlipX, "Flip X").Label("Flip horizontally").OnChange(func() { a.dirty = true; a.canvasDirty = true })
	ui.Toggle(c, &sp.FlipY, "Flip Y").Label("Flip vertically").OnChange(func() { a.dirty = true; a.canvasDirty = true })

	// Packed slices.
	section(c, fmt.Sprintf("Packed slices (%d)", len(sp.Slices)))
	if len(sp.Slices) == 0 {
		ui.Text(c, "Grid mode. Click a cell in the preview, then “Add slice” to switch to packed rectangles for uneven frames.").FontSize(11).TextColor(t.TextMuted).Wrap()
	}
	for i := range sp.Slices {
		sl := &sp.Slices[i]
		active := a.selSlice == i
		row := ui.Row(c).Gap(4).AlignItems(ui.Center)
		row.Children(func() {
			b := ui.Button(c, sl.Name).Label("slice").Grow(1).AlignItems(ui.Start)
			if active {
				b = b.Background(t.Accent).TextColor(t.AccentText)
			}
			if b.Clicked() {
				a.selSlice = i
			}
			if ui.Button(c, "Del").Clicked() {
				sp.Slices = append(sp.Slices[:i], sp.Slices[i+1:]...)
				a.selSlice = 0
				a.dirty = true
				a.canvasDirty = true
			}
		})
		if active {
			textField(c, "Slice name", &sl.Name, func() { a.dirty = true })
			x, y := float64(sl.X), float64(sl.Y)
			a.numberRow(c, "XY", &x, &y)
			sl.X, sl.Y = int(x), int(y)
			w, h := float64(sl.W), float64(sl.H)
			a.numberRow(c, "WH", &w, &h)
			sl.W, sl.H = int(w), int(h)
			pvx, pvy := sl.PivotX, sl.PivotY
			labelRow(c, "Pivot X", func() {
				if ui.NumberInput(c, &pvx, 0, 1, 0.05).Label("Slice pivot X").Grow(1).Changed() {
					sl.PivotX = pvx
					a.dirty = true
				}
			})
			labelRow(c, "Pivot Y", func() {
				if ui.NumberInput(c, &pvy, 0, 1, 0.05).Label("Slice pivot Y").Grow(1).Changed() {
					sl.PivotY = pvy
					a.dirty = true
				}
			})
		}
	}
	ui.Row(c).Gap(4).Children(func() {
		if ui.Button(c, "Add slice").Grow(1).Clicked() {
			r := frameRectFor(sp, a.sheetImgW(sp), a.sheetImgH(sp), a.selCell)
			name := fmt.Sprintf("slice-%d", len(sp.Slices)+1)
			sp.Slices = append(sp.Slices, project.SpriteSlice{
				Name: name, X: int(r.X), Y: int(r.Y), W: int(r.W), H: int(r.H),
				PivotX: sp.PivotX, PivotY: sp.PivotY,
			})
			a.selSlice = len(sp.Slices) - 1
			a.dirty = true
			a.canvasDirty = true
			a.status = "Added slice " + name
		}
		if ui.Button(c, "Grid mode").Disabled(len(sp.Slices) == 0).Clicked() {
			sp.Slices = nil
			a.selSlice = 0
			a.dirty = true
			a.canvasDirty = true
		}
	})

	// Animation clips.
	section(c, "Animation clips")
	if sp.Animations == nil {
		sp.Animations = map[string]project.Animation{}
	}
	names := make([]string, 0, len(sp.Animations))
	for n := range sp.Animations {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		b := ui.Button(c, n).Label("clip").FillWidth().AlignItems(ui.Start)
		if a.selClip == n {
			b = b.Background(t.Accent).TextColor(t.AccentText)
		}
		if b.Clicked() {
			a.selClip = n
			a.stopPreview()
		}
	}
	if ui.Button(c, "+ Clip").FillWidth().Clicked() {
		name := "clip"
		for k := 2; func() bool { _, ok := sp.Animations[name]; return ok }(); k++ {
			name = fmt.Sprintf("clip-%d", k)
		}
		sp.Animations[name] = project.Animation{Frames: []int{1}, FPS: 8, Loop: true}
		a.selClip = name
		a.dirty = true
	}
	if clip, ok := sp.Animations[a.selClip]; ok {
		a.clipEditor(c, sp, a.selClip, &clip)
	}
}

func (a *App) clipEditor(c *ui.Context, sp *project.Sprite, name string, clip *project.Animation) {
	key := name
	// Rename via a text field bound through a scratch copy.
	newName := name
	textField(c, "Clip name", &newName, func() {
		if newName == "" || newName == name {
			return
		}
		if _, dup := sp.Animations[newName]; dup {
			return
		}
		sp.Animations[newName] = *clip
		delete(sp.Animations, key)
		if sp.Default == key {
			sp.Default = newName
		}
		a.selClip = newName
		key = newName
		a.dirty = true
	})
	framesText := joinInts(clip.Frames)
	ui.TextInput(c, &framesText).Label("Frames (comma separated)").FillWidth().OnChange(func() {
		if fr, err := parseInts(framesText); err == nil && len(fr) > 0 {
			clip.Frames = fr
			sp.Animations[key] = *clip
			a.dirty = true
			a.canvasDirty = true
		}
	})
	fps := clip.FPS
	labelRow(c, "FPS", func() {
		if ui.NumberInput(c, &fps, 0, 60, 1).Label("Clip FPS").Grow(1).Changed() {
			clip.FPS = fps
			sp.Animations[key] = *clip
			a.dirty = true
		}
	})
	ui.Toggle(c, &clip.Loop, "Loop").OnChange(func() {
		sp.Animations[key] = *clip
		a.dirty = true
	})
	dursText := joinFloats(clip.FrameDurations)
	ui.TextInput(c, &dursText).Label("Frame durations sec (optional)").FillWidth().OnChange(func() {
		if strings.TrimSpace(dursText) == "" {
			clip.FrameDurations = nil
		} else if ds, err := parseFloats(dursText); err == nil {
			clip.FrameDurations = ds
		} else {
			return
		}
		sp.Animations[key] = *clip
		a.dirty = true
	})
	// Frame events.
	ui.Text(c, "Frame events (fire as signals)").FontSize(11).Bold()
	for i := range clip.Events {
		ev := &clip.Events[i]
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			fr := float64(ev.Frame)
			if ui.NumberInput(c, &fr, 1, 9999, 1).Label("At frame").Width(64).Changed() {
				ev.Frame = int(fr)
				sp.Animations[key] = *clip
				a.dirty = true
			}
			evName := ev.Name
			ui.TextInput(c, &evName).Label("Signal name").Grow(1).OnChange(func() {
				ev.Name = evName
				sp.Animations[key] = *clip
				a.dirty = true
			})
			if ui.Button(c, "Del").Clicked() {
				clip.Events = append(clip.Events[:i], clip.Events[i+1:]...)
				sp.Animations[key] = *clip
				a.dirty = true
			}
		})
	}
	if ui.Button(c, "+ Frame event").Clicked() {
		clip.Events = append(clip.Events, project.AnimEvent{Frame: 1, Name: "step"})
		sp.Animations[key] = *clip
		a.dirty = true
	}
	ui.Row(c).Gap(6).Children(func() {
		if a.previewPlaying {
			if a.previewPaused {
				if ui.Button(c, "▶").Label("Resume preview").Clicked() {
					a.startPreview()
				}
			} else if ui.Button(c, "❚❚").Label("Pause preview").Clicked() {
				a.pausePreview()
			}
			if ui.Button(c, "■").Label("Stop preview").Clicked() {
				a.stopPreview()
			}
		} else if ui.Button(c, "▶").Label("Play preview").Clicked() {
			a.startPreview()
		}
		if ui.Button(c, "Delete clip").Clicked() {
			delete(sp.Animations, key)
			a.stopPreview()
			a.selClip = ""
			if sp.Default == key {
				sp.Default = ""
			}
			a.dirty = true
		}
	})
	def := sp.Default
	if ui.Select(c, &def, append([]string{"<none>"}, clipNames(sp)...)).Label("Default clip").Changed() {
		if def == "<none>" {
			sp.Default = ""
		} else {
			sp.Default = def
		}
		a.dirty = true
	}
}

func clipNames(sp *project.Sprite) []string {
	names := make([]string, 0, len(sp.Animations))
	for n := range sp.Animations {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func (a *App) stopPreview() {
	a.previewPlaying = false
	a.previewPaused = false
	a.previewElapsed = 0
}

func (a *App) sheetImgW(sp *project.Sprite) int {
	if img, err := a.images.get(sp.Image); err == nil && img != nil {
		w, _ := img.Size()
		return w
	}
	return 0
}

func (a *App) sheetImgH(sp *project.Sprite) int {
	if img, err := a.images.get(sp.Image); err == nil && img != nil {
		_, h := img.Size()
		return h
	}
	return 0
}

// spritePreview draws the sheet (or animated clip playback) with slicing
// guides, the selected frame/slice highlight, and a pivot crosshair.
func (a *App) spritePreview(c *ui.Context, sp *project.Sprite) {
	t := c.Theme()
	img, imgErr := a.images.get(sp.Image)
	box := ui.Box(c).FillWidth().Height(150).Background(ui.RGB(15, 17, 27)).Border(1, t.Border).Radius(6)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, ui.RGB(15, 17, 27), 6)
		if img == nil {
			return
		}
		iw, ih := img.Size()
		if iw <= 0 || ih <= 0 {
			return
		}
		if a.previewPlaying {
			if clip, ok := sp.Animations[a.selClip]; ok && len(clip.Frames) > 0 {
				elapsed := time.Since(a.previewStart)
				if a.previewPaused {
					elapsed = a.previewElapsed
				}
				pos := clipFrameAt(&clip, elapsed)
				fr := frameRectFor(sp, iw, ih, clip.Frames[pos-1])
				scale := minFloat32(140/fr.H, 250/fr.W)
				if scale <= 0 {
					scale = 1
				}
				dw, dh := fr.W*scale, fr.H*scale
				dst := ui.Rect{X: r.X + (r.W-dw)/2, Y: r.Y + (r.H-dh)/2, W: dw, H: dh}
				p.ImageRegion(img, fr, dst, ui.ImageOptions{FlipX: sp.FlipX, FlipY: sp.FlipY})
				pvx, pvy := sp.PivotX, sp.PivotY
				if len(sp.Slices) > 0 {
					s := sp.Slices[clampInt(clip.Frames[pos-1]-1, 0, len(sp.Slices)-1)]
					pvx, pvy = s.PivotX, s.PivotY
				}
				cx, cy := dst.X+float32(pvx)*dw, dst.Y+float32(pvy)*dh
				col := ui.RGB(238, 202, 92)
				p.Line(cx-8, cy, cx+8, cy, 1, col)
				p.Line(cx, cy-8, cx, cy+8, 1, col)
				p.Stroke(dst, ui.RGB(86, 208, 182), 0, 1)
				a.pvScale = scale
				return
			}
		}
		// Sheet view: fit whole image, draw guides + selection.
		scale := minFloat32((r.W-8)/float32(iw), (r.H-8)/float32(ih))
		if scale <= 0 {
			scale = 1
		}
		dw, dh := float32(iw)*scale, float32(ih)*scale
		ox, oy := r.X+(r.W-dw)/2, r.Y+(r.H-dh)/2
		a.pvScale = scale
		a.pvPadX, a.pvPadY = ox-r.X, oy-r.Y
		a.pvImgW, a.pvImgH = iw, ih
		p.ImageRegion(img, ui.Rect{X: 0, Y: 0, W: float32(iw), H: float32(ih)},
			ui.Rect{X: ox, Y: oy, W: dw, H: dh}, ui.ImageOptions{FlipX: sp.FlipX, FlipY: sp.FlipY})
		toScreen := func(rr ui.Rect) ui.Rect {
			return ui.Rect{X: ox + rr.X*scale, Y: oy + rr.Y*scale, W: rr.W * scale, H: rr.H * scale}
		}
		gridCol := ui.RGBA(255, 255, 255, 0.25)
		if len(sp.Slices) > 0 {
			for i, s := range sp.Slices {
				rr := toScreen(ui.Rect{X: float32(s.X), Y: float32(s.Y), W: float32(s.W), H: float32(s.H)})
				if i == a.selSlice {
					p.Stroke(rr, ui.RGB(86, 208, 182), 0, 2)
					cx, cy := rr.X+float32(s.PivotX)*rr.W, rr.Y+float32(s.PivotY)*rr.H
					p.Line(cx-6, cy, cx+6, cy, 1, ui.RGB(238, 202, 92))
					p.Line(cx, cy-6, cx, cy+6, 1, ui.RGB(238, 202, 92))
				} else {
					p.Stroke(rr, gridCol, 0, 1)
				}
			}
		} else {
			cols, rows := gridColumns(iw, sp), gridRows(ih, sp)
			sel := a.selCell
			if sel < 1 {
				sel = 1
			}
			for row := 0; row < rows; row++ {
				for col := 0; col < cols; col++ {
					idx := row*cols + col + 1
					rr := toScreen(frameRectFor(sp, iw, ih, idx))
					if idx == sel {
						p.Stroke(rr, ui.RGB(86, 208, 182), 0, 2)
						cx, cy := rr.X+float32(sp.PivotX)*rr.W, rr.Y+float32(sp.PivotY)*rr.H
						p.Line(cx-6, cy, cx+6, cy, 1, ui.RGB(238, 202, 92))
						p.Line(cx, cy-6, cx, cy+6, 1, ui.RGB(238, 202, 92))
					} else {
						p.Stroke(rr, gridCol, 0, 1)
					}
				}
			}
		}
		_ = imgErr
	})
	if box.Clicked() && !a.previewPlaying {
		lx, ly, ok := box.PointerPosition()
		if ok && a.pvScale > 0 {
			ix := int((lx - a.pvPadX) / a.pvScale)
			iy := int((ly - a.pvPadY) / a.pvScale)
			if ix >= 0 && iy >= 0 && ix < a.pvImgW && iy < a.pvImgH {
				if len(sp.Slices) > 0 {
					for i, s := range sp.Slices {
						if ix >= s.X && ix < s.X+s.W && iy >= s.Y && iy < s.Y+s.H {
							a.selSlice = i
							break
						}
					}
				} else {
					fw, fh := sp.FrameWidth, sp.FrameHeight
					if fw <= 0 {
						fw = 16
					}
					if fh <= 0 {
						fh = 16
					}
					col := (ix - sp.Margin) / (fw + sp.Spacing)
					row := (iy - sp.Margin) / (fh + sp.Spacing)
					if col < 0 {
						col = 0
					}
					if row < 0 {
						row = 0
					}
					a.selCell = row*gridColumns(a.pvImgW, sp) + col + 1
				}
			}
		}
	}
}

func minFloat32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func joinInts(vals []int) string {
	parts := make([]string, len(vals))
	for i, v := range vals {
		parts[i] = strconv.Itoa(v)
	}
	return strings.Join(parts, ", ")
}

func joinFloats(vals []float64) string {
	parts := make([]string, len(vals))
	for i, v := range vals {
		parts[i] = strconv.FormatFloat(v, 'g', -1, 64)
	}
	return strings.Join(parts, ", ")
}

func parseInts(text string) ([]int, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("empty")
	}
	var out []int
	for _, p := range strings.Split(text, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

func parseFloats(text string) ([]float64, error) {
	var out []float64
	for _, p := range strings.Split(text, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		f, err := strconv.ParseFloat(p, 64)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}
