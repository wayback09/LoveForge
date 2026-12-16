# Building LoveForge

## Prerequisites

| Tool | Why | Notes |
|---|---|---|
| Go 1.27+ | Builds the editor | `go version` |
| LÖVE 11.5 | Playtests & exports | On `PATH`, or set `LOVE=/path/to/love` |
| GTK3 runtime libs (Linux, editor UI only) | MyGo native editor UI | Runtime only — no dev headers needed |
| JDK + Android SDK/NDK | APK export only | Optional |
| Python 3 + Pillow | Regenerating template art only | Optional |

MyGo v0.11.1 is pure Go (no cgo), so no GTK3 dev headers, MinGW, or other C
compiler is required to build. At runtime the editor UI needs the GTK3
runtime on Linux (WebKitGTK only if using web windows); Windows needs
nothing extra (Direct3D11/WebView2) and macOS nothing (Metal/WKWebView).
Headless CLI commands do not open a window.

## Build & run

```sh
go build -o loveforge ./cmd/loveforge
./loveforge                 # opens the editor (welcome screen)
./loveforge .               # opens the project in the current folder
./loveforge doctor          # toolchain check
```

`make check` runs `go vet ./...`, `go test ./...`, and `go build ./...`.
CI (`.github/workflows/ci.yml`) does the same on Ubuntu and additionally
validates/compiles both starter templates.

## Cross-compiling

```sh
CGO_ENABLED=0 GOOS=windows go build -o loveforge.exe ./cmd/loveforge
CGO_ENABLED=0 GOOS=darwin  go build -o loveforge ./cmd/loveforge
CGO_ENABLED=0 GOOS=linux   go build -o loveforge ./cmd/loveforge
```

MyGo v0.11.1 is pure Go, so cross-compiling works from any OS with
`CGO_ENABLED=0` — no C toolchain required. For a headless CLI with no GUI
dependencies at all, build `./cmd/loveforge-cli`:

```sh
go build -o loveforge-cli ./cmd/loveforge-cli
```

This gives the same CLI commands (`new`, `validate`, `compile`, `export`)
without the editor UI; it has been verified with `GOOS=windows` vet and a
`GOOS=darwin` build.

## Regenerating starter templates & art

```sh
make templates   # python3 assetsgen/generate.py
```

This rewrites `templates/topdown-rpg`, `templates/platformer`, and the shared
branding assets deterministically (seeded pixel art + WAV audio). The Lua
runtime is copied into each template so templates are self-contained.
