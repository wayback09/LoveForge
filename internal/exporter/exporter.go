// Package exporter packages LoveForge projects as .love archives and
// fuses them with LÖVE 11.5 for Windows, Linux and Android.
package exporter

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/loveforge/loveforge/internal/compiler"
	"github.com/loveforge/loveforge/internal/project"
)

// Target names.
const (
	TargetLove    = "love"
	TargetWindows = "windows"
	TargetLinux   = "linux"
	TargetAndroid = "android"
)

// Logger receives progress lines.
type Logger func(format string, args ...any)

// Options are build inputs. Zero values fall back to project.json's
// export block and sensible defaults.
type Options struct {
	OutDir       string
	Targets      []string
	LoveZip      string // Windows directory or zip with love.exe
	LoveBinary   string // Linux LÖVE 11.5 binary
	LibsDir      string // optional shared libraries for Linux bundles
	AppImageTool string
	AppImageIcon string // PNG icon for AppImage (falls back to Linux.Icon)
	Icon         string // Windows .ico; CLI also accepts a PNG for AppImage
	Rcedit       string

	AndroidAndroidDir  string
	AndroidSDK         string
	AndroidNDK         string
	AndroidKeystore    string
	AndroidAlias       string
	AndroidTask        string
	AndroidPackage     string
	AndroidOrientation string
	AllowUnsigned      bool

	Log Logger
}

// Report lists generated artifacts.
type Report struct {
	Artifacts []string
}

func (r *Report) add(path string) { r.Artifacts = append(r.Artifacts, path) }

// Export builds every requested target.
func Export(ctx context.Context, p *project.Project, opt Options) (*Report, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if len(opt.Targets) == 0 {
		opt.Targets = []string{TargetLove}
	}
	opt.merge(p)
	out := opt.OutDir
	if out == "" {
		out = filepath.Join(p.Root, "dist")
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return nil, err
	}
	if opt.Log == nil {
		opt.Log = func(string, ...any) {}
	}
	rep := &Report{}
	lovePath := filepath.Join(out, p.Slug+"-"+p.Version+".love")
	if err := BuildLove(p, lovePath, opt.Log); err != nil {
		return nil, err
	}
	rep.add(lovePath)
	for _, target := range opt.Targets {
		target = strings.ToLower(strings.TrimSpace(target))
		switch target {
		case TargetLove:
		case TargetWindows:
			arts, err := exportWindows(p, lovePath, out, opt)
			if err != nil {
				return rep, err
			}
			for _, a := range arts {
				rep.add(a)
			}
		case TargetLinux:
			arts, err := exportLinux(ctx, p, lovePath, out, opt)
			if err != nil {
				return rep, err
			}
			for _, a := range arts {
				rep.add(a)
			}
		case TargetAndroid:
			art, err := exportAndroid(ctx, p, lovePath, out, opt)
			if err != nil {
				return rep, err
			}
			rep.add(art)
		case "":
		default:
			return rep, fmt.Errorf("unknown export target %q", target)
		}
	}
	return rep, nil
}

func (o *Options) merge(p *project.Project) {
	if o.LoveZip == "" {
		o.LoveZip = p.Export.Windows.LoveZip
	}
	if o.Rcedit == "" {
		o.Rcedit = p.Export.Windows.Rcedit
	}
	if o.LoveBinary == "" {
		o.LoveBinary = p.Export.Linux.LoveBinary
	}
	if o.LibsDir == "" {
		o.LibsDir = p.Export.Linux.LibsDir
	}
	if o.AppImageTool == "" {
		o.AppImageTool = p.Export.Linux.AppImageTool
	}
	if o.AppImageIcon == "" {
		o.AppImageIcon = p.Export.Linux.Icon
	}
	if o.Icon == "" {
		o.Icon = p.Export.Windows.Icon
	}
	if o.AndroidAndroidDir == "" {
		o.AndroidAndroidDir = p.Export.Android.LoveAndroidDir
	}
	if o.AndroidSDK == "" {
		o.AndroidSDK = p.Export.Android.SDK
	}
	if o.AndroidNDK == "" {
		o.AndroidNDK = p.Export.Android.NDK
	}
	if o.AndroidKeystore == "" {
		o.AndroidKeystore = p.Export.Android.Keystore
	}
	if o.AndroidAlias == "" {
		o.AndroidAlias = p.Export.Android.Alias
	}
	if o.AndroidTask == "" {
		o.AndroidTask = p.Export.Android.Task
	}
	if o.AndroidPackage == "" {
		o.AndroidPackage = p.Export.Android.Package
	}
	if o.AndroidOrientation == "" {
		o.AndroidOrientation = p.Export.Android.Orientation
	}
	if !o.AllowUnsigned {
		o.AllowUnsigned = p.Export.Android.AllowUnsigned
	}
	if o.AndroidTask == "" {
		o.AndroidTask = "assembleEmbedNoRecordRelease"
	}
}

