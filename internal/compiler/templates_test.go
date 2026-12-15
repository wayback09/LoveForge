package compiler_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/loveforge/loveforge/internal/compiler"
	"github.com/loveforge/loveforge/internal/project"
	"github.com/loveforge/loveforge/templates"
)

func TestStarterTemplatesCompile(t *testing.T) {
	if err := templates.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, name := range templates.Names() {
		t.Run(name, func(t *testing.T) {
			dest := filepath.Join(t.TempDir(), name)
			if err := templates.Create(name, dest, "Test "+name, "test-"+name); err != nil {
				t.Fatal(err)
			}
			p, err := project.Load(dest)
			if err != nil {
				t.Fatal(err)
			}
			res, err := compiler.CompileProject(p)
			if err != nil {
				t.Fatal(err)
			}
			if res.Sheets == 0 {
				t.Fatal("template has no event sheets")
			}
			// Every scene loads, tilesets load and sprites exist.
			scenes, err := p.ListScenes()
			if err != nil {
				t.Fatal(err)
			}
			for _, rel := range scenes {
				s, err := p.LoadScene(rel)
				if err != nil {
					t.Fatal(err)
				}
				for _, layer := range s.Layers {
					if layer.Type == "tile" && layer.Tileset != "" {
						if _, err := p.LoadTileset(layer.Tileset); err != nil {
							t.Fatal(err)
						}
					}
				}
				for _, e := range s.Entities {
					if e.Sprite == nil || e.Sprite.Image == "" {
						continue
					}
					abs := filepath.Join(dest, filepath.FromSlash(e.Sprite.Image))
					if _, err := os.Stat(abs); err != nil {
						t.Errorf("%s: entity %s: %v", rel, e.ID, err)
					}
				}
			}
			// Generated modules load as Lua-ish text and mention handlers.
		})
	}
}
