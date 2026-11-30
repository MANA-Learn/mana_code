# Security reports

MANA Code is pre-release software. There is no separately maintained long-term security-support branch. Reports should identify the exact version/commit, target architecture and operating system.

Please send potentially sensitive vulnerability reports to the existing project contact: **info@mana.tokyo**. Avoid publishing exploit details in an issue before maintainers can assess them. Include a concise description, impact and minimal reproduction using a disposable project. Do not send private keys, passwords, model tokens, personal documents or private repository contents. There is no guaranteed response or remediation timeline.

For ordinary UI bugs and feature requests, use the repository's issue tracker once available and follow [CONTRIBUTING.md](CONTRIBUTING.md).

Session state can contain worktrees and recovery data. Preserve it when investigating a problem; deleting state, forcing Git operations or retrying rollback on a live project can destroy evidence or user work. Reproduce in a separate state directory and demo repository instead.

Source access, archive checksums and passing tests do not constitute publisher signing. Current local desktop candidates are unsigned, macOS notarization is not yet configured, and production auto-update is disabled. Use the exact platform/package instructions and report actual OS security prompts without disabling global protections.
