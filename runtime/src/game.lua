-- LoveForge game loop. LÖVE 11.5, fixed 60 Hz simulation with letterboxed
-- virtual resolution, event sheets, hot reload and an in-game error overlay.
local json = require("src.json")
local util = require("src.util")
local log = require("src.log")
local assets = require("src.assets")
local input = require("src.input")
local Scene = require("src.scene")
local Events = require("src.events")
local dialogue = require("src.dialogue")
local reload = require("src.reload")

local Game = {}
Game.__index = Game

local STEP = 1 / 60

local function readProject()
  local data, err = json.decodeFile("project.json")
  if not data then
    return nil, "cannot read project.json: " .. tostring(err)
  end
  return data
end

function Game.new()
  local g = setmetatable({}, Game)
  g.vw, g.vh = 480, 270
  g.scale, g.ox, g.oy = 1, 0, 0
  g.accum = 0
  g.pendingScene = nil
  g.errorText = nil
  g.debug = false
  g.paused = false
  g.time = 0
  g.vars = {}
  return g
end

function Game:setupWindow()
  local d = self.project.display or {}
  self.vw = tonumber(d.width) or 480
  self.vh = tonumber(d.height) or 270
  love.window.setTitle((d.title ~= "" and d.title) or self.project.name or "LoveForge Game")
  local winW, winH = self.vw * 2, self.vh * 2
  local flags = { resizable = d.resizable ~= false, vsync = d.vsync ~= false, minwidth = 320, minheight = 180 }
  local ok, err = pcall(love.window.setMode, winW, winH, flags)
  if not ok then log.warn("window setup: %s", tostring(err)) end
  if d.fullscreen then pcall(love.window.setFullscreen, true, "desktop") end
  self.canvas = love.graphics.newCanvas(self.vw, self.vh)
  self.canvas:setFilter("nearest", "nearest")
  self:updateViewport(love.graphics.getDimensions())
end

function Game:updateViewport(w, h)
  local sx = w / self.vw
  local sy = h / self.vh
  local mode = (self.project.display or {}).mode or "integer"
  local s = math.min(sx, sy)
  if mode == "integer" and s >= 1 then s = math.floor(s) end
  self.scale = s
  self.ox = math.floor((w - self.vw * s) / 2)
  self.oy = math.floor((h - self.vh * s) / 2)
end

-- Scene management ---------------------------------------------------------

function Game:loadScene(path)
  if not path or path == "" then path = self.project.startScene end
  local scene, err = Scene.load(self, self.project, path)
  if not scene then
    self:runtimeError("cannot load scene " .. tostring(path) .. ": " .. tostring(err))
    return false
  end
  if self.scene then dialogue.clear() end
  self.scene = scene
  self.events.scene = scene
  self.events:dispatch("scene_start", nil)
  self.events:broadcast("scene_start")
  return true
end

function Game:restartScene()
  local path = self.scene and self.scene.path or self.project.startScene
  self.pendingScene = nil
  self.errorText = nil
  if self:loadScene(path) then
    log.info("scene restarted: %s", tostring(path))
  end
end

function Game:queueScene(path)
  if not path or path == "" then return end
  self.pendingScene = path
end

function Game:changeScene(path)
  self:queueScene(path)
end

function Game:reloadScripts()
  self.events:reload()
  if self.scene then
    self.events.scene = self.scene
  end
  log.info("scripts reloaded")
end

function Game:reloadScene()
  local path = self.scene and self.scene.path or self.project.startScene
  self:loadScene(path)
end

function Game:reloadAll()
  self:reloadScripts()
  self:reloadScene()
end

-- hurt applies hazard damage to an entity: decrements its health property
-- when one exists (marking it dead at zero) and otherwise just signals the
-- hit so callers can respawn/reset the entity.
function Game:hurt(e)
  if not e or e.dead then return end
  local hp = tonumber(e.properties and e.properties.health)
  if hp ~= nil then
    hp = hp - 1
    e.properties.health = hp
    if hp <= 0 then e.dead = true end
  end
  log.info("hurt %s", tostring(e.id or "?"))
end

function Game:runtimeError(message)
  local text = tostring(message)
  log.error("%s", text)
  self.errorText = text
  local trace = debug.traceback("", 2) or ""
  self.errorTrace = trace
end

-- mouseWorld converts screen pixels to world coordinates for behaviors
-- and tools that need pointer position in scene space.
function Game:mouseWorld()
  local mx, my = love.mouse.getPosition()
  local wx = (mx - self.ox) / self.scale
  local wy = (my - self.oy) / self.scale
  local cam = self.scene and self.scene.cameraObj
  if cam then return wx + cam.x, wy + cam.y end
  return wx, wy
end

