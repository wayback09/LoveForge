local collision = require("src.collision")
local input = require("src.input")
local animation = require("src.animation")
local util = require("src.util")
local pathfind = require("src.pathfind")

local Entity = {}
Entity.__index = Entity

local colors = {
  player = { 0.35, 0.78, 1.0 },
  npc = { 1.0, 0.78, 0.35 },
  enemy = { 1.0, 0.4, 0.5 },
  item = { 0.5, 1.0, 0.55 },
  prop = { 0.7, 0.7, 0.8 },
}

function Entity.new(data, scene)
  local e = setmetatable({}, Entity)
  for k, v in pairs(data) do e[k] = v end
  e.scene = scene
  e.x = tonumber(e.x) or 0
  e.y = tonumber(e.y) or 0
  e.w = tonumber(e.w) or 0
  e.h = tonumber(e.h) or 0
  if e.w <= 0 then e.w = (e.sprite and e.sprite.frameWidth) or 16 end
  if e.h <= 0 then e.h = (e.sprite and e.sprite.frameHeight) or 16 end
  e.rotation = tonumber(e.rotation) or 0
  e.facing = e.facing or "down"
  e.properties = e.properties or {}
  e.tags = e.tags or {}
  e.events = e.events or {}
  e.vx, e.vy = 0, 0
  e.onGround = false
  e.coyote = 0
  e.jumpBuffer = 0
  e.dead = false
  e.spawnX, e.spawnY = e.x, e.y
  e.animate = { name = "", time = 0, frame = 1 }
  e.anim = e.animate
  e.preset = e.preset or {}
  e.preset.type = e.preset.type or "none"
  e.collisions = {}
  e.triggers = {}
  if e.sprite then
    e.sprite.image = e.sprite.image or ""
    e.image = require("src.assets").image(e.sprite.image)
    local default = e.sprite.default or "idle"
    local name = animation.current(e, default, e.facing)
    if name then animation.set(e, name) end
  end
  return e
end

function Entity:tag(name)
  for _, t in ipairs(self.tags or {}) do if t == name then return true end end
  return false
end

function Entity:center()
  return self.x + self.w / 2, self.y + self.h / 2
end

function Entity:isMoving()
  return math.abs(self.vx) > 1 or math.abs(self.vy) > 1
end

function Entity:moveBy(dx, dy)
  return collision.move(self, dx, dy, self.scene)
end

function Entity:setAnimation(name)
  if animation.has(self, name) then animation.set(self, name) end
end

function Entity:applyPreset(dt)
  local p = self.preset or {}
  local kind = p.type or "none"
  if kind == "top_down_rpg" then
    local speed = p.speed or 84
    local accel = p.accel or 900
    local friction = p.friction or 1100
    local ax, ay = input.axis(p.eightWay == true)
    local tx, ty = ax * speed, ay * speed
    self.vx = util.approach(self.vx, tx, (ax ~= 0 and accel or friction) * dt)
    self.vy = util.approach(self.vy, ty, (ay ~= 0 and accel or friction) * dt)
    if math.abs(self.vx) < 0.5 then self.vx = 0 end
    if math.abs(self.vy) < 0.5 then self.vy = 0 end
    local hitX, hitY = self:moveBy(self.vx * dt, self.vy * dt)
    if hitX then self.vx = 0 end
    if hitY then self.vy = 0 end
    if ax ~= 0 or ay ~= 0 then
      if math.abs(ax) >= math.abs(ay) then
        self.facing = ax > 0 and "right" or "left"
      else
        self.facing = ay > 0 and "down" or "up"
      end
      local n = animation.current(self, "walk", self.facing)
      if n then animation.set(self, n) end
    else
      local n = animation.current(self, "idle", self.facing)
      if n then animation.set(self, n) end
    end
  elseif kind == "platformer" then
    local speed = p.speed or 115
    local accel = p.accel or 1200
    local friction = p.friction or 1700
    local gravity = p.gravity or 1400
    local jumpSpeed = p.jumpSpeed or 340
    local coyoteTime = p.coyoteTime or 0.1
    local jumpBufferTime = p.jumpBuffer or 0.12
    local maxFall = p.maxFall or 650
    local scale = p.gravityScale or 1
    local ax = input.axis(false)
    local target = ax * speed
    self.vx = util.approach(self.vx, target, (ax ~= 0 and accel or friction) * dt)
    if ax ~= 0 then self.facing = ax > 0 and "right" or "left" end
    if self.onGround then
      self.coyote = coyoteTime
      if self.vy > 0 then self.vy = 0 end
    else
      self.coyote = math.max(0, self.coyote - dt)
    end
    if input.pressed("jump") then self.jumpBuffer = jumpBufferTime else self.jumpBuffer = math.max(0, self.jumpBuffer - dt) end
    if input.down("down") and input.pressed("jump") then
      self.ignoreOneWay = 0.2
      self.jumpBuffer = 0
    end
    if self.ignoreOneWay and self.ignoreOneWay > 0 then self.ignoreOneWay = self.ignoreOneWay - dt end
    if self.jumpBuffer > 0 and self.coyote > 0 then
      self.vy = -jumpSpeed
      self.jumpBuffer = 0
      self.coyote = 0
      self.onGround = false
      self.jumped = true
    end
    if self.jumped and not input.down("jump") and self.vy < 0 then
      self.vy = self.vy * 0.45
      self.jumped = false
    elseif input.down("jump") and self.vy >= 0 then
      self.jumped = false
    end
    self.vy = self.vy + gravity * scale * dt
    if self.vy > maxFall then self.vy = maxFall end
    local hitX, hitY, ground = self:moveBy(self.vx * dt, self.vy * dt)
    if hitX then self.vx = 0 end
    if hitY then self.vy = 0 end
    if ground then self.onGround = true end
    local n
    if not self.onGround then
      n = animation.current(self, self.vy < 0 and "jump" or "fall", self.facing)
      if not n then n = animation.current(self, "idle", self.facing) end
    elseif math.abs(self.vx) > 8 then
      n = animation.current(self, "walk", self.facing)
    else
      n = animation.current(self, "idle", self.facing)
    end
    if n then animation.set(self, n) end
  end
