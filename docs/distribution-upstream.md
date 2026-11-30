# MANA Code — upstream sources

MANA's attention queue keeps agent and shell notifications pending while
viewing or navigating them. Next Attention cycles through open project owners;
terminal tabs are revealed in place, and acknowledgement is explicit through
the check action or Mark Terminal Handled command. These are MANA extensions,
not newly imported Mayoi notification logic. The check icon is reused verbatim
from pinned Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff cmd/mayoi/icons.go;
the existing MIT/ISC notices and Lucide/Feather license remain included.

Loaded review-comment relocation reuses pinned Mayoi
119343b4458453c0a52f9bce8238fc5903cd9eff review.go noteRows scheduling and
the already imported Follow/RelocateIn implementation. MANA completes small
loaded comparisons in the current layout, bounded to 256 notes, 4096 aggregate
source/excerpt lines and 64 KiB of bytes, charged separately for each note.
Dirty snapshots and larger comparisons retain the existing background worker
and model/generation publication guards. This changes scheduling, not the
relocation algorithm, stored sessions or rollback behavior; MIT notices remain.
The source index retains references to immutable loaded model files rather than
copying each complete file description. All matching versions and their order,
note clones and publication guards remain; map sizing is unchanged.
For bounded loaded comparisons, the existing read-only Relocate primitive
checks whether publishing would change any anchor. Unchanged anchors avoid
discarded copies; any changed anchor and every background operation still
deep-copy all notes and use the original Follow loop and publication guards.

The responsive status bar and image metadata/fit action adapt pinned Mayoi
119343b4458453c0a52f9bce8238fc5903cd9eff view.go, git.go and viewer.go.
Document format controls reuse the imported indentation, history and text
snapshot implementations; MANA retains guarded saves, shared buffers and
EOL-aware autosave. Native VT metadata is read from the existing terminal.
Activity cancellation handlers remain unchanged; their controls wrap separately
while active. Original MIT notices and licenses are retained.

The hidden titlebar and macOS traffic-light offsets adapt pinned Mayoi
119343b4458453c0a52f9bce8238fc5903cd9eff cmd/mayoi/projects.go newFrame.
New windows use the same 1280x820 defaults and 640x420 minimum size. MANA
retains its state keys, restore path and existing caption-safe workspace header;
valid saved geometry takes precedence, undersized geometry respects the minimum.
The MyGo nativetest bridge reuses its pinned Windows caption/popup e2e hooks
for isolated smoke only. popupLabels corrects submenu count bits being mistaken
for MF_SEPARATOR; native menu construction and routing remain unchanged.
The original MIT licenses and copyright notices are retained.

The pinned MyGo textbuffer.go adds a bounded lazy 64-entry indexed paragraph
coordinate memo around its existing rope.LineStart/Prefix queries. Root identity,
snapshot/edit invalidation and plain-string release preserve text/input semantics;
no full-document index or separate text engine is introduced. This MANA MIT patch
retains the original runtime license and copyright.

The keyboard shortcuts JSONC file entry adapts pinned Mayoi keymap.go
openKeybindings/file alias and reuses its already-imported keymap.Template.
MANA retains its recovery panel and shares the guarded known-config-file
pipeline with settings JSON. Existing/private files are preserved, and invalid
saved rules keep the last valid map. Original MIT/copyright notices remain.

MANA adapts pinned Mayoi's quit/inline-blame flow to its existing independent
PersistState/PersistPrefs APIs. Quitting saves application state without
serializing preferences over external or invalid settings JSON; malformed
state is preserved. Blame changes persist successfully before changing live UI.
These MIT adaptations retain copyright; the upstream settings module remains.

The JSON settings command adapts pinned Mayoi commands.go openSettings and
keymap.go's openSettingsJson alias, retaining MIT/copyright. MANA keeps its
graphical panel, adds an explicit JSON editor entry, and reuses guarded file
batches and private-buffer/window routing. It avoids flushing stale preferences
over existing JSON; absent files are seeded exclusively after path validation.

