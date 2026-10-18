# 0.41 编辑器 Git 变更验证

Mayoi 固定 119343b4458453c0a52f9bce8238fc5903cd9eff。复用 internal/gitmarks、既有 linediff、cmd/mayoi/hunks.go 与 editor.go gutter；保留 MIT。来源和改动见 UPSTREAM.md，原会话和 index 恢复格式不变。

定向通过：实际 gutter/Show Change/浮层按钮，缓冲 Revert/共享 Undo、未保存 hunk Stage、Alt F5/Shift Alt F5，HEAD 和版本/路径/关闭后的过期结果，EOF/Unicode/CRLF，100k 跟踪文件输入，窄窗大 hunk；横向滚动检查真实 ScrollX 和标记像素/点击区域。额外修正了四位最小行号空间与评论间隔，浮层预览沿用字号/字重/OpenType。100k 跟踪行连续输入 100 帧，本机 Windows 原生 Tester 样本约 2.74 ms/帧，磁盘不写、只标记一行；不是完整 Mayoi 性能对照或 OS 输入延迟测量。

真实 Git 验证：保留不相交及相邻独立 index 改动，原始 index Undo、其他 worktree 字节保持、检查点写入失败、HEAD/index/文件/操作状态过期及外部锁拒绝，字面路径、CRLF/core.autocrlf 开关。歧义边界保留上游组合行为，先展示既有 diff 视图，确认前后内容固定；Cancel/Escape 不写、过期 index 拒绝，确认后可恢复。所选脏缓冲允许，其他脏/保存/打开任务及同仓库运行/退出中的终端继续保护。SSH 实际系统 OpenSSH 的缓冲暂存→保存→Undo SCM index 及已有项目文件/搜索/重连回归通过（55.995 秒）。

编辑器整包 PASS（9.270 秒）、gitmarks 包 PASS（4.759 秒）、Git 包 PASS（59.975 秒），vet 通过。随后补 Escape 关闭浮层时保留 Vim 正常模式切换，编辑器整包再次 PASS（7.626 秒），最终 vet PASS。

首批冻结应用与 sourcecontrol 全量均被系统待机中断：Windows Kernel-Power 506/507 确认 20:00:47–20:29:17 JST 新型待机，与堆栈中约 28 分钟的单测试停留重合。保留 app-tests.log/sourcecontrol-tests.log，均未计为通过。之后对验证进程申请临时 SYSTEM_REQUIRED、结束自动释放，串行重跑最终冻结二进制；结果完成后追加。未改变持久电源设置。

最终应用冻结二进制 SHA-256 FFDB5BA33C8A44D04A2CD589CAA93CE4AF46A0EE2853FF00465035C7235324BB，全量 PASS（app-tests-final.log）。截图从该冻结程序再次生成，已逐张查看编辑器变更浮层与组合暂存预览。

最终 sourcecontrol 冻结二进制 SHA-256 DD054ED0903993DE0B05CAC0B9E52AEE8AC4B42A6F8DA0ED5FAD66E4A025D1DB，全量 PASS（sourcecontrol-tests-final.log），包含 SSH 事务、worktree 隔离、Continue/Abort 和全部新增编辑器暂存/恢复用例。Windows 原生 symlink 权限和 POSIX executable 位用例按平台跳过，保留 POSIX CI 覆盖要求。验证进程已正常退出并释放临时防待机请求。

三平台完整分发包含原生库、资源、说明和许可：Windows x64 19,885,810 字节（19.886 MB）、macOS arm64 18,333,508（18.334 MB）、Linux x64 19,553,441（19.553 MB）。Windows 最终 release SHA-256 C87F3A901D25A62535DCC49920F8B22BD16F1E7C1C0B33EE8480A456F738FCFD。Mac/Linux 为交叉构建。

最终 Windows release 原生 smoke 全项 PASS（build/0.41/native-smoke.json，20:44:19–20:45:16 JST）：双 Ghostty 终端、真实 bell/OSC、后台项目注意力、关闭/重开、自动 diff、hunk/恢复/回滚、源目录保护、Commit & Push 绑定仓库、Markdown/SVG/Vim 和主题/设置均通过。CLI 仅 codex --version，无付费模型请求。编辑器新增功能由冻结全量、实际控件/截图、CRLF 与 SSH 专项覆盖。

0.39/0.40 的 Windows、macOS、Linux 主机 CI 均已通过。0.41 run 39124540248 三平台初次及一次重跑均在零步骤执行前失败，日志接口返回 BlobNotFound；未视为构建/测试通过。用户提供的运行截图确认 Annotations：近期账户付款失败或 spending limit 需要提高，GitHub 拒绝启动任务，指向 Settings 的 Billing & plans。账户计费恢复后再补跑，本地结果单独保留。完整 Mayoi 功能/性能、macOS 物理 GUI/IME/剪贴板与其他缺口仍未证明完成，继续迁移。
