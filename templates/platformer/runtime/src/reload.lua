-- Polls a small marker file written by the LoveForge editor. This is the
-- hot-reload channel: it needs no sockets and works in fused builds.
local json = require("src.json")
local log = require("src.log")

local reload = {
  path = "loveforge-state/reload.json",
  seq = 0,
  timer = 0,
  interval = 0.2,
  modtime = nil,
}

function reload.reset()
  reload.seq = 0
  reload.timer = 0
  reload.modtime = nil
end

function reload.poll(game, dt)
  reload.timer = reload.timer + dt
  if reload.timer < reload.interval then return end
  reload.timer = 0
  local info = love.filesystem.getInfo(reload.path)
  if not info then return end
  if reload.modtime == info.modtime then return end
  reload.modtime = info.modtime
  local data = json.decodeFile(reload.path)
  if type(data) ~= "table" then return end
  local seq = tonumber(data.seq) or 0
  if seq <= reload.seq then return end
  reload.seq = seq
  local mode = data.mode or "scripts"
  log.info("hot reload requested (%s, seq %d)", tostring(mode), seq)
  if mode == "scripts" then
    game:reloadScripts()
  elseif mode == "scene" then
    game:reloadScene()
  elseif mode == "all" then
    game:reloadAll()
  elseif mode == "restart" or data.restart then
    game:restartScene()
  end
end

return reload
