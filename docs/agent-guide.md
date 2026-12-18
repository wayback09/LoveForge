# Agent guide: using LoveForge without the GUI

LoveForge projects are plain JSON + Lua, and the editor is backed by the
same validated writers the CLI uses. Agents should **prefer the headless
ops interface** over driving the GUI: it is deterministic, atomic per
file, and validates as it writes.

## The loop

```sh
loveforge inspect mygame                 # JSON state dump
cat ops.json | loveforge apply mygame -   # batch of ops (stdin)
loveforge apply mygame -file ops.json     # …or from a file
loveforge validate mygame                 # full check
loveforge compile mygame                  # event sheets → Lua
loveforge play mygame                     # GUI playtest (needs display)
loveforge export mygame -target love      # headless .love build
```

`inspect` prints one JSON object: project meta, display, variables,
templates, per-scene layers/entities/triggers/events, and sheets with
block summaries. Always inspect before planning edits.

`apply` accepts a JSON array, or `{"ops":[...]}`. It prints
`{"ok":true,"applied":[...op names...]}` on success and a JSON
`{"ok":false,...}` plus the error on stderr (exit 1) on failure. Ops are
applied in order; files are written atomically (a failing op stops the
batch, already-applied ops in earlier files stay applied — re-running the
remaining ops is safe, and most ops are idempotent or uniqueness-guarded).

## Ops reference

Coordinates are scene pixels; painting uses tile coordinates. Scene refs
accept an ID (`"level1"`) or path (`"scenes/level1.json"`).

| op | fields | notes |
|---|---|---|
| `set_project` | `name?`, `tileSize?`, `display?`, `startScene?` | display is a full object |
| `add_scene` | `id`, `name?`, `width?`, `height?`, `tileSize?` | Ground/Decor/Collision/Foreground layers |
| `add_entity` | `scene`, `template?`, `id?`, `name?`, `x/y/w/h?`, `kind?`, `preset?`, `behaviors?`, `tags?` | clones template; ID auto-uniqued |
| `update_entity` | `scene`, `id`, `entity` (partial JSON object, merged) | e.g. `{"entity":{"x":99,"preset":{"type":"platformer"}}}` |
| `delete_entity` | `scene`, `id` | |
| `add_trigger` | `scene`, `id?`, `name?`, `x/y/w/h?`, `event?`, `once?` | |
| `delete_trigger` | `scene`, `id` | |
| `paint` | `scene`, `layer` (ID), `px`, `py`, `value` | collision codes 0–4 |
| `paint_rect` | `scene`, `layer`, `x0,y0,x1,y1`, `value` | clipped to bounds |
| `add_layer` | `scene`, `layerKind?` (`tile`/`collision`), `name?` | ID from name slug |
| `delete_layer` | `scene`, `layer` (ID) | |
| `set_layer` | `scene`, `layer`, `name?/visible?/locked?/opacity?` | |
| `set_var` | `key`, `varValue`, `scene?` (omit = project var) | `varValue` is any JSON |
| `attach_sheet` / `detach_sheet` | `scene`, `sheet` (ID) | scene-scope sheets |
| `attach_entity_sheet` | `scene`, `id` (entity), `sheet` | entity-scope sheets |
| `create_sheet` | `id`, `name?`, `scope?`, `blocks[]` | full block objects (see event schema) |
| `add_block` | `sheet`, `block` (must include `trigger`) | |
| `delete_block` | `sheet`, `blockId` | |

Full field shapes: `schemas/project.schema.json`,
`schemas/scene.schema.json`, `schemas/tileset.schema.json`,
`schemas/event.schema.json`. Event block/condition/action/value shapes are
enumerated in `docs/events.md`.

Example:

```json
[
  {"op":"set_var","key":"coins","varValue":0},
  {"op":"add_entity","scene":"level1","template":"slime","x":128,"y":64},
  {"op":"paint_rect","scene":"level1","layer":"collision","x0":0,"y0":10,"x1":19,"y1":10,"value":1}
]
```

## Importing a character pack (headless)

`assetsgen/import_pack.py` (requires Pillow) turns a downloaded sprite
pack into per-character atlases + entity templates in a project:

```sh
python3 assetsgen/import_pack.py <pack-dir> <project-dir> [--cell 144]
# e.g. with a locally extracted Craftpix pirate pack:
python3 assetsgen/import_pack.py /path/to/pirate-pack ~/mygame
```