// BuildLove validates, compiles event sheets and writes a deterministic
// .love archive.
func BuildLove(p *project.Project, outPath string, log Logger) error {
	if log == nil {
		log = func(string, ...any) {}
	}
	if err := p.Validate(); err != nil {
		return err
	}
	if _, err := compiler.CompileProject(p); err != nil {
		return fmt.Errorf("compile events: %w", err)
	}
	data, err := Archive(p)
	if err != nil {
		return err
	}
	if err := project.WriteFileAtomic(outPath, data, 0o644); err != nil {
		return err
	}
	log("wrote %s (%s)", outPath, humanBytes(int64(len(data))))
	return nil
}

// Archive returns the .love zip bytes. Editor-only files (events/*.json,
// .loveforge, .git, tools) are excluded.
func Archive(p *project.Project) ([]byte, error) {
	files, err := archiveFiles(p)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, errors.New("nothing to archive")
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	stamp := time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, rel := range files {
		name := archiveEntryName(rel)
		if name == "" {
			continue // runtime/main.lua is an editor-side shim, not shipped
		}
		abs := filepath.Join(p.Root, filepath.FromSlash(rel))
		data, err := os.ReadFile(abs)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", rel, err)
		}
		h := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: stamp}
		h.SetMode(0o644)
		w, err := zw.CreateHeader(h)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(data); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// archiveEntryName maps a project-relative file to its name inside the
// .love archive. The runtime sources live at src/ in the archive so
// LÖVE's loader finds require("src.game") at the zip root regardless of
// the working directory the game is launched from; on disk they stay
// under runtime/src/ (editor folder runs use the package.path shim).
// Returns "" for files that must not ship.
func archiveEntryName(rel string) string {
	if rel == "runtime/main.lua" {
		return ""
	}
	if strings.HasPrefix(rel, "runtime/src/") {
		return "src/" + strings.TrimPrefix(rel, "runtime/src/")
	}
	return rel
}

func archiveFiles(p *project.Project) ([]string, error) {
	if _, err := os.Stat(filepath.Join(p.Root, "main.lua")); err != nil {
		return nil, fmt.Errorf("project is missing main.lua: %w", err)
	}
	if _, err := os.Stat(filepath.Join(p.Root, "runtime", "main.lua")); err != nil {
		return nil, fmt.Errorf("project is missing runtime/main.lua; run `loveforge update-runtime`")
	}
	var files []string
	addDir := func(rel string, allow func(string) bool) error {
		root := filepath.Join(p.Root, filepath.FromSlash(rel))
		info, err := os.Stat(root)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if !info.IsDir() {
			files = append(files, rel)
			return nil
		}
		return filepath.WalkDir(root, func(abs string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			r, err := p.Rel(abs)
			if err != nil {
				return err
			}
			if allow == nil || allow(r) {
				files = append(files, r)
			}
			return nil
		})
	}
	for _, f := range []string{"project.json", "main.lua", "conf.lua", "LICENSE", "LICENSE.txt", "credits.txt", "credits.md"} {
		if st, err := os.Stat(filepath.Join(p.Root, f)); err == nil && !st.IsDir() {
			files = append(files, f)
		}
	}
	for _, d := range []string{"runtime", "scenes", "tilesets", "scripts", "assets"} {
		if err := addDir(d, func(_ string) bool { return true }); err != nil {
			return nil, err
		}
	}
	// Never ship editor state, event sources, VCS metadata or caches.
	clean := files[:0]
	seen := map[string]bool{}
	for _, f := range files {
		low := strings.ToLower(f)
		if strings.HasPrefix(f, ".loveforge/") || strings.Contains(f, "/.loveforge/") ||
			strings.HasPrefix(low, "loveforge-state/") || strings.Contains(low, "/loveforge-state/") ||
			strings.Contains(low, "/.git/") || strings.HasPrefix(low, ".git/") ||
			strings.Contains(low, "__pycache__/") || strings.HasSuffix(low, ".tmp") ||
			strings.HasPrefix(low, "events/") {
			continue
		}
		if !seen[f] {
			seen[f] = true
			clean = append(clean, f)
		}
	}
	sort.Strings(clean)
	return clean, nil
}

