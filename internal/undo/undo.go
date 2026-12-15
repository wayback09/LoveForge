// Package undo provides a bounded undo/redo command stack.
package undo

import "sync"

// Command is one reversible edit.
type Command interface {
	// Label is shown in menus, e.g. "Paint tiles".
	Label() string
	// Apply performs or redoes the edit.
	Apply()
	// Revert undoes the edit.
	Revert()
	// Merge absorbs a later command of the same kind. Returning true
	// discards next after absorbing it.
	Merge(next Command) bool
}

// Stack is a bounded undo/redo history. It is safe for use from one UI
// goroutine; changes are announced through OnChange.
type Stack struct {
	mu       sync.Mutex
	undo     []Command
	redo     []Command
	Limit    int
	OnChange func()
}

// New returns a stack with a 200-command limit.
func New() *Stack { return &Stack{Limit: 200} }

// Do applies c, clears redo, and records it.
func (s *Stack) Do(c Command) {
	if c == nil {
		return
	}
	s.mu.Lock()
	c.Apply()
	if n := len(s.undo); n > 0 && s.undo[n-1].Merge(c) {
		s.redo = nil
		s.mu.Unlock()
		s.changed()
		return
	}
	s.undo = append(s.undo, c)
	if s.Limit > 0 && len(s.undo) > s.Limit {
		s.undo = append([]Command(nil), s.undo[len(s.undo)-s.Limit:]...)
	}
	s.redo = nil
	s.mu.Unlock()
	s.changed()
}

// Push records an already-applied command.
func (s *Stack) Push(c Command) {
	if c == nil {
		return
	}
	s.mu.Lock()
	s.undo = append(s.undo, c)
	s.redo = nil
	s.mu.Unlock()
	s.changed()
}

// Undo reverts the newest command.
func (s *Stack) Undo() bool {
	s.mu.Lock()
	n := len(s.undo)
	if n == 0 {
		s.mu.Unlock()
		return false
	}
	c := s.undo[n-1]
	s.undo = s.undo[:n-1]
	c.Revert()
	s.redo = append(s.redo, c)
	s.mu.Unlock()
	s.changed()
	return true
}

// Redo re-applies the newest undone command.
func (s *Stack) Redo() bool {
	s.mu.Lock()
	n := len(s.redo)
	if n == 0 {
		s.mu.Unlock()
		return false
	}
	c := s.redo[n-1]
	s.redo = s.redo[:n-1]
	c.Apply()
	s.undo = append(s.undo, c)
	s.mu.Unlock()
	s.changed()
	return true
}

// CanUndo reports whether Undo would do anything.
func (s *Stack) CanUndo() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.undo) > 0
}

// CanRedo reports whether Redo would do anything.
func (s *Stack) CanRedo() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.redo) > 0
}

// Labels returns the next undo and redo labels.
func (s *Stack) Labels() (undoLabel, redoLabel string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.undo) > 0 {
		undoLabel = s.undo[len(s.undo)-1].Label()
	}
	if len(s.redo) > 0 {
		redoLabel = s.redo[len(s.redo)-1].Label()
	}
	return
}

// Reset clears both stacks.
func (s *Stack) Reset() {
	s.mu.Lock()
	s.undo, s.redo = nil, nil
	s.mu.Unlock()
	s.changed()
}

func (s *Stack) changed() {
	if s.OnChange != nil {
		s.OnChange()
	}
}

// Func is a command made of two closures.
type Func struct {
	Name   string
	DoFn   func()
	UndoFn func()
}

func (f *Func) Label() string   { return f.Name }
func (f *Func) Apply()          { if f.DoFn != nil { f.DoFn() } }
func (f *Func) Revert()         { if f.UndoFn != nil { f.UndoFn() } }
func (f *Func) Merge(Command) bool { return false }
