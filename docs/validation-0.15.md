# 0.15 分支与网络同步迁移记录

日期：2026-10-17。固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，MIT 来源见 UPSTREAM.md。完整迁移持续进行，不发起逐版本验收。

分支选择器复用原分支列表与交互：本地/远端去重、当前分支优先、模糊选择、输入名称创建、Enter 与 Escape。状态绑定打开它的工作区，显示整个仓库路径。工作区写入检查全仓库范围内的打开/保存/脏缓冲，受管会话保持 detached HEAD。Git 自己持有切换/合并所需锁；操作前记录 HEAD/index，不宣称该记录能撤销任意后续文件编辑。

网络动作继续使用原生 Git。Fetch --all --prune；Pull 沿配置 upstream fetch 后固定提交做 ff-only merge，并设置 no-overwrite-ignore；Push 使用当前分支明确 refspec，不受 push.default=matching 影响而顺带推送其他分支。没有强推、自动 stash 或绕过原生冲突保护。

新增测试在临时本地裸仓库上验证 push/upstream/fetch/pull、matching 配置边界、被忽略文件保留；另测过期 index、检查点写入失败、实际原生分支控件、工作区范围和 detached 保护。未使用线上远端或付费模型请求。外部 SSH 与 macOS/Linux GUI/IME 实机边界仍保留。

完整 `go test ./... -count=1 -timeout=10m` 与 `go vet ./...` 通过（build/0.15/full-tests.log）：cmd/mana 约 162 秒、sourcecontrol 约 157 秒、旧 workspace 回归约 326 秒。随后补充 fetch 期间的外部分支切换复核：自有 reference-transaction hook 在 fetch 更新 ref 时切换分支，Pull 拒绝合并；相关 Git/sourcecontrol/原生控件测试和最终 vet 再次通过。分支截图已检查，并修正名称与提交摘要间距。

Windows 原生 smoke 第一次与完整回归并行时失败于 stage 2：未能在 agent B 退出前观察到其 diff（build/0.15/native-smoke.json）。回归与构建结束后单独复测全项通过（native-smoke-idle.json），包括双 Ghostty PTY、bell/OSC、运行中前后台 diff、保存/撤销、hunk/组回退恢复、Markdown/Vim 和实时主题偏好；CLI 仅 `codex --version`。这说明仍有负载敏感性需要后续性能优化，不能据单次通过宣称完整性能对齐。

纳入最终 Pull 竞态与界面间距修复后的构建，原生 smoke 再次全项通过（native-smoke-final.json）。最终完整分发：Windows x64 20,799,817 字节（20.800 MB）、macOS arm64 19,203,723 字节（19.204 MB）、Linux x64 20,437,240 字节（20.437 MB），均含原生库和许可证且低于 21 MB；后两项为交叉构建。

提交 c40bca88868188e4af515776b9606629c5c9034b 的 GitHub Actions run 39019255061 三平台 job 已全部成功：macOS 117357584024、Linux 117357584107、Windows 117357584371。Windows job 于 2026-10-17 09:12:44 UTC 完成；CI 验证测试、vet、构建与体积，不替代 GUI/IME 实机。
