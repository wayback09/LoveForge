local assets = require("src.assets")

local tilemap = {}

local floor = math.floor

function tilemap.source(ts, id)
  local tw, th = ts.tileWidth, ts.tileHeight
  local col = (id - 1) % ts.columns
  local row = floor((id - 1) / ts.columns)
  local x = (ts.margin or 0) + col * (tw + (ts.spacing or 0))
  local y = (ts.margin or 0) + row * (th + (ts.spacing or 0))
  return x, y, tw, th
end

-- SpriteBatch cache: one batch per tile layer, built once per scene
-- (scene objects are replaced wholesale on reload, so no invalidation
-- bookkeeping is needed). Falls back to per-tile draws if batching fails.
local function layerBatch(scene, layer, ts, image)
  scene._spriteBatches = scene._spriteBatches or {}
  local cached = scene._spriteBatches[layer]
  if cached then return cached end
  local tw, th = ts.tileWidth, ts.tileHeight
  local iw, ih = image:getDimensions()
  local quads = scene.quadCache[ts] or {}
  scene.quadCache[ts] = quads
  local count = 0
  for i = 1, #layer.data do
    local id = layer.data[i] or 0
    if id > 0 and id <= ts.tileCount then count = count + 1 end
  end
  if count == 0 then
    scene._spriteBatches[layer] = false
    return false
  end
  local ok, batch = pcall(love.graphics.newSpriteBatch, image, count)
  if not ok then
    scene._spriteBatches[layer] = false
    return false
  end
  local w = scene.size.width
  for y = 0, scene.size.height - 1 do
    local row = y * w
    for x = 0, w - 1 do
      local id = layer.data[row + x + 1] or 0
      if id > 0 and id <= ts.tileCount then
        local quad = quads[id]
        if not quad then
          local sx, sy = tilemap.source(ts, id)
          quad = love.graphics.newQuad(sx, sy, tw, th, iw, ih)
          quads[id] = quad
        end
        batch:add(quad, x * tw, y * th)
      end
    end
  end
  scene._spriteBatches[layer] = batch
  return batch
end

function tilemap.drawLayer(scene, layer, cam)
  if not layer.visible or layer.type ~= "tile" then return end
  local ts = scene.tilesets[layer.tileset]
  if not ts then return end
  local image = assets.image(ts.image)
  if not image then return end
  local batch = layerBatch(scene, layer, ts, image)
  if batch then
    batch:setColor(1, 1, 1, layer.opacity or 1)
    love.graphics.draw(batch)
    return
  end
  local tw, th = ts.tileWidth, ts.tileHeight
  local vx, vy, vw, vh = cam:view()
  local x0 = math.max(0, floor(vx / tw) - 1)
  local y0 = math.max(0, floor(vy / th) - 1)
  local x1 = math.min(scene.size.width - 1, floor((vx + vw) / tw) + 1)
  local y1 = math.min(scene.size.height - 1, floor((vy + vh) / th) + 1)
  local iw, ih = image:getDimensions()
  local quads = scene.quadCache[ts] or {}
  scene.quadCache[ts] = quads
  love.graphics.setColor(1, 1, 1, layer.opacity or 1)
  for y = y0, y1 do
    local row = y * scene.size.width
    for x = x0, x1 do
      local id = layer.data[row + x + 1] or 0
      if id > 0 and id <= ts.tileCount then
        local quad = quads[id]
        if not quad then
          local sx, sy = tilemap.source(ts, id)
          quad = love.graphics.newQuad(sx, sy, tw, th, iw, ih)
          quads[id] = quad
        end
        love.graphics.draw(image, quad, x * tw, y * th)
      end
    end
  end
  love.graphics.setColor(1, 1, 1, 1)
end

function tilemap.drawLayers(scene, cam, beforeEntities)
  local collisionIndex = 0
  for i, layer in ipairs(scene.layers) do
    if layer.type == "collision" then collisionIndex = i; break end
  end
  for i, layer in ipairs(scene.layers) do
    local overhead = collisionIndex > 0 and i > collisionIndex
    if overhead ~= beforeEntities then
      tilemap.drawLayer(scene, layer, cam)
    end
  end
end

function tilemap.overheadLayers(scene)
  local out = {}
  local collisionIndex = 0
  for i, layer in ipairs(scene.layers) do
    if layer.type == "collision" then collisionIndex = i; break end
  end
  for i, layer in ipairs(scene.layers) do
    if layer.type == "tile" and collisionIndex > 0 and i > collisionIndex then
      out[#out + 1] = layer
    end
  end
  return out
end

return tilemap
