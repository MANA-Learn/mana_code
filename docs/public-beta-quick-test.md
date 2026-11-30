# Windows 与 M 芯片 Mac 快速接续测试

适用于本批 `0.43.0-beta.1` 本地候选，尚未公开上线。软件运行不需要 Go、NSIS 或模型账号；完整源码回归和持续使用另见 [设备验收](public-beta-device-checklist.md)。测试使用演示仓库和新状态，不对日常项目执行回退。

## M 芯片 Mac

1. 将 **macOS-Apple-Silicon.zip** 完整复制到该 Mac 并解压，保留 MANA Code.app、Start Beta.command、Test Beta.command 和其余文件。不要选 Intel ZIP。
2. 双击 **Test Beta.command**。它运行原生终端、通知、自动 diff 与保护自检后退出，并在终端显示 PASS/报告路径；不调用付费模型。如果系统阻止，保留提示并使用系统单个应用的正常允许入口，不关闭全局保护。若报告架构不匹配，核对下载类型和 Terminal 是否处于 Rosetta 模式；也可先从 Finder 直接打开 .app。
3. 双击 .app，Create demo → Run demo agent；检查中文输入/保存/撤销、⌘P/⌘S、菜单、两会话切换、正常退出后恢复。不要将未签名测试包直接当作正式签名版通过。

请记录 Mac 型号/芯片、macOS 版本、自检 PASS 或失败阶段、报告路径及人工操作结果。自检不证明全套物理输入、多日使用或签名版已通过。

## Windows x64

1. 先使用 **windows-amd64.zip**，完整解压，在 MANA Code 目录打开 MANA.exe，保留 DLL/许可证。关闭所有本轮 beta 窗口后再做下一项自检。
2. 在该目录打开 PowerShell，逐行执行下列命令（只建立新临时测试状态）：

```powershell
$qa = Join-Path $env:TEMP ('mana-beta-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $qa | Out-Null
$exe = (Resolve-Path -LiteralPath '.\MANA.exe').Path
$argsForSmoke = '--state "' + $qa + '\state" --smoke-report "' + $qa + '\report.json"'
$process = Start-Process -FilePath $exe -ArgumentList $argsForSmoke -Wait -PassThru
$process.ExitCode
Get-Content -LiteralPath (Join-Path $qa 'report.json')
```

期望进程退出码0且报告 passed=true；无报告/卡住或任一保护项失败都保留现场及提示，不把有JSON文件当作通过。也可在已有 PowerShell7 开发环境用 scripts/test-windows-package.ps1 从实际 ZIP 校验后自检，独立提供候选散列。

3. 再从 GUI 运行 Create demo → Run demo agent，检查 CtrlP/CtrlS、中文/emoji、终端关闭重开、两会话差异归属、正常退出和恢复。默认状态为独立 public-beta，不自动导入旧 prototype。
4. 最后测试本批 **Windows-x64-Setup.exe**，选择新的空目录；先退出 beta。记录安装、启动、非空目标拒绝、卸载，以及旧程序/新增用户文件/公测状态是否保留。本轮未签名，遇到未知发布者或策略阻止时记录实际提示，不更改全局系统策略。

请记录 Windows 版本/build、CPU、ZIP/EXE 文件名、自检结果及安装结果。报告或截图分享前隐去私有路径、账号和令牌；不要发送证书私钥或账号密码。更完整的冻结源码测试不能由这一轮手动上手替代。
