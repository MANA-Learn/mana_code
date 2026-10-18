# MANA Code 0.42 开发构建说明

文首记录当前构建行为；文末保留早期版本的验收步骤和当时边界。当前完成范围以 README、Mayoi 对照清单和本版本验证记录为准。

本批继续完整 Mayoi 对齐，不等待逐版本验收。Settings 或 Ctrl/⌘ , 打开设置，选择 Mayoi/Claude/Qoder/Matrix 与明暗模式后 Apply settings。主题覆盖编辑器、diff、Markdown 与已运行终端；终端不重启。可设置字体/字号/字重/OpenType、行高、自动换行、Vim、自动保存、终端复制与 diff 默认布局。偏好在 settings.json，可从外部编辑热加载；不合法 JSON 不覆盖活动偏好。旧 editor.json 的 Vim 偏好继续迁移。

自动保存默认保持关闭，开启后静默约一秒保存；冲突、断线、回滚锁和已关闭缓冲不自动写入。Matrix 代码雨只在欢迎页，失焦或减少动态效果偏好生效时暂停。分发测量记录在对应 validation 文件，迁移期检查上限 21 MB，仍持续优化约 20 MB 目标。当前完整功能缺口和平台边界见 docs/mayoi-parity.md 及 validation-0.42.md。

0.42：在文本/图片文件中执行 Open Changes，复用 SCM 视图并滚到对应文件，同一路径优先 unstaged。在 diff 选中一行后再次执行可返回工作文件对应位置，保留未保存缓冲；旧侧删除行映射到最近前置新侧行之后，已删除文件不打开。没有已保存改动时给出提示。周期刷新不使同选择的在途读取反复过期；切换选择和 HEAD 变化仍使旧结果失效。宏等待 diff 模型与目标定位。已保存快照与未保存缓冲的实时 diff、近视口懒读和独立 diff 标签仍有差距。

0.41：打开已提交的文本文件并编辑，行号旁会按 HEAD 标记当前缓冲的新增/修改/删除。点击标记或 Show Change 展开；Alt F5 / Shift Alt F5 前后循环。Revert Change (buffer) 是一次共享缓冲编辑，可从任一分栏 Undo，不直接写盘；保存/自动保存规则不变。浮层在窄窗、大 hunk 和横向滚动时保持可用，Escape 关闭并保留 Vim 模式语义。

Stage Change 允许所选缓冲未保存，要求其他缓冲已保存、没有保存/打开任务、同仓库终端已停止且实际退出。相邻独立 index 改动保留；边界歧义先显示“Current index → Proposed index”，可前后浏览/显示全行，Cancel 或 Escape 不写，确认后保存原 index 恢复点。预览后缓冲、路径、HEAD/index 或磁盘变化会拒绝。Undo SCM index 仍要求保存缓冲。当前只处理 HEAD/index 内常规 UTF-8 文本，单版本/目标上限 64 MiB，symlink/submodule 等继续迁移；未跟踪文件沿用整文件暂存入口。SSH 已通过临时 loopback 实际系统 OpenSSH 的缓冲暂存→保存→索引撤销回归，未实测外部主机。

0.40：打开 Git 已提交的文本文件，在一行停留约 350 ms，行尾显示最后作者、相对时间和提交说明；新插入的未提交行不显示归属。Settings → Inline blame 或命令面板 Inline Blame 可关闭/开启，保留现有 blame 偏好。分栏只在焦点视图显示，自动换行或评论范围内隐藏。Git 读取使用缓冲快照，在 worker 恢复 CRLF 原换行，兼容 core.autocrlf 开关；UI 不等待。同工作区最多一个任务，关闭/重命名/编辑后的迟到结果不显示。执行仓库写入或 Refresh Source Control 后缓存失效；SSH 同样支持，断线时隐藏并取消当前读取。完整外部 Git 元数据监视仍随基线继续优化。

0.39：在普通源仓库用系统 Git 产生 merge/rebase/cherry-pick/revert 冲突后，Source Control 显示操作状态与 Continue/Abort。先保存仓库内所有缓冲、停止终端，编辑解决冲突并暂存，再 Continue。非 rebase 可填 Commit Message；空白沿用 Git。Abort 先确认整个仓库影响，取消不会执行；子目录 Continue 同样先确认。预览后 HEAD/index/修改或操作元数据变化会拒绝，刷新后重试；再次冲突保持暂停。操作前保存手工恢复记录，界面显示路径；该记录不属于 Undo SCM index/Undo file revert，不承诺一键还原整个 Git 操作。受管 agent 会话、symlink/submodule 等无法记录的修改、单文件超过 16 MiB、总记录超过 64 MiB 会拒绝。SSH 用本地 loopback 自动测试，真实远程设备继续另记。

