// Package cli implements the loveforge command line.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"encoding/json"

	"github.com/loveforge/loveforge/internal/agentops"
	"github.com/loveforge/loveforge/internal/compiler"
	"github.com/loveforge/loveforge/internal/console"
	"github.com/loveforge/loveforge/internal/exporter"
	"github.com/loveforge/loveforge/internal/project"
	"github.com/loveforge/loveforge/internal/runner"
	gameruntime "github.com/loveforge/loveforge/runtime"
	"github.com/loveforge/loveforge/templates"
)

// Version is the editor release.
const Version = "1.0.0"

// Run executes the CLI. With no arguments it opens the editor.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return runEditor(stdout, stderr)
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "new":
		return runNew(rest, stdout, stderr)
	case "play":
		return runPlay(rest, stdout, stderr)
	case "compile":
		return runCompile(rest, stdout, stderr)
	case "validate":
		return runValidate(rest, stdout, stderr)
	case "export":
		return runExport(rest, stdout, stderr)
	case "inspect":
		return runInspect(rest, stdout, stderr)
	case "apply":
		return runApply(rest, stdout, stderr)
	case "update-runtime":
		return runUpdateRuntime(rest, stdout, stderr)
	case "doctor":
		return runDoctor(stdout, stderr)
	case "version", "--version", "-v":
		fmt.Fprintf(stdout, "loveforge %s (LÖVE %s runtime %s)\n", Version, project.LoveVersion, gameruntime.Version)
		return 0
	case "help", "--help", "-h":
		usage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n", cmd)
		usage(stderr)
		return 2
	}
}

func usage(w io.Writer) {
	fmt.Fprint(w, `LoveForge - a 2D game maker for LÖVE 11.5

Usage:
  loveforge                     Open the editor
  loveforge new <dir>           Create a project from a starter template
  loveforge play <dir>          Compile and run a project
  loveforge compile <dir>       Compile event sheets to Lua
  loveforge validate <dir>      Validate project, scenes, tilesets and events
  loveforge export <dir>        Package .love, Windows, Linux or Android builds
  loveforge update-runtime <dir> Refresh the project's Lua runtime
  loveforge inspect <dir>       Print project state as JSON (for agents)
  loveforge apply <dir> -file ops.json
                                 Apply a JSON batch of editor ops (agents)
  loveforge doctor              Check the local toolchain
  loveforge version             Print the version

Flags for new:
  -name string       Project name (default derived from directory)
  -template string   topdown-rpg (default) or platformer
  -list              List starter templates

Flags for export:
  -target list       love,windows,linux,android (comma separated)
  -out dir           Output directory (default <project>/dist)
  -love-zip path     LÖVE 11.5 Windows package (.zip or directory with love.exe)
  -love-binary path  LÖVE 11.5 Linux binary
  -libs dir          Optional shared libraries for Linux bundles
  -appimagetool path Optional appimagetool for an AppImage
  -icon path         PNG icon for AppImage; .ico when rcedit is set
  -rcedit path       Optional rcedit.exe for Windows metadata
  -android-dir path  love-android checkout
  -android-sdk path  Android SDK root
  -android-ndk path  Android NDK root
  -keystore path     Android keystore
  -alias name        Android key alias
  -allow-unsigned    Permit an unsigned Android APK

Signing passwords are read from LOVEFORGE_ANDROID_STORE_PASSWORD and
LOVEFORGE_ANDROID_KEY_PASSWORD. They are never written to project.json.
`)
}

func runEditor(stdout, stderr io.Writer) int {
	if err := RunEditor(); err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 1
	}
	return 0
}

// RunEditor is replaced by the ui package through SetEditor to avoid a
// dependency cycle between cli and ui.
var editorEntry func() error

// SetEditor installs the editor's entry point.
func SetEditor(fn func() error) { editorEntry = fn }

