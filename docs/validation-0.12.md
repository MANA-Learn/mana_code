# 0.12 会话整文件与批量暂存迁移记录

日期：2026-10-17。延续固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，MIT 来源见 UPSTREAM.md。连续迁移仍在进行，尚未达到全部基线，不发起逐版本验收。

本批接入隔离会话的 Stage file、Unstage file、Revert file、Stage all、Unstage all；命令面板连接 Stage File、Unstage File、Stage All Changes。整文件支持新增、删除、二进制和 EOF 换行差异；回退使用 index 的 checkout 属性（包括 eol），保留已暂存版本。删除父目录后可重新创建受保护的文件路径。

沿用原 hunk 事务：仅管理的 detached worktree 可写；停止 agent、保存缓冲、索引独占锁、预览/发布两次校验、变更前恢复点；批量操作准备同一个替代 index 后一次发布。Windows 本地锁增加文件身份校验，避免清理或发布已被替换的外部锁。SSH 延续 token 所有权检查。源目录 SCM 浏览仍只读，其写入、提交/分支与冲突交互继续迁移。

保留原有检查点限制：16 MiB/文件、64 MiB 工作区，拒绝 symlink/submodule 与未合并 index；超出限制时拒绝变更。这些限制仍需在完整基线阶段解决，不能据此声称 SCM 已全部对齐。

新增测试覆盖二进制原字节、同文件 staged/unstaged、字面通配字符文件名、新增/删除/撤销、批量 index 恢复、忽略文件、过期预览、目录和路径逃逸拒绝、checkout CRLF 属性、缺失父目录、源仓库/另一会话不变，以及实际 UI 控件的 hunk/整文件/批量路径。系统 OpenSSH 回环测试加入远程二进制暂存、取消暂存、回退与恢复。

完整 `go test ./... -timeout=10m` 和 `go vet ./...` 通过；cmd/mana 控件测试约 110 秒、workspace 本地/SSH 事务回归约 271 秒，日志位于忽略的 build/0.12/full-tests.log。真实 headless 控件截图见 images/prototype-0.12-file-actions.png，已检查文件/批量/hunk 控件布局。

Windows 原生联合 smoke 全项通过，覆盖双 Ghostty 终端、bell/OSC、运行中与后台自动 diff、编辑保存/撤销、hunk、整组回退/恢复、Markdown/Vim、运行中主题偏好切换；报告位于 build/0.12/native-smoke.json。CLI 仅运行 `codex --version`，没有模型请求。

Windows x64 构建与原生运行通过，macOS arm64、Linux x64 交叉构建通过。分发大小分别为 20,586,806 / 19,028,648 / 20,226,277 字节（20.587 / 19.029 / 20.226 MB），包括原生库、文档和许可，均低于 21 MB 迁移上限。三平台 CI 在推送后另记；交叉编译与 headless 测试不替代 macOS/Linux GUI 或外部 SSH 实机验证。

提交 `de7b24da0fe2870f0df59f4fcdac7508e785ae39` 的 [三平台 CI](https://github.com/MANA-Learn/mana_code/actions/runs/38995790623) 已全部通过测试、vet、构建与体积检查。

Ryzen 7 5800H / Windows 上，全部构建与回归结束后顺序复测相同基线文档（editor.go × 60）、1200×760 窗口、1s × 3：MANA IdleFrame 0.559–0.608 ms、ScrollFrame 2.408–2.486 ms；固定 Mayoi 分别为 0.751–1.185 ms、4.630–5.214 ms。原始输出在 build/0.12/mana-frames.log 与 mayoi-frames.log。Mayoi 本次空闲帧波动较大，且两者布局、可见行数和功能覆盖不同；这些数据仅作大文件帧构建诊断，不能证明全部功能、启动、CPU/内存、终端或 SSH 性能对齐。