func exportWindows(p *project.Project, lovePath, out string, opt Options) ([]string, error) {
	if opt.LoveZip == "" {
		return nil, errors.New("windows export needs the LÖVE 11.5 Windows package (loveZip)")
	}
	src, cleanup, err := resolveLoveDir(opt.LoveZip)
	if err != nil {
		return nil, err
	}
	defer cleanup()
	exeSrc := filepath.Join(src, "love.exe")
	if _, err := os.Stat(exeSrc); err != nil {
		return nil, fmt.Errorf("windows package has no love.exe: %w", err)
	}
	dir := filepath.Join(out, p.Slug+"-windows-x86_64")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	exeDst := filepath.Join(dir, p.Slug+".exe")
	if err := fuse(exeSrc, lovePath, exeDst, 0o755); err != nil {
		return nil, err
	}
	if opt.Rcedit != "" {
		if _, err := os.Stat(opt.Rcedit); err != nil {
			return nil, fmt.Errorf("rcedit: %w", err)
		}
		if opt.Icon != "" {
			if _, err := os.Stat(opt.Icon); err != nil {
				return nil, fmt.Errorf("icon: %w", err)
			}
			if err := runCommand(context.Background(), src, opt.Log, opt.Rcedit, exeDst, "--set-icon", opt.Icon); err != nil {
				return nil, fmt.Errorf("rcedit: %w", err)
			}
		}
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		name := e.Name()
		low := strings.ToLower(name)
		if e.IsDir() || low == "love.exe" || low == "lovec.exe" || low == "game.love" {
			continue
		}
		if err := copyFile(filepath.Join(src, name), filepath.Join(dir, name)); err != nil {
			return nil, err
		}
	}
	zipPath := filepath.Join(out, p.Slug+"-"+p.Version+"-windows-x86_64.zip")
	if err := zipDirectory(dir, zipPath); err != nil {
		return nil, err
	}
	opt.Log("wrote %s", zipPath)
	return []string{exeDst, zipPath}, nil
}

func exportLinux(ctx context.Context, p *project.Project, lovePath, out string, opt Options) ([]string, error) {
	if opt.LoveBinary == "" {
		return nil, errors.New("linux export needs the LÖVE 11.5 Linux binary (loveBinary)")
	}
	if err := checkELF(opt.LoveBinary); err != nil {
		return nil, err
	}
	bin := filepath.Join(out, p.Slug)
	if err := fuse(opt.LoveBinary, lovePath, bin, 0o755); err != nil {
		return nil, err
	}
	var arts []string
	arts = append(arts, bin)
	tarPath := filepath.Join(out, p.Slug+"-"+p.Version+"-linux-x86_64.tar.gz")
	if err := makeTarball(p, bin, tarPath, opt); err != nil {
		return nil, err
	}
	arts = append(arts, tarPath)
	opt.Log("wrote %s", tarPath)
	if opt.AppImageTool != "" {
		appImage := filepath.Join(out, p.Slug+"-"+p.Version+"-x86_64.AppImage")
		if err := makeAppImage(ctx, p, bin, appImage, opt); err != nil {
			return nil, err
		}
		arts = append(arts, appImage)
	}
	return arts, nil
}