func RunEditor() error {
	if editorEntry == nil {
		return errors.New("this build has no editor UI; use a command such as `loveforge new`, `play` or `export`")
	}
	return editorEntry()
}

func projectDirArg(rest []string) (string, []string, error) {
	dir := "."
	var flags []string
	for _, a := range rest {
		if strings.HasPrefix(a, "-") {
			flags = append(flags, a)
			continue
		}
		if dir != "." {
			return "", nil, fmt.Errorf("unexpected argument %q", a)
		}
		dir = a
	}
	return dir, flags, nil
}

func loadProject(dir string) (*project.Project, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	return project.Load(abs)
}

// normalizeArgs moves flags before positionals so both "cmd dir -flag"
// and "cmd -flag dir" work with the standard flag package.
func normalizeArgs(fs *flag.FlagSet, args []string) []string {
	var flags, positional []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if len(a) > 1 && a[0] == '-' {
			flags = append(flags, a)
			name := strings.TrimLeft(a, "-")
			if eq := strings.IndexByte(name, '='); eq >= 0 {
				continue
			}
			f := fs.Lookup(name)
			if f == nil {
				continue
			}
			if bf, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && bf.IsBoolFlag() {
				continue
			}
			if i+1 < len(args) {
				flags = append(flags, args[i+1])
				i++
			}
			continue
		}
		positional = append(positional, a)
	}
	return append(flags, positional...)
}

func runNew(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("new", flag.ContinueOnError)
	fs.SetOutput(stderr)
	name := fs.String("name", "", "project name")
	tmpl := fs.String("template", "topdown-rpg", "starter template")
	list := fs.Bool("list", false, "list templates")
	if err := fs.Parse(normalizeArgs(fs, args)); err != nil {
		return 2
	}
	if *list {
		for _, id := range templates.Names() {
			fmt.Fprintf(stdout, "%-14s %s\n", id, templates.DisplayName(id))
		}
		return 0
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: loveforge new <dir> [-name \"My Game\"] [-template topdown-rpg]")
		return 2
	}
	dest, err := filepath.Abs(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 1
	}
	gameName := *name
	if gameName == "" {
		gameName = titleFromDir(filepath.Base(dest))
	}
	slug := project.Slugify(gameName)
	if slug == "" {
		slug = "my-game"
	}
	if err := templates.Create(*tmpl, dest, gameName, slug); err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 1
	}
	p, err := project.Load(dest)
	if err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 1
	}
	if err := gameruntime.Ensure(p.Root); err != nil {
		fmt.Fprintf(stderr, "loveforge: install runtime: %v\n", err)
		return 1
	}
	if _, err := compiler.CompileProject(p); err != nil {
		fmt.Fprintf(stderr, "loveforge: compile events: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "created %s (%s)\n", p.Root, templates.DisplayName(*tmpl))
	fmt.Fprintf(stdout, "  cd %s\n  loveforge play .\n", filepath.Base(dest))
	return 0
}

func titleFromDir(base string) string {
	parts := strings.FieldsFunc(base, func(r rune) bool { return r == '-' || r == '_' || r == ' ' })
	for i, p := range parts {
		if p == "" {
			continue
		}
		parts[i] = strings.ToUpper(p[:1]) + p[1:]
	}
	if len(parts) == 0 {
		return "Untitled Game"
	}
	return strings.Join(parts, " ")
}

func runPlay(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("play", flag.ContinueOnError)
	fs.SetOutput(stderr)
	love := fs.String("love", "", "LÖVE executable")
	dir := "."
	if err := fs.Parse(normalizeArgs(fs, args)); err != nil {
		return 2
	}
	if fs.NArg() > 1 {
		fmt.Fprintln(stderr, "usage: loveforge play [dir] [-love path]")
		return 2
	}
	if fs.NArg() == 1 {
		dir = fs.Arg(0)
	}
	p, err := loadProject(dir)
	if err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 1
	}
	if _, err := compiler.CompileProject(p); err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 1
	}
	bin := *love
	if bin == "" {
		bin, err = runner.FindLove()
		if err != nil {
			fmt.Fprintf(stderr, "loveforge: %v\n", err)
			return 1
		}
	}
	ver, err := runner.Version(bin)
	if err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 1
	}
	if !strings.Contains(ver, project.LoveVersion) {
		fmt.Fprintf(stderr, "loveforge: warning: %s reports LÖVE %s, project targets %s\n", bin, ver, project.LoveVersion)
	}
	c := console.New(200)
	c.OnOutput = func(line console.Line) { fmt.Fprintln(stdout, line.Text) }
	r := runner.New(c)
	if err := r.Start(p, bin); err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 1
	}
	for r.Running() {
		time.Sleep(100 * time.Millisecond)
	}
	return 0
}

