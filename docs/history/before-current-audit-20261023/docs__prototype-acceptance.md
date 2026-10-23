# MANA Code 0.42 开发构建说明

Mac SCM后续排查：相同输入读回跳过模型重建的隔离候选12项相关回归及根vet通过，但4线程12样本仅约-1.83%、范围重叠且分配略增，未接入。原产品源码与此前Mac程序保持。现复用原始MANA/固定Mayoi二进制，另带Go1.27.2 pprof及完整许可制作单场景CPU诊断包；43文件内容/执行位读回、脚本语法/模拟漏样本拒绝通过，Mac调用栈尚待运行。无新上游源码导入，不根据局部结果宣称修复Mac差距，详见docs/macos-scm-profile.md。

2026-10-23 用户Intel Mac完整基准已返回coverage PASS（16入口/21场景/252样本），不再属于待运行。SCM状态帧中位2.416对Mayoi0.868ms，约2.78倍且范围无重叠；项目切换/SCM滚动及部分查询也有差距，性能等价未通过。仅收到最终三位小数汇总，原始样本/环境/profile未取得，详见docs/macos-performance-results.md；Windows结果不外推到Mac。

下一项Mac配合为同版本性能对照，而非重复功能验收。预编译测试包含固定Mayoi/当前MANA八个Intel测试程序；脚本要求16入口/21场景/252样本，完整模拟集合通过、漏样本拒绝，55个ZIP文件内容/Unix权限读回通过。尚未在Mac执行，不宣称性能等价，原许可和既有基准清理适配保持。包与集中步骤见docs/macos-performance-validation.md；本地开发/测试，无提交、推送或Actions。

2026-10-22 Mac人工交互补验：用户明确确认两组通过：①正常.app中演示README的中文输入法组合/选词/取消、保存与撤销；②顶部菜单以及⌘P、⌘S、⌘⇧P作用于当前窗口。未安装Claude Code，截图附件粘贴未测；不要求为本次检查安装CLI。仅按这两组确认记录，不扩展为全部系统输入/剪贴板或所有菜单动作验证。

2026-10-22 Intel Mac实际自更新/重启通过：用户返回完整 Native macOS signed update/relaunch PASS。报告目录 `/private/var/folders/v9/djcvb6692pq81ndbdyzfvlt80000gn/T/mana-mac-update-25243540`；PID12270→12429，版本0.42.1，feed与归档下载各1次，passed=true。原生更新窗口、脏缓冲阻止退出、取消保留、保存后重启、状态锁释放均为true；驱动确认文档/会话恢复及源/兄弟快照保持，工具确认完整分发逐文件核对及独立进程组清空。依据用户实机输出，不是交叉编译推断。此前“Mac实际更新待验”由本结果补充；不扩大为Apple签名公证、公开更新服务、物理点击或全部Mayoi性能通过。

Mac更新验证准备（2026-10-22）：复用固定MyGo f58e5a0d8ba9的原更新引擎与既有MANA诊断驱动，只在mana_update_smoke标签增加隔离.app目录布局；新增自有internal/updatetest/macprobe工具及签名篡改/文件集合/结果证据测试。无新上游源码导入，原MIT/版权保持。工具三项、布局一项七场景及root/Darwin vet通过，Windows实际更新E2E self-update-real-577011148再次PASS（PID5292→37280、feed/download各1）。Intel双版本本地包已交叉构建，43个ZIP文件内容和执行位读回核对；Mac实际更新仍待运行，不改普通分发、不推送、不启用公共渠道。详见docs/macos-update-validation.md。

2026-10-22 用户 Intel Mac 实机补验：完整包 `MANA-Code-Intel-Mac-20261021-220603-SCM-Startup` 的40项文件校验全部OK，`bash ./test-macos.sh` 返回 Native macOS smoke PASS，报告目录 `/var/folders/v9/djcvb6692pq81ndbdyzfvlt80000gn/T//mana-code-smoke.Sbkf7P`。双Ghostty、真实bell/notify、后台提醒、自动diff、hunk/撤销、源目录/兄弟会话保护、多窗口与恢复等报告项通过；随后 `open "./MANA Code.app"` 启动成功，用户初步检查功能可用。A/B diff单次观察均736ms，不作性能结论。未单独返回本轮environment.txt，未逐项确认菜单、中文IME或截图粘贴；Mac实际自更新/重启、签名公证、Apple Silicon和Linux实机仍未验证。此记录补充此前新bundle待验状态，不改写历史构建/测试日志或已测试ZIP。

本地SCM/启动优化后的集中检查：SCM状态在未暂存/暂存/干净/冲突间变化时，两种批量按钮显示应跟随新状态，点击继续走原脏缓冲、HEAD/index及会话隔离保护。所有语法语言保持，首次打开XML/其他语言不应丢高亮。当前Windows完整应用及补测/真实更新/普通原生范围见scm-startup-performance-stage.md；新Intel Mac.app需先运行包内test-macos.sh，再用Finder或open正常启动检查资源、菜单、中文输入和显示。此时才请求集中Mac实机配合，不逐批等待人工验收；旧裸程序PASS不扩展到新bundle。

本地行diff优化不改变操作：单个hunk的stage/revert及Undo应保留未选中的改动；反向恢复、词级强调、编辑器行旁标记和评论位置保持。仅为原Myers回溯结果预分配空间，原HEAD/index/文件身份与会话回滚保护不改。实际150项相关回归、根vet及Windows原生通过，性能和平台边界见linediff-performance-stage.md；本轮不要求逐项人工验收。

本地SCM优化保持原有操作方式：Git条目清单未变化时，文件正文变化仍应自动刷新；历史分页应更新，切换/关闭项目后的迟到结果不得覆盖当前项目。状态比较复用只在发布基准一致时生效，回滚/HEAD/index与会话隔离保护保持。相关回归、Windows原生及固定夹具性能范围见scm-performance-stage.md；此改动不要求逐批人工验收，新Mac包尚无实机证明。

最新更新验证范围：Windows实际双版本原生进程在隔离本地服务上已完成签名安装、脏缓冲阻止重启、取消保留内容、保存后新进程/新版本及原保存标签恢复，源与其他会话保持。采用诊断构建调用同原生按钮处理器，普通包不含测试桥；不等于物理点击或公开渠道验收。Mac新bundle更新/签名公证仍待实机，详见native-updates.md；下文历史“实际自更新未验证”以此最新记录为准。

原生更新本地阶段：开发构建/未配置渠道的生产构建不检查更新；显式配置生产版本、HTTPS feed与公钥后才具备更新条件，Mac须为完整.app。已接入原生插件/平台菜单、本地签名归档及版本元数据；固定协议和发布工具→安装器loopback测试通过不等于实际应用完整自更新/重启验收。公开服务、生产签名管理、Mac新bundle实机/签名公证仍待完成，原有Mac裸程序PASS不扩展解释。当前完整体积上限30MB，约20MB仅为优化目标，功能和性能优先。操作与范围见[native-updates.md](native-updates.md)。

