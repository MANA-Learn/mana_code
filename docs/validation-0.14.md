# 0.14 提交、amend 与撤销提交迁移记录

日期：2026-10-17。固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，MIT 来源见 UPSTREAM.md。完整基线迁移仍在继续，不发起逐版本验收。

SCM 增加多行提交草稿、Commit、Amend、Undo last commit，支持 Ctrl/⌘ Enter。草稿和控件状态按工作区隔离。没有暂存内容时提供明确的 Stage all & commit 选择，仅暂存当前打开目录；提交本身遵循 Git 整个 index 的语义。若 index 含打开目录之外的路径，先显示数量、文件名和仓库范围，并提供 Review repository / 确认 / 取消。

继续调用 Mayoi 原生 Git Commit，保留 Git hooks 与签名配置。MANA 在持有真实 index 锁时用替代 index 执行提交，提交前保存 index/HEAD/分支恢复草稿，完成后发布准备的 index 并记录结果。失败或断线后的部分完成状态会提示检查 HEAD 和本地恢复记录；这不是跨 Git refs/index/网络的原子事务。

Undo last commit 以最新提交的首个父提交为目标，保留 index 与工作文件；首次提交可恢复为原命名的 unborn 分支，浅克隆缺少父提交则拒绝。使用 Git expected-old-value 更新 ref，复核 HEAD、分支和 index；外部锁与过期预览拒绝。取消确认和编辑新草稿不移动 HEAD，已有草稿不被撤销操作抹掉。更多历史操作和 push/fetch/pull、分支、完整冲突操作继续迁移。

受管会话提交后继续保持 detached HEAD，原组回退/恢复可用，源分支和其他会话不变。打开运行中 agent 工作区的子目录同样不能绕过操作保护。SCM 整体控件使用工作区 key，避免跨项目复用输入/动作状态。

本批还修正远端路径范围比较：Windows 客户端不再把 POSIX 的 Foo/foo 当成同一目录，Git Contains、VFS 远程保护及提交范围共用严格主机和大小写边界。实际系统 OpenSSH 回环测试继续覆盖暂存、提交、撤销与另一会话不变。

自动测试仅使用临时仓库和自有测试 hook，隔离全局 hooks/签名；没有模型请求。完整回归、截图、原生 smoke、三平台构建和体积结果如下。平台 CI/交叉编译不替代 macOS/Linux GUI、原生 IME 或外部 SSH 实机验证。

完整 `go test ./... -timeout=10m` 和 `go vet ./...` 通过：cmd/mana 约 144 秒、sourcecontrol 约 128 秒、旧 workspace 回归约 281 秒，日志在忽略的 build/0.14/full-tests.log。960×800 的提交控件回归也通过。实际界面截图 docs/images/prototype-0.14-commit.png 已检查范围文字、文件名、仓库审阅、确认/取消与 diff 的可见性。

Windows 原生联合 smoke 全项通过（build/0.14/native-smoke.json）：双 Ghostty 终端、bell/OSC、前台/后台自动 diff、保存/撤销、hunk、整组回退/恢复、Markdown/Vim、运行中的主题/偏好切换；CLI 仅运行 `codex --version`。

三平台构建通过，完整分发为 Windows x64 20,735,604 字节（20.736 MB）、macOS arm64 19,150,662 字节（19.151 MB）、Linux x64 20,373,539 字节（20.374 MB），包含原生库、说明和许可，均低于 21 MB 迁移上限。后两者是交叉构建；CI 结果在推送后另记。

提交 52c05ce7f9098f6ba134d93aeb53de84e735f13e 的 GitHub Actions run 39017808504 三个平台 job 均已成功：Windows 117353391886、Linux 117353391962、macOS 117353391983。它们验证各平台测试、vet、构建与体积门槛，不代表 GUI/IME 实机验收。
