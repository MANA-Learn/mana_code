# Contributing to MANA Code

Thank you for helping improve a small native workspace for coding agents. The project is early in development; the current focus is reliable sessions, review and cross-platform desktop delivery. See [project status](docs/project-status.md) and [remaining work](docs/remaining-work.md).

## Reports and proposals

For a bug, include the application version or commit, package architecture, OS/desktop, reproduction steps in a disposable demo repository, expected/actual behavior and relevant test-report fields. Distinguish native hardware from a VM, emulation and cross-compilation. Remove tokens, private source and personal paths before sharing logs. Send security-sensitive reports through [SECURITY.md](SECURITY.md).

Discuss substantial features, dependency upgrades or architecture changes before implementing them. Focused fixes, platform reports, documentation and meaningful protection/lifecycle regressions are especially useful. Do not assume a proposal has been accepted or a release date promised.

## Development

Read [AGENTS.md](AGENTS.md), [development instructions](docs/development.md) and the relevant acceptance documents. Use Go 1.27.2 for the validated baseline. Keep the pinned local `replace` modules and preserve existing behavior and session compatibility.

Use a dedicated `--state` directory and disposable repositories. Never test rollback against a daily project or remove another session's Git locks/worktrees. `.tools/`, `build/`, `.mana/`, credentials, runtime logs and local application state stay out of Git.

For Go changes, run the relevant tests and vet. A full baseline uses:

```sh
# Set MANA_TEST_GHOSTTY to the matching verified library in a complete package.
go test -mod=readonly -p 1 -count=1 -timeout 40m -tags mana_bundled ./...
go vet -mod=readonly -tags mana_bundled ./...
```

Root `./...` does not recurse into the independent vendored modules. Explicitly test and vet modified SDK packages, for example `github.com/egoist/mygo/internal/linux` or `github.com/egoist/mygo/internal/text` on Linux. Keep platform skips and their reasons visible; missing prerequisites are not passes.

Terminal, notification, launch and automatic-diff changes also require native smoke from the complete target package. Use the platform instructions in [device acceptance](docs/public-beta-device-checklist.md). Physical input, sleep/wake, other desktops and other architectures need their own evidence. Automated tests must not issue paid model requests.

Packaging and website changes have additional local checks:

```sh
python3 -m unittest discover -s scripts -p 'test_*distribution.py'
node website/manacode/preview.cjs website/manacode
```

The preview prints its loopback URL. Check Chinese/Japanese/English copy, mobile layouts, download readiness and existing guides when editing the site. Previewing does not deploy it.

## Upstream-derived code

Phase one builds on Mayoi parity. Reuse pinned upstream implementations and tests before writing equivalents. Read [UPSTREAM.md](UPSTREAM.md) before importing code, record the exact commit and original paths, preserve copyright/license notices, and document modifications and actual validation. Describe MANA-specific adaptations accurately; do not imply upstream code was authored here.

## Pull requests

Keep a change focused. Explain the concrete problem, resulting behavior, validation and remaining platform limits. Update user documentation when behavior changes. Include tests that exercise the defect or a protection boundary, rather than merely restating the implementation.

Do not include generated distributions, toolchains, caches, credentials or private reports. Do not rewrite unrelated history. GitHub Actions is manually dispatched for selected validation batches; do not add automatic cloud builds or retries without discussing their cost and scope.

Contributions must be yours to submit and compatible with the applicable project or upstream license. MANA's original code uses MIT; third-party notices remain applicable to their respective files. See [LICENSE](LICENSE) and [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
