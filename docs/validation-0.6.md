# 0.6 验证记录

日期：2026-10-16。Windows x64 / Go 1.27.2 / CGO_ENABLED=0。Mayoi 固定基线 `119343b4458453c0a52f9bce8238fc5903cd9eff`；MIT 版权、原始路径与适配见 [UPSTREAM.md](../UPSTREAM.md)。

- `go test ./...` 与 `go vet ./...` 通过，最终焦点调整后复验应用测试与全量 vet。
- 复用 Mayoi Vim 全部测试主体，覆盖 Normal 输入隔离、移动、操作符、插入分组撤销、点重复、文本对象、Visual、剪贴板、缩进、注释、滚动和关闭；仅替换测试 harness，去掉尚未导入的 Open Recent 状态断言。
- 新增 Vim Unicode/emoji、CRLF 保存、hunk 只读锁与外部重新加载清除未完成操作符的回归测试；Vim 开关默认关闭、持久化到 editor.json，测试不改动会话元数据。
- 复用 Markdown 原有 GFM 解析夹具与 TestMarkdownBlocks，保留标题、列表、任务、表格对齐、代码、内联样式、front matter、注释和 HTML 文字语义，补充原生控件渲染、本地 PNG/SVG、资源边界及大小限额验证。
- 真实 Git 会话 UI 测试：点击预览与 Vim 开关，执行 i → 输入 → Esc；未保存预览、保存与自动 diff、跨会话隔离、外部干净更新、脏缓冲冲突、回滚与 hunk 拒绝、偏好保存；另测旧解析和关闭后结果丢弃。
- 截图 docs/images/prototype-0.6-markdown-vim.png 来自真实应用 headless 渲染，已检查左右预览、表格、任务、样式与模式提示布局。
- Windows 原生联合验收通过：真实双 Ghostty 终端、配置启动、bell/OSC、运行中与后台自动 diff、编辑保存/撤销、搜索、左右 diff、hunk stage/unstage/revert/undo；新增 Markdown 解析/实时更新/保存/恢复和 Vim 模式/文档撤销。实际 Vim 按键序列与预览控件交互由上述 headless 测试覆盖，原生 smoke 不模拟用户按键。CLI 仅执行 codex --version，无付费模型请求。
- 原生报告：忽略的 build/0.6/native-smoke-final.json。首次隐藏窗口验收停在新预览步骤，原因是隐藏窗口未绘制，未执行视图的 follow hook；验收驱动改为显式调用相同 hook 后完整通过，与之前显式驱动搜索/diff 的方式一致。

完整分发目录约 Windows 19.9 MB、macOS ARM64 18.4 MB、Linux x64 19.5 MB，均低于 20 MB；包含程序、Ghostty、Goldmark 及其他随包依赖许可、说明与来源记录。精确测量位于忽略的 build/0.6/size-*.json。

macOS/Linux 本地交叉构建通过，尚未完成交互实机验收。GitHub Actions 会在三个平台 runner 上测试、vet、原生构建并检查 20 MB 预算，以对应提交运行结果为准。

会话、agent 配置和检查点格式不变。Markdown 预览与基础 Vim 的功能边界和快捷键见 [验收说明](prototype-acceptance.md)；不宣称完整 Vim/Neovim 兼容。