Startup capability checks reuse the pinned Mayoi Git Repo.WithContext/Head
implementation already imported into internal/mayoi/git. MANA validates directory
identity and saved aliases before showing the window, then checks HEAD in a
bounded background task. New isolated sessions wait for the result; files and
search remain usable. Original MIT notices and session rollback guards remain.

MANA's native menu bar adapts pinned Mayoi commands.go menu/menuAccel and
main.go setMenu/run, retaining MIT/copyright. It uses the existing guarded
command registry, per-window active project routing and MANA keyboard/terminal
policy; macOS additionally uses the application/Dock menu APIs. MANA does not
use Mayoi update feeds. Source adaptations and validation scope are recorded
in repository UPSTREAM.md.

MANA's pinned MyGo textarea.go also reuses the existing bounded text layout
cache for committed indexed paragraphs up to 4096 bytes, excluding passwords
and IME preedit. Larger paragraphs retain uncached shaping; cache budgets are
unchanged. This MIT patch and its recreated-view tests are documented in the
source UPSTREAM.md and third_party/mygo/MANA_PATCHES.md.

The session review layout menu adapts pinned Mayoi diffview.go diffButtons;
the compact agent configuration icon reuses icons.go iconSettings, retaining
MIT/ISC notices. MANA launch and session safety handlers remain in place.
Exact source paths, adaptations and validation scope are recorded in the
repository UPSTREAM.md and local-stage validation notes.

MANA Code is independently maintained. It is not an official Mayoi release.

Mayoi is the phase-one feature and implementation baseline:

- Repository: https://github.com/sorrycc/Mayoi
- Fixed source commit: `119343b4458453c0a52f9bce8238fc5903cd9eff`
- Copyright (c) 2026 chencheng <sorrycc@gmail.com>
- License: MIT; complete text in `licenses/Mayoi-LICENSE.txt`.

Imported components include editor/Vim/highlighting, workspace tree/index/search,
diff alignment/navigation, viewport-driven working/index/history reads and live editor snapshots,
editor Git marks/hunks and metadata observation, Markdown, image viewing and project-logo resolution/decoding, settings/themes, SSH/VFS, Git helpers,
keymap parsing and review-note formatting/relocation. Application adapters preserve
MANA's isolated agent sessions, automatic diff and guarded recovery transactions.
Mayoi branding and application illustrations are not imported.
Seven small functional UI icons follow pinned Mayoi icons.go; their Lucide ISC /
Feather MIT notices are included in licenses/Lucide-Feather-LICENSE.txt.

MyGo provides native UI and terminal integration:

- Repository: https://github.com/sorrycc/mygo
- Fixed source revision: `f58e5a0d8ba9`
- License: MIT; complete text in `licenses/mygo-LICENSE.txt`.
- Local patches cover editor/IME state locks, optional explicit-keymap priority,
  guarded terminal draft paste and
  the `mana_bundled` profile, which uses the included native library and reports
  missing files instead of linking the development downloader.
  Patch details: https://github.com/MANA-Learn/mana_code/blob/main/third_party/mygo/MANA_PATCHES.md

Ghostty's terminal library is included as a platform-specific native dependency.
Its complete MIT license is in `licenses/ghostty-LICENSE.txt`; its download revision
and SHA-256 are fixed in MyGo's `plugins/terminal/mygo-plugin.json`.

All linked module licenses and additional notices are included in `licenses/`
and `THIRD_PARTY_NOTICES.md`. The file-by-file import history, adaptations and
validation records are maintained with the source:

- https://github.com/MANA-Learn/mana_code/blob/main/UPSTREAM.md
- https://github.com/MANA-Learn/mana_code/tree/main/docs

This compact distribution notice replaces the growing migration changelog in
the installed package. The full history remains in the repository; copyright and
license texts remain included with the distribution.

本地未发布窗口恢复增补：固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff 的 cmd/mayoi/main.go launch、settings.Window/Focused 与 windows_test.go 场景改编到 cmd/mana/native_frame_state.go。MANA 新增物理窗口分组、稳定几何 ID、共享会话归属和分窗 Loose files 状态；保留 MIT 和既有 Sessions 布局格式。独立原生恢复 probe 与 scripts/test-window-restore.ps1 为本项目验证扩展。Windows 两轮真实启动/退出/文本恢复和完整原生 smoke 已通过；macOS/Linux 仍只有交叉构建，ProjectTabs 自动聚合/拆分及完整性能对照尚未完成。

