# Mayoi 固定基线对照清单

2026-10-23 用户Intel Mac完整基准已返回coverage PASS（16入口/21场景/252样本），不再属于待运行。SCM状态帧中位2.416对Mayoi0.868ms，约2.78倍且范围无重叠；项目切换/SCM滚动及部分查询也有差距，性能等价未通过。仅收到最终三位小数汇总，原始样本/环境/profile未取得，详见docs/macos-performance-results.md；Windows结果不外推到Mac。

2026-10-22 当前源码完整性能队列完成：固定Mayoi16入口/21场景/252有效样本，精确计数、零失败/跳过/清理错误且源码保持。九编辑场景本批中位均较低；SCM状态帧+0.22%（范围重叠），高亮+11.34%、一个模糊查询+4.82%和SCM空闲+0.56%仍保留，不宣称全面等价或把不同批次拼成累计提速。无产品源码更改，无新上游导入，原MIT保持。新Mac脚本复用原基准的预编译程序，实际Mac性能待独立运行；详见docs/performance-current-cohort.md。

2026-10-22 Intel Mac实际自更新/重启通过：用户返回完整 Native macOS signed update/relaunch PASS。报告目录 `/private/var/folders/v9/djcvb6692pq81ndbdyzfvlt80000gn/T/mana-mac-update-25243540`；PID12270→12429，版本0.42.1，feed与归档下载各1次，passed=true。原生更新窗口、脏缓冲阻止退出、取消保留、保存后重启、状态锁释放均为true；驱动确认文档/会话恢复及源/兄弟快照保持，工具确认完整分发逐文件核对及独立进程组清空。依据用户实机输出，不是交叉编译推断。此前“Mac实际更新待验”由本结果补充；不扩大为Apple签名公证、公开更新服务、物理点击或全部Mayoi性能通过。

Mac更新验证准备（2026-10-22）：复用固定MyGo f58e5a0d8ba9的原更新引擎与既有MANA诊断驱动，只在mana_update_smoke标签增加隔离.app目录布局；新增自有internal/updatetest/macprobe工具及签名篡改/文件集合/结果证据测试。无新上游源码导入，原MIT/版权保持。工具三项、布局一项七场景及root/Darwin vet通过，Windows实际更新E2E self-update-real-577011148再次PASS（PID5292→37280、feed/download各1）。Intel双版本本地包已交叉构建，43个ZIP文件内容和执行位读回核对；Mac实际更新仍待运行，不改普通分发、不推送、不启用公共渠道。详见docs/macos-update-validation.md。

2026-10-22 用户 Intel Mac 实机补验：完整包 `MANA-Code-Intel-Mac-20261021-220603-SCM-Startup` 的40项文件校验全部OK，`bash ./test-macos.sh` 返回 Native macOS smoke PASS，报告目录 `/var/folders/v9/djcvb6692pq81ndbdyzfvlt80000gn/T//mana-code-smoke.Sbkf7P`。双Ghostty、真实bell/notify、后台提醒、自动diff、hunk/撤销、源目录/兄弟会话保护、多窗口与恢复等报告项通过；随后 `open "./MANA Code.app"` 启动成功，用户初步检查功能可用。A/B diff单次观察均736ms，不作性能结论。未单独返回本轮environment.txt，未逐项确认菜单、中文IME或截图粘贴；Mac实际自更新/重启、签名公证、Apple Silicon和Linux实机仍未验证。此记录补充此前新bundle待验状态，不改写历史构建/测试日志或已测试ZIP。

最新SCM/启动本地范围：按不可变状态复用批量按钮显示结果，实际Git/会话/回滚检查不改；复用已关闭gzip解压器的工作空间，279XML与全部语言/规则保持。固定完整状态帧18样本中位约-4.44%但仍比同批Mayoi高6.74%；独立普通Windows窗口响应18样本约-11.38%但仍高12.35%，范围重叠且不验证文本就绪。完整应用431项428PASS/3SKIP，另补两项截图PASS并实际查看；核心原夹具失败保留、无源改动隔离路径包4PASS及其他核心90项/正式语法5项344语料/vet通过。当前真实Windows更新重启及普通四架构构建/Windows原生通过，新Intel.app已打包待实机，未标为完整性能或全平台验收完成。见scm-startup-performance-stage.md。

行diff性能本地增补：在固定原Myers回溯中预分配操作空间，算法、hunk边界、原上限/回退及应用/回滚保护保持。原10万行同批中位0.557417→0.437249ms、分配458440→246736B/op；三方原场景及短输入诊断共72有效样本，不作为整个UI或全部性能追平证明。实际150项相关回归、根vet、四架构普通构建和Windows原生smoke通过，零跳过/失败；Mac/Linux本轮仅交叉构建，详见linediff-performance-stage.md。

SCM性能本地增补：复用不可变状态比较结果，保留statusRead/自动diff、历史重建、发布身份与原回滚检查。原2,000文件夹具三方18样本中位旧MANA0.847090→候选0.794187ms（约低6.25%），同批Mayoi0.724839ms；范围重叠、仍有差距，不标为性能追平。实际62项相关应用全部通过，workspace/sourcecontrol完整模块66PASS/4平台能力SKIP/0FAIL，根vet、普通四架构构建和Windows原生smoke通过。改变读取合并节奏的另一候选未接入。Mac/Linux本轮仅交叉构建，详情见scm-performance-stage.md；旧完整应用/252性能样本保留各自源码边界。

Windows真实更新后续：隔离双版本MANA原生进程已通过签名安装→脏退出保护→取消/保存→新PID/新版本→文档恢复及源/兄弟保持。修复独立状态锁在SDK重启前释放，24项相关回归及普通四架构构建/Windows原生smoke通过；诊断操作桥不进入普通分发。Mac新bundle更新/公开服务/生产签名仍待验证，不能把这批Windows证据扩展到Mac或物理点击。

更新适配最新范围：带版本生产构建、显式feed/key、未签名Mac `.app`、本地签名工具已接入；固定协议测试、新四目标归档和真实发布工具→原安装器loopback互通通过。公开更新服务、运行中MANA自更新/重启、新bundle Mac实机尚未完成。当前完整分发约22.6–24.8MB，符合用户新设30MB上限，体积优化后置。旧20MB预算与Mac验证记录保留各自历史语境。