func runCompile(args []string, stdout, stderr io.Writer) int {
	dir, rest, err := projectDirArg(args)
	if err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 2
	}
	if len(rest) > 0 {
		fmt.Fprintln(stderr, "usage: loveforge compile [dir]")
		return 2
	}
	p, err := loadProject(dir)
	if err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 1
	}
	res, err := compiler.CompileProject(p)
	if err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 1
	}
	for _, f := range res.Written {
		fmt.Fprintf(stdout, "wrote %s\n", f)
	}
	for _, f := range res.Removed {
		fmt.Fprintf(stdout, "removed %s\n", f)
	}
	if len(res.Written) == 0 && len(res.Removed) == 0 {
		fmt.Fprintf(stdout, "%d event sheet(s) already up to date\n", res.Sheets)
	}
	return 0
}

func runValidate(args []string, stdout, stderr io.Writer) int {
	dir, rest, err := projectDirArg(args)
	if err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 2
	}
	if len(rest) > 0 {
		fmt.Fprintln(stderr, "usage: loveforge validate [dir]")
		return 2
	}
	p, err := loadProject(dir)
	if err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 1
	}
	errs := validateProject(p)
	if len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintf(stderr, "error: %v\n", e)
		}
		fmt.Fprintf(stderr, "%d problem(s)\n", len(errs))
		return 1
	}
	fmt.Fprintf(stdout, "ok: %s (%s)\n", p.Name, p.Root)
	return 0
}

