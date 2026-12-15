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

function assets.sound(path)
  if not path or path == "" then return nil end
  if assets.sounds[path] then return assets.sounds[path] end
  if assets.failed[path] then return nil end
  local ok, src = pcall(love.audio.newSource, path, "static")
  if not ok then
    assets.failed[path] = true
    log.warn("missing sound %s: %s", path, tostring(src))
    return nil
  end
  assets.sounds[path] = src
  return src
end

function assets.play(path, volume, loop)
  local base = assets.sound(path)
  if not base then return end
  local src = base:clone()
  src:setVolume(volume or 1)
  src:setLooping(loop or false)
  local ok, err = pcall(src.play, src)
  if not ok then log.warn("could not play %s: %s", path, tostring(err)) end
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
