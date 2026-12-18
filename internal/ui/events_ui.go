package ui

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/loveforge/loveforge/internal/compiler"
	"github.com/loveforge/loveforge/internal/project"
)

func (a *App) eventsWorkspace(c *ui.Context) {
	t := c.Theme()
	a.loadSheets()
	if a.sheet == nil && len(a.sheets) > 0 {
		a.loadSheet(a.sheets[0])
	}
	ui.Row(c).Grow(1).AlignItems(ui.Stretch).Gap(0).Children(func() {
		ui.Column(c).Width(210).FillHeight().Padding(8).Gap(6).Background(ui.RGB(24, 27, 41)).BorderWidth(0, 0, 0, 1).BorderColor(t.Border).Children(func() {
			section(c, "Event sheets")
			ui.Scroll(c).Grow(1).Children(func() {
				ui.Column(c).Gap(2).Children(func() {
					for _, rel := range a.sheets {
						id := project.SheetIDFromPath(rel)
						active := rel == a.sheetPath
						b := ui.Button(c, id).Label(rel).FillWidth().AlignItems(ui.Start)
						if active {
							b = b.Background(t.Accent).TextColor(t.AccentText)
						}
						if b.Clicked() {
							a.loadSheet(rel)
						}
					}
				})
			})
			ui.Row(c).Gap(4).Children(func() {
				if ui.PrimaryButton(c, "+ Sheet").Grow(1).Clicked() {
					a.newSheet()
				}
				if ui.Button(c, "Reload").Clicked() {
					a.loadSheets()
				}
			})
		})
		ui.Column(c).Grow(1).Padding(12).Gap(8).Children(func() {
			if a.sheet == nil {
				ui.Text(c, "Event sheets").Bold().FontSize(18)
				ui.Text(c, "Choose a sheet on the left, or create a new one. Sheets compile to deterministic, readable Lua in scripts/events/.").TextColor(t.TextMuted).Wrap()
				return
			}
			a.sheetHeader(c)
			ui.ScrollBoth(c).Grow(1).Children(func() {
				ui.Column(c).Gap(10).PaddingRight(10).Children(func() {
					a.blockList(c)
				})
			})
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Filter:").FontSize(11).TextColor(t.TextMuted)
				filter := a.sheetFilter
				ui.TextInput(c, &filter).Label("Filter blocks").Width(170).OnChange(func() { a.sheetFilter = filter })
				if ui.PrimaryButton(c, "+ Block").Clicked() {
					a.addBlock()
				}
				if ui.Button(c, "Validate").Clicked() {
					a.validateSheet()
				}
				if a.sheetMsg != "" {
					msgColor := t.Success
					if a.sheetMsgErr {
						msgColor = t.Danger
					}
					ui.Text(c, a.sheetMsg).FontSize(11).TextColor(msgColor)
				}
				ui.Spacer(c)
				if a.sheetDirty {
					ui.Text(c, "unsaved").FontSize(11).TextColor(ui.RGB(238, 202, 92))
				}
				if ui.Button(c, "Save sheet").Clicked() {
					a.saveSheet()
				}
			})
		})
	})
}

func (a *App) sheetHeader(c *ui.Context) {
	s := a.sheet
	t := c.Theme()
	ui.Column(c).Gap(4).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "Event sheet").Bold().FontSize(17)
			ui.Text(c, s.ID).FontSize(11).TextColor(t.TextMuted)
			ui.Spacer(c)
			ui.Text(c, a.sheetPath).FontSize(11).TextColor(t.TextMuted)
		})
		ui.Row(c).Gap(8).Children(func() {
			ui.Column(c).Grow(1).Children(func() {
				ui.Text(c, "Name").FontSize(11).TextColor(t.TextMuted)
				ui.TextInput(c, &s.Name).Label("Sheet name").OnChange(func() { a.sheetDirty = true })
			})
			ui.Column(c).Width(150).Children(func() {
				ui.Text(c, "Scope").FontSize(11).TextColor(t.TextMuted)
				ui.Select(c, &s.Scope, project.Scopes).Label("Scope").OnChange(func() { a.sheetDirty = true })
			})
		})
		ui.Column(c).Children(func() {
			ui.Text(c, "Description").FontSize(11).TextColor(t.TextMuted)
			ui.TextInput(c, &s.Description).Label("Description").OnChange(func() { a.sheetDirty = true })
		})
	})
}

