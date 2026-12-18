# Event sheets

Event sheets are the no-code scripting layer. You edit them in the editor's
**Events** tab (or by hand as JSON); the Go compiler in `internal/compiler`
transpiles them deterministically to readable Lua on every save:

```
events/<id>.json   →   scripts/events/<id>.lua   (exposes M.handlers)
```

Schema: `schemas/event.schema.json`.

## Structure

- `id`, `name`, `scope` — `scene` (attached to a scene), `entity`
  (attached to an entity/template), or `global` (always runs).
- `variables` — sheet-local initial values.
- `blocks[]` — each has a `trigger`, optional `conditions` (combined with
  `logic: all|any`), and `actions`. `enabled: false` compiles to nothing.

## Triggers

`scene_start`, `every_frame`, `key_pressed` / `key_released` (`key`),
`trigger_enter` / `trigger_exit` (`trigger` zone), `signal` (`signal`
name), `collision_enter` / `collision_exit` (`other` entity/tag).

## Conditions

`compare_variable` (`variable`, `op` eq/ne/lt/le/gt/ge, `value`),
`key_down`, `entity_overlaps`, `entity_on_ground`, `distance_less`,
`chance` (`percent`), `entity_alive`, `has_property`.

## Actions

`move_entity`, `set_velocity`, `play_animation`, `play_sound` (`path`,
`volume`, `loop`, `stream`), `set_variable` (`op` set/add/sub/mul/div),
`change_scene`, `show_dialogue` (`speaker`, `text`), `spawn_entity`
(`prefab`, `x`, `y`), `destroy_entity`, `emit_signal`, `camera_follow`,
`camera_shake`, `set_gravity_scale`, `restart_scene`, `log`.
`play_sound` with `stream: true` streams the file (long music) instead of
decoding it fully; the default (`false`) suits short sound effects.

## Values

`value` is a small expression: `{type: "number"|"string"|"bool"}` literal,
`{type: "variable", name}`, `{type: "entity_property", entity, name}`
(`entity: "self"` for the current entity), or
`{type: "random", min, max}`.

## Sub-events

Any block can contain **sub-events** (`subEvents`, nestable): they run only
when the parent block's trigger and conditions pass, then evaluate their
own conditions before their actions. Their trigger is inherited from the
parent (a sub-event's own trigger value is ignored) — use them to avoid
repeating the parent conditions. In the editor, **+ Sub-event** on a block
adds one; drag-free reorder/duplicate/delete work at every nesting level.
The compiler emits nested `if (conditions) then ... end` blocks.

## Workflow

1. Attach sheets: scene inspector lists `scene`-scope sheets; entity
   inspector lists `entity`-scope sheets.
2. **Save sheet** (or `loveforge compile <dir>`) regenerates Lua.
3. While playtesting, the editor watcher + runtime hot-reload
   (`loveforge-state/reload.json` in the save directory) swaps compiled
   modules in place; *Restart Scene* re-runs `scene_start` handlers.
