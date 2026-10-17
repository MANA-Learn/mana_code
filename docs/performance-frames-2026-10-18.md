# 单文件帧开销：固定 Mayoi 与 MANA

2026-10-18，Windows x64 / Ryzen 7 5800H / Go 1.27.2。先运行 Mayoi，再运行 MANA；没有同时执行构建或回归测试。每项 `-benchtime=1s -count=3`，1200×760 headless UI、16 ms 测试时钟、固定 Mayoi editor.go 重复 60 次（约 25,000 行）。它测量测试渲染帧，不是原生按键到屏幕的延迟。

Mayoi 应用源码保持 `119343b4458453c0a52f9bce8238fc5903cd9eff` 不变，使用其 editor_bench_test.go；临时 modfile 仅把 MyGo 指向本仓库的相同 f58e5a0d8ba9 fork（包括 MANA 的 UI 兼容补丁）。MANA 使用 b39f72d 的冻结 0.29 测试和已有同夹具 performance_test.go。两者窗口相同，界面布局/可用编辑宽度及功能接入程度不同，因此仍不是严格的等功能性能证明。

| 项目 | 固定 Mayoi（三次，ms/帧） | MANA 0.29（三次，ms/帧） |
| --- | --- | --- |
| IdleFrame | 1.001 / 1.267 / 1.315 | 0.831 / 1.046 / 1.088 |
| ScrollFrame | 5.268 / 6.724 / 5.429 | 3.879 / 3.877 / 4.192 |
| IdleFrame 分配数 | 1,188 / 1,187 / 1,187 | 232 / 256 / 250 |
| ScrollFrame 分配数 | 7,225 / 7,983 / 6,907 | 3,203 / 2,875 / 3,536 |

当前单文件场景没有发现 MANA 帧成本高于基线。不能由此推断完整功能/性能已达到 Mayoi，也不能推断启动、RSS、多个终端、SSH、IME、diff、Markdown、搜索或原生 GUI 表现。后续迁移会继续使用相同输入与工具链，并复核界面布局差异。

本地证据在忽略的 build/performance-baseline：mayoi-sequential.log、mana-0.29-sequential.log、临时 go.mod 与 mayoi-tests.exe。测试命令分别在各自 cmd/mayoi、cmd/mana 包目录运行冻结二进制：`-test.run=^$ -test.bench=Benchmark(Idle|Scroll)Frame$ -test.benchtime=1s -test.count=3`。初次与回归并行的探索样本没有作为此表结果使用。
