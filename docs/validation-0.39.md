# 0.39 Continue / Abort 验证

固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff。来源为 cmd/mayoi/git.go continueOp/abortOp/abortOpOf、internal/git/git.go 和 git_test.go；保留 MIT。MANA 使用原生 Git sequencer，添加全仓库缓冲/进程保护、持久检查点、过期计划校验与跨项目目标绑定。原会话格式不变。

真实 Git 测试通过：merge/cherry-pick/revert/rebase 的 Continue 和 Abort、非 rebase 自定义消息、未解决冲突拒绝、rebase 再次冲突及最终继续、保留其他 agent worktree 的修改、HEAD/index/文件/操作元数据/autostash 变化、外部 index.lock 不清理、恢复写入失败前拒绝、跨仓库计划拒绝、被忽略 checkout 目标字节及过期检查、16 MiB 工作文件限额。SSH 测试使用真实系统 OpenSSH 和临时 loopback 主机，验证远程 merge Abort/Continue 与消息。

原生 Tester 的实际控件与命令测试通过；960×800 窄窗回归 19.225 秒，确认/取消、在 MANA 内暂存冲突解决、继续、新草稿、子目录范围、脏 sibling、受管会话与切换项目的目标绑定均覆盖。截图 docs/images/prototype-0.39-git-operation.png 已检查，无控件溢出。它是原生 UI 测试视图，不作为 macOS 物理 GUI 验证。

冻结完整应用测试二进制 EC848F087312E9CE245F1983C39055AA887B8D485F79056594A6328E88737B1A 全量 PASS（build/0.39/app-tests.log）。之后增加 MERGE_AUTOSTASH 记录与元数据条目边界，最终相关操作测试再次 PASS（44.634 秒），tagged go vet ./... PASS。

完整 internal/... 调用中，各已输出包通过，Git 包 65.882 秒、sourcecontrol 包 293.762 秒。但本机 go test 父进程在测试子进程退出后持续占 CPU、没有返回整个调用结果；确认无子进程后仅终止该 PID，保留 backend-tests.log 与 backend-runner-interrupted.txt，不将整个调用记为通过。随后最终源码单独冻结 sourcecontrol 与 workspace 测试二进制，两包全量直接运行均 PASS（sourcecontrol-tests.log、workspace-tests.log），补齐了后端包验证。二进制 SHA-256 分别为 93A81F00C0E87A7E0AD02E8A3B8A2E776DC8A283E8120F2BE78FB0C12737D6CA、7F0419912987FD568954A86577F332331D8357F49E6D7008F09075EF3007F299。

完整分发含原生库、资源、说明和许可：Windows x64 19,792,781 字节（19.793 MB）、macOS arm64 18,246,751（18.247 MB）、Linux x64 19,461,436（19.461 MB）。后两项为交叉构建；0.38 三平台主机 CI 已通过，0.39 随推送验证。Windows 最终 release 可执行文件 SHA-256 F2C7D55B0B780936EAE9F08FAF229F9C45FAE4BB98D1B017D5EA001DC0ADBBAB。

最终 Windows release 原生 smoke 全项 PASS（build/0.39/native-smoke.json）。保留双 Ghostty 终端、真实 bell/OSC 通知、后台项目注意力、启动配置、独立 shell/多终端关闭重开、编辑/替换后自动 diff、hunk stage/unstage/revert/undo、整组回退/恢复、源目录保护、Commit & Push 绑定仓库、Markdown/SVG 与 Vim 的原生闭环。仅探测 codex --version，无付费模型请求；Continue/Abort 的操作覆盖由上述实际控件/真实 Git/SSH 测试提供。

完整 Mayoi 功能与性能基线尚未完成；主机 CI/交叉构建不代替物理 macOS GUI、剪贴板、IME 与完整性能对照。
