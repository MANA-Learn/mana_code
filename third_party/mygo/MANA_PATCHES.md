# MANA's pinned MyGo runtime

Source: https://github.com/sorrycc/mygo/tree/f58e5a0d8ba9

Module version: `v0.4.9-0.20261016072702-f58e5a0d8ba9`, originally used through the `github.com/egoist/mygo` module path. Original MIT license and copyright remain in `LICENSE`.

This directory contains the runtime Go sources, assembly, embedded resources, module metadata and license from that version. Upstream CLI, examples, documentation, test files and test fixtures are omitted; focused MANA patch regressions may be added. It is a local `replace` dependency so a clean development checkout builds the same fixes without editing the Go module cache. Official distributions explicitly use the optional `mana_bundled` build tag described below.

Local changes:

- `plugins/updater/mana_smoke.go` is enabled only by `mana_update_smoke`.
  It observes the actual updater session and invokes the existing prompt-checked
  Respond handler to drive native Install/Relaunch in an isolated real-process
  test. It does not replace checking, downloading, signing, installation or
  relaunch implementations and is absent from ordinary distributions. MANA's
  own main now releases its separate state-owner lock from OnQuit after state
  persistence, before MyGo's existing relaunchNow runs; the runtime's relaunch
  algorithm is unchanged. See internal/updatetest for the opt-in Windows test.

- `cmd/mana-update-release` is a MANA MIT packaging adapter of pinned
  `cmd/mygo/updates.go` writeArchive/writeSigned. It reuses internal/update's
  archive, manifest and Ed25519/SHA-256 format; no uploads or production key
  generation. `internal/update/update.go` adds WriteArchiveWithExecutables around
  the original writer, only overriding execute bits for named regular entry
  points when packaging cross-built apps on Windows; WriteArchive is unchanged
  for original callers. Exact upstream updater_test.go and
  internal/update/update_test.go have been restored from the same f58e5a0d8ba9
  source, retaining the directory MIT license. MANA packaging tests cover all
  four targets, native libraries/licenses, metadata/key mismatch and executable
  archive modes. This does not establish actual installed MANA relaunch or Mac
  app signing/notarization.

- `nativetest/window_probe_windows.go` is a narrow MANA MIT bridge to the
  existing Windows native e2e caption/popup hooks, used only by isolated smoke.
  Its SC_KEYMENU message targets a window checked by the owned-backend caption
  hook; it sends no global keys and makes no physical-keyboard-input claim.
  `internal/windows/testhooks.go` popupLabels now checks GetSubMenu before
  treating GetMenuState's bits as MF_SEPARATOR: submenu item counts overlap
  that bit. Native menu construction/routing is unchanged. Real popup and
  caption action evidence and source attribution are recorded in UPSTREAM.md.

- `ui/textbuffer.go` memoizes indexed paragraph start rune/byte coordinates in
  64 lazy entries, reusing the existing rope.LineStart/Prefix queries. The
  immutable root key belongs to the shared memo, so buffer value copies cannot
  reuse another snapshot's offsets. Snapshot/edit changes clear entries and
  old-root references; plain strings release the memo. No full-document index
  or text/UTF-16/IME semantics change. `textbuffer_line_memo_test.go` adds MANA
  Unicode, collision, copy and snapshot regressions. Validation and measurement
  scope are recorded in UPSTREAM.md and local-stage performance notes.

- `ui/headless.go` adds opt-in Tester.DragFiles / DropFiles helpers. They
  clone file paths and dispatch the existing platform FileDragOver / FileDrop
  events through the normal engine; production input and drop routing are
  unchanged. MANA filedrop_test.go exercises tab insertion, dynamic edge
  zones, failed loads, terminal path paste and delayed-process protection.

- `ui/list.go` adds opt-in `ViewPosition` / `RestorePosition` for an anchor
  row and fractional pixel inset. A separate request flag leaves existing
  scroll requests unchanged; restoration clamps to measured current content
  and ignores non-finite offsets. MANA maps saved diff file/line metadata
  back to a row after lazy loading, without copying internal UI handles or
  storing source text. `TestNativeListRestoresFractionalAnchorAndClamps`
  exercises the actual UI layout; diff reopen/split/restart tests cover the
  adapter and explicit navigation taking precedence over restored position.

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

- `ui/textarea.go`, `area.sync`: changing only the width of an unwrapped
  paragraph keeps its existing layout when horizontal positions are independent
  of that width. Physical Left alignment is independent; Start is independent
  for LTR paragraphs. RTL Start paragraphs are invalidated to recompute the right
  edge; other alignments, wrapping, font/style or other parameter changes retain
  the original invalidation path. This preserves Tab/CJK/emoji shaping and
  paragraph heights while avoiding reshaping every visible line on each input.
  `ui/textarea_width_test.go` extends the original textarea alignment fixtures
  with real interior-caret widening/narrowing checks for LTR, RTL, centered and
  mixed text. The original UI/text suite was run from an isolated complete copy
  of this pinned version with overlays; those 92 UI test files are not claimed
  to be imported here. MANA's full editor and relevant application tests also
  pass with the exact candidate. Full provenance and scoped before/after
  measurements are in the repository `UPSTREAM.md` and local validation records.

- plugins/terminal/terminal.go: if Close races with deferred PTY startup before the process is published, drain and close the unpublished PTY, keep the existing two-second hangup/kill policy, wait for actual process exit, then publish Done and exit code. Previously Done could precede exit and a Windows child could still hold its cwd. Private startPTY injection lets the native self-helper regression deterministically pause between spawn and publication; no model or Ghostty library is needed for that backend test. CI runs this package and vet on all three hosts.