0.38：Source Control 或命令面板 Commit & Push 先提交再推送。先保存缓冲、停止工作区终端；无暂存项时可确认 Stage all, commit & push，目录外暂存内容仍先披露。失败或取消不继续推送；推送拒绝保留本地提交与恢复记录，不自动重做提交或 force。首次设置 upstream，目标始终绑定原仓库与本次提交，切换项目不改目标。detached 会话继续支持普通 Commit，推送组合需回源目录分支。产品保留 Git hooks/签名配置；自动测试只用自有本地仓库/remote，不做模型调用。

0.37：Ctrl/⌘ Shift H 或命令面板 Replace in Files 打开全局替换，选中的单行文本带入查询。支持 Regex 捕获和字面量替换，结果行/文件头图标或 Replace all matches… 选择范围；先确认。打开文件只改变缓冲，每个文件一次撤销；闭合文件立即写入，保留 CRLF/权限并检查外部修改。磁盘写入不能用编辑器撤销，文件错误可能留下已成功的部分结果，数量与失败会显示。保存/打开/Git 操作、重叠工作区及运行或关闭中的终端阻止替换。大预览缩略，输出或计划过大时拒绝并提示缩小查询；远端走现有 SSH 保存检查。

0.36：命令面板执行 Close Folder 关闭当前目录/会话；Close Project 关闭整个逻辑项目。脏文件或运行中的终端显示取消、保存后关闭和丢弃后关闭。布局先保存，保存冲突/坏 state.json 保持打开；会话记录、worktree、checkpoint 不删除。其他项目及共享 SSH 主机不关闭，关闭中的进程退出前继续保护 Git 写入。重开布局不自动运行 agent，关闭最后项目后重启保持欢迎页。

重启后恢复文本分栏、标签、栏宽、光标/滚动、预览、图片与展开目录。只记路径和视图，不保存未保存正文。恢复在后台进行，可取消或重试；全部文件不可用时保留旧布局。当前不自动重启终端或 agent；编辑区 shell 显示 Start shell。完整跨类型布局继续迁移。

分栏后 Lock column 固定参考栏，新文件会打开到工作栏；空锁栏保留，Unlock column 解除。锁栏仍可编辑，状态随布局恢复。Alt＋Z 只切换当前文本视图的换行，全局 Word Wrap 改变后标签重新跟随设置。

Ctrl/⌘ Shift T 重开关闭的文本/图片，恢复原栏/位置、光标/滚动与预览。各工作区最近 30 条，只记元数据；其他栏的脏缓冲继续共享，确认丢弃的正文从磁盘重开。删除不进入关闭历史；编辑区 shell 也支持关闭重开，diff 重开继续迁移。

Ctrl/⌘ B 或 Hide/Show sidebar 隐藏/显示文件与搜索侧栏；拖动边缘或聚焦分隔条后按左右键调宽。Sidebar on Right 命令/设置项移动到右侧。宽度/隐藏状态按工作区保存，右侧偏好全局保存；VimCtrlKeys 开启且编辑器聚焦时 Ctrl B 保留 Vim 翻页。

面板 Move to locked right 或命令 Move Terminal to Locked Right Column 把当前会话终端放到右侧锁栏，Move terminal to panel 返回。移动不重启终端/agent，位置随布局保存；恢复不自动启动模型。原 Maximize/Restore 与面板隐藏继续保留。

普通仓库可通过命令面板 New Terminal 或 Ctrl＋反引号创建 shell，已有面板也有 New terminal。每个工作区最多 16 个 shell，可切换、移到锁栏、关闭；保留 agent 会话终端。关闭一个不会结束其他终端或丢弃未保存文件。New Terminal in Editor Area 在当前栏创建 shell 标签，同栏可放多个终端，Ctrl＋Tab 切换。Close shell 或标签 × 关闭，Ctrl/⌘ Shift T 在原栏重开新的默认 shell，旧进程/命令/输出不恢复。编辑区 shell 布局重启后保留，点 Start shell 启动；面板 shell 恢复仍继续迁移。运行中的 shell 与 agent 一样阻止重叠目录的回滚、暂存和删除/重命名。

Compact Project Tabs（设置或命令面板）显示 48px 项目/会话栏；＋ 展开原导航和创建会话，折叠按钮返回。项目头像可拖动排序，数字表示提醒、白点表示未保存。已有配置保持原偏好，新配置默认紧凑；保存路径顺序，不保存命令或正文。恢复的本地目录经后台校验，远程标签等主动连接。工具图标悬停有名称，键盘和原操作继续可用。

## 快捷键

文本文件可用 Split Right（Ctrl/⌘＋反斜线）拆出右栏，拖动边界调宽；Focus Next/Previous Column 切换，Move Editor to Next/Previous Column 移动标签。各栏独立光标/滚动，共用同一文件的内容、撤销和保存/冲突；最后一个脏视图关闭前才要求确认。最多八个文本栏，文本/图片布局支持重启恢复，完整跨类型标签继续迁移。

SVG 文本打开后勾选 SVG preview 或 Toggle Preview（Ctrl/⌘ Shift V），显示原生分栏预览并跟随未保存内容；坏输入保留上一张有效图，关闭不改文件。支持缩放/拟合/拖动；最多 2 MiB，使用 MyGo 的 SVG 子集，预览状态随文件布局保存。