// validateProject checks every scene, tileset, event sheet and asset.
func validateProject(p *project.Project) []error {
	var errs []error
	scenes, err := p.ListScenes()
	if err != nil {
		errs = append(errs, err)
	}
	if len(scenes) == 0 {
		errs = append(errs, errors.New("project has no scenes/*.json"))
	}
	sceneIDs := map[string]bool{}
	for _, rel := range scenes {
		s, err := p.LoadScene(rel)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if sceneIDs[s.ID] {
			errs = append(errs, fmt.Errorf("%s: duplicate scene id %q", rel, s.ID))
		}
		sceneIDs[s.ID] = true
		for _, layer := range s.Layers {
			if layer.Type == "tile" && layer.Tileset != "" {
				if _, err := p.LoadTileset(layer.Tileset); err != nil {
					errs = append(errs, fmt.Errorf("%s layer %s: %w", rel, layer.ID, err))
				}
			}
		}
		for _, e := range s.Entities {
			if e.Sprite != nil && e.Sprite.Image != "" {
				if _, err := p.Resolve(e.Sprite.Image); err != nil {
					errs = append(errs, fmt.Errorf("%s entity %s: %w", rel, e.ID, err))
				} else if !fileExists(filepath.Join(p.Root, filepath.FromSlash(e.Sprite.Image))) {
					errs = append(errs, fmt.Errorf("%s entity %s: missing sprite %s", rel, e.ID, e.Sprite.Image))
				}
			}
		}
	}
	tilesets, err := p.ListTilesets()
	if err != nil {
		errs = append(errs, err)
	}
	for _, rel := range tilesets {
		ts, err := p.LoadTileset(rel)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		abs := filepath.Join(p.Root, filepath.FromSlash(ts.Image))
		if !fileExists(abs) {
			errs = append(errs, fmt.Errorf("%s: missing image %s", rel, ts.Image))
		}
	}
	sheets, err := p.ListSheets()
	if err != nil {
		errs = append(errs, err)
	}
	validSheets := map[string]bool{}
	for _, rel := range sheets {
		sheet, err := p.LoadSheet(rel)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if _, err := compiler.CompileSheet(sheet, p); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", rel, err))
			continue
		}
		validSheets[sheet.ID] = true
	}
	for _, rel := range scenes {
		s, err := p.LoadScene(rel)
		if err != nil {
			continue
		}
		for _, id := range s.Events {
			if !validSheets[id] {
				errs = append(errs, fmt.Errorf("%s: unknown scene event sheet %q", rel, id))
			}
		}
		for _, e := range s.Entities {
			for _, id := range e.Events {
				if !validSheets[id] {
					errs = append(errs, fmt.Errorf("%s entity %s: unknown event sheet %q", rel, e.ID, id))
				}
			}
		}
	}
	if !fileExists(filepath.Join(p.Root, "runtime", "main.lua")) {
		errs = append(errs, errors.New("runtime/main.lua is missing; run `loveforge update-runtime .`"))
	}
	if !fileExists(filepath.Join(p.Root, "main.lua")) {
		errs = append(errs, errors.New("main.lua is missing; it must require src.game and boot"))
	}
	sort.SliceStable(errs, func(i, j int) bool { return errs[i].Error() < errs[j].Error() })
	return errs
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func runExport(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	fs.SetOutput(stderr)
	targets := fs.String("target", "love", "love,windows,linux,android")
	out := fs.String("out", "", "output directory")
	loveZip := fs.String("love-zip", "", "LÖVE Windows package")
	loveBin := fs.String("love-binary", "", "LÖVE Linux binary")
	libs := fs.String("libs", "", "Linux shared libraries")
	appimagetool := fs.String("appimagetool", "", "appimagetool")
	icon := fs.String("icon", "", "icon")
	rcedit := fs.String("rcedit", "", "rcedit.exe")
	androidDir := fs.String("android-dir", "", "love-android checkout")
	androidSDK := fs.String("android-sdk", "", "Android SDK")
	androidNDK := fs.String("android-ndk", "", "Android NDK")
	keystore := fs.String("keystore", "", "Android keystore")
	alias := fs.String("alias", "", "Android key alias")
	allowUnsigned := fs.Bool("allow-unsigned", false, "allow an unsigned APK")
	if err := fs.Parse(normalizeArgs(fs, args)); err != nil {
		return 2
	}
	if fs.NArg() > 1 {
		fmt.Fprintln(stderr, "usage: loveforge export [dir] [flags]")
		return 2
	}
	dir := "."
	if fs.NArg() == 1 {
		dir = fs.Arg(0)
	}
	p, err := loadProject(dir)
	if err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 1
	}
	opt := exporter.Options{
		OutDir:            absOrEmpty(*out),
		Targets:           splitList(*targets),
		LoveZip:           *loveZip,
		LoveBinary:        *loveBin,
		LibsDir:           *libs,
		AppImageTool:      *appimagetool,
		Icon:              *icon,
		Rcedit:            *rcedit,
		AndroidAndroidDir: *androidDir,
		AndroidSDK:        *androidSDK,
		AndroidNDK:        *androidNDK,
		AndroidKeystore:   *keystore,
		AndroidAlias:      *alias,
		AllowUnsigned:     *allowUnsigned,
		Log:               func(format string, a ...any) { fmt.Fprintf(stdout, format+"\n", a...) },
	}
	rep, err := exporter.Export(context.Background(), p, opt)
	if err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, "\nartifacts:")
	for _, a := range rep.Artifacts {
		fmt.Fprintf(stdout, "  %s\n", a)
	}
	return 0
}