-- Debug dump: while LOVEFORGE_DEV=1 (set by the editor), periodically
-- write loveforge-state/debug.json so the editor debugger panel can show
-- live variables and entity state. Plain io is used because the editor
-- launches the game with its working directory at the project root.
function Game:dumpDebug(dt)
  self._debugTimer = (self._debugTimer or 0) + dt
  if self._debugTimer < 0.5 then return end
  self._debugTimer = 0
  if os.getenv("LOVEFORGE_DEV") ~= "1" then return end
  local ents = {}
  if self.scene then
    for _, e in ipairs(self.scene.entities) do
      ents[#ents + 1] = {
        id = e.id, x = e.x, y = e.y, vx = e.vx, vy = e.vy,
        dead = e.dead == true, onGround = e.onGround == true,
      }
    end
  end
  local vars = {}
  for k, v in pairs(self.vars or {}) do vars[tostring(k)] = v end
  local data = {
    fps = love.timer.getFPS(),
    time = self.time,
    scene = self.scene and self.scene.path or "",
    vars = vars,
    entities = ents,
  }
  local ok, text = pcall(json.encode, data)
  if not ok then return end
  -- Write through love.filesystem so the dump lands in the save
  -- directory (works fused, from any working directory), where the
  -- editor's debugger panel reads it.
  pcall(love.filesystem.createDirectory, "loveforge-state")
  pcall(love.filesystem.write, "loveforge-state/debug.json", text)
end

-- Frame --------------------------------------------------------------------

function Game:dispatchFrame()
  self.events:dispatch("frame", nil, self.stepDt)
  self.events:broadcast("frame", self.stepDt)
end

function Game:update(dt)
  if self.errorText then return end
  if dt > 0.25 then dt = 0.25 end
  self.time = self.time + dt
  self:dumpDebug(dt)
  reload.poll(self, dt)

  if self.pendingScene then
    local path = self.pendingScene
    self.pendingScene = nil
    self:loadScene(path)
    if not self.scene then return end
  end

  if self.paused then
    input.update()
    return
  end

  self.accum = self.accum + dt
  local steps = 0
  while self.accum >= STEP and steps < 5 do
    self.accum = self.accum - STEP
    steps = steps + 1
    self.stepDt = STEP
    self:dispatchFrame()
    if self.pendingScene then break end
    self.scene:update(STEP)
    dialogue.update(STEP, input)
  end
  if steps == 5 then self.accum = 0 end
  -- Snapshot pressed/released edges only after the fixed steps consumed
  -- them; snapshotting first (or on step-less frames) would eat presses.
  if steps > 0 then input.update() end
end

-- Input --------------------------------------------------------------------

local function normalize(key) return util.normalizeKey(key) end

function Game:keypressed(key, scancode, isRepeat)
  if isRepeat then return end
  key = normalize(key)
  if key == "f1" then
    self.debug = not self.debug
    return
  elseif key == "f2" then
    self:reloadScripts()
    return
  elseif key == "f5" then
    self:restartScene()
    return
  elseif key == "f11" then
    local full = love.window.getFullscreen()
    pcall(love.window.setFullscreen, not full, "desktop")
    return
  elseif key == "escape" then
    if not self.errorText then
      love.event.quit()
      return
    end
    self.errorText, self.errorTrace = nil, nil
    return
  elseif key == "r" and self.errorText then
    self.errorText, self.errorTrace = nil, nil
    self:restartScene()
    return
  end
  if self.errorText then return end
  self.events:dispatch("key_pressed", nil, key)
  self.events:broadcast("key_pressed", key)
end

function Game:keyreleased(key)
  key = normalize(key)
  if self.errorText then return end
  self.events:dispatch("key_released", nil, key)
  self.events:broadcast("key_released", key)
end

-- Drawing ------------------------------------------------------------------

function Game:drawScene()
  local scene = self.scene
  local bg = scene.background
  if not bg or bg == "" then
    bg = (self.project.display or {}).background or "#141625"
  end
  love.graphics.clear(util.hexColor(bg))
  local cam = scene.cameraObj
  cam:push()
  scene:draw(cam)
  if self.debug then scene:drawDebug() end
  cam:pop()
  local darkness = math.max(0, math.min(0.95, tonumber(scene.darkness) or 0))
  local hasLight = false
  for _, e in ipairs(scene.entities) do
    if not e.dead and e.behaviors then
      for _, b in ipairs(e.behaviors) do
        if b.type == "light" then hasLight = true end
      end
    end
  end
  if darkness > 0 then
    love.graphics.setColor(0, 0, 0, darkness)
    love.graphics.rectangle("fill", 0, 0, self.vw, self.vh)
  end
  if hasLight then
    local glow = require("src.assets").glowImage()
    local zoom = cam.zoom or 1
    love.graphics.setBlendMode("add")
    for _, e in ipairs(scene.entities) do
      if not e.dead and e.behaviors then
        for _, b in ipairs(e.behaviors) do
          if b.type == "light" then
            local cx, cy = e:center()
            local sx, sy = (cx - cam.x) * zoom, (cy - cam.y) * zoom
            local r = math.max(8, (b.distance or 96) * zoom)
            local inten = math.max(0, math.min(1, b.amount or 0.6))
            love.graphics.setColor(1, 0.95, 0.85, inten)
            love.graphics.draw(glow, sx - r, sy - r, 0, (r * 2) / 128, (r * 2) / 128)
          end
        end
      end
    end
    love.graphics.setBlendMode("alpha")
  end
  love.graphics.setColor(1, 1, 1, 1)
