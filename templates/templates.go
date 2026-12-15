// Package templates embeds the starter projects shipped with LoveForge.
package templates

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed all:topdown-rpg all:platformer
var files embed.FS

// Names returns the available template IDs, sorted.
func Names() []string {
	entries, _ := fs.ReadDir(files, ".")
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// DisplayName returns a human name for a template ID.
func DisplayName(id string) string {
	switch id {
	case "topdown-rpg":
		return "Top-Down RPG Starter"
	case "platformer":
		return "2D Platformer Starter"
	}
	return id
}

// Create copies a template to dest and rewrites its name and slug.
func Create(templateID, dest, name, slug string) error {
	if templateID == "" {
		templateID = "topdown-rpg"
	}
	if _, err := fs.Stat(files, templateID); err != nil {
		return fmt.Errorf("unknown template %q", templateID)
	}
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
	err = fs.WalkDir(files, templateID, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(path, templateID)
		rel = strings.TrimPrefix(rel, "/")
		if rel == "" {
			return nil
		}
		target := filepath.Join(dest, filepath.FromSlash(rel))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := fs.ReadFile(files, path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		return err
	}
	return rewriteProject(filepath.Join(dest, "project.json"), name, slug)
}

func rewriteProject(path, name, slug string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var p map[string]any
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	if name == "" {
		name = fmt.Sprint(p["name"])
	}
	if slug == "" {
		slug = strings.ToLower(strings.ReplaceAll(name, " ", "-"))
	}
	p["name"] = name
	p["slug"] = slug
	if d, ok := p["display"].(map[string]any); ok {
		d["title"] = name
	}
	b, err = json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o644)
}

// Validate checks that every embedded template has the required files.
func Validate() error {
	var errs []error
	for _, name := range Names() {
		for _, req := range []string{"project.json", "main.lua", "runtime/main.lua"} {
			if _, err := fs.Stat(files, name+"/"+req); err != nil {
				errs = append(errs, fmt.Errorf("%s: missing %s", name, req))
			}
		}
		scenes, err := fs.Glob(files, name+"/scenes/*.json")
		if err != nil || len(scenes) == 0 {
			errs = append(errs, fmt.Errorf("%s: no scenes/*.json", name))
		}
	}
	return errors.Join(errs...)
}