Settings → Keyboard shortcuts，或命令面板 Open Keyboard Shortcuts 编辑 JSONC。Apply keybindings 原子保存到 settings.json 旁的 keybindings.json，支持注释、尾逗号、组合键、布尔 when、已接入的命令与 VS Code 别名。例：`{ "key": "ctrl+k s", "command": "file.save", "when": "editorTextFocus" }`。用 `-command` 移除默认键；后面的规则优先。type 的 args.text 可向编辑器或终端插入文字。配置编辑区保留原生编辑键。

外部保存自动重载；坏规则保留上一份有效映射，发现外部修改时先 Reload 再 Apply。组合键不会把字符写进正文、搜索框或 PTY；文件/Git 锁继续优先。排队动作不跨文档/工作区/终端进程，失焦清除等待状态。runCommands 支持串行/嵌套步骤，等待异步打开、保存和 Git 刷新；失败或取消停止后续步骤。vscode.open 支持当前工作区的相对路径、绝对路径和本地 file URI；Explorer 参数动作沿用文件操作确认。宏可在状态栏 Cancel，已完成的步骤保留，不作为整组事务回滚。

0.20 正式分发使用随包原生库模式，保留 UI 编译优化，移除开发期缺库自动下载代码。请保留程序旁的 Ghostty 动态库；缺失时从完整分发恢复。显式 MYGO_GHOSTTY_VT 覆盖与资源/程序旁/缓存查找仍可用。默认 Go 开发构建保留上游下载行为。

## 终端粘贴

PNG/JPEG/GIF/WebP/BMP 在 Files 或 Quick Open 打开为原生图片标签；可 Fit、Zoom、Ctrl/⌘ 滚轮缩放及拖动，Ctrl＋Tab 切换文本/图片，Close Tab 关闭。文件更新/重命名跟随磁盘；坏文件保留最后成功图片并提示。每张最多 32 MiB、每边 8,192 像素且总计 16 百万像素；超限不解码。每工作区最多两个后台任务和 128 MiB CPU 位图缓存，非活动标签可重新加载。图片标签随文件布局恢复；SVG 支持源代码与实时预览。

终端面板上边缘拖动调整高度；聚焦分隔条用上下键微调。Hide / Show 或 Ctrl＋反引号切换显示，Maximize / Restore 在编辑区和底部间切换；高度/隐藏状态按工作区持久化。隐藏不结束进程，恢复时焦点回到终端。完整多终端和分栏仍待迁移。

本地截图走 Ghostty 原生粘贴协议；程序主动读取剪贴板时显示 Allow / Deny，选择前不回传内容。SSH 终端粘贴本地文件/文件夹或纯 PNG 时先上传远端临时目录，再粘贴远端路径；PNG 上限 32 MiB，状态栏可取消。纯文本按原方式粘贴。完成时检查原进程和 bracketed-paste 模式，不附加 Enter；目标变化、退出/断线或取消不发路径。远端临时文件供程序读取及系统清理，项目文件与本地原件不改变。跨主机文件复制和完整传输管理仍待迁移。

## 会话整文件与批量操作

停止 agent 并保存缓冲后，在会话 Changes 选择 Unstaged changes，文件标题可 Stage file / Revert file；切换 Staged changes 可 Unstage file。工具栏的 Stage all / Unstage all 一次操作整个受管会话。整文件回退需要 Confirm file revert，取消不写入；Undo Last Operation 恢复上次整文件或批量操作。新增、删除、二进制和 EOF 换行变化均可使用整文件入口，hunk 控件继续处理局部文本。

目前会话整文件操作保留 16 MiB/文件、64 MiB 工作区检查点限制，不支持 symlink/submodule 或未合并 index 的事务；超出限制时拒绝变更。源目录 discard、更多历史操作与完整冲突交互继续迁移。

## SCM 浏览

编辑器选区或光标行点 Comment；diff 文本右键 Add Review Comment。输入评论后 Save review comment，Ctrl/⌘ Enter 也可保存；Review comments 查看、编辑、删除、清空及恢复。按当前源目录或隔离会话保存，清理最近项目不会删除未发送评论。编辑器摘录上限 20,000 行/1 MiB，单条评论 1 MiB。

Copy review comments 生成带文件/行号/代码片段的反馈；未保存文档优先用当前快照，变化后重新定位，找不到则标记 outdated 并保留原片段。Paste review to terminal 仅贴入相同会话和进程 generation 的存活终端，要求 bracketed paste 且不追加 Enter；不满足时复制并保留。

0.19 评论显示在对应 diff 行下方，折叠处保留评论，outdated 保留原引用。编辑器行旁标记点击编辑，Previous / Next 跨文件导航，历史/删除侧回到对应比较，仅展开目标上下文。点击 diff 行旁选择控件，Shift 点击扩展；聚焦后 Shift＋方向键扩展，Ctrl/⌘ C 复制摘录、C 添加评论。右键 Copy Code Excerpt 保留增删标记；跨文件范围只摘录光标所在文件。暂存、未暂存、会话及历史提交分别绑定，后台定位不阻塞输入。

