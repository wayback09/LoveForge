package templates

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEmbeddedTemplates(t *testing.T) {
	if err := Validate(); err != nil {
		t.Fatal(err)
	}
	if len(Names()) < 2 {
		t.Fatalf("expected two starters, got %v", Names())
	}
}

func TestCreate(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "game")
	if err := Create("platformer", dest, "My Platformer", "my-platformer"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dest, "project.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(b) == 0 {
		t.Fatal("empty project.json")
	}
	if err := Create("platformer", dest, "Again", "again"); err == nil {
		t.Fatal("expected non-empty destination error")
	}
	if err := Create("nope", filepath.Join(t.TempDir(), "x"), "X", "x"); err == nil {
		t.Fatal("expected unknown template error")
	}
}