提醒处理检查：独立shell和agent收到bell/OSC后，切换项目、点击终端标签及Next attention均应保留标记。Next attention循环访问共窗/分窗中仍开放的待处理目标；编辑区终端应在原列获得焦点，锁栏、顺序和面板布局保持。终端工具栏的勾选动作（Mark terminal handled）或命令面板Mark Terminal Handled只清除目标终端；会话卡片Mark handled继续清除该会话及其所属shell。其他提醒和未保存正文保留。原生窗口下限640 DIP，完整交互按640及更宽窗口检查；360只作控件布局压力检查。当前自动/原生范围另见validation-local-stage，不将相关用例通过当作所有平台完成。

底栏检查：代码行号可点击打开Go to Line；Indentation可选择Tabs/2/4/8空格，也可转换已有缩进，转换应一次撤销。Line Endings选择LF/CRLF只改变保存字节，不改规范化正文，共享视图保持；仅改行尾也应自动保存。只读/Git锁定时格式操作不可写入，行号导航仍可用。窄窗先收起编码、目录等次要项，项目栏占用的宽度不应算作底栏可用空间。

图片底栏显示尺寸/文件大小，点击缩放比例适应视图；终端仅显示VT实际报告的目录与网格，切回代码不残留终端信息。宏/传输活动仅在进行时增加换行区域，长文件名不能挤掉Cancel或底栏行号，取消其中一个不能停止另一个或更改私有缓冲。专用Changes隐藏终端时不显示其状态，SCM侧栏与终端共存时仍显示。验证范围见阶段记录，此说明不发起逐批验收。

隐藏标题栏检查：窗口顶栏应与原生按钮共用空间；macOS左侧交通灯位置沿用固定Mayoi配置，Windows右侧最小化/最大化/关闭按钮保留。菜单、快速打开和通知入口不应与按钮重叠，640像素宽度仍应可操作。Windows系统菜单通过Alt/F10的原生入口弹出，不再常驻一行菜单栏；实际自动smoke验证的是针对本进程窗口的SC_KEYMENU消息和真实弹出标签，不等于物理按键/窗口拖动实机验证。原生控件动作、原有多窗口与保护检查已在Windows通过，其他平台仍需实机。现有窗口尺寸/StateKey及布局数据不迁移或重置；此说明不发起逐批验收。

快捷键JSONC编辑检查：Keyboard Shortcuts面板点击「Open Keyboard Shortcuts (JSON)」，或从命令面板运行同名命令，应打开真实文件标签；首次缺失时使用原格式注释模板。编辑/保存JSONC规则后，新chord应可在代码文件中执行，注释和尾逗号保持。保存无效规则不应替换最后有效映射；仍可通过原Keyboard Shortcuts面板修复规则。openGlobalKeybindingsFile兼容命令应打开文件，openGlobalKeybindings仍打开面板。未保存正文及丢失磁盘文件的私有缓冲不应被重新创建的模板覆盖，原项目文件不应因配置编辑而被保存。

本地退出设置保护：以无效settings.json启动，或运行中从外部修改设置文件，正常退出后该文件字节应保留；退出仍保存应用窗口/项目状态。无效state.json不应被自动重置。Inline blame开关应立即保存，马上退出再开仍保留选择；偏好文件不可写时不应先改变开关。此项是对设置/退出来源流程的MANA保护适配，不改变会话、hunk与回滚步骤。

本地JSON设置检查：Settings页点击「Open Settings (JSON)」，或在命令面板运行同名命令，设置应作为普通JSON编辑标签打开；修改fontSize/theme等并保存，应由既有监控应用到界面。自定义快捷键的workbench.action.openSettingsJson应打开JSON，Open Settings仍打开图形面板。打开已有无效JSON不能以默认值覆盖它；未保存的中文/emoji设置正文即使磁盘文件丢失，或从另一窗口再次打开，也应找回原缓冲。当前项目及其他文件的未保存正文保持。图形面板未应用的草稿不会自动写入JSON。自动验证/平台范围见阶段记录，此说明不发起逐批验收。

本地后续启动检查：带 `--repo` 打开已有仓库时，窗口显示后后台确认HEAD；等待时Sessions可显示「Checking repository… Files and search are available.」，Files与Search仍可用，Create隔离会话应等待成功结果。普通非Git目录仍能打开文件，但不能创建隔离会话。关闭拥有者、重新打开或刷新能力、Windows目录junction重定向后，旧检查结果不得覆盖较新状态或授权另一目录。既有保存别名、会话数据、私有未保存缓冲与回滚保护保持。相关自动/原生及性能验证见本地阶段记录；此说明不要求用户逐批验收。

系统菜单本地验收：检查 File/Edit/Selection/View/Go/Git、Recent、主题/偏好勾选及评论空状态；两个原生窗口分别选择项目后，菜单应在所属窗口操作。切换/关闭项目后的迟到菜单动作不能改动另一项目。Ctrl 键自定义覆盖/移除、Vim Normal/Insert 和终端 Ctrl+W/L/S 等继续走原输入策略；输入框/终端 Undo/Redo 使用原生文本角色。Windows smoke 读取真实 Win32 菜单栏验证六组已安装；macOS Dock/系统菜单和 Linux 菜单运行仍需对应设备验证。

本地项目切换缓存检查：两个项目分别打开带 Tab、中文、emoji 的文件，来回切换并检查光标与选择位置；在其中一份编辑、进行输入法预编辑/提交，再返回另一份，确认正文和光标独立。换行/字体改变与长行仍应正确。新增缓存只复用短段落排版，运行终端、会话与回滚仍由原拥有者管理；此项不代替其他平台实机或完整性能测量。

本地审阅工具栏验收补充：在会话 Changes 点击「Review layout」图标，依次选择 Auto diff layout / Side by side / Unified diff；切换布局后当前 Session / Staged / Unstaged 范围应保持。agent 栏的配置与展开/收回图标保留可访问名称，启动、shell 与演示入口可直接操作；运行时配置或取消不重启终端。原 hunk、自动刷新、回退保护步骤继续适用。当前批验证结论另记 validation-local-stage，未发布。

本文件保留完整验收步骤和历史。分发包的 `README.md` 现来自 `docs/distribution-readme.md`，提供简短上手说明；构建仍携带完整第三方许可，本文件不再作为安装目录中的使用指南。

