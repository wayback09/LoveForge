# Project formats

Canonical JSON Schemas live in `schemas/`:

| File | Schema |
|---|---|
| `project.json` | `schemas/project.schema.json` |
| `scenes/<id>.json` | `schemas/scene.schema.json` |
| `tilesets/<id>.json` | `schemas/tileset.schema.json` |
| `events/<id>.json` | `schemas/event.schema.json` |

Rules common to all files: format version `1`, forward-slash relative
paths, atomic writes (temp file + rename), and validation on load/save via
`internal/project`. Run `loveforge validate <dir>` for a full check.

## project.json

- `format`, `name`, `slug` (kebab-case, used for export file names),
  `version`, `engine: {love: "11.5", runtime: "1.0"}`.
- `display`: virtual resolution, scaling `mode`
  (`integer` | `stretch` | `pixel-perfect`), `background` (`#rrggbb`),
  `resizable`, `fullscreen`, `vsync`.
- `tileSize` (default for new scenes), `startScene` (`scenes/<id>.json`).
- `input`: action → LÖVE key constants (defaults provided when omitted).
- `variables`: project-wide variables for event sheets.
- `entityTemplates[]`: reusable prefabs (`id`, `name`, `kind`, `w`, `h`,
  optional `sprite`, `preset`, `properties`, `events`, `tags`).
- `export`: optional machine-local build inputs (Windows/Linux/Android).
  **Passwords are never stored here.**

Sprites reference a spritesheet with `frameWidth`/`frameHeight`, optional
`margin`/`spacing`, a grid `pivotX`/`pivotY` anchor (fractions 0..1), and
`flipX`/`flipY`. Setting `slices` (named `x/y/w/h` rectangles with optional
pivots) switches to packed mode: animation frame indices then address
slices instead of grid cells. Named `animations` clips hold `frames`
(1-based), `fps`, `loop`, optional per-frame `frameDurations` (seconds),
and `events` (frame position → signal name, fired at runtime).
Movement presets: `top_down_rpg` (`eightWay`, `speed`, `accel`, `friction`)
and `platformer` (`gravity`, `jumpSpeed`, `coyoteTime`, `jumpBuffer`,
`maxFall`, `gravityScale`), or `none`.

## scenes/<id>.json

- `size` in tiles, `tileSize`, `background`, scene `variables`, optional
  `darkness` (0..0.95 black overlay; `light` behaviors glow through it).
- `layers[]` in draw order (later on top). Standard scenes contain
  **Ground**, **Decor**, **Collision**, **Foreground**:
  - `type: "tile"` → `data` is row-major 1-based tile IDs (0 = empty),
    `tileset` references a tileset ID.
  - `type: "collision"` → `data` codes: `0` empty, `1` solid, `2` one-way,
    `3` hazard, `4` reserved/trigger.
  - `visible`, `locked`, `opacity` (0–1).
- `triggers[]`: named rectangles in scene pixels (`event` signal name,
  `once`, `enabled`).
- `entities[]`: instances of templates or standalone (`x`/`y`/`w`/`h` in
  pixels, `sprite`, `preset`, `behaviors[]`, `properties`, `events`, `tags`).
  A behavior has `type` plus `speed`/`amount`/`distance`/`period`; the
  `seek` behavior also takes `target` (entity ID or tag to chase).
- `events[]`: scene-scope sheet IDs. `camera`: `follow` entity/tag,
  `smooth`, `clamp`, `zoom`.

## tilesets/<id>.json

Uniform grid image: `tileWidth`/`tileHeight`, `columns`, `tileCount`,
optional `margin`/`spacing`. Tile IDs are 1-based row-major.
`tiles[]` adds per-tile `solid` / `oneWay` / `hazard` / `trigger` flags.
`terrains[]` define autotiling: `mode` `2x2` (mask N=1,E=2,S=4,W=8) or
`3x3` (N=1,NE=2,E=4,SE=8,S=16,SW=32,W=64,NW=128), membership `tiles[]`,
and `rules` mapping mask → tile ID with a `default`/`tiles[0]` fallback.

## events/<id>.json

See [events.md](events.md). The compiler writes
`scripts/events/<id>.lua` exposing `M.handlers`; never edit generated Lua.
