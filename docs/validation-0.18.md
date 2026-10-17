# 0.18 审阅评论基础

日期：2026-10-17。Mayoi 固定 `119343b4458453c0a52f9bce8238fc5903cd9eff`，MyGo 固定 f58e5a0d8ba9；MIT 来源与补丁见 UPSTREAM.md / third_party/mygo/MANA_PATCHES.md。完整迁移继续，不发起逐版本验收。

复用上游评论定位、引用/围栏/消息格式、编辑器摘录、草稿与保存、复制/终端反馈和清空恢复流程。基础面板接入编辑器选区与 diff 单行菜单，保留原生文本的编辑菜单；按工作区持久化 settings.Session.Review，可选 ID/Layer 扩展不删除旧字段。清空最近项目保留未发送评论。编辑器摘录 20,000 行/1 MiB，单条评论 1 MiB；行内卡片、完整 diff 范围选取和评论导航仍待继续迁移。

磁盘/SSH 读取在后台，未保存文档使用 UI 线程捕获的不可变快照；找到原文时移动行号，否则保留片段并标记 outdated。上游格式/定位测试通过，新增极端持久化行号的有界处理。坏 state.json 不覆盖，保存失败保留原评论和草稿；工作区切换不串评论。原生 UI 回归覆盖菜单添加、中文文本、持久化、复制、无终端回退、清空/删除恢复、未保存文档重新定位和最近历史清理。

终端反馈只绑定原会话的 terminal 指针与 generation；目标变化则复制并保留。MyGo PasteDraft 仅在 bracketed paste 模式排队编码，不追加 Enter，不将多行消息裸发给未启用该模式的程序。实际 Ghostty DLL + 内存连接测试通过：拒绝裸发送、头尾 framing、无尾随 Enter、嵌入终止序列过滤、已发送持久化清除、generation 变化/不支持模式保留。测试未启动 shell 或模型。

完整 `go test ./... -count=1 -timeout=10m` 和 `go vet ./...` 通过（build/0.18/full-tests.log）：cmd/mana 约 184 秒、sourcecontrol 约 199 秒、旧 workspace 回归约 355 秒，包含 opt-in 的真实 Ghostty 内存连接测试。之后新增测试复现已退出程序仍接受草稿的问题，PasteDraft 改为检查 Done；对应 VT/应用路由测试再次通过，最终根模块 vet 和 MyGo terminal 包 vet 通过。

最终 Windows 原生 smoke 全项通过（build/0.18/native-smoke.json），覆盖双终端、通知、前后台自动 diff、编辑保存/撤销、hunk、组回退恢复、Markdown/Vim 与运行中设置；CLI 仅 `codex --version`。评论原生 VT 测试没有 shell/模型请求。

完整分发构建通过：Windows x64 20,919,808 字节（20.920 MB）、macOS arm64 19,326,914 字节（19.327 MB）、Linux x64 20,553,647 字节（20.554 MB），含原生库、说明和许可证，低于 21 MB。后两项为交叉构建。外部 SSH 主机与 macOS/Linux GUI/IME 实机边界仍保留。
