# 0.17 源文件撤销与 Git 操作状态保护

日期：2026-10-17。固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，来源和 MIT 见 UPSTREAM.md。完整基线迁移继续，不发起逐版本验收。

源目录 SCM 单文件撤销先预览再确认，恢复 index 的版本，保留暂存区。沿 native Git mode/checkout filters 准备内容，在真实 index 锁和替代 index 下复核已保存文件、HEAD、分支与原始 index，先保存原始/目标准备和校验和，再发布工作文件。Undo 只在实际文件仍等于准备的结果且仓库元数据未变时恢复，支持撤销删除、二进制、CRLF 与权限；反向记录可再次恢复。恢复记录损坏或不完整会拒绝，部分失败提示检查本地唯一恢复记录。

单文件原始/目标各有 16 MiB 限制，恢复记录有读取上限。仅支持 index 中普通文件；未跟踪删除、批量 discard 与 symlink/submodule 尚待迁移。源目录不取得旧 Store 会话权限。跨打开目录的同一路径缓冲、agent 与文件 IO 沿用现有保护，恢复还受当前打开目录范围约束。

已先用失败测试复现：真实 merge 冲突解决并 git add 后，Capture/write-tree 成功，旧组预览和 hunk 仍接受活动 MERGE_HEAD；预览后新增标记时 Apply 会写回原文件。修复后 merge/rebase/cherry-pick/revert/sequencer/bisect 元数据阻止不保存这些状态的回退/hunk/source 恢复/分支操作，读取目录失败与取消不被当成空闲。只读 ReadLayers 仍可审阅。SSH 路径使用同样检查，并复测预览后新增状态。

针对性测试已通过：文件/暂存边界、二进制、CRLF filters、删除/Undo/redo、字面路径、外部锁保留、过期文件与 index、检查点失败、损坏恢复校验和、操作状态，以及实际原生确认/取消/Undo 和后续编辑保护。960×800 控件回归通过。实际系统 OpenSSH 的源文件恢复与另一会话不变测试通过；最终完整回归将包含新增校验和与远端会话状态案例。

完整 `go test ./... -count=1 -timeout=10m` 和 `go vet ./...` 通过（build/0.17/full-tests.log）：cmd/mana 约 181 秒、sourcecontrol 约 206 秒、旧 workspace 回归约 378 秒。新增远端标记、校验和和源文件操作与原有 SSH/hunk/回退全部纳入。

完整回归负载期间 Windows 原生 smoke 全项通过（build/0.17/native-smoke.json）：双 Ghostty 终端、bell/OSC、运行中前后台自动 diff、编辑保存/撤销、hunk 与组回退/恢复、Markdown/Vim、主题/偏好；CLI 仅 `codex --version`。没有付费模型请求。

三平台完整分发构建通过：Windows x64 20,850,405 字节（20.850 MB）、macOS arm64 19,240,983 字节（19.241 MB）、Linux x64 20,485,780 字节（20.486 MB），含原生库、说明和许可证，均低于 21 MB。后两项为交叉构建。外部 SSH 主机及 macOS/Linux GUI/IME 实机边界保持明确。

提交 4fb388e3d910043b9bdf15bb04f43b521cfb36c0 的 GitHub Actions run 39021581871 已成功，三平台测试、vet、构建与体积门槛通过；不替代 GUI/IME 实机验收。