Expected input: one folder per character containing
`PNG/PNG Sequences/<Direction> - <Action>/<Direction> - <Action>_NNN.png`
frames of uniform size (Craftpix pirate pack e.g. 840x720 — Pirate Zombie /
Pirate Leader / Squidman; Front/Back/Left/Right × Idle/Walking/Running/
Attacking/Hurt/Dying).

It trims transparent borders, bottom-center aligns frames into uniform
cells (default 144), and packs one atlas per character to
`<project>/assets/sprites/<slug>.png`. In `project.json` it adds or
replaces a template per character: slug `id` and `name` from the folder,
`kind: enemy`, `tags: [enemy]`, a `patrol` behavior (boss-sized body and
slower patrol for `leader`/`boss` slugs), packed `slices` (pivot
0.5, 1.0), and clips `idle_*`/`walk_*`/`run_*` (down/up/left/right),
one-shot `attack_*` with an `attack_hit` event at frame 3, `hurt_*`,
`dying`, plus a `jump` alias.

Then validate and place instances:

```sh
loveforge validate <project>
```

Place via the editor Objects tab (Place) or headless `apply` with
`add_entity` and `"template": "<slug>"`. Patrol plays the `walk_*` clips
for its facing direction.

License caution: pack art is **not** in the LoveForge repo; the script only
generates atlases into your project. Read the pack's `license.txt` (check
the Craftpix license) before redistributing any atlases.

## Playtesting headlessly

For screenshots/log assertions without a human:

```sh
cd mygame
LOVEFORGE_DEV=1 timeout -s TERM 6s stdbuf -oL -eL love .   # logs + debug dump
# debug dump is in LÖVE's save dir, not the project (Linux example):
cat ~/.local/share/love/<identity>/loveforge-state/debug.json  # fps, scene, vars, entities (2 Hz)
```

The identity is `t.identity` from `conf.lua`, falling back to the project
slug for new projects; the reload marker and debugger dump both live in
`loveforge-state/` under that save directory, so fused exports work from
any working directory.

Notes:
- Run `love .` **from inside the project dir** — `main.lua` resolves the
  runtime via a relative `package.path`, so `love /abs/path` from another
  cwd fails to find `src.game`.
- While the editor playtest is running, external file edits hot-reload
  (the editor watcher notifies the runtime). But do not edit project
  files by hand while the editor holds unsaved changes — the editor will
  overwrite them on its next save. Prefer: close editor → `apply` →
  reopen, or save in the editor first, then let `apply` run, then reload
  the scene in the editor.
- The editor GUI itself has no IPC/control channel (by design — the file
  format is the API). GUI automation via X11 (`xdotool` + screenshots)
  works but coordinates are fragile across window sizes; button *labels*
  are stable (icon buttons carry full names in their tooltips/accessible
  labels, e.g. `▶` = “Play / hot restart”, `⚙` = “Project settings”).

## GUI landmarks (for screenshot-driven agents)

- Header: New / Open / Save / Scene / ⚙ Project / Export / Dbg / Console
- Toolbar: Map · Events · ↩ Undo · ↪ Redo · ▶ Play · ■ Stop · ▷ Play Scene ·
  tools ↖ Select ✎ Brush Fill ▢ Rect ⌫ Erase Pick Stamp ▭ Trigger
- Left tabs: World · Tiles · Objects · Sprite · Assets
- Shortcuts: `Ctrl+S` save, `Ctrl+Z/Y` undo/redo, `Ctrl+N/O/E`, `F5` play,
  `Shift+F5` stop, `Delete` delete selection, `+`/`-` zoom

## Safety rules

1. `inspect` before `apply`; `validate` after.
2. Never edit `scripts/events/*.lua` (generated) — edit `events/*.json`
   via `create_sheet`/`add_block` or by hand + `compile`.
3. Passwords/secrets never go in project files (Android signing env vars
   only — see `docs/exporting.md`).
4. `dist/`, `.loveforge/`, `loveforge-state/` are tool-owned; leave them.

For CI and agents, prefer the headless `loveforge-cli` binary
(`go build ./cmd/loveforge-cli`): it has no GUI dependencies, needs no
display, and cross-compiles to any OS with `CGO_ENABLED=0`.
