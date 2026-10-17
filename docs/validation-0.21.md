# 0.21 终端粘贴与 SSH 截图上传

日期：2026-10-17，固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，MIT 来源见 UPSTREAM.md。继续完整迁移，不发起逐版本验收。

本地图片保留已有 Ghostty 粘贴协议，SSH 终端则用 OnPaste 的快照上传本机文件/文件夹或纯 PNG，纯文本留给原路径。上传使用上游 Conn.Upload 的私有临时目录、tar 流、进度与取消。PNG 校验/临时文件写入在 worker，32 MiB 上限，本地 CreateTemp 文件在结束后删除；远端临时文件留给程序及系统清理，不写项目文件。

新增完成前的 session membership、terminal pointer、generation、running、Done/bracketed-paste 校验；不追加 Enter、不回退成裸输入。退出/重启/SSH 断线取消传输，其他会话不受影响。进度显示在状态栏，可取消。未接入跨主机剪贴板、完整传输管理与任意上传/下载界面。

实际 Ghostty DLL、内存连接和系统 OpenSSH 临时主机的针对性测试通过：本地截图发出空 bracketed paste，无 Enter；普通远程文本不被截获；PNG 字节一致；含空格、单引号与美元符号的文件名正确引用且原件不变；旧 generation 和取消都不粘贴。失效进程的状态回调不能覆盖新状态。坏 PNG 与已取消请求在上传前拒绝。

原生 ClipboardAsk 通过实际 OSC 52 测试：选择前连接不收到回复，Deny 不含剪贴板内容，Allow 返回对应 base64 数据。使用测试剪贴板文本，不读取用户剪贴板，不启动 shell 或模型。另有系统 SSH 执行在私有临时主机内；TMPDIR 随测试清理。

三平台完整分发构建通过：Windows x64 19,182,614 字节（19.183 MB）、macOS arm64 17,694,664 字节（17.695 MB）、Linux x64 18,867,653 字节（18.868 MB），含原生库、说明、来源与完整许可证，低于原有 21 MB 检查值。后两项为交叉构建。

CI 改为先构建并校验原生库，再通过 MANA_TEST_GHOSTTY 运行实际 VT 测试；每条 Go 命令检查退出码，避免后续成功掩盖先前失败。0.19 三平台 CI run 39031306906 已全部通过。原生权限提示截图已查看（docs/images/prototype-0.21-clipboard.png），使用测试内容；Windows 原生 smoke（build/0.21/native-smoke.json）全项通过，包含终端、提醒、自动 diff、编辑保存/撤销、hunk、回退/恢复、Markdown/Vim 与运行中主题切换。

0.20 三平台 CI run 39031863851 已全部通过，包括随包库配置与缺库回归。完整 `go test -tags mana_bundled ./... -count=1 -timeout=10m` 与根模块 tagged vet 通过，含实际 VT/SSH：cmd/mana 192.545 秒、sourcecontrol 203.268 秒、workspace 372.000 秒。未标记开发配置的截图/上传/权限回归也通过。随后收紧已退出/移除会话的回调与状态栏窄屏收缩，针对性 VT/SSH、审阅发送测试及 tagged vet 再次通过。

没有外部 SSH 主机及 macOS/Linux GUI/IME、真实 agent 图片验收记录。

最终回调保护版本三平台重新构建，体积与上表一致；Windows 最终原生 smoke（build/0.21/native-smoke-final.json）全项通过。
