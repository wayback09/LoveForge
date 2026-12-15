package ui

import (
	"github.com/loveforge/loveforge/internal/project"
	"github.com/loveforge/loveforge/internal/undo"
)

// snapshotScene copies the scene's entity and trigger lists for undo. The
// copies hold values, so moves and structural edits can be restored.
func snapshotScene(s *project.Scene) ([]project.Entity, []project.Trigger) {
	return append([]project.Entity(nil), s.Entities...), append([]project.Trigger(nil), s.Triggers...)
}

// pushSceneSnapshot records an edit already applied to s.
func (a *App) pushSceneSnapshot(name string, s *project.Scene, beforeE []project.Entity, beforeT []project.Trigger) {
	if s == nil {
		return
	}
	afterE := append([]project.Entity(nil), s.Entities...)
	afterT := append([]project.Trigger(nil), s.Triggers...)
	a.undo.Push(&undo.Func{
		Name: name,
		DoFn: func() {
			s.Entities, s.Triggers = afterE, afterT
			a.dirty = true
			a.canvasDirty = true
		},
		UndoFn: func() {
			s.Entities, s.Triggers = beforeE, beforeT
			a.dirty = true
			a.canvasDirty = true
		},
	})
}

// snapshotLayers copies a scene's layer list, keeping each layer's data slice.
func snapshotLayers(s *project.Scene) []project.Layer {
	return append([]project.Layer(nil), s.Layers...)
}

// pushLayersSnapshot records a layer edit already applied to s.
func (a *App) pushLayersSnapshot(name string, s *project.Scene, before []project.Layer) {
	if s == nil {
		return
	}
	after := snapshotLayers(s)
	a.undo.Push(&undo.Func{
		Name: name,
		DoFn: func() {
			s.Layers = after
			a.dirty = true
			a.canvasDirty = true
		},
		UndoFn: func() {
			s.Layers = before
			a.dirty = true
			a.canvasDirty = true
		},
	})
}
