package agentops

import (
	"github.com/loveforge/loveforge/internal/project"
)

// Inspect builds a JSON-friendly summary of a project for agents: enough
// state to plan edits without opening every scene/sheet file by hand.
func Inspect(p *project.Project) (map[string]any, error) {
	out := map[string]any{
		"name":       p.Name,
		"slug":       p.Slug,
		"version":    p.Version,
		"tileSize":   p.TileSize,
		"startScene": p.StartScene,
		"display":    p.Display,
		"variables":  p.Variables,
	}
	tpls := []any{}
	for _, t := range p.Templates {
		tpls = append(tpls, map[string]any{
			"id": t.ID, "name": t.Name, "kind": t.Kind,
			"w": t.W, "h": t.H, "preset": t.Preset.Type, "tags": t.Tags,
		})
	}
	out["templates"] = tpls

	scenes := []any{}
	for _, rel := range p.ScenePaths() {
		sc, err := p.LoadScene(rel)
		if err != nil {
			scenes = append(scenes, map[string]any{"path": rel, "error": err.Error()})
			continue
		}
		layers := []any{}
		for _, l := range sc.Layers {
			layers = append(layers, map[string]any{
				"id": l.ID, "name": l.Name, "type": l.Type,
				"tileset": l.Tileset, "visible": l.Visible, "locked": l.Locked, "opacity": l.Opacity,
			})
		}
		ents := []any{}
		for _, e := range sc.Entities {
			ents = append(ents, map[string]any{
				"id": e.ID, "name": e.Name, "template": e.Template, "kind": e.Kind,
				"x": e.X, "y": e.Y, "w": e.W, "h": e.H,
				"preset": e.Preset.Type, "behaviors": len(e.Behaviors),
				"tags": e.Tags, "events": e.Events,
			})
		}
		trigs := []any{}
		for _, t := range sc.Triggers {
			trigs = append(trigs, map[string]any{
				"id": t.ID, "name": t.Name, "x": t.X, "y": t.Y, "w": t.W, "h": t.H, "event": t.Event,
			})
		}
		scenes = append(scenes, map[string]any{
			"path": rel, "id": sc.ID, "name": sc.Name,
			"width": sc.Size.Width, "height": sc.Size.Height, "tileSize": sc.TileSize,
			"layers": layers, "entities": ents, "triggers": trigs, "events": sc.Events,
		})
	}
	out["scenes"] = scenes

	sheets := []any{}
	if paths, err := p.ListSheets(); err == nil {
		for _, rel := range paths {
			sh, err := p.LoadSheet(rel)
			if err != nil {
				sheets = append(sheets, map[string]any{"path": rel, "error": err.Error()})
				continue
			}
			blocks := []any{}
			for _, b := range sh.Blocks {
				blocks = append(blocks, map[string]any{
					"id": b.ID, "name": b.Name, "trigger": b.Trigger.Type,
					"conditions": len(b.Conditions), "actions": len(b.Actions),
					"subEvents": len(b.SubEvents), "enabled": b.EnabledValue(),
				})
			}
			sheets = append(sheets, map[string]any{
				"path": rel, "id": sh.ID, "name": sh.Name, "scope": sh.Scope, "blocks": blocks,
			})
		}
	}
	out["sheets"] = sheets
	return out, nil
}
