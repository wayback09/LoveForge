// Package project defines LoveForge's on-disk project format and safe,
// atomic readers and writers for it.
package project

import (
	"encoding/json"
	"fmt"
	"math"
	"path"
	"regexp"
	"sort"
	"strings"
)

const (
	// FormatVersion is the project format this build writes.
	FormatVersion = 1
	// RuntimeVersion is the Lua runtime generation expected by this format.
	RuntimeVersion = "1.0"
	// LoveVersion is the only LÖVE release this runtime targets.
	LoveVersion = "11.5"
)

// Project is the contents of project.json.
type Project struct {
	Format     int                 `json:"format"`
	Name       string              `json:"name"`
	Slug       string              `json:"slug"`
	Version    string              `json:"version"`
	Engine     Engine              `json:"engine"`
	Display    Display             `json:"display"`
	TileSize   int                 `json:"tileSize"`
	StartScene string              `json:"startScene"`
	Input      map[string][]string `json:"input,omitempty"`
	Variables  map[string]any      `json:"variables,omitempty"`
	Templates  []Entity            `json:"entityTemplates,omitempty"`
	Export     ExportConfig        `json:"export,omitempty"`

	// Root is the absolute project directory. It is never serialized.
	Root string `json:"-"`
}

// Engine records the engine versions a project expects.
type Engine struct {
	Love    string `json:"love"`
	Runtime string `json:"runtime"`
}