未暂存的已跟踪普通文件可点 Revert SCM file，预览后 Confirm SCM file revert；取消不写入。恢复的是 index 中的版本，暂存内容保留；Undo SCM file revert 恢复之前的字节、权限或文件缺失状态。恢复记录在 source-discard，文件/HEAD/index/分支变化、外部锁和损坏校验和会拒绝自动恢复。16 MiB/文件；未跟踪删除、批量 discard、symlink/submodule 继续迁移。

merge/rebase/cherry-pick/revert/sequencer/bisect 尚未结束时，旧会话回退/hunk 与 source 恢复类操作会拒绝，包含预览后新增的状态；先完成或中止 Git 操作。只读 diff 继续可用，SCM 提交仍由原生 Git 处理。状态读取失败不会当作空闲。

默认 Automatic 布局随实际审阅宽度与字号切换：每侧能容纳约 80 代码列时左右显示，否则行内排列；SCM auto layout 或会话 Auto diff layout 可恢复自动判断。明确选择 inline / side by side 则保留该选择。Settings 的字体、字号、字重、OpenType 与行高同时作用于 diff；调整字体不会覆盖当前手动布局。

Branches 打开当前目录所属整个仓库的分支选择器，输入过滤，Enter 切换；输入新名称后选择 Create branch 创建并切换。Escape 关闭。受管 agent 会话必须保持 detached HEAD，请在源目录切换分支；未保存、打开中/保存中缓冲或运行中的同工作区 agent 会阻止工作区写操作，包括已打开的兄弟子目录。

Fetch / Pull / Push 使用系统 Git/SSH 凭据。Fetch 更新远端引用；Pull 只允许快进，拒绝覆盖冲突的本地内容和被忽略文件；Push 只推送当前命名分支，没有 upstream 时优先 origin 并建立跟踪。不会强推或自动 stash。分支/Pull 前的 HEAD/index 记录在 source-branches，用于故障排查，不是任意工作文件的自动撤销快照。

左侧 Commit Message 支持多行草稿，Commit 或 Ctrl/⌘ Enter 提交暂存内容，Amend 预填最近消息并修改上次提交。没有暂存内容时显示 Stage all & commit 选择，只暂存当前打开目录。若整个 index 里还包含目录外路径，先显示范围、文件名与 Review repository 入口，确认后才提交。草稿按项目保留，编辑新草稿会取消旧确认。

Undo last commit 先预览并确认，再把 HEAD 移到首个父提交，保留 index/工作文件；首次提交可回到 unborn 分支。原始 index 与提交前后元数据在状态目录 source-commits，过期状态、外部 Git 锁、缺失浅克隆父提交等情况会拒绝。Git hooks 和签名仍由原生 Git 处理；部分完成/断线时按照状态提示检查 HEAD 与恢复记录。

SCM 中点击文件后可 Stage SCM file / Unstage SCM file，顶部可 Stage all SCM / Unstage all SCM（只覆盖当前打开目录范围）。Undo SCM index 只恢复 index，保留后来写入的工作文件；HEAD、分支或 index 已被其他 Git 操作改变时拒绝恢复。保存脏缓冲、停止同工作区 agent、等待打开/保存结束后才启用；跨重叠项目打开的同一路径也受保护。恢复记录在状态目录 source-index，独立于旧会话检查点。

Ctrl Shift G 或命令面板 Source Control 打开当前工作区的分组改动与提交图。点击文件查看暂存/未暂存版本，点击提交查看历史；Review all changes 把暂存与未暂存分区放在同一视图。SCM inline diff / SCM side by side 切换布局，Alt F5 / Shift Alt F5 或 Previous/Next change 跳转。

预览读取已保存内容，保留未保存缓冲和当前 HEAD/index。会话 hunk、整文件与整组回退继续从原有会话 Changes 入口操作；源目录 discard、更多历史操作及完整冲突等继续迁移。隐藏或关闭 SCM 不会重启 agent。
## 普通目录、最近项目与端口

- Open folder 打开普通目录，Files、编辑、搜索不要求 Git。New isolated session 仅在仓库已有提交时可用；初始化 Git 后点 Refresh files 重新检查。
- Recent 或命令面板 Open Recent 显示最近项目；切换保留其他工作区的未保存内容。清空历史只清历史，不关闭项目、不删除会话。
- SSH 状态栏 Ports 菜单或命令面板 Forward a Port 打开端口输入，填入远程端口。端口只监听本机 127.0.0.1；Ports 菜单可打开、复制、停止。
- Ctrl/⌘ F 打开文档查找，Replace 打开替换；Case/Word/Regex 切换匹配方式，Replace all in document 可一次撤销。Ctrl/⌘ Shift P 打开命令面板；Ctrl/⌘ Shift O 或 Quick open 输入 @ 跳转声明或 Markdown 标题。
- Files 可新建文件/文件夹，右键重命名、删除或复制路径。重命名保留未保存内容和历史；Save As 当前只允许工作区内新路径。
## 0.7 Remote SSH 验收