func (a *App) blockList(c *ui.Context) {
	s := a.sheet
	needle := strings.ToLower(strings.TrimSpace(a.sheetFilter))
	for bi := range s.Blocks {
		b := &s.Blocks[bi]
		if needle != "" && !strings.Contains(strings.ToLower(b.Name+" "+b.ID+" "+b.Trigger.Type), needle) {
			continue
		}
		a.blockCard(c, bi, b, 0, &s.Blocks)
	}
	if len(s.Blocks) == 0 {
		ui.Text(c, "This sheet has no blocks yet. Add one to define a trigger, conditions and actions.").TextColor(c.Theme().TextMuted).Wrap()
	}
}

func (a *App) blockCard(c *ui.Context, index int, b *project.EventBlock, depth int, list *[]project.EventBlock) {
	t := c.Theme()
	ui.Column(c).FillWidth().Padding(10).Gap(8).Background(t.Surface).Border(1, t.Border).Radius(8).Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			if depth == 0 {
				ui.Textf(c, "Block %d", index+1).Bold()
			} else {
				ui.Text(c, "Sub-event").Bold()
			}
			ui.TextInput(c, &b.Name).Label("Block name").Width(170).OnChange(func() { a.sheetDirty = true })
			enabled := b.EnabledValue()
			ui.Toggle(c, &enabled, "Enabled").OnChange(func() {
				v := enabled
				b.Enabled = &v
				a.sheetDirty = true
			})
			if ui.Button(c, "↑").Disabled(index == 0).Clicked() {
				(*list)[index-1], (*list)[index] = (*list)[index], (*list)[index-1]
				a.sheetDirty = true
			}
			if ui.Button(c, "↓").Disabled(index == len(*list)-1).Clicked() {
				(*list)[index+1], (*list)[index] = (*list)[index], (*list)[index+1]
				a.sheetDirty = true
			}
			if ui.Button(c, "Copy").Label("Duplicate block").Clicked() {
				a.duplicateBlockIn(list, index)
			}
			if ui.Button(c, "Delete").Clicked() {
				*list = append((*list)[:index], (*list)[index+1:]...)
				a.sheetDirty = true
			}
		})
		if depth == 0 {
			ui.Row(c).Gap(6).AlignItems(ui.End).Children(func() {
				ui.Column(c).Grow(1).Children(func() {
					ui.Text(c, "Trigger").FontSize(11).TextColor(t.TextMuted)
					ui.Select(c, &b.Trigger.Type, project.TriggerKinds).Label("Trigger").Width(320).OnChange(func() { a.sheetDirty = true })
				})
				ui.Column(c).Width(92).Children(func() {
					ui.Text(c, "Logic").FontSize(11).TextColor(t.TextMuted)
					ui.Select(c, &b.Logic, []string{"all", "any"}).Label("Condition logic")
				})
			})
			a.triggerFields(c, &b.Trigger, b.ID)
		} else {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Runs only when the parent block passes.").FontSize(11).TextColor(t.TextMuted)
				ui.Spacer(c)
				ui.Column(c).Width(92).Children(func() {
					ui.Text(c, "Logic").FontSize(11).TextColor(t.TextMuted)
					ui.Select(c, &b.Logic, []string{"all", "any"}).Label("Condition logic")
				})
			})
		}
		ui.Divider(c)
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "Conditions").Bold().FontSize(12)
			ui.Spacer(c)
			if ui.Button(c, "+ Condition").Clicked() {
				b.Conditions = append(b.Conditions, project.Condition{Type: "compare_variable", Op: "eq", Value: project.Value{Type: "number", Number: 1}})
				a.sheetDirty = true
			}
		})
		for ci := range b.Conditions {
			a.conditionRow(c, b, ci)
		}
		ui.Divider(c)
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "Actions").Bold().FontSize(12)
			ui.Spacer(c)
			if ui.Button(c, "+ Action").Clicked() {
				b.Actions = append(b.Actions, project.Action{Type: "show_dialogue", Text: "Hello!", Seconds: 2})
				a.sheetDirty = true
			}
		})
		for ai := range b.Actions {
			a.actionRow(c, b, ai)
		}
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			if ui.Button(c, "+ Sub-event").Clicked() {
				a.addSubEvent(b)
			}
			ui.Text(c, "Sub-events inherit this block's trigger and conditions.").FontSize(11).TextColor(t.TextMuted)
		})
		if len(b.SubEvents) > 0 {
			ui.Column(c).Gap(8).PaddingLeft(16).Children(func() {
				for si := range b.SubEvents {
					a.blockCard(c, si, &b.SubEvents[si], depth+1, &b.SubEvents)
				}
			})
		}
	})
}

