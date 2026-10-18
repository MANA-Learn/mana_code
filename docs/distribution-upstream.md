# MANA Code — upstream sources

MANA Code is independently maintained. It is not an official Mayoi release.

Mayoi is the phase-one feature and implementation baseline:

- Repository: https://github.com/sorrycc/Mayoi
- Fixed source commit: `119343b4458453c0a52f9bce8238fc5903cd9eff`
- Copyright (c) 2026 chencheng <sorrycc@gmail.com>
- License: MIT; complete text in `licenses/Mayoi-LICENSE.txt`.

Imported components include editor/Vim/highlighting, workspace tree/index/search,
diff alignment/navigation, editor Git marks and hunks, Markdown, image viewing, settings/themes, SSH/VFS, Git helpers,
keymap parsing and review-note formatting/relocation. Application adapters preserve
MANA's isolated agent sessions, automatic diff and guarded recovery transactions.
Mayoi branding and application illustrations are not imported.
Seven small functional UI icons follow pinned Mayoi icons.go; their Lucide ISC /
Feather MIT notices are included in licenses/Lucide-Feather-LICENSE.txt.

MyGo provides native UI and terminal integration:

- Repository: https://github.com/sorrycc/mygo
- Fixed source revision: `f58e5a0d8ba9`
- License: MIT; complete text in `licenses/mygo-LICENSE.txt`.
- Local patches cover editor/IME state locks, optional explicit-keymap priority,
  guarded terminal draft paste and
  the `mana_bundled` profile, which uses the included native library and reports
  missing files instead of linking the development downloader.
  Patch details: https://github.com/MANA-Learn/mana_code/blob/main/third_party/mygo/MANA_PATCHES.md

Ghostty's terminal library is included as a platform-specific native dependency.
Its complete MIT license is in `licenses/ghostty-LICENSE.txt`; its download revision
and SHA-256 are fixed in MyGo's `plugins/terminal/mygo-plugin.json`.

All linked module licenses and additional notices are included in `licenses/`
and `THIRD_PARTY_NOTICES.md`. The file-by-file import history, adaptations and
validation records are maintained with the source:

- https://github.com/MANA-Learn/mana_code/blob/main/UPSTREAM.md
- https://github.com/MANA-Learn/mana_code/tree/main/docs

This compact distribution notice replaces the growing migration changelog in
the installed package. The full history remains in the repository; copyright and
license texts remain included with the distribution.
