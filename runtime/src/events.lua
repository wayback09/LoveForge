-- Event dispatch: loads generated modules from scripts/events and exposes
-- the small context API used by generated Lua.
local util = require("src.util")
local log = require("src.log")

local events = {}
local Context = {}
Context.__index = Context

local function num(v)
  if type(v) == "number" then return v end
  return tonumber(v)
end

function Context.new(game)
  return setmetatable({
    game = game,
    scene = game.scene,
    entity = nil,
    scope = "global",
    timers = {},
  }, Context)
end

function Context:resolve(ref)
  if ref == nil or ref == "" or ref == "self" then return self.entity end
  return self.scene:findEntity(ref)
end

function Context:getVar(name)
  name = tostring(name or "")
  if name == "" then return nil end
  if self.entity and self.entity.properties and self.entity.properties[name] ~= nil then
    return self.entity.properties[name]
  end
  if self.scene and self.scene.variables and self.scene.variables[name] ~= nil then
    return self.scene.variables[name]
  end
  if self.game.vars then return self.game.vars[name] end
  return nil
end

function Context:value(name) return self:getVar(name) end

function Context:setVar(name, op, value)
  name = tostring(name or "")
  if name == "" then return end
  -- Existing storage wins: project/scene variables stay shared even when
  -- an entity sheet writes them. Otherwise the sheet's scope decides.
  local target
  if self.entity and self.entity.properties and self.entity.properties[name] ~= nil then
    target = self.entity.properties
  elseif self.scene and self.scene.variables and self.scene.variables[name] ~= nil then
    target = self.scene.variables
  elseif self.game.vars and self.game.vars[name] ~= nil then
    target = self.game.vars
  elseif self.scope == "entity" and self.entity then
    self.entity.properties = self.entity.properties or {}
    target = self.entity.properties
  elseif self.scope == "scene" and self.scene then
    target = self.scene.variables
  else
    self.game.vars = self.game.vars or {}
    target = self.game.vars
  end
  local current = self:getVar(name)
  if op == nil or op == "" or op == "set" then
    target[name] = value
  elseif op == "add" then
    target[name] = (num(current) or 0) + (num(value) or 0)
  elseif op == "sub" then
    target[name] = (num(current) or 0) - (num(value) or 0)
  elseif op == "mul" then
    target[name] = (num(current) or 0) * (num(value) or 0)
  elseif op == "div" then
    local d = num(value) or 0
    target[name] = d == 0 and 0 or (num(current) or 0) / d
  end
end

function Context:compareVar(name, op, value)
  local a = self:getVar(name)
  if a == nil then return false end
  local na, nb = num(a), num(value)
  if na ~= nil and nb ~= nil then a, value = na, nb end
  if op == "eq" then return a == value end
  if op == "ne" then return a ~= value end
  if type(a) ~= type(value) then
    if op == "lt" then return tostring(a) < tostring(value) end
    if op == "le" then return tostring(a) <= tostring(value) end
    if op == "gt" then return tostring(a) > tostring(value) end
    if op == "ge" then return tostring(a) >= tostring(value) end
    return false
  end
  if op == "lt" then return a < value end
  if op == "le" then return a <= value end
  if op == "gt" then return a > value end
  if op == "ge" then return a >= value end
  return false
end

function Context:isKeyDown(key)
  return love.keyboard.isDown(util.normalizeKey(key))
end

function Context:overlaps(a, b)
  local ea, eb = self:resolve(a), self:resolve(b)
  if not ea or not eb then return false end
  return util.aabb(ea, eb)
end

function Context:onGround(ref)
  local e = self:resolve(ref)
  return e ~= nil and e.onGround == true
end

function Context:distanceLess(a, b, distance)
  local ea, eb = self:resolve(a), self:resolve(b)
  if not ea or not eb then return false end
  local ax, ay = ea:center()
  local bx, by = eb:center()
  return util.distance(ax, ay, bx, by) <= (distance or 0)
end

function Context:chance(percent)
  return love.math.random() * 100 < (percent or 0)
end

function Context:alive(ref)
  local e = self:resolve(ref)
  return e ~= nil and not e.dead
end

function Context:hasProperty(ref, name)
  local e = self:resolve(ref)
  return e ~= nil and e.properties ~= nil and e.properties[name] ~= nil
end

function Context:entityValue(ref, name)
  local e = self:resolve(ref)
  if not e or not e.properties then return nil end
  return e.properties[name]
end

function Context:moveEntity(ref, dx, dy)
  local e = self:resolve(ref)
  if not e or e.dead then return end
  e:moveBy(dx or 0, dy or 0)
end

function Context:setVelocity(ref, vx, vy)
  local e = self:resolve(ref)
  if not e or e.dead then return end
  e.vx, e.vy = vx or 0, vy or 0
  if e.vy ~= 0 then e.onGround = false end
end

function Context:playAnimation(ref, name)
  local e = self:resolve(ref)
  if e then e:setAnimation(name) end
