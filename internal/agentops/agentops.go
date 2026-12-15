// Package agentops is the machine-readable editor interface for AI agents
// and scripts. It operates on a project directory using the same validated
// writers as the GUI, so agents never touch raw JSON files directly:
// `loveforge inspect` dumps project state as JSON and `loveforge apply`
// executes a batch of JSON operations atomically on the project files.
//
// See docs/agent-guide.md for the full protocol.
package agentops

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/loveforge/loveforge/internal/compiler"
	"github.com/loveforge/loveforge/internal/project"
)

// Op is one agent operation. Pointer fields distinguish "unset" from zero.
type Op struct {
	Op string `json:"op"`

	Scene string `json:"scene,omitempty"` // scene ID or scenes/<id>.json path
	ID    string `json:"id,omitempty"`    // entity/trigger/layer/sheet ID, op-dependent
	Name  string `json:"name,omitempty"`

	// Entity fields
	Template  string             `json:"template,omitempty"`
	Kind      string             `json:"kind,omitempty"`
	X         *float64           `json:"x,omitempty"`
	Y         *float64           `json:"y,omitempty"`
	W         *float64           `json:"w,omitempty"`
	H         *float64           `json:"h,omitempty"`
	Preset    *project.Preset    `json:"preset,omitempty"`
	Behaviors []project.Behavior `json:"behaviors,omitempty"`
	Tags      []string           `json:"tags,omitempty"`
	Entity    json.RawMessage    `json:"entity,omitempty"` // partial entity for update_entity

	// Trigger fields
	Event string `json:"event,omitempty"`
	Once  *bool  `json:"once,omitempty"`

	// Painting
	Layer string `json:"layer,omitempty"` // layer ID
	Value *int   `json:"value,omitempty"`
	X0    *int   `json:"x0,omitempty"`
	Y0    *int   `json:"y0,omitempty"`
	X1    *int   `json:"x1,omitempty"`
	Y1    *int   `json:"y1,omitempty"`
	PX    *int   `json:"px,omitempty"`
	PY    *int   `json:"py,omitempty"`

	// Layers / scenes
	LayerKind string   `json:"layerKind,omitempty"` // tile | collision
	Visible   *bool    `json:"visible,omitempty"`
	Locked    *bool    `json:"locked,omitempty"`
	Opacity   *float64 `json:"opacity,omitempty"`
	Width     *int     `json:"width,omitempty"`
	Height    *int     `json:"height,omitempty"`
	TileSize  *int     `json:"tileSize,omitempty"`

	// Project
	Display    *project.Display `json:"display,omitempty"`
	StartScene string           `json:"startScene,omitempty"`

	// Variables
	Key      string          `json:"key,omitempty"`
	VarValue json.RawMessage `json:"varValue,omitempty"`

	// Sheets / blocks
	Sheet   string               `json:"sheet,omitempty"`
	Scope   string               `json:"scope,omitempty"`
	Blocks  []project.EventBlock `json:"blocks,omitempty"`
	Block   *project.EventBlock  `json:"block,omitempty"`
	BlockID string               `json:"blockId,omitempty"`
}

// Batch is the apply payload: either a bare array or {"ops":[...]}.
type Batch struct {
	Ops []Op `json:"ops"`
}

// ParseBatch decodes ops JSON (array form or {"ops":[...]} form).
func ParseBatch(data []byte) ([]Op, error) {
	data = []byte(strings.TrimSpace(string(data)))
	if len(data) == 0 {
		return nil, fmt.Errorf("empty ops payload")
	}
	if data[0] == '[' {
		var ops []Op
		if err := json.Unmarshal(data, &ops); err != nil {
			return nil, err
		}
		return ops, nil
	}
	var b Batch
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, err
	}
	return b.Ops, nil
}

// Result summarizes an applied batch.
type Result struct {
	OK       bool     `json:"ok"`
	Applied  []string `json:"applied"`
	Warnings []string `json:"warnings,omitempty"`
}

type session struct {
	p           *project.Project
	scenes      map[string]*project.Scene // by rel path
	dirtyScenes map[string]bool
	projDirty   bool
	sheetDirty  bool
	applied     []string
}

