function love.conf(t)
  t.identity = "loveforge-game"
  t.version = "11.5"
  t.console = false
  t.window.title = "Sunrise Ridge"
  t.window.resizable = true
  t.window.minwidth = 320
  t.window.minheight = 180
  t.modules.physics = false
  t.modules.joystick = false
  t.modules.touch = false
  t.modules.video = false
end