ProjectTabs 容器增补：固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff 的 projects.go frame/newFrame/activate/projectTabsChanged、app.go park/post 队列改编于 cmd/mana/native_projects.go/main.go；editor.Park 适配已有 resync。保留 MIT。共享原 application/Store/恢复管理器，迁移原生容器而不移动文档/PTY；hostId 保存共窗归属，独立回调队列保留旧窗关闭前的事件。Windows 已验证同窗/分窗各两轮恢复及真实运行终端的两窗→同窗→两窗。旧单组逐项目拆分、rail 完整交互和性能/其他平台实机继续迁移。

旧组 owner 迁移增补：固定 Mayoi 的 main.go launch 和 commands.go switchFolder/newWindow 改编于 native_project_owners.go/folders.go，启动时拆分独立项目，原 manifest ID、worktree、布局和管理别名归属保持。Next attention 跨 owner 为 MANA 扩展；排队文件按新目录重新判断归属，隐藏 owner 继续处理队列，后台投放不重置已有所选会话。MIT 声明与原许可证保留。验证范围、原生截图与未完成的聚合项目栏交互/全量性能见本地来源记录。

项目栏交互增补：固定 Mayoi projects.go railView/railDrop/move/railTab/closeProjectThen/dropProject/closeOthers 改编于 native_project_rail.go/native_project_close.go，MIT 保留。滚动/排序/目录投放与基础菜单复用现有 owner，关闭走异步保存/取消/状态写入保护，不删除会话 worktree/checkpoint。projects_test.go 的排序/菜单/注意力及 app_test.go 的基准八文件数据记录于来源；本地 headless 比较不是全部性能达标证据。Windows 已实际验证运行中终端和私有正文保持、排序及单项目关闭，其他平台仍须实机验证。

导航增补：固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff 的 commands.go shortcuts/showTabKey、platform.go tabMod、projects.go stepProject/showProject 改编为 navigation_keys.go/commands.go，保留 MIT。数字 1–8 选对应项、9 选末尾，复用 Context.Shortcut 与 keymap.Binds 规则；MANA 适配混合标签、owner/终端代际、项目关闭/Loose files 命令入口和宏取消。agent 配置跨 owner 发布为本项目独立修复。相关 UI/VT 用例通过，最终原生/平台证据另见仓库验证文档，不据此宣称全部性能或平台实机完成。

Windows 导航/关闭原生复测已通过：真实运行 PTY 在项目命令切换返回后保持，Close Project 命令取消及确认丢弃只移除指定逻辑 owner；源码失败报告另增终端输出诊断。完整阶段结果和首轮失败保留于仓库验证文档，macOS/Linux 仍只有交叉构建。

紧凑主界面：固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff 的 view.go titleBar/commandCenter 与 keyed main/sidebar 改编于 workspace_chrome.go/main.go，MIT 保留。复用 38 px 顶栏/居中命令入口/24 px 状态行及稳定 pane key；MANA 适配 Sessions、跨 owner 注意力与原命令菜单，不导入新图像/字体。app_test.go TestCommandCenterFitsNarrowWindow 的 760/360 尺寸、目录让位与文件名边界场景改编于 workspace_chrome_test.go；额外会话展开/收起、私有缓冲、启动入口与菜单往返为 MANA 测试。完整来源、失败/最终验证及平台限制见仓库 UPSTREAM.md 与阶段记录。

紧凑界面 Windows 原生复测完整通过，实际终端/关闭确认截图保留原 PTY 与私有文档，自动 diff/hunk/回滚/项目命令继续通过；三平台构建通过，macOS/Linux 仍须实机验证。详细场景、失败记录与性能限制见仓库阶段验证文档。