1. 本机需系统 OpenSSH。先在终端配置密钥登录、ssh-agent 和主机指纹信任，确保 `ssh 别名` 可登录 Linux/macOS 主机。MANA 数据连接使用 BatchMode，不弹密码输入，也不绕过主机校验。
2. 点击 Remote SSH，输入 `ssh://别名/绝对路径/仓库`，点击 Connect SSH project。别名按钮来自 SSH 配置；也接受 `ssh://user@host:port/path`。不接受 URL 密码。目标必须是已有 Git 仓库。
3. Files 打开、编辑和保存文件；Quick open、Search、Markdown preview、Vim 沿用本地操作。远程路径不可越界、进入 .git 或经过符号链接。干净文件自动重读，脏缓冲遇外部修改保留内容并拒绝覆盖。
4. New isolated session 在远端创建 detached worktree。Launch agent / Open shell 通过 SSH 在该目录运行；所选 CLI 必须在远端安装并登录，配置命令使用远端 shell 语法。内置本地 demo agent 不在远端提供。
5. 修改会话文件，确认后台自动 diff、行内/左右视图与三层 diff。远程每次读取结束后约 3 秒重查，本地仍由文件事件触发；网络较慢会增加延迟。停止所有写入者后，测试 hunk Stage/Unstage/Revert、整组回退和 Undo，源仓库与另一会话不得改变。
6. Disconnect SSH 关闭该主机的本地终端，保留脏缓冲。断线后相关会话产生提醒，变更操作必须拒绝；Reconnect SSH 重读状态与冲突。重启应用后需手动重连，不自动重启 agent。远端脱离终端的后台进程不保证终止。

远程 worktree 位于 `~/.cache/mana-code/<本地状态目录标识>/worktrees/`，元数据、内容快照和恢复检查点在本机。移动本机状态目录会改变远端受管命名空间，勿手动迁移路径。回退不是跨 SSH 的事务：断线可能造成部分整组写入。保留状态目录中的 checkpoints；自动 Undo 只接受完全匹配的操作后状态，部分失败需人工恢复。hunk 写入前使用远端独占 index 锁，只清理自身 token 匹配的锁。断线导致清理失败时，状态栏给出锁与临时 index 路径；重连并确认所有写入者已停止后，核对锁内 token 与同名 `.mana-<token>` 临时文件，再人工处理，勿删除其他 Git 锁。

按本轮约定仅用本机自动测试验收：系统 OpenSSH 连接临时密钥的回环 SSH 服务，Windows 以 Git Bash 模拟 POSIX 主机。该夹具覆盖协议与工作流，不等同于外部 Linux/macOS SSH 服务或交互 PTY 实机验收。测试不请求付费模型。

此版本新增 Remote SSH，复用 Mayoi 的 SSH/VFS；保留 Markdown 原生预览和基础 Vim，保留 hunk stage / unstage / revert、全局搜索和左右 diff，保留文件树、基础编辑与快速打开，保留保存 agent 配置、一键启动与事件驱动的 diff 自动刷新，并保留真实终端、后台提醒和整组回退。它使用 Go 与 MyGo 原生界面，无 WebView。Windows 分发目录中的 MANA.exe 与 ghostty-vt.dll 必须一起保留，双击 MANA.exe 即可启动。需要系统 Git；运行自己的 agent 还需要自行安装对应 CLI。

源码工作区中的程序位于 build/0.18/windows-amd64/MANA.exe，0.1 程序目录保留。先退出旧版本再启动 0.18；新版本沿用原型数据目录，可以打开原有会话。

## 五分钟演示

1. 在欢迎页点击 Create demo；已有项目时，可按 Ctrl/⌘ Shift P 搜索 Create Demo Sessions。程序建立独立演示仓库及两个真实 worktree，不会修改你的项目。
2. 在 Agent A 会话点击 Run demo agent，随后切换到 Agent B，再点击 Run demo agent。演示进程会修改同一个 hello.go，但位于不同工作目录。
3. 每个进程约五秒结束。文件在进程运行期间就会自动出现在 diff 中，不用点击 Refresh diff。后台会话响铃并发送通知，对应项目和会话显示橙色圆点与计数。Next attention 跳转到需处理会话；进入会话不清除提醒，Mark handled 才清除。
4. 切换两个会话查看不同的 diff。新增、修改、删除、重命名及原子保存都会触发更新，后台会话也会监听。标题中的 LIVE 表示已启动监听，时间表示上次内容变化被显示的时间。
5. 选中 A，确认进程已结束，点击 Preview group revert，再点击 Confirm · no external writers。A 回到起点，B 的 diff 保留。原型按整个会话工作目录操作，确认前勿让其他程序继续修改它。
6. 点击 Undo last operation，再确认，A 的改动恢复。演示仓库中的 my-notes.txt 始终保留。

