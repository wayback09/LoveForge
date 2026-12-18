package templates

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/loveforge/loveforge/internal/project"
)

func TestBlankProject(t *testing.T) {
	if err := Validate(); err != nil {
		t.Fatal(err)
	}
	if got := Names(); len(got) != 1 || got[0] != "blank" {
		t.Fatalf("Names() = %v, want [blank]", got)
	}
	dest := filepath.Join(t.TempDir(), "game")
	if err := Create("blank", dest, "My Game", "my-game"); err != nil {
		t.Fatal(err)
	}
	p, err := project.Load(dest)
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "My Game" || p.Slug != "my-game" || p.StartScene != "scenes/start.json" {
		t.Fatalf("project mismatch: %+v", p)
	}
	if len(p.Templates) != 0 {
		t.Fatalf("blank project has %d entity templates, want 0", len(p.Templates))
	}
	sc, err := p.LoadScene(p.StartScene)
	if err != nil {
		t.Fatal(err)
	}
	if len(sc.Layers) != 4 || len(sc.Entities) != 0 {
		t.Fatalf("start scene layers=%d entities=%d, want 4/0", len(sc.Layers), len(sc.Entities))
	}
	for _, req := range []string{"main.lua", "conf.lua", "runtime/main.lua", "resources/icon.png"} {
		if _, err := os.Stat(filepath.Join(dest, filepath.FromSlash(req))); err != nil {
			t.Errorf("missing %s: %v", req, err)
		}
	}
	if err := Create("blank", dest, "Again", "again"); err == nil {
		t.Fatal("expected non-empty destination error")
	}
	if err := Create("topdown-rpg", filepath.Join(t.TempDir(), "x"), "X", "x"); err == nil {
		t.Fatal("expected unknown template error for removed starter")
	}
}
