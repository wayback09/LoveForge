package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Hello World":    "hello-world",
		"  My  Game!!  ": "my-game",
		"already-a-slug": "already-a-slug",
		"Ünïcode Game 2": "ncode-game-2",
	}
	for in, want := range cases {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestProjectRoundTrip(t *testing.T) {
	dir := t.TempDir()
	p := NewProject(dir, "Test Game", "test-game", "topdown-rpg")
	if err := p.EnsureDirs(); err != nil {
		t.Fatal(err)
	}
	if err := p.SaveProject(); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Name != "Test Game" || loaded.Slug != "test-game" {
		t.Fatalf("unexpected project %+v", loaded)
	}
	if loaded.Root != dir {
		t.Fatalf("root = %q, want %q", loaded.Root, dir)
	}
}

func TestResolveRejectsEscapes(t *testing.T) {
	p := &Project{Root: "/tmp/game"}
	for _, bad := range []string{"", "..", "../x", "/abs", `a\b`, "scenes/../../x"} {
		if _, err := p.Resolve(bad); err == nil {
			t.Errorf("Resolve(%q) should fail", bad)
		}
	}
	got, err := p.Resolve("scenes/start.json")
	if err != nil || got != "/tmp/game/scenes/start.json" {
		t.Fatalf("Resolve ok path = %q, %v", got, err)
	}
}

func TestSceneNormalizeAndValidate(t *testing.T) {
	dir := t.TempDir()
	p := NewProject(dir, "Game", "game", "")
	s := NewScene("start", "Start", 4, 3, 16)
	s.Entities = []Entity{{ID: "player", Name: "Player", X: 8, Y: 8, W: 12, H: 14, Tags: []string{"player"}}}
	if err := p.ValidateScene(s); err != nil {
		t.Fatal(err)
	}
	s.Layers[0].Data = s.Layers[0].Data[:5]
	if err := p.ValidateScene(s); err == nil {
		t.Fatal("expected a cell count error")
	}
}

func TestSceneSaveLoad(t *testing.T) {
	dir := t.TempDir()
	p := NewProject(dir, "Game", "game", "")
	if err := p.EnsureDirs(); err != nil {
		t.Fatal(err)
	}
	s := NewScene("start", "Start", 10, 8, 16)
	s.Layers[0].Data[0] = 3
	if err := p.SaveScene("scenes/start.json", s); err != nil {
		t.Fatal(err)
	}
	got, err := p.LoadScene("scenes/start.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Layers) != 4 || got.Layers[0].Data[0] != 3 {
		t.Fatalf("unexpected scene: %+v", got)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "scenes", "start.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(raw), "\n") {
		t.Fatal("JSON should end with a newline")
	}
}

func TestTilesetValidate(t *testing.T) {
	ts := &Tileset{
		Format: FormatVersion, ID: "tiles", Name: "Tiles", Image: "assets/t.png",
		TileWidth: 16, TileHeight: 16, Columns: 4, TileCount: 16,
		Tiles:    []TileDef{{ID: 1, Solid: true}},
		Terrains: []Terrain{{ID: "grass", Name: "Grass", Mode: "3x3", Tiles: []int{1, 2}, Rules: map[string]int{"255": 1}}},
	}
	if err := ts.Validate(); err != nil {
		t.Fatal(err)
	}
	ts.Terrains[0].Rules["999"] = 1
	if err := ts.Validate(); err == nil {
		t.Fatal("expected invalid mask error")
	}
}
