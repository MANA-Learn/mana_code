# 0.24 终端面板与异步保护

日期：2026-10-17。固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，来源见 UPSTREAM.md。

终端面板采用上游高度、顶部拖动、隐藏/最大化流程；增加键盘微调和按工作区持久化。原生 UI/实际 Ghostty 测试验证高度变化、隐藏后不挂载视图、恢复焦点、同一终端指针/进程 generation、未保存缓冲、状态 roundtrip、默认隔离、评论保留及拒绝覆盖坏 state.json。截图已查看。完整终端标签、分栏和任意外部文件仍待迁移。

0.22 Windows CI 的两个失败已调查：后台评论定位变化会让复制结果被当作用户修改而丢弃，现区分 user revision 与展示 gen；保存后 diff 只有文件事件触发，现保存成功主动 Request。原失败场景本地重复三次通过。新增监视其他目录的测试，使保存文件无法产生被监视事件，从而独立验证主动请求；不通过延长测试超时掩盖问题。macOS/Linux 的 0.22 CI 均成功。

设置包兼容性回归与全模块 tagged vet 通过。三平台完整分发构建通过：Windows x64 19,298,263 字节（19.298 MB）、macOS arm64 17,814,713 字节（17.815 MB）、Linux x64 18,979,718 字节（18.980 MB），含原生库和许可证，均低于 21 MB 迁移上限。Windows 原生 smoke 全项通过（build/0.24/native-smoke.json）。macOS/Linux 为交叉构建，不代替 GUI 实机验证。

完整应用测试快照为 build/0.24/mana-tests.exe，SHA-256 `bd876cd65de6fba9e8f61f92f091fad6eeca7badab0868e2b557dda6f148bb04`，在包目录及实际 Ghostty DLL 环境下全部 PASS（build/0.24/app-tests.log）。该快照不含下一批图片预览。继续推进完整 Mayoi 基线，不发起逐版本验收。

后续 CI run 39038136670 三平台均在新加的“无文件事件主动刷新”测试失败。原因已定位为测试监视目录未初始化 Git，monitor 首次发布的是 Git 错误，夹具却忽略了错误；本机临时目录的祖先恰有 Git 仓库，掩盖了夹具缺陷。修复夹具显式 git init 并验证首次结果的错误及内容，不放宽超时或生产保护。评论复制及原 Markdown/Vim 流程在该次三平台日志中已通过。