列内工具增补：固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff tabs.go tabStrip 末尾操作与 view.go previewButton/路径栏改编为 mixed_tabs.go/column_view.go/document_tools.go，复用原锁定/分栏、私有文档/菜单动作及预览状态。icons.go 的 lock/columns/image 路径来自同一上游，保留现有 MIT/ISC 与 Lucide/Feather 许可证。MANA 新增菜单的原文档绑定、窄列溢出和跨 owner Vim 偏好发布；完整来源与测试见仓库 UPSTREAM.md。性能夹具复用上游 editor_bench_test.go、projects_test.go 与八文件数据；本轮对照含上游子基准清理失败及尚未对齐的视口/sticky 行为，不计完整性能通过。

本地编辑器新增 sticky scroll：固定119343b4458453c0a52f9bce8238fc5903cd9eff 的 cmd/mayoi/sticky.go、linewindow.go、editor.go scrollToCaret/stickyAt、editing.go jumpToScope 改编至 internal/mayoi/editor，使用原 MIT 版权与现有随包许可证。增加每视图缓存、置顶行/行号/语法色/点击导航与换行布局后的显露适配；保留原共享编辑和保护机制。相关来源与验证细节见仓库 UPSTREAM.md 和 docs/validation-local-stage.md，全部性能与其他平台实机尚未宣称完成。

Windows本地适配补充：internal/physicalpath 为MANA-Learn贡献者MIT代码，用系统文件句柄解析junction等物理路径，既有Mayoi提取模块的本地校验改调用此接口，原SSH分支保持。新增作用域面包屑改编固定view.go breadcrumbs，ChevronRight来自固定icons.go（现有Lucide/Feather许可随包保留）。本候选的组合全量测试/原生验证仍在进行，不能以旧348项结果或交叉构建替代全部平台实机与完整性能。

MANA新增旧目录别名兼容与缓冲物理身份保护，沿用MIT与既有Mayoi版权声明，无新上游文件导入。打开/CLI/文件批次保留原工作区身份；保存/磁盘观察拒绝改向目录。详见仓库UPSTREAM.md与阶段验证记录，最终组合/原生验证未完成。

MANA本地打开路由增补：Document记录同次校验的物理workspace根与文件，folderLookup使用该不可变UI快照进行worker匹配，防止改向目录复用旧私有buffer。此为MIT保护扩展，无额外上游源文件导入；来源与验证范围见仓库记录。

本地新增Remote Folder选择器改编固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff remotepicker.go，以及quickopen/theme/view的picker UI helpers；新增七个icons.go原图标，保留Lucide/Feather MIT/ISC与Mayoi MIT。文件定位命令来自keymap.go/platform.go。MANA扩展actor/连接引用/过期结果/合并重绘保护，原SSH URL入口保持。remote/config的Windows解析helper使用既有hideSSH。精确路径、源校验与测试见仓库UPSTREAM.md；完整性能和其他平台实机尚未完成。

SCM状态复用改编固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff的cmd/mayoi/git.go setStatus，保留原MIT版权；cmd/mana/scm_status_projection.go复用相等状态与列表投影。MANA以独立运行期statusRead保持正文/评论自动刷新，同HEAD历史分页仍重建投影。测试夹具来自固定scm_bench_test.go五项场景，不进入程序二进制；完整来源与验证见仓库UPSTREAM.md及本地阶段记录。

相同清单复用进一步接入cmd/mana/scm_manifest.go及scm_live.go：沿用上述未变投影语义，MANA对私有缓冲集合/历史比较作独立校验，并推进正文读取世代、保留在途读取token。没有另导入整份上游文件，MIT/既有版权保留。75项相关回归及实际源码定向、vet、五项夹具通过；完整性能与平台实机范围仍见仓库记录。

子模块预览沿用固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff internal/git/git.go的Show/gitlink/WorkSubproject及cmd/mayoi/diffview.go refreshDiffFile：SCM staged/working/history显示Subproject commit和-dirty。MANA适配至scm_read/scm_live/scm_subproject及有界object.ReadBlob，增加字面路径/NUL精确模式查询、固定OID核对、取消和最终物理目录保护。原MIT/版权保留，无新整份上游文件导入；详细路径及上游TestSubmodule复用记录见仓库UPSTREAM.md。78项相关回归、Git模块与实际源码定向/vet/五项夹具通过，写入/回滚边界继续保持，完整性能和实机另记。

