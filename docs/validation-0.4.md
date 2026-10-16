# 0.4 验证记录

日期：2026-10-16。本地环境：Windows x64，Go 1.27.2，CGO_ENABLED=0。基线为 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，路径与改动见 [UPSTREAM.md](../UPSTREAM.md)。

- `go test ./...`、`go vet ./...` 通过。
- 复用上游 linediff 全部测试及搜索大小写折叠与正则一致性测试。
- 搜索回归：大小写、整词、正则错误、include/exclude、Unicode 行列、CRLF、脏缓冲、二进制/大文件跳过、20,000 匹配限额、取消、越界符号链接保护。
- diff 回归：新增/删除/不等长修改对齐、未改动区域折叠与展开、完整上下文、末尾换行提示，以及会话基线在提交、暂存、未暂存和未跟踪文件变化后仍保持一致。
- 应用界面回归使用真实 Git worktree：搜索快捷键、跳转与选中、未保存内容搜索、过期结果全文指纹、跨会话隔离、左右视图、保存后自动刷新、回滚后清空、源工作区保留。
- 异步回归：旧搜索结果丢弃；切换布局期间旧 diff 比较取消；原始 diff 文本相同/截断时，结构化预览变化仍能触发新版本通知。
- Windows 原生联合验收通过：保留双 Ghostty 终端、配置启动、bell/OSC 提醒、后台自动 diff、回滚恢复、编辑保存/撤销；新增当前 worktree 全局搜索及左右 diff 会话基线检查。安装的 CLI 仅执行 `codex --version`，没有付费模型请求。
- 两张 0.4 截图来自真实应用 headless 渲染，已检查左右行对齐、颜色、行号、搜索面板与编辑区布局。

完整分发目录约 Windows 19.0 MB、macOS ARM64 17.5 MB、Linux x64 18.7 MB。包含程序、Ghostty、说明、来源与所有随包许可证；精确测量写在被忽略的 `build/0.4/size-*.json`，工具链、缓存及用户数据不计入应用目录。

macOS/Linux 本地完成交叉编译，尚未进行交互实机验收。GitHub Actions 会在三平台 runner 上运行测试、静态检查、原生构建和 20 MB 体积检查；以对应提交的实际运行结果为准。

本轮不包含搜索替换、hunk stage/revert、Markdown、Vim、Remote SSH 或新主题。大小/数量限额，以及搜索未监听目录中新文件的手动刷新入口，见 [验收说明](prototype-acceptance.md)。会话及 agent 配置的数据格式保持兼容 0.3。
