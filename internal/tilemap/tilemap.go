// Package tilemap contains editor-side tilemap algorithms: autotiling,
// flood fill, rectangle/line rasterisation and mask descriptions.
package tilemap

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/loveforge/loveforge/internal/project"
)

// Change is one cell edit.
type Change struct {
	Index  int
	Before int
	After  int
}

// InBounds reports whether x,y is inside a grid.
func InBounds(x, y, w, h int) bool { return x >= 0 && y >= 0 && x < w && y < h }

// Index returns the row-major index of x,y.
func Index(x, y, w int) int { return y*w + x }

// XY returns the cell coordinates of an index.
func XY(i, w int) (int, int) { return i % w, i / w }

// Paint sets one cell. It returns nil when nothing changes.
func Paint(data []int, w, h, x, y, value int) []Change {
	if !InBounds(x, y, w, h) {
		return nil
	}
	i := Index(x, y, w)
	if data[i] == value {
		return nil
	}
	before := data[i]
	data[i] = value
	return []Change{{Index: i, Before: before, After: value}}
}

// Erase clears one cell.
func Erase(data []int, w, h, x, y int) []Change { return Paint(data, w, h, x, y, 0) }

// FloodFill replaces the connected region of the same value under x,y.
// It returns every changed cell. maxCells < 0 means unlimited.
func FloodFill(data []int, w, h, x, y, value, maxCells int) []Change {
	if !InBounds(x, y, w, h) {
		return nil
	}
	target := data[Index(x, y, w)]
	if target == value {
		return nil
	}
	type pt struct{ x, y int }
	stack := []pt{{x, y}}
	seen := make(map[int]bool)
	var changes []Change
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if !InBounds(p.x, p.y, w, h) {
			continue
		}
		i := Index(p.x, p.y, w)
		if seen[i] || data[i] != target {
			continue
		}
		seen[i] = true
		changes = append(changes, Change{Index: i, Before: target, After: value})
		data[i] = value
		if maxCells >= 0 && len(changes) >= maxCells {
			break
		}
		stack = append(stack,
			pt{p.x + 1, p.y}, pt{p.x - 1, p.y},
			pt{p.x, p.y + 1}, pt{p.x, p.y - 1})
	}
	return changes
}

// Rect paints a filled rectangle, clipped to the grid.
func Rect(data []int, w, h, x0, y0, x1, y1, value int) []Change {
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	var out []Change
	for y := max(y0, 0); y <= min(y1, h-1); y++ {
		for x := max(x0, 0); x <= min(x1, w-1); x++ {
			out = append(out, Paint(data, w, h, x, y, value)...)
		}
	}
	return out
}

// Line paints a Bresenham line, used to fill gaps between pointer samples.
func Line(data []int, w, h, x0, y0, x1, y1, value int) []Change {
	dx := abs(x1 - x0)
	sx := -1
	if x0 < x1 {
		sx = 1
	}
	dy := -abs(y1 - y0)
	sy := -1
	if y0 < y1 {
		sy = 1
	}
	err := dx + dy
	var out []Change
	for {
		out = append(out, Paint(data, w, h, x0, y0, value)...)
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
	return out
}

// TerrainMask computes the neighbour bitmask for a cell. Membership
// decides whether a neighbour belongs to the same terrain.
//
// 2x2: N=1 E=2 S=4 W=8.
// 3x3: N=1 NE=2 E=4 SE=8 S=16 SW=32 W=64 NW=128.
func TerrainMask(data []int, w, h, x, y int, members map[int]bool, mode string) int {
	at := func(dx, dy int) bool {
		nx, ny := x+dx, y+dy
		return InBounds(nx, ny, w, h) && members[data[Index(nx, ny, w)]]
	}
	if mode == "3x3" {
		mask := 0
		if at(0, -1) {
			mask |= 1
		}
		if at(1, -1) {
			mask |= 2
		}
		if at(1, 0) {
			mask |= 4
		}
		if at(1, 1) {
			mask |= 8
		}
		if at(0, 1) {
			mask |= 16
		}
		if at(-1, 1) {
			mask |= 32
		}
		if at(-1, 0) {
			mask |= 64
		}
		if at(-1, -1) {
			mask |= 128
		}
		return mask
	}
	mask := 0
	if at(0, -1) {
		mask |= 1
	}
	if at(1, 0) {
		mask |= 2
	}
	if at(0, 1) {
		mask |= 4
	}
	if at(-1, 0) {
		mask |= 8
	}
	return mask
}

// TerrainTile resolves a mask through rules, then default, then the first
// membership tile. It returns 0 when the terrain has no usable tile.
func TerrainTile(t *project.Terrain, mask int) int {
	if t == nil {
		return 0
	}
	if id, ok := t.Rules[strconv.Itoa(mask)]; ok && id > 0 {
		return id
	}
	if t.Default > 0 {
		return t.Default
	}
	if len(t.Tiles) > 0 {
		return t.Tiles[0]
	}
	return 0
}

// PaintAutotile paints a terrain cell and refreshes the 3x3 neighbourhood,
// returning every changed cell. It uses terrain.Rules. Painting outside
// the grid does nothing.
func PaintAutotile(layer *project.Layer, w, h, x, y int, terrain *project.Terrain) []Change {
	if terrain == nil || !InBounds(x, y, w, h) || len(layer.Data) != w*h {
		return nil
	}
	members := terrain.TerrainTiles()
	// Refuse to paint a terrain with no tiles at all.
	if len(members) == 0 && len(terrain.Rules) == 0 && terrain.Default == 0 {
		return nil
	}
	var out []Change
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			nx, ny := x+dx, y+dy
			if !InBounds(nx, ny, w, h) {
				continue
			}
			i := Index(nx, ny, w)
			// Paint the centre even if it was another terrain; refresh
			// neighbours only where they are already this terrain.
			if !(dx == 0 && dy == 0) && !members[layer.Data[i]] {
				continue
			}
			mask := TerrainMask(layer.Data, w, h, nx, ny, members, terrain.Mode)
			tileID := TerrainTile(terrain, mask)
			if tileID == 0 {
				continue
			}
			if layer.Data[i] != tileID {
				out = append(out, Change{Index: i, Before: layer.Data[i], After: tileID})
				layer.Data[i] = tileID
			}
		}
	}
	return out
}

// MaskBits names the set bits of a mask, for inspectors and tooltips.
func MaskBits(mode string, mask int) string {
	var parts []string
	if mode == "3x3" {
		names := []string{"N", "NE", "E", "SE", "S", "SW", "W", "NW"}
		for i, n := range names {
			if mask&(1<<i) != 0 {
				parts = append(parts, n)
			}
		}
	} else {
		names := []string{"N", "E", "S", "W"}
		for i, n := range names {
			if mask&(1<<i) != 0 {
				parts = append(parts, n)
			}
		}
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, "+")
}

// ApplyChanges reverts or reapplies cell changes. If before is true it
// restores Before, otherwise it applies After.
func ApplyChanges(data []int, changes []Change, before bool) {
	for _, c := range changes {
		if c.Index >= 0 && c.Index < len(data) {
			if before {
				data[c.Index] = c.Before
			} else {
				data[c.Index] = c.After
			}
		}
	}
}

// ValidateLayerTiles reports tile IDs outside a tileset.
func ValidateLayerTiles(layer *project.Layer, t *project.Tileset) error {
	for i, id := range layer.Data {
		if id > t.TileCount {
			return fmt.Errorf("cell %d uses tile %d beyond tileset tileCount %d", i, id, t.TileCount)
		}
	}
	return nil
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