func (a *App) triggerFields(c *ui.Context, tr *project.EventTrigger, blockID string) {
	t := c.Theme()
	switch tr.Type {
	case "key_pressed", "key_released":
		ui.Column(c).Children(func() {
			ui.Text(c, "Key").FontSize(11).TextColor(t.TextMuted)
			ui.TextInput(c, &tr.Key).Label("Key").OnChange(func() { a.sheetDirty = true })
		})
	case "trigger_enter", "trigger_exit":
		opts := []string{""}
		if a.scene != nil {
			for _, tg := range a.scene.Triggers {
				opts = append(opts, tg.ID)
			}
		}
		if !contains(opts, tr.Trigger) {
			opts = append(opts, tr.Trigger)
		}
		ui.Column(c).Children(func() {
			ui.Text(c, "Trigger zone").FontSize(11).TextColor(t.TextMuted)
			ui.Select(c, &tr.Trigger, opts).Label("Trigger zone").OnChange(func() { a.sheetDirty = true })
		})
	case "signal":
		ui.Column(c).Children(func() {
			ui.Text(c, "Signal name").FontSize(11).TextColor(t.TextMuted)
			ui.TextInput(c, &tr.Signal).Label("Signal").OnChange(func() { a.sheetDirty = true })
		})
	case "collision_enter", "collision_exit":
		opts := a.entityOptions()
		if !contains(opts, tr.Other) {
			opts = append(opts, tr.Other)
		}
		ui.Column(c).Children(func() {
			ui.Text(c, "Other entity, name or tag").FontSize(11).TextColor(t.TextMuted)
			ui.Select(c, &tr.Other, opts).Label("Other entity").OnChange(func() { a.sheetDirty = true })
		})
	case "every_frame":
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "Every").FontSize(11).TextColor(t.TextMuted)
			ui.NumberInput(c, &tr.Seconds, 0, 3600, 0.05).Label("Seconds").Width(120).OnChange(func() { a.sheetDirty = true })
			ui.Text(c, "seconds (0 = every frame)").FontSize(11).TextColor(t.TextMuted)
		})
	}
	_ = blockID
}

func (a *App) conditionRow(c *ui.Context, b *project.EventBlock, i int) {
	t := c.Theme()
	cond := &b.Conditions[i]
	ui.Column(c).Padding(6).Gap(4).Background(ui.RGB(20, 23, 34)).Radius(5).Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Select(c, &cond.Type, project.ConditionKinds).Label("Condition").Width(170).OnChange(func() { a.sheetDirty = true })
			switch cond.Type {
			case "compare_variable":
				ui.TextInput(c, &cond.Variable).Label("Variable").Width(110).OnChange(func() { a.sheetDirty = true })
				ui.Select(c, &cond.Op, project.CompareOps).Label("Operator").Width(64).OnChange(func() { a.sheetDirty = true })
				ui.Spacer(c)
				a.valueEditor(c, &cond.Value, "value")
			case "key_down":
				ui.TextInput(c, &cond.Key).Label("Key").Width(130).OnChange(func() { a.sheetDirty = true })
			case "entity_overlaps":
				ui.Spacer(c)
				a.entityField(c, "Entity", &cond.Entity)
				a.entityField(c, "Other", &cond.Other)
			case "entity_on_ground", "entity_alive":
				ui.Spacer(c)
				a.entityField(c, "Entity", &cond.Entity)
			case "distance_less":
				ui.Spacer(c)
				a.entityField(c, "Entity", &cond.Entity)
				a.entityField(c, "Other", &cond.Other)
				ui.NumberInput(c, &cond.Distance, 0, 10000, 1).Label("Distance").Width(112).OnChange(func() { a.sheetDirty = true })
			case "chance":
				ui.Spacer(c)
				ui.NumberInput(c, &cond.Percent, 0, 100, 1).Label("Percent").Width(112).OnChange(func() { a.sheetDirty = true })
			case "has_property":
				ui.Spacer(c)
				a.entityField(c, "Entity", &cond.Entity)
				ui.TextInput(c, &cond.Variable).Label("Property").Width(120).OnChange(func() { a.sheetDirty = true })
			}
			if ui.Button(c, "x").Width(26).Clicked() {
				b.Conditions = append(b.Conditions[:i], b.Conditions[i+1:]...)
				a.sheetDirty = true
			}
		})
	})
	_ = t
}

