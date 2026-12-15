local util = require("src.util")

local Camera = {}
Camera.__index = Camera

function Camera.new(scene, vw, vh)
  local c = setmetatable({}, Camera)
  c.scene = scene
  c.vw, c.vh = vw, vh
  c.x, c.y = 0, 0
  c.shakeTime = 0
  c.shakePower = 0
  c.zoom = (scene.camera and scene.camera.zoom) or 1
  c.smooth = (scene.camera and scene.camera.smooth) or 6
  c.clamp = not (scene.camera and scene.camera.clamp == false)
  c.target = nil
  local ref = scene.camera and scene.camera.follow or nil
  if ref and ref ~= "" then c.target = scene:findEntity(ref) end
  if not c.target then
    for _, e in ipairs(scene.entities) do
      if e:tag("player") then c.target = e; break end
    end
  end
  c:snap()
  return c
end

function Camera:setTarget(e) self.target = e; self:snap() end

function Camera:shake(power, seconds)
  self.shakePower = math.max(self.shakePower, power or 4)
  self.shakeTime = math.max(self.shakeTime, seconds or 0.25)
end

function Camera:clampTo()
  if not self.clamp then return end
  local w = self.scene.size.width * self.scene.tileSize
  local h = self.scene.size.height * self.scene.tileSize
  if w <= self.vw then
    self.x = (w - self.vw) / 2
  else
    self.x = util.clamp(self.x, 0, w - self.vw)
  end
  if h <= self.vh then
    self.y = (h - self.vh) / 2
  else
    self.y = util.clamp(self.y, 0, h - self.vh)
  end
end

function Camera:snap()
  if self.target and not self.target.dead then
    self.x = self.target.x + self.target.w / 2 - self.vw / 2
    self.y = self.target.y + self.target.h / 2 - self.vh / 2
  end
  self:clampTo()
end

function Camera:update(dt)
  if self.target and not self.target.dead then
    local tx = self.target.x + self.target.w / 2 - self.vw / 2
    local ty = self.target.y + self.target.h / 2 - self.vh / 2
    local k = 1 - math.exp(-self.smooth * dt)
    self.x = util.lerp(self.x, tx, k)
    self.y = util.lerp(self.y, ty, k)
  end
  self:clampTo()
  if self.shakeTime > 0 then
    self.shakeTime = self.shakeTime - dt
    if self.shakeTime <= 0 then self.shakePower = 0 end
  end
end

function Camera:push()
  local ox, oy = 0, 0
  if self.shakeTime > 0 then
    ox = (love.math.random() * 2 - 1) * self.shakePower
    oy = (love.math.random() * 2 - 1) * self.shakePower
  end
  love.graphics.push()
  love.graphics.translate(-math.floor(self.x + ox), -math.floor(self.y + oy))
  if self.zoom ~= 1 then love.graphics.scale(self.zoom, self.zoom) end
end

function Camera:pop() love.graphics.pop() end

function Camera:view()
  return self.x, self.y, self.vw / self.zoom, self.vh / self.zoom
end

return Camera