子模块暂存/取消暂存和Open Folder进一步复用同一固定版本的Git Stage/Unstage、scm.go scmFileMenu/openLabel及openPath语义。MANA在sourcecontrol/index.go/gitlink.go中校验子HEAD/实际目录，沿用临时index、重复校验与原始index恢复记录，仅发布父index；scm_open_path.go和review.go将工作/历史目录入口交给原文件夹拥有者及SSH引用流程。原MIT/版权保留，新守卫与测试为MANA MIT扩展，无整份新上游文件导入。完整sourcecontrol为44PASS/2平台权限SKIP，98项相关应用全部PASS，实际源码定向/vet/五项夹具通过；子模块Discard按基线保持禁用，符号链接及完整性能/实机继续。

本地链接边界增补改编固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff internal/git/git.go StageText 与 cmd/mayoi/filecopy.go copyEntry。保留 MIT/原版权；MANA 添加不跟随目标的读取、事务签名及私有缓冲实际路径投影。Windows junction 仍受原拒绝保护，真 symlink 与其他平台实机范围见验收记录。

会话预览链接边界复用固定Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff cmd/mayoi/filecopy.go Readlink方式，经MANA VFS元数据接口接入；MANA补充本机文件身份检查和元数据复用，沿用MIT及原许可。工作区checkpoint格式/保护未改，真实链接及其他平台实机范围见验收记录。

横向定位增补改编固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff cmd/mayoi/editor.go revealColumn/可见行缓存及document.go视图状态，保留MIT/原版权。MANA增加实际Tab像素宽度、缓存失效和首次布局后定位；会话预览复用MANA既有VFS自有读写协调并保留非阻塞/身份/上限检查。详见源码UPSTREAM及阶段验证记录，未宣称全部功能/性能或跨平台实机完成。

紧凑文件区改编同一固定版本的 cmd/mayoi/sidebar.go 和 view.go：文件操作移入侧栏标题，文档状态合并到底部状态栏；icons.go 的 Files/Sidebar 图标保留既有 Lucide/Feather MIT/ISC 许可。MANA 保留原文件操作、私有缓冲和拥有者处理，并补充窄窗与原生标题栏避让。精确来源、测试与构建范围见源码 UPSTREAM.md 和本地阶段记录。

Chroma v2.27.0（a6d00fe2cdfc88da0b91396e577da16c75c9c7fb）lexer 子包以保留 MIT/COPYING 的本地第三方模块接入：22 个 Go 原文件及全部 279 XML 的来源哈希见源码 third_party/chroma-lexers/UPSTREAM-FILES.json，规则只作无损 gzip 存储，未删语言或变更 core/regexp2 版本。MANA 增加资源 filesystem 与高亮合并前的无进展保护，保留原手写 lexer/注册语义；完整许可仍随包复制。精确改动、失败与验证边界见仓库 UPSTREAM.md。

MyGo f58e5a0d8ba9 的 ui/textarea.go area.sync 增加 MANA MIT 排版复用：仅 NoWrap 的 Width 变化时复用物理 Left 或 Start 的 LTR 布局，RTL Start、其他对齐/换行/样式变化继续重排。原 MIT/版权保留；新光标缩放测试与上游完整 UI/text 测试、原始/候选及固定工作量测量范围见源码 UPSTREAM.md、third_party/mygo/MANA_PATCHES.md 和本地阶段记录。该局部优化不等于全部 Mayoi 性能或其他平台实机达标。

终端面板标题栏改编固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff panel.go的紧凑标题/横向chips/图标动作，复用icons.go六图标，保留MIT/ISC及原版权。MANA保留原VT/进程/注意力/拖放/布局处理器和可访问动作名称；具体来源、改编文件与验证范围见源码UPSTREAM。agentBar等其余界面不因本项被称作全部完成。