历史快照（383项批次）的完整包为 Windows 19.606 MB、macOS 17.877 MB、Linux 19.230 MB（含原生库/资源/说明/许可）。Windows新包原生smoke通过，后两者仅交叉构建。最新完整应用383项为382PASS/1真symlink权限SKIP/0FAIL，运行期间源/资源指纹保持；标准vet通过。新九场景108样本有效，但项目切换仍慢于参考约16%，完整性能及其他平台实机尚未完成，不在此发起阶段验收或推送。

Files 的打开文件入口现位于侧栏顶部 **⋯ → Open files…**；新建/刷新也在侧栏顶部，侧栏开关在窗口顶栏，文档行列号与Vim状态在底栏。文本区域扩大/缩小应保持LTR、RTL、居中和混合文字的正确光标位置，切换换行/字体仍重新排版。JSONata/Jungle的无效文字不应使编辑器或Markdown代码围栏预览一直循环。详细来源与自动验证范围见UPSTREAM及validation-local-stage。

本地终端面板标题栏后续：终端标签可横向滚动；右侧图标保留 New terminal、Move to editor area、Move to locked right、Maximize/Restore、Hide 和 shell 的 Close 动作提示。最大化、还原、切换和拖动应保留同一运行终端及其进程；该批次当时切换会清所选终端提醒；后续显式确认行为已替代这一点，当前以文首提醒检查为准。快捷键和原布局存储未变；新17项相关自动回归/vet通过，原生与构建结果见最新阶段记录。

当前本地未发布构建已支持原生多窗口及 Project Tabs：MANA 菜单的 Open Folder in New Window… 按设置加入同窗或新窗；已有目录返回其窗口。窗口关闭先处理自身脏缓冲，保留其他项目与终端；重启恢复项目分组和会话。Windows 双窗口和连续启动恢复已有原生验证，macOS/Linux 仍需实机验证。下文版本段落为历史记录，当前状态以 README 的“当前验证进展”和 docs/validation-local-stage.md 为准。

当前 SCM 周期状态缓存保留正文独立刷新，agent 连续修改同一文件时仍更新 diff 与评论锚点。相同状态与私有缓冲集合保持 diff 文件清单，新增文件仍重建；相关 75 项回归、实际源码定向测试、go vet 和五项基准夹具通过。完整性能基线继续测量。Open Remote Folder 目录选择器与明确的 Connect via SSH URL 入口均保留。

清单复用的三平台构建和 Windows 原生 smoke 已通过，macOS/Linux 仍仅交叉构建。同 MANA UI 的状态刷新局部前后对照（各六样本）中，耗时中位数约 1.19→0.82 ms、每次操作分配量约 1.88 MB→39 KB；不代表进程总内存或完整性能门槛通过。数据和全部边界见仓库 docs/performance-local-stage.md。

本地源码新增子模块提交指针预览：SCM 的 staged/working/历史比较显示 `Subproject commit <hash>`，子仓库未提交变化显示 `-dirty`；比较不会修改子仓库文件或 HEAD。78 项相关回归、实际源码定向、vet、五项夹具、三平台构建和 Windows 原生 smoke 通过；子模块暂存/取消暂存、打开文件夹入口和符号链接条目仍需补齐。子模块 Discard 按上游保持关闭。此阶段清单复用性能数字属于之前候选，不代替新构建的完整性能验证。

后续本地源码已接入 SCM 子模块/嵌套仓库的暂存与取消暂存，可用原 index 恢复记录撤销；父 index 之外的子 HEAD、index、工作文件保持。行菜单 Open Folder 和 diff 头部可打开当前工作目录，历史比较不会 checkout 旧子提交，父未保存缓冲和 SSH 连接保持。sourcecontrol 完整模块44通过/2平台权限跳过，98项相关应用、实际源码定向、vet、五项夹具、三平台构建和 Windows 原生 smoke 通过；其他平台仍仅交叉构建。符号链接仍在迁移，子模块 Discard 继续按基线关闭。

文首记录当前构建行为；文末保留早期版本的验收步骤和当时边界。当前完成范围以 README、Mayoi 对照清单和本版本验证记录为准。

本地阶段开发（尚未发布）：外部提交/暂存/refs 变化的元数据观察接入 Git 标记、blame 与 SCM/history 失效。本地检查间隔约 1.5 秒，SSH 约 3 秒，IO 在后台；隐藏项目不持续轮询。缓冲内容不因观察而写入或丢弃。当前开发测试/边界见 docs/validation-local-stage.md，发布版仍为 0.42。新构建可用 scripts/build.ps1 -OutputRoot build/local-stage 保持与旧包分开。

本批继续完整 Mayoi 对齐，不等待逐版本验收。Settings 或 Ctrl/⌘ , 打开设置，选择 Mayoi/Claude/Qoder/Matrix 与明暗模式后 Apply settings。主题覆盖编辑器、diff、Markdown 与已运行终端；终端不重启。可设置字体/字号/字重/OpenType、行高、自动换行、Vim、自动保存、终端复制与 diff 默认布局。偏好在 settings.json，可从外部编辑热加载；不合法 JSON 不覆盖活动偏好。旧 editor.json 的 Vim 偏好继续迁移。

自动保存默认保持关闭，开启后静默约一秒保存；冲突、断线、回滚锁和已关闭缓冲不自动写入。Matrix 代码雨只在欢迎页，失焦或减少动态效果偏好生效时暂停。0.8 当时的 Windows 完整分发约 21.14 MB，高于约 20 MB 目标；该历史快照不能代替 README 中的最新完整分发测量。分发测量及当前功能/平台边界见 README、docs/mayoi-parity.md 和 docs/validation-local-stage.md。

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

本地未发布批次：在会话 Changes、Source Control 或独立 diff 标签中按 Alt+Z，或切换 “Wrap diff lines”。用含中文、emoji 的长行检查左右单元格高度对齐、行内视图换行；缩窄窗口及切换左右/行内后，顶部应保持同一逻辑行。复制摘录保持原文，不插入显示用换行；hunk 和评论仍定位原逻辑行。独立 diff 标签关闭重开保留选择；修改全局 Word Wrap 后，已有及尚未加载的标签跟随全局设置。每行 2,000 字节的既有截断仍适用。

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

左右 diff 限制单侧文件 2 MiB / 20,000 行、会话文本预览合计 8 MiB、2,000 个变更文件；超限、二进制和非常规文件显示原因。CRLF 按 LF 对齐；末尾换行差异显示单独提示，重命名按删除与新增呈现。长行显示前 2,000 字节，完整行可打开文件查看。本地后续源码未换行时支持随内容扩展的横向范围：左右代码同步移动，行号、分界、文件标题与操作保持固定；开启换行应清除横向偏移，缩短内容后范围应缩回。当前未保存缓冲实时 diff 的实际接入范围见本地阶段记录；历史发布包主要展示磁盘状态。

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

## 本地未发布：实时与历史 diff

