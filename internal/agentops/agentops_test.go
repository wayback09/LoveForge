package agentops

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/loveforge/loveforge/internal/project"
)

func f64(v float64) *float64 { return &v }
func iptr(v int) *int        { return &v }

func TestApplyAndInspect(t *testing.T) {
	dir := t.TempDir()
	p := project.NewProject(dir, "Game", "game", "")
	if err := p.EnsureDirs(); err != nil {
		t.Fatal(err)
	}
	p.Templates = []project.Entity{{ID: "slime", Name: "Slime", Kind: "enemy", W: 12, H: 12}}
	sc := project.NewScene("level1", "Level 1", 10, 8, 16)
	if err := p.SaveScene("scenes/level1.json", sc); err != nil {
		t.Fatal(err)
	}
	p.StartScene = "scenes/level1.json"
	if err := p.SaveProject(); err != nil {
		t.Fatal(err)
	}

	ops := []Op{
		{Op: "add_entity", Scene: "level1", Template: "slime", X: f64(32), Y: f64(48)},
		{Op: "add_trigger", Scene: "level1", ID: "goal", Name: "Goal", X: f64(64), Y: f64(64), W: f64(32), H: f64(16)},
		{Op: "paint_rect", Scene: "level1", Layer: "collision", X0: iptr(0), Y0: iptr(7), X1: iptr(9), Y1: iptr(7), Value: iptr(1)},
		{Op: "set_layer", Scene: "level1", Layer: "ground", Opacity: f64(0.5)},
		{Op: "set_var", Scene: "level1", Key: "boss_hp", VarValue: []byte("3")},
		{Op: "create_sheet", ID: "goalfx", Name: "Goal FX", Scope: "scene", Blocks: []project.EventBlock{
			{ID: "win", Name: "Win", Trigger: project.EventTrigger{Type: "trigger_enter", Trigger: "goal"},
				Actions: []project.Action{{Type: "log", Message: "goal!"}}},
		}},
		{Op: "attach_sheet", Scene: "level1", Sheet: "goalfx"},
		{Op: "add_block", Sheet: "goalfx", Block: &project.EventBlock{
			ID: "again", Name: "Again", Trigger: project.EventTrigger{Type: "scene_start"},
			Actions: []project.Action{{Type: "log", Message: "again"}},
		}},
	}
	res, err := Apply(p, ops)
	if err != nil {
		t.Fatalf("apply: %v (res=%+v)", err, res)
	}
	if !res.OK || len(res.Applied) != len(ops) {
		t.Fatalf("bad result %+v", res)
	}

	// Reload from disk and verify persistence through the normal readers.
	p2, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	sc2, err := p2.LoadScene("scenes/level1.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(sc2.Entities) != 1 || sc2.Entities[0].Template != "slime" || sc2.Entities[0].X != 32 {
		t.Fatalf("entity mismatch: %+v", sc2.Entities)
	}
	if len(sc2.Triggers) != 1 || sc2.Triggers[0].ID != "goal" {
		t.Fatalf("trigger mismatch: %+v", sc2.Triggers)
	}
	col := sc2.Layers[2] // NewScene order: ground, decor, collision, foreground
	if col.ID != "collision" || col.Data[7*10+0] != 1 || col.Data[7*10+9] != 1 {
		t.Fatalf("paint mismatch: layer %s data[70]=%d data[79]=%d", col.ID, col.Data[70], col.Data[79])
	}
	if sc2.Layers[0].Opacity != 0.5 {
		t.Fatalf("opacity = %v, want 0.5", sc2.Layers[0].Opacity)
	}
	if sc2.Variables["boss_hp"] == nil {
		t.Fatalf("scene var missing: %v", sc2.Variables)
	}
	luaPath := filepath.Join(dir, "scripts", "events", "goalfx.lua")
	if _, err := os.Stat(luaPath); err != nil {
		t.Fatalf("compiled sheet missing: %v", err)
	}

	state, err := Inspect(p2)
	if err != nil {
		t.Fatal(err)
	}
	scenes, _ := state["scenes"].([]any)
	if len(scenes) != 1 {
		t.Fatalf("inspect scenes = %d", len(scenes))
	}

	// update_entity merge + delete_entity.
	if _, err := Apply(p2, []Op{
		{Op: "update_entity", Scene: "level1", ID: sc2.Entities[0].ID, Entity: []byte(`{"x":99}`)},
	}); err != nil {
		t.Fatal(err)
	}
	sc3, _ := p2.LoadScene("scenes/level1.json")
	if sc3.Entities[0].X != 99 {
		t.Fatalf("update_entity x = %v", sc3.Entities[0].X)
	}
	if _, err := Apply(p2, []Op{{Op: "delete_entity", Scene: "level1", ID: sc3.Entities[0].ID}}); err != nil {
		t.Fatal(err)
	}
	sc4, _ := p2.LoadScene("scenes/level1.json")
	if len(sc4.Entities) != 0 {
		t.Fatalf("delete_entity left %d entities", len(sc4.Entities))
	}

	// Unknown op errors cleanly.
	if _, err := Apply(p2, []Op{{Op: "explode"}}); err == nil {
		t.Fatal("expected unknown-op error")
	}
}
