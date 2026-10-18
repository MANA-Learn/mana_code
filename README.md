# MANA Code

**一个面向 agent 编程的轻量代码编辑器。** 把看 diff、审阅代码、运行终端和照看多个项目放在一个窗口里，目标安装体积约 **20 MB**。

第一期以 [Mayoi](https://github.com/sorrycc/Mayoi) 为功能和实现基线，遵守其 **MIT 许可证**，优先复用已有代码与测试，再补齐跨平台体验。感谢 Mayoi 作者 chencheng（sorrycc）及上游贡献者。MANA Code 是独立维护的项目。

> 当前版本为 **0.42 开发构建**，已迁移 Mayoi 文件树、基础编辑、快速打开、全局搜索与替换、左右对照 diff、Open Changes 定位与返回、编辑器 Git 标记与 hunk、会话整文件、SCM 暂存/提交/提交并推送/撤销提交、Git Continue/Abort、行内 blame、源文件撤销、分支与网络同步、审阅评论与导航、Markdown 预览、基础 Vim、快捷键配置和 Remote SSH，保留会话、终端、提醒和自动 diff。第一期其他功能仍在继续迁移。来源、迁移基线与后续导入记录见 [UPSTREAM.md](UPSTREAM.md)。

![MANA Code 紧凑项目栏与原生终端](docs/images/prototype-0.35-project-rail.png)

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

按完整 Mayoi 基线持续推进，不等待逐版本验收。来源仍固定同一 MIT 修订；每批回归、记录与推送后直接进入下一批。

## 0.42 文件与 Diff 往返

在文件中执行命令面板 Open Changes，会复用 SCM 视图并滚到该文件；同一文件同时 staged/unstaged 时优先 unstaged。在 diff 选中一行后再次执行，返回文件对应位置，保留未保存缓冲。没有已保存改动时显示提示。左右/行内布局、删除行映射、宏和 SSH 往返均有回归；30 文件场景修复了周期刷新导致长读始终失效的问题。

当前 diff 读取有界的已保存 Git 快照；Mayoi 的未保存缓冲实时 diff、近视口懒读和独立 diff 标签仍继续迁移。来源和验证见 [0.42 记录](docs/validation-0.42.md)。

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

0.42 的本地 release 构建结果如下。体积包含程序、Ghostty 原生库、运行说明、来源摘要与完整第三方许可证；后续增加资源时继续测量。

| 平台 | 架构 | 分发目录体积 | 验证状态 |
| --- | --- | --- | --- |
| Windows | x64 | 约 19.893 MB | 导航/SCM/宏/SSH/会话 diff 回归、vet 与最终原生 smoke 通过 |
| macOS | Apple Silicon | 约 18.351 MB | 交叉编译通过，物理 GUI/IME 待验证 |
| Linux | x64 | 约 19.558 MB | 交叉编译通过，物理 GUI 待验证 |

体积使用十进制 MB。系统 Git、SSH、用户安装的 agent CLI 和用户数据单独统计。20 MB 是持续预算，不代表完整第一期功能已经达到该体积。

0.38、0.39、0.40 的 Windows/macOS/Linux 主机 CI 均已通过。0.41 三平台任务因 GitHub 账户付款/支出限额问题未能启动，未计为通过；计费恢复后补跑。0.42 随提交记录状态。CI 与交叉构建不代替物理设备 GUI、剪贴板和 IME 检查。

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

先在系统终端用 `ssh 别名` 配好密钥登录与主机指纹信任。点击顶部 **Remote SSH**，输入 `ssh://别名/绝对路径/仓库`，再点击 **Connect SSH project**。支持 `ssh://user@host:port/path`；别名按钮来自系统 SSH 配置。URL 不接受密码，MANA 不保存私钥。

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
