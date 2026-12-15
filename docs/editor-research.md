# Editor research: GDevelop, Godot, Construct, Tiled

Findings from the GDevelop wiki, Godot 2D/TileMap docs, and Construct 3
manuals (Dec 2026), mapped against LoveForge. Status key:
**Have** = shipped before this pass · **Now** = implemented in this pass ·
**Roadmap** = documented, not yet built.

## GDevelop (primary inspiration)

### Scene Editor
- **Objects panel** (right): lists every object *type* in the scene; “+”
  opens a New Object dialog (ready-made from Asset Store or from scratch,
  typed: Sprite, Tiled Sprite, Text, particles…). An object is a blueprint;
  placed copies are *instances* with per-instance overrides.
  → LoveForge: **Now** — Objects tab lists entity templates, “+ Object”
  creates one, its inspector edits name/kind/size/preset/sprite, and
  *Place* arms click-to-place on the canvas (the Object→Instance model we
  already had in `entityTemplates` + scene entities, now with an editor).
- **Instance Properties panel** (left): position, size, rotation, layer,
  animation, lock states (3-state), “reset to object values”, hide-at-start.
  → **Have** (position/size/preset/tags/variables/sheets, “Customize in
  this scene” = reset-to-object inverse). Roadmap: per-instance lock,
  hide-at-start (runtime `visible` flag), animation picker.
- **Instances panel**: flat list of placed instances with position/layer.
  → **Have** (Entities list in World tab, click-to-select).
- **Layers panel**: visibility toggles, rename, drag-to-reorder, effects,
  per-layer camera, time scale.
  → **Have** visibility; **Now** rename, reorder (↑/↓), lock, opacity.
  Roadmap: effects (shaders), per-layer time scale/camera.
- **Object Groups**: named groups referenced as one target in events.
  → **Have**-equivalent: entity `tags` serve this role in conditions/actions.
  Roadmap: first-class groups panel.

### Events Editor
- Event rows: conditions (AND) + actions; **sub-events** inherit parent
  conditions; **comment** blocks; groups; ForEach/Repeat/While; disabled
  events struck through; right-click: copy/paste/duplicate/toggle/analyse.
  → **Have** blocks with trigger/conditions/actions, enable toggle,
  ↑/↓ reorder, delete. **Now**: Duplicate block, **sub-events**
  (nested blocks inheriting the parent trigger/conditions; compiler +
  runtime + UI, recursively validated). Roadmap: comments, ForEach/Repeat,
  analyse.
- Pickers (“add condition/action” dialogs listing types with search and
  object context).
  → **Have** inline type dropdowns. Roadmap: searchable picker dialogs.

### Behaviors
- 100+ composable pre-built behaviors (Platformer, Top-Down movement,
  Physics, Pathfinding, Health, Draggable…), each with own properties,
  attachable to any object; custom behaviors possible.
  → **Have** `preset` (none/top_down_rpg/platformer) as the behavior slot.
  **Now**: behaviors list on entities/templates (`patrol`, `bob`, `spin`,
  `draggable`, `health_regen`) with a shared inspector editor, executed
  by the runtime after the preset. Roadmap: physics circle, follow-path.

### Tilemap object
- Tileset/atlas setup, tile size validation, per-tile hitboxes by clicking
  tiles, painting tools (brush/rect/bucket/picker/erase/flip).
  → **Have** tools + autotile. **Now**: tileset flag editor (name +
  solid/one-way/hazard/trigger per selected tile, saved to the tileset).
  Roadmap: flip/rotate paint, multi-tile stamp patterns from selection.

### Preview / Debugger
- Preview buttons: play, play-from-scene, remote preview; debugger with
  object inspector and variables watch.
  → **Have** Play/Restart/Stop + hot reload. **Now**: Play Scene
  (preview current scene without changing the project start scene) and a
  **Debugger panel** streaming live vars/entities/fps/scene from the
  runtime (`loveforge-state/debug.json`, written while `LOVEFORGE_DEV=1`).
  Roadmap: remote/mobile preview, variable watch/breakpoints.

### Project Manager
- Project settings: name, window size, orientations, resources.
  → **Now**: Project dialog (name, title, resolution, scaling mode,
  background, default tile size, start scene).

## Godot (4.x) 2D editor
- **Scene tree dock** + inspector; drag-drop from FileSystem dock into the
  viewport; multiple open scenes as tabs; 2D viewport rulers/zoom/snap.
  → **Have** World panel (scenes/layers/entities) + inspector. **Now**:
  Assets tab (FileSystem-style browser + import), snap toggle for entity
  dragging. Roadmap: open-scene tabs, drag-and-drop asset placement,
  rulers.
- **TileMapLayer per layer-node**, TileSet editor with per-tile collision
  shapes/flags, paint modes (paint/line/rect/pick with Ctrl/Shift),
  multi-tile selection stamping, alternatives.
  → **Have** per-layer tilemaps + tools; **Now** flag editor. Roadmap:
  selection-rectangle copy/paste of tiles, multi-tile patterns.
- **Play scene / remote debug deploy**.
  → **Now** Play Scene (above).

## Construct 3
- **Layout View**: layers bar (lock/hide/sub-layers/global layers),
  Z-order bar, Properties bar (multi-select editing), double-click empty
  space to insert object, Ctrl+drag clone, Tab-cycle overlapping selects.
  → **Have** layers list + inspector. **Now**: multi-select instances —
  box-select marquee on the canvas, Shift/Cmd-click in the Entities list,
  group dragging, and a bulk inspector (preset apply-all, duplicate-all,
  delete-all). Roadmap: clone-drag (Ctrl+drag), overlapping-cycle select
  (Tab), global/UILayer handling, Z-order per entity.
- **Tilemap Bar**: auto-tiling brushes (16/47-tile), runtime autotiling.
  → **Have** 2x2/3x3 autotile terrains in editor. Roadmap: runtime
  autotile action.

## Tiled (reference for tile workflows)
- Tools: stamp brush from selection, bucket, eraser, eyedropper, rectangle,
  ellipse, line, tile flip/rotate, offset/fill commands, minimap.
  → **Have** most painting tools. Roadmap: ellipse/line tools, selection
  stamp, minimap.

## This pass (implemented)
1. Layers: reorder ↑/↓ (undoable), rename, lock toggle, opacity.
2. Tileset editor: per-tile name + solid/one-way/hazard/trigger flags.
3. Objects tab: template list, create template, template inspector
   (kind/size/preset/sprite), click-to-place instances.
4. Play Scene (preview current scene via `LOVEFORGE_START_SCENE`).
5. Project settings dialog.
6. Events: duplicate block, block filter text.
7. Snap toggle for entity dragging (tile-snap vs free pixel).
8. Assets tab: project asset browser with filter + import.
9. Sub-events (schema/compiler/runtime/UI) and Duplicate block.
10. Behaviors (patrol/bob/spin/draggable/health_regen) on entities and
    templates, with inspector editors.
11. Multi-select: box-select, Shift/Cmd-click in list, group drag, bulk
    inspector (preset/duplicate/delete).
12. Debugger panel: live playtest vars/entities/fps via
    `loveforge-state/debug.json`.
13. Sprite/animation system: grid slicing (frame/margin/spacing) and
    packed slices with pivots; named clips with per-frame durations,
    loop/one-shot, and frame events firing signals; editor playback
    preview with pivot crosshair; runtime state selection with
    directional fallbacks (`walk_left` → `walk` → default), pivot-anchored
    drawing, and flip X/Y mirroring.
