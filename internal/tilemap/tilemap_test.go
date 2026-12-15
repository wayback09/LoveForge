package tilemap

import (
	"testing"

	"github.com/loveforge/loveforge/internal/project"
)

func TestFloodFillAndRevert(t *testing.T) {
	w, h := 4, 3
	data := make([]int, w*h)
	data[Index(1, 1, w)] = 7
	changes := FloodFill(data, w, h, 0, 0, 2, -1)
	if len(changes) != 11 {
		t.Fatalf("filled %d cells, want 11", len(changes))
	}
	if data[Index(1, 1, w)] != 7 {
		t.Fatal("flood fill crossed a different value")
	}
	ApplyChanges(data, changes, true)
	for i, v := range data {
		if i != Index(1, 1, w) && v != 0 {
			t.Fatalf("cell %d = %d after revert", i, v)
		}
	}
}

func TestRectAndLineClip(t *testing.T) {
	w, h := 3, 3
	data := make([]int, 9)
	Rect(data, w, h, -2, -2, 1, 1, 4)
	if data[0] != 4 || data[4] != 4 || data[8] != 0 {
		t.Fatalf("unexpected rect data %v", data)
	}
	Line(data, w, h, 0, 0, 2, 2, 5)
	for i := 0; i < 9; i += 4 {
		if data[i] != 5 {
			t.Fatalf("diagonal missed cell %d: %v", i, data)
		}
	}
}

func TestTerrainMaskAndAutotile(t *testing.T) {
	w, h := 5, 5
	layer := &project.Layer{Data: make([]int, w*h)}
	terrain := &project.Terrain{
		ID: "grass", Mode: "3x3",
		Tiles: []int{1},
		Rules: map[string]int{
			"0": 1, "15": 2, "255": 3,
		},
		Default: 1,
	}
	changes := PaintAutotile(layer, w, h, 2, 2, terrain)
	if len(changes) != 1 || layer.Data[Index(2, 2, w)] != 1 {
		t.Fatalf("first paint: %v %v", changes, layer.Data)
	}
	// Painting the neighbours should refresh the centre through the mask.
	PaintAutotile(layer, w, h, 1, 2, terrain)
	PaintAutotile(layer, w, h, 3, 2, terrain)
	PaintAutotile(layer, w, h, 2, 1, terrain)
	PaintAutotile(layer, w, h, 2, 3, terrain)
	mask := TerrainMask(layer.Data, w, h, 2, 2, map[int]bool{1: true, 2: true, 3: true}, "3x3")
	if mask != 1|4|16|64 {
		t.Fatalf("mask = %d (%s), want cross mask", mask, MaskBits("3x3", mask))
	}
	if got := TerrainTile(terrain, mask); got != 1 {
		t.Fatalf("fallback tile = %d", got)
	}
}

func TestTerrain2x2Masks(t *testing.T) {
	w, h := 3, 3
	data := []int{
		0, 1, 0,
		0, 1, 1,
		0, 0, 0,
	}
	members := map[int]bool{1: true}
	if got := TerrainMask(data, w, h, 1, 1, members, "2x2"); got != 3 {
		t.Fatalf("mask = %d, want N|E", got)
	}
}
