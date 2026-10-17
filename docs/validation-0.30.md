# 0.30 重开关闭标签

日期：2026-10-18。固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，来源 reopen.go / app_test.go，MIT 见 UPSTREAM.md。

Ctrl/⌘ Shift T 恢复最后关闭的文本/图片、原栏/顺序、选区/滚动、预览和有效换行选择；工作区最多 30 条内存元数据，不缓存关闭正文。仍在其他栏的文件共享原缓冲和撤销，原栏消失则重新创建。脏关闭取消不记录，确认丢弃后只读取磁盘内容；删除不作为关闭操作记录。终端/diff 及持久化关闭历史继续迁移。

实际键盘测试发现最后一个标签关闭后没有原生文本焦点，普通 scope shortcut 不触发；重开命令改用全局 overlay shortcut，仍让位于自定义绑定。后台读取使用原路径/VFS 验证与 generation、原工作区/栏/标签检查，避免晚到结果抢焦点；新打开取消读取并保留旧描述。宏等待读取与自身重建栏，取消停止后续动作。

已通过首轮新回归（10.977 秒）：空编辑区快捷键、共享脏缓冲/Undo/SCM 保护、脏关闭取消/丢弃、缺失文件跳过、Markdown、图片、取消/显式打开、历史上限、Git 元数据拒绝。扩大回归、实际 SSH、静态检查、原生 smoke 与三平台构建继续进行。

扩大回归通过（43.411 秒含实际 OpenSSH 关闭/重开共享栏；更新后的宏异步等待及分栏/图片/锁栏回归 19.816 秒）。全模块 tagged vet 通过。冻结完整应用 SHA-256 为 df8cc0868129661b07dd7dfa959db876573882299ff437bc051274d732a7af96。三平台完整分发：Windows 19,484,687 字节、macOS arm64 17,969,681 字节、Linux x64 19,162,046 字节；后两项为交叉构建，均低于 21 MB 迁移上限。完整应用与原生 smoke 结果待补记。固定 Mayoi/冻结 MANA 的顺序帧基准见 docs/performance-frames-2026-10-18.md，不能替代完整性能或 GUI 验证。

旧冻结快照 df8cc0 的完整进程在先前回合结束时已终止，日志无结论；随后同快照完整重跑发现 TestReopenMacroWaitsForReadAndRecreatedColumn 在 Windows 原子替换时 Access is denied，其他应用测试通过。smoke 首次与全量回归并行时未在短演示进程退出前观察到 diff；单独运行 build/0.30/native-smoke-isolated.json 全项 PASS，保留两份记录。
确定性测试保持编辑器自己的读句柄打开，确认普通 os.Rename 即使 FILE_SHARE_DELETE 也拒绝替换。修复 VFS 本地读取共享删除，Windows 替换使用 FILE_RENAME_INFO 的 REPLACE_IF_EXISTS/POSIX_SEMANTICS；不支持此能力的文件系统/系统保留 os.Rename 回退。外部不兼容锁仍拒绝，旧正文不变；长 Unicode 路径验证通过。读取按实际读取字节数再次限制，不仅依据 Stat。完整快照将在修复后重新冻结。

原生 POSIX 替换尝试未通过最终集成：独立 smoke 在 undo rollback 恢复新文件时出现 partial rollback，另一次新路径初始化出现 invalid name。此方案已撤回，不能作为成功记录。最终改为 Windows 固定 64 个分片锁协调自有读取/标准原子写入/rename/remove；不改变 OS 文件替换语义，不绕过外部锁。确定性测试保持读句柄验证写入等待、读完后继续，单文件删除/恢复与长路径通过。macOS/Linux 不增加此锁。
0.29 CI run 39046504098 Windows/Linux 成功，macOS Alt+Z 未命中；0.30 补默认 Alt+Z 的 HandleKeyFirst 路由及 Option 字符不泄漏测试，且单栏始终注册路由。0.28 run 39045524944 三平台全部成功。

最终 Windows IO 协调 + Alt+Z 修复快照已独立冻结，SHA-256 b971fbef6f9b2bdfcfae16b3f2272a343eab63760c762c152f83cebefb0af22e。全模块 tagged vet、完整 VFS/editor、新 Option 字符/换行/重开宏测试通过。三平台新分发：Windows x64 19,500,558 字节、macOS arm64 18,002,848 字节、Linux x64 19,178,429 字节（后两项交叉构建），仍低于 21 MB 上限。新证据位于 build/0.30-verified-source/build/0.30；前面的 df8cc0 和原生 POSIX 尝试不是最终验证版本。

最终 b971fbef 快照完整应用测试全部 PASS（build/0.30-verified-source/build/0.30/app-tests-final.log），实际 Ghostty 库；完整 internal/workspace 测试 PASS，280.120 秒（workspace-tests-final.log），覆盖受 IO 协调影响的事务。最终原生 smoke 全项 PASS（native-smoke-coordinated.json），含双终端、实时 diff、hunk、组回退与恢复、编辑器/预览/共享分栏及原目录保护。提交前逐个核对暂存 Go 文件与已验证快照 blob 一致。