最新本地默认流程：从文件执行 Open Changes，直接进入编辑区 Changes；从 diff 再次执行应返回原文件对应行。锁定参考列后，在其他文件再次执行会复用/创建未锁列的 Changes。Split Right 应复制 diff 的布局、Full 与当前文件/行/像素位置，保留两份独立状态；关闭重开及重启后也恢复该位置。显式 Open Changes 优先于已保存的滚动位置。普通非 Git 目录应报告错误并结束命令宏，不得持续等待；设置里的位置记录不得包含代码正文或越出工作区。最终组合回归和分发结果见 validation-local-stage.md。

后续独立标签：在 Source Control 选 Review all changes 或一个提交，点击 Keep diff in editor。分别保留 Changes 与 Commit 标签，切换到文本后未保存内容保持；Next/Previous Tab 和列移动命令应覆盖 diff，关闭后 Reopen Closed Tab 应恢复原栏及布局。关闭全部文本不应删除 diff。重启仅恢复审阅元数据，不自动启动 agent；对比历史提交时，评论必须绑定该标签的提交。完整跨类型拖放/任意排序与 diff 滚动位置恢复仍待迁移。本批独立标签的验证不能沿用前批 19.985 MB 包及其 smoke。

Review all changes 应包含仅存在于未保存缓冲的修改；编辑、Undo 后实时更新，磁盘与 index 保持。超过 2000 个变更文件仍保留全部文件头，远处内容按视口或定位需求读取。历史提交固定首父与目标对象，改变工作树、未保存缓冲及 HEAD 不应改变已选历史内容。所有原有写入保护继续生效。单侧文本上限 64 MiB；完整性能基线及当前批次原生 smoke 尚待验证，记录见 validation-local-stage.md。

## 本地后续：混合文本/终端/diff 标签

在同一栏打开文本、Ready shell 和 Changes，拖动标签到另一个标签前，确认显示顺序、Next/Previous Tab 和保存后的 Columns.Tabs 顺序一致。拖到编辑区中间应进入该列，拖到左右边缘应新建列，最多八列；同列只剩一个标签时拖到自己的边缘不应制造空列。拖入已显示同一文档/同一 diff 的目标列应保留目标视图，合并来源而不写脏缓冲。关闭后选视觉相邻标签，Reopen Closed Tab 回到混合位置；重启的 shell 是 Ready，不自动启动 agent。运行中 VT 拖动后继续向原连接输入，铃声/关闭保护保留。跨工作区、过期目标、关闭后的投放忽略。图片和系统外部文件/面板拖放仍待迁移。

## 本地最新：面板终端拖放

关闭所有文本文件后，仍能将面板终端拖入空编辑区；没有实际投放时不应凭空改变列布局。投放后继续向原连接输入。关闭文件、重开标签和重开宏不得受空投放区影响；保存布局损坏或正在恢复时，等待处理完成再拖入。

## 本地后续：图片混合标签与列

打开文本和图片，使用 Split Right：左右都显示图片，右侧重新适配而左侧缩放保持；切列后缩放只影响目标图片。拖图片标签到文本前、另一列或边缘，顺序和焦点应更新。移到已有同路径图片的列时保留目标视图；被合并的旧标签不能被迟到投放恢复。关闭图片选相邻标签，Reopen Closed Tab 回原栏和混合位置。保持另一列有脏文本，整个流程不得改写或丢弃缓冲。

两列显示同一图片，在一列放入 Ready shell，锁定另一列并重启；图片按原栏/顺序恢复，图片视图独立、解码源可共享，shell 保持 Ready。关闭后台图片不得切换当前列或取消仍打开图片的文件观察。图片批次的分发/原生验证另记，不能沿用前批 smoke。

## 本地后续：终端 Split Right

在编辑区显示一个终端，执行 Split Right：右列在同一工作区目录启动新 shell，不能再次运行原 agent 命令；切回左列输入仍到原连接，原 generation/提醒和脏文本保持。关闭右列只关闭新 shell；重新打开或重启恢复的是 Ready。新 shell 启动失败时不留下新增空列，原列权重与焦点恢复。已有其他标签或锁定列时保留用户布局；后台失败不切换当前项目。八列或十六个 shell 时拒绝新增，SSH 断线时不改变布局，也不启动默认本地 shell。自动测试只能启动普通 shell，不调用付费模型。

## 本地后续：标签菜单与滚动

打开十多个文件，切换到首尾标签，应自动滚入视野；自行横向滚动后不应被每帧拉回。悬停查看完整路径。右键背景标签 Copy Path 不应切换当前文件；Reveal in Explorer 展开父目录并选择目标文件，Show Preview/Show Source、Split Right 和列移动应作用于右键目标。终端的 Move to Panel 保留原 VT 和运行状态。

关闭自动保存时，Close Others 保留最后一个脏视图。Close All 依次显示 Save/Discard buffer/Cancel：保存成功后继续，取消停止，保存冲突保留内容与外部磁盘字节。自动保存开启时等待安全保存结果，保存期间继续编辑不能被关闭丢弃。把等待队列中的视图移到另一列，旧队列应跳过它；切换工作区后迟到菜单不能关闭原文件。外部文件拖入等后续范围单独验收，不能据菜单通过宣称全基线完成。

单个脏标签 Close → Save 后也应完成关闭；保存期间继续输入则保持标签。批量关闭中先 Save、再把该等待视图移出原列，保存仍应完成，但旧关闭队列不得关闭新位置的视图。

## 本地后续：项目图标

Settings → Project icons，或命令面板 Project Icons 开关；默认关闭时保持项目缩写。打开多个项目，在项目根或 public/ 放置 favicon/logo，或使用 HTML/TSX 声明图标、MyGo/原生应用图标；开启后后台项目也应显示 24 DIP 图标，徽标提醒数字、脏点和切换行为保持。坏图应回退到下一个可用候选，没有图标时保留缩写。

关闭图标释放缓存并恢复缩写，重启设置应保留。扫描中关闭项目或同路径重新打开，不应接受旧项目的迟到结果；缺失图标避免每帧重扫，一分钟后重试。远程图标使用已有 SSH，不从外部 URL 下载；断线时保留缩写或既有缓存，不阻塞 UI。PNG 等位图缩到最多 96px，SVG 用既有解析器，单次读取保持上游 64 MiB 限额。平台实际运行与交叉构建证据分开记录。

## 本地后续：工作区内 Untitled

后续 Loose files 与文件启动增补：在空窗口点 New File/Open Files，或任意项目中点 Loose files，应进入独立文档容器，不创建项目、加载当前目录或出现伪根。草稿可输入/撤销/分栏；保存只能明确选实际路径，取消保留正文。切到项目再返回，隐藏脏缓冲仍受窗口关闭保护。已命名文本/图片重启恢复路径与视图，读取磁盘正文，状态文件不含未保存文本。快速打开只列已拥有路径；工作区搜索/目录操作不隐式使用 cwd。

