# 0.43 公测候选设备验收

目标为 Windows x64、macOS Intel、macOS Apple Silicon 与 Linux x64。下列操作只在相应目标设备执行，使用已保存 SHA-256 的完整包、新测试目录、仓库副本与独立状态；自动测试不调用付费模型。源码与构件以本批 `CANDIDATES.json` 对照，不拿旧包结果代替。

## 通用记录

记录设备/CPU、系统及 build/发行版、图形会话、程序版本/目标、包 SHA-256、源码指纹、签名状态、安装/解压位置、原生报告路径、测试时间、失败与 SKIP。人工检查单独记录，不能由自动 smoke 推断。

先执行 Create demo → Run demo agent。检查两会话、终端输出/关闭重开、通知归属、后台自动 diff、Stage/Unstage/hunk、受保护回退与撤销、中文/emoji 编辑/保存/撤销、快捷键/菜单/拖放/系统选择器、双窗口/项目标签正常退出后恢复。源仓库与兄弟会话内容/HEAD/index 保持。不要在日常工作目录制造故障或回滚。

## Windows x64

本批已在 Mac 生成实际 Windows Setup.exe（installer-inputs-06，编译exit0/零警告），可直接转交 Windows 测试；它仍未签名、未在 Windows 安装验收。下面保留从源码重新准备/编译的方法，不要求为了运行软件安装Go或NSIS。

完整解压 ZIP；PowerShell 7 可复用 `scripts/test-windows-package.ps1`，独立提供 `CANDIDATES.json` 中的 archiveSHA256，并选择新 `OutputRoot` 与 `-Smoke`。不要将目录中单个 MANA.exe 搬走。

源码测试先在 Windows 准备固定 Go 1.27.2，将 PATH 指向实际工具链，GOPATH/GOCACHE 指向本仓库 .tools；设置 MANA_TEST_GHOSTTY 为已校验的 ghostty-vt.dll。运行根测试（`-mod=readonly -p 1 -count=1 -timeout 40m -tags mana_bundled ./...`）、根 vet、SDK terminal 及相关 race，分别保存退出码/完整日志。缺库或权限 SKIP 不改写成 PASS。

需要安装器时，在 Windows 上运行 `website/manacode/prepare-beta-installer.py`，参数为完整 payload、独立期望 MANA.exe SHA 和新的 build 输出目录。读取生成的 INSTALLER-INPUTS.json，用 NSIS 3.13 按 compilerArguments 的参数数组编译，不把 JSON 拼成不安全 shell 字符串。Mac 上准备的绝对路径不能直接用于 Windows 编译。

新安装器使用版本化目录/注册表/快捷方式，拒绝非空安装目录；换版保留旧程序和状态。验证：实际公开安装器在干净用户环境安装/运行，原生 smoke、全部 payload 散列、非空目标拒绝、已存在版本不覆盖、卸载后用户新增文件和 public-beta 状态保留。旧 `validate-installer.ps1` 写死了历史 QA 名称，不能不适配就拿它声明新安装器通过。

## Mac Intel 与 Apple Silicon

分别核对 CPU、主程序和 Ghostty 库的 Mach-O 架构。M 芯片设备确认进程原生 arm64 运行；Rosetta 不代替原生验收。完整解压 ZIP，通过 Finder 打开 .app，并验证正常系统安全策略下的安装/启动体验。

从相同源码快照运行现有入口（替换实际路径/SHA/新输出）：

```text
python3 scripts/test-macos-alpha.py --expected-channel beta --archive <ZIP> --expected-sha256 <独立期望SHA> --output build/<新验证目录>
```

入口保留历史文件名但已支持 beta，核对当前源码指纹、实际解压包、原生 smoke、临时 HOME 默认状态与旧渠道保护、四次窗口/项目标签恢复、完整根测试/vet、SDK terminal 与定向 race。实际结果看 VALIDATION.json 的 channel/defaultStateProfile，不以日志中的历史 alpha 字样判断渠道。另做物理输入/权限/菜单和实际睡眠检查。

## Linux x64 图形桌面

本机已完成 Ubuntu 24.04.5 / Xfce X11 虚拟桌面的实际包与源码验证，准确方法、失败和范围见[Linux记录](linux-beta-validation-20261130.md)。首期为 glibc/x86_64 tar.gz。记录发行版/版本、`uname -m`、glibc 版本、GTK/Pango/Cairo/EGL 库和桌面会话；X11 与 Wayland 仅按实际覆盖记录。容器、SSH 无桌面会话或只运行 --help 不构成图形运行通过；不声明 Alpine/musl、ARM 或所有发行版兼容。

在新目录完整解压，用 `sha256sum -c SHA256SUMS` 核对包内文件；`file mana libghostty-vt.so` 核对 ELF x86-64。检查固定库的系统动态依赖是否满足，按发行版正常包管理准备运行库，不从不明地址复制 .so。GTK 3/GLib/GIO/GDK-Pixbuf、Pango/Cairo 和 EGL/OpenGL 是当前源码加载的系统组件；WebKitGTK 延迟用于 SDK WebView 功能。字体和 GPU/桌面驱动由系统提供。

在已登录的图形桌面终端执行 `sh './MANA Code/Start Beta.sh'`。脚本保留调用者 cwd 和参数，不需要 root，不改 PATH。以副本仓库执行通用人工检查，再使用独立新状态运行已有原生报告入口：

```text
./mana --state <新的绝对测试状态目录> --smoke-report <新的绝对报告路径>
```

检查进程正常退出、报告 passed/source_preserved/自动刷新/通知/hunk 等保护项，以及两个真实 Ghostty 终端；记录桌面通知权限或系统能力的实际限制。另在隔离 HOME/XDG_CONFIG_HOME 中验证默认 public-beta、native-ui/cache/logs 和旧 prototype/alpha 哨兵保持，再恢复正常环境，不覆盖用户配置。

安装 Go 1.27.2 的开发环境还须运行当前源码的完整根测试、vet、SDK terminal 与相关 race，MANA_TEST_GHOSTTY 指向本包 .so；这与使用程序无需 Go 是两件事。CLI、选择器、文件监视/原子保存、睡眠唤醒、剪贴板与输入法分别记录，不把 X11 某次成功扩大到 Wayland。

## 退出门槛

四目标都有实际完整包、对应真实系统桌面运行、保护/恢复与相关源码测试证据；数据保护和普通主流程无阻塞问题。签名/公证与下载件的最后验证另列。缺设备项保留待验，公测新入口保持关闭；旧官网下载继续可用。