原生更新状态后续：已接入固定基线的 native.Plugin 注册及 Enabled 平台菜单，六项相关回归、vet、四架构构建和 Windows 原生 smoke 通过；下文“尚未注册”是接入前核对记录。当前开发构建禁用更新，MANA 自有发布 feed/签名与实际安装/重启验证未完成，Mac 还需 .app 包。接入使完整分发增至约22.6–24.7 MB，体积优化未完成，不将此批称为达到20 MB或更新功能全部验收。

最新状态：目录身份修复包已在用户 Intel Mac 返回原生自动 smoke PASS；Windows 同包源码的原生 smoke 亦通过。完整分发 Windows 19.782 MB、Intel Mac 19.545 MB、arm64 Mac 17.985 MB、Linux 19.372 MB。Mac 菜单/IME/截图粘贴等人工检查及 Apple Silicon/Linux 实机仍未完成。下文旧 425 项全量和 252 性能样本仅覆盖目录修复前冻结快照，历史“Mac 仅交叉构建”以此最新记录为准。下一阶段范围、原因与预估见 [下一阶段计划](next-milestone.md)。

基线：sorrycc/Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。当前开发目标是全部用户功能与可测性能对齐，保留 MANA 会话隔离、自动 diff、Remote SSH 与回滚保护。尚未达到完整基线，不发起逐版本验收。

本清单按基线 `cmd/mayoi/commands.go` 的命令逐项登记；复用基础算法不等于已经接入完整交互。“已接入”仍须结合本地组合回归、原生运行和平台实机验证。GitHub 按完整阶段集中更新，当前不依赖频繁推送或云端 CI。平台实机能力与自动测试分开记录。

当前本地完整分发：Windows 19.781 MB、macOS arm64 17.985 MB / Intel x64 19.541 MB、Linux 19.372 MB，含原生库/资源/说明/许可，未删除语法语言。隐藏标题栏、响应式底栏及提醒显式处理已接入，Windows新包原生smoke通过；Mac/Linux仅交叉构建。评论只读定位优化与新增回归接入后，相关19项与vet通过；当前425项完整回归424PASS/1Windows权限SKIP/0FAIL、精确用例集合与完整源码前后指纹一致。性能各批仍按冻结源码记录，不能据功能回归宣布性能或其他平台实机完成。

当前同一源码的全部16性能入口/21场景已重测252有效样本，SCM状态帧约+11.22%等差异仍未解决；单次比较候选没有显示收益，未接入，原实现与分发保持。另核对到明确的源码缺口：固定Mayoi的main.go注册原生updater插件，commands.go在Updater.Enabled时添加更新菜单；MANA目前没有注册该插件或接入这个条件菜单。当前开发构建保持无自动更新检查，但不能据此将发布构建的原生更新能力标为完成。后续需复用已有MyGo原生实现，使用MANA自有发布/签名配置并验证；未新增导入或沿用Mayoi后端。

## 命令对照

