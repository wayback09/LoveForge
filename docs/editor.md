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
Locked layers reject edits; hidden layers don't render.

## Playtesting & hot reload

**Play** (`F5`) saves, compiles events, and launches LÖVE; its output
streams into the console. While running, **Play** becomes **Restart**
(scene restart) and file saves hot-reload Lua modules via
`loveforge-state/reload.json`. **Stop** (`Shift+F5`) terminates the whole
playtest process group (including AppImage wrappers). **Play Scene**
previews the current scene without changing the project's start scene
(passes `LOVEFORGE_START_SCENE` to the runtime for that run only).
**Project** (header) opens project settings: name, window title/size,
scaling mode, background, default tile size, and start scene.

## Shortcuts

`Ctrl+S` save · `Ctrl+Z` / `Ctrl+Shift+Z` / `Ctrl+Y` undo/redo ·
`Ctrl+N` new project · `Ctrl+O` open · `Ctrl+E` export · `F5` play ·
`Shift+F5` stop · `+`/`-` zoom · `Delete` delete selection.

## Dialogs

New Project (name, folder, template), New Scene (ID, name, size, tile
size — creates Ground/Decor/Collision/Foreground), Scene settings,
and Export (tabbed Windows/Linux/Android options with build log).