// Display configures the virtual resolution and window presentation.
type Display struct {
	Title      string `json:"title"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Mode       string `json:"mode"` // integer | stretch | pixel-perfect
	Background string `json:"background"`
	Resizable  bool   `json:"resizable"`
	Fullscreen bool   `json:"fullscreen"`
	VSync      bool   `json:"vsync"`
}

// ExportConfig stores machine-specific build inputs. Passwords are never
// stored here; the Android exporter reads them from the environment.
type ExportConfig struct {
	Windows WindowsExport `json:"windows,omitempty"`
	Linux   LinuxExport   `json:"linux,omitempty"`
	Android AndroidExport `json:"android,omitempty"`
}

// WindowsExport points at an unpacked LÖVE 11.5 Windows distribution.
type WindowsExport struct {
	LoveZip string `json:"loveZip,omitempty"` // directory or .zip containing love.exe
	Icon    string `json:"icon,omitempty"`    // optional .ico
	Rcedit  string `json:"rcedit,omitempty"`  // optional rcedit.exe
	Output  string `json:"output,omitempty"`  // optional output directory
}

// LinuxExport points at a LÖVE 11.5 Linux binary and optional appimagetool.
type LinuxExport struct {
	LoveBinary   string `json:"loveBinary,omitempty"`
	LibsDir      string `json:"libsDir,omitempty"`
	AppImageTool string `json:"appImageTool,omitempty"`
	Icon         string `json:"icon,omitempty"`
	Output       string `json:"output,omitempty"`
}

// AndroidExport configures the love-android Gradle pipeline.
type AndroidExport struct {
	LoveAndroidDir string `json:"loveAndroidDir,omitempty"`
	SDK            string `json:"sdk,omitempty"`
	NDK            string `json:"ndk,omitempty"`
	Keystore       string `json:"keystore,omitempty"`
	Alias          string `json:"alias,omitempty"`
	Task           string `json:"task,omitempty"` // default assembleEmbedNoRecordRelease
	Package        string `json:"package,omitempty"`
	Orientation    string `json:"orientation,omitempty"`
	Output         string `json:"output,omitempty"`
	AllowUnsigned  bool   `json:"allowUnsigned,omitempty"`
}

// Scene is a multi-layer tilemap plus entities and trigger zones.
type Scene struct {
	Format     int            `json:"format"`
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	Size       Size           `json:"size"`
	TileSize   int            `json:"tileSize"`
	Background string         `json:"background,omitempty"`
	Darkness   float64        `json:"darkness,omitempty"` // 0..0.95 lighting overlay alpha
	Variables  map[string]any `json:"variables,omitempty"`
	Layers     []Layer        `json:"layers"`
	Triggers   []Trigger      `json:"triggers,omitempty"`
	Entities   []Entity       `json:"entities,omitempty"`
	Events     []string       `json:"events,omitempty"`
	Camera     Camera         `json:"camera,omitempty"`

	Path string `json:"-"`
}

// Size is a scene size in tiles.
type Size struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Layer is one tile or collision grid.
type Layer struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Type    string  `json:"type"` // tile | collision
	Tileset string  `json:"tileset,omitempty"`
	Visible bool    `json:"visible"`
	Locked  bool    `json:"locked,omitempty"`
	Opacity float64 `json:"opacity"`
	Data    []int   `json:"data"`
}

// Trigger is a named rectangular event zone in scene pixels.
type Trigger struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	W       float64 `json:"w"`
	H       float64 `json:"h"`
	Event   string  `json:"event,omitempty"` // optional signal name
	Once    bool    `json:"once,omitempty"`
	Enabled *bool   `json:"enabled,omitempty"`
}

// Camera configures follow behaviour.
type Camera struct {
	Follow string  `json:"follow,omitempty"`
	Smooth float64 `json:"smooth,omitempty"`
	Clamp  bool    `json:"clamp"`
	Zoom   float64 `json:"zoom,omitempty"`
}

// Entity is an instance placed in a scene, or a template in project.json.
type Entity struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	Template   string         `json:"template,omitempty"`
	Kind       string         `json:"kind,omitempty"`
	X          float64        `json:"x"`
	Y          float64        `json:"y"`
	W          float64        `json:"w"`
	H          float64        `json:"h"`
	Rotation   float64        `json:"rotation,omitempty"`
	Facing     string         `json:"facing,omitempty"`
	Preset     Preset         `json:"preset,omitempty"`
	Behaviors  []Behavior     `json:"behaviors,omitempty"`
	Sprite     *Sprite        `json:"sprite,omitempty"`
	Properties map[string]any `json:"properties,omitempty"`
	Events     []string       `json:"events,omitempty"`
	Tags       []string       `json:"tags,omitempty"`
}

// Behavior is an attachable built-in component (GDevelop-style). Behaviors
// run every tick after the movement preset, in list order.
type Behavior struct {
	Type     string  `json:"type"`               // patrol | bob | spin | draggable | health_regen | seek | emit | light
	Target   string  `json:"target,omitempty"`   // seek: entity id or tag to chase
	Speed    float64 `json:"speed,omitempty"`    // patrol px/s; spin deg/s; regen hp/s
	Distance float64 `json:"distance,omitempty"` // patrol range from spawn (px)
	Amount   float64 `json:"amount,omitempty"`   // bob amplitude (px)
	Period   float64 `json:"period,omitempty"`   // bob period (seconds)
}

// BehaviorKinds lists the supported behaviors in UI order.
var BehaviorKinds = []string{"patrol", "bob", "spin", "draggable", "health_regen", "seek", "emit", "light"}

// Preset selects built-in movement and physics.
type Preset struct {
	Type         string  `json:"type,omitempty"` // none | top_down_rpg | platformer
	EightWay     bool    `json:"eightWay,omitempty"`
	Speed        float64 `json:"speed,omitempty"`
	Accel        float64 `json:"accel,omitempty"`
	Friction     float64 `json:"friction,omitempty"`
	Gravity      float64 `json:"gravity,omitempty"`
	JumpSpeed    float64 `json:"jumpSpeed,omitempty"`
	CoyoteTime   float64 `json:"coyoteTime,omitempty"`
	JumpBuffer   float64 `json:"jumpBuffer,omitempty"`
	MaxFall      float64 `json:"maxFall,omitempty"`
	GravityScale float64 `json:"gravityScale,omitempty"`
}

// Sprite describes a spritesheet and its animations.
type Sprite struct {
	Image       string `json:"image"`
	FrameWidth  int    `json:"frameWidth"`
	FrameHeight int    `json:"frameHeight"`
	Margin      int    `json:"margin,omitempty"`
	Spacing     int    `json:"spacing,omitempty"`
	// PivotX/PivotY are the grid-mode anchor as fractions of the frame
	// size (0,0 = top-left, 0.5,0.5 = centre). Packed slices carry their
	// own pivots.
	PivotX float64 `json:"pivotX,omitempty"`
	PivotY float64 `json:"pivotY,omitempty"`
	// FlipX/FlipY mirror the drawn frame.
	FlipX bool `json:"flipX,omitempty"`
	FlipY bool `json:"flipY,omitempty"`
	// Slices selects packed mode when non-empty: animation frame indices
	// then address slices (1-based) instead of grid cells.
	Slices     []SpriteSlice        `json:"slices,omitempty"`
	Default    string               `json:"default,omitempty"`
	Animations map[string]Animation `json:"animations,omitempty"`
	OffsetX    float64              `json:"offsetX,omitempty"`
	OffsetY    float64              `json:"offsetY,omitempty"`
}

// Animation is a frame list into a spritesheet, row-major.
// SpriteSlice is one named rectangle of a packed spritesheet/atlas.
type SpriteSlice struct {
	Name   string  `json:"name"`
	X      int     `json:"x"`
	Y      int     `json:"y"`
	W      int     `json:"w"`
	H      int     `json:"h"`
	PivotX float64 `json:"pivotX,omitempty"`
	PivotY float64 `json:"pivotY,omitempty"`
}

// AnimEvent is a named signal fired when an animation reaches a frame.
type AnimEvent struct {
	Frame int    `json:"frame"`
	Name  string `json:"name"`
}

type Animation struct {
	Frames []int   `json:"frames"`
	FPS    float64 `json:"fps"`
	Loop   bool    `json:"loop"`
	// FrameDurations optionally gives a per-frame duration in seconds,
	// parallel to Frames. Empty means use FPS for every frame.
	FrameDurations []float64 `json:"frameDurations,omitempty"`
	// Events fire as signals when playback enters the given 1-based
	// frame position (e.g. a footstep or an attack's active frame).
	Events []AnimEvent `json:"events,omitempty"`
}

// Tileset describes a tile image, collision flags and autotile terrains.
type Tileset struct {
	Format     int       `json:"format"`
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Image      string    `json:"image"`
	TileWidth  int       `json:"tileWidth"`
	TileHeight int       `json:"tileHeight"`
	Columns    int       `json:"columns"`
	TileCount  int       `json:"tileCount"`
	Margin     int       `json:"margin,omitempty"`
	Spacing    int       `json:"spacing,omitempty"`
	Tiles      []TileDef `json:"tiles,omitempty"`
	Terrains   []Terrain `json:"terrains,omitempty"`

	Path string `json:"-"`
}

// TileDef holds per-tile metadata. Tiles without an entry are empty.
type TileDef struct {
	ID      int    `json:"id"`
	Name    string `json:"name,omitempty"`
	Solid   bool   `json:"solid,omitempty"`
	OneWay  bool   `json:"oneWay,omitempty"`
	Hazard  bool   `json:"hazard,omitempty"`
	Trigger bool   `json:"trigger,omitempty"`
}

// Terrain is an autotile rule set.
//
// Mode "2x2" uses a four-neighbour mask (N=1, E=2, S=4, W=8; 16 rules).
// Mode "3x3" uses an eight-neighbour mask (N=1, NE=2, E=4, SE=8,
// S=16, SW=32, W=64, NW=128; 256 rules). A mask not present in Rules
// falls back to Default, then to the first membership tile.
type Terrain struct {
	ID      string         `json:"id"`
	Name    string         `json:"name"`
	Mode    string         `json:"mode"` // 2x2 | 3x3
	Tiles   []int          `json:"tiles"`
	Rules   map[string]int `json:"rules,omitempty"`
	Default int            `json:"default,omitempty"`
}

// Event sheet types are in events.go.

// Collision grid codes.
const (
	CollisionEmpty    = 0
	CollisionSolid    = 1
	CollisionOneWay   = 2
	CollisionHazard   = 3
	CollisionReserved = 4
)

var slugRE = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// DefaultInput returns the built-in action-to-key mapping.
func DefaultInput() map[string][]string {
	return map[string][]string{
		"left":   {"a", "left"},
		"right":  {"d", "right"},
		"up":     {"w", "up"},
		"down":   {"s", "down"},
		"jump":   {"space", "z"},
		"action": {"e", "return"},
	}
}

// NewProject builds a minimal valid project rooted at root.
func NewProject(root, name, slug, templateName string) *Project {
	if slug == "" {
		slug = Slugify(name)
	}
	return &Project{
		Format:  FormatVersion,
		Name:    name,
		Slug:    slug,
		Version: "0.1.0",
		Engine:  Engine{Love: LoveVersion, Runtime: RuntimeVersion},
		Display: Display{
			Title:      name,
			Width:      480,
			Height:     270,
			Mode:       "integer",
			Background: "#141625",
			Resizable:  true,
			VSync:      true,
		},
		TileSize:   16,
		StartScene: "scenes/start.json",
		Input:      DefaultInput(),
		Variables:  map[string]any{},
		Root:       root,
	}
}

// NewScene returns an empty scene with the standard four layers.
func NewScene(id, name string, w, h, tileSize int) *Scene {
	s := &Scene{
		Format:     FormatVersion,
		ID:         id,
		Name:       name,
		Size:       Size{Width: w, Height: h},
		TileSize:   tileSize,
		Background: "",
		Variables:  map[string]any{},
		Camera:     Camera{Clamp: true, Smooth: 6, Zoom: 1},
	}
	n := w * h
	s.Layers = []Layer{
		{ID: "ground", Name: "Ground", Type: "tile", Visible: true, Opacity: 1, Data: make([]int, n)},
		{ID: "decor", Name: "Decor", Type: "tile", Visible: true, Opacity: 1, Data: make([]int, n)},
		{ID: "collision", Name: "Collision / Triggers", Type: "collision", Visible: true, Opacity: 1, Data: make([]int, n)},
		{ID: "foreground", Name: "Foreground / Overhead", Type: "tile", Visible: true, Opacity: 1, Data: make([]int, n)},
	}
	return s
}

// Slugify makes a URL- and filename-safe slug.
func Slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		case r == ' ' || r == '-' || r == '_' || r == '.':
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

// Resolve joins a project-relative slash path to Root and rejects escapes.
func (p *Project) Resolve(rel string) (string, error) {
	rel = strings.TrimSpace(rel)
	if rel == "" {
		return "", fmt.Errorf("empty path")
	}
	if path.IsAbs(rel) || strings.HasPrefix(rel, "/") || strings.Contains(rel, "\\") {
		return "", fmt.Errorf("project path must be relative and use forward slashes: %q", rel)
	}
	clean := path.Clean(rel)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("project path escapes the project: %q", rel)
	}
	return p.Root + "/" + clean, nil
}

// Rel returns a slash path relative to the project root.
func (p *Project) Rel(abs string) (string, error) {
	abs = strings.ReplaceAll(abs, "\\", "/")
	root := strings.TrimSuffix(strings.ReplaceAll(p.Root, "\\", "/"), "/")
	if !strings.HasPrefix(abs, root+"/") {
		return "", fmt.Errorf("%q is not inside the project", abs)
	}
	return strings.TrimPrefix(abs, root+"/"), nil
}

// FindEntity finds an entity by ID, then by name.
func (s *Scene) FindEntity(ref string) *Entity {
	if ref == "" || ref == "self" {
		return nil
	}
	for i := range s.Entities {
		if s.Entities[i].ID == ref {
			return &s.Entities[i]
		}
	}
	for i := range s.Entities {
		if s.Entities[i].Name == ref {
			return &s.Entities[i]
		}
	}
	return nil
}

// FindEntityIndex finds an entity index by ID, then name.
func (s *Scene) FindEntityIndex(ref string) int {
	for i := range s.Entities {
		if s.Entities[i].ID == ref {
			return i
		}
	}
	for i := range s.Entities {
		if s.Entities[i].Name == ref {
			return i
		}
	}
	return -1
}

// LayerIndex returns the index of a layer by ID.
func (s *Scene) LayerIndex(id string) int {
	for i := range s.Layers {
		if s.Layers[i].ID == id {
			return i
		}
	}
	return -1
}

// CollisionLayer returns the first collision layer.
func (s *Scene) CollisionLayer() *Layer {
	for i := range s.Layers {
		if s.Layers[i].Type == "collision" {
			return &s.Layers[i]
		}
	}
	return nil
}

// Tile returns a tile definition by ID.
func (t *Tileset) Tile(id int) *TileDef {
	if id <= 0 {
		return nil
	}
	for i := range t.Tiles {
		if t.Tiles[i].ID == id {
			return &t.Tiles[i]
		}
	}
	return nil
}

// TerrainByID returns a terrain by ID.
func (t *Tileset) TerrainByID(id string) *Terrain {
	for i := range t.Terrains {
		if t.Terrains[i].ID == id {
			return &t.Terrains[i]
		}
	}
	return nil
}

// TerrainTiles returns membership as a set.
func (t *Terrain) TerrainTiles() map[int]bool {
	m := make(map[int]bool, len(t.Tiles))
	for _, id := range t.Tiles {
		m[id] = true
	}
	return m
}

// CloneEntityTemplate deep-copies a project entity template into a scene
// instance with a fresh ID.
func CloneEntityTemplate(t Entity, id string) Entity {
	e := t
	e.ID = id
	e.Properties = cloneMap(t.Properties)
	e.Events = append([]string(nil), t.Events...)
	e.Tags = append([]string(nil), t.Tags...)
	if t.Sprite != nil {
		sp := *t.Sprite
		sp.Slices = append([]SpriteSlice(nil), t.Sprite.Slices...)
		sp.Animations = make(map[string]Animation, len(t.Sprite.Animations))
		for k, v := range t.Sprite.Animations {
			sp.Animations[k] = Animation{
				Frames:         append([]int(nil), v.Frames...),
				FPS:            v.FPS,
				Loop:           v.Loop,
				FrameDurations: append([]float64(nil), v.FrameDurations...),
				Events:         append([]AnimEvent(nil), v.Events...),
			}
		}
		e.Sprite = &sp
	}
	return e
}

func cloneMap(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// SortedKeys returns map keys sorted for deterministic output.
func SortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func finite(v float64, field string) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("%s must be finite", field)
	}
	return nil
}

func marshalIndent(v any) ([]byte, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}