| 命令 | 基线能力 | 当前状态 |
| --- | --- | --- |
| `file.new` | New File | 支持项目及独立 Loose files 草稿、共享视图/撤销、首存/取消、隐藏脏缓冲与路径/视图恢复；同窗/独立窗口与旧状态恢复已接入，Windows 原生验证见阶段记录；其他平台实机待补 |
| `file.openFolder` | Open Folder… | 已接入，继续验证 |
| `file.openFolderWindow` | Open Folder in New Window… | 独立原生窗口、共享状态/设置/恢复管理器、拥有者/MRU 路由、关闭保护、会话重开及重启分组/独立 Loose files 布局已接入；Windows 双窗口与连续启动恢复通过；已接入窗口组 ProjectTabs 聚合/拆分，rail 完整交互与其他平台实机仍待完成 |
| `file.openRecent` | Open Recent… | 已接入，继续验证 |
| `file.clearRecent` | Clear Recently Opened | 已接入，继续验证 |
| `remote.connect` | Connect to Host… | 已接入，继续验证 |
| `remote.openFolder` | Open Remote Folder… | 已接入同主机目录选择、路径过滤/~/父目录/Tab、取消与连接引用保护；真实 loopback、菜单、三平台构建及 Windows 原生 smoke 已通过；macOS/Linux 仅交叉构建，系统实机仍待验证 |
| `remote.reconnect` | Reconnect to Host | 已接入，继续验证 |
| `remote.disconnect` | Disconnect from Host | 已接入，继续验证 |
| `remote.forwardPort` | Forward a Port… | 已接入，继续验证 |
| `file.save` | Save | 已接入，继续验证 |
| `file.saveAs` | Save As… | 本地源码支持命名/Untitled、原生保存选择器、项目外文件、覆盖确认/目标指纹复核、其他打开缓冲保护、连续保存/重开/重启；SSH 保持相对路径；自动 UI 测试通过，系统选择框实机操作另验 |
| `file.saveAll` | Save All | 已接入，继续验证 |
| `file.autoSave` | Auto Save | 已接入，继续验证 |
| `file.settings` | Open Settings | 保留图形面板并已接入显式JSON标签按钮、file.settingsJson及openSettingsJson别名，正常编辑/保存/热加载、无效JSON、缺失磁盘文件与跨窗口私有缓冲保护测试通过；相关36项、接入后8项、vet、三平台构建和Windows原生smoke通过，系统键盘输入JSON/其他平台实机范围另记。此前397项全量早于本批修改，不当作后续源码全量证明 |
| `file.keybindings` | Open Keyboard Shortcuts | 保留专用修复面板，另已接入JSONC文件按钮、file.keybindingsJson及openGlobalKeybindingsFile别名，模板/注释/尾逗号、保存后真实chord、无效规则保留与面板修复、缺失文件私有缓冲有测试。相关40项、实际9项、vet、三平台构建和Windows原生smoke通过，OS文本输入/其他平台实机范围另记；原runCommands宏/异步等待/type/文件URI及拥有者保护保留，不以命令注册代替行为验证 |
| `file.copyPath` | Copy Path of Active File | 已接入，继续验证 |
| `file.copyRelativePath` | Copy Relative Path of Active File | 已接入，继续验证 |
| `file.reveal` | Reveal Active File / Open Containing Folder | 已接入MANA菜单/命令面板/快捷键别名，复用系统文件管理器；本地与remote/untitled守卫通过，系统GUI实际定位另验 |
| `file.close` | Close Tab | 已接入，继续验证 |
| `file.reopenClosed` | Reopen Closed Tab | 已接入文本/图片、原栏/顺序/预览、工作区历史及异步保护；编辑区 shell 重开；本地源码增加 diff 原栏与布局重开，相关及完整应用回归通过 |
| `file.closeFolder` | Close Folder | 已接入：范围内保存/丢弃、释放终端/监控、保持布局与会话数据；源目录和会话分别关闭 |
| `file.closeProject` | Close Project | 本地命令入口已复用整个 owner 的受保护关闭，与项目栏菜单一致，含 Loose files/取消/兄弟项目保留；新增 UI 回归通过，原生复测后记 |
| `file.installCLI` | Install 'mayoi' Command | 已接入品牌命令；脚本/参数及 Windows 隔离注册表测试通过；系统授权与真实安装待实机验证 |
| `file.uninstallCLI` | Uninstall 'mayoi' Command | 已接入；来源标记及 PATH 所有权测试通过；真实系统卸载待实机验证 |
| `edit.undo` | Undo | 已接入，继续验证 |
| `edit.redo` | Redo | 已接入，继续验证 |
| `edit.find` | Find | 已接入，继续验证 |
| `edit.replace` | Replace | 已接入，继续验证 |
| `edit.findNext` | Find Next | 已接入，继续验证 |
| `edit.findPrev` | Find Previous | 已接入，继续验证 |
| `edit.findInFiles` | Find in Files | 已接入，继续验证 |
| `edit.replaceInFiles` | Replace in Files | 已接入：单条/单文件/全部、确认与预览、打开缓冲一次撤销、闭合文件冲突检查保存、SSH 和范围/进程保护；继续验证 |
| `sel.comment` | Toggle Line Comment | 已接入，继续验证 |
| `sel.indent` | Indent Lines | 已接入，继续验证 |
| `sel.outdent` | Outdent Lines | 已接入，继续验证 |
| `sel.moveUp` | Move Line Up | 已接入，继续验证 |
| `sel.moveDown` | Move Line Down | 已接入，继续验证 |
| `sel.copyUp` | Copy Line Up | 已接入，继续验证 |
| `sel.copyDown` | Copy Line Down | 已接入，继续验证 |
| `sel.deleteLine` | Delete Line | 已接入，继续验证 |
| `sel.lineBelow` | Insert Line Below | 已接入，继续验证 |
| `sel.lineAbove` | Insert Line Above | 已接入，继续验证 |
| `sel.line` | Select Line | 已接入，继续验证 |
| `sel.indentTabs` | Indent Using Tabs | 已接入，继续验证 |
| `sel.indent2` | Indent Using 2 Spaces | 已接入，继续验证 |
| `sel.indent4` | Indent Using 4 Spaces | 已接入，继续验证 |
| `sel.indent8` | Indent Using 8 Spaces | 已接入，继续验证 |
| `sel.camelCase` | Transform to Camel Case | 已接入，继续验证 |
| `sel.sortAsc` | Sort Lines Ascending | 已接入，继续验证 |
| `sel.sortDesc` | Sort Lines Descending | 已接入，继续验证 |
| `go.bracket` | Go to Bracket | 已接入，继续验证 |
| `go.quickOpen` | Quick Open… | 本地已统一项目内/Loose files 按钮、默认/自定义快捷键和命令面板入口；明确拥有路径索引与隐藏脏缓冲 UI 回归通过 |
| `go.commands` | Command Palette… | 已接入，继续验证 |
| `go.line` | Go to Line… | 已接入，继续验证 |
| `go.symbol` | Go to Symbol… | 已接入，继续验证 |
| `go.nextTab` | Next Tab | 已接入，继续验证 |
| `go.prevTab` | Previous Tab | 已接入，继续验证 |
| `go.nextProject` | Next Project | 本地已按聚合 nativeFrame.tabs 的可见顺序循环，保留原会话/缓冲/光标；12 项目重排与边界 UI 回归通过 |
| `go.prevProject` | Previous Project | 本地已按聚合 nativeFrame.tabs 的可见顺序逆向循环；跨 owner 原宏取消、返回不恢复隐藏写入已验证 |
| `view.sidebar` | Toggle Sidebar | 已接入文件/搜索侧栏及调宽/持久化、SCM与文件列共存；紧凑侧栏标题/操作与窗口顶栏开关已接入，720/360窄窗及TitleBar预留测试通过；其他平台实机与整体性能待补 |
| `view.sidebarRight` | Sidebar on Right | 已接入文件/搜索侧栏与全局偏好 |
| `view.explorer` | Explorer | 文件树、新建/重命名/删除、展开/选择、搜索切换及文件投放已接入；紧凑Files入口保留原处理器和私有缓冲，系统选择器/跨应用剪贴板实机另验 |
| `view.search` | Search | 已接入，继续验证 |
| `view.scm` | Source Control | 已接入分组/树/多选、历史/图、共享Changes与提交标签；stage/unstage、commit/amend/undo及网络操作已有实现与测试，沿用原始index恢复和会话/缓冲保护；特殊条目与平台边界见各Git项 |
| `git.commit` | Commit | 已接入：原生 Git、范围披露、hooks/签名、index 锁与恢复记录，继续验证 |
| `git.commitPush` | Commit & Push | 已接入：提交/恢复成功后绑定仓库与 OID 推送，stage-all/范围确认、首次 tracking、拒绝后保留本地提交，不隐式 force |
| `git.amend` | Amend Last Commit | 已接入：原生 amend、草稿预填、替代 index 与恢复记录，继续验证 |
| `git.openChanges` | Open Changes | 本地源码默认进入独立 Changes，复用未锁列、双布局文件往返、宏/错误路径与 SSH；包含未保存缓冲和近视口读取；组合回归通过 |
| `git.openAllChanges` | Open All Changes | 已接入共享Changes的staged/working分区、私有缓冲与近视口读取；整文件/批量暂存和受保护discard及恢复已有实现，子模块Discard按基线保持禁止 |
| `git.nextChange` | Next Change | 已接入 diff 与文本编辑器循环导航，保留自定义键路由 |
| `git.prevChange` | Previous Change | 已接入 diff 与文本编辑器反向循环导航 |
| `git.showChange` | Show Change | 已接入光标/行旁标记、旧行浮层、滚动/窄窗/大 hunk 与 Escape |
| `git.revertChange` | Revert Change | 已接入 HEAD→缓冲一次撤销、分栏共享；原磁盘 hunk 路径保留 |
| `git.stageChange` | Stage Change | 普通已跟踪文本支持未保存缓冲、精确映射/组合确认、原始index恢复与SSH；链接和gitlink按整条目处理，不将其当普通文本hunk |
| `git.stageFile` | Stage File | 源目录普通文件、gitlink/嵌套仓库和不跟随末项的符号链接文本实现已接入，保留原index恢复；子HEAD/index/正文保持，Windows junction拒绝。真symlink实机/权限及会话特殊条目边界待补 |
| `git.unstageFile` | Unstage File | 源目录普通/特殊index条目取消暂存、初始提交前取消暂存与index恢复已有实现；不覆盖后续子仓库变化，原会话保护及平台能力限制保持 |
| `git.stageAll` | Stage All Changes | 会话/源目录范围批量、单次index发布与恢复已有实现；源目录按条目处理普通文件、gitlink/嵌套仓库和链接文本。原会话限制不解除，真symlink/其他平台实机待补 |
| `git.undoCommit` | Undo Last Commit | 已接入：首父提交/初始分支、浅克隆与过期校验，保留 index/工作文件，继续验证 |
| `git.continue` | Continue Merge, Rebase or Cherry-Pick | 已接入 merge/rebase/cherry-pick/revert：解决并暂存、消息、再次冲突、全仓库保护及手工恢复记录；继续验证 |
| `git.abort` | Abort Merge, Rebase or Cherry-Pick… | 已接入：全仓库确认、过期/运行/受管会话保护，原生 Git abort 与手工恢复记录；继续验证 |
| `git.switchBranch` | Switch Branch… | 已接入：模糊分支列表、仓库范围缓冲保护、受管会话保持 detached，继续验证 |
| `git.createBranch` | Create Branch… | 已接入：选择器输入新名称创建并切换，原生名称校验，继续验证 |
| `git.blame` | Inline Blame | 已接入：350 ms 停留、当前缓冲归属、焦点/换行/评论避让、设置与别名、单 worker/取消/过期保护、SSH；继续验证 |
| `git.fetch` | Fetch | 已接入：原生 Git fetch --all --prune，继续验证 |
| `git.pull` | Pull | 基线本身使用pull --ff-only；MANA同为仅快进，显式解析upstream并在fetch后复核HEAD/branch，保留ignored文件及仓库范围缓冲保护。Continue/Abort另见对应项，不将三方冲突编辑器列作此命令的既有基线能力 |
| `git.push` | Push | 已接入：明确当前分支及 upstream，不强推，继续验证 |
| `git.refresh` | Refresh Source Control | 已接入；周期状态/文件清单复用保留独立正文刷新，75 项相关回归与 Windows 原生通过；同 UI 局部前后对照见性能记录，完整性能/其他平台实机继续 |
| `review.comment` | Add Review Comment | 已接入：编辑器选区/行旁标记、diff 行内卡片与 Shift 范围摘录、持久化/编辑/删除；继续验证 |
| `review.next` | Go to Next Review Comment | 已接入：路径/行号排序、跨文件/版本导航、目标上下文展开；继续验证 |
| `review.previous` | Go to Previous Review Comment | 已接入：反向导航与循环、保留未保存缓冲；继续验证 |
| `review.copy` | Copy Review Comments | 已接入：位置/片段/代码围栏、后台重新定位与 outdated，继续验证 |
| `review.send` | Send Review Comments to Terminal | 已接入：同会话/generation/bracketed paste，无 Enter；否则复制并保留，继续验证 |
| `review.clear` | Clear Review Comments | 已接入：清空/删除与恢复，坏状态不覆盖，继续验证 |
| `view.terminal` | Toggle Terminal | 已接入当前会话面板，继续验证 |
| `view.newTerminal` | New Terminal | 已接入：多 shell、Ctrl Shift 反引号及 VS Code 别名；保留运行保护 |
| `view.terminalTab` | New Terminal in Editor Area | 已接入多终端、关闭重开、跨栏/面板拖放；文本/终端/diff/图片统一顺序、边缘新列、布局恢复及菜单；外部文件投放与瞬态预览已接入，系统跨应用手势/其他平台实机仍另验 |
| `view.terminalMove` | Move Terminal to Editor Area or Panel | 已接入，继续验证 |
| `view.terminalLockRight` | Move Terminal to Locked Right Column | 已接入会话终端、返回面板和位置恢复；文本/终端/diff/图片混合列保持锁定和打开避让 |
| `view.lockColumn` | Toggle Column Lock | 已接入混合列：打开避让、空锁栏、恢复/工作栏；图片重启及既有保护回归通过 |
| `view.splitRight` | Split Right | 文本/diff/图片已验证；终端分支创建同目录独立 shell，本地与 loopback SSH、失败恢复/容量/迟到保护及最终 Windows smoke 通过；当前源码完整回归另测 |
| `view.nextColumn` | Focus Next Column | 已接入混合列，图片/多终端焦点回归通过 |
| `view.prevColumn` | Focus Previous Column | 已接入混合列，图片/多终端焦点回归通过 |
| `view.moveTabNext` | Move Tab to Next Column | 已接入文本/终端/diff/图片，统一顺序、同路径合并与源缓冲保持 |
| `view.moveTabPrev` | Move Tab to Previous Column | 已接入文本/终端/diff/图片，统一顺序、同路径合并与源缓冲保持 |
| `view.wordWrap` | Word Wrap | 已接入，继续验证 |
| `view.vim` | Vim Mode | 已接入，继续验证 |
| `view.projectTabs` | Project Tabs | 独立项目owner、共窗/分窗聚合拆分、紧凑rail/滚动/拖放/关闭保护、后台提醒、路径及旧状态恢复已接入；Windows原生与数字键/顺序导航UI已验证，其他平台实机和完整性能仍待补 |
| `view.projectIcons` | Project Icons | 已接入图标/声明/原生应用查找、解码缩小、后台扫描与设置；18 个上游核心测试、真实 loopback SSH/Windows 路径、UI/提醒保持、构建及 Windows smoke 通过；当前源码完整回归另测 |
| `view.wordWrapTab` | Toggle Word Wrap in Tab | 已接入文本视图；本地源码新增会话/SCM/独立 diff 换行、标签覆盖与逻辑行锚点，保留预览限额 |
| `view.togglePreview` | Toggle Preview | 已接入，继续验证 |
| `view.zoomIn` | Zoom In | 已接入文本字号、图片/SVG 缩放；命令/默认键/自定义键，继续验证 |
| `view.zoomOut` | Zoom Out | 已接入文本字号、图片/SVG 缩放，继续验证 |
| `view.zoomReset` | Reset Zoom | 已接入文本字号重置 13、图片/SVG 适应窗口，继续验证 |
| `view.appearance.system` | System | 已接入，继续验证 |
| `view.appearance.light` | Light | 已接入，继续验证 |
| `view.appearance.dark` | Dark | 已接入，继续验证 |
| `view.theme.mayoi` | Mayoi | 已接入，继续验证 |
| `view.theme.matrix` | The Matrix | 已接入，继续验证 |
| `view.theme.claude` | Claude | 已接入，继续验证 |
| `view.theme.qoder` | Qoder | 已接入，继续验证 |

