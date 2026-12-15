# Exporting

From the editor (**Export** button) or CLI:

```sh
loveforge export <dir> -target love,windows,linux,android -out dist \
  -love-zip path/to/love-11.5-win64.zip \
  -love-binary path/to/love \
  -libs path/to/libs -appimagetool path/to/appimagetool -icon icon.png \
  -android-dir path/to/love-android -android-sdk $ANDROID_HOME \
  -android-ndk $ANDROID_NDK_HOME -keystore release.jks -alias mykey
```

Flags may come before or after `<dir>`. Defaults can be stored per-project
under `export.{windows,linux,android}` in `project.json`.

## Targets

- **love** — deterministic `.love` (timestamped zip with fixed order):
  `<slug>-<version>.love`. Verified to boot under LÖVE 11.5.
- **windows** — fused `.exe`: appends the `.love` to `love.exe` from the
  official LÖVE 11.5 Windows package (`-love-zip`). Optional `-rcedit`
  embeds an `.ico` and metadata.
- **linux** — fused ELF executable plus a `.tar.gz` bundle (extra shared
  libraries from `-libs` included); with `-appimagetool`, also an AppImage
  using `-icon` (PNG, falling back to `resources/icon.png`).
- **android** — embeds the game into a `love-android` checkout and runs
  Gradle task `assembleEmbedNoRecordRelease`. Requires `-android-dir`,
  `-android-sdk`, and either a keystore (`-keystore`, `-alias`) or
  `-allow-unsigned` for a debug APK. The exporter validates the SDK/NDK/
  keystore paths before invoking Gradle.

## Android signing

Passwords are **never** written to `project.json` or the export dialog
state on disk. Provide them via environment variables:

```sh
export LOVEFORGE_ANDROID_STORE_PASSWORD=…
export LOVEFORGE_ANDROID_KEY_PASSWORD=…
```

Missing passwords fail the export with a clear error rather than producing
an unsigned artifact unexpectedly.

## Notes

- Exports always compile event sheets first, so generated Lua is current.
- `.love` zips exclude editor state (`.loveforge/`, `loveforge-state/`,
  `dist/`) — see each template's `.gitignore`/export rules.
- Refresh a project's engine any time with `loveforge update-runtime <dir>`.