func (s *session) scenePath(ref string) (string, error) {
	if ref == "" {
		return "", fmt.Errorf("scene is required")
	}
	rel := ref
	if !strings.HasPrefix(rel, "scenes/") {
		rel = "scenes/" + strings.TrimSuffix(rel, ".json") + ".json"
	}
	// Resolve IDs by scanning the directory listing we already know.
	for _, known := range s.p.ScenePaths() {
		if known == rel {
			return rel, nil
		}
	}
	// Fall back to a direct probe so callers may use full relative paths.
	if _, err := s.p.LoadScene(rel); err == nil {
		return rel, nil
	}
	return "", fmt.Errorf("scene %q not found", ref)
}

func (s *session) loadScene(ref string) (*project.Scene, string, error) {
	rel, err := s.scenePath(ref)
	if err != nil {
		return nil, "", err
	}
	if sc, ok := s.scenes[rel]; ok {
		return sc, rel, nil
	}
	sc, err := s.p.LoadScene(rel)
	if err != nil {
		return nil, "", err
	}
	s.scenes[rel] = sc
	return sc, rel, nil
}

func (s *session) mark(rel string) { s.dirtyScenes[rel] = true }

// Apply executes ops against p, saving changed scenes/project/sheets and
// recompiling event sheets. It stops at the first error; already-applied
// ops in the batch are NOT rolled back (each save is atomic per file), so
// callers should validate with `inspect`/`validate` and retry idempotently.
func Apply(p *project.Project, ops []Op) (*Result, error) {
	s := &session{p: p, scenes: map[string]*project.Scene{}, dirtyScenes: map[string]bool{}}
	for i, op := range ops {
		if err := s.applyOne(op); err != nil {
			return &Result{OK: false, Applied: s.applied}, fmt.Errorf("op %d (%s): %w", i, op.Op, err)
		}
		s.applied = append(s.applied, op.Op)
	}
	for rel := range s.dirtyScenes {
		if err := p.SaveScene(rel, s.scenes[rel]); err != nil {
			return &Result{OK: false, Applied: s.applied}, fmt.Errorf("save %s: %w", rel, err)
		}
	}
	if s.projDirty {
		if err := p.SaveProject(); err != nil {
			return &Result{OK: false, Applied: s.applied}, fmt.Errorf("save project: %w", err)
		}
	}
	if s.sheetDirty {
		if _, err := compiler.CompileProject(p); err != nil {
			return &Result{OK: false, Applied: s.applied}, fmt.Errorf("compile: %w", err)
		}
	}
	if err := p.Validate(); err != nil {
		return &Result{OK: false, Applied: s.applied}, fmt.Errorf("validate: %w", err)
	}
	return &Result{OK: true, Applied: s.applied}, nil
}