## 命令之外的功能与运行约束

此前核对出的完整系统菜单缺口后续已实际接入：改编固定 commands.go/main.go 的 File/Edit/Selection/View/Go/Git、主题/偏好勾选、Recent、活动窗口路由及 macOS Dock API，复用已有受保护注册表。候选33项相关应用、实际四项菜单测试与标准vet通过，Windows新包原生smoke的只读Win32查询确认六组真实菜单栏已安装，既有终端/提醒/自动diff/hunk/回滚/多窗口检查保持。自定义键覆盖/移除、终端及输入框Undo/Redo归属、Vim Ctrl、Recent原地修改和队列目标过期有独立测试。Mac/Linux只交叉构建，Dock及其系统菜单尚无对应平台运行证明；未配置MANA升级后端，不使用Mayoi更新地址。不能以命令注册或模型构造代替系统实机验证，也不以本批结果声称全部基线完成。

当前本地文件入口增补：Open Files 支持明确选择项目外文本/图片，Save As 有覆盖确认与目标复核；外部文档保留保存/磁盘刷新/分栏/重开/布局，Markdown 相邻资源与链接以实际文档目录为界。系统文件投放已接入标签位置、列中间/边缘和终端，批量串行保持顺序；失败不留新列，焦点/关闭/VT generation 保护有实际 UI/SSH 用例。侧栏内部文件/搜索命中拖动、远程编辑区上传打开、无项目窗口及多窗口仍未完成。验证见 validation-local-stage.md，不据此标记全部文件管理与拖放完成。

