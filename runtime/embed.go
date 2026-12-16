// Package gameruntime embeds the LÖVE 11.5 Lua runtime shipped with the
// editor and materializes it into projects.
package gameruntime

import (
	"embed"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Version is the runtime generation embedded in this binary.
const Version = "1.0.0"

//go:embed main.lua src
var files embed.FS

// FS returns the embedded runtime files rooted at the runtime directory.
func FS() fs.FS { return files }

// Materialize copies the runtime to <projectRoot>/runtime. Existing files
// are left untouched unless force is true.
func Materialize(projectRoot string, force bool) error {
	dest := filepath.Join(projectRoot, "runtime")
	return fs.WalkDir(files, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dest, filepath.FromSlash(path)), 0o755)
		}
		if strings.HasSuffix(path, ".go") {
			return nil
		}
		data, err := fs.ReadFile(files, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dest, filepath.FromSlash(path))
		if !force {
			if _, err := os.Stat(target); err == nil {
				return nil
			} else if !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		}
		return writeAtomic(target, data)
	})
}

// Ensure makes sure the runtime exists without overwriting local edits.
func Ensure(projectRoot string) error { return Materialize(projectRoot, false) }

// Update overwrites runtime files with this binary's copy.
func Update(projectRoot string) error { return Materialize(projectRoot, true) }

func writeAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".runtime-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Chmod(0o644); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		// Windows cannot replace an existing file with Rename.
		_ = os.Remove(path)
		if err2 := os.Rename(tmp, path); err2 != nil {
			return err
		}
	}
	return nil
}
