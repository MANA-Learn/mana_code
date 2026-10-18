# 0.36 关闭文件夹与项目验证

改编 Mayoi 固定基线 app.go/columns.go/session.go/projects.go，完整来源见 UPSTREAM.md。单窗口关闭范围按逻辑项目与会话目录确定，不根据路径前缀推断会话所有权。关闭前保存布局和可选关闭状态，后台任务通过 generation 失效；会话存储与磁盘 worktree/checkpoint 保留。

定向测试已覆盖 Keep open、Save and close、Discard、外部修改保存冲突、坏状态拒绝覆盖、布局重开、关闭项目不被 Store 会话复活、显式 --repo、独立 worktree 项目的缓冲/shell 保留、兄弟会话继续运行、关闭 VT 真实退出前的目录/父目录保护、过期 diff 结果丢弃、显式选择重启监控，以及本地 OpenSSH 夹具中关闭会话保留共享主机与源目录脏缓冲。Windows 定向回归通过。

0.35 CI run 39106762321：Linux 通过；macOS 和 Windows 均在 TestStandaloneShellProcessesStaySeparateAndBlockIndex 检查退出守卫时失败，原因是仅等待第一个 shell 的 Done。测试已改为等待两者真实退出，产品保护保持不变。Mac/Linux 主机自动测试不代表物理 GUI、剪贴板或 IME 验证，仍需真实设备验证。

首次冻结应用测试二进制 f47b2bab25f4e7ae7022f0f8ff78a57d304056f067247367d3345566c6a501bc 完整回归 PASS，settings 包 PASS、仓库 tagged go vet PASS。随后补闭合远程会话的断线提醒过滤、活动项目选择保存以及更清楚的 Keep open / Save and close / Discard and close 按钮；最终冻结 0200c7a5e40262359d2e0f5e78f06fafc90e595dffc103d93ccf16eb9b346161 重新完整回归 PASS（build/0.36/app-tests-final.log），tagged go vet ./... 再次 PASS。测试使用本地真实 shell、Ghostty VT 和环回 SSH，不调用付费模型。

最终分发体积包含程序、Ghostty 原生库、资源与完整许可：Windows x64 19,667,586 字节（19.668 MB），macOS arm64 18,142,980（18.143 MB），Linux x64 19,340,337（19.340 MB）。全部低于 21,000,000 字节迁移上限；后两项为交叉构建，不代表物理设备 UI/IME 运行验证。本批每帧仅新增关闭保存状态的常数检查；没有据此宣称完整 Mayoi 性能对齐，也没有重复未变更的编辑器帧基准。

Windows 原生 smoke 全项 PASS（build/0.36/native-smoke.json，约 51 秒）。新增 project_close_keeps_sessions：真实后台 shell 发铃、Next attention 定位后关闭该运行中项目，检查文件工作区释放、shell 关闭、项目栏项移除、关闭状态保存、磁盘 worktree 保留，原 x/y 会话监控继续存在。全部原提醒、主题保留 VT、shell/栏移动与关闭重开、自动 diff、hunk 和回滚/undo 闭环仍通过。CLI 仅 codex --version；未调用模型。未运行并行重负载，首次 smoke 即通过。

提交 9f5114d1f73a97fd3a57a7f854c236be0aed02ab 的 CI run [39108487714](https://github.com/MANA-Learn/mana_code/actions/runs/39108487714) 三平台全部成功：macOS job 117619370463、Windows 117619370628、Linux 117619370643。包含各自主机构建、预算检查、Go 全包测试/vet、MyGo 终端包测试。此为平台 CI 运行验证，仍不代替物理 Mac GUI、剪贴板和 IME 检查。
