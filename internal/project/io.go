package project

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Load reads and normalizes project.json from root.
func Load(root string) (*Project, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(filepath.Join(abs, "project.json"))
	if err != nil {
		return nil, fmt.Errorf("read project.json: %w", err)
	}
	var p Project
	if err := decode(b, &p); err != nil {
		return nil, fmt.Errorf("project.json: %w", err)
	}
	p.Root = abs
	p.normalize()
	if err := p.Validate(); err != nil {
		return nil, err
	}
	return &p, nil
}

func (p *Project) normalize() {
	if p.Format == 0 {
		p.Format = FormatVersion
	}
	if p.Engine.Love == "" {
		p.Engine.Love = LoveVersion
	}
	if p.Engine.Runtime == "" {
		p.Engine.Runtime = RuntimeVersion
	}
	if p.Version == "" {
		p.Version = "0.1.0"
	}
	if p.Slug == "" {
		p.Slug = Slugify(p.Name)
	}
	if p.TileSize == 0 {
		p.TileSize = 16
	}
	if p.Display.Title == "" {
		p.Display.Title = p.Name
	}
	if p.Display.Width <= 0 {
		p.Display.Width = 480
	}
	if p.Display.Height <= 0 {
		p.Display.Height = 270
	}
	if p.Display.Mode == "" {
		p.Display.Mode = "integer"
	}
	if p.Display.Background == "" {
		p.Display.Background = "#141625"
	}
	if p.Input == nil {
		p.Input = DefaultInput()
	}
	if p.Variables == nil {
		p.Variables = map[string]any{}
	}
	if p.StartScene == "" {
		p.StartScene = "scenes/start.json"
	}
}

// Validate checks project.json invariants.
func (p *Project) Validate() error {
	var errs []error
	if p.Format != FormatVersion {
		errs = append(errs, fmt.Errorf("unsupported project format %d (want %d)", p.Format, FormatVersion))
	}
	if strings.TrimSpace(p.Name) == "" {
		errs = append(errs, errors.New("name is required"))
	}
	if !slugRE.MatchString(p.Slug) {
		errs = append(errs, fmt.Errorf("slug %q must be lowercase words separated by dashes", p.Slug))
	}
	if p.Engine.Love != LoveVersion {
		errs = append(errs, fmt.Errorf("engine.love must be %q, got %q", LoveVersion, p.Engine.Love))
	}
	if p.TileSize < 4 || p.TileSize > 256 {
		errs = append(errs, fmt.Errorf("tileSize %d must be 4..256", p.TileSize))
	}
	if p.Display.Width < 64 || p.Display.Width > 7680 || p.Display.Height < 64 || p.Display.Height > 4320 {
		errs = append(errs, fmt.Errorf("display resolution %dx%d is outside 64..7680 x 64..4320", p.Display.Width, p.Display.Height))
	}
	switch p.Display.Mode {
	case "integer", "stretch", "pixel-perfect":
	default:
		errs = append(errs, fmt.Errorf("display.mode %q must be integer, stretch or pixel-perfect", p.Display.Mode))
	}
	if p.StartScene == "" {
		errs = append(errs, errors.New("startScene is required"))
	} else if _, err := p.Resolve(p.StartScene); err != nil {
		errs = append(errs, fmt.Errorf("startScene: %w", err))
	}
	for action, keys := range p.Input {
		if strings.TrimSpace(action) == "" {
			errs = append(errs, errors.New("input action names must not be empty"))
		}
		for _, k := range keys {
			if strings.TrimSpace(k) == "" {
				errs = append(errs, fmt.Errorf("input action %q has an empty key", action))
			}
		}
	}
	ids := map[string]bool{}
	for i, e := range p.Templates {
		if e.ID == "" {
			errs = append(errs, fmt.Errorf("entityTemplates[%d].id is required", i))
			continue
		}
		if ids[e.ID] {
			errs = append(errs, fmt.Errorf("duplicate entity template id %q", e.ID))
		}
		ids[e.ID] = true
		if e.W <= 0 || e.H <= 0 {
			errs = append(errs, fmt.Errorf("entity template %q needs positive w and h", e.ID))
		}
		errs = append(errs, validateSprite(e.Sprite, fmt.Sprintf("entity template %q", e.ID))...)
		for _, b := range e.Behaviors {
			known := false
			for _, k := range BehaviorKinds {
				if b.Type == k {
					known = true
				}
			}
			if !known {
				errs = append(errs, fmt.Errorf("entity template %q: unknown behavior %q", e.ID, b.Type))
			}
		}
	}
	return errors.Join(errs...)
}

