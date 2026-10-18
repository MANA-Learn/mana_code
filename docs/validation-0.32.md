# 0.32 会话终端右侧锁栏

日期：2026-10-18。固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，来源 columnlock.go / panel.go 及对应测试，MIT 见 UPSTREAM.md。

Move Terminal to Locked Right Column 或面板 Move to locked right 移动当前会话的现有终端；Move terminal to panel 返回。保留同一 VT/进程和 generation，不重新执行启动命令；面板与栏不会重复渲染同一终端。锁栏避让文件打开，活动终端栏不把背景文本当作当前文档。布局记住位置，重启后显示就绪入口，不自动启动 agent。

原生 Ghostty VT/内存连接测试验证移动/返回、实际输入一次传递、未保存缓冲及 Git 保护、重用已有栏、焦点请求取消和画布完全位于可见栏。恢复测试验证会话目录匹配、终端位置及不启动进程。已有面板/分栏/锁栏/图片回归通过；独立 VT 测试 8.103 秒，扩大回归 18.317 秒，之后再补焦点保护回归。原生 smoke 增加运行中演示进程跨栏往返，最终构建/回归与原生 smoke 待完成。

0.30 CI run 39080529607 三平台全部成功，确认 Windows IO 与 macOS Option-Z 修复；0.31 macOS/Linux 已成功，Windows 等结果。CI 不代替 macOS/Linux GUI/IME 实机验证。完整多终端、终端关闭历史、拖放与其他跨类型标签继续迁移。

首轮 Windows 原生 smoke 全项 PASS，含新增 terminal_locked_column_live_move：实际演示进程运行中移到锁栏、下一轮界面更新后返回面板，VT/generation/running 不变，现有自动 diff/hunk/回退闭环通过。随后混合标签测试复现后台脏文档确认被终端遮挡、取消后焦点丢失；已把确认置于终端视图之前，并恢复当前标签焦点，原生 VT 输入回归通过（14.544 秒）。将在最终快照重跑完整回归与 smoke。

最终完整应用冻结 SHA-256 为 809c5e608bbbb2c8bd3a06a49e91446eea4f7c1bbd5b3555e06c7c8ff103365a；全模块 tagged vet 通过，新增后台脏关闭确认可见、取消恢复 VT 输入及原面板/分栏回归 14.544 秒通过。三平台完整分发：Windows x64 19,524,196 字节、macOS arm64 18,020,246 字节、Linux x64 19,199,507 字节（后两项交叉构建），仍低于 21 MB。代码/终端并排截图由最终快照的实际 VT/内存连接测试生成并已查看。0.31 CI run 39080930534 三平台全部成功。最终原生 smoke 和完整应用结果待补记。

最终 809c5e60 快照 Windows 原生 smoke 全项 PASS（build/0.32/native-smoke-final.json），新增实际进程 terminal_locked_column_live_move 为 true，并保留真实响铃、自动 diff、hunk、组回退/恢复、编辑保存/undo、Markdown/SVG/Vim。只探测已安装 CLI 的 --version，没有付费请求。最终完整应用回归正在运行。

最终 809c5e60 冻结快照在实际 Ghostty 库环境下完整应用回归全部 PASS（build/0.32/app-tests.log），包括新增终端栏/混合关闭焦点、现有会话、SSH、自动 diff、hunk/回退、预览、共享分栏与键绑定。最终原生 smoke 全项 PASS，三平台分发已完成；此批不重复未修改的完整工作区长测。继续下一批多终端迁移，不发起逐版本验收。
