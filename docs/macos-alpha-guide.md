# MANA Code macOS Alpha

本轮提供 `0.43.0-alpha.1` 本地测试版。打开包内 `PACKAGE-INFO.json` 可核对目标：

- **Intel x64 / amd64**：用于 Intel Mac。本轮实际测试设备为 Intel i5-8259U、macOS 15.7.9。
- **Apple Silicon / arm64**：用于 M1/M2/M3/M4 等 M 系列。与 Intel 使用不同程序和 Ghostty 库；构建成功不等于 M 系列实机通过。本轮不提供其设备通过声明。

## 开始测试

1. 完整解压 ZIP，保留 `.app`、README、SHA256SUMS 和测试脚本。
2. 双击 **Start Alpha.command**，或直接双击 **MANA Code.app**。无需 Go、Python、PowerShell 或模型账号。
3. 首次使用选择 **Create demo**，再用 **Run demo agent** 检查自动 diff、会话提醒、文件编辑和回滚。演示不发送付费模型请求。
4. 要打开自己的仓库，先保存现有工作；新隔离会话从 HEAD 创建，不复制源目录未提交内容。先在演示仓库练习回退，不把恢复记录或 worktree 当缓存删除。
5. 双击 **Test Alpha.command** 可运行原生自动自检。它弹出测试窗口，在新的系统临时状态中验证终端、通知、自动 diff、hunk 和会话保护，结束后自动退出；结果和路径显示在终端中。它不会对你当前打开的项目执行回滚。

正常 alpha 默认数据独立保存在：

```text
~/Library/Application Support/MANA Code/macos-alpha/
```

会话、worktree、设置和布局在此目录；原生界面偏好/缓存/日志位于其下的 `native-ui`、`native-cache`、`native-logs`。不自动导入或修改旧 `prototype` 会话。显式 `--state` 会同时隔离 alpha 原生界面数据。**这个目录不是可清空的缓存**，换包前保存退出并备份它以及实际使用的源仓库。

## 建议本轮检查

- 创建演示、打开两个会话；确认自动 diff 和提醒归属正确。
- 打开文件、中文输入、保存、撤销；试用 ⌘P、⌘S 和菜单。
- 调整分栏/项目标签，保存并正常退出；重新打开后检查布局和文件。
- 在演示仓库检查 Stage/Unstage、hunk 回退和撤销；源目录与兄弟会话保持。
- 终端中运行本地 shell 命令，关闭和重开标签。可自行配置已安装的 agent CLI，本轮无需为测试安装 CLI、登录账号或发送模型请求。

发现问题时保留状态和恢复记录，记录 alpha 版本、Intel/M系列、macOS 版本、操作步骤、预期/实际结果，以及自检报告路径。不要反复点击回滚或强删 Git 锁。

## 已知范围

- 本地测试包没有 Apple Developer 发布者签名/公证，未启用生产自动更新。系统拦截时保留提示；可通过 Finder 的“打开”或系统提供的单个应用允许入口处理，不需要关闭系统整体安全保护。
- 自动 smoke 通过不代表所有物理菜单、中文 IME、拖放、附件粘贴或多日使用已经验收。
- SCM 仍有长尾；启动局部优化不代表所有启动/项目切换性能已达标。
- 并发回归曾有一次 CLI 后台启动夹具未在5秒内生成参数记录，随后独立30次未复现，根因尚未确认。本轮请从 `.app` 或 Start Alpha.command 测试，暂不把菜单安装的 mana 命令作为推荐入口；本机全量验收使用串行包队列，原断言和失败记录保留。
- 回滚支持普通文件，16 MiB/文件、64 MiB 合计；链接、子模块和冲突 index 不支持完整整组恢复。
- 异常退出不承诺恢复未落盘正文或原终端进程。正常退出保存布局，不自动重新启动 agent。
- Remote SSH 的外部网络/长期故障覆盖仍不足；远端为 POSIX。Apple Silicon/Linux 实机与本轮 Windows 回归分别安排。
- 完整包体积上限为30 MB，含原生库、资源和许可证；系统 Git/SSH 与自行安装的 agent CLI 另计。

Alpha 不安装系统服务，不修改系统 PATH，不上传源代码或诊断。File 菜单中的 CLI 安装是显式操作，本轮可不使用。

开源来源、版权及许可证位于 `.app/Contents/Resources/UPSTREAM.md`、`THIRD_PARTY_NOTICES.md` 和 `licenses/`。MANA 使用原生 MyGo UI 与 libghostty-vt，保留既有 Mayoi 等组件来源。
