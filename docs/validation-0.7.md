# 0.7 验证记录

日期：2026-10-16 至 2026-10-17。Windows x64 / Go 1.27.2 / CGO_ENABLED=0。继续使用 Mayoi 固定基线 `119343b4458453c0a52f9bce8238fc5903cd9eff`；MIT 原始版权与修改路径见 [UPSTREAM.md](../UPSTREAM.md)。

本轮新增 Remote SSH 连接入口、配置别名、远程文件/终端/独立 worktree、断线提醒与手动重连。复用已有 Mayoi SSH/VFS，Windows 使用系统 OpenSSH，不依赖 POSIX ControlMaster。会话、配置和检查点格式兼容已有版本。

首次 macOS CI 的新增 SSH 工作流通过，但上游 fake SSH 保存测试仍要求删除后重新创建。现已将该断言适配为 ErrChanged 并确认文件保持删除；无 stamp 的显式创建仍受测试覆盖。

验证内容：

- Go 全量测试与 vet；上游路径/配置/fake SSH 测试继续保留。临时测试服务仅监听 127.0.0.1，使用一次性 Ed25519 密钥和严格 known_hosts，不修改用户 SSH 配置，不输出私钥。
- `TestSSHProjectFilesSearchSaveAndReconnect`：真实系统 OpenSSH 连接回环服务，点击连接 UI、文件树打开、快速索引、全局搜索、远程保存、Markdown 解析、脏缓冲冲突、删除后拒绝旧保存、Git 元数据拒绝、重连保留缓冲、终端工作目录与缺失目录拒绝、远程自动 diff、后台断线提醒。
- `TestSSHIsolatedHunksRollbackAndOffline`：远程真实 Git 仓库和两个独立 detached worktree；单个 hunk Stage/Unstage/Revert、恢复、整组回退/恢复；源仓库和另一会话保持不变。外部 index.lock 不可覆盖或删除，预览后文件变化拒绝操作，断线拒绝回退。
- Windows 测试主机由 Git Bash 模拟 POSIX 命令环境；Git 的 Windows 路径在夹具中转换，不改变产品路径规则。Windows 无符号链接权限时只跳过该断言，POSIX CI 保留该覆盖。测试服务不模拟真实交互 PTY，其终端断言验证的是 SSH 命令、工作目录、bell 字节与退出状态。
- Windows 原生 smoke 通过：双 Ghostty 终端、配置启动、bell/OSC 提醒、运行中和后台自动 diff、源工作区隔离、编辑保存/撤销、搜索、左右 diff、hunk 操作/撤销、整组回滚/恢复、Markdown 与 Vim。报告在忽略的 `build/0.7/native-smoke.json`。CLI 只执行 `codex --version`，没有模型请求。该项覆盖本地原生终端链路，未当作远程交互 PTY 实机测试。
- Windows、macOS ARM64、Linux x64 构建包含 Ghostty 原生库、说明、来源记录及许可证。Windows 约 20.0 MB、macOS 约 18.5 MB、Linux 约 19.6 MB；十进制 MB，精确值见忽略的 `build/0.7/size-*.json`。测试 SSH 的 x/crypto 不链接进应用。

按用户约定，此轮以本地自动测试验收。没有可用外部主机，尚未验证外网 SSH、ProxyJump、长时间网络波动、真实 Linux/macOS SSH 服务的交互终端，也未完成 macOS/Linux GUI 实机验收。GitHub Actions 在三个平台 runner 上执行测试、vet、原生构建及 20 MB 预算检查；以本次提交关联运行结果为准。

远程回退仍要求停止所有写入者；断线可能留下本次操作的 index 锁或部分整组写入。checkpoint 保存在本机，自动 Undo 拒绝覆盖不匹配状态，当前没有断线恢复向导。连接步骤与人工恢复边界见 [验收说明](prototype-acceptance.md)。