## 使用自己的仓库

Open repository 选择已有 Git 仓库，在侧栏输入任务名称，点击 New isolated session。原型从当前 HEAD 创建独立 worktree；主工作区的未提交内容不会带入。会话目录在标题下方显示。

在 AGENT 下拉框选择 Claude Code、Codex 或 Custom，点击 Launch agent 一键启动。首次使用会优先选择 PATH 中能找到的默认 CLI；这只影响初始选择，不会自动运行、安装或登录 CLI。

Configure 打开所选配置的命令编辑栏，Save command 保存命令及参数。命令通过系统 shell 执行，可以填写命令名、参数或带引号的完整路径。Windows 使用 PowerShell 的命令语法，例如 `& 'C:\tools with spaces\agent.cmd' --mode review`。Claude Code/Codex 配置默认命令分别为 claude/codex，Custom 初始为空；空命令会打开配置栏，不会启动空白进程。

命令修改对使用同一配置的会话生效，但不会改变已经运行的进程。每个会话记住自己的 agent 选择，同一项目的新会话继承最近选择；配置保存在原型数据目录的 agents.json。启动目录始终是标题下显示的会话 worktree，不会把 agent 放到主工作区运行。CLI 的登录和模型配置仍由 CLI 自身管理。

Open shell 启动 PowerShell（Windows）或用户 shell（macOS/Linux），可以自行输入命令。会话之间切换后进程继续运行。Expand 与 Dock 切换终端大小，不重启进程。

## 0.6 全局搜索与左右 diff 验收

1. 点击 Search 或 Ctrl/⌘ Shift F。在当前仓库/会话内搜索文本；切换 Case、Word、Regex，测试 Include / Exclude（如 `*.go`、`src/**`、`*_test.go`）。非法正则应显示错误，不能卡住或沿用旧结果。
2. 点击结果，确认打开当前 worktree 的文件并选中匹配文本。先编辑而不保存，再搜索新内容，应包含脏缓冲；切换会话后结果不得串到另一个 worktree。结果已经过期时会重搜，不按旧偏移乱跳。
3. 在 Changes 点击 Side by side，确认左侧为会话起点、右侧为已保存的当前工作区；新增/删除的一侧留空，行号正确，词级改动强调。点击右侧行号或 Open file 可打开对应源文件。
4. 用较长文件测试折叠：Show N unchanged lines 展开该段，Show all lines 显示全文件；Previous/Next change 跳转变更。Unified diff 回到既有行内视图。Session changes 保留起点总览；切换 Unstaged changes / Staged changes 可进行 hunk 操作。
5. 保持真实 agent 运行，在两个会话间切换。保存、后台写入、回滚、撤销回滚后，两种 diff 视图均应跟随自动刷新；源仓库和其他会话保持不变。

搜索使用 Git 文件索引及 `.gitignore`，没有 Git 索引时使用上游目录遍历规则；最多 20,000 个匹配，跳过二进制和超过 4 MiB 的文件/缓冲。搜索输入约 150 ms 去抖，旧任务取消；编辑缓冲、已加载目录及最多 256 个结果目录的变化会触发重搜。未监听的折叠目录中出现全新文件时，使用 Refresh search 重新索引。

左右 diff 限制单侧文件 2 MiB / 20,000 行、会话文本预览合计 8 MiB、2,000 个变更文件；超限、二进制和非常规文件显示原因。CRLF 按 LF 对齐；末尾换行差异显示单独提示，重命名按删除与新增呈现。长行显示前 2,000 字节，窄窗口可横向滚动整个左右区域；完整行可打开文件查看。diff 展示磁盘状态，搜索包含未保存缓冲，两者的差别在界面中明确标注。

## 文件与编辑验收

1. 在会话点击 Files，展开文件夹并打开多个文件；标签切换后内容与撤销历史保留。主工作区用顶部 Source files 打开，与会话 worktree 分离。
2. 输入、选择、复制粘贴、Tab / Shift Tab、Enter、Ctrl/⌘ Z、Shift Ctrl/⌘ Z、Ctrl/⌘ /；Save 或 Ctrl/⌘ S 保存。确认 Changes 自动出现改动，无需手动刷新。
3. Ctrl/⌘ P 或 Quick open 输入模糊文件名，用上下键选择、Enter 打开、Esc 关闭。输入 :10:3 并回车跳转当前文件第 10 行第 3 列。
4. 用外部工具修改未编辑的打开文件，确认自动刷新。先在 MANA 输入未保存内容，再从外部修改同一文件，确认冲突提示出现、缓冲区内容保留、Save 禁用；只有显式 Reload disk (discard edits) 才丢弃内容。
5. 未保存内容的标签关闭会出现 Save / Discard buffer / Cancel；Save 保留标签以供确认，随后可再次关闭。关闭窗口会提醒未保存文件，可取消退出并逐个保存，或显式 Discard and quit。
6. 有未保存缓冲或保存正在进行时，整组回滚和撤销回滚会被拒绝。先保存或关闭并丢弃对应会话的缓冲，再操作；其他工作区的脏缓冲不会阻止当前会话。