// LoadScene reads a scene by project-relative path and normalizes it.
func (p *Project) LoadScene(rel string) (*Scene, error) {
	abs, err := p.Resolve(rel)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(abs)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", rel, err)
	}
	var s Scene
	if err := decode(b, &s); err != nil {
		return nil, fmt.Errorf("%s: %w", rel, err)
	}
	s.Path = filepath.ToSlash(rel)
	p.normalizeScene(&s)
	if err := p.ValidateScene(&s); err != nil {
		return nil, fmt.Errorf("%s: %w", rel, err)
	}
	return &s, nil
}

func (p *Project) normalizeScene(s *Scene) {
	if s.Format == 0 {
		s.Format = FormatVersion
	}
	if s.ID == "" {
		s.ID = Slugify(s.Name)
	}
	if s.Name == "" {
		s.Name = s.ID
	}
	if s.TileSize == 0 {
		s.TileSize = p.TileSize
	}
	if s.Size.Width <= 0 {
		s.Size.Width = 40
	}
	if s.Size.Height <= 0 {
		s.Size.Height = 23
	}
	if s.Variables == nil {
		s.Variables = map[string]any{}
	}
	if s.Camera.Zoom == 0 {
		s.Camera.Zoom = 1
	}
	n := s.Size.Width * s.Size.Height
	for i := range s.Layers {
		l := &s.Layers[i]
		if l.Type == "" {
			l.Type = "tile"
		}
		if l.Type == "collision" {
			l.Tileset = ""
		}
		if len(l.Data) < n {
			l.Data = append(l.Data, make([]int, n-len(l.Data))...)
		} else if len(l.Data) > n {
			l.Data = l.Data[:n]
		}
	}
}

// ValidateScene checks bounds, layers and entity invariants.

// validateSprite checks slicing, pivot, flip-independent and clip fields.
func validateSprite(sp *Sprite, owner string) []error {
	var errs []error
	if sp == nil {
		return errs
	}
	if sp.FrameWidth < 0 || sp.FrameHeight < 0 || sp.Margin < 0 || sp.Spacing < 0 {
		errs = append(errs, fmt.Errorf("%s: sprite frame size/margin/spacing must be >= 0", owner))
	}
	for name, v := range map[string]float64{"pivotX": sp.PivotX, "pivotY": sp.PivotY} {
		if err := finite(v, "sprite "+name); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", owner, err))
		} else if v < 0 || v > 1 {
			errs = append(errs, fmt.Errorf("%s: sprite %s must be 0..1", owner, name))
		}
	}
	for i, sl := range sp.Slices {
		if sl.W <= 0 || sl.H <= 0 || sl.X < 0 || sl.Y < 0 {
			errs = append(errs, fmt.Errorf("%s: slice %d %q needs positive w/h and non-negative x/y", owner, i, sl.Name))
		}
		if sl.PivotX < 0 || sl.PivotX > 1 || sl.PivotY < 0 || sl.PivotY > 1 {
			errs = append(errs, fmt.Errorf("%s: slice %q pivot must be 0..1", owner, sl.Name))
		}
	}
	for name, a := range sp.Animations {
		for _, d := range a.FrameDurations {
			if err := finite(d, "frame duration"); err != nil {
				errs = append(errs, fmt.Errorf("%s: clip %q: %w", owner, name, err))
			} else if d < 0 {
				errs = append(errs, fmt.Errorf("%s: clip %q: frame durations must be >= 0", owner, name))
			}
		}
		for _, ev := range a.Events {
			if ev.Frame < 1 || ev.Name == "" {
				errs = append(errs, fmt.Errorf("%s: clip %q: event needs frame >= 1 and a name", owner, name))
			}
		}
	}
	return errs
}