end

-- Built-in behaviors (GDevelop-style components) run after the preset.
function Entity:applyBehaviors(dt)
  if not self.behaviors then return end
  self._behState = self._behState or {}
  for i, b in ipairs(self.behaviors) do
    local st = self._behState[i] or {}
    self._behState[i] = st
    local kind = b.type or "none"
    if kind == "patrol" then
      local speed = b.speed or 40
      local dist = b.distance or 48
      st.dir = st.dir or 1
      if self.x > self.spawnX + dist then st.dir = -1
      elseif self.x < self.spawnX - dist then st.dir = 1 end
      self.facing = st.dir > 0 and "right" or "left"
      local hitX = self:moveBy(st.dir * speed * dt, 0)
      -- Reverse at walls/ledges too, not only at the patrol range ends,
      -- otherwise an enemy pressed against a step would grind in place.
      if hitX then st.dir = -st.dir end
      local n = animation.current(self, "walk", self.facing)
      if n then animation.set(self, n) end
    elseif kind == "bob" then
      local period = b.period or 2
      local amount = b.amount or 6
      local t = (self.scene and self.scene.time) or 0
      self.y = self.spawnY + math.sin(t / period * math.pi * 2) * amount
    elseif kind == "spin" then
      self.rotation = (self.rotation + (b.speed or 90) * dt) % 360
    elseif kind == "draggable" then
      local game = self.scene and self.scene.game
      if game and game.mouseWorld then
        local mx, my = game:mouseWorld()
        local down = love.mouse.isDown(1)
        if down and not st.drag and mx >= self.x and mx <= self.x + self.w
          and my >= self.y and my <= self.y + self.h then
          st.drag = true
          st.ox, st.oy = mx - self.x, my - self.y
        end
        if st.drag and down then
          self.x, self.y = mx - st.ox, my - st.oy
          self.vx, self.vy = 0, 0
        elseif not down then
          st.drag = false
        end
      end
    elseif kind == "seek" then
      -- Chase a target entity/tag over the collision grid (A*). Best
      -- suited to top-down movement (preset none/top_down_rpg): gravity
      -- is not modelled, waypoints are tile centres.
      local scene = self.scene
      local target = scene and b.target and b.target ~= "" and scene:findEntity(b.target) or nil
      if target and not target.dead then
        st.timer = (st.timer or 0) - dt
        local tcx, tcy = target:center()
        local needPath = not st.path or #st.path == 0 or st.timer <= 0
        if needPath then
          st.timer = b.period and b.period > 0 and b.period or 0.5
          local scx, scy = self:center()
          st.path = pathfind.find(scene, scx, scy, tcx, tcy)
        end
        if st.path and #st.path > 0 then
          local wp = st.path[1]
          local dx = wp.x - self.w / 2 - self.x
          local dy = wp.y - self.h / 2 - self.y
          local dist = math.sqrt(dx * dx + dy * dy)
          if dist < 6 then
            table.remove(st.path, 1)
          else
            local step = (b.speed or 60) * dt
            if step > dist then step = dist end
            self.vx, self.vy = dx / dist * (b.speed or 60), dy / dist * (b.speed or 60)
            self:moveBy(dx / dist * step, dy / dist * step)
            if math.abs(dx) >= math.abs(dy) then
              self.facing = dx > 0 and "right" or "left"
            else
              self.facing = dy > 0 and "down" or "up"
            end
            local n = animation.current(self, "walk", self.facing)
            if n then animation.set(self, n) end
          end
        end
      end
    elseif kind == "emit" then
      local assets = require("src.assets")
      if not st.ps then
        local ok, ps = pcall(love.graphics.newParticleSystem, assets.particleImage(), 256)
        if ok then
          st.ps = ps
          local life = (b.amount and b.amount > 0) and b.amount or 1
          ps:setParticleLifetime(life * 0.5, life)
          local spd = b.speed or 60
          ps:setSpeed(spd * 0.4, spd)
          if ps.setSpread then ps:setSpread(math.pi)
          elseif ps.setDirectionalSpreading then ps:setDirectionalSpreading(math.pi) end
          -- 11.5: setColors (buffer); 12.0 renamed it to setColor.
          if ps.setColors then ps:setColors(1, 1, 1, 1)
          elseif ps.setColor then ps:setColor(1, 1, 1, 1) end
          if ps.setEmitterRate then ps:setEmitterRate(b.period or 20)
          elseif ps.setEmissionRate then ps:setEmissionRate(b.period or 20) end
        end
      end
      if st.ps then
        local cx, cy = self:center()
        st.ps:setPosition(cx, cy)
        st.ps:update(dt)
      end
    elseif kind == "light" then
      -- Visual only: glows are drawn by game.lua after the darkness pass.
    elseif kind == "health_regen" then
      local p = self.properties or {}
      local hp, maxhp = tonumber(p.health), tonumber(p.maxHealth)
      if hp ~= nil and maxhp ~= nil and hp < maxhp then
        p.health = math.min(maxhp, hp + (b.speed or 1) * dt)
      end
    end
  end
