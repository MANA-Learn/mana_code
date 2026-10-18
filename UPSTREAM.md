# Mayoi 来源与复用记录

MANA Code 第一期以 [Mayoi](https://github.com/sorrycc/Mayoi) 为功能与实现基线，优先复用已有代码和测试，再进行产品适配与跨平台修复。

## 固定基线

Mayoi 固定为 `119343b4458453c0a52f9bce8238fc5903cd9eff`（MIT）；MyGo 固定为 `f58e5a0d8ba9` 并保留本地补丁记录。每批按原路径、修改与验证单独登记，原版权和完整许可证随源代码及分发保留；尚未迁移的能力以 docs/mayoi-parity.md 为准。

## 0.42 Open Changes 定位与往返

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。cmd/mana/open_changes.go 改编 cmd/mayoi/diffview.go 的 openChanges/showChanges/lineAt；复用既有 readSCMSelection、review.Model 和 ListState。打开当前文本/图片对应的已保存 Git 改动，复用同一 SCM 视图并定位文件 header；同路径同时 staged/unstaged 时优先 unstaged。所选 diff 行返回当前工作文件，旧侧删除行沿用上游的最近前置新侧行映射，脏缓冲保持。

cmd/mana/open_changes_test.go 改编 cmd/mayoi/git_test.go TestDiffScrollsToTheFileChosen 的 30 文件、双分区、目标入视口、视图复用和无改动提示场景；补行内/左右布局、删除行/文件边界、跨工作区/路径保护、缓冲和 index 不写、宏与真实 OpenSSH 往返。保留 MIT。30 文件测试还复现并修复 MANA 的周期 SCM 刷新使长读反复过期：同一选择的在途读取不因周期刷新失效；新选择和发布时 HEAD 校验保留。宏等待模型与目标定位，避免抢跑。

当前 all-changes 仍是有界已保存快照，未接入 Mayoi diff 对未保存缓冲的实时更新、近视口懒读和独立 diff 标签布局，不据此宣称完整 parity。验证见 docs/validation-0.42.md。

## 0.41 编辑器 Git 变更

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。internal/mayoi/gitmarks/gitmarks.go 改编 internal/gitmarks/gitmarks.go，复用既有 internal/linediff；internal/mayoi/editor/hunks.go 改编 cmd/mayoi/hunks.go 的导航、hunkAt、peek、replaceHunk 与浮层。editor/view.go 改编 editor.go 的 gutter 绘制；font.go 修正 MANA 四位最小行号宽度，评论增加独立间隔，横向滚动时固定 gutter。测试参考 cmd/mayoi/gitmarks_test.go、git_test.go 的编辑器 hunk 场景，保留 MIT。

MANA 的 Marks 属于共享文档，150 ms 合并后台比较，使用有界 Git blob、10 秒读取上下文、路径/Git dir/generation 与关闭保护；文本转换和比较均在 worker。按 HEAD 标记当前未保存缓冲，光标及行旁入口共用；Revert Change 是共享缓冲的一次编辑撤销，不直接写磁盘，原存盘 hunk/revert 路径保留。浮层约束在视口内、支持窄窗、大 hunk、旧行滚动与 Unicode 缩略；Escape 同时保留 Vim 退出插入模式。

sourcecontrol/editor_hunk.go 改编 stageHunk/overlapping；index.go 将 StageText 纳入现有 alternate-index、原始 index 恢复与重复校验。精确映射 HEAD 区间到当前 index，保留相邻独立暂存行；边界歧义时保留上游组合 hunk 行为，先用既有 review.Build/splitDiffView 显示“当前 index → 提议 index”，必须确认后才发布。预览版本/路径变化、HEAD/index/磁盘变化、外部锁与恢复失败均拒绝。Git StageText 的 ls-files 改为 literal pathspec，并传递读取错误，避免静默降级文件模式。当前限定已在 index 的常规文本，更多 index 形态仍继续迁移。

cmd/mana/editor_changes.go 绑定原工作区，允许所选缓冲未保存，保护其他脏/保存/打开中的缓冲、运行/关闭中的同仓库终端；发布后刷新所属会话的自动 diff。命令、键位、确认、UI 像素/滚动、100k 跟踪文件输入、EOF/Unicode、共享撤销、CRLF、恢复与真实 OpenSSH 均有回归。最终整包与分发验证见 docs/validation-0.41.md；完整 Mayoi 基线仍未达成。

## 0.40 行内 Blame

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。cmd/mana/blame.go 改编 cmd/mayoi/blame.go 的停留、格式与开关；internal/mayoi/editor/view.go 改编 editor.go 的行尾测量/淡色绘制，api.go 增加无 IO 缓存回调。复用已导入 internal/git/git.go BlameLine、settings.Prefs.Blame 和 GitLens 别名映射；测试参考 cmd/mayoi/git_test.go TestBranchesAndBlame，保留 MIT。

MANA 使用每工作区单 worker、不可变缓冲快照、10 秒上下文、取消与 generation/path/version/视图关闭校验；快速切行只保留下一目标。光标/分栏焦点、换行/评论避让沿用基线，文件树/仓库刷新/设置/SSH 状态变化使缓存失效；后台隐藏工作区不新增 Git 轮询。CRLF 测试复现规范化缓冲导致已提交行归属消失，现由 api.go UsesCRLF 提供编码信息，在 worker 恢复原换行后交给 Git；core.autocrlf 两种设置均通过。设置字段已存在，未改变会话/缓冲格式。实际控件、未保存行、迟到/关闭、原生分栏绘制与真实 OpenSSH 断言通过；全量及分发验证见 docs/validation-0.40.md，仍不宣称完整 Mayoi 基线已达成。

## 0.39 Continue / Abort

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。cmd/mana/scm_operation.go 改编 cmd/mayoi/git.go continueOp/abortOp/abortOpOf；internal/mayoi/git/operation.go 及 git.go 复用已导入 internal/git/git.go Continue/Abort 并补检查式状态读取、sequencer todo 类型与目标树路径读取。internal/sourcecontrol/operation.go 为 MANA 恢复适配层，测试参考 internal/git/git_test.go TestConflictContinueAbort/TestRebaseConflict，保留 MIT。

MANA 在原生 Git 执行前保存 HEAD/branch、原始 index、操作元数据（含 autostash 线索）、当前修改，以及潜在 checkout 目标处被忽略/未跟踪文件的内容；执行前重复检查。Git 自行管理 sequencer 与真实索引锁；不使用替代 index 执行 Continue/Abort，也不宣称操作后的自动撤销。记录单文件 16 MiB、合计 64 MiB、修改路径 20,000、元数据项 4,096 上限；非普通修改文件/逃逸路径拒绝。原会话及检查点格式不变，新增 source-operations 手工恢复记录。

原生 SCM 控件/命令绑定原仓库、锁全仓库缓冲，阻止受管会话与运行/关闭中的所属终端；Abort 及子目录 Continue 确认整个仓库范围。继续前要求解决和暂存；非 rebase 可自定义消息，再次冲突保持暂停，新草稿不被旧回调清除。四类 Continue/Abort、过期/foreign lock/持久化失败、重复冲突、ignored collision、SSH loopback、窄窗实际控件与冲突暂存测试通过；全量与原生验证结果见 docs/validation-0.39.md。仍不表示完整 Mayoi 基线已达成。

## 0.38 Commit & Push

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。cmd/mana/scm_commit.go 改编 cmd/mayoi/scm.go commit(push) 的成功后推送与 stage-all 选择，复用既有 MANA CommitPlan、索引锁及恢复记录。internal/mayoi/git/git.go 的 Push 提取共同实现，普通 Push 行为保留；commit_push.go 添加完整提交 OID、所属分支检查、固定 refspec 及首次 tracking 设置。测试参考 cmd/mayoi/git_test.go TestPushPullFetch 与已导入 internal/git/git_test.go，保留 MIT。

CommitWithResult 在既有提交事务内取得 HEAD/branch 和持久恢复记录，旧 Commit API 保持兼容。仅提交完整成功后进入绑定原 Repo 的 push；切换 UI 项目不改变目标，提交后外部 HEAD 已变化则拒绝，pre-push hook 中变化也不会扩大已固定的内容。首次 push 用已有 fetch refspec 解析 tracking 目标，Git branch 命令写 upstream；没有隐式 force。推送拒绝保留本地提交和恢复记录，不重做提交；新草稿不被旧完成回调清空。Stage-all 和目录外暂存确认保留推送意图，取消后清除；detached 会话在 stage/commit 前拒绝组合动作，普通 detached Commit 保留。

本批还固定测试源仓库/本地 bare remote 的签名与 hooks 路径，避免夹具继承用户设置；产品仍沿用真实 Git hooks/签名配置。窄窗口 UI、首次 tracking、自定义 fetch、提交/推送失败、非 fast-forward、跨项目、固定 OID 与恢复记录等定向测试通过。整包与原生 smoke 结果见 docs/validation-0.38.md，仍不表示完整 Mayoi 基线已经达成。

## 0.37 全局替换

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。internal/mayoi/search/replacement.go 改编 cmd/mayoi/search.go replacementsIn/replaceText/replaceInFile/replaceInDoc；cmd/mana/search_replace.go 与 search.go 改编 replaceMatches/replaceAllInFiles/showSearch/searchHeader/searchMatchRow/matchPreview，复用 view.go plural。保留 MIT，图标复用已导入的 Lucide iconReplace，未新增品牌资源。测试改编 search_test.go TestReplaceInFiles/ReplaceOneMatch/SearchViewKeys，扩展 Unicode、上限、窗口布局及跨工作区保护。

MANA 的打开文档使用已导入 editor.ApplyEdits：每个共享缓冲一次撤销，超过 500 个匹配沿用整缓冲编辑；不自动保存。未打开文件逐个在 worker 使用现有 editor.ReadDisk/WriteSave，保留 CRLF、权限和外部修改检查。确认冻结搜索 generation、匹配指纹、范围和替换模板；过期正文拒绝，失败按文件报告，成功项保持，不宣称跨文件原子事务或闭合文件的编辑器撤销。相比原单项直接替换，MANA 当前三个入口均确认范围与磁盘写入影响。

单条、单文件和全部结果入口及 Ctrl/⌘ Shift H 已接入。搜索保留脏缓冲、include/exclude、大小写/单词/正则与系统 OpenSSH；替换拒绝重叠工作区、运行/关闭中终端及 Git/保存/打开任务。Windows 本地路径别名复用打开缓冲，远程 POSIX 名称保持大小写敏感。正则捕获在完整搜索正文中取得，相对偏移供预览展开，避免片段丢失词边界/锚点；基准后改为仅替换预览开启时采集，普通搜索沿用原路径，无捕获模式不增加捕获数组分配。大预览缩略，最多记录 32 组供预览，实际替换仍重新匹配验证。模板、输入/输出、打开文档计划和最坏捕获索引均有上限。完整回归、原生 smoke、分发测量与搜索 worker 基准见 docs/validation-0.37.md。

## 0.36 关闭文件夹与项目

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。cmd/mana/close_scope.go 改编 cmd/mayoi/app.go closeFolder、columns.go closeTabs/closeAll、session.go closeKeeping 及 projects.go closeProjectThen/dropProject；保留 MIT。测试参考原 app_test.go/projects_test.go 的脏关闭、保存、保留布局及项目释放场景，扩展 MANA 目录/会话所有权与异步退出保护。并非照搬 Mayoi 的多窗口关闭；MANA 关闭最后项目后保留欢迎窗口。

Close Folder 释放当前源目录或当前隔离会话的文件、所属终端和监控；Close Project 释放该逻辑项目及其会话并移除项目栏项。先完成 CAS 保存或明确丢弃、持久化布局/关闭状态，再释放资源；保存冲突、损坏状态文件均保持打开。会话记录、worktree 和 checkpoint 不删除，其他项目缓冲与共享 SSH 主机连接保留。显式作为独立项目打开的 worktree，其缓冲和自有 shell 不随原项目关闭；补 shellPlaceholder 所有权判断。

复用 settings.State/Session 并增加可选 manaClosedProjects、manaActiveProject、manaActiveSession 与 manaClosed；旧 JSON 不变更结构要求，空活动项目表示保持欢迎页。关闭的项目不因 Store 会话重新出现，显式 Open Folder/会话选择可重开布局和监控，不自动启动 agent。关闭前失效 monitor/review/terminal generation，真实进程退出前保留目录保护。0.35 macOS CI 发现双 shell 测试只等待第一个 Done，现等待两者；没有放宽产品退出保护。验证记录见 docs/validation-0.36.md。

## 0.35 紧凑项目栏与界面收敛

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。project_rail.go 改编 projects.go railView/railTab/railDrop/move/projectWords；测试扩展 projects_test.go 的 rail、后台任务、保持编辑器与排序场景。MANA 保留单窗口和独立 worktree，会话头像沿用同一栏，白点表示未保存、数字表示待处理提醒；既有展开导航和创建会话入口保留。ProjectTabs 偏好控制紧凑/展开布局，新配置默认紧凑，已有偏好保持。

State.manaProjectOrder 保存路径顺序，最多从保存项恢复 64 个、不保存命令/正文。新增目录先作为元数据，首次选择/本地自动恢复仍走异步 resolveFolder 校验，拒绝 .git/逃逸入口；远程元数据不自动连接，CLI/已选会话优先。坏 state.json 拒绝覆盖并恢复排序，保持 Sessions/Review/Columns/TerminalPanel。完整跨窗口合并与自定义项目图标继续迁移。

icons.go 提取原 icons.go 的七个 Lucide 小图标以及 view.go iconButton，路径未修改；只把调色板字段适配到 MANA。Go helper 为 Mayoi MIT，图标为 Lucide ISC / Feather MIT，完整官方许可证另行保留并随分发复制。许可证固定来源 lucide-icons/lucide `e715245d62667c800e7f54c94b1b023692e900a3:LICENSE`，SHA-256 `b495047bd93a9b06913511076f504daba17d5bbeb3e0650f3bb53a4220329c57`。不导入 Mayoi 品牌或应用插画。

文件工具栏使用项目短名和完整路径 tooltip，保留所有按钮/快捷键/可访问标签，减少长路径溢出。运行中 agent 收敛禁用的启动控件，Configure/Expand 继续可用。补具体终端关闭后的焦点恢复、普通仓库最大化、栏内 agent Expand 保留 VT、键设置中禁止关闭隐藏终端，以及显式 --repo 优先于旧会话选择。另修复 0.34 CI 暴露的 macOS Ctrl 反引号路由遗漏与 MyGo deferred PTY 启动取消过早 Done。third_party/mygo/plugins/terminal/terminal.go 在未发布进程被关闭时排空输出，沿用两秒 hangup/kill 并等待真实退出；私有 startPTY 测试注入在 spawn/发布间确定性暂停。原行为通过 Go overlay 复现 Done 早于退出，修复后三轮通过。应用对已启动和关闭中的 VT 保留运行期目录登记，退出前继续索引/hunk/回退保护，结束后清理；不把运行期句柄写入会话数据。测试/原生 smoke/体积和性能见 docs/validation-0.35.md。

## 0.34 编辑区多终端与关闭重开

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。继续改编 panel.go newTerminalTab/terminalToColumn/removeTerminal、reopen.go 的 termDir 元数据与恢复、columns.go 标签选择/相邻栏移动、platform.go shellSkips/shellSkip；terminal_keys.go 保留 MIT。测试扩展原 app_test.go TestReopenClosedTerminal / columns_test.go TestTerminalInAColumn 与已导入的终端/审阅测试夹具。

MANA 按工作区保存终端身份与上限，多终端同栏共享布局、各自保留 VT/进程；构造仍异步，焦点绑定具体目标。关闭编辑区 shell 只保存目录和位置，重开默认 shell；关闭受管理 agent 标签返回面板并保留进程。布局恢复 shell 为独立就绪入口，不自动执行命令；保留旧 Terminal 标记的 agent 行为。

Windows Ctrl W 原生回归复现外层全局关闭快捷键截走 shell 输入，现按实际终端焦点过滤外层快捷键，复用 Mayoi shellSkips，缓存解析。macOS 在无原生菜单路径下补 Command 与 Ctrl Tab 的 UI 路由，Ctrl 行编辑键继续给 shell。输入、评论发送和 SSH 粘贴保留目标/目录/generation 保护；提醒按真实事件计数，清除 owner 与子终端一致。完整拖放/任意混合排序、面板恢复及自动恢复进程继续迁移。验证见 docs/validation-0.34.md。

## 0.33 独立工作区终端

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。terminal_shell.go 改编 panel.go 的 startTerminal/spawnTerminal/newTerminal；terminal_scope.go 与输入路由改编 panel.go/keymap.go 的 keyTerm 身份。保留 MIT 声明。复用已有 Ghostty 启动、字体/主题、SSH TerminalCommand 和原生剪贴板；不创建伪 checkpoint 或替换 agent 会话。MANA 加入工作区最多 16 个 shell、owner/目录/generation 校验、晚到构造结果关闭、独立关闭及重叠目录的进程保护。

面板可选择现有 agent 或独立 shell，移动继续复用 VT/进程。主题热更新和 SSH 断开覆盖所有终端；退出仅通知所属会话，不对 shell 调用会话存储刷新。保存的 TerminalKind 区分 shell，当前重启不恢复 shell，也不自动启动 agent。实际本地双 shell 回归由既有原生终端测试场景扩展；完整结果见 docs/validation-0.33.md。

## 0.32 会话终端右侧锁栏

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。terminal_columns.go 改编 columnlock.go terminalToLockedRight/moveTerminalToLockedRight 与 panel.go terminalToColumn/terminalToPanel；保留 MIT。复用原有会话、Ghostty VT 和进程，移动不调用 launch/terminal.New；面板与栏只显示一个视图。已有文本栏保持共享缓冲，锁栏仍避让隐式文件打开。终端栏复用返回面板和锁栏空位，不重复创建同一会话终端。

Column/Tab.Terminal 保存位置；恢复仅重新关联同一工作区的已加载会话，不自动启动 agent，重复终端标记不产生多视图。活动终端栏不提供隐藏文档为当前文档，移动保留 generation、输入、会话目录和脏缓冲/Git 保护。用户返回编辑器时取消旧的待焦点请求；关闭最后文档可显示同栏终端，含锁栏时保留工作栏。

真实 VT/内存连接测试覆盖移动、返回、单次输入、画布边界、焦点切换、现有面板、布局恢复与不启动进程。原生 smoke 增加实际运行的演示进程跨栏往返并检查同一 VT/generation/running，保留原自动 diff/回退闭环。当前接入现有会话终端；完整多终端创建、终端关闭历史/拖放及全部跨类型标签继续迁移。见 docs/validation-0.32.md。

## 0.31 文件与搜索侧栏

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/file_sidebar.go` 改编 view.go 的 toggleSidebar/toggleSidebarRight/splitter，复用已导入 settings.Layout；保留 MIT。file_sidebar_view.go 仅从 MANA 原 files.go 提取已有文件树/搜索，不引入第二套文件逻辑。编辑区与侧栏使用固定 key，在隐藏或左右重排后保留视图，并继续使用已有重挂载选区恢复。

MANA 增加可聚焦的分隔条、左右键调宽、160–600 限额及按可用宽度约束。隐藏/宽度按工作区保存，SidebarRight 为全局偏好。单独合并 Layout，全部旧标签不可用时也不覆盖 Columns/Review/TerminalPanel；坏 JSON 拒绝覆盖。Explorer/Search 打开侧栏，输入控件可用全局键；Windows/Linux 的 Ctrl B 只在聚焦的 Vim 编辑器、VimCtrlKeys 开启时让给 Vim。

当前接入文件/搜索侧栏；项目/会话导航及 SCM 的完整统一布局仍继续迁移。测试覆盖隐藏释放编辑宽度、共享脏缓冲、鼠标/键盘调宽、右移、偏好/状态、绑定覆盖、Vim 与搜索输入框、不可用标签及坏状态。见 docs/validation-0.31.md。

## 0.30 重开关闭标签

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/reopen.go` 改编原 reopen.go 的 closedTab/rememberClosed/reopenClosed/closedColumn，保留 MIT。文本/图片关闭历史上限 30 条，按工作区隔离，仅记路径、原栏/顺序、权重、选区/滚动、预览及当前代换行选择。未确认的脏关闭/取消不进入历史；确认丢弃后重开磁盘正文，不复活丢弃文本。文件删除操作不记为用户关标签。

保留 MANA 异步 IO 和路径验证。后台打开完成后复核源操作锁、工作区/栏/当前标签和 generation；取消/导航使旧结果失效，关闭未发布文档并保留描述。仍打开的文件复用共享缓冲/撤销，不重读覆盖脏正文；原栏已移除时在原位置重建，历史中同栏的其他条目跟随新栏。不可用文件跳过，所有失败报告错误。快捷键 Ctrl/⌘ Shift T 在空编辑区仍可用，命令宏等待读取并跟随自己恢复的栏。当前不包括终端/diff 关闭历史，也不持久化关闭历史。

验证场景从 Mayoi app_test.go 重开文件/图片/预览及分栏改编，并补 MANA 脏缓冲/取消/范围保护、宏与系统 SSH，见 docs/validation-0.30.md。

另外直接编译固定 Mayoi 未修改的应用/原 editor_bench_test.go，用临时 modfile 指向同一 MyGo fork，和冻结 MANA 0.29 顺序测量 headless 单文件空闲/滚动帧。此为有限场景比较，布局与功能接入程度不同；没有将基线源码/测试二进制作为产品代码导入，也不宣称完整性能对齐。条件与全部样本见 docs/performance-frames-2026-10-18.md。

## 0.29 锁栏与标签换行

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/columnlock.go` 改编原 columnlock.go 的 fileColumn/toggleColumnLock，保留 MIT：隐式文件打开绕开锁栏，显式选择/移动仍可进入；锁栏清空后保留，无工作栏时在左侧创建。使用既有共享文档和异步 open，不把锁栏当作只读文件。MANA 的八栏上限要求保留一个工作栏；全锁的旧布局在上限内恢复一个工作栏。布局继续复用 Column.Locked/FileColumn。

editor/views.go 的独立 wrap/WrapGen 与命令 view.wordWrapTab 改编原 wrap.go 的 wraps/toggleTabWrap 及 columns.go ownWrap；仍调用已迁移原生换行几何。全局 WordWrap 变化后标签重新跟随全局；Fork 继承当前选择，之后每视图独立，恢复时复制指针值。全局修改会刷新布局持久化，隐藏标签不残留旧代选择。暂不宣称 diff 标签独立换行完成。

原生 UI 测试从 columnlock_test.go/wrap_test.go 的场景适配，覆盖文件打开目标/焦点、空锁栏、重启、上限、Alt+Z、全局变化及多视图；修复分隔条不应抢焦点、空栏焦点和切栏键先于文本导航。见 docs/validation-0.29.md。

## 0.28 文件布局恢复

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/layout.go` 改编原 `cmd/mayoi/columns.go` rememberTabs/restoreExpanded/restoreTab/restoreEditor/restoreTabs，复用已导入 settings.Column/Tab/Session 结构；保留 MIT。editor 的 ViewState/RestoreViewState 提取原选区截断和滚动恢复，应用保存各视图、当前栏、栏宽、图片标签、Markdown/SVG 预览和展开目录。

MANA 将恢复读取改为两个后台 worker，UI 线程一次应用，重复文件只打开一个共享缓冲；旧任务通过 generation/关闭/取消检查丢弃并关闭未发布文档。目录和文件重新经过工作区/VFS 校验；拒绝越界、Git 元数据与逃逸链接。图片恢复缓存上限 128 MiB，淘汰后保留标签并按需重载。最多恢复八栏、256 个唯一文件及 256 个目录。

布局变动 250 ms 去抖，关闭窗口前冲刷已变更状态；只写 state.json 的布局字段，保留 Review/TerminalPanel，不序列化未保存正文。不自动重启 agent。取消或全部文件不可用时保留旧布局，显式打开成功或 Retry 后继续；损坏状态拒绝覆盖。当前恢复文本/图片，不宣称 diff/终端跨类型栏恢复、拖放与锁栏已完成。验证见 docs/validation-0.28.md。

## 0.27 共享文档与文本分栏

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`internal/mayoi/editor/views.go` 与 api/document/view 的改动复用原 `cmd/mayoi/document.go` newEditor/release/main 及 `columns.go` splitRight 的共享 document / 独立 editor 结构；Root、Saving、Conflict/Missing 提升为共享 API 状态，primary 只做工作区缓冲登记，不因一个视图关闭而关闭 highlighter。复用原 editor.go 的 resync/parked/setSelection/inView/offsetInView 思路，保留非活动栏的逻辑光标和视口，以及重新挂载后的选区。帧检查沿 view.go 的 c.Now/shownFrame；共享状态全部在 UI 线程变更。

`cmd/mana/columns.go` 改编原 columns.go 的文本分栏、激活、循环焦点、标签移动/目标去重和空栏移除；分隔条沿原 view.go splitter/列权重。`column_view.go` 从已有 MANA 单编辑区提取，不复制另一套编辑器；文件/Git 锁、快捷键、Vim、查找、评论、两类预览继续调用原接入。共享缓冲归属检查和 canonical disk/autosave 调度保持一个文件的一份 IO/冲突状态，异步打开绑定原栏，关闭后不重建旧栏。

此批首先接入最多八个文本栏，图片仍使用现有完整查看区；不宣称原 Mayoi 全部跨类型拖放/锁栏/终端分栏和布局恢复已完成。核心/UI 测试覆盖共享编辑/撤销/保存期间继续编辑、独立光标/滚动、背景视口停放/恢复、只读锁/冲突、primary 视图关闭后脏缓冲仍阻止 Git、当前栏保存、异步打开、拖动调整和移动目标去重；记录见 docs/validation-0.27.md。

## 0.26 SVG 预览

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/svg.go` 改编 `cmd/mayoi/viewer.go` followSVG 与 `viewer_test.go` TestSVGPreview，保留 MIT。使用同一 MyGo ui.ParseSVG 和已迁移 imageview 的几何/绘制；MANA 以源代码/预览分栏接入现有文件缓冲，将解析移到 worker，250 ms 去抖、单 worker、不可变文本快照、generation/版本与关闭状态检查，坏输入保留上一张有效 SVG。

增加 2 MiB 文本限额、有限正数尺寸验证，保留 float32 小数尺寸；不引入 WebView 或额外浏览器渲染器。SVG 支持范围沿用固定 MyGo（不含 SVG 文本、嵌入图片、pattern、marker、filter）。图片与 SVG 的自定义键绑定各自 viewer 身份，宏等待 SVG 解析，关闭/重命名/Save as 取消旧任务。

原生 UI 回归覆盖未保存更新、无效/恢复、分栏画布的实际尺寸、缩放、旧快照丢弃、关闭、尺寸/大小限制和宏 open→preview→zoom；截图检查实际复现并修复 percent 尺寸在自动 flex 栏内导致画布为零的问题。原生 smoke 增加隔离会话 SVG 的打开、未保存更新、undo 与源目录/另一会话不出现该文件的检查，结果见 docs/validation-0.26.md。

## 0.25 原生图片查看器

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`internal/mayoi/imageview/view.go` 提取 `cmd/mayoi/viewer.go` 的 fitScale/maxScale/scaleIn/place/zoomAt/zoomBy/viewerInput/checkers/checkTileOf/intersect，保留 MIT；viewerView 绘图适配导出的 MANA palette，无上游图标/品牌。`load.go` 改编 readImage/decodeImage，先校验工作区及解码尺寸，再创建位图；与原上游对大图先解码再缩小不同，MANA 当前对超限图明确拒绝。

`cmd/mana/images.go` 接入原 open/reload/zoom/tab 行为，沿用已有 VFS 与 editor.ValidatePath，后台 worker 不更改 UI 状态。每工作区最多两个解码任务、128 MiB 非活动位图缓存；保留标签/缩放状态，重新激活时加载。文件树更新、既有重命名/删除与当前文档命令接入图片，隐藏文本不能因图片快捷键而被编辑。宏等待当前图片读取，自定义键绑定原 viewer 身份。

核心和应用测试改编原 `cmd/mayoi/viewer_test.go` 的打开/重复打开/缩放/滚动/拖动/磁盘跟随场景；测试保留原注释所述 Tester 滚轮不携带修饰键的约束，通过显式 InputEvent 验证修饰滚轮。MANA 新增解码前限额、范围、真实系统 SSH、脏缓冲保持、重命名/关闭旧结果、两 worker 排队和缓存淘汰。SVG、图片标签完整布局持久化和超限大图继续迁移，记录见 docs/validation-0.25.md。

## 0.24 终端面板与异步结果保护

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/terminal_panel.go` 改编 `cmd/mayoi/view.go` main/splitter 与 panel.go 的高度约束、顶部拖动、隐藏/最大化。保留 MIT，使用原有会话终端，不另造终端核心。MANA 增加分隔条焦点/键盘微调、按工作区持久化的 manaTerminalPanel 字段，释放拖动后保存，合并已有 Session/Review 状态；旧文件缺字段保持默认。坏 state.json 保留并报告失败。

0.22 CI run 39035966242 macOS/Linux 成功、Windows 应用测试出现评论复制和保存后 diff 等待失败。MANA 修复评论 revision（用户修改）与 gen（含后台定位）混用导致合法复制丢弃；保存完成主动请求匹配会话 diff，不仅依赖文件系统通知。重复三次原失败场景通过，新增隔离监视目录的测试验证保存请求。继续保留真实用户修改时的过期结果保护。

原生 UI 测试覆盖拖动/键盘调整、隐藏/最大化/恢复、原 terminal/generation/未保存缓冲保留、工作区隔离、持久化、评论保留和损坏状态拒绝。完整终端标签/分栏尚未迁移，结果见 docs/validation-0.24.md。

## 0.23 命令宏与参数动作

固定 `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/key_macro.go` 改编原 `cmd/mayoi/keymap.go` 的 runCommands/chainStep/pumpChain；`key_arguments.go` 改编 vscode.open、Explorer 文件命令参数处理，保留 MIT 头。`key_macro_test.go` 参考原 keymap_test.go 的 runCommands/open 场景，接入现有原生 UI 和真实临时 Git 仓库。

MANA 的宏等待现有异步打开/保存、任务与 SCM 刷新，确认框暂停后续步骤；失败/取消停止，已完成步骤保留。与上游跳过未知命令的行为不同，此处遇到未知命令即停止，以避免继续写入。限制每层 256、总计 1,024 步，防止嵌套无限扩展。每步通过 UI 队列推进，避免同帧重建重复推进；原工作区和终端 generation 约束仍保留。应用错误状态统一经 reportError 计数，使异步失败能终止等待中的宏。

文件参数调用现有 editor.Open/VFS 及确认流程，保留工作区范围、Git 元数据、symlink、脏缓冲和运行中 agent 保护。当前只开放工作区内路径，不宣称任意外部文件已支持。验证覆盖嵌套 open/type/save、保存后 stage、保存冲突不暂存、未知/缺失/元数据文件停止、取消创建、作用域/预算、真实 VT 进程替换，以及中文/空格 file URI 与 Explorer 目标。详见 docs/validation-0.23.md。

## 0.22 快捷键配置与焦点路由

固定 `119343b4458453c0a52f9bce8238fc5903cd9eff`。继续复用已导入 `internal/keymap` 的 JSONC、按键/组合键、when、Lookup/Removal/Last/Watch。新 `cmd/mana/keybindings.go` / `keybindings_settings.go` 改编原 `cmd/mayoi/keymap.go` keyPlace、takeKeys/keyInput/keyStroke/windowKeys、whenContext、commandNames 与 load/open 流程；`key_aliases.go` 原样提取 vscodeCommands 映射，保留 MIT。只有已接入的 guarded registry 命令实际运行，未实现的参数动作不会伪装为成功。

MANA 使用原生配置面板编辑 JSONC，复用 settings.persistJSON 原子写入，保存前复核外部修改；坏解析/规则保留上一份有效 map。面板自身不运行自定义字符键，模板注释改 MANA 名称。编辑器 API 接入路由、暂时文本阻止、只读查询与按选区插入；先保留文件/Git 输入锁，再处理自定义键，随后原有 Vim/编辑逻辑。所有应用输入框、树、diff、终端和窗口路由分别标记焦点。别名表按命令预索引，默认编辑键只解析一次，空 map 跳过额外输入回调。

排队动作绑定原项目/文档与 terminal pointer/generation，切换工作区取消旧组合键；窗口失焦清除 held/chord。测试改编原 `cmd/mayoi/keymap_test.go` 的编辑器组合键、输入框、不泄漏字符、覆盖/移除场景；MANA 补充实际 VT、锁、外部保存冲突与热加载、跨文档/项目/进程保护。完整 runCommands 宏、vscode.open 与文件参数动作仍待迁移。

补测先复现提交消息框抢先处理已重绑的 Ctrl/⌘ Enter、原生 Outline 抢先处理已重绑的 Right。MANA 默认提交/保存/选择器快捷键逐个让位，并为文件树接入原生选择/焦点与 Enter 打开。固定 MyGo 的 ui/handler、element、context、runtime、input、api_gen 增加显式 opt-in HandleKeyFirst，仅在聚焦且非 disabled/inert 元素上先试用户 keymap；返回 false 保留原先顺序，文本/IME/keyup 继续 HandleInput，过渡快照不保留该回调。编辑器仍先检查活跃文件锁。实际 UI 回归覆盖方向键覆盖及原生回退、Escape 仅取消组合键、覆盖提交键不提交；详见 third_party/mygo/MANA_PATCHES.md。

文件树名称点击同步行选择、目录展开/收起与 Enter 打开改编原 `cmd/mayoi/sidebar.go` 对应流程，补齐原 MANA 只处理文件名点击的接入。原生列表保持未映射方向键；Explorer 命令请求焦点。打开文件/搜索/SCM 关闭偏好面板，隐藏 diff 不参与评论选区。

## 0.21 终端剪贴板与远程上传

固定 `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/terminal_clipboard.go` 改编原 `cmd/mayoi/transfer.go` terminalPaste/uploadPaths/quotePaths/transferStatus 与 `filedrop.go` shellQuote，保留 MIT；复用已导入 `internal/remote/transfer.go` Conn.Upload、临时目录、tar 流、进度和取消。支持本机文件/文件夹及纯 PNG 向 SSH 终端上传；跨主机复制与通用文件传输 UI 仍待接入。

MANA 使用 OnPaste 收到的明确 Data 快照，PNG 校验/临时文件写入在 worker，单张 32 MiB；本地临时文件私有并在结束后删除，远端文件供目标程序继续读取。完成时严格检查原 session、terminal 指针、generation、存活状态与 bracketed paste，不追加 Enter；不在不支持时裸发送多行。退出/重启/断线取消上传，其他会话不受影响。原生 ClipboardAsk 和 OnPasteStatus 接入，不修改 MyGo 剪贴板协议；本地截图走已有 Ghostty 协议。测试用实际 DLL、内存连接与临时系统 OpenSSH，包含本地空粘贴触发、远端字节/特殊文件名、取消、旧 generation 和 OSC 52 Allow/Deny。未请求模型。

`internal/sshtest` 将临时主机 TMPDIR 指向其私有测试目录，上传夹具随测试清理，不使用外部主机。完整终端布局、跨主机传输和平台实机图片验收继续进行。

## 0.20 随包原生库分发配置

Mayoi 基线不变。MyGo 固定 f58e5a0d8ba9，`plugins/terminal/internal/library/library.go` 的 download 原函数移至 `download.go`，默认行为不变；`mana_bundled` 标签改用 `download_bundled.go`，正式程序缺库时提示恢复分发文件。保留显式环境路径、资源/程序旁/缓存查找，构建脚本继续下载并核对固定 SHA-256 后附带原生库。该标签仅排除运行时开发下载路径，不关闭 Go 内联，不改变 UI、VT 或 SSH 协议。详见第三方补丁记录与 0.20 验证。

构建脚本与 CI 使用同一标签，新增依赖包测试验证缺库不发 HTTP 请求、错误可操作以及显式覆盖路径。分发来源摘要和许可证继续保留，完整逐文件历史在本文件；不宣称全部性能已对齐 Mayoi。

## 0.19 行内评论、范围摘录与导航

固定 `119343b4458453c0a52f9bce8238fc5903cd9eff`。`internal/mayoi/reviewnote/excerpt.go` 改编原 `cmd/mayoi/review.go` excerpt；`note.go` 增加原 byPlace / stepIn。保留 MIT，摘录复用已有 diff 的 unified 行，不重新比较文件；MANA 增加版本边界、20,000 行与字节限额。RelocateIn 保留最近匹配及平局取较早位置，慢路径改 KMP，增加随机参考对照和极端持久化行号测试。

`cmd/mana/review_inline.go`、`review_selection.go`、`review_editor.go` 参照原 review.go 的行内卡片、commentDiff/copyExcerpt、goToNote/stepReviewNote、followNote 流程；`internal/mayoi/editor` 接入原生行旁提示和菜单。MANA 保留基础 diff 行索引，卡片加入行内可变高度；按工作区、Session/Unstaged/Staged/Commit 与新旧侧过滤，异步快照及 generation 检查防止过期定位覆盖新编辑。未找到原文保留引用，未保存缓冲不写盘。导航使用既有 CommitInfo 和 SCM key；仅展开目标折叠区。没有导入上游品牌或图标。

`review_follow.go` 为 MANA 后台定位适配，`review_inline_test.go` 覆盖版本隔离、历史/删除侧跳转、未保存标记、折叠展开、Shift 鼠标/键盘范围与混合摘录；核心摘录/定位测试独立运行。0.18 三平台 CI run 39023308806 已通过。完整 Mayoi 功能与性能对照继续进行。

## 0.18 审阅评论基础

固定 `119343b4458453c0a52f9bce8238fc5903cd9eff`。新 `internal/mayoi/reviewnote/note.go` 提取原 `cmd/mayoi/review.go` 的 note identity、relocate/relocateIn、where/ref、fence、formatReview、restoreReview；保留 MIT，字段通过既有 settings.ReviewNote 持久化。`note_test.go` 改编原 `cmd/mayoi/review_test.go` TestRelocate/TestFormatReview。MANA 增加极端持久化锚点的溢出/搜索边界，保留原片段与 outdated 标签。

`cmd/mana/review_comments.go` / `review_comments_view.go` 适配原 editorExcerpt、startDraft/saveDraft、copyReview/sendReview、clearReview/restoreNotes 的流程；原生浮层与命令/文本菜单接入 MANA 的源目录和会话。settings.ReviewNote 增加可选 ID/Layer，使用 settings.Session.Review 保存，坏 state.json 不覆盖；清理最近项目保留未发送评论。旧数据字段不删除。磁盘/SSH 读取转入 MANA 后台任务；复制带代码围栏和位置，粘贴绑定同一会话与进程 generation。

固定 MyGo f58e5a0d8ba9 的 `plugins/terminal/paste.go` 增加 MANA PasteDraft：仅 bracketed paste 模式排队 Ghostty 编码，不加 Enter、不回退为裸多行输入；普通 Paste/PasteData 保留。来源和局部补丁详见 `third_party/mygo/MANA_PATCHES.md`。实际 VT + 内存连接回归检查编码、终止序列过滤与目标变化，无 shell/模型请求。此批不宣称上游全部评论交互已迁移：行内卡片、完整 diff 范围选择与评论导航继续进行。

## 0.17 源文件撤销与 Git 操作状态保护

固定 `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/scm_discard.go` 的文件 discard/确认交互来自 `cmd/mayoi/scm.go`，保留 MIT 声明；接入 MANA 原有文档 IO 锁、目录范围与独立文件恢复。`internal/mayoi/git/git.go` 原 Discard 增加 literal pathspec；新 index_file.go 的普通 Git mode/大小/checkout filters 沿用 MANA 已有 `workspace/file_actions.go` wholeFileTarget 的做法，先准备内容再写工作文件，保留原始字节和暂存边界。

`internal/sourcecontrol/discard.go` 为 MANA 新增的源目录事务适配：真实 index 锁、替代 index、文件原始/目标准备、发布前记录、校验和与严格 Undo。16 MiB/文件，先支持 index 中的普通文件；未跟踪删除、批量 discard 和 symlink/submodule 仍保留缺口。不会将源目录伪装成 Store 受管会话。

`internal/mayoi/git/operation_idle.go` 状态名沿原 git.go InProgress，保留 MIT；MANA 改为读取 Git 目录并传播失败，再补 sequencer/bisect，用于不保存 Git 操作元数据的写路径。旧会话/SSH 的预览、hunk、组回退/恢复及 source index/commit undo、分支/Pull 加入检查，读取 diff 不受此限制。测试先复现 resolved merge 与预览后新增标记仍会改文件的问题，修复后拒绝；新增文件恢复、UI、实际系统 SSH 与损坏记录回归。

## 0.16 自动审阅布局与读路径优化

继续固定 `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/review.go` 的自动布局判定复用原 `cmd/mayoi/diffview.go` splits 的每侧至少 80 代码列规则，保留 MIT 声明；适配为 MANA 实际可用区域与字体字号。原生 RichText、词级缓存与 MANA 审阅模型继续沿用，增加行内/左右分别稳定的行 key，字体/字重/OpenType/行高偏好以及自动、行内、左右三种选择。设置变化不抹掉手动选择，除非修改默认布局。

`internal/workspace` 为 MANA 原有的会话/回滚层；本批仅将只读 ReadLayers/ReadReview/ReadDiff 改为共享读锁，所有创建、hunk 与回退写入继续独占。新增真实双 worktree 基准和读取与回退并发隔离回归；没有更改上游许可或会话数据格式。基准与平台/原生验证分开记录，不宣称整体 Mayoi 性能已对齐。

## 0.15 分支与网络同步

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/branchpicker.go` 复用原 `cmd/mayoi/branchpicker.go` 的分支列表、远端同名去重、当前分支优先、模糊选择和输入新名称创建流程；`branchpicker_test.go` 从原 `cmd/mayoi/git_test.go` TestBranchPicker 改编，保留 MIT 声明。MANA 使用已有原生浮层，绑定原工作区，增加仓库范围说明、打开/保存/脏缓冲与受管会话保护。

继续接入已经导入的 `internal/mayoi/git/git.go` BranchList、Switch、Fetch、Pull、Push。Switch/Checkout 保留被忽略文件，创建分支与 tag 使用参数分隔符；新增 branch.go 校验名称及查询 upstream。Pull 沿配置的 upstream fetch 后，固定目标提交做 ff-only merge，并明确 no-overwrite-ignore；Push 明确当前分支 refspec，避免 push.default=matching 推送其他分支。未增加强推或自动 stash。`internal/sourcecontrol/branch.go` 是 MANA 新写的预览复核和操作前 HEAD/index 记录；原生 switch/merge 自己持有 Git 锁，记录不宣称能自动恢复任意后续工作文件。

本批新增临时裸仓库网络测试、被忽略文件保护、过期 index/恢复记录失败拒绝、分支控件键盘与 Escape、受管会话/兄弟目录打开保护。现有系统 OpenSSH 与会话回退回归继续运行。完整历史操作、冲突操作和源目录 discard 尚待迁移。

## 0.14 Git 提交与撤销提交

继续固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/scm_commit.go` 的多行草稿、amend、缺少暂存时 stage-all、提交后清空/撤销后恢复草稿流程来自 `cmd/mayoi/scm.go` commit message / commit / undoCommit，保留 MIT 声明；增加打开目录外暂存路径披露、仓库审阅入口、工作区状态隔离和原生缓冲保护。

仍使用已导入的 `internal/mayoi/git/git.go` Commit；新 `internal/mayoi/git/commit.go` 复用原 `internal/git/git.go` UndoCommit 的父提交/浅克隆检查，保留 MIT，增加固定提交元数据、无工作区扫描的暂存路径查询和 expected-old-value ref 更新。`internal/sourcecontrol/commit.go` 为 MANA 新增 index/HEAD 恢复记录与操作适配，复用 0.13 的 index 锁和替代 index。原会话 owned/detached/组回退规则不改写。

`internal/mayoi/remote/path.go`、git.Contains、vfs/resolve.go 增加 MANA 远端 POSIX 范围比较，Windows 上也严格区分路径大小写与主机；新增边界回归。测试覆盖真实 Git hooks（仅自有测试脚本）、首次提交、amend、过期 index/HEAD/分支、外部锁、目录外范围确认、跨工作区草稿、旧会话回退兼容和实际系统 OpenSSH。网络推送、分支和完整冲突 UI 仍未标为完成。

## 0.13 源仓库 SCM 索引事务

继续固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`（MIT）。既有 `internal/mayoi/git/git.go` 的 Stage/Unstage 是原 `internal/git/git.go` 实现，本批增加字面路径、明确替代 index 与 context 环境；首次提交前的 Unstage 仅 index 强制取消，保留磁盘内容，并仅将 Git 的缺失 HEAD 状态视为空。`internal/mayoi/git/index.go` 是 MANA 新增的流式文件 hash、元数据读取与 index 解析接口。

`internal/sourcecontrol/` 为 MANA 新写的源目录索引事务和恢复适配层，围绕复用的 Stage/Unstage 操作增加锁、过期校验、范围约束、原始 index 恢复记录、损坏恢复拒绝和 SSH token 清理。`cmd/mana/scm_index.go` 为产品接线，控件位置和单文件/批量动作沿用原 `cmd/mayoi/scm.go` stage、unstage、stageAll / entryPaths 思路，保留改动前已导入源码的 MIT 声明。未将 source worktree 伪装为受管 agent 会话；源码目录与旧会话回退各用明确的权限与恢复入口。新增本地、实际 OpenSSH、真实控件和重叠缓冲保护测试；提交/分支、源目录 discard、完整冲突/更多 index 形态继续迁移。

## 0.12 会话整文件与批量暂存

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，MIT 声明保留。`internal/workspace/file_actions.go` 的 Git 操作沿用 `internal/git/git.go` Stage/Unstage/Discard，接入本项目既有 hunk 替代 index、锁与 journal 事务；整文件回退通过固定 tree 对象及 checkout filters 准备内容，适配新增、删除、二进制、CRLF 和缺失父目录。使用字面路径参数，批量操作仅覆盖受管会话根目录。`cmd/mana/hunks.go`、review.go、main.go 和 commands.go 为 MANA 控件与命令接线；新增测试及原 hunk/SSH 流程扩展验证数据保护。源目录写入、提交/分支及大仓库检查点限制尚待继续迁移，未标为完整实现。

## 0.11 SCM 浏览、分区 diff 与词级缓存

来源固定为 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，原始 MIT 声明保留。

| MANA 路径 | 原始路径 | 实际接入与改动 |
| --- | --- | --- |
| cmd/mana/graph.go、graph_test.go | cmd/mayoi/graph.go、graph_test.go | 保留完整提交图布局算法与测试主体，调整 Git 包命名空间 |
| cmd/mana/scm_groups.go、scm_graph.go | cmd/mayoi/scm.go groupStatus、graphColor、paintGraphRow | 保留分组与绘图主体，接入 MANA 导出的调色板；计算结果按工作区缓存 |
| cmd/mana/scm.go | cmd/mayoi/git.go refreshGit/refreshHistory；scm.go 分组虚拟列表 | 适配为各工作区独立的异步状态、历史分页、所有分支、提交详情与版本浏览；后台排序/图布局，关闭后取消查询 |
| cmd/mana/diff_words.go | cmd/mayoi/diffpaint.go 的每行对 words 缓存 | 同一模型共用两侧结果；增加 1024 对 FIFO 上限、2000 字节长行处理预算；不同 Git 层隔离缓存 |
| internal/mayoi/review/model.go | 延续此前导入的 diffrows/foldRows 模型 | 保留上游 peer 字段供行内词级强调；增加暂存/未暂存分区和独立折叠键 |
| internal/mayoi/git/git.go、vfs/vfs.go、remote/conn.go | 延续相同固定路径 | 增加目录范围查询、字面路径参数、所有者 context 取消，以及 VFS Git 环境重定向保护；SSH 单查询取消不切断共享连接 |

`cmd/mana/scm_read.go` 是 MANA 版本读取适配层；`internal/mayoi/git/object.go` 从本项目已有 workspace/layers.go 提取有界、固定 blob ID 的读取算法，共用于原有 hunk/diff 和新的可取消版本查询。源仓库浏览不执行 write-tree，不改动 HEAD/index 或未保存文档。暂存、未暂存和历史数据明确标注来源；源码树 SCM 写入操作仍继续迁移，既有会话 hunk/回滚入口保留原保护。

上游 Git Log 的“空仓库”分支仅将 HEAD 不存在视为空，取消/断线错误向上传递，避免误清空历史。范围查询避免打开子目录时扫描上层仓库的其他目录；测试夹具额外隔离开发环境的祖先仓库。新增测试覆盖字面目录名、空提交历史、进程取消、继承 GIT_DIR 等变量、blob 限流、同路径跨层折叠/词级缓存与源仓库只读校验。

## 0.10 普通目录、最近项目与 SSH 端口转发

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，MIT 声明继续保留。

| MANA 路径 | 原始路径 | 适配与状态 |
| --- | --- | --- |
| cmd/mana/ports.go | cmd/mayoi/ports.go | 端口提示、localhost 链接重写、端口菜单；明确绑定原主机，切换项目不改变目标；转发失败不打开本机同端口 |
| internal/mayoi/remote/forward.go、conn.go | internal/remote/forward.go、conn.go | 共用 Windows 无 ControlMaster / ConfigFile / keepalive 参数，隐藏 SSH 进程；并发转发去重、关闭竞态处理、停止时取消 SSH 子进程 |
| cmd/mana/folders.go、recentpicker.go | cmd/mayoi/app.go openFolder；recentpicker.go | 保留当前工作区并切换目录；沿用最近目录模糊匹配和选择；普通目录无需 Git，隔离 agent 会话仍须初始提交；目录边界保护和最近状态独立保存 |
| internal/mayoi/settings/persiststate.go | MANA 新增，复用 0.8 显式保存的原子写实现 | 状态不写入 preferences 文件；损坏设置不隐藏有效状态，损坏状态拒绝自动覆盖 |
| internal/mayoi/git/ | internal/git/ 全部 Go 源码及测试 | 为后续完整 SCM 准备的后端，尚未接入产品操作入口；命名空间适配，Windows worktree 路径归一；测试固定 core.autocrlf=false，Windows 非法路径夹具改为空格/Unicode，另保留特殊路径 NUL 解析测试 |

临时 SSH 测试服务增加 direct-tcpip 通道，仅允许回环目标，用于通过实际系统 OpenSSH 核对 HTTP 传输、重连和停止；该服务与凭据只用于测试，不链接到程序。没有新增代理协议或线上服务。普通目录不会绕开会话 worktree 与回滚的所有权检查。

## 0.9 编辑与导航迁移批次

来源继续固定 `119343b4458453c0a52f9bce8238fc5903cd9eff`，保留原始 MIT 版权和许可证。

| MANA 路径 | Mayoi 原始路径 | 适配 |
| --- | --- | --- |
| internal/mayoi/find/、editor/replace.go、findpaint.go；cmd/mana/find.go | cmd/mayoi/find.go；search.go replacementsIn | 提取正则/匹配/替换模板；基于完整快照保留边界与捕获组语义；异步扫描、版本校验、工作区隔离和单步撤销；可见区域高亮 |
| cmd/mana/commands.go、commandpalette.go、command_caps.go 与测试 | cmd/mayoi/commands.go、commandpalette.go、commandpalette_test.go、command_caps.go、command_caps_test.go | 共享带保护条件的命令入口；分组、模糊查询、最近使用；尚未接入的命令不注册；修复过滤/排序修改缓存的问题 |
| internal/mayoi/keymap/ | internal/keymap/ 全部 Go 源码及测试 | 保留 JSONC、条件、组合键解析；目前只将 ParseAccel 接入默认快捷键，自定义绑定交互继续迁移 |
| internal/mayoi/editor/transforms.go、bracket_command.go、commands.go | cmd/mayoi/keymap.go toCamelCase/camelCase/sortLines；editing.go goToBracket | 提取既有编辑操作并接入命令面板、只读保护及单文档历史 |
| cmd/mana/fileops.go | cmd/mayoi/sidebar.go askNewEntry/askRename/renamed/newRemoteEntry/trash | 本地系统回收站、远程显式删除；复用工作区路径保护、独占创建、保存校验；重命名保留缓冲和历史；脏缓冲及运行中的 agent 阻止删除 |
| internal/mayoi/symbols/；cmd/mana/symbols.go | internal/symbols/ 全部源码及测试；cmd/mayoi/symbols.go documentSymbols 和 quickopen.go quickSymbols | 原算法保留，异步不可变快照与版本缓存；符号选择、Unicode 和 Markdown 标题导航 |

文件操作 UI、共用 ResolvePath 接口和新增集成保护测试为 MANA 接入代码。VFS Create 增强为独占创建，防止覆盖并发写入者。MyGo 的原生文本回调补丁及原因单独记入 third_party/mygo/MANA_PATCHES.md；新增跨帧锁与中文/emoji 组合输入回归。当前 Save As 限于工作区内新路径，完整 untitled/任意文件路径、全局替换、自定义键位等仍在清单中，不标为完成。

## 0.8 主题与基础设置

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，原始 MIT 版权和许可证保留。

| MANA 路径 | Mayoi 原始路径 | 适配与验证 |
| --- | --- | --- |
| internal/mayoi/theme/palette.go、apply.go | cmd/mayoi/theme.go 调色板/derive/paletteFor/themeSource/applyTheme；panel.go termTheme | 导出字段和选择器、应用当前 context；固定 Hex 色改为等值 RGB，减少初始化解析；未导入品牌素材 |
| internal/mayoi/theme/upstream_test.go | cmd/mayoi/theme_test.go contrast/TestButtonContrast | 保留全部主题的按钮/正文对比度测试主体，适配导出名 |
| internal/mayoi/settings/ | internal/settings/settings.go、settings_test.go | 完整存储/迁移/热加载模型；增加显式保存错误返回、原子写、无效 JSON 加载保护、减少动画偏好和 Windows 路径归一；TestSessions 夹具改用平台分隔符 |
| internal/mayoi/editor/font.go、geometry.go | cmd/mayoi/editor.go 字体度量；wrap.go geometry | 保留字体测量/Tab/行号与换行几何；接入独立 Document，动态字号和字重，更新 Vim 滚动行高 |
| cmd/mana/rain.go | cmd/mayoi/rain.go | 保留算法，接入欢迎页、聚焦与减少动态效果控制 |
| cmd/mana/autosave.go | cmd/mayoi/autosave.go 的延迟/版本校验/失焦保存生命周期 | 按 MANA 工作区隔离，复用既有冲突保护保存接口；关闭/丢弃缓冲不再自动写入，回滚锁与断线阻止写入 |
| cmd/mana/settings.go 的 terminalFont | cmd/mayoi/panel.go termFont | 保留字号与字体回退规则，实时更新已有终端，不重启进程 |

原生设置面板和旧 editor.json 的迁移接入为 MANA 新代码。Markdown 和两种 diff 使用主题调色板，设置单独存储，不改动 agent、会话和恢复检查点格式。完整基线差距按 `docs/mayoi-parity.md` 的 120 个原始命令继续推进；此批不代表已完成全部功能和性能对齐。

0.7 的 `internal/mayoi/remote/transfer_test.go` 同步调整上游 `TestWriteFileIf`：保留无 stamp 创建文件测试；有 stamp 的文件被删除后必须返回 ErrChanged 且保持删除，匹配 MANA 的冲突保护。

0.7 延续相同固定 commit，开放此前作为依赖保留的 SSH/VFS。`internal/mayoi/remote/{conn,fs,path}.go` 保留 MIT 头，新增 Windows 系统 OpenSSH（无 ControlMaster）、隐藏子进程、严格会话目录终端、系统分隔符虚拟路径及同目录原子写入/删除冲突校验。原始路径仍为上游 `internal/remote/`。POSIX 继续使用上游连接复用与 framed shell 协议。

`editor/{api,document}.go`、`search/core.go`、`markdown/{preview,view}.go` 改为通过已有 VFS 读取远程数据；新增 `vfs/resolve.go` 是 MANA 的工作区、.git 与符号链接保护层。`cmd/mana/ssh.go` 和 `internal/workspace/ssh.go` 是 MANA 接入代码，复用上游 Conn/ConfigHosts/TerminalCommand，加入连接 UI、重连提醒、远程独立 worktree、三层 diff 和带检查点的 hunk 操作；未复制上游品牌与素材。`internal/sshtest/` 是本项目的临时 SSH 协议测试服务，仅用于测试，不打入应用。验证详见 `docs/validation-0.7.md`；早期章节的“本轮未开放 SSH”描述对应当时版本。

| 项目 | 内容 |
| --- | --- |
| 上游仓库 | https://github.com/sorrycc/Mayoi |
| 初始分析与迁移基线 | 119343b4458453c0a52f9bce8238fc5903cd9eff |
| 原始版权 | Copyright (c) 2026 chencheng <sorrycc@gmail.com> |
| 上游许可 | MIT，完整原文保留在 licenses/Mayoi-LICENSE.txt |
| 当前状态 | 0.7 已接入跨平台 Remote SSH；已导入文件树、索引、基础编辑、全局搜索、左右 diff、hunk、Markdown 预览和基础 Vim；没有导入品牌或美术资源 |

当前 MyGo 运行时固定为 sorrycc/mygo 的 f58e5a0d8ba9 修订，源码子集保存在 `third_party/mygo`，通过 go.mod 的本地 replace 引用。保留运行时 Go/汇编源码、嵌入资源、模块元数据和 MIT LICENSE，省略 CLI、示例、文档、上游测试及测试夹具。功能补丁位于 `internal/text/dwrite_windows.go` 和 `internal/text/pango_linux.go`：分别保留 DirectWrite 和 Pango 不绘制的 Tab 字符宽度及光标几何，修复零宽缩进；不修改文件里的 Tab 字节。来源、差异和验证见 [MANA_PATCHES.md](third_party/mygo/MANA_PATCHES.md)。它是独立的第三方依赖，许可与 Mayoi 应用源码分开记录。

## 迁移顺序

1. 固定并获取上游基线，保留原始来源和许可证，先构建和运行其测试。
2. 优先迁移文件与文档模型、基础编辑、文件树、快速打开和全局搜索。
3. 迁移聚合 diff、左右对照、hunk 操作及现有 review 交互。
4. 迁移 Markdown、常用 Vim、终端布局、设置与主题；分别检查资源的来源与许可。
5. 补齐 Windows Remote SSH，并在 Windows、macOS、Linux 验证核心工作流。
6. 将现有会话分组、配置启动、自动刷新和可恢复回退接入基线，避免维护两套相同的基础能力。

## 每次导入的记录规则

每次复制、改写或合并上游模块时，在下表增加实际记录，并在提交说明中写出上游仓库、准确 commit 和原始路径。派生文件保留原有版权与许可证声明；必要时增加来源注释和本项目修改说明，不把上游作者替换成 MANA 的作者。

升级基线时记录旧、新 commit 以及验证结果。主题、图片和品牌资源单独核对，不因为应用代码采用 MIT 就假定所有外部素材具有相同授权。

| MANA 路径 | Mayoi 原始路径 | 上游 commit | 本地修改 | 验证 |
| --- | --- | --- | --- | --- |
| internal/mayoi/workspace/ | internal/workspace/ 全部 Go 文件及测试 | 119343b4458453c0a52f9bce8238fc5903cd9eff | 调整 import；索引先验证 Git worktree；非 Git 测试隔离祖先仓库 | 原有树监听、索引、fuzzy 排序、glob 测试 |
| internal/mayoi/highlight/ | internal/highlight/ 全部 Go 文件及测试 | 同上 | 调整 import 和来源头 | 原有分词、高亮、缓存测试 |
| internal/mayoi/vfs/ | internal/vfs/ 全部 Go 文件及测试 | 同上 | 调整 import 和来源头；保留 Windows 隐藏子进程支持 | 原有 VFS 测试 |
| internal/mayoi/remote/ | internal/remote/ 全部 Go 文件及测试 | 同上 | 调整 import；测试路径斜线归一；Windows 跳过依赖 POSIX fake SSH 的测试 | 解析与配置测试；真实 SSH 测试需环境变量 |
| internal/mayoi/editor/history.go、autoclose.go | cmd/mayoi/history.go、autoclose.go | 同上 | 提取为 editor 包 | 移植的输入、补括号、撤销测试 |
| internal/mayoi/editor/editing.go | cmd/mayoi/editing.go | 同上 | 保留独立编辑算法；移除 app 键路由和依赖装饰层的 goToBracket | 缩进、换行、Home 与撤销测试 |
| internal/mayoi/editor/document.go | cmd/mayoi/document.go 的读取、新建、编码、保存、宽度计算部分 | 同上 | 精简为独立文档；新增磁盘 SHA256，用于保存冲突检测 | CRLF、Unicode、保存中继续输入、冲突测试 |
| internal/mayoi/editor/view.go | cmd/mayoi/editor.go 的文本区域生命周期、editing.go 键路由 | 同上 | 适配 MANA 布局、高亮颜色和行号；保留连续输入分组语义 | 真实 TextArea headless 输入测试 |
| internal/mayoi/editor/upstream_test.go | cmd/mayoi/editing_test.go | 同上 | 独立 harness；保留 TabIndents、TabWithSpaces、EnterKeepsIndent、AutoClose、SmartHome、ShortDocumentDoesNotScroll、AutoCloseForgetsDeletedCloser 测试主体 | Windows 本地通过 |
| cmd/mana/gotoline.go | cmd/mayoi/quickopen.go 的 gotoLine | 同上 | 调整包与 import | 快速打开 :line:column UI 测试 |
| internal/mayoi/search/core.go | cmd/mayoi/search.go 的 searchMatch/searchFile、searchFileText、readSearchText、foldQuery、matchesAt、runeStart；cmd/mayoi/find.go 的 compileQuery | 同上 | 提取为本地搜索包；保留 CRLF、Unicode、预览和匹配语义，省略 Remote 与替换功能 | 复用 fold-query 与正则一致性测试，补充过滤、缓冲、限额、取消和边界测试 |
| internal/mayoi/search/search.go 的 isBinary | cmd/mayoi/document.go 的 isBinary | 同上 | 保留 UTF-8 检测逻辑，其余为 MANA 并发/索引适配 | 二进制跳过与搜索用例 |
| internal/mayoi/search/upstream_test.go | cmd/mayoi/search_test.go 的 TestFoldQueryMatchesAsRegexp | 同上 | 调整包与 import，测试主体保留 | Windows 本地通过；三平台 CI 运行 |
| internal/mayoi/linediff/ | internal/linediff/ 全部 Go 文件及测试 | 同上 | 原算法保留，增加版权与来源头 | 上游 Myers/hunk/word diff 测试 |
| internal/mayoi/review/rows.go | cmd/mayoi/diffrows.go 的 rowKind、diffRow、lineRow、lineRows、foldRows 等基础类型和布局算法 | 同上 | 提取为独立包，去除 app/SCM/review 评论依赖 | 行对齐、增删改、折叠和展开测试 |
| internal/mayoi/review/model.go 的 splitLines/hunkHeader | cmd/mayoi/diffview.go 的 splitLines；cmd/mayoi/diffrows.go 的 hunkHeader | 同上 | 保留拆行；简化 hunk 标题，省略代码 scope；MANA 补充末尾换行与文件元数据提示 | 空文件、删除、末尾换行和 full/context 布局测试 |

0.4 的 `cmd/mana/search.go`、`review.go` 与 `internal/workspace/review.go` 是本项目的接入代码：搜索使用上游索引和匹配器，按工作区隔离并合入脏缓冲；diff 使用上游比较与行布局，基线仍为会话开始快照，后台读取与回滚共用 Store 锁。左右视图只读，未加入 stage/hunk revert。搜索结果通过字节内容校验后选中，过期结果触发重搜。当前只开放本地全局搜索，不开放搜索替换和 Remote SSH。

`editor/api.go`、`editor/api_test.go` 与 `cmd/mana/files.go`、`files_test.go` 是本项目新增适配层：分别提供磁盘冲突保护和多工作区 UI，并调用上述上游组件。快速打开直接复用 `workspace.Index/Fuzzy`，文件树直接复用 `workspace.Tree`；没有移植上游整套 app 状态。Remote 作为 VFS 依赖随迁移保留，本轮没有开放 Remote SSH 产品入口。

基线测试记录：Windows 运行原始 `internal/workspace` 时，非 Git 测试临时目录意外位于用户主目录 Git 仓库之下，导致包含 node_modules；迁移测试增加 `GIT_CEILING_DIRECTORIES` 隔离该夹具。原始 highlight 测试通过。原始编辑 UI 测试依赖完整 app，本轮采用上述独立 harness 运行已迁移的测试主体。POSIX fake SSH 测试未被当作 Windows 已验证功能。

MANA Code 是独立维护的项目，不代表 Mayoi 或其作者的官方版本。产品名称与自身图标单独维护；上游贡献在 README 和第三方声明中持续列出。

## 0.5 hunk 操作迁移

仍固定 Mayoi commit `119343b4458453c0a52f9bce8238fc5903cd9eff`，保留 MIT 原文与版权。

| MANA 路径 | Mayoi 原始路径 | 本地修改与验证 |
| --- | --- | --- |
| internal/mayoi/hunks/hunks.go | cmd/mayoi/hunks.go 的 overlapping / inverted；internal/git/git.go 的 StageText | 保留算法，将 Git 方法改为命令回调，操作受管备用 index；上游测试及真实 Git 回归 |
| internal/mayoi/hunks/upstream_test.go | cmd/mayoi/scm_unit_test.go 的 TestOverlappingAndInverted | 保留测试主体，调整包/import，增加本地 hunk 构造函数 |
| internal/mayoi/hunks/apply.go | 对上述助手和 internal/linediff 的 MANA 组合适配 | 精确匹配已展示 hunk，拒绝已变化的重叠 hunk |

`internal/workspace/hunks.go`、`layers.go` 与 `cmd/mana/hunks.go` 为 MANA 新增安全与界面接入层：区分 Session / Unstaged / Staged；校验受管 worktree、HEAD、index、全部检查点文件；Git index 排他锁与备用 index 发布；hunk revert 确认及完整检查点；脏缓冲与运行中 agent 拒绝。沿用原会话、配置与检查点格式。新建/删除文件、二进制、EOF 换行变化和混合换行不开放 hunk 操作。0.4 段落记录的是历史迁移状态，0.5 已在两种 diff 布局加入上述操作。

## 0.6 Markdown 预览与基础 Vim 迁移

继续固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，保留原始 MIT 版权与许可证。

| MANA 路径 | Mayoi 原始路径 | 本地修改与验证 |
| --- | --- | --- |
| internal/mayoi/markdown/core.go | cmd/mayoi/markdown.go 的 inline/block/cache 类型、markdownPath、markdownFrontMatter、markdownParser、parseMarkdown、markdownHTMLText、markdownHasText、markdownCode | 提取本地原生解析；Windows 根相对路径适配；图片和本地链接限定当前工作区，增加图片数量/像素限额；复用解析夹具与测试 |
| internal/mayoi/markdown/view.go | cmd/mayoi/markdown.go 的 markdownSpan / Size / Spacing / Text / Link / Image / View | 原生 RichText、List、表格、任务框与图片布局保留；改为固定 MANA 配色/字号和本地打开回调，任务图标改文本，不导入美术资源 |
| internal/mayoi/markdown/preview.go 的 readImage/decodeImage | cmd/mayoi/viewer.go 的 readImage/decodeImage | 保留非阻塞、常规文件检查和限量读取；本地预览不开放 Remote；先校验像素再解码，超限保留替代文字，不做全尺寸解码后的缩放 |
| internal/mayoi/markdown/upstream_test.go | cmd/mayoi/markdown_test.go 的 markdownFixture、TestMarkdownBlocks、markdownRunsText | 保留夹具/测试主体；目标路径断言按平台标准化 |
| internal/mayoi/editor/vim.go | cmd/mayoi/vim.go，除 app 专属 vimTakesKeys / toggleVim | 保留命令解析、模式、移动、文本对象、操作符、寄存器、重复和编辑语义；独立 engine，使用窗口 Services 剪贴板及现有固定行高；Vim 模式内接管 Ctrl R/F/B |
| internal/mayoi/editor/vim_brackets.go | cmd/mayoi/decorations.go 的 closers / openers / matchBracket、maxBracketScan | 提取供 Vim % 与文本对象使用，40,000 rune 扫描限制保留 |
| internal/mayoi/editor/vim_upstream_test.go | cmd/mayoi/vim_test.go 全部测试与按键助手 | 接入已有独立文档 harness；去除未导入的 Open Recent 状态断言，模式开关改文档 API，其余测试语义保留 |

`cmd/mana/markdown.go` 参照上游 followMarkdown 的 250 ms 去抖、generation、单 worker 和缓存生命周期接入 MANA UI：从当前缓冲读取；以工作区与文档身份隔离，关闭/过期结果不发布，预览关闭后取消任务，保留滚动位置。`vim_adapter.go`、`preferences.go` 为 MANA 接口：偏好默认关闭，独立 editor.json，不改变现有会话/agent/检查点格式。编辑器 View 使用上游在命令后绑定滚动的顺序，并以原生轮廓显示 Normal/Visual 光标。磁盘重新加载会清除未完成 Vim 操作符和旧重复状态；hunk 只读锁及脏缓冲保护保留。

依赖 Goldmark 固定 v1.7.13，与基线一致，MIT 原文由构建脚本随包复制。没有采用 HTML renderer/WebView，没有移植 Markdown 远程文件、主题/字体设置或 Vim ex 命令、宏与配置系统。本轮是基础 Vim 迁移，不宣称与完整 Vim/Neovim 等价。

0.30 Windows 修复：MANA 新增 internal/mayoi/vfs/read.go、localio_windows.go/localio_other.go 与测试。固定 64 个路径分片锁协调自有读取、原子写入、重命名与文件删除；保持标准 os.Rename/os.Remove 和外部锁语义，无按文件增长的锁表。workspace 的单文件删除经过同一 VFS 协调，读操作按实际字节数再限额。测试保留真实读取句柄，验证写入等待读完后继续、删除/恢复、外部锁和长 Unicode 路径。

初次尝试 delete sharing/POSIX 原生替换在集成 smoke 中出现回滚恢复路径失败，已撤回，不进入最终产品。Windows 共享语义参考 Microsoft CreateFile 文档：https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-createfilew 。
