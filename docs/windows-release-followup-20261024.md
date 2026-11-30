# Windows main交付补验（2026-10-24）

## 目的与冻结范围

沿用main `76577d350a2d3c240e6bbd359e8e597fcd5bd1e2` 的产品代码与五语言普通包，补齐最新源码的实际更新/重启、普通包的布局恢复和持续使用保护回归。测试设备为本机Windows x64，系统build 26300.9711；不是所有Windows版本的设备覆盖，也没有新增Mac/Linux实机结果。

普通包完整路径与SHA以[当前候选](windows-local-candidate.md)为准。普通程序SHA-256 `e6af8ab5bd68119f3b7878d49072457dcf77bbdbe4cd5f8a81444f32ed6132ea`，未签名、未配置公开feed/key，字节与已给用户的包保持；不因修订文档覆盖ZIP或要求重新下载。

唯一Go改动位于MANA自有、仅`windows && mana_update_e2e`启用的 `internal/updatetest/self_update_windows_test.go`：复用构件/CLI检查既有的`MANA_PACKAGE_TEST_SOURCE`变量，让更新测试显式读取本次候选资源，避免继续固定读取旧目录。未设置时兼容原目录；显式无效目录在启动前失败，不偷偷回退。没有更改更新引擎、编辑器、会话状态、回滚或GC策略，没有新上游导入，既有MIT与固定来源保持。

## 实际更新与重启

通过现有`TestActualMANASignedUpdateAndRelaunch`，20.05秒。使用最新普通分发的资源/许可和当前产品源码，独立重建0.42.0→0.42.1两个带`mana_update_smoke`的程序，临时测试Ed25519密钥与本机loopback feed，真实安装后重启。它不是普通未配置feed的ZIP已完成公网升级，也不会把用户当前测试包升级为0.42.1。

- 原生窗口、DirtyQuitBlocked、CancelKeptBuffer、SavedBeforeRelaunch、LockReleasedBeforeRelaunch全部为true，最终passed=true。
- PID 11008→29880，最终版本0.42.1；manifest请求1次、归档下载1次。
- 原驱动完成文档/会话及源/兄弟保护断言，旧进程正常退出、自有替换进程组归零，安装后程序散列与关键运行库/许可核对通过。
- 原生更新按钮使用原处理器驱动，不宣称本轮逐项物理鼠标点击或正式发布者签名。

原始证据为 `build/self-update-real-3362126589` 的report.json、complete.txt及保留程序/状态；测试命令输出在 `.tools/windows-release-followup-20261024-205802/update-test.log`。测试私钥不入源码或正式包，不生成生产密钥。

## 普通候选恢复与CLI

直接运行同一普通程序，使用独立state、APPDATA/LOCALAPPDATA，复用 `scripts/test-window-restore.ps1`：

| 场景 | 连续启动次数 | 结果 |
| --- | ---: | --- |
| 两个独立原生窗口与各自正文 | 2 | 均PASS，2窗口 |
| 同窗口项目标签布局 | 2 | 均PASS，1窗口 |
| 旧版State布局兼容 | 2 | 均PASS，2窗口 |

每次均验证两个项目保存的文本buffer及恢复状态；这是脚本驱动的原生恢复，不替代全部物理交互或崩溃时未落盘正文恢复。六次运行后的程序SHA保持。各次独立fixture位于普通候选根目录下的 `restore-window-*`，日志集中在上述`.tools`目录。

实际普通分发的构件3项顶层/8子用例、CLI完整10项均通过，无SKIP。覆盖完整ZIP读回、体积/许可、拒绝多余文件/状态/错误VT/过期元数据，以及真实解压程序的命令启动和隔离注册表PATH安装/卸载。未修改用户真实PATH，不把它作为所有系统安装体验的证明。

## 重复使用与保护

复用已有实现和测试，未为验证改变生产代码：

- `TestRepeatedSessionMonitorsFollowExternalSavesAndKeepSource` 三轮全部通过。每轮12个周期、24个监听器生命周期、24次外部原子保存和480次显式刷新；先观察真实文件事件，再发送刷新，不能以显式刷新掩盖丢事件。合计36周期、72次监听器生命周期、72次外部保存、1440请求；各轮都是新临时仓库，不能拼成一个长期常驻进程。
- 四项应用保护各三轮全部通过：项目关闭遇到保存冲突/坏状态保留buffer；关闭目录保留兄弟会话及终端退出前的进程保护；关闭会话的监听器只在显式重开时重建；跨窗口脏正文阻止回滚和文件操作。共12次顶层执行，提供真实Ghostty库，无SKIP。
- 根`go vet ./...`及显式更新标签的模块vet均通过。只改测试输入和说明，不重新运行未变化的完整799项队列；其原范围见[多语言记录](localization.md)。

应用4项×3共16.901秒，监听器3轮共70.056秒；这不是多日使用，也不提供新的进程内存曲线。原始 `repeated-workflow.log`、`package-cli.log`、`vet.log`、`vet-update.log` 与本轮目录一起保留。

证据审计首次因PowerShell Tee-Object在vet无输出时不创建日志而拒绝继续，未将缺日志视作PASS。改为显式文件重定向并保存退出码后，两项vet再次exit0，构件/CLI13次、重复回归15次、更新1次顶层PASS与6份实际恢复JSON逐项核对；最终118处文档链接检查通过。此为日志留存修正，不是Go vet或产品测试失败。

## 收尾判断与剩余工作

本机已补齐最新普通候选的交付一致性与最新源码更新链证据，候选索引不再把旧24.762MB快照标为最新。首次交付说明、源码来源、未签名策略、状态保留和公开渠道延期继续保持。

[30分钟静置队列](windows-main-idle-20261024.md)的9.400MB预热后保留继续按其原范围跟踪；本轮没有修复或排除全部内存保留，没有强制GC或缩减历史。日常多日项目、外部SSH网络、真实symlink权限及Mac集中阶段仍在[当前清单](remaining-work.md)，不以这批有界测试结项。公开渠道/正式身份既然由用户延期，不为本地测试包反复索要。

下一步用实际使用中可复现的保存、恢复、资源或交互问题驱动修正；保留已有数据保护。仅本地开发、检查和文档，无提交/推送、云Actions、付费模型请求或新Mac配合要求。
