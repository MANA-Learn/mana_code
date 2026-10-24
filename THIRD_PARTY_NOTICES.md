# Third party notices

MANA Code prototype uses MyGo and its terminal plugin (MIT), including the pinned sorrycc/mygo fork. The bundled Ghostty virtual terminal library is built from commit befcdfd2c3a1cb24d9ec886e93c95b2b5daa7028 (MIT). Their license texts are included in the licenses directory of each distribution.

MyGo's runtime source subset is retained in third_party/mygo at f58e5a0d8ba9 with Windows and Linux Tab layout patches. Copyright (c) 2026 MyGo contributors. Its original MIT LICENSE remains in that directory and is copied into the distribution. See third_party/mygo/MANA_PATCHES.md in the source repository for the exact change and scope.

MyGo also includes a shader compiler derived from Ebiten: Copyright 2020 The Ebiten Authors, licensed under Apache License 2.0, modified by MyGo contributors for uint/uvecN and dynamic loops. Original file headers and internal/shader/LICENSE are retained; the Apache license is included as licenses/mygo-Ebiten-shader-Apache-2.0.txt in each distribution. MANA has not changed those shader compiler sources.

The Go runtime and linked Go dependencies are governed by their respective license files in that directory. The exact dependency versions are recorded in go.mod and go.sum in the source distribution. Windows, macOS and Linux system libraries and system fonts are provided by the operating system.

MANA Code's original source is distributed under the MIT license in LICENSE. Existing third-party copyright and license notices remain applicable to their respective code and assets.

Source-only benchmark data in `testdata/mayoi/editor.go.txt` reproduces Mayoi's
`cmd/mayoi/editor.go` at `119343b4458453c0a52f9bce8238fc5903cd9eff` verbatim.
Copyright (c) 2026 chencheng <sorrycc@gmail.com>; its original MIT license is
retained beside the fixture. This data is not compiled into the application.

Prototype 0.6 incorporates Mayoi's workspace tree, file index, fuzzy matcher, highlighting, VFS/remote dependencies and extracted document/editing algorithms under internal/mayoi, plus its gotoLine parser, local workspace search matching/previews, line/word diff algorithms, paired-line alignment and unchanged-context folding, hunk overlap/inversion helpers and StageText (adapted to a guarded alternate index). Copyright (c) 2026 chencheng <sorrycc@gmail.com>. Mayoi is licensed under MIT; the complete original notice is included in licenses/Mayoi-LICENSE.txt. Derived source files retain their notices and provenance. Exact paths, revision and adaptations are recorded in UPSTREAM.md, included with the distribution. Prototype 0.6 also reuses Mayoi Markdown parsing/native rendering, image reading helpers, Vim engine, bracket matching and corresponding tests. Goldmark v1.7.13 is MIT licensed; its original license is included in the distribution. No Mayoi artwork or branding was imported. MANA Code is independently maintained and is not an official Mayoi release.

Syntax highlighting uses Chroma v2 (MIT) and regexp2 (MIT); their original licenses are bundled alongside other linked Go dependencies.

MANA includes the Chroma v2.27.0 lexer subpackage at commit
`a6d00fe2cdfc88da0b91396e577da16c75c9c7fb` in `third_party/chroma-lexers`.
Its 279 XML resources are stored with lossless gzip compression; language rules
and handwritten lexers are retained. The original copyright and full license are
in that directory's `COPYING` and in the distribution's dependency license files.
Original paths/checksums and the small registry/filesystem changes are documented
in `UPSTREAM.md` and `third_party/chroma-lexers/UPSTREAM-FILES.json`.

Prototype 0.7 exposes the imported Mayoi SSH/VFS with Windows transport, guarded remote editing and MANA session integration. Test-only loopback SSH uses golang.org/x/crypto (BSD-3-Clause); it is not linked into the application. Original notices remain intact; see UPSTREAM.md.

- MyGo: https://github.com/egoist/mygo
- Mayoi: https://github.com/sorrycc/Mayoi/tree/119343b4458453c0a52f9bce8238fc5903cd9eff
- Pinned MyGo fork: https://github.com/sorrycc/mygo/tree/f58e5a0d8ba9
- Ghostty: https://github.com/ghostty-org/ghostty/tree/befcdfd2c3a1cb24d9ec886e93c95b2b5daa7028

Prototype 0.8 additionally reuses Mayoi's palettes, settings storage/watching, font and wrap geometry, Matrix rain, autosave lifecycle and contrast tests. Original MIT notices and the exact pinned sources remain in UPSTREAM.md. No branding artwork was imported.

Prototype 0.35 additionally imports seven functional UI icon paths from pinned Mayoi icons.go. These paths originate in Lucide (ISC), with Feather-derived icons under MIT. Copyright (c) 2026 Lucide Icons and Contributors; Copyright (c) 2013-present Cole Bemis. The complete official combined notice, including the Feather icon list, is retained in licenses/Lucide-Feather-LICENSE.txt and copied into every distribution. License source: lucide-icons/lucide e715245d62667c800e7f54c94b1b023692e900a3, LICENSE. Mayoi branding and application illustrations remain unimported.

菜单语言目录 internal/localization/catalogs 使用固定 MyGo f58e5a0d8ba9 的英文/简中/繁中完整183项控件/原生菜单翻译，Copyright (c) 2026 MyGo contributors，MIT；MANA 添加日语、西语、命令及面板/右键菜单文案。精确原始路径、散列和修改见 internal/localization/README.md 及 UPSTREAM.md，完整 MyGo MIT 文本随分发保留。
