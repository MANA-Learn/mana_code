# MANA's pinned MyGo runtime

Source: https://github.com/sorrycc/mygo/tree/f58e5a0d8ba9

Module version: `v0.4.9-0.20261016072702-f58e5a0d8ba9`, originally used through the `github.com/egoist/mygo` module path. Original MIT license and copyright remain in `LICENSE`.

This directory contains the runtime Go sources, assembly, embedded resources, module metadata and license from that version. Upstream CLI, examples, documentation, test files and test fixtures are omitted; focused MANA patch regressions may be added. It is a local `replace` dependency so a clean development checkout builds the same fixes without editing the Go module cache. Official distributions explicitly use the optional `mana_bundled` build tag described below.

Local changes:

- `ui/handler.go` adds opt-in `HandleKeyFirst`, stored with the focused
  element and invoked only for key presses before shortcut routing. False
  preserves normal dispatch; disabled/inert elements are skipped, transition
  snapshots drop the callback, and text/IME
  and key releases still use `HandleInput`. MANA uses it for explicit
  user keymaps so native list arrows cannot preempt a configured binding.
  The app's document lock remains checked first. A regression first
  reproduced native Right preempting an Explorer binding; tests cover
  custom/native fallthrough, chord text suppression and locked buffers.

- `plugins/terminal/internal/library` extracts its original download helper into
  `download.go` (`!mana_bundled`). The opt-in `mana_bundled` distribution profile
  reports a missing bundled library instead of linking the development HTTP
  downloader. Explicit `MYGO_GHOSTTY_VT`, resources, adjacent library and cache
  lookup retain their order; untagged development behavior is unchanged. MANA's
  build script always bundles and checks the pinned native library. A tagged
  regression verifies that a missing library makes no network request and that
  the explicit override remains available. Native smoke verifies actual loading.

- `plugins/terminal/paste.go` adds `PasteDraft`, used only by MANA review feedback. It checks program completion and bracketed-paste mode and queues Ghostty's encoded block under the emulator lock, adds no Enter, and refuses raw multiline fallback. Ordinary clipboard paste is unchanged. MANA keeps/copies comments when the program cannot accept the draft; native VT/in-memory connection regressions check bytes, process completion and generation changes without starting a model.

- `internal/text/dwrite_windows.go`, in `dwrite.shape`, retains DirectWrite Tab hit-test width as a non-painted object cluster. DirectWrite does not draw a glyph for Tab; dropping that advance caused leading indentation to disappear and collapsed its caret and selection geometry.
- `internal/text/pango_linux.go`, in `pangoEngine.shape`, preserves the positive tab-stop advance of Pango's empty Tab glyph and represents it as a non-painted object cluster. The upstream wrapped-whitespace fallback incorrectly replaced it with a zero-width space glyph.
- `ui/editor_input.go` delivers native committed text and IME composition to the widget's `HandleInput` before editing. The pinned runtime previously bypassed this hook for native text clients, allowing typing after a MANA file/Git operation acquired its lock but before the next frame updated `ReadOnly`. The application guard can now consume those events; unhandled input retains the original path. `TestLockBetweenFramesBlocksQueuedTypingAndDelete` covers this race.

The buffer, rune offsets, clipboard and file bytes stay unchanged. Both patches reuse the platform's own positioning rather than replacing tabs in the document with spaces.

Validation: MANA editor tests assert that moving across Tab moves the visible caret and copying the selection still returns a literal Tab. The Windows native smoke verifies real layout width, terminal launch/notifications and editor save/undo driving live diff. macOS retains its original Core Text backend; Linux CI runs the regression against Pango.

Original sources are otherwise unchanged. Future upgrades should compare this patch against the original pinned file and rerun these checks.

- plugins/terminal/terminal.go: if Close races with deferred PTY startup before the process is published, drain and close the unpublished PTY, keep the existing two-second hangup/kill policy, wait for actual process exit, then publish Done and exit code. Previously Done could precede exit and a Windows child could still hold its cwd. Private startPTY injection lets the native self-helper regression deterministically pause between spawn and publication; no model or Ghostty library is needed for that backend test. CI runs this package and vet on all three hosts.