本轮编辑已有的本地/远程 UTF-8 常规文件，保留 CRLF；拒绝二进制、超过 64 MiB 的文件、Git 元数据和越界路径。新增/重命名文件、Save As、搜索替换留待后续迁移。未保存缓冲不跨进程持久化；窗口关闭有保护，进程异常终止尚无自动恢复。磁盘指纹检查拒绝已检测到的外部覆盖；没有对其他进程建立跨进程写锁，持续外部写入时需先停止写入者再解决冲突。

## 保留的 agent 与自动 diff 验收

1. 用已安装且已配置好的 CLI 打开真实仓库，创建会话，选择 agent 后点击 Launch agent。确认终端位于标题显示的 worktree。
2. 给 agent 一个小任务，保持进程运行。确认修改文件后 diff 自动更新，并且无需点击 Refresh diff。
3. 再开一个会话或项目，确认后台进程不受切换影响，回到原会话能看到最新 diff。提醒必须留在发出通知的项目与会话。
4. 滚动到 diff 中部，让另一个文件产生新变化。仍存在的阅读行应尽量保留在原位置；正在阅读的内容本身被删除时，只能保留邻近位置。
5. 通过 Configure 修改命令并保存，退出应用后重新打开，确认配置和会话选择保留。应用退出会结束终端，下一次点击 Launch agent 是重新启动 CLI，不是恢复之前的模型对话。
6. 结束终端后回退整组，再撤销回退；两次操作之后 diff 均应自动更新。

默认将约 180 ms 内的连续文件事件合并，持续写入时最长合并窗口约 900 ms，另加 Git 读取耗时。本地空闲时不轮询 Git；被 Git 忽略的依赖目录不会递归监听。Refresh diff 保留作手动重读入口。监听错误显示在会话路径下，保留上一次成功的 diff。

退出 agent 后如果 shell 仍在运行，输入 exit 结束 shell，才会开放回退按钮。原型不宣称能强制终止所有后代进程。手动启动的后台程序必须自行停止。

## 回退与检查点

回退前保存文件内容、HEAD 和 index 状态；预览后内容有变化就拒绝操作。回退只触及对应受管 worktree。Undo last operation 检查回退后是否又有修改，有修改则拒绝自动覆盖。

会话内提交、暂存和未跟踪文件属于检查点范围；忽略文件不自动删除。原型拒绝子模块、符号链接、已切换到命名分支的会话，以及超过单文件 16 MB 或总计 64 MB 的检查点。正在 merge 的未合并 index 也会拒绝。文件目录类型互换和包含空目录的回退尚未完整支持。

若写入中途失败，状态栏会显示恢复检查点路径。不要继续写入该会话；保留整个数据目录以便恢复。当前版本没有断电恢复向导，也不支持把会话接受到主分支或撤销已接受改动。

默认数据目录为系统用户配置目录下的 MANA Code/prototype；可用 --state 指定独立目录。会话元数据和 worktree 会保留，终端进程、输出与待处理提醒不跨应用重启恢复。关闭应用会关闭其终端，原型没有会话关闭与检查点清理 UI，因此测试数据会累积。

## 构建与自动验收

要求 Go 1.27.1 或更新版本。项目内 .tools/go/bin/go.exe 存在时，脚本优先使用该工具链。构建缓存位于 .tools，不属于分发包。

```powershell
.\scripts\build.ps1 -Test
.\scripts\run.ps1
.\scripts\build.ps1 -TargetOS darwin -Arch arm64
.\scripts\build.ps1 -TargetOS linux -Arch amd64
```

macOS/Linux 的交叉构建产物尚须在对应系统实机验收。macOS 当前是未签名的命令行可执行分发，不是签名公证的 app 安装包。

自动原生验收会打开短暂窗口，运行两个真实终端并检查提醒、diff、回退、恢复和主工作区隔离：

```powershell
$report = Join-Path $PWD 'build\0.41\native-smoke.json'
$state = Join-Path $PWD ('.mana\acceptance-' + [guid]::NewGuid().ToString('N'))
$process = Start-Process -FilePath "$PWD\build\0.41\windows-amd64\MANA.exe" -ArgumentList @('--state', ('"' + $state + '"'), '--smoke-report', ('"' + $report + '"')) -WindowStyle Hidden -Wait -PassThru
Get-Content $report
```

## 早期原型边界（历史记录）

原生自动验收通过保存的配置启动两个演示进程，确认进程运行时和后台 diff 自动更新、回退与撤销后的视图更新。若本机存在 Codex 或 Claude CLI，还会仅执行一次 --version 验证启动链路，不发起模型请求。真实模型生成任务留给用户验收。