使用相同 --state 启动本地包，选项在位置参数之前：传入多个文件/目录后应按顺序打开，已有项目/会话内文件回到原容器，项目外文件进入 Loose files。`--goto <文件>:行[:列]` 使用 1 开始的行列，中文/emoji 正确；普通位置文件名不解析冒号。再次打开脏文件不得读盘覆盖。原生 smoke 增加实际第二/第三进程的目录与 --goto 转发，不等于 CLI 安装器或多窗口已完成。

后续单状态目录启动交接：启动本地测试包后，使用相同 --state 再运行一次，应聚焦已有窗口而不是打开第二个状态写入进程；加 --repo 指向另一个本地目录，应交给原窗口打开，原脏缓冲保留。应用繁忙时请求按顺序等待。最大化窗口不应被取消最大化，最小化时恢复。结束原进程后可重新启动；杀掉进程后的陈旧端点不能阻止内核锁重新获取。无认证/相对路径请求不进入应用。任意位置文件参数、行列定位和 CLI 安装另批。

后续侧栏内部投放增补：从文件树拖文件到标签前、列中间或左右边缘，应在指定位置打开/分栏，复用已打开的共享脏缓冲。从搜索的文件标题或命中行拖入也应工作；Unicode 命中选区正确，读取期间内容变化只刷新结果，不改变新缓冲或选区。其他工作区、目录外或 .git 载荷不得打开。SSH 工作区内部文件可拖入该工作区编辑列；拖到编辑区/底部终端时直接使用主机路径，不重复上传。投放 UI 回复绑定原 VT/generation，换进程后不得收到旧路径。SCM 和侧栏移动/复制另批。

后续系统文件投放增补：将本地文本与图片一起拖到标签前，顺序应与投放列表一致；拖到列中间，在当前标签后打开；拖到左右边缘，首个可读文件成功后才出现新列，二进制/缺失文件不留空列。已打开文件复用原缓冲、共享撤销；锁栏的明确投放仍进入该栏。读取期间换栏/换标签不得抢回焦点，关闭原目标列不得重新建立它。目录按单窗口项目模型打开，文件保持原归属。

拖到编辑区或底部的运行中终端：请求 bracketed paste 的程序收到对应标记，普通 shell 收到路径文本，两者末尾均没有 Enter；Windows 默认 PowerShell 的空格/单引号/$() 路径保持字面值。SSH 终端先上传、显示既有进度，完成后只粘贴到原 VT/generation，换进程后不得收到旧路径。此批自动测试通过 UI 引擎的原生 FileDragOver/FileDrop 事件，不等于实际 Explorer/Finder 手势实机验收；侧栏内部文件拖动及远程编辑区上传另批。

后续 Open Files 增补：在已打开本地项目的 Files 侧栏顶部点击 ⋯ → Open files…，选择项目内文件和项目外文本/图片。原已打开脏缓冲应保留；项目外文本编辑保存后应写入原所选文件，磁盘修改后可刷新；图片应能分栏、关闭重开、重启恢复及重载。取消不改变标签；项目关闭后迟到的选择结果不得重开文件。目录、二进制、Git 元数据应拒绝；普通内部 open 调用仍不得越界。SSH 项目不显示可用本地选择入口，防止本地文件混入远程工作区。自动测试注入系统选择器结果，不替代平台系统对话框实机验收；完整文件拖入另批。

后续本地 Save As 增补：在 Save as 提示点击 Browse save path…，可使用系统选择器选项目外常规文件。取消不丢正文；后续保存、关闭重开与重启恢复应保持实际路径和独立视图，重启只读磁盘内容。选择已有目标后，应用显示目标并等待 Replace file；Back to path 返回选路径，取消保留原文档。确认期间目标发生变化、目标为另一个已打开缓冲、Git 元数据（含父目录别名）或非常规文件时拒绝写入。更改已选绝对路径的文本不能继承原生选择器授权。SSH 沿用相对路径。此增补替代下述历史 Untitled 批次的“任意路径/覆盖尚未接入”范围描述；当前系统选择器交互自动测试使用注入回调，不视为人工操作系统对话框验收。

在已打开工作区执行 New File：应直接出现 Untitled-N，不先创建磁盘文件。打开两个草稿，输入、分栏和撤销应互不串线或按共享视图规则同步。Save 首次询问工作区相对路径，提示明确草稿名称；取消不丢内容，确认新路径后所有共享视图改名且保留撤销。现有文件不能被无确认覆盖，Git 元数据路径和目录外路径仍拒绝。

Save All 应逐个询问多个草稿的路径，取消停止剩余提示并保留未保存正文。关闭文件夹选择保存时也应等待这些路径；取消后文件夹保持打开，重试能继续。Untitled 不启动自动保存、磁盘检查、blame/marks 或 diff，正文不出现在 state.json，关闭丢弃后也不进入重开历史。真实 SSH 首次保存写入原远程工作区。无项目窗口、任意路径与覆盖确认等后续能力不在本批范围内。

把终端面板的芯片拖到编辑区标签前、中间或两侧，应复用原 VT；拖回可见面板或拖动时出现的 Drop terminal here 区域，应回到底部面板并清理空的非锁列。两次移动后输入仍到原连接，generation、提醒和脏文本保持。普通文档/Changes 不能投放到面板，拖动它们不显示终端专属回放区。Ready shell 的 Start shell 是显式操作，恢复或拖动不得自动启动 agent。关闭后或跨目录的终端投放忽略。分项性能数据见 performance-local-stage.md，完整基线仍待测量。

