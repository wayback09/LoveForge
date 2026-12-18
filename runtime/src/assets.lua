local log = require("src.log")

local assets = {
  images = {},
  sounds = {},
  fonts = {},
  failed = {},
}

function assets.clear()
  assets.images = {}
  assets.sounds = {}
  assets.fonts = {}
  assets.failed = {}
end

function assets.image(path)
  if not path or path == "" then return nil end
  if assets.images[path] then return assets.images[path] end
  if assets.failed[path] then return nil end
  local ok, img = pcall(love.graphics.newImage, path)
  if not ok then
    assets.failed[path] = true
    log.warn("missing image %s: %s", path, tostring(img))
    return nil
  end
  img:setFilter("nearest", "nearest")
  assets.images[path] = img
  return img
end

function assets.sound(path, stream)
  if not path or path == "" then return nil end
  -- Streaming sources decode on the fly (long music); static sources are
  -- fully decoded into RAM (short SFX). Cache them separately.
  local key = path .. "|" .. (stream and "stream" or "static")
  if assets.sounds[key] then return assets.sounds[key] end
  if assets.failed[key] then return nil end
  local ok, src = pcall(love.audio.newSource, path, stream and "stream" or "static")
  if not ok then
    assets.failed[key] = true
    log.warn("missing sound %s: %s", path, tostring(src))
    return nil
  end
  assets.sounds[key] = src
  return src
end

function assets.play(path, volume, loop, stream)
  local base = assets.sound(path, stream)
  if not base then return end
  local src = base:clone()
  src:setVolume(volume or 1)
  src:setLooping(loop or false)
  local ok, err = pcall(src.play, src)
  if not ok then log.warn("could not play %s: %s", path, tostring(err)) end
end

local function radialImage(size)
  local data = love.image.newImageData(size, size)
  local c = (size - 1) / 2
  for y = 0, size - 1 do
    for x = 0, size - 1 do
      local dx, dy = (x - c) / c, (y - c) / c
      local d = math.sqrt(dx * dx + dy * dy)
      local a = math.max(0, 1 - d)
      data:setPixel(x, y, 1, 1, 1, a * a)
    end
  end
  local img = love.graphics.newImage(data)
  img:setFilter("linear", "linear")
  return img
end

-- Soft round sprite for particles (generated, no asset file needed).
function assets.particleImage()
  if not assets._particleImage then assets._particleImage = radialImage(64) end
  return assets._particleImage
end

-- Larger radial gradient used for light glows.
function assets.glowImage()
  if not assets._glowImage then assets._glowImage = radialImage(128) end
  return assets._glowImage
end

function assets.font(size)
  size = math.floor(size or 12)
  if assets.fonts[size] then return assets.fonts[size] end
  local f = love.graphics.newFont(size)
  f:setFilter("nearest", "nearest")
  assets.fonts[size] = f
  return f
end

return assets