此原型提供文件树、基础文件编辑、快速打开、全局搜索、行内与左右只读 diff、真实 Ghostty 终端和工作目录隔离。SSH 外部主机、截图粘贴的真实 agent 兼容性与正式安装器尚未实机验收或实现。UI 目前使用英文。分发包大小与跨平台构建结果见 build/0.42/size-*.json，不能据交叉编译成功声称 macOS/Linux 已完成实机验收。原生自动验收还覆盖编辑保存 → 自动 diff → 撤销再保存，以及搜索与左右视图基线的链路。


## 0.6 hunk 操作验收

1. 在会话中修改一个已有文件的两处，间隔数行；停止 agent 并保存该会话全部缓冲。
2. Changes → Unstaged changes，选一个 Stage hunk。该 hunk 应进入 Staged changes，另一个仍在 Unstaged；磁盘内容不变。Session changes 仍显示两处会话改动。
3. Staged changes → Unstage hunk，只有选中的暂存改动退回未暂存；磁盘内容不变。
4. Unstaged changes → Revert hunk，先 Cancel hunk revert 确认无写入，再执行并 Confirm hunk revert。只恢复选中 hunk，其他未暂存与已暂存改动保留。
5. Undo last operation → 预览并确认，恢复最近一次 hunk 操作前的文件与 index。操作后又有文件、HEAD 或 index 变化时拒绝自动覆盖。
6. Unified diff 与 Side by side 重复上述操作。只有 Git index 改变时两种视图也应自动刷新；源工作区和其他会话不受影响。
7. agent 运行、脏缓冲或保存进行中不允许 hunk 操作；执行期间对应编辑缓冲短暂只读。外部 Git 的 index.lock 会阻止操作，MANA 不删除别人的锁。

新增/删除文件、元数据、二进制、末尾换行变化、混合换行不支持部分 hunk 操作；不要把这些视为数据丢失。hunk 操作使用现有检查点的单文件 16 MB / 总计 64 MB 限额，文件预览限制仍适用。Git index 锁不能阻止外部编辑器写文件，确认前须停止所有外部写入者。每次操作保留检查点，界面仅提供最近一次安全撤销。

## 0.6 Markdown 与 Vim 验收

Create demo 已包含 README.md。在 Files 打开它，勾选 Markdown preview，左右同时显示源码和原生预览。

1. 输入标题、粗体/斜体/删除线、行内代码、引用、任务列表、表格与围栏代码块；右侧约 250 ms 后更新，不必先保存。Save 后自动 diff 仍更新。
2. 预览不同文件和不同会话，确认内容与滚动各自保留；关闭再打开文件不应被旧解析结果覆盖。干净 Markdown 被外部修改时预览随重新加载更新；脏缓冲冲突时仍预览自己的内容。
3. 放入当前工作区本地 PNG/JPEG/GIF/WebP/BMP 或 SVG 并引用；相对路径与 /根相对路径都支持。本地链接在编辑器打开，HTTP(S) 链接需点击才交给系统浏览器；远程图片显示替代文字，HTML 原样显示，不执行脚本。Refresh preview 可重读已更新的图片。
4. 勾选 Vim mode，模式提示为 NORMAL，直接敲字母不应写入。i/a/I/A/o/O 进入 INSERT，Esc 或 Ctrl [ 返回 NORMAL。Vim 开关会保存到独立 editor.json，重启保持；默认关闭。
5. 测试 h/j/k/l、w/b/e、0/^/$、gg/G、f/t、%、数字次数；dd/dw/cw/ciw/x、yy/p、u/Ctrl R、.；v/V 选择后 d/y/c/>/<，Esc 取消。Ctrl D/U、Ctrl F/B 滚动。Vim 内的 Ctrl R/F/B 由 Vim 接管，Ctrl/⌘ S、Ctrl/⌘ P、Ctrl/⌘ Shift F 仍用于保存、快速打开、全局搜索。
6. Vim 编辑未保存时，回滚与 hunk 操作仍被阻止。保存后在 Changes 执行 Stage/Unstage/Revert 及 Undo last operation，确认 Markdown 缓冲和预览随磁盘安全更新；源工作区和另一会话不得改变。
7. 关闭 Vim 开关后恢复普通输入、选择和快捷键，退出应用的脏缓冲提醒不变。

Markdown 预览最多 2 MiB 源文本；超过时保留源码编辑。图片单文件最多 8 MiB、单图边长最多 4096 / 400 万像素；每次解析最多 32 个本地图片资源、合计 800 万像素，超限显示替代文字。本地资源不能越出当前工作区或访问 .git。图片变化需改动文档或点击 Refresh preview；当前没有编辑与预览同步滚动、HTML 浏览器渲染或远程资源自动加载。

基础 Vim 尚未提供 :w/:q 等 ex 命令、/ 搜索、宏、用户映射、寄存器选择或插件。可继续使用现有保存、全局搜索和窗口关闭操作。Windows 原生验收与三平台构建分别记录在 validation-0.6.md，不能据构建成功视为 macOS/Linux 已完成交互实机验收。