CLI 安装入口本地验收：命令面板执行 Install 'mana' Command。Windows 应只增加当前 MANA.exe 所在目录，关闭后重开终端检查 `mana --goto <文件>:12:3`；DLL 与程序保留同目录。再次安装不重复，搬迁后重装更新自有条目，Uninstall 只删本程序新增的条目，预先已有的 PATH 保留。macOS/Linux 应安装可执行且带 MANA 标记的脚本，外来同名命令拒绝覆盖，授权取消正常返回。系统安装是用户明确操作；自动测试不修改真实 PATH/系统目录、不触发管理员授权。上述真实系统流程尚待人工/实机验证，不能用隔离测试替代。
无目录终端本地增补：未打开项目时执行 New Terminal 或 New Terminal in Editor Area，应在用户主目录启动 shell；Loose files 不因此变为项目，目录树、搜索和 Git 不扫描主目录。终端可移到编辑区/面板、隐藏或切到其他项目再回来；关闭只结束该终端，项目脏缓冲保留。终端标签布局重启后显示 Ready，不自动运行 shell；显式重开关闭标签启动新 shell。仍须通过当前构建原生 smoke 才记录为新包运行证据。
SCM 文件拖放本地增补：在 Source Control 从 Staged Changes 或 Changes 拖普通文件行到右侧审阅区域，应切回 Files 并打开当前工作文件；已打开且未保存时复用原缓冲，正文不保存到磁盘，index 不改变。已删除文件和 submodule 不应提供普通文件拖动，提交行保持历史审阅。本批接收区不等同于完整 SCM 侧栏/编辑器共存布局。
Explorer 文件复制投放：将系统文件/目录拖到 Files 树目录行，应复制到该目录；拖到文件行应复制到它的父目录；拖到空白树区域应复制到项目根。重复投放应生成 copy/copy 2，原磁盘文件、私有未保存缓冲和来源均保留。SSH 目录投放使用上传，结果应出现在远端树。非法/工作区外/.git 目标拒绝，切换工作区后过期投放不得发布到新工作区。局部成功不回滚已复制项，错误需显示；SSH 上传时可用 Cancel file transfer 取消；文件操作结束后再关闭目标容器。系统 Clipboard Copy/Paste 入口尚未接入。
Explorer 剪贴板增补：单击树文件后 Copy 应复制文件列表而不是正文；选目录或文件后 Paste 应复制到该目录/父目录，重复粘贴生成 copy/copy 2。Enter/双击进入编辑器，正文 Copy 应恢复文本行为。图片/异步文本的鼠标预览保持侧栏焦点。右键 Copy/Paste 同样可用。远程复制文本仍匹配剪贴板时可在本地下载/同 SSH 主机复制/另一主机粘贴；修改剪贴板后旧远程记忆失效，本机文件列表优先。实际系统剪贴板与外部文件管理器互操作尚需 Windows/macOS 实机；自动用例只使用 Tester 的独立剪贴板。
独立 SSH 传输增补：在空白远程树右键 Upload…，系统多文件选择器应从本机 home 开始，上传到远程根；在目录行/文件行使用 Upload 分别传到该目录/父目录。Download… 应选择本地目录，默认 Downloads，支持文件和目录成员下载。重复下载生成副本，不覆盖已有文件；完成出现 Reveal downloaded file。取消/选择器错误不得留下 busy 锁，目标 .git 目录拒绝，选择器返回前切换工作区不得开始传输。真实系统对话框与外部文件管理器在自动夹具之外另行实机验证。
远程项目中的本机文件：在 SSH 项目使用 Open Files 或将本机文本/图片拖到编辑区，应打开原本机路径，远端不得出现上传副本。编辑保存应只更新本机；SSH 断线后自动保存、磁盘变化跟随和本地 Save As 仍可用，其他项目脏缓冲保持。图片、文本分栏、关闭重开及布局的 External 本地标记保持；布局恢复只在远程项目连接后按现有流程开始。侧栏文件投放仍复制上传，终端投放仍上传后粘贴路径，不与编辑区行为混淆。
混合文件暂存：在远程容器打开本地 Git 仓库的文件后断开 SSH，Stage Change 应写入该本地仓库 index，磁盘文件不保存，缓冲仍脏；远程 SCM 仓库/Undo 状态不应变为本地仓库，真实本地 index 恢复记录仍存在。合并当前 index 的扩展确认、其他缓冲/运行终端和过期版本保护保持；预览 Open file 返回原文档并结束当前待确认预览。

## 本地未发布：临时预览标签

在 Files 单击文本或图片，每栏只保留一个斜体预览；再单击另一文件应替换，旧预览不进入关闭历史。双击文件、双击标签、Enter 或标签菜单 Keep Open 后，继续浏览不应替换它。编辑预览（包括另一分栏的共享缓冲）后保留；保存进行中、待关闭确认和受保护文件操作也保留。读取不存在/二进制文本或损坏图片失败时，原预览及其他脏缓冲保持。

搜索结果单击命中应预览并选中原文，键盘留在 Search results；连续浏览命中替换预览，Enter/双击保留并进入编辑器。过期搜索结果仍拒绝错误选区。快速连续选择后，迟到读取不能替换最后选择；单击后读取未完成时立即显式打开同一路径，应保留该文件。重启后恢复预览标记，跨栏拖动后固定。SCM 仍使用既有预览与 Keep diff in editor，直接临时提交 diff 标签入口继续迁移。

后续提交预览入口：SCM 单击提交时，在右侧现有工作栏临时预览其 diff，左侧提交列表保留键盘焦点；连续选择提交只替换当前预览。双击或 Enter 后保留并进入右侧，下一次预览应留住已保留标签。点击已保留提交复用同一标签，不降级成预览。锁栏引用保持，隐式打开进入工作栏；清洁文本预览可被提交 diff 替换，其他脏缓冲、磁盘文件/index/HEAD 不变。SCM 旁编辑栏内切换文本标签后，文本命令应作用于该文档；diff 的换行/评论/导航应作用于可见提交。前段“直接临时提交 diff 标签入口继续迁移”是前批记录，以本段当前源码为准。

SCM 工作文件往返：在提交 diff 中点 Open file，应在右侧打开当前工作文件，并保留左侧 SCM。修改但不保存，切回提交标签，再点 Open file，应返回同一脏缓冲；历史 diff 的字节保持原提交，不把工作缓冲当历史内容。旧单文件 SCM 审阅的 Open file 同样提升到右侧，停止隐藏独立审阅读取。重新显示缓存 diff 后，应按实际视口宽度重排，按钮在正常位置且可点击；不能依赖新的 Git 读取才能恢复布局。用户在异步读取结束前已离开 SCM 时，迟到结果不重新打开侧栏。本地及系统 OpenSSH 回环覆盖范围见阶段验证记录。

共享工作 Changes：连续点击 SCM 的 Staged Changes/Changes 行和 Review all changes，右侧应复用同一个 Changes 标签；同一路径同时有两层时，点击暂存行定位 Staged，点击工作改动定位 Unstaged，不能始终偏向未暂存。Open All Changes 命令也使用同一标签。Merge Changes 行打开工作文件；历史提交保持独立。左侧选择文件后的 stage/unstage/revert 继续使用原预览/确认/恢复，不允许历史提交的只读 diff 暴露 hunk 写入。行选择的无障碍标签带层名，摘录与评论必须来自实际选中的层；清洁状态可保留空 Changes 标签，不以标签销毁判断仓库是否清洁。

SCM 列表：点击分组标题折叠/展开，该组文件隐藏但其他组与右侧编辑标签保持；Refresh source control 后折叠状态保持。折叠前面的分组后，再点击提交仍应打开该提交。聚焦 SCM entries，Home/End 应跳过分组标题、到达可见文件/提交；Enter 打开或保留所选项。Space 对文件行暂存、对 Staged Changes 文件行取消暂存，复用现有恢复记录；有未保存缓冲、IO 或运行中 agent 时仍拒绝，标题/提交/Load more 不能触发该写入。折叠状态为工作区内存状态，不保证重启保持；完整多选仍另行迁移。

