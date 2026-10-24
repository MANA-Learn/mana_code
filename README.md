# MANA Code

面向 agent 编程的轻量代码编辑器。把审阅 diff、查看文件、运行终端和照看多个项目放在一个窗口里，目标完整安装体积约 **20 MB**。

使用 **Go + 原生 MyGo UI + libghostty-vt**。第一期以 [Mayoi](https://github.com/sorrycc/Mayoi) 固定提交 `119343b4458453c0a52f9bce8238fc5903cd9eff` 为功能与实现基线，遵守 MIT 并保留来源。感谢 chencheng（sorrycc）及上游贡献者；MANA Code 独立维护。

**当前为 0.42 本地开发构建，尚未完成全部 Mayoi 功能与性能验证。** 本地未发布改动与 GitHub 版本可能不同。日常开发和测试留在本机，达到完整里程碑后集中提交、推送；不逐版本请求验收。

本次主分支基线：[2026-10-24产品与开发快照](docs/development-baseline-20261024.md) · [开发与复现指南](docs/development.md) · [当前待办](docs/remaining-work.md)。后续在此基础上迭代；本地未签名测试包和正式公开发行分别管理。

产品文档：[详细功能介绍](docs/product-overview.md) · [使用手册](docs/user-manual.md) · [界面多语言与范围](docs/localization.md)。

## 当前能力

| 工作 | 已接入的本地功能 |
| --- | --- |
| 调度注意力 | 多仓库共窗或分窗；bell / OSC 点亮对应项目和会话；Next attention 循环访问 agent / shell，查看保留提醒，明确处理后清除 |
| 会话与 agent | 独立 Git worktree；Claude Code、Codex 和自定义 CLI 配置、一键启动；会话布局和状态恢复 |
| 审阅改动 | 按会话查看总改动，自动刷新；行内 / 左右 diff、词级强调、上下文折叠、换行与导航；review 评论、复制及终端草稿 |
| Git 操作 | 编辑器行旁变更与 Show Change；hunk / 整文件 / 批量 stage、unstage；SCM、提交、amend、撤销提交、分支、网络同步和 blame |
| 回滚保护 | 会话整组回退及撤销；源目录 SCM 恢复记录；脏缓冲、HEAD / index / 文件身份、锁与版本检查；保护其他会话和源目录 |
| 文件与编辑 | 文件树、快速打开、全局搜索替换；Untitled、受保护 Save As、项目外文件与 Loose files；混合标签、分栏、拖放、锁栏与恢复 |
| 终端 | Ghostty VT；底部面板或编辑区多标签；本地与 SSH shell；截图 / 文件粘贴、远程上传与可取消传输 |
| 预览与键盘 | Markdown 实时预览、图片 / SVG 查看；基础 Vim；命令面板、符号跳转；JSONC 快捷键、chord 和命令宏 |
| 远程开发 | 系统 OpenSSH、主机 / 目录选择、远程文件、终端、隔离会话与 diff；端口转发、断线提醒及重连 |
| 外观与设置 | Mayoi、Claude、Qoder、Matrix（代码雨），明暗与系统外观；图形设置及 Settings / Keyboard Shortcuts JSON；响应式底栏、缩进与行尾菜单；英/日/简中/繁中/西语菜单、右键菜单及主要面板 |

“已接入”表示源码中有对应实现，不代表所有平台实机或完整性能已通过。完整命令及边界见 [Mayoi 对照清单](docs/mayoi-parity.md)，操作保护和特殊条目限制见 [验收说明](docs/prototype-acceptance.md)。

## 当前验证进展

本轮补齐五语言主菜单、命令面板、右键菜单、设置/会话/搜索/SCM/审阅/SSH等主要面板，以及SDK183项控件文字。命令ID、文件内容、路径与agent输出保持原样；底层工具错误及部分动态技术提示保留原文。操作与维护范围见[多语言说明](docs/localization.md)。

- **Windows功能回归**：最终未签名production模式本地构件已通过完整原生smoke，实际系统弹出菜单逐种验证五语；终端、通知/注意力、自动diff、hunk和源/兄弟保护通过。构件/真实CLI模块13项、catalog5项、UI/菜单/设置等31项及根go vet通过；冻结根模块799个顶层用例全部结束：783通过、16条件跳过、0失败，exit0；应用440项437通过/3跳过。完整范围和首轮失败见[验证记录](docs/localization.md)。
- **资源稳定性**：翻译前冻结基线完成37.203分钟、887800行输出和60次会话循环，静置内存自然回落；最终普通日语版另397.267秒、53保存/61转发通过。同源码诊断750.549秒、79保存/87转发、无强制GC，预热/末次HeapAlloc约27.4MB、goroutine16，运行时未归还估算增加约6.5MB；相对预热仍约8MB进程保留，不称零泄漏或多日使用结项。源/兄弟保护与退出进程/GPU释放通过，见[分组证据](docs/windows-long-stability-20261024.md)。
- **已有设备结果**：Windows与Intel Mac此前完整原生smoke及本机签名更新/重启通过；Mac中文输入/保存撤销、菜单快捷键由用户确认，截图附件粘贴未测。Windows实际S0休眠/唤醒已通过。本轮新Mac/Linux构件只有交叉构建，五语Mac面板尚未实机验证。
- **仍有性能差距**：Windows/Intel Mac各完成16入口、21场景、252样本覆盖；Mac SCM状态帧2.416ms对Mayoi0.868ms，未达到完整性能目标。同源MANA A/B候选无明确收益，未接入。具体范围见[Mac性能](docs/macos-performance-results.md)、[SCM诊断](docs/macos-scm-profile.md)与[Windows启动](docs/windows-native-startup.md)。
- **发布状态**：当前仅本地未签名测试构件，未配置公开feed/key，公开渠道后定。源码推送不等于公开二进制发行或Apple签名公证；[发布门槛](docs/release-readiness.md)、[本地候选](docs/windows-local-candidate.md)分别记录。Actions仅手动触发，本次不运行云验证。

后续继续Windows真实项目/更长静置与多日使用；外部SSH、真实symlink权限、Apple Silicon/Linux设备和部分跨应用输入仍待验证。固定Windows主开发，Mac需求集中安排，不逐项等待确认。[当前待办](docs/remaining-work.md)是唯一汇总，[交付计划](docs/next-milestone.md)记录平台顺序。历史失败、修复与旧构件范围保留在[验证历史摘要](docs/validation-history-through-20261024.md)、[开发历史](HISTORY.md)、UPSTREAM和各专项记录中。

## 平台与体积

最新完整分发如下（十进制 MB，含原生终端库、资源、说明及许可证）：

| 平台 | 架构 | 完整目录 | 已有证据 |
| --- | --- | ---: | --- |
| Windows | x64 | 25.220 MB | 本轮未签名production模式本地目录；Windows运行与回归范围见[多语言记录](docs/localization.md) |
| macOS | Apple Silicon | 23.016 MB | 本轮交叉构建及未签名.app；尚无该架构实机结果 |
| macOS | Intel x64 | 24.951 MB | 本轮交叉构建及未签名.app；此前英语版本实机smoke/更新/IME通过，未外推本轮五语 |
| Linux | x64 | 24.663 MB | 本轮普通交叉构建；GUI待实机验证 |

完整目录为`build/panels-release-20261024`，Windows25,219,933B、Linux24,663,306B、Intel Mac .app24,951,092B、Apple Silicon .app23,016,430B，含库/资源/说明/许可证。不是此前ZIP的解压数或校验值。约20MB为优化目标，当前上限30MB；系统Git/SSH、agent CLI和用户数据另计。包未签名、未配置公开feed/key；此前设备证据见[Intel Mac验证](docs/macos-intel-validation.md)。

## 从源码运行

需要 **Go 1.27.2 或更新版本**、系统 **Git**。agent CLI 需自行安装和登录，MANA 不代为调用付费模型。

```sh
git clone https://github.com/MANA-Learn/mana_code.git
cd mana_code
go run ./cmd/mana
```

首次运行需要网络下载依赖及固定 Ghostty 原生库；完整分发随包携带终端库。

Windows PowerShell 构建：

```powershell
.\scripts\build.ps1 -OutputRoot build/local-stage
.\build\local-stage\windows-amd64\MANA.exe
```

保留整个输出目录，包含 `ghostty-vt.dll` 与 `licenses/`。默认不指定 OutputRoot 时，构建输出为 `build/0.42/windows-amd64/`，可使用 `scripts/run.ps1` 启动；该运行脚本不读取自定义输出目录。

用 PowerShell 7 交叉构建：

```powershell
.\scripts\build.ps1 -TargetOS darwin -Arch arm64 -OutputRoot build/local-stage
.\scripts\build.ps1 -TargetOS linux -Arch amd64 -OutputRoot build/local-stage
```

Intel Mac 可使用 `-TargetOS darwin -Arch amd64` 构建；实机测试步骤见 [Intel Mac 验证说明](docs/macos-intel-validation.md)。交叉构建不等于目标系统运行验证。独立分发的启动和操作说明见 [上手指南](docs/distribution-readme.md)。

## 五分钟试用

1. 点击 **Create demo**，创建独立演示仓库和两个隔离会话。
2. 在会话中选择 **Run demo agent**，观察运行中自动刷新的 Changes；切换会话后查看提醒和 **Next attention**。演示无需发起付费模型请求。
3. 等终端退出后，预览并回退一个会话的整组改动，确认另一个会话保持，再用 **Undo last operation** 撤销。
4. 用 **Ctrl/⌘ Shift E** 打开 Explorer 文件树（也可从命令面板选择 **Explorer**），点击演示仓库里的 `README.md`，体验编辑、保存、Markdown 预览和 Vim；Ctrl/⌘ P 快速打开，Ctrl/⌘ Shift F 全局搜索。
5. 在 Changes 的 **Review layout** 选择行内或左右对照。保存缓冲并停止相关 agent 后，可对未暂存 hunk 执行 Stage / Revert，对已暂存 hunk 执行 Unstage。
6. 用 **Open repository → New isolated session** 进入真实项目，配置 agent 后选择 **Launch agent**。后台项目收到通知时，其项目和会话会亮起。

查看和切换终端保留提醒。用终端工具栏勾选图标或命令面板 **Mark Terminal Handled** 明确处理当前终端；会话卡片 **Mark handled** 处理该会话及所属 shell。Next attention 不移动编辑区终端的列或标签位置。

会话从仓库 HEAD 创建，主工作区未提交文件不会自动带入。整组回退作用于受管会话目录；操作前应停止所有写入者，并按提示检查范围、冲突和恢复记录。

## Remote SSH

先在系统终端通过 `ssh 别名` 配好密钥登录和主机指纹信任，再用 **Connect to Host…** 选择主机和目录。目录选择器支持前缀过滤、Tab 进入唯一匹配、`..`、`~` 与 Enter；已连接项目可用 **Open Remote Folder…** 浏览同一主机。

**Connect via SSH URL…** 保留 `ssh://别名/绝对路径/仓库` 和 `ssh://user@host:port/path` 入口。URL 不接受密码，MANA 不保存私钥。agent CLI 需在远端安装和登录；命令使用远端 shell 语法。

远程主机需要 POSIX shell、Git 和常用文件工具，当前不支持 Windows 远程主机。断线不保证终止自行脱离终端的远程进程；回退前仍须停止写入者。重启应用后手动重连。

会话工作树在远端 `~/.cache/mana-code/<本地状态目录标识>/worktrees/`，元数据和恢复检查点留在本机。默认本地状态位于系统用户配置目录下 `MANA Code/prototype`，可用 `--state <目录>` 隔离；其中含恢复数据，清理前备份。

## 开发与验证

```sh
go test ./...
go vet ./...
```

终端、通知、启动或自动 diff 改动还需运行原生 smoke；操作步骤见 [验收说明](docs/prototype-acceptance.md)。测试不自动启动付费模型请求。`.tools`、构建产物、`.mana` 状态、凭据和本地日志不提交。

主分支 workflow 仅 **手动触发**：Actions → Build and test → Run workflow。push不自动启动构建；按需选择完整平台验证，默认不上传产物，如上传则保留三天。账户计费阻塞期间不自动重试；日常验证在本机进行。

## 来源与许可

MANA 原创代码采用 [MIT](LICENSE)。Mayoi 原始版权及许可保留在 [Mayoi-LICENSE](licenses/Mayoi-LICENSE.txt)，派生源码保留来源与声明；每次复用记录准确提交、原路径、修改及验证。不会把上游实现标成 MANA 原创。

- [上游复用记录](UPSTREAM.md) · [第三方声明](THIRD_PARTY_NOTICES.md)
- [第一期产品与开发方案](docs/project-plan.md) · [Mayoi 实现分析](docs/mayoi-analysis.md)
- [本地验证](docs/validation-local-stage.md) · [性能记录](docs/performance-local-stage.md)

感谢 [Mayoi](https://github.com/sorrycc/Mayoi)、[MyGo](https://github.com/egoist/mygo) 和 [Ghostty](https://github.com/ghostty-org/ghostty) 的贡献者。
