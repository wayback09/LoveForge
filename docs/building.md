# Building LoveForge

## Prerequisites

| Tool | Why | Notes |
|---|---|---|
| Go 1.27+ | Builds the editor | `go version` |
| LÖVE 11.5 | Playtests & exports | On `PATH`, or set `LOVE=/path/to/love` |
| GTK3 dev headers (Linux) | MyGo editor UI | `sudo apt install libgtk-3-dev pkg-config gcc` |
| gcc / make | cgo for GTK | |
| JDK + Android SDK/NDK | APK export only | Optional |
| Python 3 + Pillow | Regenerating template art only | Optional |

Windows builds need a C compiler for cgo (e.g. MinGW-w64 with `CC=gcc`) and
the GTK3 runtime if you run the produced binary interactively; headless CLI
commands do not open a window.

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
GOOS=windows GOARCH=amd64 CGO_ENABLED=1 go build -o loveforge.exe ./cmd/loveforge
GOOS=linux   GOARCH=amd64 CGO_ENABLED=1 go build -o loveforge ./cmd/loveforge
```

CGO must be enabled because MyGo binds GTK. If you only need the CLI
(`new`, `validate`, `compile`, `export`), it shares the same binary.

## Regenerating starter templates & art

```sh
make templates   # python3 assetsgen/generate.py
```

This rewrites `templates/topdown-rpg`, `templates/platformer`, and the shared
branding assets deterministically (seeded pixel art + WAV audio). The Lua
runtime is copied into each template so templates are self-contained.
