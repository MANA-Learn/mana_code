# MANA Code 0.43 公测候选使用说明

本说明随开发候选提供，不表示所有平台已通过验收或已公开上线。请核对包内 BUILD-INFO.json 的版本、target、channel 和包外验证记录。本轮目标为 Windows x64、macOS Intel、macOS Apple Silicon 与 Linux x64；不同平台/架构的程序及 Ghostty 库不能混用。

## 安装和首次使用

- Windows x64：完整解压 ZIP 后打开 MANA.exe，保留同目录 DLL 和 licenses。安装器仅在另有已验收 EXE 时使用；ZIP 不自动安装、不改 PATH。
- macOS：根据“关于本机”的芯片选择 Intel 或 Apple Silicon ZIP，完整解压并打开 MANA Code.app。也可双击 Start Beta.command；Test Beta.command 在独立临时目录运行原生自检，不调用付费模型。不要把单个 mana 文件移出 .app。
- Linux x64：完整解压 tar.gz，在图形桌面的终端执行 `sh './MANA Code/Start Beta.sh'`，也可执行目录内 mana。不需要 root、Go 或系统安装服务。当前是 glibc/x86_64 目标，不声明 musl/Alpine 或 ARM 兼容；最低发行版/系统版本以实际设备验收为准。系统需提供 GTK 3、GLib/GIO、GDK-Pixbuf、Pango/Cairo 和 EGL/OpenGL 等运行库；WebKitGTK 用于 SDK 的 WebView 功能，不把它描述为所有编辑功能的必需组件。字体、桌面会话和 GPU 驱动由系统提供，不能只在无桌面容器执行 --help 就视为原生验收。

本地候选尚无发布者签名或公证，生产自动更新未启用。遇到系统阻止时保留提示，按系统允许单个应用的正常入口处理；不要关闭全局系统保护。本说明不会覆盖未来最终分发件中另行给出的实际签名状态。

首次启动选择 **Create demo → Run demo agent**，无需模型账号即可演示终端、自动 diff、提醒和会话保护。在演示仓库练习 Stage/Unstage、hunk 和受保护回退，再打开自己的项目。系统 Git、OpenSSH 及所选 agent CLI 按功能需要另行安装，模型账号与调用费用由对应 CLI/服务商管理。

## 工作流与数据保护

新受管会话从仓库 HEAD 创建独立 Git worktree，不复制源目录未提交内容。确认 agent 实际工作目录，审阅当前会话 diff，再暂存/提交。提交不等于推送。bell/OSC 提醒表示需要关注，不保证任意 agent 已完成、失败或等待输入。

编辑器支持文件树、快速打开、搜索替换、行内/左右 diff、Markdown/图片/SVG、基础 Vim、主题与五语主要界面。Windows/Linux 使用 Ctrl，macOS 使用 ⌘ 的相应默认快捷键；终端/输入框/自定义键位会影响优先级。Remote SSH 远端为 POSIX，外部长期网络和故障范围仍按验证记录列明。

回滚只覆盖受支持普通文件（16 MiB/文件、64 MiB 合计）；链接、子模块、冲突 index 不承诺完整整组恢复。回退前停止写入者，检查操作范围。异常退出不承诺未保存正文或原终端热恢复；正常退出后可恢复布局，但不会自动重新启动 agent。

## 公测状态与换版

本轮 beta 使用独立稳定 profile **MANA Code/public-beta**：

- Windows：通常 `%APPDATA%\MANA Code\public-beta`。
- macOS：`~/Library/Application Support/MANA Code/public-beta`。
- Linux：`$XDG_CONFIG_HOME/MANA Code/public-beta`；未设置 XDG_CONFIG_HOME 时为 `~/.config/MANA Code/public-beta`。

原生 UI/缓存/日志位于所选状态下的 native-ui/native-cache/native-logs；显式 `--state` 同时隔离这些路径。普通版 prototype 和旧 macos-alpha 不自动导入、删除或改写。不同程序显式指定同一 --state 代表选择同一实例/数据，不应在不同版本间这样共享日常状态。

状态目录含会话、worktree 和恢复资料，**不是可随意清空的缓存**。换版前保存、停止任务、退出全部窗口，备份状态、实际 worktree 和源仓库；保留旧完整程序包。程序降级和数据恢复分别处理，不强制让旧版读取不支持的数据格式。

CLI 并发启动曾有一次测试夹具超时，尚无根因；目前优先从 GUI 或随包启动脚本使用。SCM 长尾、日常持续使用、物理输入及外部 SSH 等范围以最终验收记录为准，不把一次 smoke 或交叉构建当作所有环境通过。

反馈请记录版本/target、系统版本、操作步骤、预期/实际结果及自检报告路径；日志和截图先隐去私有源码、路径、令牌和账号。疑似错误会话写入或数据丢失时立即停止写入并保留状态，不反复回滚或强删 Git 锁。开源来源及许可见 UPSTREAM.md、THIRD_PARTY_NOTICES.md 和 licenses。