SCM 树形列表：View as tree 或 Settings → SCM files as tree 切换并保存偏好。检查目录优先、单子目录合并，点击目录或 Enter 展开/折叠；同路径在不同分组内独立折叠，刷新保持状态。Space 选中目录不写 index；文件仍进入共享 Changes 标签与对应层。关闭树形视图后当前 diff 和文件选择保持，重新开启保留本次工作区的目录折叠状态。SSH 目录使用相同交互；回环自动测试不替代远程实体主机验收。

SCM index 多选：点击一文件，再 Shift 点击另一文件形成范围；Shift 上/下可缩小/扩展，Shift Home/End 到首尾文件，Ctrl/⌘ 点击切换单项，Ctrl/⌘ A 选全部可见文件。修改选择时键盘保持在 SCM entries。Space/行内 + 或 −/右键 Stage Changes 或 Unstage Changes 对选中行同侧批量执行；未选中行的按钮/菜单只影响该行。跨 staged 与 working/untracked 的选择不会混用 index 侧；重命名取消暂存包含旧路径。完成后换组 key 被清除，折叠目录/组清除隐藏选择。保留 index 恢复、脏缓冲、运行中 agent 和 IO/SSH 保护。

批量 discard：选择工作/未跟踪文件后右键或悬停行内 Discard Changes…，确认区应列出本次所有相对路径，并说明 Trash 或 SSH 删除；Cancel 不写盘。Confirm 恢复 tracked 到 index，untracked 在本机送 Trash、SSH 删除，提前保存整组恢复副本；Undo SCM file revert 恢复整组，重复可 redo。对未选中行调用只作用该文件，staged/冲突/submodule 不混入。确认后任何文件/HEAD/index 变化应拒绝且不部分恢复其他文件；写入失败保留草稿并对仍匹配本次写入的文件回滚，检测到并发编辑则保留用户内容并报出恢复路径。旧单文件恢复记录继续兼容。当前每文件 16 MiB、整组 before+after 32 MiB；系统 Trash 的真实设备操作仍需与注入回调测试区分。

本地多窗口补充：命令面板运行 Open Folder in New Window… 或 Alt+Ctrl/⌘+O，选择另一目录应出现独立原生窗口，同目录再次打开应聚焦原窗口。分别打开脏文件，取消关闭应保留正文；确认关闭只结束该窗终端，其他窗口 shell/SSH 保持。重开目录应显示原已保存会话 ID/工作目录。设置修改应跨窗生效，全局 Quit 的取消保留所有窗口。ProjectTabs 自动聚合/拆分、重启恢复窗口分组及 macOS/Linux 实机验证尚未完成；此说明取代旧段落关于第二窗口入口未开放的状态。

窗口重启恢复增补：各窗口打开不同项目，可在一个窗口保留多个项目，并在另一个切到 Loose files 打开已保存文本。使用全局 Quit 退出后重新启动，应恢复窗口数量、每窗项目顺序、活动项目/会话及各自文本/分栏路径，不把项目合并到首窗。未保存正文仍不进入状态文件；终端/agent 不自动重新运行。局部关闭只移除该窗的重启记录及其 Loose files 布局，保留其他窗口，最后一个窗口关闭保留下次恢复记录。原始单窗口 state.json 继续兼容。Windows 可运行 scripts/test-window-restore.ps1 复现隔离的连续两轮原生启动/退出/文本恢复及截图；其他平台还须实机验证。此项取代上一段“重启恢复窗口分组未完成”的状态；ProjectTabs 自动聚合/拆分仍待迁移。

ProjectTabs 容器增补（本地验证中）：Project Tabs 开启时 Open Folder in New Window… 将新项目放到当前原生窗口的项目 rail；关闭该设置时分离已创建的 application 项目窗口组。切换后脏正文、光标、会话和运行中终端应保持。共窗关闭遇到任一项目脏缓冲必须先确认，取消清除整组关闭批准。旧 MANA 单 application 内多个项目暂仍保留原组，逐项目拆分、聚合 rail 拖放/完整菜单尚待迁移，不算完整 ProjectTabs 基线。窗口恢复测试脚本显式使用 projectTabs=false，原无 hostId 状态兼容；新 hostId 保存同窗归属。此项取代旧段落“新窗口命令总是创建独立物理窗口”的描述。

旧项目组迁移增补：旧 state 中一个组的多个独立项目在启动时拆成独立 owner；Project Tabs 开启时仍在同一原生窗，关闭时每项目单独窗口。原 session ID/worktree/checkpoint、文件/分栏布局与项目顺序保留，受管理 worktree 别名继续跟随源会话，不在运行中转移现有文件/终端回调。此项取代前文“旧单组逐项目拆分未实现”。运行期 Open Folder/最近目录/SSH/目录投放/CLI 目录为新项目建立 owner，按设置同窗/分窗，保留原项目私有缓冲；已有目录复用。Next attention 可跨逻辑项目及窗口，激活原会话/终端，关闭成员不被唤醒。scripts/test-window-restore.ps1 的 -LegacyGroup（旧单组）或 -LegacyState（无 NativeFrames）可分别叠加 -ProjectTabs 验证旧状态恢复；不叠加时验证分窗模式。聚合 rail 拖放、完整菜单和性能对照仍待迁移。

聚合项目栏交互增补：多项目同窗时，左侧项目栏可滚动，项目方块可拖到另一个方块之前或空白处末尾，当前正文/未保存内容不切换，重启顺序应保持。把本机目录拖到栏中会打开独立项目 owner，非目录文件不当作项目；原正文保留。右键提供 Reveal in File Manager（SSH/Loose files 禁用）、Copy Path、Close Project/Close Project Group、Close Other Projects。后台复制路径不激活该项目；远程复制服务器原始路径。关闭组包括其别名和 Loose files，脏文件和运行终端必须先确认；Save and close 等待保存完成，Keep open 停止批量后续，Discard 不写私有正文。状态写入失败应保持项目打开；worktree/checkpoint 不删除，其他项目终端保持。Loose files 的后台响铃也有角标和原因提示，可通过 Next attention 跳回原终端。此项取代旧段落关于聚合 rail 滚动/拖放/基础菜单尚未实现的状态；快捷键覆盖及整体性能/平台验证仍继续。