后续侧栏文件与搜索命中已使用同一载荷接入标签、边缘和终端：本地/SSH 内部路径保留原工作区根，搜索指纹复核后选择 Unicode 区间，真实指针与 SSH 用例通过。SCM 文件行已后续接入右侧审阅区域投放后打开工作文件；完整 SCM 共存布局、Explorer 系统文件投放复制已后续接入本地/SSH；文件剪贴板后续已接入 UI/真实 SSH 验证，系统剪贴板互操作仍需实机；独立上传/下载后续已接入并验证中；系统选择器实机、多窗口等继续迁移；远程编辑区本机文件共存后续已接入并验证中，具体源码批次和证据见阶段记录。

后续无项目文档和文件启动已接入：Loose files 不创建伪项目/扫描 cwd，已有/隐藏脏缓冲及保存布局优先保留；本地文件/目录位置参数与显式 --goto 经单实例转发，实际 Windows 多进程文件位置 smoke 通过。index 发布仍要求项目；无目录 shell 后续已接入，CLI 安装入口后续已接入隔离测试，真实系统安装授权及完整多窗口尚未完成。Mac/Linux 仍只有交叉构建证据。

- 文件树上下文菜单、拖放、文件/文件夹创建重命名删除、文件复制与剪贴板。
- 文本输入、中文/日文 IME、CRLF、长行、大文件、撤销分组、装饰层、Tab 与字体几何。
- 图片/SVG 预览、Markdown GFM、分栏、预览缓存与后台取消。
- 项目和终端标签、拖动/分栏/布局恢复、待处理通知与审阅评论持久化。
- Git 变更树、文件/全仓库暂存、提交/历史/分支/图、冲突与操作中的状态。
- Remote SSH 目录选择、端口转发、文件传输、断线与重连；Windows 客户端额外适配。
- 终端截图粘贴、剪贴板权限、快捷键透传、不同 shell 与远程终端行为。
- 命令行入口、多窗口与单窗口项目组织、原生菜单、快捷键自定义和设置热加载。
- 发行版更新入口须指向 MANA，不能继承 Mayoi 发布或品牌；不导入未经单独核实授权的素材。

源目录单文件 discard 已接入预览、确认、字节/权限恢复与 Undo，16 MiB/文件且仅 index 中的普通文件；后续已接入未跟踪/批量 discard（见下文），symlink/submodule 与完整冲突流程仍待迁移。旧会话回退/hunk 和 source 恢复已加入 Git 操作状态检查，保留只读审阅。

0.21 接入本地截图协议、原生剪贴板 Allow/Deny、粘贴状态与本机文件/PNG 上传 SSH 终端，含取消与目标 generation 保护；实际 VT 与系统 OpenSSH 回归通过。跨主机文件复制、通用上传/下载界面、完整终端标签/分栏与各平台 agent 图片实机测试仍待完成。

0.25 接入有界 PNG/JPEG/GIF/WebP/BMP 原生查看器与图片标签、缩放/拖动、磁盘跟随及 SSH 读取。SVG、超限大图与完整标签布局持久化继续迁移；CPU 图片缓存和 worker 数量按工作区限额，不据此宣称完整 Mayoi 性能对齐。

## 性能基线

最新Windows原生进程测量已独立补充：顺序12样本、每产品6次启动/主进程内存，稳定后台CPU各4次，以相同Git仓库/文件、1280x860/DPI96和隔离状态采集；UIA证明文本加载、正常退出/Job子进程清零、二进制/夹具哈希保持。当前E0429564程序窗口观察中位316.088ms对参考132.948ms，含探针开销的文本观察751.327ms对578.777ms；启动仍慢。主进程内存与后台Job CPU较低不抵消该差距。长尾、焦点分类、内存/CPU边界与失败试测排除见performance-local-stage和native-performance-port/native-v2-summary.json，不等同冷启动、精确首帧或全部性能验证。生产代码尚未因本批诊断修改；继续优化窗口前的同步仓库准备并保留全部身份/会话保护。

