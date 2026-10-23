# Development history (archived)

Original README snapshot preserved on 2026-10-21. Status, sizes, tests and screenshots below belong to their historical source snapshots. See [README](README.md) for the current status; this archive is not a claim of complete parity.

---

# MANA Code

本地性能验证补齐了高亮、行diff和快速打开的72个核心算法样本，以及当前编辑帧/项目切换的108个样本。修正了高亮基准迁移后读取失效路径的问题，现与编辑帧使用同一份受版本控制、校验指纹的固定Mayoi源文件。相关测试及根go vet通过；高亮中位数接近参考、行diff本轮约慢2.5%，30标签空闲帧约慢0.6%，完整性能仍未宣布达标。继续本地开发，达到完整里程碑后再集中推送。

最新性能复核：12个新原生样本全部有效，双方都从1280×820/DPI96开始。MANA / Mayoi窗口检测中位数115 / 110 ms、UIA文档可读观察567 / 542 ms，仍略慢；GUI内存和后台CPU中位数较低。首次UIA失败队列保留，修订探针的队列单独记录，未宣布完整性能达标；已清点固定Mayoi的16个原始Benchmark入口，继续补齐完整覆盖和其他平台实机验证。

最新本地进展：原生新窗口已按固定Mayoi采用1280×820默认值和640×420下限；旧版960×700保持恢复，320×300旧窗口恢复为640×420，StateKey及恢复路径不变。底栏冻结源码417项完整回归为416通过、1项权限跳过、零失败；后续仅窗口选项一处源码变化，另有36项相关回归、真实恢复/几何检查、标准vet及Windows实际包原生smoke通过。完整分发Windows19.761 MB、macOS17.982 MB、Linux19.354 MB，后两平台仅交叉构建。正在按明确初始几何重新测原生性能，旧数据保留，完整功能/性能与其他平台实机未宣布完成；不逐功能推送或请求验收。

最新本地进展：已接入响应式底栏及原缩进/行尾格式菜单，支持缩进转换单步撤销、LF/CRLF-only自动保存和只读行号导航。图片底栏可适应视图，终端显示实际VT目录/网格；宏与传输控件按需换行并可独立取消。原生项目栏内窄窗、私有缓冲与隐藏视图保护有回归。候选24项、实际编辑核心58项及相关应用20项全部通过，标准vet与Windows实际包原生smoke通过，包含原有通知、自动diff、hunk/回滚、多窗口和真实本机SSH上传验证。完整分发Windows19.761 MB、macOS17.982 MB、Linux19.354 MB，后两平台仅交叉构建；本批完整应用/性能及其他平台实机仍须验证。继续本地推进，不逐功能推送或请求验收。

上一冻结的标题栏版本完整应用回归为407项中406通过、1项Windows符号链接权限跳过，零失败，枚举集合和运行前后源码指纹一致（1224.426秒）。该结果不包含后续底栏源码，不能作为当前全量或完整性能结论；底栏最终接入与验证见上文。

最新本地进展：已接入 Mayoi 隐藏式标题栏，窗口按钮与工作区顶栏共用空间，保留现有窗口尺寸和布局数据。Windows 实际分发原生测试确认系统弹出菜单、最大化/还原/最小化和关闭请求可用，原有通知、会话、自动 diff、hunk 与回滚保护检查通过。左右按钮预留和640像素窄窗有独立UI回归；相关回归及标准vet通过。完整分发 Windows 19.710 MB、macOS 17.932 MB、Linux 19.304 MB；后两平台仅交叉构建。MIT与来源记录已更新；本批没有重新证明完整性能，也不代表其他平台实机通过。继续本地开发，不推送GitHub。

此前核对：窗口创建路径独立分段诊断发现参考使用隐藏式标题栏和1280×820初始窗口，当时MANA为标准标题栏、1280×860。旧原生协议在文档加载后才统一客户区，因此启动观察也包含外观/初始几何差异，已补充说明，未删除旧数据或宣布达标。该诊断批次没有修改生产源码；后续隐藏标题栏的实际接入和验证见上文。

最新性能复核：12个独立进程、固定2000次操作的36个多标签样本中，1/10/30标签本轮中位数分别低于Mayoi约18.4%/14.8%/9.8%；旧200ms正差值和全部原始样本仍保留，暂不据几次测量认定完整等价。当前分发另做12次原生对照：窗口检测128 / 101 ms，文本检测550 / 581 ms（MANA / Mayoi），GUI内存及后台CPU中位数较低，但窗口观察点仍有差距。本轮没有修改生产代码，完整性能/其他平台实机门槛仍未完成；详见性能记录，不推送GitHub。

最新性能进展：按profile接入有固定容量的行坐标缓存，同产品前后12样本中大文件空闲帧中位数降低约30.8%，每帧分配中位数不变，但缓存有额外常驻开销。接入后另测108个跨产品样本，大文件空闲帧中位数低于Mayoi约7.8%，10/30标签空闲帧仍高3.2%/0.8%，完整性能门槛仍未通过。运行库708项（706通过、2平台跳过）、编辑器57项、相关应用51项、实际运行库/静态检查、三平台构建和Windows原生smoke通过；Windows完整分发约19.68 MB，其他平台仅交叉构建。数字与测量范围详见性能记录，继续本地开发、不推送GitHub。

最新本地进展：Keyboard Shortcuts 面板新增 **Open Keyboard Shortcuts (JSON)**，命令面板和 `workbench.action.openGlobalKeybindingsFile` 可打开真正的 JSONC 编辑标签；保留原修复面板。注释/尾逗号保留，保存热加载后快捷键可直接使用，无效规则继续保留最后有效映射。候选6项、相关40项、接入后偏好/退出保护9项、vet、三平台构建和Windows原生smoke通过；Windows完整分发约19.68 MB，macOS/Linux仅交叉构建。现有会话、SSH、diff、hunk和回滚保护继续保留，完整功能/性能验证尚未完成；不推送GitHub。

本地后续修复：退出只保存应用状态，避免把无效或外部修改的设置JSON覆盖为旧值；损坏状态文件继续保留。Inline blame开关在保存成功后才更新，并立即持久化，写入失败保留原选项。相关15项、设置包、实际3项、vet、三平台构建及Windows原生smoke通过；另有两次真实Windows窗口正常退出确认设置字节保留且进程正常清理。完整分发Windows约19.67 MB，macOS/Linux仅交叉构建，完整性能与其他平台实机仍未完成，继续本地开发。

最新本地进展：设置页新增 **Open Settings (JSON)**，命令面板和 `workbench.action.openSettingsJson` 也可打开真正的编辑标签；保存后自动应用设置，重新打开会优先找回已有窗口的未保存缓冲。原图形设置面板保留。新增4项、相关36项、接入后设置/显式文件打开8项及go vet通过；三平台构建和Windows原生smoke通过，Windows完整分发约19.67 MB，macOS/Linux仅交叉构建。本次6文件修改晚于此前397项全量回归，不能借用其全量结论；完整性能及其他平台实机仍待验证。继续本地开发，阶段完成后再集中推送。

本地开发进展：会话审阅的三种 diff 布局收进「Review layout」菜单；agent 启动栏精简为直接启动操作与配置/展开图标，悬停可查看命令。现有会话范围、hunk、自动刷新和回退保护沿用。10 项相关顶层测试、go vet 和 Windows 原生 smoke 通过，Windows 完整分发约 19.61 MB；macOS/Linux 仅交叉构建。未发布，完整平台与性能基线尚未验收。

后续已接入短段落排版缓存，原缓存预算、长行和输入法路径保留。缓存批次九场景108样本中，项目切换中位数低于固定参考约16%，三个空闲场景仍慢约0.6%～8.9%；这是 headless 诊断，整体性能尚未达标。该冻结源码完整应用回归387项完成，386通过、1项符号链接权限跳过、零失败。

再后续已接入完整系统菜单、Recent 与按活动窗口/项目分发，保留自定义快捷键、终端及 Vim 输入策略。33项相关回归、实际菜单测试、go vet 和 Windows 原生 smoke 通过，Win32 查询确认六组系统菜单已安装；Windows 完整分发约19.66 MB。macOS/Linux仅交叉构建，菜单批次未冒称重跑前批387项全量；未推送或触发Actions。

Windows 原生进程对照已补12次有效样本：同一Git仓库/文件、统一客户区和独立状态目录，实际UIA确认文本加载。MANA启动观察点仍慢于固定参考，内存及稳定后台CPU中位数较低，完整性能门槛仍未通过。启动分段诊断正在定位窗口出现前的同步仓库检查；完整数表、异常值和测量局限见[性能记录](docs/performance-local-stage.md)。本批只新增测量与记录，未改生产程序。

**一个面向 agent 编程的轻量代码编辑器。** 把看 diff、审阅代码、运行终端和照看多个项目放在一个窗口里，目标安装体积约 **20 MB**。

本地后续已把启动时同步 Git HEAD 能力检查移到窗口显示后：目录与保存别名仍先校验，检查期间 Files/Search 可用，新隔离会话等待结果；目录重定向、关闭窗口和较新检查均不会被迟到结果覆盖。相关28项、接入后6项、go vet 和 Windows 原生 smoke 通过，三平台分发构建成功。新12次原生对照的窗口检测中位数为 MANA 168 ms / Mayoi 100 ms、文本检测为639 / 549 ms，仍未达到完整性能基线；测量范围和失败探针记录见性能文档。Windows完整分发约19.67 MB；macOS/Linux仅交叉构建。本地阶段完成后再集中提交、推送。

再后续分段定位到首次启动日志约55 ms的主线程等待，已将该诊断输出限定为smoke模式，错误日志保留；新增测试、vet、三平台构建和Windows原生smoke通过。随后12次原生测量出现双方长尾，MANA窗口/文本检测中位数1.63 / 2.05秒，Mayoi0.19 / 0.74秒，不宣称加速。该批冻结源码的完整应用回归397项已完成：396通过、1项Windows符号链接权限跳过、零失败，源码指纹一致（1018.859秒）；此结果不覆盖之后的JSON设置候选。完整性能仍待解决。

分发包使用独立的[上手指南](docs/distribution-readme.md)，完整[验收与历史记录](docs/prototype-acceptance.md)保留在源码仓库中。