导航增补：Next/Previous Project（Shift+Ctrl+] / [，macOS 用 ⌘）按可见栏循环；Project Tabs 开启时 Ctrl+Alt+1…8 选择对应项目，Ctrl+Alt+9 选最后项目（macOS 为 Ctrl+⌘）。当前列标签用 Alt+1…8、Alt+9，macOS 用 ⌘；9 不是固定第九项。测试标签包含文档、终端、图片和 diff，并检查只切换当前列、自定义绑定/移除/和弦优先、终端按键不泄漏及代际保护。切换 owner 取消其待执行宏，返回不会继续旧宏保存。命令面板 Close Project 必须显示与项目栏相同的整个项目确认，Keep open 保留项目与 Loose files 草稿；兄弟项目/终端保持。Loose files 的 Quick Open 按钮、快捷键与命令面板均只索引明确打开的有名文件，不扫描当前工作目录。多项目依次更改 agent 选择和启动命令后应相互保留，配置回归不启动任何 agent。

紧凑主界面：文件编辑时默认不挂载旧项目/会话面板；顶栏 Sessions 或 MANA → Toggle Sessions/命令面板可打开 260 px 列表，再用 Hide sessions 关闭。反复开关应恢复编辑区宽度，保留同一文档/私有正文/光标。Changes 审阅模式默认显示会话列表；手动收起后选中会话仍应有 Launch agent 和配置入口。MANA 菜单提供 Open Files、Open Folder、新窗口、最近项目、Source Files、Loose Files、Connect to Host、Settings 与快捷键设置。Loose Files 后选 Source Files 应返回同一 owner 的原 source，不重载脏缓冲。小于 600 px 时顶栏 Sessions/Settings 移入菜单，Quick Open 和 Next attention 保留；760/360 px 的标题/文件名边界沿用固定上游用例。此开关只保留当前 owner 的运行期选择，不改变现有保存布局格式。侧栏收起后后台 agent 的项目角标和 Next attention 仍应定位原终端。

列内工具：锁定/解锁和 Split right 位于 35 px 标签栏的右侧；锁定仍只保护自动打开目标，不是只读，空锁列可解锁。正文工具栏的 Editor actions（⋯）包含 Undo、Redo、Find、Replace、Comment、Vim mode、Toggle Word Wrap、Save As 和 Markdown 预览开启时的 Refresh preview。宽列有 Find/Comment/Replace 快捷图标，窄列用菜单；Save 和 Markdown/SVG 预览图标保持可见。后台列菜单应先定位它原来的文档，Undo/Redo 保持共享分栏历史，不保存私有正文。Vim 开关应即时同步同一 Store 下的后台 owner，保留原文本/会话/终端。修改后的 Markdown/Vim 流程用菜单选择 Vim，不再查找旧 checkbox。

## Sticky scroll 与光标跳转（本地未发布）

在 Files 打开较长 Go/TS 等代码，滚动进入函数或 if/for 内部，顶部应固定显示其作用域行与原行号，最多5行且不超过视口高度三分之一。横向滚动时置顶代码一起移动；点击置顶行应跳到定义，正文和脏状态不变，写锁时仍可导航。Markdown/纯文本不启用代码作用域置顶。

在换行长文件跳到末尾或远处行，光标整行应可见。手动滚轮滚动后，界面不应被持续拉回光标；另一个分栏修改同一缓冲时，当前分栏保持自己的滚动位置，置顶标题随最新正文更新。被置顶区域覆盖的评论/Git点击标记不得抢走置顶行点击。系统/内置主题与字体变化后置顶行同步更新。

Windows目录别名补验：实际junction须指向正确文件身份；通过别名选择Git元数据、预览工作区外资源或把会话工作树重定向到另一个会话时，操作应拒绝且源/其他会话快照保持；普通工作区内目录别名编辑允许。自动测试使用私有临时目录，不需要对用户仓库创建链接。符号链接权限不足的用例继续单列SKIP；junction覆盖不代表符号链接已实机验证。

作用域面包屑：路径栏跟随当前文档光标显示末两级代码块，点击应跳到定义并把外层置顶行留在上方；分栏的光标/滚动分别保持，正文和磁盘不因导航而改变。迟到点击遇到正文版本或工作区变化时不应跳进替代内容；预览模式和纯文本不显示代码作用域。相关隔离及实际组合源码结果见阶段记录。

目录别名保护检查：使用自有测试目录，打开文件后将目录别名改向另一目录，Save或Refresh应提示位置变化且保留原缓冲/两个目录内容。普通别名、显式SaveAs、分栏共享与SSH仍须通过原流程。自动化回归见阶段记录；本批不发起用户验收。

目录别名打开补充：旧文档有私有修改时改向alias，再打开新目录的同名文件，应分别保留两个buffer。lookup-opened-scope诊断先失败、候选修复后实际批次打开通过；最终组合验证见本地记录。

本地主机选择与Remote Folder：MANA → Connect to Host…列出SSH配置/最近主机；连接后可用路径前缀、~/父目录/Tab进入与Enter打开。连接中Escape返回主机列表，再按一次关闭；取消picker不应断开其他项目的既有SSH连接或清除私有正文。已连接项目用Open Remote Folder…，旧URL流程使用Connect via SSH URL…。命令面板和自定义revealFileInOS别名可定位当前本机文件，remote/untitled禁用；OS文件管理器实机界面另验。真实loopback、渲染截图及失败修复见本地记录，完整基线尚未验收。

### 本地源码：符号链接边界增补

源目录链接暂存使用链接文本及 Git 120000 模式，保留重复预检、恢复和外部目标保护。正常保存、会话恢复、整组回退的路径保护不变。Windows junction 不等同于 file symlink，仍拒绝暂存且预览不遍历；普通目录别名打开的缓冲按已固定实际路径参与 diff。Windows 占位文件、原始 Git 链接 blob、真实 junction 归属/拒绝已通过测试；本机无权限创建真 symlink，相关用例明确 SKIP。SSH 真链接和 Mac/Linux 实机未完成，不能按全平台能力验收。构建/原生结果见 validation-local-stage 最新记录。

会话链接预览：Session/Unstaged和未跟踪raw diff以链接自身目标文本为预览内容；普通本机文件读正文前比对文件身份。原有会话checkpoint、hunk/整组回滚保护与数据格式保持。占位链接三层边界、junction拒绝与旧回归通过；真symlink测试因Windows权限SKIP，不能据此验收真实链接或全平台会话特殊条目恢复。最新构建/原生结果见本地阶段记录。

横向光标/保存协调增补已进入本地构建：长行定位、Tab像素宽度、首次viewport布局与旧宽度失效已接入；会话预览非阻塞读取加入Windows自有文件锁。实际核心94项中91PASS/3能力限制SKIP、应用定向/vet、三平台构建与Windows原生通过，程序A54236EC。完整381项应用结果属于更早B83快照，不能代替当前源码全部验证。源目录与会话保护/旧数据格式保持；完整性能、内容区高度优化与其他平台实机继续，详见阶段记录。
