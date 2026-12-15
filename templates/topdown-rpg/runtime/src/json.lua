-- A small, strict JSON decoder for Lua 5.1 / LuaJIT (LÖVE 11.5).
-- It supports objects, arrays, strings (including \uXXXX and surrogate
-- pairs), numbers, true, false and null. JSON null decodes to nil.
local json = {}

local byte, sub, find, char = string.byte, string.sub, string.find, string.char
local floor = math.floor

local function utf8(cp)
  if cp < 0x80 then
    return char(cp)
  elseif cp < 0x800 then
    return char(0xC0 + floor(cp / 0x40), 0x80 + cp % 0x40)
  elseif cp < 0x10000 then
    return char(0xE0 + floor(cp / 0x1000), 0x80 + floor(cp / 0x40) % 0x40, 0x80 + cp % 0x40)
  end
  return char(0xF0 + floor(cp / 0x40000), 0x80 + floor(cp / 0x1000) % 0x40,
    0x80 + floor(cp / 0x40) % 0x40, 0x80 + cp % 0x40)
end

local Parser = {}
Parser.__index = Parser

function Parser.new(s)
  return setmetatable({ s = s, i = 1, n = #s }, Parser)
end

function Parser:fail(msg)
  local line, col = 1, 1
  for i = 1, math.min(self.i - 1, self.n) do
    if byte(self.s, i) == 10 then
      line, col = line + 1, 1
    else
      col = col + 1
    end
  end
  error(string.format("JSON error at line %d, column %d: %s", line, col, msg), 0)
end

function Parser:ws()
  while true do
    local c = byte(self.s, self.i)
    if c == 32 or c == 9 or c == 10 or c == 13 then
      self.i = self.i + 1
    else
      return
    end
  end
end

function Parser:value()
  self:ws()
  local c = byte(self.s, self.i)
  if c == nil then self:fail("unexpected end of input") end
  if c == 123 then return self:object() end
  if c == 91 then return self:array() end
  if c == 34 then return self:string() end
  if c == 116 then return self:literal("true", true) end
  if c == 102 then return self:literal("false", false) end
  if c == 110 then return self:literal("null", nil) end
  if c == 45 or (c >= 48 and c <= 57) then return self:number() end
  self:fail("unexpected character " .. string.char(c))
end

function Parser:literal(word, v)
  if sub(self.s, self.i, self.i + #word - 1) ~= word then
    self:fail("expected " .. word)
  end
  self.i = self.i + #word
  return v
end

function Parser:object()
  self.i = self.i + 1
  local obj = {}
  self:ws()
  if byte(self.s, self.i) == 125 then
    self.i = self.i + 1
    return obj
  end
  while true do
    self:ws()
    if byte(self.s, self.i) ~= 34 then self:fail("expected an object key string") end
    local k = self:string()
    self:ws()
    if byte(self.s, self.i) ~= 58 then self:fail("expected ':'") end
    self.i = self.i + 1
    local v = self:value()
    obj[k] = v
    self:ws()
    local c = byte(self.s, self.i)
    if c == 125 then
      self.i = self.i + 1
      return obj
    elseif c == 44 then
      self.i = self.i + 1
    else
      self:fail("expected ',' or '}'")
    end
  end
end

function Parser:array()
  self.i = self.i + 1
  local arr = {}
  self:ws()
  if byte(self.s, self.i) == 93 then
    self.i = self.i + 1
    return arr
  end
  while true do
    arr[#arr + 1] = self:value()
    self:ws()
    local c = byte(self.s, self.i)
    if c == 93 then
      self.i = self.i + 1
      return arr
    elseif c == 44 then
      self.i = self.i + 1
    else
      self:fail("expected ',' or ']'")
    end
  end
end

local escapes = { [34] = 34, [92] = 92, [47] = 47, [98] = 8, [102] = 12, [110] = 10, [114] = 13, [116] = 9 }

function Parser:string()
  self.i = self.i + 1
  local out = {}
  local start = self.i
  while true do
    local c = byte(self.s, self.i)
    if c == nil then self:fail("unterminated string") end
    if c == 34 then
      out[#out + 1] = sub(self.s, start, self.i - 1)
      self.i = self.i + 1
      return table.concat(out)
    elseif c == 92 then
      out[#out + 1] = sub(self.s, start, self.i - 1)
      self.i = self.i + 1
      local e = byte(self.s, self.i)
      if e == 117 then
        local hex = sub(self.s, self.i + 1, self.i + 4)
        if not find(hex, "^%x%x%x%x$") then self:fail("bad \\u escape") end
        local cp = tonumber(hex, 16)
        self.i = self.i + 5
        if cp >= 0xD800 and cp <= 0xDBFF then
          if sub(self.s, self.i, self.i + 1) ~= "\\u" then self:fail("missing low surrogate") end
          local lo = tonumber(sub(self.s, self.i + 2, self.i + 5), 16)
          if not lo or lo < 0xDC00 or lo > 0xDFFF then self:fail("bad low surrogate") end
          cp = 0x10000 + (cp - 0xD800) * 0x400 + (lo - 0xDC00)
          self.i = self.i + 6
        end
        out[#out + 1] = utf8(cp)
      elseif escapes[e] then
        out[#out + 1] = char(escapes[e])
        self.i = self.i + 1
      else
        self:fail("bad escape")
      end
      start = self.i
    elseif c < 32 then
      self:fail("control character in string")
    else
      self.i = self.i + 1
    end
  end
end

function Parser:number()
  local start = self.i
  local c = byte(self.s, self.i)
  if c == 45 then self.i = self.i + 1 end
  while true do
    c = byte(self.s, self.i)
    if c and c >= 48 and c <= 57 then
      self.i = self.i + 1
    else
      break
    end
  end
  if byte(self.s, self.i) == 46 then
    self.i = self.i + 1
    local d = byte(self.s, self.i)
    if not d or d < 48 or d > 57 then self:fail("bad number") end
    while true do
      c = byte(self.s, self.i)
      if c and c >= 48 and c <= 57 then self.i = self.i + 1 else break end
    end
  end
  c = byte(self.s, self.i)
  if c == 101 or c == 69 then
    self.i = self.i + 1
    c = byte(self.s, self.i)
    if c == 43 or c == 45 then self.i = self.i + 1 end
    local d = byte(self.s, self.i)
    if not d or d < 48 or d > 57 then self:fail("bad exponent") end
    while true do
      c = byte(self.s, self.i)
      if c and c >= 48 and c <= 57 then self.i = self.i + 1 else break end
    end
  end
  local text = sub(self.s, start, self.i - 1)
  local n = tonumber(text)
  if not n then self:fail("bad number") end
  return n
end

function json.decode(s)
  if type(s) ~= "string" then error("json.decode expects a string", 2) end
  if sub(s, 1, 3) == "\239\187\191" then s = sub(s, 4) end
  local p = Parser.new(s)
  local v = p:value()
  p:ws()
  if p.i <= p.n then p:fail("trailing data") end
  return v
end

local function encodeString(s)
  s = s:gsub('[%z\1-\31\\"]', function(c)
    if c == '"' then return '\\"' end
    if c == '\\' then return '\\\\' end
    return string.format('\\u%04x', c:byte())
  end)
  return '"' .. s .. '"'
end

local function encodeValue(v, out)
  local t = type(v)
  if t == "nil" then
    out[#out + 1] = "null"
  elseif t == "boolean" then
    out[#out + 1] = v and "true" or "false"
  elseif t == "number" then
    out[#out + 1] = string.format("%.14g", v)
  elseif t == "string" then
    out[#out + 1] = encodeString(v)
  elseif t == "table" then
    -- Array when keys are the contiguous integers 1..n, else object.
    local n, isArray = #v, true
    local count = 0
    for _ in pairs(v) do count = count + 1 end
    if count ~= n then isArray = false end
    if isArray then
      out[#out + 1] = "["
      for i = 1, n do
        if i > 1 then out[#out + 1] = "," end
        encodeValue(v[i], out)
      end
      out[#out + 1] = "]"
    else
      local keys = {}
      for k in pairs(v) do keys[#keys + 1] = k end
      table.sort(keys, function(a, b) return tostring(a) < tostring(b) end)
      out[#out + 1] = "{"
      for i, k in ipairs(keys) do
        if i > 1 then out[#out + 1] = "," end
        out[#out + 1] = encodeString(tostring(k)) .. ":"
        encodeValue(v[k], out)
      end
      out[#out + 1] = "}"
    end
  else
    out[#out + 1] = "null"
  end
end

function json.encode(v)
  local out = {}
  encodeValue(v, out)
  return table.concat(out)
end

function json.decodeFile(path)
  local data, err = love.filesystem.read(path)
  if not data then return nil, err or ("cannot read " .. path) end
  local ok, value = pcall(json.decode, data)
  if not ok then return nil, value end
  return value
end

return json
