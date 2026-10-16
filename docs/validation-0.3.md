# 0.3 验证记录

日期：2026-10-16。环境：Windows x64，Go 1.27.2，CGO_ENABLED=0。源码来源见 [UPSTREAM.md](../UPSTREAM.md)。

- `go test ./...` 与 `go vet ./...` 通过。
- Mayoi 原有文件树监听、索引、fuzzy 排序、glob、高亮和可在 Windows 运行的 VFS/remote 测试通过。依赖 POSIX fake SSH 的测试在 Windows 明确跳过，未据此宣称 SSH 可用。
- 移植的编辑输入测试通过：Tab/Shift Tab、自动缩进换行、智能 Home、补括号、连续输入撤销与短文档滚动。
- MANA 适配测试通过：文件树点击、快速打开、行列跳转、工作区缓冲隔离、保存快捷键、CRLF、保存中继续输入、脏缓冲冲突、过期保存拒绝、关闭与回滚保护。
- Windows Tab 回归通过：可见光标跨过 Tab，剪贴板保留原始 Tab，文件内容不变。
- Windows 原生自动验收通过：两个真实 Ghostty 终端，经保存的 agent 配置启动，进程工作目录正确；bell/OSC 提醒、运行中和后台自动 diff、整组回退、撤销回退、源仓库隔离均通过；编辑保存及撤销再保存会更新自动 diff；真实 DirectWrite Tab 布局有宽度。
- 本机已安装 CLI 只执行 `codex --version`，未发送模型请求。
- README 截图来自真实应用 headless 渲染，已检查文件树、行号、语法高亮和 Tab 缩进。

完整分发目录大小包含可执行文件、Ghostty、说明、来源记录与全部随包许可证，使用十进制 MB：

| 目标 | 字节 | MB | 验证范围 |
| --- | ---: | ---: | --- |
| Windows x64 | 18,860,373 | 18.860 | 本机运行及自动验收 |
| macOS ARM64 | 17,409,703 | 17.410 | 交叉编译，未实机运行 |
| Linux x64 | 18,530,564 | 18.531 | 交叉编译，未实机运行 |

本地构建产物和验收状态保存在被 Git 忽略的目录，不提交缓存和用户会话。CI 会在三平台 runner 运行测试和构建；CI 结果应以对应提交的 GitHub Actions 状态为准。

本轮不包含查找替换、全局搜索、左右 diff/hunk 操作、Markdown、Vim、Remote SSH 和主题迁移。新增/重命名文件与 Save As 暂未开放；未保存缓冲尚无异常退出恢复。持续外部写入时需先停止写入者再解决冲突。
