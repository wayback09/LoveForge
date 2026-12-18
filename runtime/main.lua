-- LoveForge project entry point. The engine lives in runtime/src on disk
-- (folder runs via the editor) and at src/ inside exported .love archives.
local ok, game = pcall(require, "src.game")
if not ok then
  package.path = "runtime/?.lua;runtime/?/init.lua;" .. package.path
  game = require("src.game")
end
game.boot()
