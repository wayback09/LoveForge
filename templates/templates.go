// Package templates creates new LoveForge projects. There are no bundled
// example games: `new` always creates a minimal blank project (manifest,
// one empty scene with the standard four layers, entry points, and the
// embedded Lua runtime) that the user fills in.
package templates

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/loveforge/loveforge/internal/project"
	gameruntime "github.com/loveforge/loveforge/runtime"
)

//go:embed icon.png
var iconPNG []byte

const mainLua = "-- LoveForge project entry point. The engine lives in runtime/src\n" +
	"-- on disk (folder runs) and at src/ inside exported .love archives.\n" +
	"-- Refresh it with: loveforge update-runtime .\n" +
	"local ok, game = pcall(require, \"src.game\")\n" +
	"if not ok then\n" +
	"  package.path = \"runtime/?.lua;runtime/?/init.lua;\" .. package.path\n" +
	"  game = require(\"src.game\")\n" +
	"end\n" +
	"game.boot()\n"

const gitignore = "dist/\n.loveforge/\nloveforge-state/\n*.love\n"

func confLua(title, identity string) string {
	title = strings.NewReplacer(`"`, ``, "\n", " ", "\r", " ").Replace(title)
	if identity == "" {
		identity = "loveforge-game"
	}
	return fmt.Sprintf(`function love.conf(t)
  t.identity = %q
  t.version = "11.5"
  t.console = false
  t.window.title = %q
  t.window.resizable = true
  t.window.minwidth = 320
  t.window.minheight = 180
  t.modules.physics = false
  t.modules.joystick = false
  t.modules.touch = false
  t.modules.video = false
end
`, identity, title)
}

// Names returns the available template IDs.
func Names() []string { return []string{"blank"} }

// DisplayName returns a human name for a template ID.
func DisplayName(id string) string {
	if id == "blank" || id == "" {
		return "Blank Project"
	}
	return id
}

// Create writes a minimal blank project to dest (which must be empty or
// not yet exist) with the given display name and slug.
func Create(templateID, dest, name, slug string) error {
	if templateID == "" {
		templateID = "blank"
	}
	if templateID != "blank" {
		return fmt.Errorf("unknown template %q (available: blank)", templateID)
	}
	abs, err := filepath.Abs(dest)
	if err != nil {
		return err
	}
	dest = abs
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(dest)
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		return fmt.Errorf("destination %s is not empty", dest)
	}
	if strings.TrimSpace(name) == "" {
		name = filepath.Base(dest)
	}
	if slug == "" {
		slug = project.Slugify(name)
	}
	if slug == "" {
		slug = "my-game"
	}

	p := project.NewProject(dest, name, slug, "blank")
	if err := p.EnsureDirs(); err != nil {
		return err
	}
	if err := p.SaveProject(); err != nil {
		return err
	}
	sc := project.NewScene("start", "Start", 30, 17, p.TileSize)
	if err := p.SaveScene("scenes/start.json", sc); err != nil {
		return err
	}
	files := map[string]string{
		"main.lua":   mainLua,
		"conf.lua":   confLua(name, slug),
		".gitignore": gitignore,
		"README.md":  fmt.Sprintf("# %s\n\nCreated with LoveForge. Open this folder in the editor:\n\n    loveforge .\n", name),
	}
	for rel, content := range files {
		if err := os.WriteFile(filepath.Join(dest, filepath.FromSlash(rel)), []byte(content), 0o644); err != nil {
			return err
		}
	}
	if len(iconPNG) > 0 {
		if err := os.MkdirAll(filepath.Join(dest, "resources"), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dest, "resources", "icon.png"), iconPNG, 0o644); err != nil {
			return err
		}
	}
	if err := gameruntime.Materialize(dest, false); err != nil {
		return fmt.Errorf("runtime: %w", err)
	}
	return nil
}

// Validate smoke-checks blank-project creation in a temp directory.
func Validate() error {
	dir, err := os.MkdirTemp("", "loveforge-blank-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	dest := filepath.Join(dir, "game")
	if err := Create("blank", dest, "Validate", "validate"); err != nil {
		return fmt.Errorf("create blank project: %w", err)
	}
	p, err := project.Load(dest)
	if err != nil {
		return fmt.Errorf("load blank project: %w", err)
	}
	if err := p.Validate(); err != nil {
		return fmt.Errorf("validate blank project: %w", err)
	}
	for _, req := range []string{"main.lua", "conf.lua", "runtime/main.lua", "scenes/start.json", "resources/icon.png"} {
		if _, err := os.Stat(filepath.Join(dest, filepath.FromSlash(req))); err != nil {
			return fmt.Errorf("blank project missing %s", req)
		}
	}
	return nil
}
