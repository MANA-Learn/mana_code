# Mayoi 固定基线对照清单

基线：sorrycc/Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。当前开发目标是全部用户功能与可测性能对齐，保留 MANA 会话隔离、自动 diff、Remote SSH 与回滚保护。尚未达到完整基线，不发起逐版本验收。

本清单按基线 `cmd/mayoi/commands.go` 的命令逐项登记；复用基础算法不等于已经接入完整交互。“已接入”仍须在本轮回归、原生运行及平台 CI 中验证。平台实机能力与自动测试分开记录。

## 命令对照

| 命令 | 基线能力 | 当前状态 |
| --- | --- | --- |
| `file.new` | New File | 部分接入：工作区内新路径；untitled/任意路径继续迁移 |
| `file.openFolder` | Open Folder… | 已接入，继续验证 |
| `file.openFolderWindow` | Open Folder in New Window… | 待迁移 |
| `file.openRecent` | Open Recent… | 已接入，继续验证 |
| `file.clearRecent` | Clear Recently Opened | 已接入，继续验证 |
| `remote.connect` | Connect to Host… | 已接入，继续验证 |
| `remote.openFolder` | Open Remote Folder… | 已接入，继续验证 |
| `remote.reconnect` | Reconnect to Host | 已接入，继续验证 |
| `remote.disconnect` | Disconnect from Host | 已接入，继续验证 |
| `remote.forwardPort` | Forward a Port… | 已接入，继续验证 |
| `file.save` | Save | 已接入，继续验证 |
| `file.saveAs` | Save As… | 部分接入：工作区内新路径；untitled/任意路径继续迁移 |
| `file.saveAll` | Save All | 已接入，继续验证 |
| `file.autoSave` | Auto Save | 已接入，继续验证 |
| `file.settings` | Open Settings | 已接入，继续验证 |
| `file.keybindings` | Open Keyboard Shortcuts | 已接入：原生 JSONC 面板、组合键/布尔 when/覆盖/移除、热加载与焦点路由；完整宏/参数动作继续迁移 |
| `file.copyPath` | Copy Path of Active File | 已接入，继续验证 |
| `file.copyRelativePath` | Copy Relative Path of Active File | 已接入，继续验证 |
| `file.close` | Close Tab | 已接入，继续验证 |
| `file.reopenClosed` | Reopen Closed Tab | 已接入文本/图片、原栏/顺序/预览、工作区历史及异步保护；编辑区 shell 重开；diff 继续迁移 |
| `file.closeFolder` | Close Folder | 已接入：范围内保存/丢弃、释放终端/监控、保持布局与会话数据；源目录和会话分别关闭 |
| `file.closeProject` | Close Project | 已接入单窗口：移除项目及所属会话视图，保护其他项目/显式 worktree 别名；完整多窗口继续迁移 |
| `file.installCLI` | Install 'mayoi' Command | 待迁移 |
| `file.uninstallCLI` | Uninstall 'mayoi' Command | 待迁移 |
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
| `go.quickOpen` | Quick Open… | 已接入，继续验证 |
| `go.commands` | Command Palette… | 已接入，继续验证 |
| `go.line` | Go to Line… | 已接入，继续验证 |
| `go.symbol` | Go to Symbol… | 已接入，继续验证 |
| `go.nextTab` | Next Tab | 已接入，继续验证 |
| `go.prevTab` | Previous Tab | 已接入，继续验证 |
| `go.nextProject` | Next Project | 已接入，继续验证 |
| `go.prevProject` | Previous Project | 已接入，继续验证 |
| `view.sidebar` | Toggle Sidebar | 已接入文件/搜索侧栏及调宽/持久化；统一 SCM/项目布局继续迁移 |
| `view.sidebarRight` | Sidebar on Right | 已接入文件/搜索侧栏与全局偏好 |
| `view.explorer` | Explorer | 部分接入，需补齐 |
| `view.search` | Search | 已接入，继续验证 |
| `view.scm` | Source Control | 已接入分组、历史与图；写入操作继续迁移 |
| `git.commit` | Commit | 已接入：原生 Git、范围披露、hooks/签名、index 锁与恢复记录，继续验证 |
| `git.commitPush` | Commit & Push | 已接入：提交/恢复成功后绑定仓库与 OID 推送，stage-all/范围确认、首次 tracking、拒绝后保留本地提交，不隐式 force |
| `git.amend` | Amend Last Commit | 已接入：原生 amend、草稿预填、替代 index 与恢复记录，继续验证 |
| `git.openChanges` | Open Changes | 已接入已保存快照定位、双布局返回/删除行、视图复用、宏/SSH；未保存缓冲 diff 和独立标签继续迁移 |
| `git.openAllChanges` | Open All Changes | 已接入分区浏览，整文件操作继续迁移 |
| `git.nextChange` | Next Change | 已接入 diff 与文本编辑器循环导航，保留自定义键路由 |
| `git.prevChange` | Previous Change | 已接入 diff 与文本编辑器反向循环导航 |
| `git.showChange` | Show Change | 已接入光标/行旁标记、旧行浮层、滚动/窄窗/大 hunk 与 Escape |
| `git.revertChange` | Revert Change | 已接入 HEAD→缓冲一次撤销、分栏共享；原磁盘 hunk 路径保留 |
| `git.stageChange` | Stage Change | 已接入未保存缓冲、精确映射/组合确认、原始 index 恢复与 SSH；常规已跟踪文本，其他 index 形态继续迁移 |
| `git.stageFile` | Stage File | 部分接入：会话/源目录文件与原始 index 恢复；symlink/submodule、完整冲突与更多 index 形态继续迁移 |
| `git.unstageFile` | Unstage File | 部分接入：会话/源目录文件、首次提交前取消暂存；更多 index 形态继续迁移 |
| `git.stageAll` | Stage All Changes | 部分接入：会话与源目录范围批量操作、单次 index 发布与恢复；symlink/submodule 和完整冲突继续迁移 |
| `git.undoCommit` | Undo Last Commit | 已接入：首父提交/初始分支、浅克隆与过期校验，保留 index/工作文件，继续验证 |
| `git.continue` | Continue Merge, Rebase or Cherry-Pick | 已接入 merge/rebase/cherry-pick/revert：解决并暂存、消息、再次冲突、全仓库保护及手工恢复记录；继续验证 |
| `git.abort` | Abort Merge, Rebase or Cherry-Pick… | 已接入：全仓库确认、过期/运行/受管会话保护，原生 Git abort 与手工恢复记录；继续验证 |
| `git.switchBranch` | Switch Branch… | 已接入：模糊分支列表、仓库范围缓冲保护、受管会话保持 detached，继续验证 |
| `git.createBranch` | Create Branch… | 已接入：选择器输入新名称创建并切换，原生名称校验，继续验证 |
| `git.blame` | Inline Blame | 已接入：350 ms 停留、当前缓冲归属、焦点/换行/评论避让、设置与别名、单 worker/取消/过期保护、SSH；继续验证 |
| `git.fetch` | Fetch | 已接入：原生 Git fetch --all --prune，继续验证 |
| `git.pull` | Pull | 已接入：配置 upstream、仅快进、保留被忽略文件和仓库范围缓冲保护；完整冲突 UI 继续迁移 |
| `git.push` | Push | 已接入：明确当前分支及 upstream，不强推，继续验证 |
| `git.refresh` | Refresh Source Control | 已接入，继续验证 |
| `review.comment` | Add Review Comment | 已接入：编辑器选区/行旁标记、diff 行内卡片与 Shift 范围摘录、持久化/编辑/删除；继续验证 |
| `review.next` | Go to Next Review Comment | 已接入：路径/行号排序、跨文件/版本导航、目标上下文展开；继续验证 |
| `review.previous` | Go to Previous Review Comment | 已接入：反向导航与循环、保留未保存缓冲；继续验证 |
| `review.copy` | Copy Review Comments | 已接入：位置/片段/代码围栏、后台重新定位与 outdated，继续验证 |
| `review.send` | Send Review Comments to Terminal | 已接入：同会话/generation/bracketed paste，无 Enter；否则复制并保留，继续验证 |
| `review.clear` | Clear Review Comments | 已接入：清空/删除与恢复，坏状态不覆盖，继续验证 |
| `view.terminal` | Toggle Terminal | 已接入当前会话面板，继续验证 |
| `view.newTerminal` | New Terminal | 已接入：多 shell、Ctrl Shift 反引号及 VS Code 别名；保留运行保护 |
| `view.terminalTab` | New Terminal in Editor Area | 已接入同栏多终端、关闭重开、跨栏/面板移动；布局恢复就绪入口，完整拖放/混合排序继续迁移 |
| `view.terminalMove` | Move Terminal to Editor Area or Panel | 已接入，继续验证 |
| `view.terminalLockRight` | Move Terminal to Locked Right Column | 已接入现有会话终端、返回面板和位置恢复；多终端/完整跨类型标签继续迁移 |
| `view.lockColumn` | Toggle Column Lock | 已接入文本栏：打开避让、空锁栏、恢复/工作栏；跨类型栏继续迁移 |
| `view.splitRight` | Split Right | 已接入文本分栏，其他类型继续迁移 |
| `view.nextColumn` | Focus Next Column | 已接入文本栏 |
| `view.prevColumn` | Focus Previous Column | 已接入文本栏 |
| `view.moveTabNext` | Move Tab to Next Column | 已接入文本和终端标签 |
| `view.moveTabPrev` | Move Tab to Previous Column | 已接入文本和终端标签 |
| `view.wordWrap` | Word Wrap | 已接入，继续验证 |
| `view.vim` | Vim Mode | 已接入，继续验证 |
| `view.projectTabs` | Project Tabs | 接入单窗口紧凑项目/会话栏、背景提醒、拖动排序和路径恢复；跨窗口合并继续迁移 |
| `view.projectIcons` | Project Icons | 待迁移 |
| `view.wordWrapTab` | Toggle Word Wrap in Tab | 已接入文本视图；diff 独立换行继续迁移 |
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

