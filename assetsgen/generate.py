#!/usr/bin/env python3
"""Generate LoveForge's original pixel art, audio and starter templates.

Everything here is deterministic: running the script twice produces the same
bytes.  It is a development tool; generated files are committed.
"""
from __future__ import annotations

import json
import math
import os
import random
import shutil
import struct
import wave
from pathlib import Path

from PIL import Image, ImageDraw

ROOT = Path(__file__).resolve().parent.parent
TEMPLATES = ROOT / "templates"
ASSETS = ROOT / "assets"

# ---------------------------------------------------------------------------
# Palettes


OVERWORLD = {
    "grass": (63, 125, 78),
    "grass_light": (79, 148, 89),
    "grass_dark": (46, 96, 62),
    "dirt": (107, 79, 53),
    "dirt_light": (130, 98, 64),
    "dirt_dark": (79, 57, 38),
    "water": (47, 111, 158),
    "water_light": (74, 148, 186),
    "water_dark": (33, 82, 122),
    "stone": (120, 124, 134),
    "stone_dark": (86, 90, 100),
    "wood": (128, 88, 51),
    "wood_dark": (92, 61, 34),
    "leaf": (39, 92, 54),
    "leaf_light": (57, 120, 67),
    "roof": (166, 72, 66),
    "roof_dark": (128, 51, 49),
    "sand": (198, 177, 122),
    "flower": (233, 214, 120),
    "flower2": (224, 120, 138),
    "spike": (206, 208, 214),
    "lava": (208, 82, 43),
    "lava_light": (240, 142, 58),
    "shadow": (25, 30, 38),
}

CAVE = dict(OVERWORLD)
CAVE.update({
    "grass": (74, 78, 92),
    "grass_light": (93, 96, 110),
    "grass_dark": (55, 58, 70),
    "dirt": (62, 60, 68),
    "dirt_light": (80, 76, 84),
    "dirt_dark": (44, 42, 49),
    "water": (58, 44, 92),
    "water_light": (91, 66, 132),
    "water_dark": (39, 29, 65),
    "leaf": (44, 52, 66),
    "leaf_light": (62, 74, 92),
    "roof": (92, 70, 110),
    "roof_dark": (68, 51, 84),
    "sand": (126, 120, 120),
})

# ---------------------------------------------------------------------------
# Drawing helpers


def canvas(w: int, h: int, color=(0, 0, 0, 0)) -> Image.Image:
    return Image.new("RGBA", (w, h), color)


def px(d: ImageDraw.ImageDraw, x, y, c):
    d.point((x, y), fill=(*c, 255) if len(c) == 3 else c)


def rect(d, x0, y0, x1, y1, c):
    d.rectangle([x0, y0, x1, y1], fill=(*c, 255) if len(c) == 3 else c)


def tile_terrain(d, x0, y0, mask, p):
    """One 16x16 grass tile; borders on sides without a neighbour."""
    rect(d, x0, y0, x0 + 15, y0 + 15, p["grass"])
    rnd = random.Random(mask * 977 + 13)
    for _ in range(5):
        gx, gy = rnd.randrange(2, 14), rnd.randrange(2, 14)
        px(d, x0 + gx, y0 + gy, p["grass_light"] if rnd.random() < 0.6 else p["grass_dark"])
    if not mask & 1:  # north
        rect(d, x0, y0, x0 + 15, y0 + 3, p["dirt"])
        rect(d, x0, y0, x0 + 15, y0 + 1, p["dirt_light"])
        rect(d, x0, y0, x0 + 15, y0, p["dirt_dark"])
    if not mask & 2:  # east
        rect(d, x0 + 12, y0, x0 + 15, y0 + 15, p["dirt"])
        rect(d, x0 + 14, y0, x0 + 15, y0 + 15, p["dirt_light"])
        rect(d, x0 + 15, y0, x0 + 15, y0 + 15, p["dirt_dark"])
    if not mask & 4:  # south
        rect(d, x0, y0 + 12, x0 + 15, y0 + 15, p["dirt"])
        rect(d, x0, y0 + 14, x0 + 15, y0 + 15, p["dirt_light"])
        rect(d, x0, y0 + 15, x0 + 15, y0 + 15, p["dirt_dark"])
    if not mask & 8:  # west
        rect(d, x0, y0, x0 + 3, y0 + 15, p["dirt"])
        rect(d, x0, y0, x0 + 1, y0 + 15, p["dirt_light"])
        rect(d, x0, y0, x0, y0 + 15, p["dirt_dark"])


