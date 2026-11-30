# Roadmap / 开发路线图

Current public source milestone: **1.0.0 Alpha 1**, tag `v1.0.0-alpha.1` (Pre-release). New desktop packages follow their own acceptance; historical internal 0.43 candidates are not Alpha 1 binaries. Scope may change with reproducible user feedback; dates are not promised.

| Priority | Outcome | Acceptance |
| --- | --- | --- |
| 1 · Reliable first use | A new developer can build, create a demo, review changes and complete a real task | Fresh checkout instructions work; reproducible blockers have fixes or explicit limits; save, rollback, source/sibling protection and process cleanup remain intact |
| 2 · Desktop delivery | Windows x64, macOS Intel/arm64 and Linux x64 packages with accurate support statements | Each final package has its own checksum, native acceptance, complete licenses and installation instructions; Mac distribution identity/signing/notarization resolved; Linux desktop scope explicit |
| 3 · Measured responsiveness | Faster startup, SCM and large-file workflows with bounded long-running resource use | Comparable device/workload measurements, regression evidence and unchanged recovery protections; complete distribution ≤30 MB, approximately 20 MB remains a goal |
| 4 · Contributor experience | Focused external fixes are easy to reproduce and review | Issue templates, documented pinned dependencies/upstream provenance, local checks and small reviewable changes |

## 当前取舍

先修复真实使用中的可靠性与首次启动问题，再补齐四平台交付。收集少量目标用户的完整任务反馈；不以 star 数、一次跑分或短时循环代替日常可用性。

优先接受平台兼容报告、文档修正、最小复现、数据保护/生命周期回归与聚焦修复。大型功能先讨论；不把未定位的问题标为 good first issue。

完整 LSP、调试器、插件市场、更多模型集成和生产自动更新不属于 Alpha 1 的必交范围。保留既有会话格式、独立状态与回滚边界；不为体积或性能数字删除保护。云 Actions 仍只按需手动运行，自动化不发送付费模型请求。

[Current status / 项目进展](docs/project-status.md) · [Detailed work / 当前待办](docs/remaining-work.md) · [Contributing](CONTRIBUTING.md)
