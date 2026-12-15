-- Sprite animation: named clips over a grid-sliced or packed spritesheet.
--
-- Grid mode (default): frame indices address uniform cells of
-- frameWidth x frameHeight starting at (margin, margin) with `spacing`
-- pixels between cells.
-- Packed mode: when sprite.slices is non-empty, frame indices address
-- slices (1-based) with their own rectangles and pivots.
--
-- Clips may define per-frame durations (seconds, parallel to frames) or a
-- uniform fps, loop or clamp at the end, and fire named signal events
-- when playback enters specific frame positions.

local animation = {}

local function framesOf(e, name)
  local sp = e.sprite
  if not sp or not sp.animations then return nil end
  local a = sp.animations[name]
  if a and a.frames and #a.frames > 0 then return a end
  return nil
end

function animation.has(e, name) return framesOf(e, name) ~= nil end

local function fireEvents(e, a, index)
  if not a.events then return end
  local game = e.scene and e.scene.game
  if not game or not game.events then return end
  for _, ev in ipairs(a.events) do
    if ev.frame == index and ev.name and ev.name ~= "" then
      game.events:dispatch("signal", e, ev.name, e)
    end
  end
end

function animation.set(e, name)
  if not e.anim then e.anim = { name = "", time = 0, frame = 1 } end
  if e.anim.name == name then return end
  e.anim.name = name
  e.anim.time = 0
  e.anim.frame = 1
  e.animDone = false
  local a = framesOf(e, name)
  if a then fireEvents(e, a, 1) end
end

-- current picks a clip for a base state and facing, with fallbacks:
-- base_facing -> base -> facing -> sprite.default -> any clip.
function animation.current(e, base, facing)
  facing = facing or e.facing or "down"
  local sp = e.sprite
  local candidates = { base .. "_" .. facing, base, facing }
  if sp and sp.default and sp.default ~= "" then
    candidates[#candidates + 1] = sp.default
  end
  for _, candidate in ipairs(candidates) do
    if framesOf(e, candidate) then return candidate end
  end
  if sp and sp.animations then
    for name in pairs(sp.animations) do
      if framesOf(e, name) then return name end
    end
  end
  return nil
end

local function frameDuration(a, index)
  if a.frameDurations and a.frameDurations[index] and a.frameDurations[index] > 0 then
    return a.frameDurations[index]
  end
  local fps = a.fps or 8
  if fps > 0 then return 1 / fps end
  return 0
end

function animation.update(e, dt)
  if not e.anim then return end
  local a = framesOf(e, e.anim.name)
  if not a then return end
  e.anim.time = e.anim.time + dt
  local guard = 0
  while guard < 64 do
    guard = guard + 1
    local dur = frameDuration(a, e.anim.frame)
    if dur <= 0 or e.anim.time < dur then break end
    e.anim.time = e.anim.time - dur
    if e.anim.frame < #a.frames then
      e.anim.frame = e.anim.frame + 1
      fireEvents(e, a, e.anim.frame)
    elseif a.loop == false then
      e.animDone = true
      e.anim.time = 0
      break
    else
      e.anim.frame = 1
      fireEvents(e, a, 1)
    end
  end
end

function animation.finished(e)
  return e.animDone == true
end

-- rect returns the source rectangle for the entity's current frame index
-- (a frame-list value: grid cell number or packed slice index).
function animation.rectForIndex(e, frameIndex)
  local sp = e.sprite
  if not sp then return nil end
  local img = e.image
  if sp.slices and #sp.slices > 0 then
    local idx = math.max(1, math.min(frameIndex or 1, #sp.slices))
    local s = sp.slices[idx]
    return { x = s.x or 0, y = s.y or 0, w = s.w or 16, h = s.h or 16 }
  end
  local fw, fh = sp.frameWidth or 16, sp.frameHeight or 16
  local margin, spacing = sp.margin or 0, sp.spacing or 0
  local columns = 1
  if img and fw > 0 then
    local iw = img:getWidth()
    columns = math.max(1, math.floor((iw - margin + spacing) / (fw + spacing)))
  end
  local col = (frameIndex - 1) % columns
  local row = math.floor((frameIndex - 1) / columns)
  return {
    x = margin + col * (fw + spacing),
    y = margin + row * (fh + spacing),
    w = fw, h = fh,
  }
end

function animation.rect(e)
  local sp = e.sprite
  if not sp then return nil end
  local a = framesOf(e, e.anim and e.anim.name or "")
  local frameIndex = 1
  if a then
    frameIndex = a.frames[math.max(1, math.min(e.anim and e.anim.frame or 1, #a.frames))]
  end
  return animation.rectForIndex(e, frameIndex)
end

-- pivot returns the anchor (fractions of the current frame) that aligns
-- with the entity's position: the slice pivot in packed mode, the sprite
-- pivot in grid mode.
function animation.pivot(e)
  local sp = e.sprite
  if not sp then return 0, 0 end
  if sp.slices and #sp.slices > 0 then
    local a = framesOf(e, e.anim and e.anim.name or "")
    local frameIndex = 1
    if a then
      frameIndex = a.frames[math.max(1, math.min(e.anim and e.anim.frame or 1, #a.frames))]
    end
    local idx = math.max(1, math.min(frameIndex or 1, #sp.slices))
    local s = sp.slices[idx]
    return s.pivotX or 0, s.pivotY or 0
  end
  return sp.pivotX or 0, sp.pivotY or 0
end

function animation.playing(e)
  local a = framesOf(e, e.anim and e.anim.name or "")
  return a ~= nil
end

return animation