- 文件树上下文菜单、拖放、文件/文件夹创建重命名删除、文件复制与剪贴板。
- 文本输入、中文/日文 IME、CRLF、长行、大文件、撤销分组、装饰层、Tab 与字体几何。
- 图片/SVG 预览、Markdown GFM、分栏、预览缓存与后台取消。
- 项目和终端标签、拖动/分栏/布局恢复、待处理通知与审阅评论持久化。
- Git 变更树、文件/全仓库暂存、提交/历史/分支/图、冲突与操作中的状态。
- Remote SSH 目录选择、端口转发、文件传输、断线与重连；Windows 客户端额外适配。
- 终端截图粘贴、剪贴板权限、快捷键透传、不同 shell 与远程终端行为。
- 命令行入口、多窗口与单窗口项目组织、原生菜单、快捷键自定义和设置热加载。
- 发行版更新入口须指向 MANA，不能继承 Mayoi 发布或品牌；不导入未经单独核实授权的素材。

源目录单文件 discard 已接入预览、确认、字节/权限恢复与 Undo，16 MiB/文件且仅 index 中的普通文件；未跟踪删除、批量 discard、symlink/submodule 与完整冲突流程仍待迁移。旧会话回退/hunk 和 source 恢复已加入 Git 操作状态检查，保留只读审阅。

