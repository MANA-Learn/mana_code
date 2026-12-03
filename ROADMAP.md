# Roadmap / 开发路线图

**[1.0.0 Beta 1](docs/releases/1.0.0-beta.1.md)** is the public desktop preview for Windows x64, Intel Mac and Apple Silicon. Linux x64 has [source build instructions](https://code.manatech.ai/?lang=en#linux-build). **[Alpha 1](docs/releases/1.0.0-alpha.1.md)** remains the first fixed source preview.

**Beta 2 goal:** complete an agent task in a real Git repository, from an isolated session through diff review and staging or guarded recovery, then reopen the workspace. Dates depend on validation and reproducible feedback.

| Priority | Outcome | Acceptance |
| --- | --- | --- |
| 1 · Reliable agent workflow | Run a demo and then a real task with an installed CLI. Review edits, stage or roll back a hunk, and reopen the workspace. | Triage reports from early users. Verify save, rollback, source/sibling protection, process cleanup and state restoration. |
| 2 · Measured responsiveness | Establish Intel Mac baselines for startup, first diff, SCM refresh and large-file open. Select the slow paths users actually hit. | Record the build, workload, median and tail before and after changes. Run native regressions on Windows, Intel Mac and Apple Silicon. Complete distributions stay at or below 30 MB. |
| 3 · Contributor experience | Focus early contributions on a minimal reproduction, installation/build docs, platform reports and focused fixes. | Reproduce each issue with the demo or a small fixture. Record Linux desktop, display backend and device or VM. Use that evidence to scope later Linux packages. |

## 当前取舍

先补齐发布入口与反馈表单，再邀请首批开发者提交真实任务反馈。隔离与恢复问题、首次使用阻断优先；性能改动使用固定场景对照。

优先接受平台兼容报告、文档修正、最小复现、数据保护/生命周期回归与聚焦修复。大型功能先讨论；不把未定位的问题标为 good first issue。

完整 LSP、调试器、插件市场、更多模型集成和生产自动更新不属于 Alpha 1 的必交范围。保留既有会话格式、独立状态与回滚边界；不为体积或性能数字删除保护。云 Actions 仍只按需手动运行，自动化不发送付费模型请求。

[Current status / 项目进展](docs/project-status.md) · [Detailed work / 当前待办](docs/remaining-work.md) · [Contributing](CONTRIBUTING.md)