func (s *session) applyOne(op Op) error {
	switch op.Op {
	case "set_project":
		if op.Name != "" {
			s.p.Name = op.Name
			s.projDirty = true
		}
		if op.TileSize != nil {
			s.p.TileSize = *op.TileSize
			s.projDirty = true
		}
		if op.Display != nil {
			s.p.Display = *op.Display
			s.projDirty = true
		}
		if op.StartScene != "" {
			s.p.StartScene = op.StartScene
			s.projDirty = true
		}
		return nil
	case "add_scene":
		if op.ID == "" {
			return fmt.Errorf("add_scene: id is required")
		}
		rel := "scenes/" + op.ID + ".json"
		if _, err := s.p.LoadScene(rel); err == nil {
			return fmt.Errorf("add_scene: scene %q already exists", op.ID)
		}
		w, h, ts := 30, 17, s.p.TileSize
		if op.Width != nil {
			w = *op.Width
		}
		if op.Height != nil {
			h = *op.Height
		}
		if op.TileSize != nil {
			ts = *op.TileSize
		}
		name := op.Name
		if name == "" {
			name = op.ID
		}
		sc := project.NewScene(op.ID, name, w, h, ts)
		s.scenes[rel] = sc
		s.mark(rel)
		return nil
	case "add_entity":
		sc, rel, err := s.loadScene(op.Scene)
		if err != nil {
			return err
		}
		e, err := s.buildEntity(op)
		if err != nil {
			return err
		}
		sc.Entities = append(sc.Entities, e)
		s.mark(rel)
		return nil
	case "update_entity":
		sc, rel, err := s.loadScene(op.Scene)
		if err != nil {
			return err
		}
		i := findEntity(sc, op.ID)
		if i < 0 {
			return fmt.Errorf("update_entity: entity %q not found", op.ID)
		}
		if len(op.Entity) == 0 {
			return fmt.Errorf("update_entity: entity object is required")
		}
		merged, err := mergeJSON(sc.Entities[i], op.Entity)
		if err != nil {
			return fmt.Errorf("update_entity: %w", err)
		}
		sc.Entities[i] = merged
		s.mark(rel)
		return nil
	case "delete_entity":
		sc, rel, err := s.loadScene(op.Scene)
		if err != nil {
			return err
		}
		i := findEntity(sc, op.ID)
		if i < 0 {
			return fmt.Errorf("delete_entity: entity %q not found", op.ID)
		}
		sc.Entities = append(sc.Entities[:i], sc.Entities[i+1:]...)
		s.mark(rel)
		return nil
	case "add_trigger":
		sc, rel, err := s.loadScene(op.Scene)
		if err != nil {
			return err
		}
		ts := float64(sc.TileSize)
		t := project.Trigger{ID: op.ID, Name: op.Name, Event: op.Event,
			X: ts, Y: ts, W: ts * 4, H: ts * 2}
		if t.ID == "" {
			t.ID = uniqueTriggerID(sc)
		}
		if t.Name == "" {
			t.Name = "Trigger"
		}
		if op.X != nil {
			t.X = *op.X
		}
		if op.Y != nil {
			t.Y = *op.Y
		}
		if op.W != nil {
			t.W = *op.W
		}
		if op.H != nil {
			t.H = *op.H
		}
		if op.Once != nil {
			t.Once = *op.Once
		}
		for _, ex := range sc.Triggers {
			if ex.ID == t.ID {
				return fmt.Errorf("add_trigger: duplicate id %q", t.ID)
			}
		}
		sc.Triggers = append(sc.Triggers, t)
		s.mark(rel)
		return nil
	case "delete_trigger":
		sc, rel, err := s.loadScene(op.Scene)
		if err != nil {
			return err
		}
		for i := range sc.Triggers {
			if sc.Triggers[i].ID == op.ID {
				sc.Triggers = append(sc.Triggers[:i], sc.Triggers[i+1:]...)
				s.mark(rel)
				return nil
			}
		}
		return fmt.Errorf("delete_trigger: trigger %q not found", op.ID)
	case "paint", "paint_rect":
		return s.paint(op)
	case "add_layer":
		sc, rel, err := s.loadScene(op.Scene)
		if err != nil {
			return err
		}
		kind := op.LayerKind
		if kind == "" {
			kind = "tile"
		}
		if kind != "tile" && kind != "collision" {
			return fmt.Errorf("add_layer: kind must be tile or collision")
		}
		name := op.Name
		if name == "" {
			name = "Tiles"
			if kind == "collision" {
				name = "Collision"
			}
		}
		id := project.Slugify(name)
		if id == "" {
			id = kind
		}
		for i := 2; ; i++ {
			dup := false
			for _, l := range sc.Layers {
				if l.ID == id {
					dup = true
				}
			}
			if !dup {
				break
			}
			id = fmt.Sprintf("%s-%d", project.Slugify(name), i)
			if id == "-" {
				id = fmt.Sprintf("%s-%d", kind, i)
			}
		}
		l := project.Layer{ID: id, Name: name, Type: kind, Visible: true, Opacity: 1,
			Data: make([]int, sc.Size.Width*sc.Size.Height)}
		if kind == "tile" {
			for _, ex := range sc.Layers {
				if ex.Tileset != "" {
					l.Tileset = ex.Tileset
					break
				}
			}
		}
		sc.Layers = append(sc.Layers, l)
		s.mark(rel)
		return nil
	case "delete_layer":
		sc, rel, err := s.loadScene(op.Scene)
		if err != nil {
			return err
		}
		for i := range sc.Layers {
			if sc.Layers[i].ID == op.Layer {
				sc.Layers = append(sc.Layers[:i], sc.Layers[i+1:]...)
				s.mark(rel)
				return nil
			}
		}
		return fmt.Errorf("delete_layer: layer %q not found", op.Layer)
	case "set_layer":
		sc, rel, err := s.loadScene(op.Scene)
		if err != nil {
			return err
		}
		for i := range sc.Layers {
			if sc.Layers[i].ID == op.Layer {
				l := &sc.Layers[i]
				if op.Name != "" {
					l.Name = op.Name
				}
				if op.Visible != nil {
					l.Visible = *op.Visible
				}
				if op.Locked != nil {
					l.Locked = *op.Locked
				}
				if op.Opacity != nil {
					l.Opacity = *op.Opacity
				}
				s.mark(rel)
				return nil
			}
		}
		return fmt.Errorf("set_layer: layer %q not found", op.Layer)
	case "set_var":
		if op.Key == "" {
			return fmt.Errorf("set_var: key is required")
		}
		var v any = true
		if len(op.VarValue) > 0 {
			if err := json.Unmarshal(op.VarValue, &v); err != nil {
				return fmt.Errorf("set_var: bad varValue: %w", err)
			}
		}
		if op.Scene == "" {
			if s.p.Variables == nil {
				s.p.Variables = map[string]any{}
			}
			s.p.Variables[op.Key] = v
			s.projDirty = true
			return nil
		}
		sc, rel, err := s.loadScene(op.Scene)
		if err != nil {
			return err
		}
		if sc.Variables == nil {
			sc.Variables = map[string]any{}
		}
		sc.Variables[op.Key] = v
		s.mark(rel)
		return nil
	case "attach_sheet":
		sc, rel, err := s.loadScene(op.Scene)
		if err != nil {
			return err
		}
		if !containsStr(sc.Events, op.Sheet) {
			sc.Events = append(sc.Events, op.Sheet)
		}
		s.mark(rel)
		return nil
	case "detach_sheet":
		sc, rel, err := s.loadScene(op.Scene)
		if err != nil {
			return err
		}
		out := sc.Events[:0]
		for _, id := range sc.Events {
			if id != op.Sheet {
				out = append(out, id)
			}
		}
		sc.Events = out
		s.mark(rel)
		return nil
	case "attach_entity_sheet":
		sc, rel, err := s.loadScene(op.Scene)
		if err != nil {
			return err
		}
		i := findEntity(sc, op.ID)
		if i < 0 {
			return fmt.Errorf("attach_entity_sheet: entity %q not found", op.ID)
		}
		if !containsStr(sc.Entities[i].Events, op.Sheet) {
			sc.Entities[i].Events = append(sc.Entities[i].Events, op.Sheet)
		}
		s.mark(rel)
		return nil
	case "create_sheet":
		if op.ID == "" {
			return fmt.Errorf("create_sheet: id is required")
		}
		scope := op.Scope
		if scope == "" {
			scope = "scene"
		}
		name := op.Name
		if name == "" {
			name = op.ID
		}
		sheet := &project.EventSheet{Format: project.FormatVersion, ID: op.ID, Name: name, Scope: scope, Blocks: op.Blocks}
		if err := s.p.SaveSheet("events/"+op.ID+".json", sheet); err != nil {
			return fmt.Errorf("create_sheet: %w", err)
		}
		s.sheetDirty = true
		return nil
	case "add_block":
		if op.Block == nil {
			return fmt.Errorf("add_block: block is required")
		}
		sh, err := s.p.LoadSheet("events/" + op.Sheet + ".json")
		if err != nil {
			return fmt.Errorf("add_block: %w", err)
		}
		sh.Blocks = append(sh.Blocks, *op.Block)
		if err := s.p.SaveSheet(sh.Path, sh); err != nil {
			return err
		}
		s.sheetDirty = true
		return nil
	case "delete_block":
		sh, err := s.p.LoadSheet("events/" + op.Sheet + ".json")
		if err != nil {
			return fmt.Errorf("delete_block: %w", err)
		}
		for i := range sh.Blocks {
			if sh.Blocks[i].ID == op.BlockID {
				sh.Blocks = append(sh.Blocks[:i], sh.Blocks[i+1:]...)
				if err := s.p.SaveSheet(sh.Path, sh); err != nil {
					return err
				}
				s.sheetDirty = true
				return nil
			}
		}
		return fmt.Errorf("delete_block: block %q not found in sheet %q", op.BlockID, op.Sheet)
	}
	return fmt.Errorf("unknown op %q", op.Op)
}

