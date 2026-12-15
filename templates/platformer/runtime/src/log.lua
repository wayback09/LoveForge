local log = {}
local prefix = "[loveforge] "

function log.info(fmt, ...)
  print(prefix .. string.format(fmt, ...))
end

function log.warn(fmt, ...)
  print(prefix .. "WARN: " .. string.format(fmt, ...))
end

function log.error(fmt, ...)
  local msg = prefix .. "ERROR: " .. string.format(fmt, ...)
  print(msg)
  io.stderr:write(msg .. "\n")
end

return log