func absOrEmpty(p string) string {
	if p == "" {
		return ""
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	return abs
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func runUpdateRuntime(args []string, stdout, stderr io.Writer) int {
	dir, rest, err := projectDirArg(args)
	if err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 2
	}
	if len(rest) > 0 {
		fmt.Fprintln(stderr, "usage: loveforge update-runtime [dir]")
		return 2
	}
	p, err := loadProject(dir)
	if err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 1
	}
	if err := gameruntime.Update(p.Root); err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "runtime %s installed in %s\n", gameruntime.Version, filepath.Join(p.Root, "runtime"))
	return 0
}

func runDoctor(stdout, stderr io.Writer) int {
	ok := true
	line := func(good bool, format string, a ...any) {
		mark := "ok  "
		if !good {
			mark = "miss"
			ok = false
		}
		fmt.Fprintf(stdout, "[%s] %s\n", mark, fmt.Sprintf(format, a...))
	}
	line(true, "loveforge %s on %s/%s", Version, runtime.GOOS, runtime.GOARCH)
	line(true, "Go toolchain %s", runtime.Version())
	love, err := runner.FindLove()
	if err != nil {
		line(false, "LÖVE not found (install 11.5 or set LOVE)")
	} else if ver, err := runner.Version(love); err != nil {
		line(false, "LÖVE at %s: %v", love, err)
	} else {
		line(strings.Contains(ver, project.LoveVersion), "LÖVE at %s (%s)", love, ver)
	}
	if runtime.GOOS == "linux" {
		display := os.Getenv("DISPLAY") + os.Getenv("WAYLAND_DISPLAY")
		line(display != "", "display server %q", display)
	}
	sdk := os.Getenv("ANDROID_HOME")
	if sdk == "" {
		sdk = os.Getenv("ANDROID_SDK_ROOT")
	}
	line(sdk != "", "Android SDK %q (only needed for APK export)", sdk)
	if _, err := exec.LookPath("java"); err == nil {
		out, _ := exec.Command("java", "-version").CombinedOutput()
		first := strings.SplitN(strings.TrimSpace(string(out)), "\n", 2)[0]
		line(true, "Java: %s", first)
	} else {
		line(false, "java not found (only needed for Android export)")
	}
	line(true, "project template cache: embedded")
	if !ok {
		fmt.Fprintln(stderr, "\nsome optional tools are missing; LoveForge still builds and plays .love projects")
	}
	return 0
}

func runInspect(args []string, stdout, stderr io.Writer) int {
	dir := "."
	if len(args) > 0 {
		dir = args[0]
	}
	p, err := loadProject(dir)
	if err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 1
	}
	state, err := agentops.Inspect(p)
	if err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 1
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	return boolToCode(enc.Encode(state))
}

func runApply(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("apply", flag.ContinueOnError)
	fs.SetOutput(stderr)
	file := fs.String("file", "", "ops JSON file ('-' or empty for stdin)")
	if err := fs.Parse(normalizeArgs(fs, args)); err != nil {
		return 2
	}
	if fs.NArg() > 1 {
		fmt.Fprintln(stderr, "usage: loveforge apply [dir] [-file ops.json]")
		return 2
	}
	dir := "."
	if fs.NArg() == 1 {
		dir = fs.Arg(0)
	}
	var data []byte
	var err error
	if *file == "" || *file == "-" {
		data, err = io.ReadAll(os.Stdin)
	} else {
		data, err = os.ReadFile(*file)
	}
	if err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 1
	}
	ops, err := agentops.ParseBatch(data)
	if err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 1
	}
	p, err := loadProject(dir)
	if err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 1
	}
	res, err := agentops.Apply(p, ops)
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(res)
	if err != nil {
		fmt.Fprintf(stderr, "loveforge: %v\n", err)
		return 1
	}
	return 0
}

func boolToCode(err error) int {
	if err != nil {
		return 1
	}
	return 0
}
