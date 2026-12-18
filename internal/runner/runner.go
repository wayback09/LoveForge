// Package runner launches and supervises the LÖVE runtime, streams its
// output into the editor console, and signals hot reloads.
package runner

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/loveforge/loveforge/internal/console"
	"github.com/loveforge/loveforge/internal/project"
)

// Runner owns one playtest process.
type Runner struct {
	// StartScene, when set, overrides the project's start scene for the
	// next Start only (Play Scene preview). Cleared by Start.
	StartScene string
	mu         sync.Mutex
	cmd        *exec.Cmd
	console    *console.Console
	project    *project.Project
	love       string
	seq        int
	started    time.Time
}

// New returns a runner logging to c.
func New(c *console.Console) *Runner { return &Runner{console: c} }

// FindLove locates a LÖVE 11.5 executable. On Windows it prefers
// lovec.exe so stdout/stderr are visible, when it sits beside love.exe.
func FindLove() (string, error) {
	if p := os.Getenv("LOVE"); p != "" {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return preferConsole(p), nil
		}
	}
	if p, err := exec.LookPath("love"); err == nil {
		return preferConsole(p), nil
	}
	for _, name := range []string{"love.exe", "lovec.exe"} {
		if p, err := exec.LookPath(name); err == nil {
			return preferConsole(p), nil
		}
	}
	return "", errors.New("LÖVE was not found: install LÖVE 11.5 and put love on PATH, or set the LOVE environment variable")
}

func preferConsole(p string) string {
	if runtime.GOOS != "windows" {
		return p
	}
	base := strings.ToLower(filepath.Base(p))
	if base == "lovec.exe" {
		return p
	}
	cand := filepath.Join(filepath.Dir(p), "lovec.exe")
	if _, err := os.Stat(cand); err == nil {
		return cand
	}
	return p
}

// Version asks the executable for its version string.
func Version(love string) (string, error) {
	out, err := exec.Command(love, "--version").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s --version: %w", love, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// Start launches love against p.Root. It stops a previous process first.
func (r *Runner) Start(p *project.Project, love string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cmd != nil {
		return errors.New("playtest is already running")
	}
	if love == "" {
		var err error
		love, err = FindLove()
		if err != nil {
			return err
		}
	}
	if _, err := os.Stat(filepath.Join(p.Root, "main.lua")); err != nil {
		return fmt.Errorf("project has no main.lua: %w", err)
	}
	cmd := exec.Command(love, p.Root)
	configureProcess(cmd)
	cmd.Dir = p.Root
	cmd.Env = append(os.Environ(), "LOVEFORGE_DEV=1", "LOVEFORGE_PROJECT="+p.Root, "LOVEFORGE_STATE_DIR="+p.StateDir())
	// Drop a stale debug dump so the editor debugger never shows the
	// previous playtest's state.
	_ = os.Remove(filepath.Join(p.StateDir(), "debug.json"))
	if r.StartScene != "" {
		cmd.Env = append(cmd.Env, "LOVEFORGE_START_SCENE="+r.StartScene)
		r.StartScene = ""
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start LÖVE: %w", err)
	}
	r.cmd = cmd
	r.project = p
	r.love = love
	r.started = time.Now()
	r.seq = 0
	if r.console != nil {
		r.console.Add(console.System, fmt.Sprintf("playtest started: %s %s", love, p.Root))
	}
	go r.read(stdout, console.Info)
	go r.read(stderr, console.Error)
	go func(c *exec.Cmd) {
		err := c.Wait()
		r.mu.Lock()
		wasRunning := r.cmd == c
		if wasRunning {
			r.cmd = nil
		}
		r.mu.Unlock()
		if r.console != nil {
			if err != nil {
				r.console.Add(console.System, fmt.Sprintf("playtest exited: %v", err))
			} else {
				r.console.Add(console.System, fmt.Sprintf("playtest exited after %s", time.Since(r.started).Round(time.Millisecond)))
			}
		}
	}(cmd)
	return nil
}

func (r *Runner) read(rd io.Reader, level console.Level) {
	sc := bufio.NewScanner(rd)
	sc.Buffer(make([]byte, 4096), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if r.console == nil {
			continue
		}
		lv := level
		low := strings.ToLower(line)
		if strings.Contains(low, "error") || strings.Contains(low, "traceback") {
			lv = console.Error
		}
		r.console.Add(lv, line)
	}
	if err := sc.Err(); err != nil && r.console != nil {
		r.console.Add(console.Warn, "log stream: "+err.Error())
	}
}

// Stop terminates the playtest.
func (r *Runner) Stop() error {
	r.mu.Lock()
	cmd := r.cmd
	r.cmd = nil
	r.mu.Unlock()
	if cmd == nil || cmd.Process == nil {
		return nil
	}
	if r.console != nil {
		r.console.Add(console.System, "stopping playtest")
	}
	return terminateProcess(cmd.Process)
}

// Running reports whether a process is alive.
func (r *Runner) Running() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.cmd != nil
}

// ReloadMode is a hot-reload request.
type ReloadMode string

const (
	ReloadScripts ReloadMode = "scripts"
	ReloadScene   ReloadMode = "scene"
	ReloadAll     ReloadMode = "all"
	ReloadRestart ReloadMode = "restart"
)

type marker struct {
	Seq     int        `json:"seq"`
	Mode    ReloadMode `json:"mode"`
	Restart bool       `json:"restart"`
	At      time.Time  `json:"at"`
}

// Notify asks a running runtime to reload. It writes a small marker file
// atomically; the runtime polls it. This works without a network stack
// and across fused desktop builds.
func (r *Runner) Notify(mode ReloadMode) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cmd == nil || r.project == nil {
		return errors.New("playtest is not running")
	}
	r.seq++
	m := marker{Seq: r.seq, Mode: mode, Restart: mode == ReloadRestart, At: time.Now().UTC()}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	dir := r.project.StateDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := project.WriteFileAtomic(filepath.Join(dir, "reload.json"), b, 0o644); err != nil {
		return err
	}
	if r.console != nil {
		r.console.Add(console.System, fmt.Sprintf("hot reload: %s", mode))
	}
	return nil
}

// Started returns the launch time.
func (r *Runner) Started() time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.started
}

// Love returns the executable used for the current or last playtest.
func (r *Runner) Love() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.love
}
