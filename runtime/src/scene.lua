local json = require("src.json")
local util = require("src.util")
local log = require("src.log")
local Entity = require("src.entity")
local collision = require("src.collision")
local tilemap = require("src.tilemap")
local Camera = require("src.camera")

local Scene = {}
Scene.__index = Scene

local function loadTileset(project, path)
  local data, err = json.decodeFile(path)
  if not data then return nil, err end
  local ts = data
  ts.defs = {}
  for _, def in ipairs(ts.tiles or {}) do ts.defs[def.id] = def end
  return ts
end

local function templateFor(project, id)
  for _, e in ipairs(project.entityTemplates or {}) do
    if e.id == id then return e end
  end
  return nil
end

function Scene.load(game, project, path)
  local data, err = json.decodeFile(path)
  if not data then return nil, err end
  local s = setmetatable({}, Scene)
  s.game, s.project, s.path = game, project, path
  s.id = data.id or "scene"
  s.name = data.name or s.id
  s.size = data.size or { width = 40, height = 23 }
  s.tileSize = data.tileSize or project.tileSize or 16
  s.background = data.background or ""
  s.darkness = tonumber(data.darkness) or 0
  s.layers = data.layers or {}
  s.triggers = data.triggers or {}
  s.variables = data.variables or {}
  s.camera = data.camera or {}
  s.events = data.events or {}
  s.boundsSolid = data.bounds ~= "open"
  s.tilesets = {}
  s.quadCache = {}
  s.entities = {}
  s.time = 0

  for _, layer in ipairs(s.layers) do
    if not layer.data then layer.data = {} end
    if layer.type == "tile" and layer.tileset and layer.tileset ~= "" and not s.tilesets[layer.tileset] then
      local ts, terr = loadTileset(project, layer.tileset)
      if not ts then return nil, "tileset " .. tostring(layer.tileset) .. ": " .. tostring(terr) end
      s.tilesets[layer.tileset] = ts
    end
  end

  collision.build(s)

  for i, raw in ipairs(data.entities or {}) do
    local def = raw
    if raw.template then
      local t = templateFor(project, raw.template)
      if not t then return nil, "unknown entity template " .. tostring(raw.template) end
      def = util.merge(t, raw)
      -- Zero means "inherit" in the editor format: an instance with w/h = 0
      -- must keep the template size, not collapse to a point.
      if not def.w or def.w == 0 then def.w = t.w end
      if not def.h or def.h == 0 then def.h = t.h end
    end
    if not def.id or def.id == "" then def.id = "entity_" .. i end
    local e = Entity.new(def, s)
    e.scene = s
    s.entities[#s.entities + 1] = e
  end

  s.cameraObj = Camera.new(s, game.vw, game.vh)
  return s
end

function Scene:findEntity(ref)
  if ref == nil or ref == "" or ref == "self" then return nil end
  for _, e in ipairs(self.entities) do
    if not e.dead and (e.id == ref or e.name == ref) then return e end
  end
  for _, e in ipairs(self.entities) do
    if not e.dead and e:tag(ref) then return e end
  end
  return nil
end

function Scene:player()
  for _, e in ipairs(self.entities) do
    if not e.dead and e:tag("player") then return e end
  end
  return nil
end

function Scene:spawn(prefab, x, y)
  local t = templateFor(self.project, prefab)
  if not t then
    log.warn("unknown spawn prefab %s", tostring(prefab))
    return nil
  end
  local def = util.copy(t)
  def.x, def.y = x or 0, y or 0
  def.id = prefab .. "_" .. tostring(#self.entities + 1)
  local e = Entity.new(def, self)
  e.scene = self
  self.entities[#self.entities + 1] = e
  if self.game and self.game.events then self.game.events:bind(self) end
  return e
end

function Scene:onHazard(e)
  if not e or e.dead then return end
  if self.game and self.game.hurt then self.game:hurt(e) end
  e.x, e.y = e.spawnX, e.spawnY
  e.vx, e.vy = 0, 0
  e.onGround = false
  e.coyote = 0
  e.jumpBuffer = 0
  if self.cameraObj then self.cameraObj:snap() end
end

function Scene:updateTriggers(e)
  if e.dead then return end
  for _, t in ipairs(self.triggers) do
    local enabled = t.enabled ~= false
    if enabled then
      local inside = util.aabb(e, t)
      local was = e.triggers[t] == true
      if inside and not was then
        e.triggers[t] = true
        if not (t.once and t.fired) then
          if t.once then t.fired = true end
          if self.game.events then self.game.events:dispatch("trigger_enter", e, t) end
          if t.event and t.event ~= "" and self.game.events then
            self.game.events:dispatch("signal", nil, t.event, t)
          end
        end
      elseif not inside and was then
        e.triggers[t] = nil
        if self.game.events then self.game.events:dispatch("trigger_exit", e, t) end
      end
    end
  end
end

function Scene:updateCollisions()
  local es = self.entities
  for i = 1, #es do
    local a = es[i]
    if not a.dead then
      for j = i + 1, #es do
        local b = es[j]
        if not b.dead then
          local hit = util.aabb(a, b)
          local had = a.collisions[b] == true
          if hit and not had then
            a.collisions[b] = true
            b.collisions[a] = true
            if self.game.events then
              self.game.events:dispatch("collision_enter", a, b)
              self.game.events:dispatch("collision_enter", b, a)
            end
          elseif not hit and had then
            a.collisions[b] = nil
            b.collisions[a] = nil
            if self.game.events then
              self.game.events:dispatch("collision_exit", a, b)
              self.game.events:dispatch("collision_exit", b, a)
            end
          end
        end
      end
      for other in pairs(a.collisions) do
        if other.dead then a.collisions[other] = nil end
      end
    end
  end
end

function Scene:update(dt)
  self.time = self.time + dt
  for _, e in ipairs(self.entities) do
    e:update(dt)
    self:updateTriggers(e)
  end
  self:updateCollisions()
  if self.cameraObj then self.cameraObj:update(dt) end
end

function Scene:drawEntities()
  local list = {}
  for _, e in ipairs(self.entities) do
    if not e.dead then list[#list + 1] = e end
  end
  table.sort(list, function(a, b)
    if a.y + a.h == b.y + b.h then return a.x < b.x end
    return a.y + a.h < b.y + b.h
  end)
  for _, e in ipairs(list) do e:draw() end
end

function Scene:draw(cam)
  tilemap.drawLayers(self, cam, true)
  self:drawEntities()
  tilemap.drawLayers(self, cam, false)
end

function Scene:drawTriggers()
  for _, t in ipairs(self.triggers) do
    if t.enabled ~= false then
      love.graphics.setColor(0.2, 0.95, 0.8, 0.18)
      love.graphics.rectangle("fill", t.x, t.y, t.w, t.h)
      love.graphics.setColor(0.2, 0.95, 0.8, 0.9)
      love.graphics.rectangle("line", t.x + 0.5, t.y + 0.5, t.w - 1, t.h - 1)
      love.graphics.setColor(1, 1, 1, 0.8)
      love.graphics.print(t.name or t.id, t.x + 2, t.y + 2)
    end
  end
end

function Scene:drawDebug()
  love.graphics.setColor(1, 0.3, 0.4, 0.8)
  for _, e in ipairs(self.entities) do
    if not e.dead then
      love.graphics.rectangle("line", e.x + 0.5, e.y + 0.5, e.w - 1, e.h - 1)
      love.graphics.setColor(0.3, 1, 0.5, 0.55)
      love.graphics.rectangle("line", e.x, e.y + e.h, e.w, 1)
      love.graphics.setColor(1, 0.3, 0.4, 0.8)
    end
  end
  love.graphics.setColor(1, 1, 1, 1)
  self:drawTriggers()
end

return Scene
