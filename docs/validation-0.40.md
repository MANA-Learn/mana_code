# 0.40 行内 Blame 验证

Mayoi 固定 119343b4458453c0a52f9bce8238fc5903cd9eff。复用 cmd/mayoi/blame.go、editor.go 的行尾绘制，以及已导入的 internal/git/git.go BlameLine、settings.Prefs.Blame；原生测试改编 cmd/mayoi/git_test.go TestBranchesAndBlame。保留 MIT，未更换存储格式。

MANA 的工作区共享一个后台任务，使用不可变缓冲快照；UI 回调只读取缓存，Git Open/Blame 与快照转字符串在 worker。350 ms 停留触发；10 秒上下文上限、取消、weak view 身份及 generation/path/version/关闭检查。文件树、仓库刷新、偏好和 SSH 状态变化会清缓存，隐藏工作区不主动轮询 Git。未提交/未跟踪/无仓库的读取不显示归属。

已通过定向测试：实际原生视图、未保存行隐藏、撤销后归属、命令及 GitLens 别名映射、提交说明刷新、迟到版本/路径/关闭/禁用结果；分栏焦点、自动换行和评论范围避让；现有真实 OpenSSH 项目文件/搜索/保存/重连回归中新增远程 blame 断言（39.132 秒）。初次运行修正了测试夹具的真实工作区生命周期和别名映射入口后通过（14.468 秒）；随后补路径保护，纳入冻结全量回归。最终截图由 0.40 冻结二进制再次生成，已查看。

完整 editor 包 PASS（1.062 秒），Git 包 PASS（58.485 秒），tagged go vet ./... PASS。初版冻结应用测试二进制 SHA-256 DBC7237CD66ED1B8B66391296DB98CE55CD03A51472B1F61300FD97F87CBFF8C 全量 PASS（app-tests.log）。随后 CRLF 专项复现 core.autocrlf=false 的已提交行归属消失，修正 worker 输入格式后，false/true 两种配置及全部 blame 测试 PASS（18.840 秒），editor 整包 PASS（1.750 秒），最终 vet PASS。再次冻结最终二进制 SHA-256 83593A1820077B04CC79E2177479A020A1697AFE2DD3091A55E95DE4F36B7055 全量 PASS（app-tests-final.log），包括已有会话/SSH/自动 diff/hunk/回滚及新增 CRLF 回归。

三平台完整分发包含原生库、资源、说明和许可：Windows x64 19,811,938 字节（19.812 MB）、macOS arm64 18,264,660（18.265 MB）、Linux x64 19,478,545（19.479 MB）。Windows 最终 release 可执行文件 SHA-256 3D88FD07665E0F887B863C8285C7B6D5261448C21EC196FADEA8321210737015。Mac/Linux 为交叉构建；0.39 Mac/Linux 主机 CI 已通过，Windows 仍在运行，0.40 随推送验证。

最终 Windows release 原生 smoke 全项 PASS（build/0.40/native-smoke.json，19:13:33–19:14:28 JST）。保留双 Ghostty 终端、真实 bell/OSC 提醒、后台项目注意力、关闭项目/终端重开、编辑/替换后自动 diff、hunk/回滚/恢复、源目录隔离、Commit & Push 绑定仓库、Markdown/SVG/Vim 及主题/设置不重启终端等闭环。CLI 仅 codex --version，无付费模型。行内 blame 的专属断言由实际控件、冻结全量、CRLF 和 SSH 测试提供。

清单复核将文本编辑器光标的 Show/Stage/Revert/Next/Previous Change 继续标为未完整接入；已有 diff hunk 控件不代表这些命令已迁移。仍未达到完整 Mayoi 功能/性能基线；GUI/IME、剪贴板实机与完整性能对照另记。