end

function Game:drawError()
  local w, h = love.graphics.getDimensions()
  love.graphics.setColor(0.09, 0.05, 0.07, 0.96)
  love.graphics.rectangle("fill", 0, 0, w, h)
  local font = love.graphics.newFont(13)
  love.graphics.setFont(font)
  love.graphics.setColor(1, 0.55, 0.6, 1)
  love.graphics.print("LoveForge runtime error", 24, 24)
  love.graphics.setColor(1, 0.9, 0.9, 1)
  love.graphics.printf(self.errorText or "unknown error", 24, 50, w - 48)
  love.graphics.setColor(0.75, 0.78, 0.85, 1)
  love.graphics.setFont(love.graphics.newFont(11))
  local trace = (self.errorTrace or ""):gsub("\t", "  ")
  love.graphics.printf(trace, 24, 90, w - 48)
  love.graphics.setColor(0.55, 0.85, 0.8, 1)
  love.graphics.print("R: restart scene    Esc: quit", 24, h - 40)
end

function Game:draw()
  if not self.scene then
    love.graphics.clear(0.05, 0.05, 0.08)
    return
  end
  love.graphics.setCanvas(self.canvas)
  love.graphics.clear(0.05, 0.05, 0.08)
  self:drawScene()
  dialogue.draw(self.vw, self.vh, assets)
  if self.debug then
    love.graphics.setColor(0.7, 1, 0.8, 0.9)
    love.graphics.setFont(assets.font(7))
    love.graphics.print(string.format("FPS %d  %s  %dx%d", love.timer.getFPS(), self.scene.path or "", self.vw, self.vh), 3, 3)
    love.graphics.setColor(1, 1, 1, 1)
  end
  love.graphics.setCanvas()
  love.graphics.clear(0, 0, 0)
  love.graphics.setColor(1, 1, 1, 1)
  love.graphics.draw(self.canvas, self.ox, self.oy, 0, self.scale, self.scale)
  if self.errorText then self:drawError() end
end

function Game:resize(w, h)
  self:updateViewport(w, h)
end

function Game:focus(f)
  input.update()
end

-- Boot ---------------------------------------------------------------------

function boot()
  love.graphics.setDefaultFilter("nearest", "nearest")
  love.math.setRandomSeed(os.time())

  local project, err = readProject()
  if not project then
    error(err, 0)
  end
  local envScene = os.getenv("LOVEFORGE_START_SCENE")
  if envScene and envScene ~= "" then project.startScene = envScene end
  local g = Game.new()
  g.project = project
  g.vars = util.copy(project.variables or {})
  g:setupWindow()
  input.load(project)
  g.events = Events.new(g)
  g.events:load()
  g.stepDt = STEP

  love.load = function()
    g:loadScene(project.startScene)
  end
  love.update = function(dt) g:update(dt) end
  love.draw = function() g:draw() end
  love.keypressed = function(key, sc, rep) g:keypressed(key, sc, rep) end
  love.keyreleased = function(key) g:keyreleased(key) end
  love.resize = function(w, h) g:resize(w, h) end
  love.focus = function(f) g:focus(f) end
  love.errorhandler = function(msg)
    g:runtimeError(msg)
    love.event.clear()
    return function()
      love.graphics.clear(0, 0, 0)
      g:drawError()
      love.graphics.present()
      for etype, a, b, c in love.event.poll() do
        if etype == "quit" then return 1 end
        if etype == "keypressed" then
          local k = a
          if k == "escape" then return 1 end
          if k == "r" then
            g.errorText, g.errorTrace = nil, nil
            g:restartScene()
            return "restart"
          end
        end
      end
      return nil
    end
  end

  log.info("LoveForge runtime %s, LÖVE %s", "1.0", tostring(love.getVersion and select(1, love.getVersion()) or "11.5"))
  if project.name then log.info("project: %s", tostring(project.name)) end
end

return { boot = boot }