本地未发布源码已接入会话/SCM/独立 diff 标签的自动换行，改编固定上游的标签覆盖及逻辑行锚点策略，使用现有 MyGo RichText 排版。Alt+Z、工具栏开关、关闭重开和全局设置覆盖已接入；左右行高、原文摘录与缩窗/布局切换由原生 Tester 覆盖。既有每行显示截断、无换行时横向范围和完整性能对照仍须继续处理，不据此宣称全部 diff 基线完成。

后续源码已补齐随内容扩展的横向范围，并固定行号和两侧分界、同步移动文本；宽度随后台模型/缓存更新，换行后归零。上段“横向范围仍须处理”描述前批快照。2,000 字节限额与固定上游一致，完整 GUI 性能对照仍未完成。

0.41 接入共享文档 Git marks、150 ms 合并后台比较与取消/过期保护、编辑器 hunk 展开和缓冲操作。扩展回归覆盖 100k 跟踪行连续输入，本机原生 Tester 的 100 帧样本约 2.74 ms/帧，最终只标记一行、磁盘保持；这是局部诊断样本，不能替代同设备上游对照或物理 GUI 输入延迟。0.42 接入已保存快照的 Open Changes 文件定位与行返回；修复周期刷新饿死长读，复用上游 30 文件视口场景。未保存缓冲实时 diff/近视口懒读、Git overview 与更多 index 形态仍需补齐。

0.26 接入 SVG 缓冲实时预览、原生分栏/缩放/拖动、去抖后台解析及过期结果保护；原生渲染范围沿用 MyGo 子集。完整标签/分栏布局持久化和平台 GUI/IME 仍待完成。

0.23 接入 runCommands 串行/嵌套宏、工作区内 vscode.open 路径/file URI，以及 Explorer 参数命令；等待异步保存和 Git 刷新，错误/取消停止。宏不是事务，完成步骤保留。任意外部文件仍待接入。

0.16 的真实双会话 ReadLayers 基准，在同一 Windows/Ryzen 7 5800H、Go 1.27.2、两个隔离 worktree 和相同小文本修改下，三次结果由 1.479/1.533/1.498 秒每对降至 0.813/0.801/0.787 秒每对；只读并行，回退/hunk 仍独占。它是 MANA 读路径前后对比，不是与 Mayoi 的完整性能对照。审阅已增加按实际宽度/字号自动左右或行内布局，并跟随字体偏好。

固定相同 Go 版本、设备与输入，分别测量上游和 MANA：100k 文件 fuzzy、索引/搜索、大文件首次打开、编辑/滚动、diff 构建/滚动、Markdown 预览、远程往返、启动到可交互、空闲 CPU/内存、多终端内存及完整安装体积。原生 GUI 性能不能仅由 headless 或交叉编译结果替代。

## 连续推进顺序

本地未发布阶段已接入 Mayoi 的 HEAD/index/logs/FETCH_HEAD/packed-refs/refs 元数据观察，后台读取，可见作用域调度，包含 SSH、嵌套仓库重新绑定和迟到响应保护。完整应用、相关 SCM/编辑器/SSH 回归、vet、最终原生 smoke 与三平台构建记录在 docs/validation-local-stage.md。该阶段 100k 跟踪行输入的原生 Tester 样本约 2.99 ms/帧（100 帧），属于局部诊断，不作完整上游对照结论。未保存缓冲实时 diff、近视口读取、Git overview、混合 diff 标签与其他清单项继续迁移。

主题/设置与视觉一致性 → 查找替换/命令面板/文件管理 → Git 与审阅 → 分栏/终端/远程扩展 → 快捷键/布局恢复/CLI → 全清单回归和性能优化。按用户最新要求，阶段期间实现、测试和来源记录均留在本地，不逐小版本提交/推送；完成实质阶段后集中更新。云端 CI 手动按需运行，不等待用户逐版本确认。

0.28 接入文本/图片布局持久化和后台恢复：多栏共享缓冲、独立选区/滚动、权重/活动标签、两类预览/展开目录，保留评论和面板；取消/全部失败保留旧布局，坏状态拒写。终端/diff 跨类型布局、拖放和锁栏继续迁移。

本地后续源码已接入未保存缓冲实时 diff，以及 working/staged/history 的近视口读取；历史内容固定 Git 对象。上述历史版本段落中的“尚待迁移”只描述当时发布包。当前源码仍待完整性能对照、混合 diff 标签及其余清单项，不据本批定向回归宣称完整 parity。验证见 validation-local-stage.md。

后续远程编辑区入口已按原 columns.go/openFileIn 核对纠正：本机文件在 SSH 项目中仍读取/保存本机路径，不自动上传。Open Files、编辑区投放、图片/共享分栏/重开/显式本地标记布局及已打开文件的断线保存/监听已接入；初始远程布局仍等待连接。旧段落中的“远程编辑区上传打开”是当时未核对实现的概括，以本段和来源记录为准。系统选择器/剪贴板跨应用与 macOS/Linux 实机、完整多窗口/布局和全部性能对照仍未完成。

后续本地源码接入 Files 文本/图片及搜索命中的每栏唯一临时预览、斜体/双击/Keep Open/编辑保留、读取失败与异步先后保护、跨栏移动固定及现有 Transient 布局恢复。SCM previewCommit 的直接临时 diff 标签入口仍待接入；不能把已保存 diff 标记恢复当作该入口已迁移。相关回归范围与实机限制见 validation-local-stage.md。

后续本地源码已接入 previewCommit/showCommit 对应入口：SCM 左侧列表与右侧既有标签/分栏共存，单击提交临时预览、Enter/双击保留、已保留 hash 复用、锁栏引用及可见命令路由。替换旧 diff 取消独立 worker；复用当前 Git 读取和回滚保护。前段“直接临时 diff 入口仍待接入”为历史批次状态；其他 SCM 侧栏完整统一、Git 形态、跨平台实机及全部性能对照仍未完成。

后续本地源码的 SCM Open file 已保留侧栏并提升/复用右侧工作文档，取消隐藏独立审阅读取；缓存 diff 返回时会补一次实际尺寸布局。相关本地/SSH 回环测试区分历史与脏工作缓冲，检查 index/磁盘和 IO 根。完整多窗口/统一侧栏布局与各平台实机和性能对照仍未完成。

