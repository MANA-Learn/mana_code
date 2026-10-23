# MANA Code repository guidance

- Phase one targets Mayoi feature parity. Reuse upstream implementations and tests before writing equivalent editor, diff, search, Vim, preview or SSH code.
- Read UPSTREAM.md before importing upstream source. Record the exact commit, original paths, modifications and validation; retain copyright and license notices. Do not describe unimported code as already integrated.
- Keep current prototype behavior and session data compatibility while integrating upstream functionality. Protect the source worktree and other sessions during rollback.
- Use native MyGo UI and libghostty-vt. Aim for roughly 20 MB per-platform installed distribution, with a current upper limit of 30 MB per the user's revised priority. Complete functionality before further size tuning; include native libraries, resources and license texts in measurements.
- Windows and macOS require real-device validation. Keep Linux building. Clearly distinguish cross-compilation from runtime verification.
- Keep .tools, build outputs, .mana state, credentials and local logs out of version control.
- Run relevant Go tests and go vet for code changes. Use the native smoke test for terminal, notification, launch and automatic diff changes. Do not launch paid model requests as an automated test.
- Update README and acceptance documentation when user-visible behavior or the upstream integration status changes.
- Develop, test and record provenance locally between substantial milestones. Do not automatically commit or push each small feature/version. Consolidate and push at a meaningful stage or when the user explicitly requests it. Cloud Actions is intended for manually selected validation batches, not every push; avoid automatic retries while billing is blocked.