func (s *session) paint(op Op) error {
	sc, rel, err := s.loadScene(op.Scene)
	if err != nil {
		return err
	}
	if op.Layer == "" {
		return fmt.Errorf("%s: layer is required", op.Op)
	}
	if op.Value == nil {
		return fmt.Errorf("%s: value is required", op.Op)
	}
	var li = -1
	for i := range sc.Layers {
		if sc.Layers[i].ID == op.Layer {
			li = i
		}
	}
	if li < 0 {
		return fmt.Errorf("layer %q not found", op.Layer)
	}
	l := &sc.Layers[li]
	x0, y0, x1, y1 := 0, 0, 0, 0
	if op.Op == "paint" {
		if op.PX == nil || op.PY == nil {
			return fmt.Errorf("paint: px and py are required")
		}
		x0, x1, y0, y1 = *op.PX, *op.PX, *op.PY, *op.PY
	} else {
		if op.X0 == nil || op.Y0 == nil || op.X1 == nil || op.Y1 == nil {
			return fmt.Errorf("paint_rect: x0,y0,x1,y1 are required")
		}
		x0, y0, x1, y1 = *op.X0, *op.Y0, *op.X1, *op.Y1
		if x1 < x0 {
			x0, x1 = x1, x0
		}
		if y1 < y0 {
			y0, y1 = y1, y0
		}
	}
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if x < 0 || y < 0 || x >= sc.Size.Width || y >= sc.Size.Height {
				continue
			}
			l.Data[y*sc.Size.Width+x] = *op.Value
		}
	}
	s.mark(rel)
	return nil
}

