# Mayoi 固定基线对照清单

更新：2026-10-23。固定参考为 `119343b4458453c0a52f9bce8238fc5903cd9eff`，不代表上游最新版本。当前待办统一维护在[当前未完成清单](remaining-work.md)；本页只维护命令与实现映射，不能将“已注册/已接入”当作全部平台验收通过。

Windows与Intel Mac普通原生smoke、实际更新/重启已通过；用户确认Mac中文输入/保存撤销、顶部菜单和⌘P/⌘S/⌘⇧P通过。Windows与Mac均完成16入口/21场景/252样本覆盖，但性能等价未通过。Mac的SCM状态帧有明确差距，CPU诊断专项计时已返回，热点表及诊断PASS已收到，原始profile尚未取得，其他本地任务继续。

旧页面的版本增补与“待迁移”叙述完整归档到[历史快照](history/before-current-audit-20261023/docs__mayoi-parity.md)，不继续当作当前欠账。原来源与失败记录在UPSTREAM及validation-local-stage保留。

## 命令映射
| 命令 | 基线能力 | 当前状态 |
| --- | --- | --- |
| `file.new` | New File | 支持项目及独立 Loose files 草稿、共享视图/撤销、首存/取消、隐藏脏缓冲与路径/视图恢复；同窗/独立窗口与旧状态恢复已接入，Windows 原生验证见阶段记录；其他平台实机待补 |
| `file.openFolder` | Open Folder… | 已接入；验证范围见当前清单 |
| `file.openFolderWindow` | Open Folder in New Window… | 独立原生窗口、共享状态/设置/恢复管理器、拥有者/MRU 路由、关闭保护、会话重开及重启分组/独立 Loose files 布局已接入；Windows 双窗口与连续启动恢复通过；已接入窗口组 ProjectTabs 聚合/拆分，项目栏交互已有本地UI及Windows/Intel Mac原生覆盖；其他系统手势见当前清单 |
| `file.openRecent` | Open Recent… | 已接入；验证范围见当前清单 |
| `file.clearRecent` | Clear Recently Opened | 已接入；验证范围见当前清单 |
| `remote.connect` | Connect to Host… | 已接入；验证范围见当前清单 |
| `remote.openFolder` | Open Remote Folder… | 已接入同主机目录选择、路径过滤/~/父目录/Tab、取消与连接引用保护；真实 loopback、菜单、三平台构建及 Windows 原生 smoke 已通过；外部远程主机与系统选择器仍需实测，不能以本机loopback替代 |
| `remote.reconnect` | Reconnect to Host | 已接入；验证范围见当前清单 |
| `remote.disconnect` | Disconnect from Host | 已接入；验证范围见当前清单 |
| `remote.forwardPort` | Forward a Port… | 已接入；验证范围见当前清单 |
| `file.save` | Save | 已接入；验证范围见当前清单 |
| `file.saveAs` | Save As… | 本地源码支持命名/Untitled、原生保存选择器、项目外文件、覆盖确认/目标指纹复核、其他打开缓冲保护、连续保存/重开/重启；SSH 保持相对路径；自动 UI 测试通过，系统选择框实机操作另验 |
| `file.saveAll` | Save All | 已接入；验证范围见当前清单 |
| `file.autoSave` | Auto Save | 已接入；验证范围见当前清单 |
| `file.settings` | Open Settings | 保留图形面板并已接入显式JSON标签按钮、file.settingsJson及openSettingsJson别名，正常编辑/保存/热加载、无效JSON、缺失磁盘文件与跨窗口私有缓冲保护测试通过；相关36项、接入后8项、vet、三平台构建和Windows原生smoke通过，系统键盘输入JSON/其他平台实机范围另记。此前397项全量早于本批修改，不当作后续源码全量证明 |
| `file.keybindings` | Open Keyboard Shortcuts | 保留专用修复面板，另已接入JSONC文件按钮、file.keybindingsJson及openGlobalKeybindingsFile别名，模板/注释/尾逗号、保存后真实chord、无效规则保留与面板修复、缺失文件私有缓冲有测试。相关40项、实际9项、vet、三平台构建和Windows原生smoke通过，OS文本输入/其他平台实机范围另记；原runCommands宏/异步等待/type/文件URI及拥有者保护保留，不以命令注册代替行为验证 |
| `file.copyPath` | Copy Path of Active File | 已接入；验证范围见当前清单 |
| `file.copyRelativePath` | Copy Relative Path of Active File | 已接入；验证范围见当前清单 |
| `file.reveal` | Reveal Active File / Open Containing Folder | 已接入MANA菜单/命令面板/快捷键别名，复用系统文件管理器；本地与remote/untitled守卫通过，系统GUI实际定位另验 |
| `file.close` | Close Tab | 已接入；验证范围见当前清单 |
| `file.reopenClosed` | Reopen Closed Tab | 已接入文本/图片、原栏/顺序/预览、工作区历史及异步保护；编辑区 shell 重开；本地源码增加 diff 原栏与布局重开，相关及完整应用回归通过 |
| `file.closeFolder` | Close Folder | 已接入：范围内保存/丢弃、释放终端/监控、保持布局与会话数据；源目录和会话分别关闭 |
| `file.closeProject` | Close Project | 本地命令入口已复用整个 owner 的受保护关闭，与项目栏菜单一致，含 Loose files/取消/兄弟项目保留；新增 UI 回归通过，原生复测后记 |
| `file.installCLI` | Install 'mayoi' Command | 已接入品牌命令；脚本/参数及 Windows 隔离注册表测试通过；系统授权与真实安装待实机验证 |
| `file.uninstallCLI` | Uninstall 'mayoi' Command | 已接入；来源标记及 PATH 所有权测试通过；真实系统卸载待实机验证 |
| `edit.undo` | Undo | 已接入；验证范围见当前清单 |
| `edit.redo` | Redo | 已接入；验证范围见当前清单 |
| `edit.find` | Find | 已接入；验证范围见当前清单 |
| `edit.replace` | Replace | 已接入；验证范围见当前清单 |
| `edit.findNext` | Find Next | 已接入；验证范围见当前清单 |
| `edit.findPrev` | Find Previous | 已接入；验证范围见当前清单 |
| `edit.findInFiles` | Find in Files | 已接入；验证范围见当前清单 |
| `edit.replaceInFiles` | Replace in Files | 已接入：单条/单文件/全部、确认与预览、打开缓冲一次撤销、闭合文件冲突检查保存、SSH 和范围/进程保护；继续验证 |
| `sel.comment` | Toggle Line Comment | 已接入；验证范围见当前清单 |
| `sel.indent` | Indent Lines | 已接入；验证范围见当前清单 |
| `sel.outdent` | Outdent Lines | 已接入；验证范围见当前清单 |
| `sel.moveUp` | Move Line Up | 已接入；验证范围见当前清单 |
| `sel.moveDown` | Move Line Down | 已接入；验证范围见当前清单 |
| `sel.copyUp` | Copy Line Up | 已接入；验证范围见当前清单 |
| `sel.copyDown` | Copy Line Down | 已接入；验证范围见当前清单 |
| `sel.deleteLine` | Delete Line | 已接入；验证范围见当前清单 |
| `sel.lineBelow` | Insert Line Below | 已接入；验证范围见当前清单 |
| `sel.lineAbove` | Insert Line Above | 已接入；验证范围见当前清单 |
| `sel.line` | Select Line | 已接入；验证范围见当前清单 |
| `sel.indentTabs` | Indent Using Tabs | 已接入；验证范围见当前清单 |
| `sel.indent2` | Indent Using 2 Spaces | 已接入；验证范围见当前清单 |
| `sel.indent4` | Indent Using 4 Spaces | 已接入；验证范围见当前清单 |
| `sel.indent8` | Indent Using 8 Spaces | 已接入；验证范围见当前清单 |
| `sel.camelCase` | Transform to Camel Case | 已接入；验证范围见当前清单 |
| `sel.sortAsc` | Sort Lines Ascending | 已接入；验证范围见当前清单 |
| `sel.sortDesc` | Sort Lines Descending | 已接入；验证范围见当前清单 |
| `go.bracket` | Go to Bracket | 已接入；验证范围见当前清单 |
| `go.quickOpen` | Quick Open… | 本地已统一项目内/Loose files 按钮、默认/自定义快捷键和命令面板入口；明确拥有路径索引与隐藏脏缓冲 UI 回归通过 |
| `go.commands` | Command Palette… | 已接入；验证范围见当前清单 |
| `go.line` | Go to Line… | 已接入；验证范围见当前清单 |
| `go.symbol` | Go to Symbol… | 已接入；验证范围见当前清单 |
| `go.nextTab` | Next Tab | 已接入；验证范围见当前清单 |
| `go.prevTab` | Previous Tab | 已接入；验证范围见当前清单 |
| `go.nextProject` | Next Project | 本地已按聚合 nativeFrame.tabs 的可见顺序循环，保留原会话/缓冲/光标；12 项目重排与边界 UI 回归通过 |
| `go.prevProject` | Previous Project | 本地已按聚合 nativeFrame.tabs 的可见顺序逆向循环；跨 owner 原宏取消、返回不恢复隐藏写入已验证 |
| `view.sidebar` | Toggle Sidebar | 已接入文件/搜索侧栏及调宽/持久化、SCM与文件列共存；紧凑侧栏标题/操作与窗口顶栏开关已接入，720/360窄窗及TitleBar预留测试通过；其他平台实机与整体性能待补 |
| `view.sidebarRight` | Sidebar on Right | 已接入文件/搜索侧栏与全局偏好 |
| `view.explorer` | Explorer | 文件树、新建/重命名/删除、展开/选择、搜索切换及文件投放已接入；紧凑Files入口保留原处理器和私有缓冲，系统选择器/跨应用剪贴板实机另验 |
| `view.search` | Search | 已接入；验证范围见当前清单 |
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
| `git.stageFile` | Stage File | 源目录普通文件、gitlink/嵌套仓库和不跟随末项的符号链接文本实现已接入，保留原index恢复；子HEAD/index/正文保持，Windows junction拒绝。真symlink实机/权限仍缺；会话特殊条目按检查点限制明确拒绝 |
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
| `view.terminalMove` | Move Terminal to Editor Area or Panel | 已接入；验证范围见当前清单 |
| `view.terminalLockRight` | Move Terminal to Locked Right Column | 已接入会话终端、返回面板和位置恢复；文本/终端/diff/图片混合列保持锁定和打开避让 |
| `view.lockColumn` | Toggle Column Lock | 已接入混合列：打开避让、空锁栏、恢复/工作栏；图片重启及既有保护回归通过 |
| `view.splitRight` | Split Right | 文本/diff/图片已验证；终端分支创建同目录独立 shell，本地与 loopback SSH、失败恢复/容量/迟到保护及最终 Windows smoke 通过；全量快照与后续定向回归见当前清单 |
| `view.nextColumn` | Focus Next Column | 已接入混合列，图片/多终端焦点回归通过 |
| `view.prevColumn` | Focus Previous Column | 已接入混合列，图片/多终端焦点回归通过 |
| `view.moveTabNext` | Move Tab to Next Column | 已接入文本/终端/diff/图片，统一顺序、同路径合并与源缓冲保持 |
| `view.moveTabPrev` | Move Tab to Previous Column | 已接入文本/终端/diff/图片，统一顺序、同路径合并与源缓冲保持 |
| `view.wordWrap` | Word Wrap | 已接入；验证范围见当前清单 |
| `view.vim` | Vim Mode | 已接入；验证范围见当前清单 |
| `view.projectTabs` | Project Tabs | 独立项目owner、共窗/分窗聚合拆分、紧凑rail/滚动/拖放/关闭保护、后台提醒、路径及旧状态恢复已接入；Windows原生与数字键/顺序导航UI已验证，Apple Silicon/Linux实机与剩余性能见当前清单 |
| `view.projectIcons` | Project Icons | 已接入图标/声明/原生应用查找、解码缩小、后台扫描与设置；18 个上游核心测试、真实 loopback SSH/Windows 路径、UI/提醒保持、构建及 Windows smoke 通过；全量快照与后续定向回归见当前清单 |
| `view.wordWrapTab` | Toggle Word Wrap in Tab | 已接入文本视图；本地源码新增会话/SCM/独立 diff 换行、标签覆盖与逻辑行锚点，保留预览限额 |
| `view.togglePreview` | Toggle Preview | 已接入；验证范围见当前清单 |
| `view.zoomIn` | Zoom In | 已接入文本字号、图片/SVG 缩放；命令/默认键/自定义键，继续验证 |
| `view.zoomOut` | Zoom Out | 已接入文本字号、图片/SVG 缩放，继续验证 |
| `view.zoomReset` | Reset Zoom | 已接入文本字号重置 13、图片/SVG 适应窗口，继续验证 |
| `view.appearance.system` | System | 已接入；验证范围见当前清单 |
| `view.appearance.light` | Light | 已接入；验证范围见当前清单 |
| `view.appearance.dark` | Dark | 已接入；验证范围见当前清单 |
| `view.theme.mayoi` | Mayoi | 已接入；验证范围见当前清单 |
| `view.theme.matrix` | The Matrix | 已接入；验证范围见当前清单 |
| `view.theme.claude` | Claude | 已接入；验证范围见当前清单 |
| `view.theme.qoder` | Qoder | 已接入；验证范围见当前清单 |

## 当前边界

- Git常规文本、工作缓冲、SCM与会话操作已有实现；hunk、整文件、源仓库和会话整组事务的支持范围不同，见[验收与操作范围](prototype-acceptance.md)。不以源目录链接暂存推断会话链接回滚已支持。
- SSH客户端已有真实本机loopback测试，外部主机、系统选择框和跨应用剪贴板仍缺相应设备/使用场景验证。远程Windows主机不在当前支持范围。
- 原生更新安装/重启在Windows与Intel Mac已验证；公开feed、生产签名管理和Apple签名公证尚未完成。
- CLI安装/卸载已有实现和隔离测试，真实系统PATH/授权验收另列；不重新列为“尚未开发”。
- Apple Silicon和Linux保留构建证据，尚无完整设备运行验证。
- 当前完整分发约22.6–24.8MB，符合30MB上限；体积继续优化不阻塞当前功能收尾。

性能详见[Windows同批对照](performance-current-cohort.md)、[Mac实测](macos-performance-results.md)、[原生启动专项](scm-startup-performance-stage.md)。不同平台、预算、快照的数据不混用，采样覆盖不等于性能达标。