end

function Entity:update(dt)
  if self.dead then return end
  local kind = (self.preset and self.preset.type) or "none"
  if kind ~= "none" then self:applyPreset(dt) end
  self:applyBehaviors(dt)
  if collision.hazardAt(self.scene, self) then
    self.scene:onHazard(self)
  end
  if self.y > self.scene.size.height * self.scene.tileSize + 96 then
    self.scene:onHazard(self)
  end
  animation.update(self, dt)
end

function Entity:draw()
  if self.dead then return end
  if self.image and self.sprite then
    local rect = animation.rect(self)
    local fw = rect.w
    local fh = rect.h
    local sx = self.w / fw
    local sy = self.h / fh
    local ox = self.sprite.offsetX or 0
    local oy = self.sprite.offsetY or 0
    local pivX, pivY = animation.pivot(self)
    -- Anchor the frame at its pivot: the pivot point sits exactly at the
    -- entity position (+ draw offset), whatever the frame size is.
    local dx = self.x + ox - pivX * self.w
    local dy = self.y + oy - pivY * self.h
    local faceFlip = self.facing == "left" and not animation.has(self, "walk_left")
    local flipX = (self.sprite.flipX == true) ~= faceFlip
    local flipY = self.sprite.flipY == true
    local originX = flipX and dx + self.w or dx
    local originY = flipY and dy + self.h or dy
    love.graphics.setColor(1, 1, 1, 1)
    love.graphics.draw(self.image, love.graphics.newQuad(rect.x, rect.y, fw, fh, self.image:getDimensions()),
      originX, originY, self.rotation, flipX and -sx or sx, flipY and -sy or sy)
  else
    local c = colors[self.kind or ""] or colors.prop
    love.graphics.setColor(c[1], c[2], c[3], 1)
    love.graphics.rectangle("fill", self.x, self.y, self.w, self.h, 2, 2)
    love.graphics.setColor(0, 0, 0, 0.35)
    love.graphics.rectangle("line", self.x + 0.5, self.y + 0.5, self.w - 1, self.h - 1, 2, 2)
  end
  if self._behState then
    love.graphics.setColor(1, 1, 1, 1)
    for i, b in ipairs(self.behaviors or {}) do
      local st = self._behState[i]
      if b.type == "emit" and st and st.ps then
        love.graphics.draw(st.ps)
      end
    end
  end
  love.graphics.setColor(1, 1, 1, 1)
end

function Entity:property(name)
  return self.properties[name]
end

function Entity:setProperty(name, value)
  self.properties[name] = value
end

function Entity:alive() return not self.dead end

return Entity