func makeTarball(p *project.Project, bin, out string, opt Options) error {
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	defer f.Close()
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	add := func(name string, data []byte, mode fs.FileMode) error {
		h := &tar.Header{Name: name, Mode: int64(mode.Perm()), Size: int64(len(data)), ModTime: time.Unix(0, 0)}
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		_, err := tw.Write(data)
		return err
	}
	b, err := os.ReadFile(bin)
	if err != nil {
		return err
	}
	if err := add(p.Slug, b, 0o755); err != nil {
		return err
	}
	readme := fmt.Sprintf("%s %s\n\nRun ./%s. Built with LoveForge, LÖVE 11.5.\n", p.Name, p.Version, p.Slug)
	if err := add("README.txt", []byte(readme), 0o644); err != nil {
		return err
	}
	for _, name := range []string{"LICENSE", "LICENSE.txt"} {
		b, err := os.ReadFile(filepath.Join(filepath.Dir(opt.LoveBinary), name))
		if err == nil {
			if err := add("LICENSE-love.txt", b, 0o644); err != nil {
				return err
			}
			break
		}
	}
	if opt.LibsDir != "" {
		root := opt.LibsDir
		err := filepath.WalkDir(root, func(abs string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(root, abs)
			if err != nil {
				return err
			}
			b, err := os.ReadFile(abs)
			if err != nil {
				return err
			}
			info, _ := d.Info()
			mode := fs.FileMode(0o644)
			if info != nil {
				mode = info.Mode()
			}
			return add("lib/"+filepath.ToSlash(rel), b, mode)
		})
		if err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}

func makeAppImage(ctx context.Context, p *project.Project, bin, out string, opt Options) error {
	if _, err := os.Stat(opt.AppImageTool); err != nil {
		return fmt.Errorf("appimagetool: %w", err)
	}
	icon := opt.AppImageIcon
	if icon == "" && strings.EqualFold(filepath.Ext(opt.Icon), ".png") {
		icon = opt.Icon
	}
	if icon == "" {
		icon = filepath.Join(p.Root, "resources", "icon.png")
	}
	if _, err := os.Stat(icon); err != nil {
		return fmt.Errorf("AppImage needs a PNG icon: %w", err)
	}
	dir, err := os.MkdirTemp("", "loveforge-appimage-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	appDir := filepath.Join(dir, p.Name+".AppDir")
	if err := os.MkdirAll(filepath.Join(appDir, "usr", "bin"), 0o755); err != nil {
		return err
	}
	if err := copyFile(bin, filepath.Join(appDir, "usr", "bin", p.Slug)); err != nil {
		return err
	}
	_ = os.Chmod(filepath.Join(appDir, "usr", "bin", p.Slug), 0o755)
	script := "#!/bin/sh\nHERE=\"$(dirname \"$(readlink -f \"$0\")\")\"\nexport LD_LIBRARY_PATH=\"$HERE/usr/lib:$LD_LIBRARY_PATH\"\nexec \"$HERE/usr/bin/" + p.Slug + "\" \"$@\"\n"
	if err := os.WriteFile(filepath.Join(appDir, "AppRun"), []byte(script), 0o755); err != nil {
		return err
	}
	desktop := fmt.Sprintf("[Desktop Entry]\nType=Application\nName=%s\nExec=%s\nIcon=%s\nCategories=Game;\nTerminal=false\n", p.Name, p.Slug, p.Slug)
	if err := os.WriteFile(filepath.Join(appDir, p.Slug+".desktop"), []byte(desktop), 0o644); err != nil {
		return err
	}
	iconData, err := os.ReadFile(icon)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(appDir, p.Slug+".png"), iconData, 0o644); err != nil {
		return err
	}
	if opt.LibsDir != "" {
		libs := filepath.Join(appDir, "usr", "lib")
		if err := copyTree(opt.LibsDir, libs); err != nil {
			return err
		}
	}
	if err := runCommand(ctx, appDir, opt.Log, opt.AppImageTool, "--no-appstream", appDir, out); err != nil {
		return fmt.Errorf("appimagetool: %w", err)
	}
	_ = os.Chmod(out, 0o755)
	opt.Log("wrote %s", out)
	return nil
}

func exportAndroid(ctx context.Context, p *project.Project, lovePath, out string, opt Options) (string, error) {
	root := opt.AndroidAndroidDir
	if root == "" {
		return "", errors.New("android export needs love-android (androidAndroidDir)")
	}
	if _, err := os.Stat(filepath.Join(root, "gradlew")); err != nil {
		if _, err2 := os.Stat(filepath.Join(root, "gradlew.bat")); err2 != nil {
			return "", fmt.Errorf("love-android checkout has no gradlew: %s", root)
		}
	}
	if err := validateAndroidSDK(opt.AndroidSDK); err != nil {
		return "", err
	}
	if opt.AndroidNDK != "" {
		if st, err := os.Stat(opt.AndroidNDK); err != nil || !st.IsDir() {
			return "", fmt.Errorf("android NDK not found: %s", opt.AndroidNDK)
		}
	}
	if opt.AndroidKeystore != "" {
		if _, err := os.Stat(opt.AndroidKeystore); err != nil {
			return "", fmt.Errorf("android keystore: %w", err)
		}
		if opt.AndroidAlias == "" {
			return "", errors.New("android keystore needs an alias")
		}
	} else if !opt.AllowUnsigned {
		return "", errors.New("android release needs a keystore and alias, or allowUnsigned")
	}
	embed := filepath.Join(root, "app", "src", "embed", "assets")
	if err := os.MkdirAll(embed, 0o755); err != nil {
		return "", err
	}
	loveData, err := os.ReadFile(lovePath)
	if err != nil {
		return "", err
	}
	if err := project.WriteFileAtomic(filepath.Join(embed, "game.love"), loveData, 0o644); err != nil {
		return "", err
	}
	if opt.AndroidSDK != "" {
		props := "sdk.dir=" + strings.ReplaceAll(opt.AndroidSDK, "\\", "\\\\") + "\n"
		if err := os.WriteFile(filepath.Join(root, "local.properties"), []byte(props), 0o644); err != nil {
			return "", err
		}
	}
	args := []string{opt.AndroidTask, "--no-daemon"}
	if opt.AndroidPackage != "" {
		args = append(args, "-Papp.application_id="+opt.AndroidPackage)
	}
	if p.Name != "" {
		args = append(args, "-Papp.name="+p.Name)
	}
	if p.Version != "" {
		args = append(args, "-Papp.version_name="+p.Version)
	}
	args = append(args, fmt.Sprintf("-Papp.version_code=%d", versionCode(p.Version)))
	if opt.AndroidOrientation != "" {
		args = append(args, "-Papp.orientation="+opt.AndroidOrientation)
	}
	gradlew := filepath.Join(root, "gradlew")
	if _, err := os.Stat(gradlew); err != nil {
		gradlew = filepath.Join(root, "gradlew.bat")
	}
	if err := runCommand(ctx, root, opt.Log, gradlew, args...); err != nil {
		return "", fmt.Errorf("gradle %s: %w", opt.AndroidTask, err)
	}
	apk, err := newestAPK(filepath.Join(root, "app", "build", "outputs", "apk"))
	if err != nil {
		return "", err
	}
	final := filepath.Join(out, p.Slug+"-"+p.Version+".apk")
	if opt.AndroidKeystore != "" {
		signed, err := signAPK(ctx, apk, final, opt)
		if err != nil {
			return "", err
		}
		opt.Log("signed %s", signed)
		return signed, nil
	}
	if err := copyFile(apk, final); err != nil {
		return "", err
	}
	opt.Log("wrote unsigned %s", final)
	return final, nil
}

func validateAndroidSDK(sdk string) error {
	if sdk == "" {
		sdk = os.Getenv("ANDROID_HOME")
	}
	if sdk == "" {
		sdk = os.Getenv("ANDROID_SDK_ROOT")
	}
	if sdk == "" {
		return errors.New("android SDK not set (set ANDROID_HOME or the android sdk option)")
	}
	st, err := os.Stat(sdk)
	if err != nil || !st.IsDir() {
		return fmt.Errorf("android SDK not found: %s", sdk)
	}
	for _, sub := range []string{"platforms", "build-tools"} {
		entries, err := os.ReadDir(filepath.Join(sdk, sub))
		if err != nil || len(entries) == 0 {
			return fmt.Errorf("android SDK %s has no installed %s", sdk, sub)
		}
	}
	return nil
}

func signAPK(ctx context.Context, in, out string, opt Options) (string, error) {
	sdk := opt.AndroidSDK
	if sdk == "" {
		sdk = os.Getenv("ANDROID_HOME")
	}
	if sdk == "" {
		sdk = os.Getenv("ANDROID_SDK_ROOT")
	}
	tools, err := os.ReadDir(filepath.Join(sdk, "build-tools"))
	if err != nil || len(tools) == 0 {
		return "", errors.New("no Android build-tools for apksigner")
	}
	var versions []string
	for _, t := range tools {
		if t.IsDir() {
			versions = append(versions, t.Name())
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(versions)))
	toolDir := filepath.Join(sdk, "build-tools", versions[0])
	apksigner := filepath.Join(toolDir, "apksigner")
	zipalign := filepath.Join(toolDir, "zipalign")
	if runtime.GOOS == "windows" {
		apksigner += ".bat"
		zipalign += ".exe"
	}
	aligned := out + ".aligned.apk"
	if _, err := os.Stat(zipalign); err == nil {
		if err := runCommand(ctx, toolDir, opt.Log, zipalign, "-f", "-p", "4", in, aligned); err != nil {
			return "", err
		}
		in = aligned
		defer os.Remove(aligned)
	}
	storeEnv := "LOVEFORGE_ANDROID_STORE_PASSWORD"
	keyEnv := "LOVEFORGE_ANDROID_KEY_PASSWORD"
	if os.Getenv(storeEnv) == "" || os.Getenv(keyEnv) == "" {
		return "", fmt.Errorf("set %s and %s to sign the APK", storeEnv, keyEnv)
	}
	if err := runCommand(ctx, toolDir, opt.Log, apksigner, "sign",
		"--ks", opt.AndroidKeystore,
		"--ks-key-alias", opt.AndroidAlias,
		"--ks-pass", "env:"+storeEnv,
		"--key-pass", "env:"+keyEnv,
		"--out", out, in); err != nil {
		return "", err
	}
	return out, nil
}

func newestAPK(root string) (string, error) {
	var best string
	var bestTime time.Time
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".apk") {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		if best == "" || info.ModTime().After(bestTime) {
			best, bestTime = path, info.ModTime()
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if best == "" {
		return "", fmt.Errorf("no APK under %s", root)
	}
	return best, nil
}

func versionCode(v string) int {
	n := 0
	for _, part := range strings.Split(v, ".") {
		var x int
		fmt.Sscanf(part, "%d", &x)
		n = n*100 + x
	}
	if n <= 0 {
		return 1
	}
	return n
}

func resolveLoveDir(path string) (string, func(), error) {
	st, err := os.Stat(path)
	if err != nil {
		return "", func() {}, fmt.Errorf("LÖVE package: %w", err)
	}
	if st.IsDir() {
		return path, func() {}, nil
	}
	dir, err := os.MkdirTemp("", "loveforge-love-*")
	if err != nil {
		return "", func() {}, err
	}
	cleanup := func() { os.RemoveAll(dir) }
	zr, err := zip.OpenReader(path)
	if err != nil {
		cleanup()
		return "", func() {}, fmt.Errorf("open LÖVE zip: %w", err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		name := filepath.Clean(filepath.FromSlash(f.Name))
		if strings.HasPrefix(name, "..") || filepath.IsAbs(name) {
			cleanup()
			return "", func() {}, fmt.Errorf("unsafe path in LÖVE zip: %s", f.Name)
		}
		dst := filepath.Join(dir, name)
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(dst, 0o755); err != nil {
				cleanup()
				return "", func() {}, err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			cleanup()
			return "", func() {}, err
		}
		rc, err := f.Open()
		if err != nil {
			cleanup()
			return "", func() {}, err
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			cleanup()
			return "", func() {}, err
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			cleanup()
			return "", func() {}, err
		}
	}
	return dir, cleanup, nil
}

func checkELF(path string) error {
	st, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("LÖVE Linux binary: %w", err)
	}
	if st.IsDir() {
		return fmt.Errorf("LÖVE Linux binary is a directory: %s", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var magic [4]byte
	if _, err := io.ReadFull(f, magic[:]); err != nil {
		return err
	}
	if string(magic[:]) != "\x7fELF" {
		return fmt.Errorf("%s is not an ELF binary", path)
	}
	return nil
}

func fuse(base, lovePath, out string, mode fs.FileMode) error {
	in, err := os.Open(base)
	if err != nil {
		return err
	}
	defer in.Close()
	data, err := os.ReadFile(lovePath)
	if err != nil {
		return err
	}
	tmp := out + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, in); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Chmod(tmp, mode); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, out); err != nil {
		// Windows cannot replace an existing file with Rename.
		_ = os.Remove(out)
		if err2 := os.Rename(tmp, out); err2 != nil {
			return err
		}
	}
	return nil
}

func zipDirectory(dir, out string) error {
	files, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	for _, e := range files {
		if e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return err
		}
		w, err := zw.CreateHeader(&zip.FileHeader{Name: e.Name(), Method: zip.Deflate})
		if err != nil {
			return err
		}
		if _, err := w.Write(data); err != nil {
			return err
		}
	}
	return zw.Close()
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(path, target)
	})
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	if st, err := os.Stat(src); err == nil {
		_ = os.Chmod(dst, st.Mode())
	}
	return nil
}

func runCommand(ctx context.Context, dir string, log Logger, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = os.Environ()
	lw := &lineWriter{log: log}
	cmd.Stdout = lw
	cmd.Stderr = lw
	if log != nil {
		log("$ %s %s", filepath.Base(name), strings.Join(args, " "))
	}
	if err := cmd.Run(); err != nil {
		return err
	}
	return nil
}

type lineWriter struct {
	log Logger
	buf []byte
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.buf = append(w.buf, p...)
	for {
		i := bytes.IndexByte(w.buf, '\n')
		if i < 0 {
			break
		}
		if w.log != nil {
			w.log("%s", strings.TrimRight(string(w.buf[:i]), "\r"))
		}
		w.buf = w.buf[i+1:]
	}
	return len(p), nil
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}
