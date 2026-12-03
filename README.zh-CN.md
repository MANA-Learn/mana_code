# MANA Code

**面向 coding agent 的轻量原生工作台。**

把 Agent 会话、终端、代码与 Git 审阅放在一起：看清改动，分开处理任务，及时回到需要你关注的会话。

[English](README.md) · [产品主页](https://code.manatech.ai/) · [使用手册](docs/user-manual.md) · [项目进展](docs/project-status.md) · [从源码运行](#从源码运行) · [参与贡献](CONTRIBUTING.md)

**[下载 1.0.0 Beta 1](https://code.manatech.ai/?lang=zh#beta-download)** · Windows x64、Intel Mac 和 Apple Silicon。[Beta 1 发布说明](docs/releases/1.0.0-beta.1.md) · [Alpha 1 源码里程碑](https://github.com/MANA-Learn/mana_code/releases/tag/v1.0.0-alpha.1) · [路线图](ROADMAP.md)

**[观看中文工作流演示](https://raw.githubusercontent.com/MANA-Learn/mana_code/73159ba23107de89d8ac77fa49de025bb34bc4f2/alpha-1/MANA-Code-Alpha1-workflow-zh.mp4)** · 64 秒 · MP4

## 为什么开发 MANA Code？

2026年以来，AI Agent 改变了代码的生成方式，也改变了我的工作方式。越来越多的代码交给 Agent 生成，我的时间更多花在描述任务、查看 diff、review 结果，以及决定保留哪些改动上。对我自己的这套工作流来说，VS Code、Cursor 这类完整环境，已经不再符合每次需要打开 editor 时的实际需求。

我想要的是一个随时可用的小工作台：需要时打开文件，看清 Agent 改了什么，审阅、暂存几处改动，再回到终端继续工作。多个任务同时推进时，会话隔离、自动更新的 diff，以及能指出“哪个任务需要我”的提醒，也和编辑本身一样重要。

因此，我按照自己的 Agent 使用方式开发了 MANA Code。小巧、节省内存、大文件操作响应迅速，是持续坚持的方向。当前完整候选只有 **23–26 MB**，也就是20 MB出头，包含原生库和许可证。[性能记录](docs/performance-local-stage.md)区分具体操作、启动与文件打开耗时，不把局部测量写成适用于所有设备的速度或内存承诺。

## 它帮助我做什么？

- **每项任务独立工作。** 受管会话使用独立 Git worktree，保护源目录和兄弟会话。
- **Agent 工作时也能审阅。** 自动刷新 diff，支持行内／左右对照以及 hunk 暂存和撤销暂存。
- **提醒有明确归属。** 终端 bell 和通知对应所属项目／会话；查看后保留提醒，由你显式处理。
- **恢复操作可检查。** 受支持的回退会在写入前检查缓冲、文件身份、HEAD 和 index，并提供有界撤销与源／兄弟保护。
- **保持轻量。** Go、原生 MyGo UI 和 libghostty-vt；当前完整桌面候选约 **23–26 MB**，包含原生库、资源与许可证。

MANA 使用你自行安装、登录的 Claude Code、Codex 等 Agent CLI。内置演示无需模型账号，不发送付费模型请求；模型访问与费用由所选 CLI／服务商负责。

## 当前阶段

**1.0.0 Beta 1 桌面公测已开放。**

| 平台 | 获取方式 | 验证范围 |
| --- | --- | --- |
| Windows x64 | [EXE 安装器](https://code.manatech.ai/download/1.0.0-beta.1/MANA-Code-1.0.0-beta.1-Windows-x64-Setup.exe) | Windows 实机验收安装、启动、卸载。EXE 未签名。 |
| macOS Intel x64，macOS 15.0 起 | [ZIP](https://code.manatech.ai/download/1.0.0-beta.1/MANA-Code-1.0.0-beta.1-macOS-Intel-x64.zip) | Intel 原生冒烟测试通过，已签名并经 Apple 公证。 |
| macOS Apple Silicon，macOS 15.0 起 | [ZIP](https://code.manatech.ai/download/1.0.0-beta.1/MANA-Code-1.0.0-beta.1-macOS-Apple-Silicon.zip) | 最终 ZIP 通过 M 芯片 MacBook Air 实机验收，已签名并经 Apple 公证。 |
| Linux x64，glibc | [自行构建](https://code.manatech.ai/?lang=zh#linux-build) | Ubuntu 24.04.5／Xfce X11 虚拟桌面验证。 |

[安装及 SHA-256 校验](https://code.manatech.ai/?lang=zh#beta-download) · [反馈问题](https://github.com/MANA-Learn/mana_code/issues/new/choose)

## 先试一次工作流

获得匹配系统的完整包后：

1. Windows 打开 `MANA.exe`，Mac 打开 `MANA Code.app`，Linux 在图形桌面终端运行 `Start Beta.sh`。保留原生库和许可证文件。
2. 选择 **Create demo → Run demo agent**，无需模型账号即可体验独立会话、终端、自动 diff 和提醒。
3. 打开文件，编辑和保存，在演示仓库体验行内／左右审阅及 hunk 暂存。
4. 停止写入者、检查操作范围后，再在演示仓库试用回退和撤销。
5. 打开自己的 Git 项目，创建会话，配置已安装的 Agent CLI，并确认实际工作目录后启动任务。

新受管会话从 **HEAD** 创建，不自动复制源目录未提交内容。bell 只表示需要关注，不保证 Agent 已完成。恢复窗口布局不等于重启原终端或 Agent 进程。

[设备快速测试](docs/public-beta-quick-test.md) · [安装与数据路径](docs/public-beta-guide.md) · [详细手册](docs/user-manual.md)

## 已有功能

| 工作 | 能力 |
| --- | --- |
| 会话与项目 | 独立 worktree、多项目／多窗口、项目标签、布局恢复、任务提醒 |
| Git 与审阅 | 自动 diff、行内／左右对照、词级强调、hunk／文件暂存、提交、分支、blame |
| 编辑 | 文件树、快速打开、搜索替换、Untitled、Save As、共享缓冲、撤销、基础 Vim |
| 终端 | Ghostty VT、底部面板／编辑区标签、独立 shell、运行中标签移动及依赖目标 CLI 的附件工作流 |
| 预览与远程 | Markdown、图片／SVG；系统 OpenSSH、POSIX 远端文件／终端／会话／diff、转发与重连 |
| 外观与语言 | 明暗／系统主题；英语、日语、简中、繁中、西班牙语主要界面 |

完整 LSP、调试器与插件市场不属于本期范围；基础 Vim 不等同完整 Vim 插件环境。附件处理能力取决于目标 CLI。

## 从源码运行

采用已验证的 **Go 1.27.2** 基线、系统 Git 和原生图形桌面；完整打包另需 Python 3。SSH 与 Agent CLI 按功能另装。Linux 需系统 GTK 3、GLib/GIO、GDK-Pixbuf、Pango/Cairo、EGL/OpenGL 及字体。

```sh
git clone --branch v1.0.0-beta.1 https://github.com/MANA-Learn/mana_code.git
cd mana_code
go mod download
go run -ldflags="-X main.releaseVersion=1.0.0-beta.1 -X main.releaseChannel=beta" ./cmd/mana --state ./build/beta-1-source-state
```

首次运行可能下载 Go 依赖与固定 Ghostty 原生库。保留已入库的 MyGo／lexer 本地 replace 模块，不直接换成上游最新版。

完整候选打包示例，输出必须是**新目录**：

```sh
# Intel Mac；只构建，不签名、安装或发布。
python3 scripts/build-public-beta.py \
  --target darwin-amd64 --version 1.0.0-beta.1 \
  --output build/local-beta/intel
```

目标为 `windows-amd64`、`darwin-amd64`、`darwin-arm64`、`linux-amd64`；Windows 使用实际的 Python 3 命令名。脚本校验库散列、架构、归档内容和许可证，完整应用上限为 **30 MB**，约20 MB仍是优化目标。构建其他目标不代表对应设备运行通过。

[开发指南](docs/development.md) · [贡献与测试流程](CONTRIBUTING.md)

## 数据与恢复边界

Beta 构建使用独立 `MANA Code/public-beta`，不自动迁移 `prototype`／`macos-alpha`。普通源码开发默认仍为 prototype，请用 `--state` 隔离实验。状态目录包含会话 worktree 和恢复资料，不只是缓存。

回退覆盖受支持普通文件，限 **16 MiB／文件、64 MiB合计**；链接、子模块与冲突 index 不承诺完整整组恢复。换版或恢复前停止写入者、保存并备份仓库和状态。异常退出不承诺未保存正文或原终端热恢复。生产自动更新未启用。

## 贡献与许可

欢迎可复现的平台问题报告、数据保护／生命周期回归、文档和小范围修复；较大功能先讨论，维护不承诺固定响应或发行日期。提交前阅读 [CONTRIBUTING.md](CONTRIBUTING.md)；安全问题按 [SECURITY.md](SECURITY.md) 联系，不在公开报告放凭据或私有项目内容。

MANA Code 独立维护，会话隔离、注意力调度、自动 diff 集成及受保护恢复与开源复用共同组成当前实现。感谢：

- [Mayoi](https://github.com/sorrycc/Mayoi)、chencheng（sorrycc）及贡献者：复用了部分编辑、搜索、差异审阅、预览、Vim 等实现与测试。
- [MyGo](https://github.com/egoist/mygo)：原生 UI 与平台基础，固定版本及本地补丁均有记录。
- [Ghostty](https://github.com/ghostty-org/ghostty)：通过 libghostty-vt 提供终端 VT；以及 Chroma、Goldmark、Lucide/Feather 等依赖和资源贡献者。

MANA 原创代码采用 [MIT](LICENSE)。复用部分保留原版权与许可，准确提交、路径、修改和验证见 [UPSTREAM.md](UPSTREAM.md) 与 [第三方声明](THIRD_PARTY_NOTICES.md)。MANA Code 不是上述项目的官方发行版。
