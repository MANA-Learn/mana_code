# MANA Code

面向 agent 编程的轻量代码编辑器。把审阅 diff、查看文件、运行终端和照看多个项目放在一个窗口里，目标完整安装体积约 **20 MB**。

使用 **Go + 原生 MyGo UI + libghostty-vt**。第一期以 [Mayoi](https://github.com/sorrycc/Mayoi) 固定提交 `119343b4458453c0a52f9bce8238fc5903cd9eff` 为功能与实现基线，遵守 MIT 并保留来源。感谢 chencheng（sorrycc）及上游贡献者；MANA Code 独立维护。

**当前为 0.42 本地开发构建，尚未完成全部 Mayoi 功能与性能验证。** 本地未发布改动与 GitHub 版本可能不同。日常开发和测试留在本机，达到完整里程碑后集中提交、推送；不逐版本请求验收。

本次主分支基线：[2026-10-24产品与开发快照](docs/development-baseline-20261024.md) · [开发与复现指南](docs/development.md) · [当前待办](docs/remaining-work.md)。后续在此基础上迭代；本地未签名测试包和正式公开发行分别管理。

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
| 外观与设置 | Mayoi、Claude、Qoder、Matrix（代码雨），明暗与系统外观；图形设置及 Settings / Keyboard Shortcuts JSON；响应式底栏、缩进与行尾菜单 |

“已接入”表示源码中有对应实现，不代表所有平台实机或完整性能已通过。完整命令及边界见 [Mayoi 对照清单](docs/mayoi-parity.md)，操作保护和特殊条目限制见 [验收说明](docs/prototype-acceptance.md)。

## 当前验证进展

当前状态与下一步集中维护在[未完成清单](docs/remaining-work.md)，功能范围见[Mayoi映射](docs/mayoi-parity.md)，保护与限制见[验收说明](docs/prototype-acceptance.md)。不再在README中堆叠互相覆盖的历史“待完成”段落。

固定Windows主开发，先收敛本地可完成的发布工作，再集中进入Mac阶段；两平台分别完成发布门槛，见[交付计划](docs/next-milestone.md)。Windows新增[完整便携包制作与校验](docs/windows-distribution.md)，本地构件不等于公开发布。

核心工作流已经实现；距离首个正式可用版本，重点是稳定性结项、冻结候选包回归和公开分发准备，见[首发剩余工作](docs/first-usable-release.md)。[GPU与休眠恢复验证](docs/windows-gpu-resume.md)分别记录本应用资源计数、隔离原生恢复和真实系统睡眠，三者不混称通过。

2026-10-24已按用户选择准备[Windows本地测试候选](docs/windows-local-candidate.md)：未签名便携包，公开渠道稍后决定。完整解压约24.762MB，实际解压原生smoke、CLI及同源码本机签名更新/重启流程通过；当前普通包未配置公开自动更新，不将本地测试当作正式公开发布。

Windows 最新 GPU/恢复队列完成 17.2 分钟、60 次会话循环与 8 次隔离原生恢复，472 个 OS/GPU、104 个未强制 GC 的 Go 样本；退出后进程组归零、GPU 实例消失，源/兄弟/活动正文保护通过。静置仍有资源保留，不据此声明零泄漏。2026-10-24 用户完成真实 S0 休眠/唤醒，已核对系统事件及完整报告通过；无睡眠反向队列仍保持正确拒绝。多日使用继续待完成。

- Windows、Intel Mac完整原生smoke及实际签名更新/重启通过。Mac中文输入/保存撤销、顶部菜单和⌘P/⌘S/⌘⇧P已由用户确认；截图附件粘贴未测。
- 配置启动恢复批次完整应用432项：429通过、3跳过，809.728秒，精确用例集合及源码指纹保持。两项按需截图随后分别通过并查看；真实符号链接权限项仍缺验证。原431项及核心junction夹具首次失败/隔离复测继续保留在历史验证记录，不改写失败。
- Windows和Intel Mac各完成16性能入口/21场景/252样本覆盖。Mac SCM状态帧2.416ms对Mayoi0.868ms，范围无重叠；仍未达到全部性能目标。[Mac调用栈诊断](docs/macos-scm-profile.md)专项计时、四个CPU表及最终诊断PASS已返回，本地功能/验证继续推进。重复模型重建候选收益不足，未接入。
- [Windows原生启动](docs/windows-native-startup.md)已取得12次有效正文证明：MANA/Mayoi中位475.19/462.52ms，窗口发现107.05/91.95ms；范围与观察器开销分开记录。此为配置恢复改动前的会话创建修复快照，其他平台及物理输入/长期负载仍缺验证。
- 损坏agents.json现在只读降级，运行中被外部改坏也在保存前拒绝覆盖；修复后可Reload agent profiles，窗口与终端保持，见[故障恢复](docs/recovery.md)。已完成相关测试、四目标构建及Windows正常/损坏配置原生验证；配置启动恢复批次432项完整回归已通过（429通过/3跳过，截图补测）；随后运行中保护新增相关回归与原生验证通过，未冒充重跑全量。
- 后续恢复收尾修复agent保存覆盖已有agents.json.tmp的问题，新增真实进程异常退出后锁/端点接管及兄弟实例保护验证；相关模块/应用/构件回归、Windows普通原生smoke与当前源码实际签名更新重启通过。Mac同源A/B原2.0475385ms、候选2.145007ms，候选约+4.76%不采用，无需重测；保留原实现继续Windows收尾。
- 最新设置恢复修复：保存拒绝覆盖无法加载的原设置/布局，错误包含路径，保留原文件和当前设置；JSON语法合法但字段类型错误也受保护。完整settings19项、应用新2项及冻结源码全量434项（431通过/3跳过，902.972秒）通过，源码与用例集合保持。两截图随后通过并查看；构件/CLI13项、根vet、四目标构建、Windows普通原生smoke及真实签名更新重启通过，真实symlink权限仍缺。
- [Windows重复使用验证](docs/windows-use-validation.md)新增两会话12轮真实文件监听/外部保存，三项关闭重开/终端保护用例各五轮通过；既有固定ZIP也已完整解压、校验并运行原生smoke。新增PowerShell 7脚本可重复验证候选包。没有修改运行时代码；短测不等同多日真实使用或无泄漏证明。
- [Windows原生资源观察](docs/windows-resource-validation.md)补充同一进程的外部保存/CLI转发负载、停止负载后的资源采样、正文可读和退出清理检查；失败队列单独保留。真实ConPTY延迟启动/关闭回归重复10次通过。资源样本不替代多日项目使用、终端持续输出或GPU内存验证。
- [内存增长定位](docs/windows-memory-origin.md)确认外部刷新撤销历史中的整文复制保留；共享未变化文本块后，独立8文件/16,000次刷新控制的存活Go堆约63.4→2.54 MB，每文件1000步撤销保持。该控制使用强制GC，原生长队列另记，不代表产品总内存同比下降或全部增长已解决。
- [终端与会话资源验证](docs/windows-terminal-resources.md)增加真实持续输出、关闭重开和静置后的 heap/goroutine 观测；已复现并修复关闭后不再绘制时的原生输入对象释放缺口。较长应用队列与独立强制回收控制分开记录，不把缓存回落等同多日无泄漏。
- 正确加载会话的普通/诊断资源队列分别完成约36.1/26.5分钟，源与会话保护及退出清理通过；先前松散文件误用相对状态路径的范围已修正记录。另修复设置读取/保存冲突，并为Windows短暂rename占用加入带路径/正文复查的有限保存重试。最终完整应用434项：431通过/3跳过/零失败，根vet、四目标构建及Windows原生smoke通过；Mac/Linux新包仍只有交叉构建。
- 整体长期使用验证仍待完成；外部SSH、Apple Silicon/Linux设备及部分系统集成缺实测。公开更新服务与Apple签名公证尚未完成。

数据与失败记录见[本地验证](docs/validation-local-stage.md)、[Windows性能](docs/performance-current-cohort.md)、[Mac性能](docs/macos-performance-results.md)。早期版本与阶段结论保留在[开发历史](HISTORY.md)、来源及原始验证记录中。
## 平台与体积

最新完整分发如下（十进制 MB，含原生终端库、资源、说明及许可证）：

| 平台 | 架构 | 完整目录 | 已有证据 |
| --- | --- | ---: | --- |
| Windows | x64 | 24.762 MB | 最新便携ZIP完整解压含校验清单；实际解压smoke、CLI和本机更新重启回归通过 |
| macOS | Apple Silicon | 22.567 MB | 交叉构建及未签名 bundle；尚无实机结果 |
| macOS | Intel x64 | 24.496 MB | 此前.app用户实机smoke/正常open通过；本批新包仅交叉构建，未签名/公证 |
| Linux | x64 | 24.208 MB | 2026-10-24普通交叉构建；GUI 待实机验证 |

Windows为2026-10-24最新便携ZIP完整解压（24,762,213B，含校验清单），对应平铺构建24,758,626B、ZIP10,790,959B；Linux为同日完整平铺分发24,207,631B。Mac数字保留2026-10-23输入释放修正后的原构建范围，未冒充新包实机通过。约20 MB为优化目标，当前上限30 MB；系统Git、SSH、agent CLI和用户数据单独统计。macOS包尚未签名、公证，此前实机范围见[Intel Mac验证](docs/macos-intel-validation.md)。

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