func (a *App) actionRow(c *ui.Context, b *project.EventBlock, i int) {
	t := c.Theme()
	act := &b.Actions[i]
	ui.Column(c).Padding(6).Gap(4).Background(ui.RGB(20, 23, 34)).Radius(5).Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
			ui.Select(c, &act.Type, project.ActionKinds).Label("Action").Width(170).OnChange(func() { a.sheetDirty = true })
			switch act.Type {
			case "move_entity":
				a.entityField(c, "Entity", &act.Entity)
				ui.NumberInput(c, &act.DX, -10000, 10000, 1).Label("dx").Width(112).OnChange(func() { a.sheetDirty = true })
				ui.NumberInput(c, &act.DY, -10000, 10000, 1).Label("dy").Width(112).OnChange(func() { a.sheetDirty = true })
			case "set_velocity":
				a.entityField(c, "Entity", &act.Entity)
				ui.NumberInput(c, &act.VX, -10000, 10000, 1).Label("vx").Width(112).OnChange(func() { a.sheetDirty = true })
				ui.NumberInput(c, &act.VY, -10000, 10000, 1).Label("vy").Width(112).OnChange(func() { a.sheetDirty = true })
			case "play_animation":
				a.entityField(c, "Entity", &act.Entity)
				ui.TextInput(c, &act.Animation).Label("Animation").Width(120).OnChange(func() { a.sheetDirty = true })
			case "play_sound":
				ui.TextInput(c, &act.Path).Label("Sound").Width(210).OnChange(func() { a.sheetDirty = true })
				ui.NumberInput(c, &act.Volume, 0, 1, 0.05).Label("Volume").Width(112).OnChange(func() { a.sheetDirty = true })
				ui.Toggle(c, &act.Loop, "Loop").OnChange(func() { a.sheetDirty = true })
				ui.Toggle(c, &act.Stream, "Stream").Label("Stream audio (music)").OnChange(func() { a.sheetDirty = true })
			case "set_variable":
				ui.TextInput(c, &act.Variable).Label("Variable").Width(110).OnChange(func() { a.sheetDirty = true })
				ui.Select(c, &act.Op, project.AssignOps).Label("Operation").Width(84).OnChange(func() { a.sheetDirty = true })
				a.valueEditor(c, &act.Value, "value")
			case "change_scene":
				opts := append([]string(nil), a.scenes...)
				if !contains(opts, act.Scene) {
					opts = append(opts, act.Scene)
				}
				ui.Select(c, &act.Scene, opts).Label("Scene").Width(210).OnChange(func() { a.sheetDirty = true })
			case "show_dialogue":
				ui.TextInput(c, &act.Speaker).Label("Speaker").Width(120).OnChange(func() { a.sheetDirty = true })
				ui.TextInput(c, &act.Text).Label("Text").Width(230).OnChange(func() { a.sheetDirty = true })
				ui.NumberInput(c, &act.Seconds, 0, 120, 0.5).Label("Seconds").Width(112).OnChange(func() { a.sheetDirty = true })
			case "spawn_entity":
				opts := a.prefabOptions()
				if !contains(opts, act.Prefab) {
					opts = append(opts, act.Prefab)
				}
				ui.Select(c, &act.Prefab, opts).Label("Prefab").Width(150).OnChange(func() { a.sheetDirty = true })
				ui.NumberInput(c, &act.X, -10000, 10000, 1).Label("x").Width(112).OnChange(func() { a.sheetDirty = true })
				ui.NumberInput(c, &act.Y, -10000, 10000, 1).Label("y").Width(112).OnChange(func() { a.sheetDirty = true })
			case "destroy_entity", "camera_follow":
				a.entityField(c, "Entity", &act.Entity)
			case "emit_signal":
				ui.TextInput(c, &act.Signal).Label("Signal").Width(180).OnChange(func() { a.sheetDirty = true })
			case "camera_shake":
				ui.NumberInput(c, &act.Intensity, 0, 100, 0.5).Label("Intensity").Width(116).OnChange(func() { a.sheetDirty = true })
				ui.NumberInput(c, &act.Duration, 0, 60, 0.1).Label("Duration").Width(116).OnChange(func() { a.sheetDirty = true })
			case "set_gravity_scale":
				a.entityField(c, "Entity", &act.Entity)
				ui.NumberInput(c, &act.Scale, 0, 20, 0.1).Label("Scale").Width(116).OnChange(func() { a.sheetDirty = true })
			case "log":
				ui.TextInput(c, &act.Message).Label("Message").Width(300).OnChange(func() { a.sheetDirty = true })
			}
			if ui.Button(c, "x").Width(26).Clicked() {
				b.Actions = append(b.Actions[:i], b.Actions[i+1:]...)
				a.sheetDirty = true
			}
		})
	})
	_ = t
}

