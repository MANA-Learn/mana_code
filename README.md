# MANA Code

**A lightweight native workspace for coding agents.**

Keep agent sessions, terminals, code and Git review together. MANA Code helps you see what changed, keep work separated and return to the sessions that need your attention.

[中文](README.zh-CN.md) · [Website](https://www.manatech.ai/manacode/) · [User guide](docs/user-manual.md) · [Project status](docs/project-status.md) · [Contributing](CONTRIBUTING.md)

## Why MANA Code?

- **Separate each task.** Managed sessions use independent Git worktrees, keeping agent changes away from the source checkout and sibling sessions.
- **Review while agents work.** Follow automatically refreshed diffs, switch between inline and side-by-side views, and stage or unstage individual hunks.
- **Keep attention attached to the task.** Terminal bells and notifications identify the owning session. Viewing a task preserves its reminder until you explicitly handle it.
- **Make recovery inspectable.** Supported rollback operations check buffers, file identity, HEAD and index before writing, with bounded undo and source/sibling protection.
- **Stay lightweight.** Built with Go, native MyGo UI and libghostty-vt. Current complete desktop candidates are approximately **23–26 MB**, including native libraries, resources and licenses.

MANA uses agent CLIs you install and authenticate yourself, including Claude Code and Codex. The built-in demo needs no model account and sends no paid model requests. Model access and charges belong to the CLI/provider you choose.

## Current status

**Early development; preparing the first unified Windows, macOS and Linux public beta.** The current local candidate is `0.43.0-beta.1`. Its four-target download release has not been published. The website still provides a historical Windows `0.42.0-beta.1` release; it is a different build.

| Target | Package | Current validation |
| --- | --- | --- |
| Windows x64 | Portable ZIP and EXE installer | Built; latest device and installer/uninstaller checks pending |
| macOS Intel x64 | ZIP containing a complete `.app` | Native launch, terminal, notifications, diff and restore checks passed |
| macOS Apple Silicon arm64 | Separate ZIP containing a complete `.app` | Built; native M-series device checks pending |
| Linux x64, glibc | Extract-and-run tar.gz | Tested on Ubuntu 24.04.5 / Xfce X11 in an Intel-hosted VM |

Current candidates are unsigned; macOS notarization and publisher identity are not yet configured. Linux VM results do not establish bare-metal, Wayland, hardware-GPU or physical-IME coverage. Cross-compilation is recorded separately from runtime verification.

See [release progress](docs/public-beta-progress-20261130.md), [device checks](docs/public-beta-device-checklist.md) and [candidate instructions](docs/public-beta-guide.md) for exact versions, evidence and limits. A source checkout is not a signed desktop release.

## Try the workflow

With a complete package for your system:

1. Launch `MANA.exe` on Windows, `MANA Code.app` on macOS, or `Start Beta.sh` from a Linux graphical desktop terminal. Keep the native libraries and license files with the application.
2. Choose **Create demo**, then **Run demo agent**. Explore isolated sessions, terminal output, automatic diffs and attention reminders without a model account.
3. Open a file, edit and save it, then try inline/side-by-side review and hunk staging in the demo repository.
4. Stop the writer and inspect the operation before trying rollback or undo in the demo.
5. Open your own Git repository, create a session and configure your installed agent CLI. Check its actual working directory before starting a task.

Managed sessions begin at **HEAD**; uncommitted changes in the source checkout are not automatically copied. A bell means “needs attention,” not necessarily “finished.” Restoring a window layout does not restart its old terminal or agent process.

[Quick device test](docs/public-beta-quick-test.md) · [Installation and state](docs/public-beta-guide.md) · [Detailed manual, Chinese](docs/user-manual.md)

## Features

| Area | Included |
| --- | --- |
| Sessions and projects | Independent worktrees, multiple projects/windows, project tabs, layout restoration and task reminders |
| Git and review | Automatic diffs, inline/side-by-side review, word highlights, hunk/file staging, commits, branches and blame |
| Editing | File tree, quick open, search/replace, untitled files, Save As, shared buffers, undo and basic Vim |
| Terminal | Ghostty VT, bottom-panel or editor tabs, independent shells, running-tab movement and CLI-dependent attachment workflows |
| Preview | Markdown, images and SVG |
| Remote work | System OpenSSH, POSIX remote files/terminals, sessions, diffs, forwarding and reconnection controls |
| Appearance | Light/dark/system themes and primary UI in English, Japanese, Simplified/Traditional Chinese and Spanish |

Full LSP integration, a debugger and a plugin marketplace are outside this phase. Basic Vim is not a full Vim plugin environment. Attachment handling depends on the target CLI.

## Build from source

Use **Go 1.27.2** for the validated baseline, Git, and a native graphical desktop. Release packaging also needs Python 3. Git/OpenSSH and agent CLIs are separate system tools; Linux needs GTK 3, GLib/GIO, GDK-Pixbuf, Pango/Cairo and EGL/OpenGL system libraries and fonts.

```sh
git clone https://github.com/MANA-Learn/mana_code.git
cd mana_code
go mod download
go run ./cmd/mana --state ./build/dev-state
```

First use may download Go dependencies and the pinned Ghostty native library. Do not replace the vendored MyGo or lexer modules with newer upstream versions: their local patches and provenance are part of this baseline.

For a complete local candidate, choose one target and a **new output directory**:

```sh
# Intel Mac example; this does not sign, install or publish the application.
python3 scripts/build-public-beta.py \
  --target darwin-amd64 \
  --output build/local-beta/intel
```

Targets: `windows-amd64`, `darwin-amd64`, `darwin-arm64`, `linux-amd64`. Use your Python 3 executable name on Windows. The packager checks native-library hashes, architecture, archive contents, complete licenses and the **30 MB installed-size limit**. About 20 MB remains an optimization goal. Building another target does not verify its runtime.

[Development guide](docs/development.md) · [Contribution and test workflow](CONTRIBUTING.md)

## Data and recovery boundaries

Versioned beta builds use a separate `MANA Code/public-beta` profile and do not automatically migrate `prototype` or `macos-alpha` data. Unversioned source development keeps the prototype default; use `--state` to isolate experiments. State includes session worktrees and recovery records, not just disposable cache.

Rollback covers supported ordinary files, bounded at **16 MiB per file / 64 MiB total**. Links, submodules and conflicted indexes do not have complete group-restore support. Stop writers, save work and back up repositories/state before upgrades or recovery. Crash recovery does not promise unsaved buffers or live terminal restoration. Production auto-update is not enabled.

## Contribute

Useful early contributions include reproducible cross-platform reports, tests for data protection and lifecycle bugs, documentation and focused fixes. Read [CONTRIBUTING.md](CONTRIBUTING.md) before changing shared runtime or upstream-derived code. Please discuss larger features first; no response-time or release-date guarantee is implied.

For security issues, follow [SECURITY.md](SECURITY.md). Do not post credentials or private project content in public reports.

## Credits and license

MANA Code is independently maintained. Its session isolation, attention workflow, automatic-diff integration and guarded recovery build on substantial open-source work:

- [Mayoi](https://github.com/sorrycc/Mayoi), by chencheng (sorrycc) and contributors: reused editor, search, diff/review, preview, Vim and other implementations and tests.
- [MyGo](https://github.com/egoist/mygo): native UI and platform infrastructure, vendored at a recorded revision with documented local patches.
- [Ghostty](https://github.com/ghostty-org/ghostty): terminal VT functionality through libghostty-vt.
- Chroma, Goldmark, Lucide/Feather and the other dependencies listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

MANA's original code is licensed under [MIT](LICENSE). Reused code and assets retain their own copyright and license notices. [UPSTREAM.md](UPSTREAM.md) records exact revisions, paths, modifications and validation. MANA Code is not an official distribution of these upstream projects.
