// Package console keeps a bounded, goroutine-safe log of editor and
// playtest output.
package console

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// Level classifies a line.
type Level int

const (
	Info Level = iota
	Warn
	Error
	System
)

// Line is one log entry.
type Line struct {
	At    time.Time
	Level Level
	Text  string
}

// Console is a ring buffer of the last N lines.
type Console struct {
	mu    sync.RWMutex
	lines []Line
	limit int
	seq   uint64

	// OnOutput, when set, is called for each new line outside the lock.
	// It must not block for long.
	OnOutput func(Line)
}

// New returns a console retaining limit lines (default 2000).
func New(limit int) *Console {
	if limit <= 0 {
		limit = 2000
	}
	return &Console{limit: limit}
}

// Add appends text, splitting on newlines and stripping trailing CR.
func (c *Console) Add(level Level, text string) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	parts := strings.Split(text, "\n")
	var added []Line
	c.mu.Lock()
	for _, p := range parts {
		if p == "" {
			continue
		}
		line := Line{At: time.Now(), Level: level, Text: p}
		c.lines = append(c.lines, line)
		added = append(added, line)
		c.seq++
	}
	if len(c.lines) > c.limit {
		c.lines = append([]Line(nil), c.lines[len(c.lines)-c.limit:]...)
	}
	cb := c.OnOutput
	c.mu.Unlock()
	if cb != nil {
		for _, line := range added {
			cb(line)
		}
	}
}

// Printf adds a formatted info line.
func (c *Console) Printf(format string, args ...any) { c.Add(Info, fmt.Sprintf(format, args...)) }

// Snapshot returns a copy of the current lines and the sequence number.
func (c *Console) Snapshot() ([]Line, uint64) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]Line, len(c.lines))
	copy(out, c.lines)
	return out, c.seq
}

// Len returns the number of retained lines.
func (c *Console) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.lines)
}

// Clear empties the console.
func (c *Console) Clear() {
	c.mu.Lock()
	c.lines = nil
	c.seq++
	c.mu.Unlock()
}