func (a *App) valueEditor(c *ui.Context, v *project.Value, label string) {
	t := c.Theme()
	if v.Type == "" {
		v.Type = "number"
	}
	ui.Select(c, &v.Type, project.ValueTypes).Label(label + " type").Width(120).OnChange(func() { a.sheetDirty = true })
	switch v.Type {
	case "number":
		ui.NumberInput(c, &v.Number, -1e9, 1e9, 1).Label(label).Width(116).OnChange(func() { a.sheetDirty = true })
	case "string":
		ui.TextInput(c, &v.String).Label(label).Width(160).OnChange(func() { a.sheetDirty = true })
	case "bool":
		ui.Checkbox(c, &v.Bool, "").Label(label).OnChange(func() { a.sheetDirty = true })
	case "variable":
		ui.TextInput(c, &v.Name).Label("Variable name").Width(140).OnChange(func() { a.sheetDirty = true })
	case "entity_property":
		ui.TextInput(c, &v.Entity).Label("Entity").Width(110).OnChange(func() { a.sheetDirty = true })
		ui.TextInput(c, &v.Name).Label("Property").Width(120).OnChange(func() { a.sheetDirty = true })
	case "random":
		ui.NumberInput(c, &v.Min, -1e9, 1e9, 1).Label("Min").Width(112).OnChange(func() { a.sheetDirty = true })
		ui.NumberInput(c, &v.Max, -1e9, 1e9, 1).Label("Max").Width(112).OnChange(func() { a.sheetDirty = true })
	}
	_ = t
}

func (a *App) entityField(c *ui.Context, label string, value *string) {
	opts := a.entityOptions()
	if !contains(opts, *value) {
		opts = append(opts, *value)
	}
	ui.Select(c, value, opts).Label(label).Width(130).OnChange(func() { a.sheetDirty = true })
}

func (a *App) entityOptions() []string {
	out := []string{"", "*", "self"}
	seen := map[string]bool{"": true, "*": true, "self": true}
	if a.scene != nil {
		for _, e := range a.scene.Entities {
			if !seen[e.ID] {
				seen[e.ID] = true
				out = append(out, e.ID)
			}
			for _, tag := range e.Tags {
				if !seen[tag] {
					seen[tag] = true
					out = append(out, tag)
				}
			}
		}
	}
	return out
}

func (a *App) prefabOptions() []string {
	out := []string{""}
	if a.proj != nil {
		for _, e := range a.proj.Templates {
			out = append(out, e.ID)
		}
	}
	return out
}