func (p *Project) ValidateScene(s *Scene) error {
	var errs []error
	if s.Format != FormatVersion {
		errs = append(errs, fmt.Errorf("unsupported scene format %d", s.Format))
	}
	if s.Size.Width < 1 || s.Size.Width > 4096 || s.Size.Height < 1 || s.Size.Height > 4096 {
		errs = append(errs, fmt.Errorf("scene size %dx%d is outside 1..4096", s.Size.Width, s.Size.Height))
	}
	if s.Darkness < 0 || s.Darkness > 0.95 {
		errs = append(errs, fmt.Errorf("darkness %v must be 0..0.95", s.Darkness))
	}
	if s.TileSize < 4 || s.TileSize > 256 {
		errs = append(errs, fmt.Errorf("tileSize %d must be 4..256", s.TileSize))
	}
	n := s.Size.Width * s.Size.Height
	layerIDs := map[string]bool{}
	collisions := 0
	for i, l := range s.Layers {
		if l.ID == "" {
			errs = append(errs, fmt.Errorf("layers[%d].id is required", i))
		} else if layerIDs[l.ID] {
			errs = append(errs, fmt.Errorf("duplicate layer id %q", l.ID))
		}
		layerIDs[l.ID] = true
		switch l.Type {
		case "tile", "collision":
		default:
			errs = append(errs, fmt.Errorf("layer %q type %q must be tile or collision", l.ID, l.Type))
		}
		if l.Type == "collision" {
			collisions++
		}
		if len(l.Data) != n {
			errs = append(errs, fmt.Errorf("layer %q has %d cells, want %d", l.ID, len(l.Data), n))
			continue
		}
		if l.Opacity < 0 || l.Opacity > 1 {
			errs = append(errs, fmt.Errorf("layer %q opacity must be 0..1", l.ID))
		}
		for _, v := range l.Data {
			if v < 0 {
				errs = append(errs, fmt.Errorf("layer %q has negative cell value", l.ID))
				break
			}
			if l.Type == "collision" && v > CollisionHazard {
				errs = append(errs, fmt.Errorf("layer %q has invalid collision code %d", l.ID, v))
				break
			}
		}
	}
	if len(s.Layers) > 0 && collisions == 0 {
		errs = append(errs, errors.New("scene needs a collision layer"))
	}
	entityIDs := map[string]bool{}
	for i, e := range s.Entities {
		if e.ID == "" {
			errs = append(errs, fmt.Errorf("entities[%d].id is required", i))
		} else if entityIDs[e.ID] {
			errs = append(errs, fmt.Errorf("duplicate entity id %q", e.ID))
		}
		entityIDs[e.ID] = true
		if e.W < 0 || e.H < 0 {
			errs = append(errs, fmt.Errorf("entity %q has negative size", e.ID))
		}
		if e.Template == "" && (e.W == 0 || e.H == 0) {
			errs = append(errs, fmt.Errorf("entity %q needs positive w and h", e.ID))
		}
		if err := finite(e.X, "entity x"); err != nil {
			errs = append(errs, err)
		}
		if err := finite(e.Y, "entity y"); err != nil {
			errs = append(errs, err)
		}
		for _, b := range e.Behaviors {
			known := false
			for _, k := range BehaviorKinds {
				if b.Type == k {
					known = true
				}
			}
			if !known {
				errs = append(errs, fmt.Errorf("entity %q: unknown behavior %q", e.ID, b.Type))
			}
			for name, v := range map[string]float64{"speed": b.Speed, "distance": b.Distance, "amount": b.Amount, "period": b.Period} {
				if err := finite(v, "behavior "+name); err != nil {
					errs = append(errs, fmt.Errorf("entity %q: %w", e.ID, err))
				}
			}
		}
		if e.Template == "" && e.Sprite != nil {
			if e.Sprite.Image == "" {
				errs = append(errs, fmt.Errorf("entity %q sprite image is required", e.ID))
			}
			if e.Sprite.FrameWidth <= 0 || e.Sprite.FrameHeight <= 0 {
				errs = append(errs, fmt.Errorf("entity %q sprite frame size must be positive", e.ID))
			}
		}
		errs = append(errs, validateSprite(e.Sprite, fmt.Sprintf("entity %q", e.ID))...)
	}
	triggerIDs := map[string]bool{}
	for i, t := range s.Triggers {
		if t.ID == "" || t.Name == "" {
			errs = append(errs, fmt.Errorf("triggers[%d] needs id and name", i))
		}
		if triggerIDs[t.ID] {
			errs = append(errs, fmt.Errorf("duplicate trigger id %q", t.ID))
		}
		triggerIDs[t.ID] = true
		if t.W <= 0 || t.H <= 0 {
			errs = append(errs, fmt.Errorf("trigger %q needs positive w and h", t.ID))
		}
	}
	return errors.Join(errs...)
}