- ui/textarea.go area.paraLayout: MANA MIT patch reuses the existing text.System.Layout cache for committed indexed paragraphs up to 4096 bytes, excluding passwords and IME preedit. Other paragraphs retain caller-owned Shape. The existing cache clones text/span strings, limits bytes and entries and expires unused entries; its budgets are unchanged. This avoids reshaping identical paragraphs after an indexed widget is pruned and recreated, while not retaining a document snapshot or widget/terminal state. textarea_recreated_test.go extends the pinned textarea/textbuffer fixtures with private buffers, remount caret geometry, Tab/CJK/emoji/bidi, IME and external changes. Candidate full UI/text, editor/application regressions, vet and scoped before/after measurements are recorded in repository UPSTREAM.md and local validation records; this is not a claim of complete Mayoi/platform performance parity.

- `plugins/terminal/terminal.go` and `view.go`: MANA MIT patch calls the existing
  native-input `view.release` while `Terminal.Close` holds its mutex. A tab removed
  immediately after close may never build the extra frame that previously freed
  its key/mouse encoders and selection gesture. `viewOf` publishes its view under
  the same mutex; existing input access also holds it. The original release
  function, two-second PTY cancellation policy and actual-exit `Done` semantics
  remain. `terminal_release_test.go` reproduces retention with real native input
  objects and no further UI frame, checks concurrent late input and repeat close.
  Before-patch failure, ten overlay repetitions, five full terminal-package runs,
  the 434-test application cohort and Windows native smoke are recorded in the
  repository validation notes. Mac/Linux builds are not runtime verification.

- `internal/windows/mana_recovery_probe.go` and
  `nativetest/recovery_probe_windows.go`: MANA MIT diagnostic-only adapters,
  gated by `mana_resource_profile && windows && (amd64 || arm64)`. Reuse the
  pinned `internal/e2e/e2e_test.go` `TestVibrancyWindowControls` sequence and
  existing `TestLoseComposition` / `TestComposed` hooks. They queue native power
  messages only to this process's hidden application window, wait for the
  asynchronous power subscription, and require a different composition object
  before accepting recovery. No global broadcast, physical GPU reset, OS sleep
  or power-policy change. No upstream source file was newly imported. Ordinary
  production inputs and binary hash remain unchanged; scoped native results and
  real-sleep limitations are recorded in `docs/windows-gpu-resume.md`.


## 2026-11-30 Linux GTK menu lifecycle correction

Pinned MyGo remains `f58e5a0d8ba9` (`v0.4.9-0.20261016072702-f58e5a0d8ba9`); no new upstream import or native-library update. MANA modifies the already vendored `internal/linux/menu.go` and `internal/linux/window.go`; original MIT/copyright notices remain. Before this patch, menu.go SHA-256 was `15c9e65c97aeb35c7ad0e8f80582c80cd22143bf74ac847174867562e7e4d081`.

On Ubuntu 24.04.5 x64 / Xfce X11 in an Intel Mac Lima VZ VM, the first actual beta tar passed terminal/notification/diff/default-profile smoke but crashed on its second two-window restore. GDB located the crash in gtk_container_propagate_draw; temporary instrumentation observed old menu destruction while the Cairo draw context was active. MANA now defers menu replacement beyond surface drawing using the existing GLib idle/timer and pending-callback registry, coalesces the latest request (including removal), retains intervening item-state changes and cancels window references at cleanup. No renderer switch, skipped restore assertion or session-format change.

Prespecified interleaved original/fix comparison: original 5 passes / 5 SIGSEGV failures; isolated candidate 10 passes / 0 failures. Two added MANA regressions cover queued item changes across windows/submenus and cleanup cancelling retained callbacks; both and Linux SDK vet passed before landing. These diagnostics are not formal acceptance of the rebuilt distribution. Fresh four-target packages and native validation must bind to their own source fingerprint. This is Linux VM/X11 evidence, not Linux bare metal, Wayland, physical IME or GPU validation. Original failed package and logs are retained locally.


## 2026-11-30 Linux default text foreground correction

Pinned MyGo commit is `f58e5a0d8ba901996a2a7fc7a0172de3483e9fde`. Original `internal/text/pango_linux.go` SHA-256: `57c2e6384fdfbd2621b77b74a67b814fdc589fe537758d791afeb2e40e8222d0`. MANA changes only the glyph-discovery pass to use grayscale unless antialiasing is explicitly disabled. Desktop defaults can inherit LCD from fontconfig: treating unequal coverage channels as a color font made ordinary text bypass its foreground color. Explicit LCD rendering and true color emoji remain available. Font shaping/layout/session data are unchanged.

Reused exact upstream `internal/text/pango_linux_test.go` from that commit, SHA-256 `2d407a69e1723afa27aa61f1fcba2c35bf4b45de43a1529268448a1c37ae5837`, with no modifications. The vendored directory MIT/copyright license remains. New MANA `mana_pango_mask_test.go` covers desktop defaults, none/gray/LCD mask discovery, explicit LCD output and installed Noto Color Emoji. Original fails the default-mask regression; isolated fix passes all three new tests and both upstream wrapping tests. Actual XGetImage X11 desktop comparison confirms readable Latin/CJK and preserved emoji. The pre-fix candidate 02 root regression had 763 PASS / 16 SKIP / 0 FAIL plus vet/terminal/race, yet visual review correctly rejected its Linux text display. Fresh candidate 03 is validated separately; this is Ubuntu 24.04.5 x64 / Xfce / Lima VZ VM evidence, not bare metal or Wayland.
