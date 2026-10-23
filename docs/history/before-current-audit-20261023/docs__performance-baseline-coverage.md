# 固定 Mayoi 性能基线覆盖核对

2026-10-22 当前源码完整性能队列完成：固定Mayoi16入口/21场景/252有效样本，精确计数、零失败/跳过/清理错误且源码保持。九编辑场景本批中位均较低；SCM状态帧+0.22%（范围重叠），高亮+11.34%、一个模糊查询+4.82%和SCM空闲+0.56%仍保留，不宣称全面等价或把不同批次拼成累计提速。无产品源码更改，无新上游导入，原MIT保持。新Mac脚本复用原基准的预编译程序，实际Mac性能待独立运行；详见docs/performance-current-cohort.md。

基线为 `119343b4458453c0a52f9bce8238fc5903cd9eff`。从该快照的 `cmd/mayoi` 与 `internal` 原测试文件逐项枚举，发现 **16 个顶层 Benchmark 入口**。当前仓库均有对应入口；这只证明测量入口存在，不证明最新源码的速度或内存已经达到基线。

最新行diff专项仅重测原`LinesLargeFewEdits`和三个忽略目录中的补充诊断，三方共72样本（原场景18、诊断54）。原10万行MANA中位0.557417→0.437249ms、分配458440→246736B/op，Myers决策与原夹具/计时保持。详情见[行diff专项](linediff-performance-stage.md)；这不是新源码全部16入口重跑，下方“当前源码/全入口”及SCM历史表仍属于各自冻结快照。SCM只读结果专项另见scm-performance-stage.md，两个专项不混成全性能通过证据。

当前源码（review_follow.go 8E37095D…）已另完成一次全部入口重测：16入口/21场景/252有效样本，全部精确计数、exit0、无失败/跳过/清理错误，双边源码及425项应用已测完整清单前后保持；本地final-performance-20261021保存原始证据。编辑器九场景耗时中位数均未高于本次参考；行diff+1.55%、一个模糊查询+3.88%、SCM状态帧+11.22%仍分别保留，ReviewLayout约-10.88%。完整性能门槛及Mac实机仍未完成。下方252样本和+287.38%表格保留较早快照范围，不作为当前源码结果；当前完整表见[性能记录](performance-local-stage.md)。

后续完整入口采样已完成：16个顶层入口展开为21个场景，三组共252有效样本，各产品每场景六个。当前编辑/SCM冻结源码一致，共享核心源码指纹匹配；核心夹具的LICENSE/README/gitattributes不在UI队列的扩展名清单中，另核对当前SHA，未把缺失清单项当作源码不同。合并证据在本地performance-coverage-current/summary.json。这批只完成其冻结源码的基准入口测量覆盖；当时ReviewLayout中位数+287.38%，完整性能门槛未通过。随后该入口的等待修正与优化另测，不改写历史值。

随后 ReviewLayout 单独重测：旧/新 MANA 共用修正后的等待条件，避免已完成布局仍由测试补绘一帧；Mayoi 计时体不改。三产品各六个、合计18个有效样本，耗时中位数 Mayoi / 旧 MANA / 新 MANA 为0.891 / 3.617 / 0.837 ms，分配117,179.5 / 277,791 / 196,043.5 B/op。生产优化为预算内同布局定位，脏缓冲及大输入保留后台和过期保护；测试帧修正不算产品提速。其余入口尚未在这次新源码重测，下面表格保留252样本范围；详细证据见[性能记录](performance-local-stage.md)，完整门槛仍未通过。

| 原始测试组 | 入口 | 当前对应位置 | 当前证据边界 |
| --- | --- | --- | --- |
| `editor_bench_test.go` | IdleFrame、IdleFrameTabs、ScrollFrame、TypeFrame、WrapScrollFrame、WrapTypeFrame | `cmd/mana/performance_test.go` | 当前底栏/窗口源码九场景108样本已重测；包含1/10/30标签，30标签中位数+0.62%，未做等价检验，范围/分配见新队列 |
| `projects_test.go` | RailFrame、ProjectSwitch | `cmd/mana/native_project_rail_test.go` 的 NativeRailFrame12、`performance_test.go` 的 ProjectSwitch | 当前各六样本/产品：固定12项目/8文件夹具RailFrame中位数-58.85%，ProjectSwitch-13.09%；尺寸/预热/清理及headless边界见性能文档 |
| `scm_bench_test.go` | ScmIdleFrame、ScmScrollFrame、ScmStatusFrame、ReviewScrollFrame、ReviewLayout | `cmd/mana/scm_performance_test.go` | 当前各六样本/产品，保留2000文件、1999差异、200评论及完成断言；中位数分别-13.27%/-43.73%/+1.50%/-52.28%/+287.38%，不能以较快行抵消较慢行 |
| `internal/highlight` | RelexTyping | `internal/mayoi/highlight/highlight_test.go` | 已修正迁移后失效的输入路径，固定原文件十次重复、7481 split行；当前核心四批中每产品六样本，中位数+0.14%，不代表完整UI性能 |
| `internal/linediff` | LinesLargeFewEdits | `internal/mayoi/linediff/linediff_test.go` | 当前核心四批中每产品六样本，100k输入保留，中位数+2.52%；与GUI测量分开 |
| `internal/workspace` | Fuzzy100k | `internal/mayoi/workspace/fuzzy_bench_test.go` | 当前核心四批中四个查询各六样本/产品，100k输入保留，中位数变化-9.74%/-6.18%/-6.43%/-1.38% |

原始函数名、原件路径/整文件SHA及当前对应路径/文件SHA保留于本地 `performance-coverage/pinned-benchmark-entrypoints.json`。本核对没有导入新的上游代码或删改基准，也没有运行新的性能样本。

后续输入修正与核心采样单独记录：`testdata/mayoi/editor.go.txt` 为固定上游原件的逐字节副本，SHA检查失败即终止，不再依赖忽略目录。72个样本来自 `current-core-performance`，200ms/count3的四批顺序为Mayoi/MANA/MANA/Mayoi，所有批次精确枚举、exit0、无FAIL/SKIP且源码/输入指纹一致。没有统计等价检验；基准抖动不能解释为已证明相等。上面的入口清点文件为修正前历史指纹，当前实测源码以新队列source.json为准。

上述入口之外仍需实际产品证据：完整分发包含原生库/资源/许可的体积；原生启动、相同文档可读时间、GUI进程内存与后台Job CPU；终端和输入交互，以及Windows/macOS实机。交叉构建不能代替实机，headless绘制不能代替GPU/OS输入，功能smoke的观察时间不能替代延迟基准。

窗口尺寸后续按原基线接入后，新的原生协议会在启动观察阶段记录真实1280×820外框与DPI，再在文档确认后统一客户区采资源；旧不等初始几何数据继续保留。只在没有其他Go/原生测试进程时运行，保持夹具、索引/HEAD、程序、探针和源码指纹，单独记录未通过/未知项。完整性能门槛仍未完成。