后续源码把 SCM 文件行和 Open All Changes 命令接入现有共享工作 Changes 标签，显式定位文件与 staged/unstaged 层，冲突行依上游打开工作文件；保留独立提交标签和旧布局兼容。原 stage/unstage/revert 保护入口保持，可见层摘录/评论和清洁空标签由相关 UI 断言检查。未将此项描述为所有 Git index 形态、多选/树形 SCM、跨平台实机或完整性能对齐已完成。

后续 SCM 列表源码已接入分组折叠、刷新保持、稳定可见索引、原生标题/键盘 Label 与 Home/End/Enter，以及 Space 经既有 source-index 管线暂存/取消暂存。默认不复制后台行，折叠投影按元数据/折叠状态缓存；100k 缓存访问基准只是局部开销证据，未代替 UI 帧耗时、与上游同机对照或实体平台验证。后续多选的接入情况见下文。

后续 SCM 树形目录已接入 View as tree 与既有 ScmTree 保存/热加载偏好，复用固定上游目录排序、压缩和分组隔离的折叠规则。树形可见投影缓存，切换按 key 保留选择，目录不会触发文件拖放或 Space 写入；文件继续进入共享 Changes。验证范围单独记入本地阶段记录，不据此声称多选、全部平台实机或完整性能对齐。

后续源码已接入 SCM index 多选：Shift 范围与键盘扩缩、Ctrl/⌘ 切换/全选、不可见 key 清理；Space、原生菜单和行内按钮经既有恢复管线批量暂存/取消暂存，按 index 侧筛选，rename 包含原路径。源 worktree/其他会话/脏缓冲保护保持；平台和性能范围仍按阶段记录。

后续批量 discard 已接入整组路径确认、本机未跟踪文件 Trash/SSH 删除、全组恢复副本、Undo/redo、失败时不覆盖并发编辑及旧单文件记录兼容。冲突/submodule 排除；普通文件仍有 16 MiB/文件、双向内容合计 32 MiB 限额，原生系统 Trash 此批测试用注入回调验证调用边界，尚不能由自动 UI 测试推断实体平台所有 Trash 行为通过。大文件/其他 index 形态与完整性能基线仍须继续迁移验证。

