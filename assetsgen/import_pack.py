#!/usr/bin/env python3
"""Import a Craftpix-style character pack into a LoveForge project.

Expects a pack directory containing per-character folders with
``PNG/PNG Sequences/<Direction> - <Action>/<Direction> - <Action>_NNN.png``
frames (840x720 or any uniform size). For each character this script:

  * trims transparent borders per frame,
  * bottom-center aligns frames into uniform cells (default 144x144),
  * packs all clips into one atlas PNG (one row per clip),
  * emits packed ``slices`` (one per frame, pivot 0.5,1.0) and named
    animation clips (idle/walk/run/attack/hurt per direction, dying,
    jump alias) following the runtime's fallback naming
    (``walk_left`` -> ``walk`` -> default),
  * writes the atlas to ``<project>/assets/sprites/<slug>.png`` and
    merges a ``<slug>`` entity template into ``<project>/project.json``.

Usage:
    python3 assetsgen/import_pack.py <pack-dir> <project-dir> [--cell 144]

The pack art itself is NOT copied into this repository by the script's
presence here; run it against your local project. Respect the pack's
license (see the pack's license.txt) before redistributing atlases.
"""

import argparse
import json
import os
import sys

from PIL import Image

DIRECTIONS = {"Front": "down", "Back": "up", "Left": "left", "Right": "right"}
ACTIONS = {
    "Idle": ("idle", 6, True),
    "Walking": ("walk", 10, True),
    "Running": ("run", 14, True),
    "Attacking": ("attack", 10, False),
    "Hurt": ("hurt", 12, False),
}
# Attack frame events: fire a signal on the striking frame.
ATTACK_EVENT_FRAME = 3


def slugify(name: str) -> str:
    out = []
    for ch in name.lower():
        if ch.isalnum():
            out.append(ch)
        elif not out or out[-1] != "-":
            out.append("-")
    return "".join(out).strip("-") or "character"


def load_clip_frames(base, clip):
    d = os.path.join(base, clip)
    files = sorted(f for f in os.listdir(d) if f.endswith(".png"))
    return [os.path.join(d, f) for f in files]


def pack_character(char_dir, slug, cell):
    seq_base = os.path.join(char_dir, "PNG", "PNG Sequences")
    if not os.path.isdir(seq_base):
        return None
    clips = []  # (clip_name, [paths], fps, loop)
    for clip in sorted(os.listdir(seq_base)):
        cdir = os.path.join(seq_base, clip)
        if not os.path.isdir(cdir):
            continue
        if clip == "Dying":
            clips.append(("dying", load_clip_frames(seq_base, clip), 8, False))
            continue
        direction, sep, action = clip.partition(" - ")
        if not sep or direction not in DIRECTIONS or action not in ACTIONS:
            continue  # skips "Idle Blinking" duplicates
        name, fps, loop = ACTIONS[action]
        clips.append((f"{name}_{DIRECTIONS[direction]}",
                      load_clip_frames(seq_base, clip), fps, loop))
    if not clips:
        return None

    # Measure trimmed content to pick a downscale fitting the cell.
    frames = {}
    max_w = max_h = 0
    for name, paths, fps, loop in clips:
        lst = []
        for p in paths:
            im = Image.open(p).convert("RGBA")
            bbox = im.getchannel("A").getbbox()
            if bbox:
                im = im.crop(bbox)
            lst.append(im)
            max_w = max(max_w, im.width)
            max_h = max(max_h, im.height)
        frames[name] = lst
    scale = min(cell / max_w, cell / max_h, 1.0)

    cols = max(len(v) for v in frames.values())
    atlas = Image.new("RGBA", (cols * cell, len(clips) * cell), (0, 0, 0, 0))
    slices = []
    animations = {}
    for row, (name, _paths, fps, loop) in enumerate(clips):
        idxs = []
        for i, im in enumerate(frames[name]):
            nw = max(1, round(im.width * scale))
            nh = max(1, round(im.height * scale))
            small = im.resize((nw, nh), Image.LANCZOS)
            x = row * 0  # placeholder, computed below
            cell_x = i * cell + (cell - nw) // 2
            cell_y = row * cell + (cell - nh)
            atlas.paste(small, (cell_x, cell_y))
            slices.append({
                "name": f"{name}-{i}",
                "x": cell_x, "y": cell_y, "w": nw, "h": nh,
                "pivotX": 0.5, "pivotY": 1.0,
            })
            idxs.append(len(slices))  # 1-based slice index
        anim = {"frames": idxs, "fps": fps, "loop": loop}
        if name.startswith("attack_"):
            anim["events"] = [{"frame": ATTACK_EVENT_FRAME, "name": "attack_hit"}]
        animations[name] = anim

    # Air pose for platformers: first frames of run_right, clamped.
    if "run_right" in animations:
        animations["jump"] = {
            "frames": animations["run_right"]["frames"][:3],
            "fps": 8, "loop": False,
        }
    sprite = {
        "image": f"assets/sprites/{slug}.png",
        "frameWidth": cell, "frameHeight": cell,
        "pivotX": 0.5, "pivotY": 1.0,
        "slices": slices,
        "default": "idle_down" if "idle_down" in animations else next(iter(animations)),
        "animations": animations,
    }
    return atlas, sprite


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("pack_dir")
    ap.add_argument("project_dir")
    ap.add_argument("--cell", type=int, default=144)
    args = ap.parse_args()

    project_json = os.path.join(args.project_dir, "project.json")
    with open(project_json) as f:
        project = json.load(f)

    out_dir = os.path.join(args.project_dir, "assets", "sprites")
    os.makedirs(out_dir, exist_ok=True)
    templates = {t["id"]: t for t in project.get("entityTemplates", [])}

    for entry in sorted(os.listdir(args.pack_dir)):
        char_dir = os.path.join(args.pack_dir, entry)
        if not os.path.isdir(char_dir):
            continue
        slug = slugify(entry)
        result = pack_character(char_dir, slug, args.cell)
        if not result:
            print(f"skip {entry}: no PNG Sequences found")
            continue
        atlas, sprite = result
        out_png = os.path.join(out_dir, f"{slug}.png")
        atlas.save(out_png, optimize=True)
        # Bosses/leaders get bigger collision bodies than regular enemies.
        boss = "leader" in slug or "boss" in slug
        w, h = (36, 52) if boss else (30, 44)
        templates[slug] = {
            "id": slug,
            "name": entry,
            "kind": "enemy",
            "w": w, "h": h,
            "preset": {"type": "none"},
            "behaviors": [{"type": "patrol", "speed": 22 if boss else 30, "distance": 56}],
            "sprite": sprite,
            "tags": ["enemy"],
        }
        print(f"{slug}: atlas {atlas.size} -> {out_png} "
              f"({len(sprite['slices'])} slices, {len(sprite['animations'])} clips)")

    project["entityTemplates"] = sorted(templates.values(), key=lambda t: t["id"])
    with open(project_json, "w") as f:
        json.dump(project, f, indent=2)
        f.write("\n")
    print(f"updated {project_json} with {len(templates)} template(s) total")
    return 0


if __name__ == "__main__":
    sys.exit(main())