第一期以 [Mayoi](https://github.com/sorrycc/Mayoi) 为功能和实现基线，遵守其 **MIT 许可证**，优先复用已有代码与测试，再补齐跨平台体验。感谢 Mayoi 作者 chencheng（sorrycc）及上游贡献者。MANA Code 是独立维护的项目。

> 当前版本为 **0.42 开发构建**，已迁移 Mayoi 文件树、基础编辑、快速打开、全局搜索与替换、左右对照 diff、Open Changes 定位与返回、编辑器 Git 标记与 hunk、会话整文件、SCM 暂存/提交/提交并推送/撤销提交、Git Continue/Abort、行内 blame、源文件撤销、分支与网络同步、审阅评论与导航、Markdown 预览、基础 Vim、快捷键配置和 Remote SSH，保留会话、终端、提醒和自动 diff。第一期其他功能仍在继续迁移。来源、迁移基线与后续导入记录见 [UPSTREAM.md](UPSTREAM.md)。

**当前本地未发布源码** 已进一步接入实时缓冲 diff/懒读、混合标签与拖放、项目图标、Untitled/受保护 Save As、外部文件和 Loose files，以及同状态目录单实例交接、文件位置参数和 `--goto`，并接入 SCM 文件拖放、文件剪贴板/跨主机复制、独立 SSH 上传下载和远程项目中的本机文件共存。这些改动按用户要求留在本地，后续按实质阶段集中提交。验证证据与平台范围见 [本地阶段记录](docs/validation-local-stage.md)；尚未达到全部 Mayoi 功能与性能基线，CLI 安装入口已接入并完成隔离测试，实际系统安装授权流程、聚合项目栏完整交互与其他平台实机仍待验证或迁移；无目录终端已接入并在回归中。下文的版本说明与旧截图须与相应构建区分。

当前本地完整分发包：**Windows x64 19.610 MB、macOS arm64 17.877 MB、Linux x64 19.239 MB**，包含原生终端库、资源、说明和许可证。全部语法规则保留，以无损压缩减少体积；Windows 新包已通过原生 smoke，macOS/Linux 仍仅交叉构建。整体功能与性能基线继续验证，日常开发留在本地，按完整阶段集中更新 GitHub。

![MANA Code 紧凑项目栏与原生终端](docs/images/prototype-0.35-project-rail.png)

本地源码还支持 diff 标签独立换行：Alt+Z 或 “Wrap diff lines” 切换，左右与行内视图均可使用，切换和缩窗保留逻辑行位置。全局 Word Wrap 修改后，标签重新跟随全局设置；既有超长行预览限额仍适用。此项尚未包含在上面的 0.42 发布说明中。

未换行时，横向滚动范围随显示内容扩展，两侧代码同步移动，行号与左右分界保持固定；每行仍保留 Mayoi 相同的 2,000 字节显示预算。

Files 和搜索命中的单击使用每栏一个临时预览标签，斜体显示；继续浏览会替换，双击、Enter、Keep Open 或编辑后保留。文本/图片读取失败保留旧预览，布局保存预览标记。SCM 提交单击也使用该预览槽，左侧保留提交列表、右侧显示编辑标签/分栏；双击或 Enter 保留提交 diff，已有保留提交复用。

从 SCM diff 的 Open file 打开工作文件时，侧栏继续保留；已有未保存内容复用，历史提交和当前工作文件保持各自内容。

SCM 文件行与 Open All Changes 复用工作区的共享 Changes 标签，分别定位到对应文件的暂存/未暂存层；文件操作仍走现有保护与恢复流程。冲突行打开工作文件，历史提交继续使用独立标签。

SCM 分组可折叠，刷新保持展开状态；列表支持原生键盘浏览，Space 对选中的文件暂存/取消暂存，并沿用恢复与脏缓冲保护。

本地源码新增 SCM 的 View as tree（设置中为 SCM files as tree）：目录优先排序，连续单子目录合并显示，可独立折叠；偏好持久保存，目录展开状态在工作区本次运行内保留。文件仍打开共享 Changes，目录不会触发暂存。

SCM 文件支持 Shift 范围选择、Ctrl/⌘ 切换选择及 Ctrl/⌘ A 选择可见文件。Space、行内 +/− 和右键 Stage/Unstage Changes 对选择范围中同一 index 侧的文件批量操作；对未选中行操作只影响该行。刷新或折叠后清除不可见选择，批量操作保留原 index 恢复记录与会话/脏缓冲保护。

右键或行内 Discard Changes… 支持选中的工作文件/未跟踪文件整组确认；本机未跟踪文件进入废纸篓，SSH 未跟踪文件删除前保存恢复副本。Undo SCM file revert 可恢复整组，保留旧单文件记录兼容性。若文件、HEAD 或 index 改变则拒绝覆盖；冲突与子模块不进入批量丢弃。当前恢复预算为普通文件每个 16 MiB、整组原始与目标内容合计 32 MiB。

本地源码已接入 **Open Folder in New Window…**（Alt+Ctrl/⌘+O）：按 Project Tabs 设置加入同窗标签或创建独立窗口，共享设置、会话存储和恢复管理器；已打开的同一目录回到原窗口。关闭窗口只清理自身终端与监听，脏缓冲先确认；关闭后重开目录会重新绑定已保存会话。重启恢复各窗口的项目分组、活动项目/会话和独立 Loose files 布局，保留窗口几何标识；Windows 连续两次真实启动恢复通过。已接入现有项目窗口组的 ProjectTabs 聚合/拆分；旧项目组已在启动时按独立项目拆分，管理的 worktree 别名保留原会话归属；Next attention 支持跨项目和窗口跳转。聚合项目栏已支持滚动、拖动排序、目录投放、路径复制和受保护的关闭/关闭其他项目；快捷键覆盖、其他平台实机与完整性能审计仍在继续。

## 为什么做 MANA Code

当 agent 承担大部分代码修改后，开发者仍需要快速查看文件、判断改动、反馈问题，并知道哪个后台任务需要自己处理。MANA 希望让这些高频操作轻快、直接。

- 所有改动集中审阅，支持行内与左右对照，并在变更附近 stage 或 revert。
- Ghostty 核心终端，可放在底部面板或单独的 tab。
- 多仓库共用一个窗口，后台 agent 响铃时，对应项目和会话亮起。
- 快速打开、全局搜索、Markdown 预览、常用 Vim 和 Remote SSH。
- Windows、macOS 和 Linux 从项目初期进入构建与验证范围。

以上是第一期目标，具体完成情况如下。

## 当前已实现

| 能力 | 0.42 状态 |
| --- | --- |
| 原生桌面 UI | Go + MyGo，无 Electron、无 WebView |
| 会话隔离 | 每个会话使用独立 Git worktree |
| Ghostty 终端 | 会话 agent 与工作区多 shell、面板切换、锁栏移动、独立关闭、展开/收起；编辑区多终端标签和关闭重开；启动位置恢复，手动重启 shell |
| 终端剪贴板 | 原生截图粘贴协议、读取允许/拒绝、粘贴状态；SSH 本地文件/PNG 上传后粘贴远端路径，可取消 |
| 快捷键配置 | JSONC、多段组合键、布尔 when、覆盖/移除默认键、已接入命令及 VS Code 别名、type 参数与外部热加载 |
| 一键启动 agent | Claude Code、Codex、自定义命令；保存配置和会话选择 |
| 后台提醒 | bell / OSC 通知点亮项目和会话，手动标记已处理 |
| 会话 diff | 行内与左右对照只读视图，展示相对会话起点的改动 |
| 自动刷新 | 文件事件触发，合并连续写入，后台会话也会更新 |
| 文件树与快速打开 | Mayoi 懒加载树、Git 文件索引和 fuzzy；Ctrl/⌘ P，:行:列跳转 |
| 基础编辑 | 多文件、行号、高亮、缩进、补括号、撤销/重做、保存；工作区独立缓冲 |
| 文本分栏 | 最多八栏、独立标签/光标/滚动，共享文件内容与撤销、拖动调宽、切栏/移动标签，最后脏视图关闭保护 |
| Markdown 预览 | 原生左右分栏，实时跟随未保存缓冲，支持 GFM 与本地图片 |
| 图片查看 | PNG/JPEG/GIF/WebP/BMP 标签、缩放/拖动、透明棋盘格、磁盘跟随、SSH 读取，有文件/像素限额 |
| 基础 Vim | 默认关闭，编辑栏开关；文档独立模式、共享系统剪贴板，偏好持久化 |
| 全局搜索 | Ctrl/⌘ Shift F；大小写、整词、正则、include/exclude；包含当前工作区脏缓冲 |
| 全局替换 | Ctrl/⌘ Shift H；单条/单文件/全部、确认与预览、共享缓冲一次撤销、闭合文件冲突检查保存与 SSH |
| 左右 diff | 行对齐、词级强调、折叠/跳转；随可用宽度和字号自动布局，字体/行高偏好生效 |
| 外部修改保护 | 干净文件自动刷新；脏缓冲冲突提示与保存校验；退出和回滚保护 |
| Hunk 操作 | 未暂存 hunk 可 Stage / Revert；已暂存 hunk 可 Unstage；行内与左右视图共用 |
| 编辑器 Git 变更 | HEAD 对当前缓冲的行旁标记、Show Change、Alt F5 前后导航、缓冲 Revert/Undo、未保存缓冲 Stage 与组合确认 |
| 会话整文件操作 | Stage / Unstage / Revert file，Stage / Unstage all；新增、删除、二进制、EOF 换行与恢复点 |
| 源目录 SCM 暂存 | 单文件/当前目录批量 Stage / Unstage；独立 Undo SCM index，保留后续工作文件修改 |
| 源文件撤销 | 已在 index 的普通文件可预览、确认恢复 index 版本；独立恢复记录与 Undo，保留暂存内容 |
| 审阅评论 | 编辑器行旁标记、diff 行内卡片与范围摘录、前后导航、分工作区持久化、编辑/删除/恢复、复制与终端草稿 |
| Git 提交 | 多行草稿、Commit / Commit & Push / Amend / Undo last commit，Ctrl/⌘ Enter；范围提示、索引锁与恢复记录 |
| Git 操作 | merge/rebase/cherry-pick/revert 的 Continue / Abort；冲突暂存、全仓库确认与手工恢复记录 |
| 行内 blame | 光标停留后显示最后作者、时间、提交说明；包含未保存缓冲、分栏与 SSH，支持设置/命令开关 |
| 分支与同步 | 模糊选择/创建分支、Fetch、仅快进 Pull、当前分支 Push；受管会话保持 detached |
| 操作保护 | 停止 agent、脏缓冲拒绝、HEAD/index/文件校验、Git index 锁、恢复检查点 |
| Remote SSH | 系统 OpenSSH、配置别名、远程文件/终端/隔离会话、自动 diff、断线提醒与重连 |
| 主题与设置 | Mayoi/Claude/Qoder 明暗与 Matrix，实时应用并持久化，JSON 热加载 |
| 整组回退 | 预览、检查点、版本校验和撤销回退 |

主题、基础设置、文档查找替换、命令面板和符号跳转已接入；其余基线能力持续迁移。完整对照见 [Mayoi 清单](docs/mayoi-parity.md)，尚未宣称全部功能和性能对齐。

## 连续迁移进展

按完整 Mayoi 基线持续推进，不等待逐版本验收。来源固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`（MIT）。阶段期间只在本地开发、测试并维护来源记录，完成实质阶段后集中提交和推送；GitHub Actions 手动按需运行。

当前本地源码已补齐 **Connect to Host / Open Remote Folder** 目录选择器，以及 **Reveal Active File** 菜单、命令面板和快捷键入口；保留 **Connect via SSH URL**。目录别名、私有缓冲与取消连接保护已接入。基础候选完整应用回归359项（356通过/3跳过），此后新功能60项相关回归、正式源码12项定向和Windows原生smoke通过。测试范围、失败记录和来源见[本地阶段记录](docs/validation-local-stage.md)。

**仍未完成**：完整性能对照、macOS/Linux实机和系统GUI/IME等检查；一次早期移动标签保存失败尚未确定原因，后续重复及完整回归均未复现。以下版本段落是历史记录，不代表最新候选的全部状态。

SCM 周期刷新已复用未变化的状态与列表投影，同时保留独立正文刷新信号，避免 agent 在同一文件继续修改时 diff 或评论锚点漏刷。相关 73 项回归与 `go vet` 通过；实际源码的定向测试和五项 SCM/评论基准夹具通过。单迭代夹具检查用于确认工作负载与渲染有效，不代表性能已与 Mayoi 对齐。

首轮五项 SCM/评论性能对照已完成四批、60 条有效样本，发现相同状态刷新仍有额外的文件清单重建开销。清单复用已接入本地源码：相同状态下保留清单，独立刷新正文；新增文件和私有缓冲集合变化仍重建，保留评论锚点与慢读取保护。75 项相关回归、实际源码定向测试、`go vet`、三平台构建及 Windows 原生 smoke 通过。同一 MANA UI 的前后四批、12 条有效状态刷新样本中，耗时中位数约 1.19 → 0.82 ms，每次操作分配量约 1.88 MB → 39 KB；这是局部 headless 基准，不是进程总内存或全部性能结论。原始范围和限制见[性能记录](docs/performance-local-stage.md)，完整性能门槛与 macOS/Linux 实机继续验证。

子模块提交指针预览已接入本地源码：staged、working 和历史比较显示提交指针，子仓库脏状态显示 `-dirty`。完整 Git 模块、78 项相关应用回归、实际源码定向、`go vet`、三平台构建及 Windows 原生 smoke 通过；本地 UI、真实 loopback SSH 读取与 Windows 目录改向保护另有定向验证。子模块暂存/取消暂存、打开文件夹入口与符号链接条目仍需继续迁移；子模块 Discard 按 Mayoi 基线保持关闭。

子模块暂存/取消暂存、菜单与 diff 头部的打开文件夹入口已接入本地源码。完整 sourcecontrol 模块为 44 通过/2 项平台或权限跳过，98 项应用组合回归全部通过；实际源码定向、`go vet`、五项夹具、三平台构建及 Windows 原生 smoke 通过。本地/真实 SSH 的 index 恢复、目录改向拒绝、菜单/历史头部/私有缓冲/连接/过期拥有者有定向证据。暂存只发布父 index，保留子 HEAD、index、工作文件及现有会话保护。符号链接条目、完整性能及其他平台实机仍在迁移和验证。

## 0.42 文件与 Diff 往返

在文件中执行命令面板 Open Changes，当前本地源码会直接打开编辑区 Changes 标签并滚到该文件；复用未锁栏中的 Changes，保留锁定参考列。同一文件同时 staged/unstaged 时优先 unstaged。在 diff 选中一行后再次执行，返回文件对应位置并保留未保存缓冲。没有改动时显示提示，普通非 Git 目录会报告错误。SCM 的 Review all changes 和 Keep diff in editor 入口仍保留。

0.42 发布包读取已保存 Git 快照，验证见 [0.42 记录](docs/validation-0.42.md)。本地未发布阶段已接入未保存缓冲实时 diff、目标/近视口按需读取及历史提交按需读取；历史侧固定 Git 对象，不随工作树编辑变化。全量 Go 测试、vet、新 Windows 包原生 smoke 与三平台构建已通过，Windows 完整包约 19.985 MB；macOS/Linux 仅交叉构建。独立 diff 标签与完整性能对照仍继续推进。本地验证及限制见 [阶段记录](docs/validation-local-stage.md)。

随后本地源码增加独立 diff 标签：在 SCM 选择改动或提交后点击 **Keep diff in editor**，可同时保留工作树与多个历史提交，分别切换布局、跨栏移动、关闭重开并恢复布局元数据；评论绑定各自的提交。该批完整应用回归通过，Windows 包约 20.018 MB。最新本地源码进一步接入默认 Open Changes、diff Split Right 和文件/行/像素位置恢复；组合回归、真实 SSH、vet、三平台构建及最终 Windows 原生 smoke 通过，当前 Windows 完整包约 **20.031 MB**，macOS/Linux 仅交叉构建。完整跨类型拖放/任意排序及性能对照仍继续迁移。本批范围与证据见同一阶段记录。

## 0.41 编辑器变更标记与 Hunk

编辑时会在行号旁标出相对 HEAD 的新增、修改与删除，包括未保存的文字。点击标记或执行 Show Change 展开旧行；Alt F5 / Shift Alt F5 循环跳转。浮层中的 Revert Change (buffer) 只编辑当前共享缓冲，可一次 Undo，保存及自动保存继续遵循已有保护。

Stage Change 可直接暂存所选缓冲 hunk，磁盘内容保持。先停止同仓库终端、保存其他缓冲并等待文件 IO；相邻独立 index 修改会保留，无法精确拆分的组合改动先显示“当前 index → 提议 index”，取消不写入，确认后保存原始 index 恢复点。Undo SCM index 继续要求保存缓冲。当前支持 index 中常规 UTF-8 文本；其他文件类型和 index 形态继续迁移。

来源、范围与验证见 [0.41 记录](docs/validation-0.41.md)。

![编辑器变更浮层](docs/images/prototype-0.41-editor-change.png)

![组合暂存前的内容确认](docs/images/prototype-0.41-combined-stage.png)

## 0.40 行内 Blame

文本编辑器中光标停留约 350 ms 后，行尾以淡色显示作者、时间和提交说明。Git 在后台读取当前缓冲，未提交的新行不显示归属；换行模式或评论范围内隐藏行尾提示，沿用 Mayoi 的显示规则。Settings 的 Inline blame 或命令面板 Inline Blame 可切换，偏好保存在现有 settings.json。

每个工作区最多一个读取任务，快速切行合并后续请求，关闭/重命名、版本变化、设置关闭和 SSH 状态变化会使旧结果失效。Git 操作后的仓库刷新及 Refresh Source Control 会更新缓存。来源和验证见 [0.40 记录](docs/validation-0.40.md)。

![行内 blame 原生测试视图](docs/images/prototype-0.40-inline-blame.png)

## 0.39 Continue / Abort

Source Control 检测 merge、rebase、cherry-pick 或 revert 后，显示 Continue / Abort。先保存整个仓库的缓冲、停止所属终端，解决冲突并暂存，再继续；非 rebase 可填写提交说明，留空使用 Git 的说明。再次冲突会保留暂停状态。

Abort 必须确认；从子目录继续也先披露整个仓库范围。操作前保存 HEAD、原始 index、相关 Git 操作元数据及当前修改的恢复记录，并在执行前重新检查。恢复记录供手工恢复，不提供此类操作的一键撤销。拒绝受管 agent 会话、外部 index.lock、过期预览、无法安全记录的非普通修改文件及超限记录；保留其他会话和新草稿。详见 [0.39 验证记录](docs/validation-0.39.md)。

![Git 操作与仓库范围确认，960×800 原生测试视图](docs/images/prototype-0.39-git-operation.png)

## 0.38 Commit & Push

Source Control 或命令面板选择 **Commit & Push**，先完成已有提交与恢复记录，再推送同一仓库中的本次提交。没有暂存内容时可选择 **Stage all, commit & push**；目录外已暂存内容仍先披露确认。取消或提交失败均不会继续推送。

首次推送设置 upstream，支持自定义 fetch tracking。操作绑定原仓库和提交对象，切换项目不会改变目标；推送失败保留本地提交、新草稿与恢复记录，不自动重做提交或 force push。detached agent 会话仍可普通 Commit，组合推送需回源目录的分支执行。见 [0.38 验证记录](docs/validation-0.38.md)。

## 0.37 全局替换

Ctrl/⌘ Shift H 或命令面板 **Replace in Files** 打开搜索替换；编辑器选中的单行文字可带入查询。支持正则捕获、字面量 `$`、大小写、整词及 include/exclude。结果显示删除线和替换预览，可替换一条匹配、一个文件或全部结果，确认框显示本次范围和写入影响。

打开文件保留为未保存缓冲，每个文件一次撤销；未打开文件立即保存，保留 CRLF 与权限，编辑器撤销不覆盖这些磁盘写入。外部修改或过期搜索拒绝，部分文件失败会报告结果。其他重叠工作区的缓冲和运行中的终端继续受保护；Remote SSH 使用同一冲突检查。见 [0.37 验证记录](docs/validation-0.37.md)。

![窄窗口中的全局替换确认与预览](docs/images/prototype-0.37-workspace-replace.png)

## 0.36 关闭文件夹与项目

命令面板提供 **Close Folder** 和 **Close Project**。前者关闭当前源目录或会话工作区；后者移除整个逻辑项目，并停止它所属的终端与 diff 监控。存在未保存文件或运行中终端时，可取消、保存后关闭或明确丢弃后关闭。保存冲突或状态文件损坏时保持打开。

布局保留，worktree、checkpoint 和会话记录保留。其他项目与共享 SSH 连接继续可用；独立打开为项目的 worktree 保留自己的缓冲和 shell。重开恢复布局与监控，不自动运行 agent。关闭中的进程在真实退出前继续阻止回滚/索引操作。关闭最后项目后回到欢迎页，重启也保持该状态。见 [0.36 验证记录](docs/validation-0.36.md)。

## 0.35 紧凑项目导航

Compact Project Tabs 或 Settings 的同名选项切换 48px 项目栏与展开导航。项目和会话可直接选择，数字保留后台提醒，白点表示未保存；＋ 展开创建会话，项目标签可拖动排序并保存。新配置默认紧凑，已有配置可主动切换。恢复本地目录先后台校验，远程标签不会自动连接。

文件工具栏改用短项目名和带提示的小图标，保留操作与快捷键；运行中 agent 的启动区收敛成一行。修复普通仓库终端最大化/关闭后的返回焦点，以及栏内 agent Expand 丢失可见终端；关闭中的进程在真实退出前继续阻止回滚和索引操作。见 [0.35 验证记录](docs/validation-0.35.md)。

## 0.34 编辑区多终端与关闭重开

New Terminal in Editor Area 在当前栏创建独立 shell 标签，同栏可切换多个终端；Ctrl＋Tab 在文本和终端之间切换。Move Terminal to Editor Area or Panel 和相邻栏移动保留原进程，关闭单个 shell 保留其他终端。Ctrl/⌘ Shift T 重开关闭的编辑区 shell，启动新的默认 shell，不复活旧进程/命令/输出。重启恢复编辑区 shell 的位置和选择，点 Start shell 启动。

审阅评论可发送到当前选中的同目录 shell，仍是无 Enter 的 bracketed draft；目标退出或换代时复制并保留评论。后台 shell 提醒只计算一次，处理后所属会话不会留下重复亮点。完整拖放、任意跨类型标签排序、面板 shell 恢复和自动恢复进程仍在迁移。见 [0.34 验证记录](docs/validation-0.34.md)。

## 0.33 独立工作区终端

命令面板 New Terminal 或 Ctrl＋反引号可为普通仓库创建 shell，面板 New terminal 继续增加；每个工作区最多 16 个。可选择、移入锁栏、独立关闭，现有 agent 会话保留。键绑定、宏和 SSH 粘贴绑定具体终端；运行中的 shell 也阻止重叠目录的回滚和索引操作。shell 重启恢复、关闭历史和完整混合标签仍在迁移。见 [0.33 验证记录](docs/validation-0.33.md)。

## 0.32 会话终端右侧锁栏

面板的 Move to locked right 或同名命令把现有会话终端放到右侧锁栏，与代码并排；Move terminal to panel 返回。移动复用同一 Ghostty 终端和进程，不重新启动 agent。锁栏避让新文件打开，位置随布局保存；重启后等待你主动启动 agent。完整多终端/拖放和其他跨类型标签继续迁移。见 [0.32 验证记录](docs/validation-0.32.md)。

![代码与现有会话终端并排](docs/images/prototype-0.32-terminal-column.png)

## 0.31 文件与搜索侧栏

Ctrl/⌘ B 隐藏或显示文件侧栏，给编辑和审阅更多宽度；拖动边缘调宽，聚焦分隔条后也可用左右键调整。Sidebar on Right 命令或设置项可移到右侧。宽度和隐藏状态按工作区保存，移动不关闭共享缓冲或终端；全局键让位于聚焦 Vim 编辑器的控制键。坏状态和不可用旧标签仍保留。见 [0.31 验证记录](docs/validation-0.31.md)。

![文件侧栏移到右侧](docs/images/prototype-0.31-sidebar-right.png)

## 0.30 重开关闭标签

Ctrl/⌘ Shift T 重开最后关闭的文本或图片，恢复原栏、标签位置、光标及预览。仍在其他栏打开的文件共用原缓冲和撤销历史；未保存修改不被磁盘覆盖。确认丢弃的正文只从磁盘重开，取消关闭不进入历史。每个工作区记录最近 30 个关闭标签；读取在后台进行，新打开或切换工作区会使旧结果失效。见 [0.30 验证记录](docs/validation-0.30.md)。

## 0.29 锁栏与标签换行

Split Right 后可 Lock column 固定参考栏，新文件从工作栏打开；空锁栏继续保留，Unlock column 解除。锁定不影响编辑和保存，状态随布局恢复。Alt＋Z 切换当前文本标签换行；其他视图保持独立，全局 Word Wrap 变化后全部重新跟随设置。见 [0.29 验证记录](docs/validation-0.29.md)。

![工作栏与锁定参考栏](docs/images/prototype-0.29-locked-column.png)

## 0.28 文件布局恢复

重启后恢复文本分栏、栏宽、当前标签、每个视图的光标/滚动、图片标签、Markdown/SVG 预览和展开目录。同一文件跨栏共用缓冲，布局只保存路径与视图信息，不保存未保存正文；已有评论和面板设置继续保留。读取在后台，可取消；全部文件不可用时保留旧布局并提供重试，坏状态文件拒绝覆盖。完整终端/diff 跨类型布局仍在迁移。见 [0.28 验证记录](docs/validation-0.28.md)。

## 0.27 编辑器文本分栏

Split Right（Ctrl/⌘＋反斜线）复用同一文件缓冲创建右侧视图，各栏有独立标签、光标和滚动位置，共用内容、撤销历史与保存/冲突状态。可拖动栏间边界，Focus Next/Previous Column 切换焦点，Move Editor to Next/Previous Column 移动标签；目标已有同一文件时保留目标视图。

关闭仍有其他视图的脏标签不会丢失缓冲；最后一个脏视图关闭前仍需确认。异步打开绑定发起请求的栏，切换焦点不会让结果落入别栏。当前最多八个文本栏；图片使用现有完整查看区，完整跨类型标签、拖放和重启布局恢复继续迁移。结果见 [0.27 验证记录](docs/validation-0.27.md)。

![共享文档的独立编辑器分栏](docs/images/prototype-0.27-editor-columns.png)

## 0.26 SVG 实时预览

打开 SVG 后勾选 SVG preview，或运行 Toggle Preview（Ctrl/⌘ Shift V），显示源代码和原生矢量预览。预览跟随未保存内容，250 ms 去抖、后台解析；无效输入保留上一张有效图片并显示错误。可 Fit、缩放和拖动，预览开启时缩放命令作用于 SVG；关闭预览不修改文件。

预览最多解析 2 MiB，尺寸必须为有限正数，保留小数。沿用 MyGo 的路径、基本形状、分组、渐变和遮罩等能力；文本、嵌入图片、pattern/marker/filter 不是该原生渲染器支持范围。命令宏会等待 SVG 解析再继续缩放；完整标签布局持久化仍待迁移。见 [0.26 验证记录](docs/validation-0.26.md)。

![SVG 源代码与矢量预览](docs/images/prototype-0.26-svg-preview.png)

## 0.25 原生图片预览

PNG/JPEG/GIF/WebP/BMP 打开为图片标签，支持透明背景、拟合、分级缩放、Ctrl/⌘ 滚轮缩放与拖动；缩放命令作用于图片。文本与图片可用 Ctrl＋Tab 切换，Close Tab 关闭当前图片。磁盘更新、重命名及删除跟随已有文件操作，读取失败保留上一张成功图片和错误提示。

读取/解码在后台，每工作区最多两个任务；单文件 32 MiB、每边 8,192 像素、合计 16 百万像素，超限拒绝。非活动图片的 CPU 解码缓存按工作区限制为 128 MiB，保留标签并在再次打开时加载。只读取当前工作区普通文件，支持已有 SSH VFS；SVG 预览和超限图片的渐进显示仍待迁移。见 [0.25 验证记录](docs/validation-0.25.md)。

![原生图片查看器](docs/images/prototype-0.25-image-viewer.png)

## 0.24 终端面板布局

终端上边缘可拖动调整高度，聚焦分隔条后用上下键微调；Hide / Show 隐藏或恢复，Maximize / Restore 在编辑区与底部之间切换，Ctrl＋反引号切换显示。高度和隐藏状态按工作区写入 state.json，保留已有评论；隐藏不关闭进程或清除缓冲。完整多终端标签/分栏继续迁移。

保存文件后主动请求对应会话 diff，减少对系统文件事件的依赖。复制评论区分用户修改与后台行号重新定位，后者不会再打断复制。见 [0.24 验证记录](docs/validation-0.24.md)。

![可调整的终端面板](docs/images/prototype-0.24-terminal-panel.png)

## 0.23 串行命令宏与参数动作

`runCommands` 支持字符串命令、带 args 的命令和嵌套步骤。打开、保存及 Git 刷新完成后才执行下一步；错误、取消确认、工作区切换或终端进程变化会停止后续操作。状态栏可 Cancel；已经完成的步骤保留，宏本身不是回滚事务。

`vscode.open` 支持当前工作区内的路径和本地 file URI；`explorer.newFile/newFolder` 使用所选目录，rename/delete 沿用原有确认和脏缓冲保护。任意工作区外文件仍待开放。每层最多 256 步，总预算 1,024 步。示例：

```jsonc
{ "key": "ctrl+. g s", "command": "runCommands", "when": "editorTextFocus",
  "args": { "commands": ["sel.sortAsc", "file.save", "git.stageAll"] } }
```

该示例会暂存当前工作区的全部改动。测试与边界见 [0.23 验证记录](docs/validation-0.23.md)。

## 0.22 快捷键配置与焦点路由

- Settings → Keyboard shortcuts，或命令面板 Open Keyboard Shortcuts 打开 JSONC 面板；Apply keybindings 原子保存到设置旁的 keybindings.json。注释和尾逗号保留，配置面板使用原生编辑键，避免自定义字符键妨碍修改规则。
- 支持多段组合键和 `when` 布尔条件，如 `editorTextFocus`、`textInputFocus`、`terminalFocus`、`filesExplorerFocus`、`editorHasSelection`、`editorReadonly`、`isMac/isWindows/isLinux`。未完成的组合键显示等待提示，错误续键丢弃后正常输入恢复。
- 命令使用当前已接入的 MANA/Mayoi ID 或支持的 VS Code 别名；`-command` 移除默认快捷键，后面的规则优先。`type` 的 `args.text` 可插入编辑器选区或发送给当前终端。完整 runCommands 宏、通用 vscode.open/文件参数动作继续迁移。
- 编辑器、搜索/快速打开等输入框、文件树、diff 和 Ghostty 终端分别路由；组合键不会输入正文、查询或 PTY。排队的编辑不跨文档/项目，终端命令不跨进程 generation，文件/Git 锁仍优先。
- 外部保存自动热加载；坏规则保留上一份有效配置，Apply 前发现外部修改时要求先 Reload。见 [0.22 验证记录](docs/validation-0.22.md)。

```jsonc
[
  { "key": "ctrl+k s", "command": "file.save", "when": "editorTextFocus" },
  { "key": "ctrl+. r", "command": "review.open" },
]
```

![快捷键 JSONC 配置面板](docs/images/prototype-0.22-keybindings.png)

## 0.21 终端剪贴板与远程截图

- 本地终端沿用 Ghostty 的截图粘贴协议：支持 bracketed paste 的程序收到空粘贴触发，读取粘贴事件的程序可请求图片数据。实际 VT 回归确认不附加 Enter；尚未用付费 agent 做图片实机测试。
- SSH 终端粘贴本机文件/文件夹或纯 PNG 时，后台上传到远端临时目录，再粘贴正确引用的远端路径。状态栏显示上传进度并可取消；纯文本粘贴照常。剪贴板 PNG 上限 32 MiB，原始文件与文件名保留。
- 完成时核对原会话、terminal 指针、进程 generation 和 bracketed-paste 模式；目标变化或取消不发送路径。程序退出、重启或断线会取消待处理上传。上传不会修改项目文件；远端临时文件留给程序读取及系统清理。
- 程序主动读取剪贴板时，Ghostty 显示原生 Allow / Deny 提示。实际 OSC 52 测试确认选择前不回传内容，拒绝与允许分别生效。详见 [0.21 验证记录](docs/validation-0.21.md)。

## 0.20 分发体积优化

- 正式分发始终附带 SHA-256 校验的 Ghostty 原生库，使用 `mana_bundled` 构建配置，缺库时提示恢复分发文件。移除正式程序中的开发期自动下载代码，Windows 可执行文件减少约 1.87 MB，UI 编译内联保持开启。
- 完整分发含原生库、说明与许可证：Windows x64 **19.109 MB**、macOS arm64 **17.643 MB**、Linux x64 **18.797 MB**；后两项为交叉构建，Windows 原生 smoke 通过。
- 默认 `go run` / `go test` 保留原上游开发路径；正式构建脚本与 CI 使用随包模式。显式原生库路径、资源目录、程序旁和缓存查找顺序保留。来源、完整许可证和运行说明仍随包提供。
- 这批是体积专项，终端多标签、快捷键配置和其他基线缺口继续迁移。见 [0.20 验证记录](docs/validation-0.20.md)。

## 0.19 行内审阅与评论导航

- 评论显示在对应 diff 行下方，折叠上下文中的评论仍可见；找不到原文的评论保留引用并标记 outdated。Staged、Unstaged、会话起点和历史提交分别定位，不跨版本显示。
- 编辑器行号旁的评论标记会跟随未保存文本移动，点击即可编辑；Review comments 的 Previous / Next 跨文件跳转，历史或删除侧评论打开对应比较，只展开目标所在上下文。
- 点击 diff 行旁选择控件，Shift 点击扩展范围；聚焦后 Shift＋方向键也可扩展，Ctrl/⌘ C 复制摘录，C 添加评论。右键菜单保留文本复制，并提供 Add Review Comment / Copy Code Excerpt。摘录保留增删标记，跨文件范围按光标所在文件生成。
- 评论重新定位在后台使用不可变快照，过期结果不覆盖新编辑。重复文本夹具的慢路径由约 92 ms 降至 0.22 ms；这是本项目局部前后对比。见 [0.19 验证记录](docs/validation-0.19.md)。

![对应版本的 diff 行内评论](docs/images/prototype-0.19-inline.png)

## 0.18 审阅评论基础

- 编辑器 Comment 按选区/光标行创建评论；diff 文本右键 Add Review Comment。Review comments 管理、编辑、删除、清空与恢复，按源目录/隔离会话分别持久化；清空最近项目不删除未发送评论。
- Copy review comments 带文件、行号、代码片段和意见，重新定位变化后的文本，找不到时保留原片段并标记 outdated。磁盘/SSH 读取在后台完成，保留未保存缓冲。
- Paste review to terminal 只对应同一隔离会话的存活终端，检查进程 generation；程序须启用 bracketed paste，不附加 Enter。不能接受时复制并保留评论。实际 Ghostty VT/内存连接测试不启动 shell 或模型。
- 0.18 建立基础流程，0.19 增加行内卡片、diff 范围摘录和前后导航。见 [0.18 验证记录](docs/validation-0.18.md)。

![按工作区保存和复制审阅评论](docs/images/prototype-0.18-review.png)

## 0.17 源文件撤销与 Git 操作状态保护

- SCM 未暂存文件可 Revert SCM file，确认后恢复 index 版本，已暂存内容保留；Undo SCM file revert 恢复之前的字节/文件缺失状态。二进制、CRLF、删除和字面路径沿用 Git checkout filters，16 MiB/文件恢复上限，尚不包含未跟踪文件删除与批量 discard。
- 文件、HEAD、分支、index 改变、外部锁、检查点失败或损坏恢复记录都会拒绝相应写入；后续编辑不被 Undo 覆盖。SSH 使用同一保护与 token 所有权清理。
- 修复已复现的操作元数据缺口：冲突解决并暂存但 merge 尚未完成时，整组回退/hunk 不再忽略 MERGE_HEAD；预览后才开始操作也会拒绝。rebase、cherry-pick、revert、sequencer、bisect 等状态同样保护，读取失败不当成空闲，保留只读审阅。完整冲突流程继续迁移。见 [0.17 验证记录](docs/validation-0.17.md)。

![源文件撤销的明确确认与恢复提示](docs/images/prototype-0.17-discard.png)

## 0.16 审阅布局与并行刷新

- Automatic diff layout 按实际审阅区域与字号判断布局，窄窗口用行内排列同时看到删除/新增；仍可明确选择左右或行内。编辑字体、字号、字重、OpenType 与行高也应用到 diff。
- 会话 diff 的只读刷新改用共享读锁，hunk 和回滚继续独占。在同机真实双 worktree 基准中，一对并发读取由约 1.48–1.53 秒降至 0.79–0.81 秒；这项局部改善不代表完整性能对齐。
- 新增窗口缩放、字体变化、手动布局保留和并发回退隔离测试。见 [0.16 验证记录](docs/validation-0.16.md)。

![窄窗口按字号显示行内审阅](docs/images/prototype-0.16-review.png)

## 0.15 分支与网络同步

- SCM 的 Branches 显示本地与远端分支，支持模糊选择、Enter 切换和输入新名称创建；显示整个仓库范围，检查兄弟目录中的未保存/打开中缓冲。受管 agent 会话保持 detached HEAD。
- Fetch 不修改工作文件；Pull 仅快进且保留冲突的本地修改与被忽略文件；Push 明确当前分支，避免用户配置 matching 时顺带推送其他分支。认证沿用系统 Git/SSH 配置。
- 分支与 Pull 前记录 HEAD/index 供故障排查；不提供无条件强制切换、强推或自动覆盖。完整冲突和更多历史操作继续迁移。见 [0.15 验证记录](docs/validation-0.15.md)。

![分支模糊选择与创建](docs/images/prototype-0.15-branches.png)

## 0.14 提交、amend 与撤销提交

- SCM 提交栏和命令面板接入提交、amend、撤销最近提交；草稿按工作区保留。没有暂存内容时先选择 Stage all & commit，只暂存打开目录；整个 index 中的目录外路径会先披露，可打开仓库审阅、确认或取消。
- 保留原生 Git hooks/签名配置，使用替代 index、独占锁和提交前恢复记录。撤销提交保留 index 与工作文件；首次提交回到 unborn 分支，浅克隆缺失父提交时拒绝，过期 HEAD/index/分支和外部锁拒绝。
- 受管会话保持 detached HEAD，原整组回退/恢复仍可用；运行中 agent 的子目录也受操作保护。远端路径边界在 Windows 客户端上严格区分 POSIX 大小写。更多历史、分支、网络同步、源目录 discard 和冲突交互继续迁移。见 [0.14 验证记录](docs/validation-0.14.md)。

![提交暂存区时明确披露目录外范围](docs/images/prototype-0.14-commit.png)

## 0.13 源目录 SCM 暂存与恢复

- Source Control 接入单文件与当前目录范围的批量暂存/取消暂存，命令面板可操作当前源文件；源码目录不需要创建 agent 会话。
- 独立 Undo SCM index 保存原始 index，保留后续工作文件内容；HEAD、分支或 index 另有变化则拒绝自动恢复。沿用 Git 索引锁、字面路径、过期检查与发布前恢复点，外部锁保持不变。
- 以流式 Git hash 核对保存内容，支持超过文本预览预算的二进制文件；重叠项目中的同一路径缓冲一起检查和锁定。原会话 hunk、整文件和整组回退保持原入口；提交、分支、源目录 discard 与完整冲突交互继续迁移。见 [0.13 验证记录](docs/validation-0.13.md)。

## 0.12 整文件与批量暂存

- 隔离会话的文件标题提供 Stage file / Unstage file / Revert file，暂存/未暂存工具栏提供批量操作；命令面板可暂存当前文件或整个会话。
- 新增、删除、二进制内容与 EOF 换行变化沿用同一个索引锁、过期校验和恢复点；Revert file 须确认，恢复 index 的版本与 checkout 属性，保留已暂存改动。
- 批量暂存使用一个替代 index 准备并一次发布，Undo 可恢复整批；保持忽略文件、源仓库和其他会话。源目录 SCM 写入、提交、分支与冲突继续迁移，快照大小限制仍保留。见 [0.12 验证记录](docs/validation-0.12.md)。

## 0.11 SCM 浏览与 diff 性能

- Ctrl Shift G / 命令面板 Source Control：改动分组、提交图、历史分页、所有分支、引用和详情；点击文件或提交浏览对应版本。
- Review all changes 把暂存与未暂存分区放入同一 diff；同文件的两种版本保留独立的折叠、词级强调和导航。源仓库浏览保持 HEAD、index 和未保存文档不变。
- 复用 Mayoi 的词级行对缓存，补齐行内 diff 配对信息，增加容量和长行处理上限；排序、图布局和版本读取在后台运行。目录范围查询和关闭取消保护界面响应。
- 保留现有会话 hunk、自动 diff 与可恢复回退；整文件暂存、提交、分支和冲突写入继续推进。来源与验证范围见 [0.11 记录](docs/validation-0.11.md)。

![暂存与未暂存分区浏览](docs/images/prototype-0.11-scm.png)
## 0.10 普通目录与 SSH 端口

- Open folder 可打开本地或远程普通目录，保留所选子目录；文件树、编辑、搜索无需 Git。隔离 agent 会话仍需 Git 初始提交，初始化后点 Refresh files 可更新入口状态。
- Recent / 命令面板 Open Recent 提供持久化最近项目与模糊选择，切换保留其他工作区的未保存内容；清空历史不关闭工作区、不删除会话。最近状态独立写入 state.json，损坏设置和状态不会被自动覆盖。
- SSH 状态栏 Ports 菜单可转发、打开、复制和停止端口；只监听 127.0.0.1，同端口被占用时分配空闲端口。远程终端 localhost 链接点击后自动转发，断线失败时不会打开本机同端口服务。
- 系统 OpenSSH 真实 HTTP 转发与重连/清理测试已接入；继续保留会话、自动 diff、hunk 与回滚保护。完整限制和测试范围见 [0.10 记录](docs/validation-0.10.md)。
- Mayoi Git 后端及测试已导入，下一步接入完整 SCM；当前不宣称提交、分支和历史界面已完成。Create demo 移至欢迎页，也可从命令面板启动。
## 0.9 编辑与导航

- 文档查找/替换：Ctrl/⌘ F，大小写、整词、正则，上一处/下一处；替换捕获组与 Unicode，Replace all 为一次撤销；异步匹配和版本校验保护正在修改的缓冲。
- Ctrl/⌘ Shift P 命令面板，复用分组、模糊匹配和最近使用；共用可用状态检查，连接文件、编辑、导航、主题和会话操作。
- Ctrl/⌘ Shift O 或快速打开输入 `@`，导航函数、类型与 Markdown 标题；读取未保存缓冲，后台识别并拒绝过期结果。
- Files 新建文件/文件夹与右键重命名、删除、复制路径；重命名保留缓冲和撤销历史。Windows/macOS/Linux 本地使用系统回收站，SSH 明确确认永久删除。Save As 目前限于工作区内的新路径。
- 接入排序、驼峰转换、括号跳转和更多已有编辑命令；快速打开、命令面板和符号导航采用统一的有界浮层。
- 修复原生文本回调绕过跨帧编辑锁的问题；增加中文/emoji 组合输入、真实 OpenSSH 文件操作和并发独占创建测试。来源与限制见 [0.9 验证记录](docs/validation-0.9.md)。

![960×800 窄窗口查找替换](docs/images/prototype-0.9-find.png)
## 0.8 主题与设置

- 复用 Mayoi、Claude、Qoder 的明暗调色板与 Matrix；界面、编辑器、diff、Markdown 和运行中的 Ghostty 终端共同切换。
- 原生设置界面：字体/字号/字重/OpenType、行高、换行、Vim、自动保存、终端字体/复制、默认 diff 布局与减少动画。Ctrl/⌘ , 打开，Apply settings 生效并保存，settings.json 可热加载。
- Matrix 欢迎页代码雨只在聚焦时运行，支持关闭动画并遵循系统减少动态效果偏好。
- 自动保存沿用冲突校验；旧会话默认仍手动保存，迁移 editor.json 的 Vim 偏好，不改动 agent/会话/检查点格式。
- 当前 Windows 完整目录约 20.2 MB。目标仍为约 20 MB；迁移期 CI 硬上限为 21 MB，包含所有库、资源和许可，不以压缩包大小代替安装体积。

![Claude 明亮主题与自动换行](docs/images/prototype-0.8-light.png)
![Matrix 欢迎页](docs/images/prototype-0.8-matrix.png)

## 0.7 已保留能力

- 复用 Mayoi SSH/VFS：通过系统 OpenSSH 连接 Linux/macOS 主机，无需部署 MANA 服务。Windows 不依赖 ControlMaster，macOS/Linux 沿用连接复用。
- 远程仓库使用独立 worktree，接入文件树、基础编辑、快速打开、全局搜索、Markdown/Vim、Ghostty 终端与三层 diff。
- hunk stage/unstage/revert 和整组回退继续使用状态校验与本地恢复检查点；远程 hunk 使用独占 index 锁。
- 断线点亮相关会话，保留脏缓冲；重连刷新状态，不自动重启 agent。远程 diff 每次读取结束后约 3 秒重查，本地继续使用文件事件。
- 已增加真实 OpenSSH 回环自动测试；未配置外部主机，不宣称已完成外网 Linux/macOS 实机验收。

## 0.6 已保留能力

- 原生 Markdown 分栏实时预览：标题、列表/任务、引用、表格、代码高亮、行内样式和本地图片；显示当前缓冲，未保存也可预览。
- 复用 Mayoi Vim 引擎：Normal / Insert / Visual / Visual Line、移动、操作符、文本对象、复制粘贴、撤销/重做和点重复；开关默认关闭，偏好保存在 editor.json。
- 预览按文件与 worktree 隔离，250 ms 去抖、后台解析、丢弃旧结果；关闭文件会取消待发布结果。
- 保留现有会话、终端、通知、自动 diff、hunk 操作与检查点；脏缓冲和外部冲突保护仍适用。
- Markdown 预览不使用 WebView、不执行 HTML、不自动下载远程图片；详情与 Vim 快捷键见验收说明。

## 平台与体积

当前本地未发布候选的 release 构建结果如下。体积包含程序、Ghostty 原生库、运行说明、来源摘要与完整第三方许可证；后续增加资源时继续测量。

| 平台 | 架构 | 分发目录体积 | 验证状态 |
| --- | --- | --- | --- |
| Windows | x64 | 约 21.14 MB | 本机原生 smoke、本批回归和 vet 通过；完整性能继续 |
| macOS | Apple Silicon | 约 19.42 MB | 交叉编译通过，物理 GUI/IME 待验证 |
| Linux | x64 | 约 20.77 MB | 交叉编译通过，物理 GUI 待验证 |

体积使用十进制 MB。系统 Git、SSH、用户安装的 agent CLI 和用户数据单独统计。20 MB 是持续预算，不代表完整第一期功能已经达到该体积。

0.38、0.39、0.40 的 Windows/macOS/Linux 主机 CI 均已通过。0.41 三平台任务因 GitHub 账户付款/支出限额问题未能启动，未计为通过；计费恢复后补跑。0.42 随提交记录状态。CI 与交叉构建不代替物理设备 GUI、剪贴板和 IME 检查。

为控制 Actions 用量，完整三平台 CI 改为 **手动触发**：Actions → Build and test → Run workflow。普通 push/PR 不启动云端 runner，本地相关测试、vet、构建和必要的原生 smoke 继续执行；云端用于需要平台主机验证的完整批次。相同分支的新手动运行会取消旧运行。默认不上传构建产物，需要下载分发时勾选 upload_artifacts，产物保留三天。历史产物和已发生的用量不受此更改影响；账户持有人可在 GitHub 账单查看实际用量和费用。

开发按阶段集中更新：日常功能实现、测试与来源记录留在本地，不按每个小版本自动提交或推送；完成一个实质阶段，或用户明确要求更新时，再整理提交并推送。上述 CI 策略在本地准备，随下一阶段成果一起发布；此前远端 workflow 仍可能对 push 自动运行。

本地阶段已接入外部 Git 元数据观察：提交、暂存及 refs 变化会使对应 marks/blame/SCM 缓存更新；可见工作区后台检查，隐藏项目不持续轮询。嵌套仓库新建/移除时重新绑定，保留脏缓冲和提交草稿。当前仍未发布，验证见 [本地阶段记录](docs/validation-local-stage.md)；可用 `scripts/build.ps1 -OutputRoot build/local-stage` 生成独立测试包。

## 从源码运行

需要 **Go 1.27.2 或更新版本**、系统 **Git**。运行 agent 需要事先安装对应 CLI；登录和模型配置仍由 CLI 自身管理。

```sh
git clone https://github.com/MANA-Learn/mana_code.git
cd mana_code
go run ./cmd/mana
```

首次开发运行会下载 Go 依赖和固定版本的 Ghostty 原生库，需要网络。正式打包会携带终端库，运行时无需再下载它。

Windows 下可使用构建脚本；跨平台执行脚本需要 PowerShell 7：

```powershell
.\scripts\build.ps1 -Test
.\scripts\run.ps1
```

构建结果位于 `build/0.11/windows-amd64/`。保留整个目录，双击其中的 `MANA.exe`，不要只复制 exe 而遗漏 `ghostty-vt.dll`。本仓库不提交工具链、缓存、会话数据和构建产物；CI 构建产物可在有权限的 GitHub Actions 运行中下载。

```powershell
.\scripts\build.ps1 -TargetOS darwin -Arch arm64
.\scripts\build.ps1 -TargetOS linux -Arch amd64
```

macOS 当前构建不是已签名、公证的 app 安装包。

## 五分钟试用

1. 点击 **Create demo**，生成独立演示仓库和两个 worktree。
2. 分别在两个会话点击 **Run demo agent**，观察运行中自动更新的 diff。
3. 切换会话，观察后台通知与 **Next attention** 跳转；**Mark handled** 清除提醒。
4. 等终端退出后，在一个会话预览并回退整组，确认另一个会话保持不变，再执行 **Undo last operation**。
5. 切换 **Files**，展开文件夹打开文件，修改后 **Save**；切回 **Changes** 确认 diff 自动更新。**Source files** 打开主工作区，和会话工作目录分开。
6. 按 **Ctrl/⌘ P** 搜索文件；输入 **:10:3** 跳转。编辑器脏缓冲与外部 agent 冲突时保留内容，选择显式重新加载才丢弃编辑。
7. 点击 **Search** 或 **Ctrl/⌘ Shift F** 搜索当前仓库/会话；选择结果跳转并选中匹配文本。
8. 在 **Changes → Side by side** 查看左右对照；切换 **Unified diff** 回到行内，**Show all lines** 展开上下文。
9. 等 agent 退出并保存缓冲，点击 **Unstaged changes**，对选中 hunk 执行 **Stage hunk** 或 **Revert hunk → Confirm hunk revert**；在 **Staged changes** 用 **Unstage hunk** 取消暂存。**Session changes** 始终保留相对会话起点的总览。
10. 打开 `.md` / `.markdown`，勾选 **Markdown preview**；在左侧修改，右侧实时渲染。勾选 **Vim mode**，按 `i` 输入，`Esc` 返回 Normal，`v` / `V` 选择，`u` 撤销。保存仍用 Ctrl/⌘ S。
11. 测试真实项目时，选择 **Open repository → New isolated session**，选择或配置 agent，点击 **Launch agent**。

会话从仓库 HEAD 创建，主工作区未提交的文件不会自动带入。回退仅作用于受管会话目录，要求终端已退出且没有外部写入者。原型的文件大小、符号链接、子模块等限制见[验收说明](docs/prototype-acceptance.md)。

## 连接 Remote SSH

先在系统终端用 `ssh 别名` 配好密钥登录与主机指纹信任。在 **MANA → Connect to Host…** 选择最近或 SSH 配置中的主机，也可直接输入主机。连接后浏览目录：输入前缀过滤，Tab 进入唯一匹配目录，`..` 返回上级，`~` 展开主目录，Enter 打开所选目录。已连接项目可用 **Open Remote Folder…** 直接浏览同一主机。连接中按 Escape 取消并返回主机列表，再按一次关闭。

原 URL 流程保留在 **MANA → Connect via SSH URL…**：输入 `ssh://别名/绝对路径/仓库` 或 `ssh://user@host:port/path`，点击 **Connect SSH project**。URL 不接受密码，MANA 不保存私钥。

连接后点击 **New isolated session**，在远端安装并登录所选 agent CLI，再用 **Launch agent** 或 **Open shell**。命令使用远端 shell 语法。**Reconnect SSH** 恢复连接；**Disconnect SSH** 关闭本地 SSH 终端并保留编辑缓冲。重启应用后需手动重连。远程会话文件位于远端 `~/.cache/mana-code/<本地状态目录标识>/worktrees/`，会话元数据和恢复检查点留在本机。

远程主机需要 POSIX shell、Git 和常用文件工具；本版不支持 Windows 远程主机。断线不能保证终止远端自行脱离终端的后台进程；回退前仍须停止所有写入者。传输中断可能留下本次操作的 index 锁或部分整组回退，保留本地检查点并按[验收说明](docs/prototype-acceptance.md)处理。

## 开发与测试

```sh
go test ./...
go vet ./...
```

测试覆盖真实 Git 仓库中的会话隔离、回退与恢复、配置持久化、文件事件刷新、旧结果隔离和 diff 阅读位置。Windows 原生验收还覆盖 Ghostty 终端、bell / OSC 通知、运行中刷新和 CLI 启动链路；具体命令见[原型验收](docs/prototype-acceptance.md)。

## 上游复用与许可

MANA 原创代码采用 [MIT](LICENSE) 许可证。Mayoi 的原始版权和许可原文保留在 [licenses/Mayoi-LICENSE.txt](licenses/Mayoi-LICENSE.txt)。导入 Mayoi 代码时保留原有声明，记录准确版本、来源路径和本地修改，不将上游贡献标为 MANA 原创。

- [0.8 验证记录](docs/validation-0.8.md)
- [来源与迁移记录](UPSTREAM.md)
- [第三方声明](THIRD_PARTY_NOTICES.md)
- [第一期产品与开发方案](docs/project-plan.md)
- [Mayoi 实现分析](docs/mayoi-analysis.md)

感谢 [Mayoi](https://github.com/sorrycc/Mayoi)、[MyGo](https://github.com/egoist/mygo) 与 [Ghostty](https://github.com/ghostty-org/ghostty) 及其贡献者。

本地后续源码已接入文本/终端/diff 的统一标签顺序：拖动可在栏内重排、移到另一列或拖到边缘新建列；快捷键切换、关闭后相邻选择、原位重开与重启顺序使用同一模型。运行中终端复用原 VT，文档合并保留共享未保存缓冲。相关回归、最终 vet、三平台构建和 Windows 原生 smoke 已通过，当前 Windows 完整包约 **20.062 MB**。首轮完整应用回归发现三项兼容问题，已修复并定向复测，日志按实际范围记录。图片仍沿用原查看路径；系统文件拖入、终端面板拖入/拖回和完整菜单继续迁移。最新证据见 docs/validation-local-stage.md。

本地最新批次接通终端面板拖入编辑区、编辑区终端拖回面板，以及隐藏面板的终端专属临时投放区。没有打开文件时也可拖入，实际投放前不改变列布局。复用原 VT/generation，不启动新进程；Ready shell 使用显式 Start shell。原生连线、布局/重开/锁栏组合回归和 go vet 已通过，三平台构建及 Windows 原生 smoke 已通过，Windows 完整分发包约 **20.069 MB**；macOS/Linux 仍仅交叉构建。首组同机 Mayoi/MANA 的 100k fuzzy 核心对照见 [性能记录](docs/performance-local-stage.md)，不代表完整产品性能已达标；图片统一标签与其他清单项继续迁移。

后续图片列已接入：图片支持混合标签重排、跨列/边缘拖动、同路径合并、原栏重开和多列布局恢复。Split Right 共享解码源、独立缩放与手势，锁栏和文本脏缓冲保持；恢复不启动 shell。相关原生 UI 回归、vet、三平台构建和最终 Windows smoke 已通过，Windows 完整包约 **20.083 MB**；当前源码完整回归继续验证，尚未达到全部 Mayoi 基线。具体证据见 [本地验证记录](docs/validation-local-stage.md)。

图片批次完整回归已全部通过。后续终端 Split Right 已接入：在同一目录创建独立 shell，保留原 agent 的 VT、generation、提醒和输入；启动失败恢复新增列/权重，SSH 断线与容量上限拒绝分栏，恢复布局不自动启动进程。本地实际 shell、loopback OpenSSH、迟到结果保护及 vet 通过；三平台构建和最终 Windows 原生 smoke 通过，Windows 完整包约 **20.088 MB**。当前源码完整回归另行运行；loopback 不替代远程 Linux/macOS 实机验收。

终端分栏批次完整回归已全部通过。最新本地源码补齐标签右键菜单和活动标签滚入视野，保留手动横向滚动。关闭其他保护脏缓冲，关闭全部逐个保存/丢弃/取消；单个标签保存成功后完成关闭，保存冲突、新编辑和已移列视图继续保护。相关实际菜单、分栏、终端、锁栏组合测试和 vet、三平台构建及最终 Windows 原生 smoke 已通过，Windows 完整包约 **20.137 MB**。当前源码完整回归另测；外部系统文件拖入、瞬态预览标签及其余基线项目继续迁移。

标签菜单批次完整回归已全部通过。本地最新源码接入 Project Icons 开关：从项目 favicon/logo、源码声明、MyGo 或原生应用图标中选择，后台解析并缩小；缺失时保留项目缩写，提醒与脏点保持。图标核心复用 Mayoi，包含真实 loopback SSH 与 Windows 远程路径适配；相关 UI/设置/终端回归和 vet、三平台构建与 Windows 原生 smoke 通过，完整 Windows 包约 **20.257 MB**。当前源码完整回归另测，全部 Mayoi 功能与性能基线尚未达成。

项目图标与 Untitled 批次完整回归已全部通过。本地 New File 直接建立内存草稿，支持共享分栏/撤销、串行 Save All 与关闭工作区等待路径选择；正文不写进布局元数据。Untitled 批次三平台构建和 Windows 原生 smoke 已通过，完整 Windows 包约 **20.268 MB**，该体积不代表后续新源码。

最新本地源码继续接入 Save As：本地可使用系统保存选择器选项目外文件，已有目标必须明确确认替换，目标指纹变化或被其他缓冲打开时拒绝覆盖。外部文档支持后续保存、关闭重开与路径/视图恢复，重启读取磁盘；Git 元数据与越界文本输入继续受保护。SSH 保持相对路径保存。当前验证记录见 [本地阶段记录](docs/validation-local-stage.md)；无项目窗口、完整任意文件打开/拖入与全量性能对照继续推进，尚未发布完整基线。

后续本地 Open Files 已接入：在 Files 侧栏顶部点击 **⋯ → Open files…**，或运行 **Open Files…** 命令，可多选本地文本/图片，包括项目外文件。保留已打开的脏缓冲；外部文本支持保存与磁盘刷新，外部图片支持分栏、重载、关闭重开和布局恢复。普通树/搜索打开继续使用原工作区边界。后续投放批次已接入系统文件拖入与串行批量顺序，相关自动测试通过；系统选择框和 Explorer/Finder 的实际手势另验，无项目窗口继续迁移。

外部 Markdown 预览的资源与相邻文件链接使用文档实际目录，父目录越界和 Git 元数据仍被拒绝；已补自动链接点击回归。

后续本地文件投放已接入编辑区：拖到标签前、中间或左右边缘，文本/图片按顺序打开，左右投放按需新建列，读取失败不留空列；已打开脏缓冲继续复用。原生 Open Files 多选也改为串行顺序。拖到编辑区或底部终端时粘贴路径，不提交 Enter；SSH 终端复用已有上传和进程代际保护。投放文件夹按单窗口项目模型打开。侧栏内部文件/搜索命中拖动、远程编辑区上传打开及无项目窗口等仍在迁移，验证见本地阶段记录。

后续侧栏内部投放已接入：文件树文件、搜索文件标题及命中行可拖到标签位置或列边缘，复用共享脏缓冲；搜索命中打开后核对内容，再选择 Unicode 正确区间，过期结果刷新搜索。SSH 工作区内部文件保持远程根限制，同主机终端直接收到主机路径。SCM 文件拖动、侧栏移动/复制和远程编辑区上传打开仍继续迁移，尚未达到完整基线。

后续启动基础已接入：同一个 `--state` 目录由一个进程持有写入锁，再次启动会聚焦原窗口；再次使用 `--repo <本地目录>` 时把请求交给原窗口，应用忙碌时排队，原项目和脏缓冲保留。`--repo` 同样支持普通本地文件夹。内核锁随进程退出释放，不能通过删 PID 文件绕过。后续文件位置参数、行列定位和安装入口见下文，各批验证范围以本地阶段记录为准。

后续本地源码已接入 **Loose files** 和文件位置参数：空窗口可 New File/Open Files，保存时使用系统选择器；项目外文本/图片可编辑、分栏并恢复路径/视图，切换项目不丢草稿。Loose files 是独立文档容器，不扫描当前目录、不创建伪项目、不把草稿正文写入状态。实际目录功能及 Git index 发布仍从项目进入；无目录 shell 已接入，工作目录为用户主目录，不创建项目或扫描主目录。

本地启动示例（选项放在文件参数前）：`MANA.exe --state <状态目录> <文件或目录>...`；`MANA.exe --state <状态目录> --goto <文件>:12:3`。文件按原项目/会话归属打开，项目外文件进入 Loose files；已有脏缓冲保留，位置参数随单实例请求转发。安装入口见下文；无目录终端已接入并在本地验证，完整多窗口仍在迁移；Windows/macOS/Linux 实机范围见阶段记录。

本地源码新增命令面板 **Install 'mana' Command / Uninstall 'mana' Command**。Windows 将当前官方 `MANA.exe` 所在目录加入用户 PATH，重开终端后可用 `mana`；不复制程序，须保留旁边的 Ghostty DLL。卸载只删除由本程序记录为新增的目录，已有 PATH 条目保留。macOS/Linux 安装带来源标记的启动脚本，优先使用 shell PATH 内的 `~/.local/bin`，否则 `/usr/local/bin`；需要时由系统弹出授权。程序移动后需重新安装命令。当前自动测试使用临时路径、Git Bash 和隔离注册表键；真实用户 PATH、系统授权窗口及 macOS/Linux 安装流程尚未实机验证。
本地源码补充 SCM 文件行拖放：暂存/未暂存普通文件可拖到右侧审阅区域，切回编辑器打开当前工作文件，已有脏缓冲保留；删除项和 submodule 不作为普通文件拖动。完整 SCM 侧栏/编辑器共存布局仍在迁移，验证范围见本地阶段记录。

本地源码补充 Explorer 系统文件投放：拖到目录行复制进去，拖到文件行复制到它的父目录，拖到树空白区复制到项目根；远程目录通过 SSH 上传，并可用 Cancel file transfer 取消。已有同名内容保留，新副本按 `name copy`、`name copy 2` 命名，来源不移动，原脏缓冲保留。失败可能留下已经复制成功的项；文件剪贴板 Copy/Paste 后续已接入，独立 Upload/Download 入口后续已接入并在本地验证。
Explorer 文件剪贴板：单击文件预览时保留侧栏键盘焦点，Enter 或双击进入编辑器。侧栏支持系统 Copy/Paste 和右键 Copy/Paste；本地文件复制为系统文件列表，粘贴到所选文件夹，选中文件时粘贴到父目录。远程文件可粘贴下载、在同一主机复制或跨 SSH 主机传输；剪贴板改为其他内容后旧远程选择失效。已有同名内容和未保存缓冲保持。当前证据为原生 UI Tester 和真实 loopback SSH，操作系统与其他应用的剪贴板互操作仍需平台实机验证。
SSH 独立传输入口：远程树空白区右键 **Upload…** 可选择本机多个文件上传到根；目录/文件行右键 Upload 传到目录/父目录。**Download…** 选择本地目录下载该文件或文件夹，已有同名内容保留。完成后可用 **Reveal downloaded file** 定位。系统选择器返回前切换项目会取消该请求；传输开始后可用 Cancel file transfer。当前验证使用真实菜单、注入选择器和 loopback SSH，系统选择器与外部文件管理器仍需平台实机验证。
远程工作区也可通过 Open Files 或编辑区投放打开本机文本/图片。它们保留原本的本地路径，保存仍写本机，不自动上传；侧栏/终端的明确传输入口保持原行为。已打开的本地文件在 SSH 断线后可继续保存、自动保存、Save As 和跟随磁盘变化，分栏共享、关闭重开及显式本地路径布局保持。初始远程项目布局恢复仍等待连接，此处不宣称完整离线混合布局恢复。
混合容器的 Git 行标记与 hunk 暂存按文件的实际仓库工作：本机文件在 SSH 项目中仍使用本机仓库和恢复记录，不把远程 SCM 切换成该本机仓库。未保存内容与磁盘隔离、版本/路径检查和扩展确认继续保留。

本地导航增补：Next/Previous Project 按可见项目栏顺序循环，保留原会话、私有缓冲与光标；Windows/Linux 用 Alt+1…8 选择当前列标签、Alt+9 选最后一个，macOS 对应用 ⌘；项目栏另加 Ctrl，仅 Project Tabs 开启时生效。数字键让位于自定义绑定/移除/和弦，终端内导航不会把按键写进 PTY。Close Project 命令与项目栏菜单统一为整个逻辑项目的受保护关闭；Loose files 的 Quick Open 现在也能从命令面板和自定义快捷键打开。切换项目会取消原项目待执行宏，避免回来后继续隐藏保存。agent 启动配置在保存成功后同步到其他项目，防止旧副本覆盖配置；新增 8 项 UI/真实 VT 回归通过，最终构建/原生及既有回归见本地验证记录，当前仍未发布。

紧凑界面增补（本地未发布）：顶栏改为 38 px 的 MANA 菜单、居中 Quick Open、Sessions 和 Next attention；文件模式默认收起旧会话面板，审阅所选 agent 的 Changes 模式默认展示。点 Sessions 可展开/收起 260 px 会话列表，原文档、光标、会话和终端保持；所选会话的启动/配置入口仍在审阅区域。打开目录、最近项目、Loose Files、Source Files、Remote SSH 等入口在左上 MANA 菜单，也保留命令面板/快捷键；窄于 600 px 时 Sessions/Settings 移入菜单，Quick Open 和 Next attention 继续可见。Source Files 可从 Loose files 返回原 source 私有文档。默认状态行 24 px，内容留白与重复工具栏已压缩；会话面板开关为当前运行期 UI 状态。760/360 原上游窄窗场景及 720 布局/菜单/缓冲保持通过，最终原生与平台证据见本地验证记录；整体界面和性能仍继续优化。

列内工具增补（本地未发布）：锁定/解锁和 Split right 已移到标签栏右侧，去掉单独的 Working column 行；正文工具栏收为一行。点击 **Editor actions（⋯）** 可撤销/重做、切换 Vim、换行、Save As 和刷新预览；宽列保留查找/评论/替换图标，窄列从同一菜单操作，Save 与 Markdown/SVG 预览按钮仍可见。菜单操作绑定原文档，分栏继续共享私有文本和撤销历史，Vim 设置会同步后台项目。性能诊断新覆盖 1/10/30 标签、滚动/输入/换行和项目切换；本次上游子基准清理失败且两端视口/sticky 行为尚有差异，不将诊断计为性能达标。相关测试与最终原生证据见本地验证记录，下一步继续补齐视口/sticky 行为。

本轮原生复核已通过：Windows 实际两个 demo 进程等待界面观察各自 diff 后退出，真实终端/后台响铃、跨窗口与项目搬移、hunk/回滚/undo保持。修复的是 Windows smoke helper 的确认参数遗漏，普通 Create demo 行为不变。当前本地包 Windows x64约21.00MB、macOS arm64约19.30MB、Linux x64约20.63MB（含库与许可，后两者为交叉构建，实机未验）。完整回归正在运行，性能视口/sticky和其他未完成项目仍按清单继续；本地工作不逐步推送或触发云端构建。

本地 sticky scroll 增补：代码滚动到函数或嵌套块内部时，顶部保留作用域行（最多5行），点击可回到定义；跳转远处光标采用 Mayoi 的视口位置策略。换行长文件的末尾/远行显露、用户手动滚动取消和分栏独立滚动均有自动测试。主题/写锁/评论/Git标记与共享正文继续使用既有路径。完整性能与跨平台实机尚未完成，最新构建/测试见阶段记录。

当前本地源码新增函数/代码块面包屑（末两级，可点击跳到定义），并修复Windows目录junction的实体路径识别：Git元数据与工作区边界校验、会话回滚和单实例目录身份改用同一解析，普通工作区内目录别名仍可编辑。真实junction、跨会话快照保持、长路径等定向测试通过，组合源码正在全量回归。此前348项应用结果为345通过/3跳过/0失败，属于修复前候选；新包尚待重建与原生验证，性能和跨平台实机仍未完成。

本地保护补充：重开旧目录别名会复用原项目、私有缓冲和评论；目录别名被改向后，保存和强制刷新会拒绝访问不同的实体文件并保留当前正文。已接入本地源码，最终组合回归与原生仍待验证；首次组合测试有一项移动标签保存失败，尚在定位。完整基线/性能/跨平台实机未完成，本阶段不推送GitHub。

上述本地保护候选现已通过完整编辑核心、go vet和50项应用定向回归（49通过/1项系统symlink权限跳过），Windows完整原生smoke通过。三平台分发体积分别约21.03/19.32/20.66MB，macOS/Linux仍仅交叉构建。全部应用新源码重验、首次移动标签保存失败定位、完整性能与其他平台实机仍待完成；暂不发布或推送。

目录别名打开保护增补已接入本地源码：文件与工作区使用打开时记录的实体身份，alias改向后，新目录同名文件不再误选旧私有缓冲；正常workspace内alias保留。定向与隔离回归通过，实际全部应用回归正在运行；最终构建/原生另验。

打开身份保护候选的完整应用回归已完成：359项，356通过/3跳过/0失败，名称与源码指纹一致；go vet和完整编辑核心也通过。本候选正在重新构建与验证Windows原生；新Remote Folder/reveal/SCM基准仍只在隔离目录准备，不计入该结果。

上述359项回归候选已完成三平台重建和Windows完整原生smoke（通过）；分发约Windows21.03MB/macOS19.32MB/Linux20.66MB，后两者仍仅交叉构建。Remote Folder选择器和命令定位功能的下一候选尚在隔离验证，不计入此包。

本地链接处理增补：源目录 SCM 对符号链接读取链接文本并以 Git 120000 模式暂存，沿用预览后的重复校验和 index Undo；不会读取链接指向的外部文件。通过普通目录别名打开的未保存缓冲归入实际文件的 diff，工作区根别名仍保留原有路径身份。Windows junction 继续拒绝暂存、预览不遍历目标。当前已通过定向本地回归和 vet；本机真实 file-symlink 创建因权限跳过，SSH 真链接及其他平台实机仍待验证，不代表完整特殊条目支持或全部 Mayoi 基线完成。

本地会话预览增补：Session/Unstaged 及未跟踪 raw diff 现在按链接元数据读取末项，展示链接目标路径；本机普通文件在读取正文前核对打开后的文件身份。已有stat结果会复用，减少重复远程查询。原checkpoint、会话隔离和回滚保护保持；会话特殊条目的完整修改/恢复能力及真实symlink实机验证仍待完成，当前Windows对应测试因权限明确跳过。完整工作区候选回归20PASS/1SKIP，已接入本地；来源与验证范围见阶段记录。

本地源码已修正长行光标横向定位：复用 Mayoi 定位与可见行缓存，按真实 Tab 宽度计算滚动范围，并处理首次打开时的定位。后台会话预览读取已加入 Windows 自有读写协调。完整核心包、应用定向回归、vet、三平台构建及 Windows 原生 smoke 已通过（能力限制跳过另记），当前本地 Windows 程序指纹为 `A54236EC…`。全应用 381 项结果属于此前快照，最新源码的完整性能、内容区高度优化与其他平台实机仍待完成，详见本地阶段记录。

本地源码已整理文件区布局：文件操作集中在侧栏顶部，侧栏开关保留在窗口顶栏，当前文档行列号与Vim状态并入底栏。相同1200×760夹具的编辑区高度由约555px增至638px。完整383项回归中379通过、3跳过，唯一失败为测试仍从旧位置查找“Open files…”；已更新到新菜单入口，相关三项连续三轮通过，vet通过。新三平台构建及 Windows 原生 smoke 通过，完整包 Windows 21.087 MB、macOS 19.372 MB、Linux 20.714 MB。后两者仅交叉构建；完整性能与约20MB目标继续优化，未推送。

其后的规则压缩批次将完整包降至 Windows 19.605 MB、macOS 17.876 MB、Linux 19.230 MB。复用 Chroma 固定版本的 22 个 Go 文件及全部 279 XML，保留 MIT/原许可和所有语言，来源与变更见 UPSTREAM。新增真实 JSONata/Jungle 无进展高亮保护，避免编辑器或 Markdown 卡住。实际组合验证为第三方模块 3 项、编辑/高亮/Markdown 72 项、相关应用 8 项零跳过通过，根项目标准 vet 与 Windows 原生通过；完整应用重跑、全性能及其他平台实机仍不以这些局部结果替代。

本地源码进一步接入 NoWrap 宽度变化时的布局复用，保留 RTL、居中、换行和字体变化的正确排版。上游 UI/text 为700通过/2条件跳过，编辑器57项和相关应用21项零跳过通过、标准vet通过。相同100次操作的局部前后ABBA中，普通输入中位耗时降低约48%、项目切换约24%；实际源码检查、新三平台构建和 Windows 原生通过。最新完整应用383项精确完成：382通过、1项Windows真符号链接权限跳过、0失败，源/资源指纹保持。九场景108样本有效，八项中位数低于参考，项目切换仍慢约16%；完整产品性能与其他平台实机仍未宣称达标。

本地终端面板现将标签和操作合为紧凑标题栏，标签横向滚动，新建/移动/最大化/还原/隐藏/关闭使用带提示和原动作名称的图标。保留运行VT、注意力、拖放和布局状态；17项相关回归与vet通过，360/720/1200窄窗控件和面板渲染已检查。新三平台构建和Windows原生通过，完整包Windows19.610 MB、macOS17.877 MB、Linux19.239 MB，后两者仅交叉构建。前批383项全量和九场景性能对应改动前快照，不冒充本批全量/全性能结果。