def draw_tileset(p) -> Image.Image:
    img = canvas(128, 96)
    d = ImageDraw.Draw(img)

    # 1..16: 2x2 autotile terrain.
    for mask in range(16):
        x, y = (mask % 8) * 16, (mask // 8) * 16
        tile_terrain(d, x, y, mask, p)

    def at(tid):
        return ((tid - 1) % 8) * 16, ((tid - 1) // 8) * 16

    # Base grass tile for decorations.
    gx, gy = at(16)
    rect(d, gx, gy, gx + 15, gy + 15, p["grass"])

    # 17 water
    x, y = at(17)
    rect(d, x, y, x + 15, y + 15, p["water"])
    for row in range(2, 16, 4):
        rect(d, x + 1, y + row, x + 6, y + row, p["water_light"])
        rect(d, x + 9, y + row + 1, x + 14, y + row + 1, p["water_light"])
    rect(d, x, y + 14, x + 15, y + 15, p["water_dark"])

    # 18 sand
    x, y = at(18)
    rect(d, x, y, x + 15, y + 15, p["sand"])
    for gx2, gy2 in ((3, 4), (10, 7), (6, 12), (12, 13)):
        px(d, x + gx2, y + gy2, (170, 150, 100))
        px(d, x + gx2 + 1, y + gy2, (216, 198, 148))

    # 19 path
    x, y = at(19)
    tile_terrain(d, x, y, 15, p)
    for gx2, gy2 in ((3, 4), (9, 2), (6, 9), (12, 11), (2, 13)):
        rect(d, x + gx2, y + gy2, x + gx2 + 1, y + gy2 + 1, p["dirt_light"])
        px(d, x + gx2, y + gy2, p["dirt_dark"])

    # 20 flowers
    x, y = at(20)
    tile_terrain(d, x, y, 15, p)
    for gx2, gy2, c in ((3, 4, p["flower"]), (10, 3, p["flower2"]), (7, 9, p["flower"]), (12, 12, p["flower2"])):
        rect(d, x + gx2, y + gy2 + 2, x + gx2, y + gy2 + 3, p["grass_dark"])
        px(d, x + gx2 - 1, y + gy2, c)
        px(d, x + gx2 + 1, y + gy2, c)
        px(d, x + gx2, y + gy2 - 1, c)
        px(d, x + gx2, y + gy2 + 1, c)
        px(d, x + gx2, y + gy2, (250, 240, 190))

    # 21 rock (solid)
    x, y = at(21)
    tile_terrain(d, x, y, 15, p)
    rect(d, x + 3, y + 7, x + 13, y + 13, p["stone_dark"])
    rect(d, x + 4, y + 5, x + 12, y + 11, p["stone"])
    rect(d, x + 5, y + 5, x + 9, y + 6, (150, 154, 164))
    rect(d, x + 4, y + 12, x + 12, y + 13, p["stone_dark"])

    # 22 tree (solid)
    x, y = at(22)
    tile_terrain(d, x, y, 15, p)
    rect(d, x + 7, y + 9, x + 9, y + 15, p["wood_dark"])
    rect(d, x + 8, y + 9, x + 8, y + 14, p["wood"])
    rect(d, x + 2, y + 1, x + 13, y + 9, p["leaf"])
    rect(d, x + 3, y + 1, x + 11, y + 3, p["leaf_light"])
    rect(d, x + 4, y + 7, x + 10, y + 9, p["leaf"])
    px(d, x + 5, y + 2, p["leaf_light"])
    px(d, x + 11, y + 5, p["leaf_light"])

    # 23 canopy (foreground)
    x, y = at(23)
    rect(d, x + 1, y + 5, x + 14, y + 15, p["leaf"])
    rect(d, x + 2, y + 4, x + 13, y + 7, p["leaf_light"])
    rect(d, x + 3, y + 14, x + 12, y + 15, (31, 74, 44))
    for gx2, gy2 in ((4, 7), (9, 9), (12, 6), (6, 12)):
        px(d, x + gx2, y + gy2, (34, 80, 47))

    # 24 fence (solid)
    x, y = at(24)
    tile_terrain(d, x, y, 15, p)
    rect(d, x + 1, y + 7, x + 14, y + 8, p["wood"])
    rect(d, x + 1, y + 11, x + 14, y + 12, p["wood"])
    for gx2 in (3, 11):
        rect(d, x + gx2, y + 5, x + gx2 + 1, y + 14, p["wood_dark"])
        rect(d, x + gx2, y + 5, x + gx2, y + 14, p["wood"])

    # 25 sign (solid)
    x, y = at(25)
    tile_terrain(d, x, y, 15, p)
    rect(d, x + 7, y + 8, x + 8, y + 15, p["wood_dark"])
    rect(d, x + 3, y + 3, x + 12, y + 9, p["wood"])
    rect(d, x + 4, y + 5, x + 11, y + 5, (160, 118, 74))
    rect(d, x + 4, y + 7, x + 9, y + 7, (160, 118, 74))

    # 26 stone wall (solid)
    x, y = at(26)
    rect(d, x, y, x + 15, y + 15, p["stone_dark"])
    for row in range(0, 16, 8):
        off = 0 if row == 0 else 4
        for col in range(-4, 16, 8):
            rect(d, x + col + off, y + row, x + col + off + 6, y + row + 6, p["stone"])
            rect(d, x + col + off, y + row, x + col + off + 6, y + row, (148, 152, 162))
    rect(d, x, y, x + 15, y, (70, 73, 82))

    # 27 roof
    x, y = at(27)
    rect(d, x, y, x + 15, y + 15, p["roof_dark"])
    for row in range(0, 16, 4):
        rect(d, x, y + row, x + 15, y + row + 2, p["roof"])
        for col in range(0, 16, 8):
            rect(d, x + col + (row // 4 % 2) * 4, y + row + 2, x + col + 4 + (row // 4 % 2) * 4, y + row + 3, p["roof_dark"])

    # 28 door
    x, y = at(28)
    tile_terrain(d, x, y, 15, p)
    rect(d, x + 3, y + 2, x + 12, y + 15, p["wood_dark"])
    rect(d, x + 4, y + 3, x + 11, y + 14, p["wood"])
    rect(d, x + 5, y + 5, x + 10, y + 5, (150, 106, 62))
    px(d, x + 9, y + 9, (233, 200, 110))

    # 29 chest (solid)
    x, y = at(29)
    tile_terrain(d, x, y, 15, p)
    rect(d, x + 2, y + 7, x + 13, y + 13, p["wood"])
    rect(d, x + 2, y + 6, x + 13, y + 8, p["wood_dark"])
    rect(d, x + 7, y + 8, x + 8, y + 11, (226, 190, 90))
    rect(d, x + 3, y + 9, x + 12, y + 9, (150, 106, 62))

    # 30 bridge
    x, y = at(30)
    rect(d, x, y + 4, x + 15, y + 12, p["wood"])
    for col in range(0, 16, 4):
        rect(d, x + col, y + 4, x + col, y + 12, p["wood_dark"])
    rect(d, x, y + 4, x + 15, y + 4, (160, 118, 74))

    # 31 spikes (hazard)
    x, y = at(31)
    rect(d, x, y + 12, x + 15, y + 15, p["stone_dark"])
    for col in range(0, 16, 4):
        d.polygon([(x + col, y + 13), (x + col + 1, y + 3), (x + col + 3, y + 3), (x + col + 4, y + 13)], fill=(*p["spike"], 255))
        rect(d, x + col + 1, y + 4, x + col + 2, y + 9, (160, 164, 174))

    # 32 lava (hazard)
    x, y = at(32)
    rect(d, x, y, x + 15, y + 15, p["lava"])
    for gx2, gy2 in ((2, 4), (8, 3), (5, 9), (11, 11), (1, 13)):
        rect(d, x + gx2, y + gy2, x + gx2 + 2, y + gy2 + 1, p["lava_light"])
        px(d, x + gx2 + 1, y + gy2, (250, 200, 110))

    # 33 one-way platform
    x, y = at(33)
    rect(d, x, y + 2, x + 15, y + 6, p["wood"])
    rect(d, x, y + 2, x + 15, y + 2, (164, 120, 74))
    rect(d, x, y + 6, x + 15, y + 6, p["wood_dark"])
    for col in (3, 11):
        rect(d, x + col, y + 3, x + col, y + 5, p["wood_dark"])

    # 34 crate (solid)
    x, y = at(34)
    tile_terrain(d, x, y, 15, p)
    rect(d, x + 2, y + 3, x + 13, y + 14, p["wood_dark"])
    rect(d, x + 3, y + 4, x + 12, y + 13, p["wood"])
    rect(d, x + 3, y + 4, x + 12, y + 4, (160, 118, 74))
    rect(d, x + 3, y + 12, x + 12, y + 13, p["wood_dark"])
    rect(d, x + 7, y + 4, x + 8, y + 13, p["wood_dark"])

    return img


def draw_hero(palette, seed: int) -> Image.Image:
    """4x4 spritesheet: rows down/left/right/up, cols idle/walk1/walk2/walk3."""
    img = canvas(64, 64)
    d = ImageDraw.Draw(img)
    skin = palette.get("skin", (238, 197, 159))
    hair = palette.get("hair", (92, 61, 44))
    tunic = palette.get("tunic", (61, 133, 198))
    tunic_dark = palette.get("tunic_dark", (44, 96, 148))
    pants = palette.get("pants", (52, 62, 84))
    boots = palette.get("boots", (60, 43, 32))
    for row, facing in enumerate(("down", "left", "right", "up")):
        for col in range(4):
            ox, oy = col * 16, row * 16
            phase = col - 1 if col > 0 else 0
            # shadow
            rect(d, ox + 3, oy + 14, ox + 12, oy + 15, (0, 0, 0, 90))
            # legs
            if phase == 1:
                rect(d, ox + 5, oy + 11, ox + 6, oy + 14, pants)
                rect(d, ox + 9, oy + 11, ox + 10, oy + 13, pants)
                rect(d, ox + 4, oy + 14, ox + 6, oy + 15, boots)
                rect(d, ox + 9, oy + 13, ox + 11, oy + 14, boots)
            elif phase == 2:
                rect(d, ox + 7, oy + 11, ox + 8, oy + 14, pants)
                rect(d, ox + 7, oy + 14, ox + 8, oy + 15, boots)
            else:
                rect(d, ox + 5, oy + 11, ox + 6, oy + 14, pants)
                rect(d, ox + 9, oy + 11, ox + 10, oy + 14, pants)
                rect(d, ox + 5, oy + 14, ox + 6, oy + 15, boots)
                rect(d, ox + 9, oy + 14, ox + 10, oy + 15, boots)
            # torso
            rect(d, ox + 5, oy + 6, ox + 10, oy + 11, tunic)
            rect(d, ox + 5, oy + 10, ox + 10, oy + 11, tunic_dark)
            # arms
            if facing in ("down", "up"):
                if phase == 1:
                    rect(d, ox + 3, oy + 7, ox + 4, oy + 10, skin)
                    rect(d, ox + 11, oy + 8, ox + 12, oy + 10, skin)
                else:
                    rect(d, ox + 4, oy + 7, ox + 5, oy + 10, skin)
                    rect(d, ox + 10, oy + 7, ox + 11, oy + 10, skin)
            else:
                rect(d, ox + 4, oy + 7, ox + 5, oy + 10, skin)
                rect(d, ox + 10, oy + 7, ox + 11, oy + 10, skin)
            # head
            rect(d, ox + 4, oy + 1, ox + 11, oy + 6, skin)
            rect(d, ox + 4, oy + 1, ox + 11, oy + 2, hair)
            if facing == "down":
                rect(d, ox + 4, oy + 1, ox + 4, oy + 4, hair)
                rect(d, ox + 11, oy + 1, ox + 11, oy + 4, hair)
                px(d, ox + 6, oy + 4, (40, 40, 52))
                px(d, ox + 9, oy + 4, (40, 40, 52))
                px(d, ox + 7, oy + 5, (198, 128, 112))
            elif facing == "left":
                rect(d, ox + 4, oy + 1, ox + 10, oy + 2, hair)
                rect(d, ox + 4, oy + 2, ox + 5, oy + 4, hair)
                px(d, ox + 6, oy + 4, (40, 40, 52))
                px(d, ox + 4, oy + 5, (198, 128, 112))
            elif facing == "right":
                rect(d, ox + 5, oy + 1, ox + 11, oy + 2, hair)
                rect(d, ox + 10, oy + 2, ox + 11, oy + 4, hair)
                px(d, ox + 9, oy + 4, (40, 40, 52))
                px(d, ox + 10, oy + 5, (198, 128, 112))
            else:  # up
                rect(d, ox + 4, oy + 1, ox + 11, oy + 5, hair)
                rect(d, ox + 4, oy + 1, ox + 11, oy + 3, (76, 50, 36))
    return img


def draw_slime(palette) -> Image.Image:
    img = canvas(32, 16)
    d = ImageDraw.Draw(img)
    for frame in range(2):
        ox = frame * 16
        sx = 1 if frame == 0 else 0
        rect(d, ox + 3 + sx, ox * 0 + 14, ox + 12 - sx, 15, (0, 0, 0, 80))
        rect(d, ox + 3 + sx, 7, ox + 12 - sx, 14, (58, 156, 96))
        rect(d, ox + 4 + sx, 5, ox + 11 - sx, 7, (74, 186, 114))
        rect(d, ox + 5 + sx, 8, ox + 11 - sx, 10, (86, 202, 126))
        px(d, ox + 6 + sx, 9, (24, 40, 32))
        px(d, ox + 9 - sx, 9, (24, 40, 32))
        px(d, ox + 6 + sx, 8, (230, 250, 235))
        px(d, ox + 9 - sx, 8, (230, 250, 235))
    return img


def draw_coin() -> Image.Image:
    img = canvas(64, 16)
    d = ImageDraw.Draw(img)
    widths = (6, 4, 1, 4)
    for i, w in enumerate(widths):
        ox = i * 16
        cx = ox + 8
        if w <= 1:
            rect(d, cx, 4, cx, 12, (180, 140, 40))
            continue
        rect(d, cx - w // 2, 4, cx + w // 2, 12, (224, 182, 58))
        rect(d, cx - w // 2, 4, cx + w // 2 - 1, 5, (250, 224, 120))
        rect(d, cx - w // 2 + 1, 6, cx + w // 2 - 2, 10, (192, 148, 46))
        rect(d, cx - w // 2 + 1, 6, cx + w // 2 - 2, 7, (238, 202, 92))
    return img


def draw_crystal() -> Image.Image:
    img = canvas(16, 16)
    d = ImageDraw.Draw(img)
    rect(d, 7, 1, 8, 3, (150, 246, 240))
    rect(d, 5, 3, 10, 8, (92, 220, 216))
    rect(d, 4, 6, 11, 10, (64, 186, 194))
    rect(d, 6, 10, 9, 13, (48, 148, 168))
    rect(d, 6, 3, 7, 9, (200, 252, 248))
    rect(d, 9, 6, 10, 8, (150, 240, 236))
    px(d, 6, 2, (240, 255, 255))
    return img


# ---------------------------------------------------------------------------
# Audio


def write_wav(path: Path, samples, rate=22050):
    path.parent.mkdir(parents=True, exist_ok=True)
    with wave.open(str(path), "wb") as w:
        w.setnchannels(1)
        w.setsampwidth(2)
        w.setframerate(rate)
        frames = bytearray()
        for s in samples:
            v = max(-1.0, min(1.0, s))
            frames.extend(struct.pack("<h", int(v * 32000)))
        w.writeframes(bytes(frames))


def tone(freq, seconds, kind="square", volume=0.4, rate=22050, slide=0.0):
    n = int(seconds * rate)
    out = []
    phase = 0.0
    for i in range(n):
        t = i / rate
        f = freq + slide * (i / n)
        phase += f / rate
        ph = phase % 1.0
        if kind == "square":
            v = 1.0 if ph < 0.5 else -1.0
        elif kind == "saw":
            v = 2.0 * ph - 1.0
        else:
            v = math.sin(2 * math.pi * ph)
        env = min(1.0, i / (0.005 * rate)) * min(1.0, (n - i) / (0.03 * rate))
        out.append(v * volume * env)
    return out


def silence(seconds, rate=22050):
    return [0.0] * int(seconds * rate)


def audio_set(dest: Path, kind: str):
    rate = 22050
    if kind == "pickup":
        s = tone(880, 0.07, "square", 0.3) + tone(1320, 0.1, "square", 0.3)
    elif kind == "blip":
        s = tone(520, 0.05, "square", 0.25) + silence(0.01) + tone(660, 0.05, "square", 0.25)
    elif kind == "hurt":
        s = tone(220, 0.18, "saw", 0.35, slide=-140)
    elif kind == "portal":
        s = []
        for f in (392, 523, 659, 784):
            s += tone(f, 0.12, "sine", 0.35)
    elif kind == "jump":
        s = tone(330, 0.09, "square", 0.25, slide=180)
    else:
        s = tone(440, 0.1, "sine", 0.3)
    write_wav(dest, s, rate)


# ---------------------------------------------------------------------------
# Project writing


def to_json(value, indent=0) -> str:
    pad = "  " * indent
    if isinstance(value, dict):
        if not value:
            return "{}"
        items = []
        for k, v in value.items():
            items.append(f'{pad}  "{k}": {to_json(v, indent + 1)}')
        return "{\n" + ",\n".join(items) + f"\n{pad}}}"
    if isinstance(value, (list, tuple)):
        if all(isinstance(v, (int, float, bool)) for v in value):
            return "[" + ", ".join(str(v).lower() if isinstance(v, bool) else str(v) for v in value) + "]"
        items = [f"{pad}  {to_json(v, indent + 1)}" for v in value]
        return "[\n" + ",\n".join(items) + f"\n{pad}]"
    if isinstance(value, bool):
        return "true" if value else "false"
    if value is None:
        return "null"
    if isinstance(value, float) and value.is_integer():
        return str(int(value))
    return json.dumps(value, ensure_ascii=False)


def write_json(path: Path, value):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(to_json(value) + "\n", encoding="utf-8")


def blank_scene(sid, name, w, h, tile=16, background="#141625"):
    n = w * h
    return {
        "format": 1,
        "id": sid,
        "name": name,
        "size": {"width": w, "height": h},
        "tileSize": tile,
        "background": background,
        "variables": {},
        "layers": [
            {"id": "ground", "name": "Ground", "type": "tile", "tileset": "tilesets/overworld.json", "visible": True, "opacity": 1, "data": [0] * n},
            {"id": "decor", "name": "Decor", "type": "tile", "tileset": "tilesets/overworld.json", "visible": True, "opacity": 1, "data": [0] * n},
            {"id": "collision", "name": "Collision / Triggers", "type": "collision", "visible": True, "opacity": 1, "data": [0] * n},
            {"id": "foreground", "name": "Foreground / Overhead", "type": "tile", "tileset": "tilesets/overworld.json", "visible": True, "opacity": 1, "data": [0] * n},
        ],
        "triggers": [],
        "entities": [],
        "events": [],
        "camera": {"follow": "player", "smooth": 6, "clamp": True, "zoom": 1},
    }


def idx(x, y, w):
    return y * w + x


def terrain_mask(cells, w, h, x, y, members):
    def at(dx, dy):
        nx, ny = x + dx, y + dy
        return 0 <= nx < w and 0 <= ny < h and cells[idx(nx, ny, w)] in members

    return (1 if at(0, -1) else 0) | (2 if at(1, 0) else 0) | (4 if at(0, 1) else 0) | (8 if at(-1, 0) else 0)


def retile(cells, w, h, members):
    for y in range(h):
        for x in range(w):
            i = idx(x, y, w)
            if cells[i] in members:
                cells[i] = terrain_mask(cells, w, h, x, y, members) + 1


def tileset_common(tid, name, image):
    return {
        "format": 1,
        "id": tid,
        "name": name,
        "image": image,
        "tileWidth": 16,
        "tileHeight": 16,
        "columns": 8,
        "tileCount": 48,
        "margin": 0,
        "spacing": 0,
        "tiles": [],
        "terrains": [],
    }


def tile_def(tid, name, **flags):
    t = {"id": tid, "name": name}
    for k, v in flags.items():
        if v:
            t[k] = True
    return t


def sprint(template, x, y, eid, name, **extra):
    e = {"id": eid, "name": name, "template": template, "x": x, "y": y}
    e.update(extra)
    return e


def event_sheet(sid, name, scope, blocks, description=""):
    return {
        "format": 1,
        "id": sid,
        "name": name,
        "scope": scope,
        "description": description,
        "blocks": blocks,
    }


def block(bid, name, trigger, actions, conditions=None, logic="all"):
    b = {"id": bid, "name": name, "trigger": trigger, "logic": logic, "actions": actions}
    if conditions:
        b["conditions"] = conditions
    return b


def action(kind, **kw):
    a = {"type": kind}
    a.update(kw)
    return a


def cond(kind, **kw):
    c = {"type": kind}
    c.update(kw)
    return c


def val(kind, **kw):
    v = {"type": kind}
    v.update(kw)
    return v


# ---------------------------------------------------------------------------
# Starter: top-down RPG


def make_topdown():
    dest = TEMPLATES / "topdown-rpg"
    if dest.exists():
        shutil.rmtree(dest)
    assets = dest / "assets"
    tiles_dir = assets / "tilesets"
    sprites = assets / "sprites"
    audio = assets / "audio"
    for d in (tiles_dir, sprites, audio):
        d.mkdir(parents=True, exist_ok=True)

    draw_tileset(OVERWORLD).save(tiles_dir / "overworld.png")
    draw_tileset(CAVE).save(tiles_dir / "cave.png")
    draw_hero({"tunic": (61, 133, 198), "tunic_dark": (44, 96, 148), "hair": (92, 61, 44), "skin": (238, 197, 159)}, 1).save(sprites / "hero.png")
    draw_hero({"tunic": (166, 112, 66), "tunic_dark": (128, 82, 44), "hair": (196, 198, 202), "skin": (228, 186, 150), "pants": (74, 72, 88)}, 2).save(sprites / "elder.png")
    draw_slime(OVERWORLD).save(sprites / "slime.png")
    draw_crystal().save(sprites / "crystal.png")
    for name in ("pickup", "blip", "hurt", "portal"):
        audio_set(audio / f"{name}.wav", name)

    # Tileset documents ------------------------------------------------------
    overworld = tileset_common("overworld", "Overworld", "assets/tilesets/overworld.png")
    overworld["tiles"] = [
        tile_def(17, "Water", solid=True),
        tile_def(21, "Rock", solid=True),
        tile_def(22, "Tree", solid=True),
        tile_def(24, "Fence", solid=True),
        tile_def(25, "Sign", solid=True),
        tile_def(26, "Stone wall", solid=True),
        tile_def(29, "Chest", solid=True),
        tile_def(32, "Lava", hazard=True),
    ]
    overworld["terrains"] = [{
        "id": "grass",
        "name": "Grass",
        "mode": "2x2",
        "tiles": list(range(1, 17)),
        "rules": {str(m): m + 1 for m in range(16)},
        "default": 1,
    }]
    write_json(dest / "tilesets" / "overworld.json", overworld)

    cave = tileset_common("cave", "Cave", "assets/tilesets/cave.png")
    cave["tiles"] = overworld["tiles"] + [tile_def(31, "Spikes", hazard=True)]
    cave["terrains"] = [{
        "id": "stone",
        "name": "Cave floor",
        "mode": "2x2",
        "tiles": list(range(1, 17)),
        "rules": {str(m): m + 1 for m in range(16)},
        "default": 1,
    }]
    write_json(dest / "tilesets" / "cave.json", cave)

    # Village ---------------------------------------------------------------
    w, h = 30, 17
    village = blank_scene("village", "Village of Emberhold", w, h)
    ground = village["layers"][0]["data"]
    decor = village["layers"][1]["data"]
    fg = village["layers"][3]["data"]
    for y in range(h):
        for x in range(w):
            ground[idx(x, y, w)] = 16
    # Paths through the village.
    for x in range(2, 28):
        ground[idx(x, 9, w)] = 19
        ground[idx(x, 10, w)] = 19
    for y in range(3, 14):
        ground[idx(14, y, w)] = 19
        ground[idx(15, y, w)] = 19
    # Pond.
    for y in range(2, 6):
        for x in range(20, 27):
            ground[idx(x, y, w)] = 17
    ground[idx(20, 5, w)] = 30
    ground[idx(21, 5, w)] = 30
    # Flowers.
    rnd = random.Random(7)
    for _ in range(40):
        x, y = rnd.randrange(1, 29), rnd.randrange(1, 16)
        if ground[idx(x, y, w)] == 16:
            decor[idx(x, y, w)] = 20
    # House.
    for y in range(2, 5):
        for x in range(4, 9):
            decor[idx(x, y, w)] = 26
    for x in range(3, 10):
        fg[idx(x, 1, w)] = 27
        fg[idx(x, 2, w)] = 27
    decor[idx(6, 4, w)] = 28
    # Trees around the edges.
    for x in range(w):
        if x not in (13, 14, 15, 16):
            for y in (0, h - 1):
                decor[idx(x, y, w)] = 22
    for y in range(h):
        for x in (0, w - 1):
            if y not in (9, 10):
                decor[idx(x, y, w)] = 22
    for x, y in ((1, 4), (2, 6), (27, 4), (26, 7), (2, 13), (27, 13), (18, 3), (12, 6)):
        decor[idx(x, y, w)] = 22
        fg[idx(x, y, w)] = 23
    retile(ground, w, h, set(range(1, 17)))

    village["triggers"] = [
        {"id": "guide", "name": "Guide", "x": 272, "y": 150, "w": 42, "h": 44, "event": "guide"},
        {"id": "cave-mouth", "name": "Cave mouth", "x": 424, "y": 24, "w": 28, "h": 34, "event": "cave-mouth"},
    ]
    village["events"] = ["village", "portal"]
    village["entities"] = [
        sprint("hero", 224, 150, "player", "Player", events=["player"], tags=["player"], properties={"health": 3}),
        sprint("npc", 278, 156, "elder", "Elder Maren", tags=["npc"], properties={"dialogue_done": False}),
        sprint("slime", 110, 214, "slime1", "Moss Slime", events=["slime"]),
        sprint("crystal", 84, 190, "crystal1", "Crystal of Dawn", events=["crystal"], tags=["crystal"]),
        sprint("crystal", 380, 214, "crystal2", "Crystal of Dusk", events=["crystal"], tags=["crystal"]),
        sprint("crystal", 418, 126, "crystal3", "Crystal of Embers", events=["crystal"], tags=["crystal"]),
    ]
    write_json(dest / "scenes" / "village.json", village)

    # Cave ------------------------------------------------------------------
    cave_scene = blank_scene("cave", "Echoing Cave", w, h, background="#0d1018")
    ground = cave_scene["layers"][0]["data"]
    decor = cave_scene["layers"][1]["data"]
    fg = cave_scene["layers"][3]["data"]
    for y in range(h):
        for x in range(w):
            ground[idx(x, y, w)] = 16
    # Wall border with an entrance at the bottom middle.
    for x in range(w):
        for y in (0, 1, h - 2):
            decor[idx(x, y, w)] = 26
    for y in range(h):
        for x in (0, 1, w - 2, w - 1):
            decor[idx(x, y, w)] = 26
    for x in range(13, 17):
        decor[idx(x, h - 2, w)] = 0
        decor[idx(x, h - 1, w)] = 0
    # Lava in the middle, with a bridge across it.
    for y in range(8, 12):
        for x in range(10, 20):
            ground[idx(x, y, w)] = 32
    for x in range(10, 20):
        ground[idx(x, 8, w)] = 30
    decor[idx(8, 4, w)] = 21
    decor[idx(22, 5, w)] = 21
    decor[idx(7, 12, w)] = 21
    decor[idx(23, 12, w)] = 21
    retile(ground, w, h, set(range(1, 17)))
    cave_scene["triggers"] = [
        {"id": "cave-exit", "name": "Cave exit", "x": 208, "y": 248, "w": 60, "h": 24, "event": "cave-exit"},
    ]
    cave_scene["events"] = ["cave", "cave-portal"]
    cave_scene["entities"] = [
        sprint("hero", 224, 224, "player", "Player", events=["player"], tags=["player"], properties={"health": 3}),
        sprint("crystal", 224, 80, "crystal4", "Ember Shard", events=["crystal"], tags=["crystal"]),
    ]
    cave_scene["layers"][0]["tileset"] = "tilesets/cave.json"
    cave_scene["layers"][1]["tileset"] = "tilesets/cave.json"
    cave_scene["layers"][3]["tileset"] = "tilesets/cave.json"
    write_json(dest / "scenes" / "cave.json", cave_scene)

    # Templates -------------------------------------------------------------
    def hero_sprite(image):
        return {
            "image": image,
            "frameWidth": 16,
            "frameHeight": 16,
            "default": "idle_down",
            "offsetX": 0,
            "offsetY": 0,
            "animations": {
                "idle_down": {"frames": [1], "fps": 1, "loop": True},
                "walk_down": {"frames": [2, 3, 4], "fps": 8, "loop": True},
                "idle_left": {"frames": [5], "fps": 1, "loop": True},
                "walk_left": {"frames": [6, 7, 8], "fps": 8, "loop": True},
                "idle_right": {"frames": [9], "fps": 1, "loop": True},
                "walk_right": {"frames": [10, 11], "fps": 8, "loop": True},
                "idle_up": {"frames": [13], "fps": 1, "loop": True},
                "walk_up": {"frames": [14, 15, 16], "fps": 8, "loop": True},
            },
        }

    project = {
        "format": 1,
        "name": "Emberhold",
        "slug": "emberhold",
        "version": "1.0.0",
        "engine": {"love": "11.5", "runtime": "1.0"},
        "display": {
            "title": "Emberhold",
            "width": 480,
            "height": 270,
            "mode": "integer",
            "background": "#141625",
            "resizable": True,
            "fullscreen": False,
            "vsync": True,
        },
        "tileSize": 16,
        "startScene": "scenes/village.json",
        "input": {
            "left": ["a", "left"],
            "right": ["d", "right"],
            "up": ["w", "up"],
            "down": ["s", "down"],
            "jump": ["space", "z"],
            "action": ["e", "return"],
        },
        "variables": {"crystals": 0, "gate_open": False},
        "entityTemplates": [
            {
                "id": "hero",
                "name": "Hero",
                "kind": "player",
                "w": 16,
                "h": 16,
                "sprite": hero_sprite("assets/sprites/hero.png"),
                "preset": {
                    "type": "top_down_rpg",
                    "eightWay": True,
                    "speed": 84,
                    "accel": 900,
                    "friction": 1100,
                },
                "tags": ["player"],
            },
            {
                "id": "npc",
                "name": "Elder",
                "kind": "npc",
                "w": 16,
                "h": 16,
                "sprite": hero_sprite("assets/sprites/elder.png"),
                "preset": {"type": "none"},
                "tags": ["npc"],
            },
            {
                "id": "slime",
                "name": "Moss Slime",
                "kind": "enemy",
                "w": 12,
                "h": 12,
                "sprite": {
                    "image": "assets/sprites/slime.png",
                    "frameWidth": 16,
                    "frameHeight": 16,
                    "default": "idle",
                    "animations": {"idle": {"frames": [1, 2], "fps": 3, "loop": True}},
                },
                "preset": {"type": "none"},
                "tags": ["enemy"],
            },
            {
                "id": "crystal",
                "name": "Crystal",
                "kind": "item",
                "w": 14,
                "h": 14,
                "sprite": {
                    "image": "assets/sprites/crystal.png",
                    "frameWidth": 16,
                    "frameHeight": 16,
                    "default": "idle",
                    "animations": {"idle": {"frames": [1], "fps": 1, "loop": True}},
                },
                "preset": {"type": "none"},
                "tags": ["crystal", "item"],
            },
        ],
        "export": {},
    }
    write_json(dest / "project.json", project)

    # Event sheets ----------------------------------------------------------
    sheets = {
        "village": event_sheet("village", "Village intro", "scene", [
            block("intro", "Welcome", {"type": "scene_start"}, [
                action("show_dialogue", speaker="Elder Maren", text="Three crystals keep Emberhold warm. They have scattered. Please, find them.", seconds=4),
                action("play_sound", path="assets/audio/blip.wav", volume=0.5),
            ]),
        ]),
        "cave": event_sheet("cave", "Cave atmosphere", "scene", [
            block("intro", "Cold air", {"type": "scene_start"}, [
                action("show_dialogue", text="The cave hums with old magic. The ember shard waits beyond the lava.", seconds=3.5),
            ]),
        ]),
        "player": event_sheet("player", "Player reactions", "entity", [
            block("guide", "Talk to the elder", {"type": "trigger_enter", "trigger": "guide"}, [
                action("show_dialogue", speaker="Elder Maren", text="The pond is cold, but the crystals are colder. Walk into them.", seconds=3.5),
                action("play_sound", path="assets/audio/blip.wav", volume=0.5),
            ]),
            block("reset", "Fell in the water", {"type": "collision_enter", "other": "crystal"}, []),
        ]),
        "slime": event_sheet("slime", "Slime greeting", "entity", [
            block("bump", "Boing", {"type": "collision_enter", "other": "player"}, [
                action("show_dialogue", speaker="Moss Slime", text="Boing! The slime bounces out of your way.", seconds=2),
                action("play_sound", path="assets/audio/hurt.wav", volume=0.25),
            ]),
        ]),
        "crystal": event_sheet("crystal", "Crystal pickup", "entity", [
            block("collect", "Collect", {"type": "collision_enter", "other": "player"}, [
                action("destroy_entity"),
                action("set_variable", variable="crystals", op="add", value=val("number", number=1)),
                action("play_sound", path="assets/audio/pickup.wav", volume=0.6),
                action("show_dialogue", speaker="Crystal", text="A crystal hums in your hands.", seconds=2.2),
            ]),
            block("all", "All crystals", {"type": "collision_enter", "other": "player"}, [
                action("show_dialogue", speaker="Elder Maren", text="All three crystals! The cave gate is open. Head north-east.", seconds=4),
                action("emit_signal", signal="gate_open"),
            ], [cond("compare_variable", variable="crystals", op="ge", value=val("number", number=3))]),
        ]),
        "portal": event_sheet("portal", "Village gate", "scene", [
            block("enter", "Enter the cave", {"type": "trigger_enter", "trigger": "cave-mouth"}, [
                action("play_sound", path="assets/audio/portal.wav", volume=0.6),
                action("change_scene", scene="scenes/cave.json"),
            ], [cond("compare_variable", variable="gate_open", op="eq", value=val("bool", bool=True))]),
            block("sealed", "Gate sealed", {"type": "trigger_enter", "trigger": "cave-mouth"}, [
                action("show_dialogue", speaker="Cave Gate", text="The gate is sealed. Three crystals must be found first.", seconds=3),
            ], [cond("compare_variable", variable="gate_open", op="eq", value=val("bool", bool=False))]),
        ]),
        "cave-portal": event_sheet("cave-portal", "Cave exit", "scene", [
            block("exit", "Leave the cave", {"type": "trigger_enter", "trigger": "cave-exit"}, [
                action("play_sound", path="assets/audio/portal.wav", volume=0.6),
                action("change_scene", scene="scenes/village.json"),
            ]),
        ]),
        "gate": event_sheet("gate", "Gate signal", "global", [
            block("open", "Gate opens", {"type": "signal", "signal": "gate_open"}, [
                action("set_variable", variable="gate_open", op="set", value=val("bool", bool=True)),
            ]),
        ]),
    }
    for sid, sheet in sheets.items():
        write_json(dest / "events" / f"{sid}.json", sheet)

    write_common(dest, "Emberhold", "A top-down RPG starter: talk to the elder, collect three crystals and unlock the cave.")
    return dest


# ---------------------------------------------------------------------------
# Starter: platformer


def make_platformer():
    dest = TEMPLATES / "platformer"
    if dest.exists():
        shutil.rmtree(dest)
    assets = dest / "assets"
    tiles_dir = assets / "tilesets"
    sprites = assets / "sprites"
    audio = assets / "audio"
    for d in (tiles_dir, sprites, audio):
        d.mkdir(parents=True, exist_ok=True)
    pal = dict(OVERWORLD)
    pal.update({
        "grass": (86, 121, 78),
        "grass_light": (110, 148, 92),
        "grass_dark": (62, 91, 60),
        "dirt": (112, 78, 54),
        "roof": (86, 118, 160),
        "roof_dark": (60, 86, 126),
    })
    draw_tileset(pal).save(tiles_dir / "platform.png")
    draw_hero({"tunic": (212, 92, 76), "tunic_dark": (166, 64, 56), "hair": (44, 42, 54), "skin": (236, 192, 152), "pants": (62, 70, 96)}, 3).save(sprites / "runner.png")
    draw_slime(pal).save(sprites / "slime.png")
    draw_coin().save(sprites / "coin.png")
    for name in ("pickup", "jump", "hurt", "portal", "blip"):
        audio_set(audio / f"{name}.wav", name)

    tileset = tileset_common("platform", "Platform Kit", "assets/tilesets/platform.png")
    defs = [tile_def(i, f"Ground {i}", solid=True) for i in range(1, 17)]
    defs += [
        tile_def(17, "Water", solid=True),
        tile_def(21, "Rock", solid=True),
        tile_def(22, "Bush", solid=True),
        tile_def(24, "Fence", solid=True),
        tile_def(26, "Stone wall", solid=True),
        tile_def(31, "Spikes", hazard=True),
        tile_def(32, "Lava", hazard=True),
        tile_def(33, "One-way platform", oneWay=True),
        tile_def(34, "Crate", solid=True),
    ]
    tileset["tiles"] = defs
    tileset["terrains"] = [{
        "id": "ground",
        "name": "Ground",
        "mode": "2x2",
        "tiles": list(range(1, 17)),
        "rules": {str(m): m + 1 for m in range(16)},
        "default": 16,
    }]
    write_json(dest / "tilesets" / "platform.json", tileset)

    # Level 1 ---------------------------------------------------------------
    w, h = 60, 17
    level = blank_scene("level1", "Sunrise Ridge", w, h)
    ground = level["layers"][0]["data"]
    decor = level["layers"][1]["data"]
    fg = level["layers"][3]["data"]
    for layer in level["layers"]:
        if layer["type"] == "tile":
            layer["tileset"] = "tilesets/platform.json"
    for y in range(14, 17):
        for x in range(w):
            ground[idx(x, y, w)] = 16
    # Pits with spikes.
    for x in range(17, 21):
        for y in range(14, 16):
            ground[idx(x, y, w)] = 0
        ground[idx(x, 16, w)] = 31
    for x in range(33, 37):
        for y in range(14, 16):
            ground[idx(x, y, w)] = 0
        ground[idx(x, 16, w)] = 32
    # Hills.
    for x in range(23, 30):
        for y in range(12, 14):
            ground[idx(x, y, w)] = 16
    for x in range(45, 50):
        for y in range(11, 14):
            ground[idx(x, y, w)] = 16
    # One-way platforms.
    oneways = [(8, 12, 4), (14, 10, 3), (21, 9, 4), (27, 7, 3), (38, 11, 4), (42, 9, 3), (52, 8, 4)]
    for x0, y0, n in oneways:
        for x in range(x0, x0 + n):
            decor[idx(x, y0, w)] = 33
    # Crate and bushes.
    for x, y in ((12, 13), (39, 13), (55, 13)):
        decor[idx(x, y, w)] = 34
    for x, y in ((5, 13), (31, 13), (50, 10)):
        decor[idx(x, y, w)] = 22
    retile(ground, w, h, set(range(1, 17)))

    level["triggers"] = [
        {"id": "goal", "name": "Ridge goal", "x": 908, "y": 176, "w": 36, "h": 64, "event": "goal"},
    ]
    level["events"] = ["level1"]
    level["entities"] = [
        sprint("runner", 48, 176, "player", "Player", events=["player"], tags=["player"], properties={"coins": 0}),
        sprint("coin", 120, 176, "coin1", "Coin", events=["coin"]),
        sprint("coin", 168, 144, "coin2", "Coin", events=["coin"]),
        sprint("coin", 248, 160, "coin3", "Coin", events=["coin"]),
        sprint("coin", 296, 128, "coin4", "Coin", events=["coin"]),
        sprint("coin", 400, 96, "coin5", "Coin", events=["coin"]),
        sprint("slime", 352, 208, "slime1", "Slime", events=["slime"]),
    ]
    write_json(dest / "scenes" / "level1.json", level)

    # Level 2 ---------------------------------------------------------------
    w2 = 40
    level2 = blank_scene("level2", "Moonlit Steps", w2, h, background="#101420")
    ground = level2["layers"][0]["data"]
    decor = level2["layers"][1]["data"]
    for layer in level2["layers"]:
        if layer["type"] == "tile":
            layer["tileset"] = "tilesets/platform.json"
    for y in range(14, 17):
        for x in range(w2):
            ground[idx(x, y, w2)] = 16
    for x in range(10, 14):
        for y in range(14, 16):
            ground[idx(x, y, w2)] = 0
        ground[idx(x, 16, w2)] = 31
    for x, y, n in ((6, 11, 4), (12, 9, 4), (18, 11, 3), (23, 8, 4), (29, 10, 3), (34, 7, 4)):
        for xx in range(x, x + n):
            decor[idx(xx, y, w2)] = 33
    retile(ground, w2, h, set(range(1, 17)))
    level2["triggers"] = [
        {"id": "finish", "name": "Summit", "x": 584, "y": 64, "w": 40, "h": 96, "event": "finish"},
    ]
    level2["events"] = ["level2"]
    level2["entities"] = [
        sprint("runner", 48, 176, "player", "Player", events=["player"], tags=["player"], properties={"coins": 0}),
        sprint("coin", 120, 144, "coin1", "Coin", events=["coin"]),
        sprint("coin", 216, 112, "coin2", "Coin", events=["coin"]),
        sprint("coin", 328, 128, "coin3", "Coin", events=["coin"]),
        sprint("coin", 500, 96, "coin4", "Coin", events=["coin"]),
    ]
    write_json(dest / "scenes" / "level2.json", level2)

    def run_sprite(image):
        return {
            "image": image,
            "frameWidth": 16,
            "frameHeight": 16,
            "default": "idle_right",
            "animations": {
                "idle_right": {"frames": [9], "fps": 1, "loop": True},
                "walk_right": {"frames": [10, 11, 12], "fps": 10, "loop": True},
                "idle_left": {"frames": [5], "fps": 1, "loop": True},
                "walk_left": {"frames": [6, 7, 8], "fps": 10, "loop": True},
                "jump_right": {"frames": [9], "fps": 1, "loop": True},
                "jump_left": {"frames": [5], "fps": 1, "loop": True},
                "fall_right": {"frames": [2], "fps": 1, "loop": True},
                "fall_left": {"frames": [6], "fps": 1, "loop": True},
                "idle_down": {"frames": [1], "fps": 1, "loop": True},
                "walk_down": {"frames": [2, 3, 4], "fps": 10, "loop": True},
                "jump_down": {"frames": [1], "fps": 1, "loop": True},
                "fall_down": {"frames": [2], "fps": 1, "loop": True},
                "idle_up": {"frames": [13], "fps": 1, "loop": True},
                "walk_up": {"frames": [14, 15, 16], "fps": 10, "loop": True},
                "jump_up": {"frames": [13], "fps": 1, "loop": True},
                "fall_up": {"frames": [14], "fps": 1, "loop": True},
            },
        }

    project = {
        "format": 1,
        "name": "Sunrise Ridge",
        "slug": "sunrise-ridge",
        "version": "1.0.0",
        "engine": {"love": "11.5", "runtime": "1.0"},
        "display": {
            "title": "Sunrise Ridge",
            "width": 480,
            "height": 270,
            "mode": "integer",
            "background": "#141625",
            "resizable": True,
            "fullscreen": False,
            "vsync": True,
        },
        "tileSize": 16,
        "startScene": "scenes/level1.json",
        "input": {
            "left": ["a", "left"],
            "right": ["d", "right"],
            "up": ["w", "up"],
            "down": ["s", "down"],
            "jump": ["space", "z"],
            "action": ["e", "return"],
        },
        "variables": {"coins": 0, "finished": False},
        "entityTemplates": [
            {
                "id": "runner",
                "name": "Runner",
                "kind": "player",
                "w": 12,
                "h": 15,
                "sprite": run_sprite("assets/sprites/runner.png"),
                "preset": {
                    "type": "platformer",
                    "speed": 122,
                    "accel": 1300,
                    "friction": 1800,
                    "gravity": 1400,
                    "jumpSpeed": 348,
                    "coyoteTime": 0.1,
                    "jumpBuffer": 0.12,
                    "maxFall": 640,
                    "gravityScale": 1,
                },
                "tags": ["player"],
            },
            {
                "id": "coin",
                "name": "Coin",
                "kind": "item",
                "w": 16,
                "h": 16,
                "sprite": {
                    "image": "assets/sprites/coin.png",
                    "frameWidth": 16,
                    "frameHeight": 16,
                    "default": "spin",
                    "animations": {"spin": {"frames": [1, 2, 3, 4], "fps": 10, "loop": True}},
                },
                "preset": {"type": "none"},
                "tags": ["coin", "item"],
            },
            {
                "id": "slime",
                "name": "Slime",
                "kind": "enemy",
                "w": 14,
                "h": 14,
                "sprite": {
                    "image": "assets/sprites/slime.png",
                    "frameWidth": 16,
                    "frameHeight": 16,
                    "default": "idle",
                    "animations": {"idle": {"frames": [1, 2], "fps": 3, "loop": True}},
                },
                "preset": {"type": "none"},
                "tags": ["enemy"],
            },
        ],
        "export": {},
    }
    write_json(dest / "project.json", project)

    sheets = {
        "level1": event_sheet("level1", "Ridge goal", "scene", [
            block("goal", "Reach the summit", {"type": "trigger_enter", "trigger": "goal"}, [
                action("play_sound", path="assets/audio/portal.wav", volume=0.6),
                action("show_dialogue", speaker="Ridge", text="The first ridge is crossed. On to the moonlit steps!", seconds=3),
                action("change_scene", scene="scenes/level2.json"),
            ]),
            block("intro", "How to play", {"type": "scene_start"}, [
                action("show_dialogue", text="Arrows or A/D to run. Space or Z to jump. Hold down and jump to drop through planks.", seconds=5),
            ]),
        ]),
        "level2": event_sheet("level2", "Summit goal", "scene", [
            block("finish", "Finish", {"type": "trigger_enter", "trigger": "finish"}, [
                action("show_dialogue", speaker="Runner", text="The sunrise is worth every spike. You win!", seconds=5),
                action("set_variable", variable="finished", op="set", value=val("bool", bool=True)),
                action("play_sound", path="assets/audio/pickup.wav", volume=0.7),
            ]),
        ]),
        "player": event_sheet("player", "Player", "entity", [
            block("jump", "Jump sound", {"type": "key_pressed", "key": "space"}, [
                action("play_sound", path="assets/audio/jump.wav", volume=0.25),
            ]),
        ]),
        "coin": event_sheet("coin", "Coin pickup", "entity", [
            block("collect", "Collect", {"type": "collision_enter", "other": "player"}, [
                action("destroy_entity"),
                action("set_variable", variable="coins", op="add", value=val("number", number=1)),
                action("play_sound", path="assets/audio/pickup.wav", volume=0.5),
            ]),
        ]),
        "slime": event_sheet("slime", "Slime bump", "entity", [
            block("bump", "Bump", {"type": "collision_enter", "other": "player"}, [
                action("play_sound", path="assets/audio/hurt.wav", volume=0.4),
                action("set_velocity", entity="player", vx=-150, vy=-190),
                action("show_dialogue", text="Ouch! That slime is bouncier than it looks.", seconds=2),
            ]),
        ]),
    }
    for sid, sheet in sheets.items():
        write_json(dest / "events" / f"{sid}.json", sheet)

    write_common(dest, "Sunrise Ridge", "A platformer starter with coyote time, jump buffering, one-way platforms, spikes and coins.")
    return dest


# ---------------------------------------------------------------------------
# Shared project files


def write_common(dest: Path, title: str, blurb: str):
    (dest / "main.lua").write_text(
        "-- LoveForge project entry point. The engine lives in runtime/src and\n"
        "-- can be refreshed with `loveforge update-runtime .`.\n"
        'package.path = "runtime/?.lua;runtime/?/init.lua;" .. package.path\n'
        'require("src.game").boot()\n',
        encoding="utf-8",
    )
    (dest / "conf.lua").write_text(
        "function love.conf(t)\n"
        "  t.identity = \"loveforge-game\"\n"
        "  t.version = \"11.5\"\n"
        "  t.console = false\n"
        "  t.window.title = \"" + title + "\"\n"
        "  t.window.resizable = true\n"
        "  t.window.minwidth = 320\n"
        "  t.window.minheight = 180\n"
        "  t.modules.physics = false\n"
        "  t.modules.joystick = false\n"
        "  t.modules.touch = false\n"
        "  t.modules.video = false\n"
        "end\n",
        encoding="utf-8",
    )
    (dest / "README.md").write_text(
        f"# {title}\n\n{blurb}\n\n"
        "This project was created with LoveForge and targets LÖVE 11.5.\n\n"
        "- Open the folder in LoveForge: `loveforge .`\n"
        "- Play: `loveforge play .` or `love .`\n"
        "- Edit event sheets under `events/`; the editor compiles them to `scripts/events/*.lua`.\n"
        "- Refresh the engine: `loveforge update-runtime .`\n\n"
        "The project is a normal LÖVE game: `main.lua` loads the engine from `runtime/`.\n",
        encoding="utf-8",
    )
    (dest / ".gitignore").write_text(
        "dist/\n.loveforge/\nloveforge-state/\n*.love\n", encoding="utf-8"
    )


# ---------------------------------------------------------------------------
# Branding


def make_branding():
    img = canvas(256, 256, (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    rect(d, 24, 24, 231, 231, (27, 31, 48))
    rect(d, 32, 32, 223, 223, (36, 41, 62))
    # Pixel heart.
    heart = [
        "  ####    ####  ",
        " ######  ###### ",
        "################",
        "################",
        "################",
        " ############## ",
        "  ############  ",
        "   ##########   ",
        "    ########    ",
        "     ######     ",
        "      ####      ",
        "       ##       ",
    ]
    scale = 9
    ox, oy = 24, 48
    for y, row in enumerate(heart):
        for x, ch in enumerate(row):
            if ch == "#":
                rect(d, ox + x * scale, oy + y * scale, ox + (x + 1) * scale - 1, oy + (y + 1) * scale - 1, (232, 92, 118))
    # Spark / anvil accent.
    rect(d, 20, 214, 236, 222, (56, 208, 182))
    rect(d, 20, 232, 120, 238, (56, 208, 182))
    img.save(ASSETS / "branding" / "icon.png")
    (ROOT / "resources").mkdir(exist_ok=True)
    img.save(ROOT / "resources" / "icon.png")
    small = img.resize((64, 64), Image.NEAREST)
    for tmpl in ("topdown-rpg", "platformer"):
        p = TEMPLATES / tmpl / "resources"
        p.mkdir(parents=True, exist_ok=True)
        small.save(p / "icon.png")


def main():
    ASSETS.mkdir(exist_ok=True)
    (ASSETS / "branding").mkdir(exist_ok=True)
    topdown = make_topdown()
    platformer = make_platformer()
    make_branding()
    runtime = ROOT / "runtime"
    for dest in (topdown, platformer):
        target = dest / "runtime"
        if target.exists():
            shutil.rmtree(target)
        shutil.copytree(runtime, target, ignore=shutil.ignore_patterns("embed.go"))
    print("generated", topdown)
    print("generated", platformer)


if __name__ == "__main__":
    main()
