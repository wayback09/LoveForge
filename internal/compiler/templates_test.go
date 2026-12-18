package compiler_test

import (
	"path/filepath"
	"testing"

	"github.com/loveforge/loveforge/internal/compiler"
	"github.com/loveforge/loveforge/internal/project"
	"github.com/loveforge/loveforge/templates"
)

func TestBlankProjectCompiles(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "game")
	if err := templates.Create("blank", dest, "Test Game", "test-game"); err != nil {
		t.Fatal(err)
	}
	p, err := project.Load(dest)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	res, err := compiler.CompileProject(p)
	if err != nil {
		t.Fatal(err)
	}
	if res.Sheets != 0 {
		t.Fatalf("blank project sheets = %d, want 0", res.Sheets)
	}
	scenes, err := p.ListScenes()
	if err != nil {
		t.Fatal(err)
	}
	if len(scenes) != 1 {
		t.Fatalf("blank project scenes = %v, want 1", scenes)
	}
	for _, rel := range scenes {
		if _, err := p.LoadScene(rel); err != nil {
			t.Fatal(err)
		}
	}
}
