# 固定 Mayoi 性能基线覆盖

更新：2026-10-23。基线119343b4458453c0a52f9bce8238fc5903cd9eff的16顶层入口/21场景，在Windows和用户Intel Mac均完成252样本覆盖。覆盖完成不等于全部性能达标。

| 原始组 | 对应入口 | 当前范围 |
| --- | --- | --- |
| editor_bench_test.go | IdleFrame、IdleFrameTabs、ScrollFrame、TypeFrame、WrapScrollFrame、WrapTypeFrame | 固定输入和计时体，含1/10/30标签，两平台独立记录 |
| projects_test.go | RailFrame、ProjectSwitch | 原生框架适配及固定12项目夹具；Mac切换有差距 |
| scm_bench_test.go | ScmIdleFrame、ScmScrollFrame、ScmStatusFrame、ReviewScrollFrame、ReviewLayout | 2000文件/1999差异/200评论保持；Mac状态帧2.416对0.868ms |
| internal/highlight | RelexTyping | 固定原Go文件字节与十次重复，保留非推进保护及语言集合 |
| internal/linediff | LinesLargeFewEdits | 100k行原算法/夹具，预分配优化已接入 |
| internal/workspace | Fuzzy100k | 100k路径及四查询，Mac差距另记 |

Windows源冻结完整记录见本地parity-full-20261022与[当前对照](performance-current-cohort.md)。Mac用户最终汇总见[实测结果](macos-performance-results.md)，未取得252个原始样本，不补造数据。[单场景调用栈](macos-scm-profile.md)专项计时、四个CPU表及最终诊断PASS已返回，其他本地任务继续。

仍需原生启动到文档可读/可编辑、GPU/物理输入、整体资源、外部远程及长期负载证据。UIA观察器失败与普通窗口响应各保留范围，不拼接不同平台/预算/快照为总性能结论。

旧252样本、ReviewLayout高值、原生失败与专项范围完整保留于[历史快照](history/before-current-audit-20261023/docs__performance-baseline-coverage.md)及验证记录。此页不再将已完成的全入口采样列为待重跑。
