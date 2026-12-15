local util = {}

function util.clamp(v, lo, hi)
  if v < lo then return lo end
  if v > hi then return hi end
  return v
end

function util.lerp(a, b, t) return a + (b - a) * t end

function util.sign(v)
  if v > 0 then return 1 elseif v < 0 then return -1 end
  return 0
end

function util.approach(v, target, delta)
  if v < target then return math.min(v + delta, target) end
  if v > target then return math.max(v - delta, target) end
  return target
end

function util.copy(v, seen)
  if type(v) ~= "table" then return v end
  seen = seen or {}
  if seen[v] then return seen[v] end
  local out = {}
  seen[v] = out
  for k, x in pairs(v) do out[util.copy(k, seen)] = util.copy(x, seen) end
  return out
end

function util.merge(base, over)
  local out = util.copy(base or {})
  for k, v in pairs(over or {}) do
    if type(v) == "table" and type(out[k]) == "table" then
      out[k] = util.merge(out[k], v)
    else
      out[k] = util.copy(v)
    end
  end
  return out
end

function util.contains(t, v)
  for _, x in ipairs(t or {}) do if x == v then return true end end
  return false
end

function util.remove(t, v)
  for i = #t, 1, -1 do if t[i] == v then table.remove(t, i) end end
end

function util.sortedKeys(t)
  local keys = {}
  for k in pairs(t or {}) do keys[#keys + 1] = k end
  table.sort(keys)
  return keys
end

function util.split(s, sep)
  local out, start = {}, 1
  while true do
    local i = string.find(s, sep, start, true)
    if not i then
      out[#out + 1] = string.sub(s, start)
      return out
    end
    out[#out + 1] = string.sub(s, start, i - 1)
    start = i + #sep
  end
end

function util.startsWith(s, pre) return string.sub(s, 1, #pre) == pre end

function util.endsWith(s, post)
  return post == "" or string.sub(s, -#post) == post
end

function util.hexColor(s, fallback)
  s = s or ""
  if string.match(s, "^#%x%x%x%x%x%x$") then
    return tonumber(string.sub(s, 2, 3), 16) / 255,
      tonumber(string.sub(s, 4, 5), 16) / 255,
      tonumber(string.sub(s, 6, 7), 16) / 255, 1
  elseif string.match(s, "^#%x%x%x$") then
    local r, g, b = string.sub(s, 2, 2), string.sub(s, 3, 3), string.sub(s, 4, 4)
    return tonumber(r .. r, 16) / 255, tonumber(g .. g, 16) / 255, tonumber(b .. b, 16) / 255, 1
  end
  return fallback or 0.07, 0.08, 0.12, 1
end

function util.exists(path)
  return love.filesystem.getInfo(path) ~= nil
end

function util.readJSON(path)
  local json = require("src.json")
  return json.decodeFile(path)
end

function util.aabb(a, b)
  return a.x < b.x + b.w and a.x + a.w > b.x and a.y < b.y + b.h and a.y + a.h > b.y
end

function util.distance(ax, ay, bx, by)
  local dx, dy = bx - ax, by - ay
  return math.sqrt(dx * dx + dy * dy)
end

function util.now() return love.timer.getTime() end

-- Case-insensitive key aliases used by the event editor.
local keyAliases = {
  ["return"] = "return", enter = "return", ["escape"] = "escape", esc = "escape",
  space = "space", spacebar = "space", ctrl = "lctrl", control = "lctrl",
  shift = "lshift", alt = "lalt", up = "up", down = "down", left = "left", right = "right",
}

function util.normalizeKey(k)
  k = string.lower(tostring(k or ""))
  return keyAliases[k] or k
end

return util
