# 0.31 文件侧栏布局

日期：2026-10-18。固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 的 view.go toggleSidebar/toggleSidebarRight/splitter 和 settings.Layout；保留 MIT，沿用已有文件树/搜索。

Ctrl/⌘ B 或 Hide/Show sidebar 隐藏文件/搜索侧栏，释放编辑宽度。拖动分隔条或聚焦分隔条后左右键调宽；160–600，显示时另按可用区域限制。命令 Sidebar on Right 和设置中的同名项移动到右侧。当前迁移文件/搜索侧栏，项目/会话导航和 SCM 完整侧栏继续对齐。

宽度/隐藏状态按工作区保存，右侧位置为全局偏好；切换不会关闭缓冲、终端或共享视图。Explorer/Search 会打开侧栏。状态写入单独合并 Layout，旧文件全部不可用时也能保存侧栏，不覆盖旧 Columns/Review/TerminalPanel；坏 JSON 拒绝覆盖。

首轮原生应用测试通过：隐藏增加编辑宽度、共享未保存缓冲保持、拖动/键盘调宽、移动右侧、评论/面板保留、工作区隔离、自定义绑定优先和异常宽度截断。新增不可用文件布局与坏状态保护回归，扩大测试及静态检查继续进行。全局 Ctrl B 在 Windows/Linux 尊重 VimCtrlKeys，自定义键绑定仍优先。

扩大文件侧栏/搜索/分栏/重开/换行回归通过（31.278 秒）；补测聚焦 Vim 时 Ctrl B 翻页、搜索输入框时 Ctrl/⌘ B 隐藏，侧栏回归 10.177 秒通过。全模块 tagged vet 通过。冻结完整应用 SHA-256 127cd1ffa261b9eda7a720afca6fe630ab517aef28e005d9f22e53244dc46278。三平台完整分发：Windows x64 19,510,598 字节、macOS arm64 18,003,224 字节、Linux x64 19,186,933 字节；后两项交叉构建，全部低于 21 MB。侧栏右移截图由冻结 0.31 测试生成并查看；完整应用回归继续进行。

该冻结快照在实际 Ghostty 库环境下完整应用回归全部 PASS（build/0.31/app-tests.log），包括侧栏、现有会话、SSH、自动 diff、hunk、回滚保护、预览、共享分栏和键绑定测试。此批只改侧栏/布局，完整工作区事务已在前一批最终 IO 快照通过，不重复无关长测。Windows 原生终端/回退 smoke 的最近证据仍为 0.30 的 coordinated 报告；不把它冒充本版本独立 smoke。
