-- Grid collision for tilemaps. The solver is axis-separated and
-- sub-stepped so fast entities cannot tunnel through thin walls.
local collision = {}

local EPS = 0.001
local floor = math.floor

local function bounds(scene)
  return scene.size.width, scene.size.height, scene.tileSize
end

local function at(scene, tx, ty)
  local w, h = bounds(scene)
  if tx < 0 or ty < 0 or tx >= w or ty >= h then
    if scene.boundsSolid then return 1 end
    return 0
  end
  return scene.grid[ty * w + tx + 1] or 0
end

local function solid(scene, tx, ty) return at(scene, tx, ty) == 1 end
local function oneWay(scene, tx, ty) return at(scene, tx, ty) == 2 end
local function hazard(scene, tx, ty) return at(scene, tx, ty) == 3 end

-- Decorative layers (Decor, Foreground/Overhead) never collide; solidity
-- comes from the Ground layer and the explicit Collision layer only.
local function isDecorative(layer)
  local lname = string.lower(layer.name or "")
  return lname:find("decor", 1, true) ~= nil
    or lname:find("foreground", 1, true) ~= nil
    or lname:find("overhead", 1, true) ~= nil
end

-- Build the merged collision grid: collision layers plus per-tile flags.
function collision.build(scene)
  local w, h = scene.size.width, scene.size.height
  local g = {}
  for i = 1, w * h do g[i] = 0 end
  for _, layer in ipairs(scene.layers) do
    if layer.type == "collision" then
      for i = 1, math.min(#layer.data, w * h) do
        local v = layer.data[i] or 0
        if v == 1 then
          g[i] = 1
        elseif v == 2 or v == 3 then
          if g[i] ~= 1 then g[i] = v end
        end
      end
    elseif layer.type == "tile" and not isDecorative(layer) then
      local ts = scene.tilesets[layer.tileset]
      if ts and ts.defs then
        for i = 1, math.min(#layer.data, w * h) do
          local def = ts.defs[layer.data[i]]
          if def then
            if def.solid then
              g[i] = 1
            elseif def.oneWay and g[i] ~= 1 then
              g[i] = 2
            elseif def.hazard and (g[i] == 0 or g[i] == 2) then
              g[i] = 3
            end
          end
        end
      end
    end
  end
  scene.grid = g
end

function collision.codeAt(scene, px, py)
  local w, h, ts = bounds(scene)
  local tx, ty = floor(px / ts), floor(py / ts)
  return at(scene, tx, ty)
end

local function cells(e, scene)
  local w, h, ts = bounds(scene)
  local x0 = floor(e.x / ts)
  local y0 = floor(e.y / ts)
  local x1 = floor((e.x + e.w - EPS) / ts)
  local y1 = floor((e.y + e.h - EPS) / ts)
  return x0, y0, x1, y1, w, h, ts
end

function collision.overlapsCode(scene, e, code)
  local x0, y0, x1, y1 = cells(e, scene)
  for ty = y0, y1 do
    for tx = x0, x1 do
      if at(scene, tx, ty) == code then return true end
    end
  end
  return false
end

function collision.onGround(scene, e)
  local _, _, _, _, w, h, ts = cells(e, scene)
  local y0 = floor((e.y + e.h) / ts)
  local y1 = floor((e.y + e.h + 1.5) / ts)
  local x0 = floor((e.x + 0.5) / ts)
  local x1 = floor((e.x + e.w - 0.5) / ts)
  for ty = y0, y1 do
    for tx = x0, x1 do
      local c = at(scene, tx, ty)
      if c == 1 then return true end
      if c == 2 then
        -- One-way is ground only when the feet are at its top.
        local top = ty * ts
        if e.y + e.h <= top + 1.5 and e.y + e.h >= top - 1.5 then return true end
      end
    end
  end
  return false
end

local function resolveX(e, scene, dir)
  local x0, y0, x1, y1, w, h, ts = cells(e, scene)
  local resolved = false
  if dir > 0 then
    local best = nil
    for ty = y0, y1 do
      for tx = x1, x0, -1 do
        if solid(scene, tx, ty) then
          local edge = tx * ts
          if best == nil or edge < best then best = edge end
        end
      end
    end
    if best then
      e.x = best - e.w
      resolved = true
    end
  else
    local best = nil
    for ty = y0, y1 do
      for tx = x0, x1 do
        if solid(scene, tx, ty) then
          local edge = (tx + 1) * ts
          if best == nil or edge > best then best = edge end
        end
      end
    end
    if best then
      e.x = best
      resolved = true
    end
  end
  return resolved
end

local function resolveY(e, scene, dir, oldBottom, allowOneWay)
  local x0, y0, x1, y1, w, h, ts = cells(e, scene)
  if dir > 0 then
    local best = nil
    for ty = y0, y1 do
      for tx = x0, x1 do
        local c = at(scene, tx, ty)
        if c == 1 then
          local top = ty * ts
          if best == nil or top < best then best = top end
        elseif c == 2 and allowOneWay then
          local top = ty * ts
          if oldBottom <= top + 0.6 and e.y + e.h > top then
            if best == nil or top < best then best = top end
          end
        end
      end
    end
    if best then
      e.y = best - e.h
      e.onGround = true
      return true
    end
  else
    local best = nil
    for ty = y0, y1 do
      for tx = x0, x1 do
        if solid(scene, tx, ty) then
          local bottom = (ty + 1) * ts
          if best == nil or bottom > best then best = bottom end
        end
      end
    end
    if best then
      e.y = best
      return true
    end
  end
  return false
end

-- Move an entity with collision. Returns hitX, hitY, ground.
function collision.move(e, dx, dy, scene)
  local ts = scene.tileSize
  local step = math.max(1, ts * 0.5)
  local hitX, hitY = false, false

  local remaining = dx
  local guard = 0
  while math.abs(remaining) > 1e-6 and guard < 64 do
    guard = guard + 1
    local s = math.max(-step, math.min(step, remaining))
    e.x = e.x + s
    remaining = remaining - s
    local dir = s > 0 and 1 or -1
    local iters = 0
    while resolveX(e, scene, dir) and iters < 8 do
      iters = iters + 1
      hitX = true
      remaining = 0
    end
  end

  e.onGround = false
  local oldBottom = e.y + e.h
  remaining = dy
  guard = 0
  while math.abs(remaining) > 1e-6 and guard < 128 do
    guard = guard + 1
    local s = math.max(-step, math.min(step, remaining))
    oldBottom = e.y + e.h
    e.y = e.y + s
    remaining = remaining - s
    local dir = s > 0 and 1 or -1
    local iters = 0
    while resolveY(e, scene, dir, oldBottom, e.dropOneWay ~= true and (e.ignoreOneWay or 0) <= 0) and iters < 8 do
      iters = iters + 1
      hitY = true
      remaining = 0
    end
  end
  if dy >= 0 and not e.onGround then
    e.onGround = collision.onGround(scene, e)
  end
  return hitX, hitY, e.onGround
end

function collision.hazardAt(scene, e)
  return collision.overlapsCode(scene, e, 3)
end

function collision.rectOverlap(a, b)
  return a.x < b.x + b.w and a.x + a.w > b.x and a.y < b.y + b.h and a.y + a.h > b.y
end

return collision