// LoadTileset reads a tileset by project-relative path.
func (p *Project) LoadTileset(rel string) (*Tileset, error) {
	abs, err := p.Resolve(rel)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(abs)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", rel, err)
	}
	var t Tileset
	if err := decode(b, &t); err != nil {
		return nil, fmt.Errorf("%s: %w", rel, err)
	}
	t.Path = filepath.ToSlash(rel)
	if t.Format == 0 {
		t.Format = FormatVersion
	}
	if t.ID == "" {
		t.ID = Slugify(t.Name)
	}
	if t.TileWidth == 0 || t.TileHeight == 0 {
		t.TileWidth, t.TileHeight = p.TileSize, p.TileSize
	}
	if t.Columns <= 0 && t.TileCount > 0 {
		t.Columns = 1
	}
	if err := t.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", rel, err)
	}
	return &t, nil
}

// Validate checks a tileset's dimensions, tile IDs and autotile rules.
func (t *Tileset) Validate() error {
	var errs []error
	if t.Format != FormatVersion {
		errs = append(errs, fmt.Errorf("unsupported tileset format %d", t.Format))
	}
	if t.Image == "" {
		errs = append(errs, errors.New("image is required"))
	}
	if t.TileWidth < 1 || t.TileHeight < 1 || t.Columns < 1 || t.TileCount < 1 {
		errs = append(errs, errors.New("tile size, columns and tileCount must be positive"))
	}
	if t.Margin < 0 || t.Spacing < 0 {
		errs = append(errs, errors.New("margin and spacing must not be negative"))
	}
	seen := map[int]bool{}
	for i, td := range t.Tiles {
		if td.ID < 1 || td.ID > t.TileCount {
			errs = append(errs, fmt.Errorf("tiles[%d].id %d outside 1..%d", i, td.ID, t.TileCount))
		}
		if seen[td.ID] {
			errs = append(errs, fmt.Errorf("duplicate tile definition %d", td.ID))
		}
		seen[td.ID] = true
		if td.Solid && td.OneWay {
			errs = append(errs, fmt.Errorf("tile %d cannot be both solid and one-way", td.ID))
		}
	}
	terrainIDs := map[string]bool{}
	for i, tr := range t.Terrains {
		if tr.ID == "" {
			errs = append(errs, fmt.Errorf("terrains[%d].id is required", i))
		} else if terrainIDs[tr.ID] {
			errs = append(errs, fmt.Errorf("duplicate terrain id %q", tr.ID))
		}
		terrainIDs[tr.ID] = true
		switch tr.Mode {
		case "2x2", "3x3":
		default:
			errs = append(errs, fmt.Errorf("terrain %q mode must be 2x2 or 3x3", tr.ID))
		}
		limit := 15
		if tr.Mode == "3x3" {
			limit = 255
		}
		for _, id := range tr.Tiles {
			if id < 1 || id > t.TileCount {
				errs = append(errs, fmt.Errorf("terrain %q tile %d outside 1..%d", tr.ID, id, t.TileCount))
			}
		}
		for mask, id := range tr.Rules {
			var m int
			if _, err := fmt.Sscanf(mask, "%d", &m); err != nil || m < 0 || m > limit {
				errs = append(errs, fmt.Errorf("terrain %q has invalid mask %q (0..%d)", tr.ID, mask, limit))
			}
			if id < 1 || id > t.TileCount {
				errs = append(errs, fmt.Errorf("terrain %q mask %s tile %d outside 1..%d", tr.ID, mask, id, t.TileCount))
			}
		}
		if tr.Default < 0 || tr.Default > t.TileCount {
			errs = append(errs, fmt.Errorf("terrain %q default %d outside 0..%d", tr.ID, tr.Default, t.TileCount))
		}
	}
	return errors.Join(errs...)
}

// LoadSheet reads events/<id>.json.
func (p *Project) LoadSheet(rel string) (*EventSheet, error) {
	abs, err := p.Resolve(rel)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(abs)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", rel, err)
	}
	var s EventSheet
	if err := decode(b, &s); err != nil {
		return nil, fmt.Errorf("%s: %w", rel, err)
	}
	s.Path = filepath.ToSlash(rel)
	if s.Format == 0 {
		s.Format = FormatVersion
	}
	return &s, nil
}

func decode(b []byte, v any) error {
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	dec := json.NewDecoder(bytes.NewReader(b))
	if err := dec.Decode(v); err != nil {
		return err
	}
	var extra any
	if err := dec.Decode(&extra); err == nil {
		return errors.New("unexpected trailing JSON value")
	}
	return nil
}

// SaveProject writes project.json atomically.
func (p *Project) SaveProject() error {
	if err := p.Validate(); err != nil {
		return err
	}
	return WriteJSON(filepath.Join(p.Root, "project.json"), p)
}

