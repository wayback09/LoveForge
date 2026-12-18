-- Grid pathfinding (A*) over the merged collision grid built by
-- collision.build. Solid (1) and hazard (3) cells are impassable.
-- Paths are tile-center waypoints in world pixels with collinear points
-- removed. Designed for top-down movement; platformer entities should
-- use it cautiously (gravity is not modelled).

local pathfind = {}

local floor = math.floor

local function passable(scene, tx, ty)
  if tx < 0 or ty < 0 or tx >= scene.size.width or ty >= scene.size.height then
    return false
  end
  local code = scene.grid and scene.grid[ty * scene.size.width + tx + 1] or 0
  return code ~= 1 and code ~= 3
end

-- Minimal binary heap keyed by node.f.
local function heapPush(heap, node)
  heap[#heap + 1] = node
  local i = #heap
  while i > 1 do
    local parent = floor(i / 2)
    if heap[parent].f <= heap[i].f then break end
    heap[parent], heap[i] = heap[i], heap[parent]
    i = parent
  end
end

local function heapPop(heap)
  local top = heap[1]
  local last = heap[#heap]
  heap[#heap] = nil
  if #heap > 0 then
    heap[1] = last
    local i = 1
    while true do
      local l, r, smallest = i * 2, i * 2 + 1, i
      if l <= #heap and heap[l].f < heap[smallest].f then smallest = l end
      if r <= #heap and heap[r].f < heap[smallest].f then smallest = r end
      if smallest == i then break end
      heap[i], heap[smallest] = heap[smallest], heap[i]
      i = smallest
    end
  end
  return top
end

-- find(scene, sx, sy, tx, ty) -> { {x=,y=}, ... } worldpx waypoints or nil.
function pathfind.find(scene, sx, sy, tx, ty)
  if not scene or not scene.grid then return nil end
  local ts = scene.tileSize
  local w = scene.size.width
  local startX, startY = floor(sx / ts), floor(sy / ts)
  local goalX, goalY = floor(tx / ts), floor(ty / ts)
  local function center(cx, cy) return cx * ts + ts / 2, cy * ts + ts / 2 end
  if startX == goalX and startY == goalY then
    local cx, cy = center(goalX, goalY)
    return { { x = cx, y = cy } }
  end
  if not passable(scene, goalX, goalY) then return nil end
  if not passable(scene, startX, startY) then
    -- Standing inside a wall (bad spawn): pop to the goal-side neighbour
    -- if any is walkable, else give up.
    local found = false
    for _, d in ipairs({ { 1, 0 }, { -1, 0 }, { 0, 1 }, { 0, -1 } }) do
      if passable(scene, startX + d[1], startY + d[2]) then
        startX, startY = startX + d[1], startY + d[2]
        found = true
        break
      end
    end
    if not found then return nil end
  end

  local function heur(x, y) return math.abs(x - goalX) + math.abs(y - goalY) end
  local open = {}
  local came, gScore, closed = {}, {}, {}
  local startNode = { x = startX, y = startY, g = 0, f = heur(startX, startY), parent = nil }
  heapPush(open, startNode)
  gScore[startY * w + startX] = 0

  local goalNode = nil
  while #open > 0 do
    local cur = heapPop(open)
    local ck = cur.y * w + cur.x
    if closed[ck] then
      -- stale heap entry superseded by a better path
    elseif cur.x == goalX and cur.y == goalY then
      goalNode = cur
      break
    else
      closed[ck] = true
      for _, d in ipairs({ { 1, 0 }, { -1, 0 }, { 0, 1 }, { 0, -1 } }) do
        local nx, ny = cur.x + d[1], cur.y + d[2]
        if passable(scene, nx, ny) then
          local nk = ny * w + nx
          local ng = cur.g + 1
          if not closed[nk] and (not gScore[nk] or ng < gScore[nk]) then
            gScore[nk] = ng
            local node = { x = nx, y = ny, g = ng, f = ng + heur(nx, ny), parent = cur }
            came[nk] = node
            heapPush(open, node)
          end
        end
      end
    end
  end
  if not goalNode then return nil end

  -- Reconstruct, then drop collinear waypoints.
  local rev = {}
  local node = goalNode
  while node do
    rev[#rev + 1] = node
    node = node.parent
  end
  local pts = {}
  for i = #rev, 1, -1 do
    local cx, cy = center(rev[i].x, rev[i].y)
    pts[#pts + 1] = { x = cx, y = cy, tx = rev[i].x, ty = rev[i].y }
  end
  local out = {}
  for i = 1, #pts do
    local prev = pts[i - 1]
    local nxt = pts[i + 1]
    if not (prev and nxt and prev.tx == pts[i].tx and pts[i].tx == nxt.tx
      or prev and nxt and prev.ty == pts[i].ty and pts[i].ty == nxt.ty) then
      out[#out + 1] = pts[i]
    end
  end
  if #out == 0 and #pts > 0 then out = pts end
  return out
end

return pathfind
