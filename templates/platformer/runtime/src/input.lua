local util = require("src.util")

local input = {
  actions = {},
  current = {},
  previous = {},
}

local defaults = {
  left = { "a", "left" },
  right = { "d", "right" },
  up = { "w", "up" },
  down = { "s", "down" },
  jump = { "space", "z" },
  action = { "e", "return" },
}

function input.load(project)
  input.actions = {}
  local src = project and project.input or nil
  if type(src) ~= "table" or next(src) == nil then src = defaults end
  for action, keys in pairs(src) do
    local list = {}
    for _, k in ipairs(keys) do list[#list + 1] = util.normalizeKey(k) end
    input.actions[action] = list
  end
  input.current = {}
  input.previous = {}
end

function input.down(action)
  local keys = input.actions[action]
  if not keys then return false end
  for _, k in ipairs(keys) do
    if love.keyboard.isDown(k) then return true end
  end
  return false
end

function input.wasDown(action) return input.previous[action] == true end

function input.pressed(action) return input.down(action) and not input.wasDown(action) end

function input.released(action) return (not input.down(action)) and input.wasDown(action) end

function input.raw(key)
  return love.keyboard.isDown(util.normalizeKey(key))
end

function input.axis(eightWay)
  local x, y = 0, 0
  if input.down("left") then x = x - 1 end
  if input.down("right") then x = x + 1 end
  if input.down("up") then y = y - 1 end
  if input.down("down") then y = y + 1 end
  if x ~= 0 and y ~= 0 then
    if eightWay then
      local inv = 1 / math.sqrt(2)
      return x * inv, y * inv
    end
    -- Four-way movement picks the dominant axis; horizontal wins ties.
    if math.abs(x) >= math.abs(y) then y = 0 else x = 0 end
  end
  return x, y
end

function input.update()
  for action in pairs(input.actions) do
    input.previous[action] = input.down(action)
  end
end

return input