func (s *session) buildEntity(op Op) (project.Entity, error) {
	var e project.Entity
	if op.Template != "" {
		tpl := s.p.TemplateByID(op.Template)
		if tpl == nil {
			return e, fmt.Errorf("add_entity: template %q not found", op.Template)
		}
		e = project.CloneEntityTemplate(*tpl, "")
		e.Template = tpl.ID
	}
	if op.ID != "" {
		e.ID = op.ID
	}
	if e.ID == "" {
		base := "entity"
		if op.Template != "" {
			base = op.Template
		}
		e.ID = base
	}
	// Uniqueness within the scene.
	sc, _, err := s.loadScene(op.Scene)
	if err == nil {
		ids := map[string]bool{}
		for _, x := range sc.Entities {
			ids[x.ID] = true
		}
		base := e.ID
		for n := 2; ids[e.ID]; n++ {
			e.ID = fmt.Sprintf("%s-%d", base, n)
		}
	}
	if op.Name != "" {
		e.Name = op.Name
	}
	if e.Name == "" {
		e.Name = e.ID
	}
	if op.Kind != "" {
		e.Kind = op.Kind
	}
	if op.X != nil {
		e.X = *op.X
	}
	if op.Y != nil {
		e.Y = *op.Y
	}
	if op.W != nil {
		e.W = *op.W
	}
	if op.H != nil {
		e.H = *op.H
	}
	if e.X == 0 && e.Y == 0 && op.Template == "" {
		e.X, e.Y = 32, 32
	}
	if op.Preset != nil {
		e.Preset = *op.Preset
	}
	if op.Behaviors != nil {
		e.Behaviors = op.Behaviors
	}
	if op.Tags != nil {
		e.Tags = op.Tags
	}
	return e, nil
}

func findEntity(sc *project.Scene, id string) int {
	for i := range sc.Entities {
		if sc.Entities[i].ID == id {
			return i
		}
	}
	return -1
}

func uniqueTriggerID(sc *project.Scene) string {
	ids := map[string]bool{}
	for _, t := range sc.Triggers {
		ids[t.ID] = true
	}
	if !ids["trigger"] {
		return "trigger"
	}
	for n := 2; ; n++ {
		id := fmt.Sprintf("trigger-%d", n)
		if !ids[id] {
			return id
		}
	}
}

func containsStr(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

// mergeJSON overlays a partial JSON object onto base and decodes the result.
func mergeJSON(base project.Entity, partial json.RawMessage) (project.Entity, error) {
	baseJSON, err := json.Marshal(base)
	if err != nil {
		return base, err
	}
	var merged map[string]json.RawMessage
	if err := json.Unmarshal(baseJSON, &merged); err != nil {
		return base, err
	}
	var over map[string]json.RawMessage
	if err := json.Unmarshal(partial, &over); err != nil {
		return base, err
	}
	for k, v := range over {
		merged[k] = v
	}
	out, err := json.Marshal(merged)
	if err != nil {
		return base, err
	}
	var e project.Entity
	if err := json.Unmarshal(out, &e); err != nil {
		return base, err
	}
	return e, nil
}