// SaveScene writes a scene atomically.
func (p *Project) SaveScene(rel string, s *Scene) error {
	if err := p.ValidateScene(s); err != nil {
		return err
	}
	abs, err := p.Resolve(rel)
	if err != nil {
		return err
	}
	s.Path = filepath.ToSlash(rel)
	return WriteJSON(abs, s)
}

// SaveTileset writes a tileset atomically.
func (p *Project) SaveTileset(rel string, t *Tileset) error {
	if err := t.Validate(); err != nil {
		return err
	}
	abs, err := p.Resolve(rel)
	if err != nil {
		return err
	}
	t.Path = filepath.ToSlash(rel)
	return WriteJSON(abs, t)
}

// SaveSheet writes an event sheet atomically.
func (p *Project) SaveSheet(rel string, s *EventSheet) error {
	abs, err := p.Resolve(rel)
	if err != nil {
		return err
	}
	s.Path = filepath.ToSlash(rel)
	return WriteJSON(abs, s)
}

// WriteJSON writes indented JSON with a trailing newline, atomically.
func WriteJSON(abs string, v any) error {
	b, err := marshalIndent(v)
	if err != nil {
		return err
	}
	return WriteFileAtomic(abs, b, 0o644)
}

// WriteFileAtomic writes bytes through a temporary file in the same directory.
func WriteFileAtomic(abs string, b []byte, mode fs.FileMode) error {
	dir := filepath.Dir(abs)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".loveforge-tmp-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	cleanup := func() { _ = os.Remove(tmp) }
	if _, err := f.Write(b); err != nil {
		f.Close()
		cleanup()
		return err
	}
	if err := f.Chmod(mode); err != nil {
		f.Close()
		cleanup()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		cleanup()
		return err
	}
	if err := f.Close(); err != nil {
		cleanup()
		return err
	}
	if err := os.Rename(tmp, abs); err != nil {
		// Windows cannot replace an existing file with Rename.
		_ = os.Remove(abs)
		if err2 := os.Rename(tmp, abs); err2 != nil {
			cleanup()
			return err2
		}
	}
	return nil
}

// ListScenes returns sorted project-relative scene paths.
func (p *Project) ListScenes() ([]string, error) { return listJSON(p.Root, "scenes") }

// ListTilesets returns sorted project-relative tileset paths.
func (p *Project) ListTilesets() ([]string, error) { return listJSON(p.Root, "tilesets") }

// ListSheets returns sorted project-relative event sheet paths.
func (p *Project) ListSheets() ([]string, error) { return listJSON(p.Root, "events") }

// ScenePaths lists scene files (project-relative, forward slashes).
func (p *Project) ScenePaths() []string {
	paths, _ := listJSON(p.Root, "scenes")
	return paths
}

// TemplateByID returns the entity template with the given ID, or nil.
func (p *Project) TemplateByID(id string) *Entity {
	for i := range p.Templates {
		if p.Templates[i].ID == id {
			return &p.Templates[i]
		}
	}
	return nil
}

func listJSON(root, dir string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, dir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
			continue
		}
		out = append(out, dir+"/"+e.Name())
	}
	sort.Strings(out)
	return out, nil
}

// SheetIDFromPath extracts the module ID from events/<id>.json.
func SheetIDFromPath(rel string) string {
	base := pathBase(rel)
	return strings.TrimSuffix(base, ".json")
}

func pathBase(rel string) string {
	rel = strings.ReplaceAll(rel, "\\", "/")
	if i := strings.LastIndex(rel, "/"); i >= 0 {
		return rel[i+1:]
	}
	return rel
}

// EnsureDirs creates the standard project directories.
func (p *Project) EnsureDirs() error {
	for _, d := range []string{"scenes", "tilesets", "events", "scripts/events", "scripts/custom", "assets/sprites", "assets/tilesets", "assets/audio", "assets/fonts", ".loveforge"} {
		if err := os.MkdirAll(filepath.Join(p.Root, filepath.FromSlash(d)), 0o755); err != nil {
			return err
		}
	}
	return nil
}

// StateDir is the editor's private per-project state directory.
const StateDir = ".loveforge"

// ReloadDir is read by the Lua runtime while a playtest is running. It is
// deliberately not hidden: LÖVE treats dot-prefixed paths as hidden on
// some platforms, and the runtime must be able to read the marker.
const ReloadDir = "loveforge-state"