// duplicateBlock deep-copies the block at index (via JSON round-trip so
// nested conditions/actions/values are independent) and inserts the copy
// right after it with a fresh ID.
func (a *App) duplicateBlockIn(list *[]project.EventBlock, index int) {
	if list == nil || index < 0 || index >= len(*list) {
		return
	}
	b, err := json.Marshal((*list)[index])
	if err != nil {
		a.errorf("duplicate block: %v", err)
		return
	}
	var cp project.EventBlock
	if err := json.Unmarshal(b, &cp); err != nil {
		a.errorf("duplicate block: %v", err)
		return
	}
	ids := map[string]bool{}
	var collect func(bl []project.EventBlock)
	collect = func(bl []project.EventBlock) {
		for _, x := range bl {
			ids[x.ID] = true
			collect(x.SubEvents)
		}
	}
	if a.sheet != nil {
		collect(a.sheet.Blocks)
	}
	base := cp.ID
	if base == "" {
		base = "block"
	}
	cp.ID = base + "-copy"
	for n := 2; ids[cp.ID]; n++ {
		cp.ID = fmt.Sprintf("%s-copy-%d", base, n)
	}
	cp.Name = strings.TrimSpace(cp.Name + " copy")
	blocks := append([]project.EventBlock{}, (*list)[:index+1]...)
	blocks = append(blocks, cp)
	blocks = append(blocks, (*list)[index+1:]...)
	*list = blocks
	a.sheetDirty = true
}

// addSubEvent appends a nested block inheriting the parent's trigger.
func (a *App) addSubEvent(parent *project.EventBlock) {
	ids := map[string]bool{}
	var collect func(bl []project.EventBlock)
	collect = func(bl []project.EventBlock) {
		for _, x := range bl {
			ids[x.ID] = true
			collect(x.SubEvents)
		}
	}
	if a.sheet != nil {
		collect(a.sheet.Blocks)
	}
	id := parent.ID + "-sub"
	for n := 2; ids[id]; n++ {
		id = fmt.Sprintf("%s-sub-%d", parent.ID, n)
	}
	parent.SubEvents = append(parent.SubEvents, project.EventBlock{
		ID:      id,
		Name:    "Sub-event",
		Actions: []project.Action{{Type: "log", Message: "sub-event ran"}},
	})
	a.sheetDirty = true
}

func (a *App) addBlock() {
	if a.sheet == nil {
		return
	}
	ids := map[string]bool{}
	for _, b := range a.sheet.Blocks {
		ids[b.ID] = true
	}
	id := "block"
	for i := 1; ; i++ {
		id = fmt.Sprintf("block-%d", i)
		if !ids[id] {
			break
		}
	}
	a.sheet.Blocks = append(a.sheet.Blocks, project.EventBlock{
		ID:      id,
		Name:    "New block",
		Trigger: project.EventTrigger{Type: "scene_start"},
		Logic:   "all",
		Actions: []project.Action{{Type: "show_dialogue", Text: "Hello!", Seconds: 2}},
	})
	a.sheetDirty = true
}

func (a *App) validateSheet() {
	if a.sheet == nil || a.proj == nil {
		return
	}
	sheets, err := a.proj.ListSheets()
	if err != nil {
		a.errorf("%v", err)
		msg := err.Error()
		if r := []rune(msg); len(r) > 90 {
			msg = string(r[:90])
		}
		a.sheetMsg = msg
		a.sheetMsgErr = true
		return
	}
	var errs []string
	for _, rel := range sheets {
		s, err := a.proj.LoadSheet(rel)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", rel, err))
			continue
		}
		if err := compiler.ValidateSheet(s, a.proj); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", rel, err))
		}
	}
	if len(errs) > 0 {
		a.errorf("%s", strings.Join(errs, "; "))
		msg := errs[0]
		if r := []rune(msg); len(r) > 90 {
			msg = string(r[:90])
		}
		a.sheetMsg = msg
		a.sheetMsgErr = true
		return
	}
	a.sheetMsg = "All sheets valid ✓"
	a.sheetMsgErr = false
	a.logf("Event sheets validated")
}

// numeric is used by the compiler test helpers and dialog summaries.
func numeric(s string) (float64, bool) {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return v, err == nil
}