## 本地阶段：独立原生窗口生命周期（未发布）

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`：参照 `cmd/mayoi/main.go` openWindow/showing 和 `cmd/mayoi/commands.go` chooseFolderWindow，接入 `cmd/mana/native_frames.go`、`window_sessions.go` 及命令入口，保留 MIT 与原许可证。共享 Store/settings/recovery，复用已有文件、终端和窗口视图；MANA 增补跨窗口脏缓冲/写入/回滚保护、每窗监听与 PTY 清理、全局退出取消和会话重新绑定。已关闭 PTY 完成退出前保留其保护和会话所有权，不提前转交。

Open Folder in New Window…（Alt+Ctrl/⌘+O）显式创建物理窗口，同目录复用原窗口；普通 Open Folder 继续支持一个窗口管理项目。设置跨窗生效，局部关闭确认只作用于本窗，Quit 先处理所有窗口脏缓冲。会话重开使用已有 ID/工作目录，不创建替代会话。ProjectTabs 自动聚合/拆分与重启窗口分组恢复尚未实现；macOS/Linux 原生生命周期仍须实机验证。

定向 native-window 测试 PASS（native-windows-session-tests.log，19.138 秒），包含保存会话关闭重开、真实 loopback SSH 连接保留、共享设置/管理器、选择器取消及全局退出取消；相关 hunk/文件操作回归 PASS（61.599 秒），go vet 通过。原生 smoke 新增真实双窗口、中文/emoji 脏缓冲、CLI 归属定位、局部/全局关闭取消、保留其他窗口真实 shell；初次通过，最终源码重建后仍须复测。无付费模型请求、云端 CI、提交或推送。此记录取代前文“第二原生窗口入口未开放”的当前状态，不代替完整 parity 证据。

ProjectTabs 容器后续：固定上游 projects.go 的 frame/newFrame/activate/projectTabsChanged 已改编接入，原 application 在原生容器间迁移，私有缓冲、回调队列、PTY/watcher 和恢复管理器保留。HostID 记录共窗归属，脚本 -ProjectTabs 覆盖真实单窗/两个项目恢复。旧单 application 多项目仍保留原组；逐项目完全拆分、聚合 rail 拖放/完整菜单及性能对照继续迁移，不能据此把全部 ProjectTabs 标成完成。此前新窗口命令仅创建物理窗的状态已被设置驱动的同窗/分窗方式替代。

旧项目组后续状态：已在任何文件/监听/PTY 创建前按独立项目拆分 owner，保留原会话视图/manifest/worktree/布局与项目顺序，管理的 worktree 别名继续跟随源会话。普通新目录经 switchFolder 建立 owner，排队文件重判目录归属；Next attention 跨 owner/窗口，真实终端 BEL 跨组跳转和迁移后终端画面已通过原生复测。脚本 -LegacyGroup/-LegacyState 分别覆盖旧组和无 NativeFrames 状态。前文“旧组逐项目拆分/跨逻辑组注意力未完成”的当前状态由本段取代；聚合 rail 拖放/完整菜单/滚动、其他平台实机和全性能对照仍未完成。

聚合 rail 后续已接入 Scroll、同 owner 排序/末尾投放、目录 Drop、图标扫描、原生基础菜单和 LF 角标/原因提示。关闭按 owner 包括别名/LF，经既有保存/冲突/取消保护，Close Others 串行且取消停止，状态失败不移除项目。真实 UI/原生 PTY/排序/单项目关闭和局部 headless 性能证据见最新记录，取代前文 rail 滚动/拖放/基础菜单未实现的状态；第一至第九项目等快捷键、完整命令审计/应用全量/实机和全部性能尚未完成。

主界面后续已复用固定 view.go 的紧凑顶栏/居中 Quick Open 与 keyed main-sidebar 布局，减少常驻项目/会话双导航；文件模式按需展开 Sessions、所选 Changes 审阅默认展示，原生项目布局切换保留显式开关。命令/原私有文件/会话与 PTY 仍复用既有对象；应用菜单保留文件/SSH/设置入口。app_test.go TestCommandCenterFitsNarrowWindow 的 760/360 场景和额外 720 控件边界已在 UI Tester 验证；真实最终 Windows 结果及限制见阶段记录。列内锁定/标签/工具多行、窄窗同时展开额外侧栏、Mac/Linux 实机与全部性能仍继续。

列内工具后续已复用固定 tabs.go/view.go 的末尾列操作/预览与路径栏：锁定和分栏并入 35 px 标签栏，去掉重复列标题行；文档菜单保留 Undo/Redo/Vim/换行/Save As 等原功能，宽列保留常用图标，窄列溢出到菜单，保存/预览仍可见。原文档绑定、共享历史和跨 owner Vim 同步在 UI 验证。性能夹具覆盖扩充为九场景，但发现 MANA 选择跳转视口策略及 sticky scroll 尚未对齐；上游反向批次子基准清理失败，缺一有效样本，即使整体 Go 输出 PASS/exit0 仍未计本轮性能通过。下一步优先迁移固定 editor.go scrollToCaret/stickyAt 与相关绘制/输入测试，再完成可比测量。

置顶作用域后续已从固定 sticky.go/linewindow.go 和 editor.go/editing.go 接入编辑模块，包含缓存、带语法色的置顶行/原行号、点击跳转、one-third 跳转与光标避让；非代码不启用。共享缓冲仍保留每视图滚动。MANA补充换行目标布局后的下一实际帧显露、用户滚动/隐藏取消，以及评论/Git点击区避让。核心完整测试与实际截图通过，应用回归通过37.130秒；最终主题fallback复核/vet/平台构建另记。原生容器9场景性能门槛仍需重新采集，不能用算法接入替代完整性能或macOS实机验证。

后续Windows物理路径由统一GetFinalPathName句柄解析接入，真实junction保护测试已覆盖编辑/预览/目录打开/下载/单实例/跨会话回滚；被重定向的回滚拒绝且源和peer快照保持。面包屑已接入末两级作用域/原文档列/版本校验及精确定义定位。当前源码定向UI、vet和三平台构建已通过，完整internal/app回归和本包native待结束；历史junction根别名/旧布局重开兼容仍需专门补验，未据此称全部状态兼容或完整性能已达标。旧348项全量结果单独保留。

旧目录别名兼容与保存/强制刷新实体身份保护已从overlay接入实际源码；保留旧工作区/会话键与私有缓冲。此为MANA新增保护，完整组合回归/原生仍待完成；移动标签保存首次组合失败仍未解释，不能由10次单独通过推断已解决。

本地新增目录别名打开路由保护，按打开时的物理root/file身份匹配，避免改向后新目录同名文件误用旧私有buffer；四文件候选已接入，实际全量app回归进行中，完整性能/平台实机未完成。

## 当前本地增补：子模块提交指针预览

固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff的diffview.go refreshDiffFile及internal/git/git.go Show/WorkSubproject语义已适配到有界SCM读取：staged、working和history显示Subproject commit，工作子仓库脏状态带-dirty。普通懒读/私有缓冲/取消和过期保护保持，Git版本仅在同一已解析OID的精确gitlink查询确认后转成短文本；最终目录junction/别名拒绝，父index、子HEAD与未提交文件保持。

完整Git模块、78项相关应用回归（零跳过）、实际源码Git/七项应用定向、vet、五项夹具、三平台构建和Windows原生均已通过，各证据范围见阶段记录。子模块具体显示和真实系统OpenSSH loopback读取由定向UI/IO测试证明；Mac/Linux仅交叉构建，完整性能和平台实机未完成。固定scm.go同样禁止子模块Discard；后续继续迁移子模块stage/unstage与Open Folder入口、符号链接等，保留现有保护，不以本段宣称整个Git功能完成。

## 当前本地增补：Gitlink index 与 Open Folder

固定scm.go/Stage/Unstage语义已接入源码SCM：子模块及未跟踪嵌套仓库按子HEAD暂存，取消暂存只恢复父index，保留后续子变化；原index恢复记录可撤销。对子最终物理目录/父路径/根身份/父HEAD及index继续校验，过期子HEAD暂存拒绝。普通目录不取得递归发布权限，子工作文件/index/HEAD不被改写，既有会话、运行终端与脏缓冲保护保持。

菜单Open Folder和working/staged diff头部打开当前子目录；历史name-status缺少模式时在worker判定当前目录，不checkout旧提交。普通文件仍复用私有缓冲；父项目关闭/切换的迟到结果不改变新项目，SSH连接引用与项目所有权沿用现有流程。Discard对子模块继续按固定Mayoi排除。

sourcecontrol完整模块44PASS/2平台权限SKIP，98项相关应用零跳过通过；实际源码事务三项/应用七项、vet、五项夹具、三平台构建和Windows原生通过。新动作的具体本地/loopback/过期结果证据来自定向UI/IO，Mac/Linux仅交叉构建，未称全平台GUI或完整性能完成；会话内特殊条目、符号链接和其他完整基线仍需迁移。详见UPSTREAM和本地阶段记录。

本地链接边界后续已接入：源目录 index/工作预览支持不跟随末项的链接文本，暂存保留 120000 与原有恢复事务；目录别名缓冲投影到实际文件。Windows junction 仍拒绝暂存且预览不遍历。定向组合 26 PASS/3 权限 SKIP、真实 junction 保护与归属三项及 vet 通过；真 symlink/SSH 链接实机、会话特殊条目与完整性能仍待完成，不将整个 Git 基线标为完成。

会话预览链接边界后续已接入：工作预览与raw未跟踪diff读取链接文本、普通本机文件核对已打开身份，复用既有元数据以避免重复SSH stat。完整workspace候选20PASS/1权限SKIP，vet通过；双会话Git IO短测中位数+3.51%、分配+0.024%，不据此宣称性能无回归或完整性能达标。会话特殊条目的完整修改/恢复、真链接与其他平台实机仍继续，原checkpoint保护保持。
## 后续本地启动验证补充

在固定Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 基线上，启动目录物理身份/保存别名验证保持同步，Git HEAD能力检查移到窗口显示后；沿用已迁移的Git上下文API，并保留会话与回滚保护。候选28项、实际6项、标准vet及Windows原生smoke通过。新12次有效原生对照：窗口MANA168.18 / Mayoi100.23 ms、可访问文本639.00 / 549.43 ms，仍有差距；完整性能基线继续未完成。macOS/Linux只有交叉构建。本节只补充本地证据，不覆盖下文各历史批次的验证范围；源码/测试/测量及分发指纹见UPSTREAM与阶段记录。暂不推送GitHub或触发Actions。
