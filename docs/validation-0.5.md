# 0.5 验证记录

日期：2026-10-16。Windows x64 / Go 1.27.2 / CGO_ENABLED=0。Mayoi 固定基线 `119343b4458453c0a52f9bce8238fc5903cd9eff`，版权、源路径及适配见 [UPSTREAM.md](../UPSTREAM.md)。

- `go test ./...`、`go vet ./...` 通过；缓冲竞态修复后重新运行受影响的编辑、界面和 hunk 模块测试与全量 vet。
- 复用上游 `TestOverlappingAndInverted`；补充插入、删除、文件末尾、无末尾换行、多 hunk 精确选择及过期重叠拒绝。
- 真实 Git 回归验证：单个 hunk stage / unstage / revert；保留其他改动、已有暂存与源工作区/其他会话；完整检查点恢复文件与 index；LF/CRLF、Unicode；工作文件、HEAD、index、命名分支、伪造会话/文本和外部 index.lock 拒绝；不删除外部锁、不遗留备用 index。
- 真实应用 headless 测试点击 Stage / Unstage / Revert / Cancel / Confirm，覆盖两种布局、index-only 自动刷新、脏缓冲和运行中 agent 拒绝、执行时缓冲锁定、操作后干净缓冲重新读取。
- 专项回归验证：缓冲锁定期间的磁盘通知不能更新未展示内容的指纹，解锁后正常刷新。
- Windows 原生联合验收通过：双 Ghostty 终端、配置启动、真实 bell/OSC、运行中/后台自动 diff、整组回退与恢复、编辑保存/撤销、搜索、左右 diff，以及 hunk stage / unstage / revert / undo。CLI 探针只执行 `codex --version`，没有付费模型请求。报告保存在忽略的 `build/0.5/native-smoke.json`。
- 截图 `docs/images/prototype-0.5-hunks.png` 来自真实应用 headless 渲染，已检查行对齐、hunk 按钮与布局。

完整分发目录约 Windows 19.1 MB、macOS ARM64 17.6 MB、Linux x64 18.8 MB；包含 Ghostty 原生库与所有随包说明和许可。精确结果位于忽略的 `build/0.5/size-*.json`。

macOS/Linux 本地交叉构建通过，尚未完成交互实机验收。GitHub Actions 对当前提交在三平台 runner 运行测试、vet、原生构建与 20 MB 检查，以对应运行结果为准。

会话及 agent 配置格式保持兼容。部分 hunk 操作仅用于已有常规文本文件，新增/删除、二进制、混合换行、EOF 换行变化不支持；停止外部写入者及检查点限额等边界见 [验收说明](prototype-acceptance.md)。