0.21 接入本地截图协议、原生剪贴板 Allow/Deny、粘贴状态与本机文件/PNG 上传 SSH 终端，含取消与目标 generation 保护；实际 VT 与系统 OpenSSH 回归通过。跨主机文件复制、通用上传/下载界面、完整终端标签/分栏与各平台 agent 图片实机测试仍待完成。

0.25 接入有界 PNG/JPEG/GIF/WebP/BMP 原生查看器与图片标签、缩放/拖动、磁盘跟随及 SSH 读取。SVG、超限大图与完整标签布局持久化继续迁移；CPU 图片缓存和 worker 数量按工作区限额，不据此宣称完整 Mayoi 性能对齐。

## 性能基线

0.41 接入共享文档 Git marks、150 ms 合并后台比较与取消/过期保护、编辑器 hunk 展开和缓冲操作。扩展回归覆盖 100k 跟踪行连续输入，本机原生 Tester 的 100 帧样本约 2.74 ms/帧，最终只标记一行、磁盘保持；这是局部诊断样本，不能替代同设备上游对照或物理 GUI 输入延迟。0.42 接入已保存快照的 Open Changes 文件定位与行返回；修复周期刷新饿死长读，复用上游 30 文件视口场景。未保存缓冲实时 diff/近视口懒读、Git overview/完整元数据监听、更多 index 形态仍需补齐。

0.26 接入 SVG 缓冲实时预览、原生分栏/缩放/拖动、去抖后台解析及过期结果保护；原生渲染范围沿用 MyGo 子集。完整标签/分栏布局持久化和平台 GUI/IME 仍待完成。

0.23 接入 runCommands 串行/嵌套宏、工作区内 vscode.open 路径/file URI，以及 Explorer 参数命令；等待异步保存和 Git 刷新，错误/取消停止。宏不是事务，完成步骤保留。任意外部文件仍待接入。

0.16 的真实双会话 ReadLayers 基准，在同一 Windows/Ryzen 7 5800H、Go 1.27.2、两个隔离 worktree 和相同小文本修改下，三次结果由 1.479/1.533/1.498 秒每对降至 0.813/0.801/0.787 秒每对；只读并行，回退/hunk 仍独占。它是 MANA 读路径前后对比，不是与 Mayoi 的完整性能对照。审阅已增加按实际宽度/字号自动左右或行内布局，并跟随字体偏好。

固定相同 Go 版本、设备与输入，分别测量上游和 MANA：100k 文件 fuzzy、索引/搜索、大文件首次打开、编辑/滚动、diff 构建/滚动、Markdown 预览、远程往返、启动到可交互、空闲 CPU/内存、多终端内存及完整安装体积。原生 GUI 性能不能仅由 headless 或交叉编译结果替代。

## 连续推进顺序

主题/设置与视觉一致性 → 查找替换/命令面板/文件管理 → Git 与审阅 → 分栏/终端/远程扩展 → 快捷键/布局恢复/CLI → 全清单回归和性能优化。每批完成测试、来源记录与推送，继续下一批，不等待用户逐版本确认。

0.28 接入文本/图片布局持久化和后台恢复：多栏共享缓冲、独立选区/滚动、权重/活动标签、两类预览/展开目录，保留评论和面板；取消/全部失败保留旧布局，坏状态拒写。终端/diff 跨类型布局、拖放和锁栏继续迁移。