end

function Context:playSound(path, volume, loop, stream)
  require("src.assets").play(path, volume, loop, stream == true)
end

function Context:changeScene(path)
  self.game:queueScene(path)
end

function Context:showDialogue(speaker, text, seconds)
  require("src.dialogue").push(speaker, text, seconds)
end

function Context:spawnEntity(prefab, x, y)
  return self.scene:spawn(prefab, x, y)
end

function Context:destroyEntity(ref)
  local e = self:resolve(ref)
  if e then
    e.dead = true
    if self.scene.cameraObj and self.scene.cameraObj.target == e then
      self.scene.cameraObj.target = self.scene:player()
    end
  end
end

function Context:emitSignal(name)
  self.game.events:dispatch("signal", nil, name, nil)
end

function Context:cameraFollow(ref)
  local e = self:resolve(ref)
  if e and self.scene.cameraObj then self.scene.cameraObj:setTarget(e) end
end

function Context:cameraShake(intensity, duration)
  if self.scene.cameraObj then self.scene.cameraObj:shake(intensity, duration) end
end

function Context:setGravityScale(ref, scale)
  local e = self:resolve(ref)
  if e then
    e.preset = e.preset or {}
    e.preset.gravityScale = scale
  end
end

function Context:restartScene()
  self.game:restartScene()
end

function Context:log(message)
  log.info("%s", tostring(message))
end

function Context:random(min, max)
  min, max = tonumber(min) or 0, tonumber(max) or 1
  if max < min then min, max = max, min end
  return min + love.math.random() * (max - min)
end

-- every(seconds, key) throttles an event block. Generated code passes a
-- stable block id so several blocks do not share a timer.
function Context:every(key, seconds)
  if not seconds or seconds <= 0 then return true end
  local now = self.scene and self.scene.time or 0
  local last = self.timers[key]
  if last == nil or now - last >= seconds then
    self.timers[key] = now
    return true
  end
  return false
end

-- Manager ------------------------------------------------------------------

function events.new(game)
  return setmetatable({ game = game, modules = {}, byID = {} }, { __index = events })
end

function events:load()
  self.modules = {}
  self.byID = {}
  local items = love.filesystem.getDirectoryItems("scripts/events")
  table.sort(items)
  for _, file in ipairs(items) do
    if util.endsWith(file, ".lua") then
      local id = file:sub(1, -5)
      local name = "scripts.events." .. id
      package.loaded[name] = nil
      local ok, mod = pcall(require, name)
      if ok and type(mod) == "table" and type(mod.handlers) == "table" then
        self.modules[#self.modules + 1] = mod
        self.byID[id] = mod
      else
        log.error("event sheet %s failed to load: %s", id, tostring(mod))
      end
    end
  end
  log.info("loaded %d event sheet(s)", #self.modules)
end

function events:reload()
  for key in pairs(package.loaded) do
    if type(key) == "string" and util.startsWith(key, "scripts.events.") then
      package.loaded[key] = nil
    end
  end
  self:load()
end

function events:forID(id)
  return id and self.byID[id] or nil
end

local function callHandlers(manager, mod, event, ctx, ...)
  local list = mod.handlers[event]
  if not list then return end
  for i = 1, #list do
    local fn = list[i]
    local ok, err = pcall(fn, ctx, ...)
    if not ok then
      manager.game:runtimeError(string.format("event sheet %s (%s): %s", tostring(mod.id), event, tostring(err)))
    end
  end
end

-- run executes shared (global/scene) sheets and optionally the target's
-- sheets. It returns the context used.
function events:run(event, entity, a, b, includeShared)
  local scene = self.game.scene
  if not scene then return end
  local ctx = Context.new(self.game)
  ctx.entity = entity
  if includeShared then
    for _, mod in ipairs(self.modules) do
      if mod.scope == "global" or mod.scope == nil then
        ctx.scope = "global"
        callHandlers(self, mod, event, ctx, a, b)
      end
    end
    for _, id in ipairs(scene.events or {}) do
      local mod = self:forID(id)
      if mod then
        ctx.scope = mod.scope or "scene"
        callHandlers(self, mod, event, ctx, a, b)
      end
    end
  end
  if entity and entity.events then
    for _, id in ipairs(entity.events) do
      local mod = self:forID(id)
      if mod then
        ctx.entity = entity
        ctx.scope = mod.scope or "entity"
        callHandlers(self, mod, event, ctx, a, b)
      end
    end
  end
end

function events:dispatch(event, target, a, b)
  self:run(event, target, a, b, true)
end

function events:dispatchEntity(event, entity, a, b)
  self:run(event, entity, a, b, false)
end

-- broadcast runs an event for every entity that has sheets attached.
function events:broadcast(event, a, b)
  local scene = self.game.scene
  if not scene then return end
  for _, e in ipairs(scene.entities) do
    if not e.dead and e.events and #e.events > 0 then
      self:dispatchEntity(event, e, a, b)
    end
  end
end

return events
