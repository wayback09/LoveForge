local util = require("src.util")

local dialogue = {
  queue = {},
  current = nil,
  timer = 0,
}

function dialogue.clear()
  dialogue.queue = {}
  dialogue.current = nil
  dialogue.timer = 0
end

function dialogue.push(speaker, text, seconds)
  dialogue.queue[#dialogue.queue + 1] = {
    speaker = speaker or "",
    text = text or "",
    seconds = seconds or 3,
  }
  if not dialogue.current then dialogue:advance() end
end

function dialogue:advance()
  dialogue.current = table.remove(dialogue.queue, 1)
  dialogue.timer = dialogue.current and dialogue.current.seconds or 0
end

function dialogue.active() return dialogue.current ~= nil end

function dialogue.update(dt, input)
  if not dialogue.current then return end
  dialogue.timer = dialogue.timer - dt
  if dialogue.timer <= 0 or (input and input.pressed("action")) then
    dialogue:advance()
  end
end

function dialogue.draw(vw, vh, assets)
  local d = dialogue.current
  if not d then return end
  local margin = 16
  local boxH = 64
  local x, y = margin, vh - boxH - margin
  local w = vw - margin * 2
  love.graphics.setColor(0.05, 0.06, 0.09, 0.92)
  love.graphics.rectangle("fill", x, y, w, boxH, 5, 5)
  love.graphics.setColor(0.35, 0.85, 0.82, 0.9)
  love.graphics.rectangle("line", x + 0.5, y + 0.5, w - 1, boxH - 1, 5, 5)
  local font = assets.font(9)
  love.graphics.setFont(font)
  if d.speaker and d.speaker ~= "" then
    love.graphics.setColor(0.45, 0.95, 0.88, 1)
    love.graphics.print(d.speaker, x + 8, y + 6)
  end
  love.graphics.setColor(0.94, 0.95, 0.98, 1)
  love.graphics.printf(d.text, x + 8, y + 21, w - 16)
  love.graphics.setColor(0.6, 0.65, 0.72, 1)
  love.graphics.printf("E / Enter", x + w - 80, y + boxH - 13, 72, "right")
  love.graphics.setFont(assets.font(10))
  love.graphics.setColor(1, 1, 1, 1)
end

return dialogue