2026-10-24候选来源补充：固定Mayoi/MyGo/Ghostty版本不变，无新上游源文件导入。MANA自有文本刷新共享（editor/reload_text.go接入既有history mutation）保留1000步撤销；settings.edited复用VFS读协调；editor/save_local.go仅对Windows短暂rename占用有限重试，每次重查物理路径/原正文。配置/布局无效或不可读时保存拒绝覆盖，agent临时文件采用私有名称，保留未知恢复文件。固定MyGo plugins/terminal/terminal.go Close复用原view.release释放原生输入对象，view.go发布同锁，真实退出前Done及会话Git保护保持。原版权和MIT保留；完整失败、修正、全量及设备边界见源码UPSTREAM.md、MANA_PATCHES.md与docs/validation-local-stage.md。原生恢复注入、GPU采样和测试工具不进入普通生产程序。没有把诊断/交叉构建称作全平台验证或Mayoi性能完全对齐。

菜单多语言复用固定 MyGo f58e5a0d8ba9 的 i18n/locale API，并节选 internal/l10n/messages/en.json、locales/zh-Hans/zh-Hans.json、locales/zh-Hant/zh-Hant.json 的完整183项 mygo.* 控件/原生菜单翻译。Copyright (c) 2026 MyGo contributors，MIT；MANA 添加日语、西语、命令及面板/右键菜单翻译，保留 SDK 的 MIT 文本。精确指纹见源码 internal/localization/README.md。


## 2026-11-08 macOS alpha 构建与数据隔离

MANA自有scripts/build-macos.py和test-macos-alpha.py复用现有原生smoke/布局恢复入口与固定库manifest，提供Intel amd64和Apple Silicon arm64分离构建、链接模块许可证、源码指纹、ZIP逐项/权限校验；没有导入新的上游实现或更新依赖。alpha专用releaseChannel仅更换默认状态与SDK路径，普通版本路径和会话格式不变。默认alpha数据在MANA Code/macos-alpha，原生UI/缓存/日志随显式state隔离；不扩大回滚范围。

libghostty-vt仍固定Ghostty befcdfd2c3a1cb24d9ec886e93c95b2b5daa7028。仓库licenses/Ghostty-LICENSE.txt保留该提交原LICENSE，SHA-256 386211873e5b7a02f663ae4d7adf96285999f91608f8f9f31fecfd0f4095e6f1；从此前已校验分发逐字节保留，无版权改写。Mayoi/MyGo及其他链接依赖许可仍随包提供。构建元数据不会自动声称设备运行通过，实机证据另附。


2026-11-08 alpha全量发现并修正：MANA自有internal/mayoi/vfs/link.go的SSH readlink输出改为GNU/BSD共同支持的-n无分隔符方式，保留链接目标自身的尾随换行；原实现假定固定追加换行，在真实Mac loopback中丢失一个目标换行。新增普通目标、一个/两个尾随换行、中文/Tab/空格目标的真实SSH链接覆盖，保留父目录/元数据/取消/共享连接保护。本轮没有新上游源码导入。五项应用测试使用物理临时根匹配已有公共目录解析，保留原操作、私有缓冲与归属断言，不更改产品路径权限或回滚范围。首轮777项755PASS/16SKIP/6FAIL原日志与候选包保持，最终冻结队列另记。

alpha原生路径覆盖显式创建自己的UI/缓存/日志子目录，以保持SDK默认目录的可写语义；遇到既有阻挡文件保留报错，普通版本不创建alpha目录。下载固定库使用macOS系统curl验证TLS和独立SHA-256，不依赖Python.org是否已安装CA，也不关闭证书校验。


2026-11-30: pinned MyGo Linux menu replacement is deferred until surface drawing finishes; queued item state and closed-window cleanup remain protected. This MANA patch retains the existing MIT license and fixed MyGo/Ghostty versions. Source paths, controlled crash reproduction and validation scope: UPSTREAM.md and third_party/mygo/MANA_PATCHES.md.

2026-11-30: pinned MyGo Pango glyph discovery also keeps ordinary text as a foreground-colored mask when desktop antialiasing is unspecified; explicit LCD and color emoji remain available. Exact original source and reused upstream wrapping-test hashes, modifications and validation scope are recorded in UPSTREAM.md and third_party/mygo/MANA_PATCHES.md.
