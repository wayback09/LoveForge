# Editor guide

Run `loveforge` (welcome screen) or `loveforge <project-dir>`.

## Layout

- **Header** — New / Open / Save (`Ctrl+S`) / Scene settings / Export /
  Console toggle, project name and dirty indicator.
- **Toolbar** — Map / Events tabs, Undo/Redo, Play/Restart, Stop, and the
  active tool buttons.
- **Left panel** — *World* tab (scenes, layers with reorder/rename/lock/
  opacity, entities, triggers), *Tiles* tab (tileset palette, terrain/
  autotile selection, per-tile flags editor, collision values), *Objects*
  tab (entity templates with click-to-place and a template inspector —
  the GDevelop-style object/instance model), *Sprite* tab (spritesheet
  preview with grid/packed slicing, pivots, flips, animation clips with
  per-frame durations and frame events, and live playback preview), and *Assets* tab (project
  asset browser with filter and import). See
  [editor-research.md](editor-research.md) for how these map to GDevelop,
  Godot, and Construct.
- **Canvas** — fitted map view with pan (drag with Select tool on empty
  space, or middle/right-drag), zoom buttons / `+` / `-`, Fit, Grid toggle,
  Hitboxes overlay, Collision-paint overlay.
- **Inspector** (right) — scene / entity / trigger properties, custom
  variables, attached event sheets (filtered by scope), camera settings.
- **Console** (bottom, toggle in header) — editor log and streamed LÖVE
  stdout/stderr while playtesting.

Imported character packs (see `assetsgen/import_pack.py` in the agent guide)
appear as templates in the Objects tab, with thumbnails for click-to-place.
Select one to edit its packed slices, pivots, and clips in the Sprite tab.

## Tools

Select, Brush, Fill (bucket), Rect, Eraser, Pick (eyedropper), Stamp,
Trigger (drag a named rectangle). Painting a tile layer uses the selected
palette tile; the Collision layer paints cell codes (solid default).
Autotile paints through the selected terrain's bitmask rules (2x2 / 3x3).
Locked layers reject edits; hidden layers don't render. Tile layers render
through a cached SpriteBatch (one per layer, built once per scene).

## Playtesting & hot reload

**Play** (`F5`) saves, compiles events, and launches LÖVE; its output
streams into the console. While running, **Play** becomes **Restart**
(scene restart) and file saves hot-reload Lua modules via the reload
marker in `loveforge-state/`. That folder lives in LÖVE's per-OS save
directory, using the project identity from `conf.lua` `t.identity`
(new projects use the slug), so it works in fused exports launched from
any working directory. The debugger dump (`debug.json`) is written to
the same folder. **Stop** (`Shift+F5`) terminates the whole playtest
process group (including AppImage wrappers). **Play Scene**
previews the current scene without changing the project's start scene
(passes `LOVEFORGE_START_SCENE` to the runtime for that run only).
**Project** (header) opens project settings: name, window title/size,
scaling mode, background, default tile size, and start scene.

## Behaviors & lighting

Entity/template inspector **Behaviors** also offers `seek`, `emit`, and
`light`, alongside patrol/bob/spin/draggable/health_regen:

- `seek` — A* pathfinds to a target entity or tag at `speed` px/s,
  repathing every `period` seconds. Top-down oriented; faces its travel
  direction.
- `emit` — particle emitter: `speed` = particle speed, `amount` =
  particle lifetime (s), `period` = particles/sec rate.
- `light` — glow added over the scene: `distance` = radius (px),
  `amount` = intensity (0..1).

The scene inspector's **Lighting** section sets **Darkness** (0..0.95
black overlay); `light` entities glow through it.

## Shortcuts

`Ctrl+S` save · `Ctrl+Z` / `Ctrl+Shift+Z` / `Ctrl+Y` undo/redo ·
`Ctrl+N` new project · `Ctrl+O` open · `Ctrl+E` export · `F5` play ·
`Shift+F5` stop · `+`/`-` zoom · `Delete` delete selection.

## Dialogs

New Project (name, folder, template), New Scene (ID, name, size, tile
size — creates Ground/Decor/Collision/Foreground), Scene settings,
and Export (tabbed Windows/Linux/Android options with build log).
