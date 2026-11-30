# Menu catalog provenance

MANA's five-language catalogs use the existing `github.com/egoist/mygo/i18n`
catalog and CLDR matching APIs. No new upstream Go implementation is imported.
MyGo is pinned at `f58e5a0d8ba9`; its MIT license is retained in
`third_party/mygo/LICENSE` and the distribution's `licenses/mygo-LICENSE.txt`.

All 183 `mygo.*` control and native-menu translations are selected from these pinned files:

| Original file | SHA-256 |
| --- | --- |
| `internal/l10n/messages/en.json` | `831df0e44fd398a0b7742c356356b99cca8e2a86df8f0ffb38f3f7207154a446` |
| `locales/zh-Hans/zh-Hans.json` | `239d19059b403f8bc8f8d0266c96dc26f5b417ab01d0a1ec6dc375eada93e632` |
| `locales/zh-Hant/zh-Hant.json` | `8c813a92376681561079c3011e496ea8c09cc9189e626ec435aec3ecf67112d3` |

Copyright (c) 2026 MyGo contributors, MIT.
The complete SDK key set is retained, including editor/find/replace, terminal,
clipboard permissions and native menu roles. ICU placeholders, plural and select
expressions remain unchanged; metadata is excluded.
MANA adds Japanese/Spanish translations, command labels, language selectors, panel/context-menu labels,
fallbacks and tests. English command labels follow the already integrated Mayoi
command IDs at `119343b4458453c0a52f9bce8238fc5903cd9eff`.

Copyright (c) 2026 MANA-Learn contributors, MIT, for these additions.
Catalog metadata retains both notices. Tests check key coverage, rendering,
locale matching and English fallback. Native UI evidence is recorded separately
in `docs/localization.md`; catalog completeness does not prove device validation.

2026-10-26: MANA's immutable label/command tables now read literal translations
directly from the same JSON. ICU syntax still uses the pinned MyGo
`i18n.ParseMessage` / `Message.Format`, with Catalog fallback for missing or
invalid entries. All five tables are built before the first window; tests compare
every result against `Catalog.Format`. No new upstream source was imported.
