# 0.37 全局替换验证

固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff，源路径、函数、MIT 与修改见 UPSTREAM.md。单条/单文件/全部入口、快捷键、选择带入、确认/取消与行内预览已接入。打开文档沿用共享编辑历史与一次撤销，闭合文件逐个异步保存；保留 CRLF、权限、现有本地与 Remote SSH 的外部修改检查。没有跨文件事务或闭合文件编辑器撤销承诺。

定向搜索/应用回归通过：混合打开/闭合文件、Unicode 字节到 rune、字面量美元符号、正则捕获、单条匹配、一次撤销/分栏共享、确认取消、过期缓冲提前拒绝、闭合文件过期拒绝与失败计数、恢复编辑锁、Windows 本地大小写别名/远程大小写敏感、外来根和进程/重叠工作区保护。实际系统 OpenSSH 环回夹具中，未打开文件的替换保存 CRLF 成功；未使用外部主机或模型。

预览复用上游 matchPreview，但正则捕获偏移由完整文本生成；测试用 `\B` 与命名组验证裁剪后不重新匹配片段。捕获元数据仅在替换预览开启时采集，普通搜索保留原匹配路径，无捕获模式不分配捕获数组，预览最多缓存 32 组；大展开在分配前缩略、显示最多 240 字符。模板上限 4096 字节，搜索文件沿用 4 MiB、替换输出 16 MiB，打开缓冲计划预算 64 MiB，最坏正则捕获索引预算 64 MiB；超过时明确拒绝。本轮没有宣称完整 Mayoi 性能对齐。

960×800 原生 UI 截图已经生成并查看。最初确认框放在侧栏会压缩结果，已改为窗口上方的范围确认条；工作区短名显示、全路径 tooltip，窄窗口保留结果列表与两个确认按钮。截图为实际原生测试 UI，不是外部模型生成。

首个冻结完整应用测试二进制 SHA-256 dc2c3b2a907a3448bbe89b3b8406ab6fcf7ad99345c4af67e647d47ed6fa3f1f 完整回归 PASS，search/editor 测试与 tagged vet PASS。随后根据基准将捕获采集改为按需，并补真实结果行图标点击不会顺带打开闭合文件的回归；定向搜索/应用回归 PASS。最终冻结 45dc67b89565eecb9bbbacbc724ae4f2c01b286502df8a8a2c85acb17a8cb196 重新完整回归 PASS（build/0.37/app-tests-final.log），search/editor 测试及 tagged go vet ./... 再次 PASS。Mac/Linux 的交叉构建与物理 GUI/IME 验证继续分开记录。

搜索 worker 基准固定 Go 1.27.2、GOMAXPROCS=8、20,000 字节不可变内存文本（800 个字面量匹配/400 个捕获匹配），每项一秒，没有 Git/磁盘/SSH、原生 smoke 或并行重负载。0.36 来源提交为 9f5114d，用 Go overlay 编译旧 core.go/search.go，replacement.go、replacement_test.go 和当前专用 preview_mode_bench_test.go 映射至带 go:build ignore 的占位文件，公共 preview_bench_test.go 夹具保持相同。普通组为 BenchmarkSearchReplacementMetadata，预览组为仅新版的 BenchmarkSearchCapturePreviewEnabled。初始捕获始终开启方案有约 10% 的 worker 时间成本，现只在替换预览开启时采集。

最终平衡顺序 0.36 / 0.37 / 0.37 / 0.36：字面量 0.36 为 119754/115100 ns，0.37 为 120763/115060 ns；普通带捕获表达式搜索 0.36 为 774697/737206 ns，0.37 为 767601/711607 ns。普通搜索分配次数完全相同（825 / 1225），B/op 差距低于约 0.3%；时间样本重叠，不据此宣称加速。仅开启预览时为 808508/836769 ns、825 allocs、约 222.3 KB/op；成本集中在一次 worker 搜索，换取完整上下文的预览。不是 UI 帧或完整 Mayoi 性能比较。原始结果见 build/0.37/search-defaults-*.log，最初方案见 search-0.36/0.37-*.log。

最终完整分发（含原生库、资源、说明和许可）为 Windows x64 19,718,946 字节（19.719 MB），macOS arm64 18,177,700（18.178 MB），Linux x64 19,390,161（19.390 MB）。均低于 21,000,000 字节迁移检查上限；Mac/Linux 为本地交叉构建。上一提交 0.36 的三平台主机 CI 全部成功，0.37 随推送继续验证，不代替物理设备 GUI/IME 检查。

Windows 原生 smoke 首次即全项 PASS（build/0.37/native-smoke.json），新增 workspace_replace_auto_diff 为 true。在原终端/后台提醒/关闭项目场景完成后，同一受管理 worktree 中创建闭合 CRLF 文件，通过实际搜索、范围确认控制器和替换 worker 保存，等待会话 diff 出现新内容，再检查磁盘正文、CRLF 和成功数量。原全部终端、主题、提醒、自动 diff、hunk、回滚/undo、预览/Vim 闭环保留。仅探测 codex --version，无模型请求，无并行重负载。

提交 9c7919aaad46680ebe0ba0593093c7b1698a6f13 的 [CI run 39110827010](https://github.com/MANA-Learn/mana_code/actions/runs/39110827010) 三平台全部成功：Windows job 117626409730、Linux 117626409884、macOS 117626410016。包括各自主机构建/体积检查、Go 全包测试与 vet、MyGo 终端包验证；仍不代替物理 GUI/IME 验证。
