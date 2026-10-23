# Windows GPU 与休眠恢复验证

更新：2026-10-24。此页严格区分三件事：本应用 GPU 资源计数、隔离原生恢复注入、真实系统休眠/唤醒。只有各自证据完整才标为通过。

## 工具与来源

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`、MyGo `f58e5a0d8ba9` 与原 Ghostty 库不变。本批没有新上游源文件导入。复用固定 MyGo `internal/e2e/e2e_test.go` 中 `TestVibrancyWindowControls`、已有 `TestLoseComposition`/`TestComposed` 和 power 消息分发；MANA 自有 MIT 诊断适配记录在 UPSTREAM 与 vendor MANA_PATCHES。

`mana_resource_profile` 构建额外创建两个属于本测试进程的透明 Mica 窗口，交替走局部组合失败与已注册的 removed-event 通知路径。逐轮等待旧 composition 被真正替换且新窗口重新 composed；不是仅看到旧对象仍可绘制就通过。只向本应用隐藏窗口发送 suspend/resume 消息，等待实际订阅回调，不向整机广播、不重置物理显卡驱动、不修改电源策略。

恢复期间验证未保存正文、同代次真实终端及会话监听器保持；随后真实写入/删除私有活动会话文件，等待自动 diff 观察到变化，未显式刷新。诊断自己的草稿通过原有 Undo 恢复，验证正文和保存版本都恢复后才写成功证据；不保存测试草稿，不清除产品 Dirty 标记来掩盖失败。

普通产品构建重新使用完全相同的生产参数，SHA-256 与上一批一致：`5AFAC2B5F9CE08B396A63242BDE5FA8451F41167EF2D2078DF9B102D908575E2`。诊断 Go 文件及 SDK hook 不进入普通发行构建；本批没有更改会话数据格式、回滚范围或功能实现。

## GPU 观察范围

`test-windows-resources.ps1 -ProfileGpuMemory` 查询系统 `Win32_PerfFormattedData_GPUPerformanceCounters_GPUProcessMemory`，严格匹配本次 PID，按不同 adapter instance 汇总。保存 DedicatedUsage、SharedUsage、TotalCommitted、LocalUsage、NonLocalUsage 及查询耗时。缺计数器/字段、重复 adapter、混入其他 PID 均不能解释为零。

这些指标有重叠，不能相加为整机内存，也不包含 DWM 或其他应用。该系统 formatted instance 的 Timestamp_Sys100NS 为 null，因此没有声称它证明每次 GPU 刷新时间。长测是资源观察，包含查询、辅助窗口、Go 采样及其他并行控制开销，不作为新帧延迟或 Mayoi A/B 性能结果。

只有完整阶段、正常退出、拥有进程组自然归零、源/兄弟保护通过，才允许 GPU 汇总通过。退出后另查询相同 PID，实际无实例或 Dedicated/Shared/Committed 都为零才结束。汇总器的合成正/反控制单列，不冒充实际 GPU 负载测试。

## 原始失败保留

- `build/gpu-resume-pilot-20261023`：未等待异步 power subscription，恢复试跑失败。改为等 PowerWatching 后注入；夹具保护独立通过。
- `build/gpu-resume-native-v2-20261023`：四次恢复及自动 diff 完成，但诊断清理用 SetText 恢复原文，留下正常的 Dirty 状态，后续循环拒绝。整组没有成功 summary，保持失败；源/兄弟和活动原文保护独立通过。改为诊断自己的 Undo，不修改产品保存语义。
- 默认沙箱的保存回归遇到临时目录 rename Access denied；原记录保留，真实主机同一测试的结果另记，不能直接改写原失败。

## 实际休眠的独立流程

本机 `powercfg /a` 仅支持 S0 modern standby；S1/S2/S3 不可用、休眠未启用，当前 AC/DC 唤醒计时器均关闭。自动恢复不可靠，因此未执行自动整机睡眠，未开启休眠或改全局策略。

`scripts/test-windows-sleep.ps1` 使用全新隔离夹具、同一原生输出/关闭重开场景和 GPU/Go 采样，关闭驱动自身的防睡眠请求。收到 OUTPUT ACTIVE 后，由操作者选择 Windows 睡眠并手动唤醒。完成后从实际 System 日志查询 Kernel-Power 事件，要求输出阶段内存在有序 `506→507`（modern standby）或 `42→107`（system sleep）。事件 ID 来自本机已安装 provider manifest。保存事件 XML、RecordId、时刻及测试结果；没有真实事件对必须拒绝，不用模拟 power 消息、锁屏或显示器熄灭替代。

这一实际流程验证睡眠前后原生窗口/终端输出、后续会话循环及保护检查；不扩大为显卡物理重置、任意远程网络恢复或崩溃后未保存正文恢复。2026-10-24 已取得用户真实 S0 正向结果并核对本地报告，具体见下文；Mac 本轮不需要配合。

## 完整反向控制与配合入口

`build/gpu-resume-no-sleep-control-20261023` 完成 392.290 秒、30 次会话循环、178 个 OS/GPU 样本，真实终端输出、最终正文可读、正常退出及源/兄弟/活动正文保护通过；GPU 退出后无本 PID 实例。由于没有实际睡眠，`sleep-report.json` 正确为 passed=false，控制器的独立 no-sleep-control-result.json 为通过。这两种 passed 含义不能混淆：证明检查器拒绝假阳性，没有证明实际休眠成功。此队列与恢复长队列有重叠，不作速度 A/B。

`scripts/test-resource-reporters.ps1` 的 19 项合成控制包括正确/错误事件对、缺resume/空事件/错误provider/越界/反序/模式不匹配，以及缺GPU计数器、PID混入、重复adapter、缺字段、错合计、缺阶段、退出仍计费、错退出PID和误标真实睡眠。原始控制输出保存于 `.tools/gpu-resume-20261023/reporter-controls-final`。这些为工具测试，不计入产品功能用例数。

本地完整检查包位于 `build/windows-sleep-validation-20261023`，附 SHA-256 清单、原生库、输出器、隔离夹具工具、只读 UIA 观察器及许可。使用 PowerShell 7 在该目录执行 `pwsh -NoProfile -File ./test-sleep.ps1`；等 OUTPUT ACTIVE 后选择 Windows 睡眠，约30秒后手动唤醒，等待结束。每次创建新的 runs 子目录。不要在其他测试队列运行时执行；不要将诊断包体积混入普通产品预算。可稍后操作，无需现在验收产品或重测 Mac。

## 完整 GPU/恢复队列结论

`build/gpu-resume-long-v3-20261023` 完整通过，1031.719秒（17.195分钟）：60秒预热、300秒输出、两段各300秒静置、60次会话关闭重开和8次局部composition/power恢复。输出296100行，退出保留93613字节且首行被正常淘汰。472 OS/GPU样本、104 Go样本、强制GC0；草稿保留及诊断Undo、同代次真实终端、恢复后自动diff、最终正文与源/兄弟/活动正文/HEAD/index保护通过。正常应用退出后6.8832ms的首个job观察已归零，GPU后续查询无本PID实例。此数值是观察，不承诺其他机器固定退出耗时。

诊断程序SHA-256 `7AA9D5343CACF59DA8CB6A8440C6FCEC0EE4127D7F3FC920CDB713982BF922A1`；Ghostty `53E8E2DD979702E8F2C48107AF19BE5A76EFC2E88EB7CF1097218E899665DA41`；输出器 `531F4FD68EC6BD763EFBF74F027ECBFBF50BB7F51E3D783775D44F0CEA671A83`。运行期间冻结的1274项Go/模块/脚本/观察器输入保持，普通程序逐字相同且原生smoke再通过。root普通/诊断vet、Linux诊断交叉构建通过；相关editor4项与application3项各三轮零失败/跳过。新工具19项控制不拼入产品全量434项，也不声称本批重跑全量或Mac实机。

十进制MB；GPU指标分别列出，不相加：

| 阶段 | 样本 | Dedicated中位 | Shared中位 | Committed中位 | private首→尾 |
| --- | ---: | ---: | ---: | ---: | ---: |
| warm | 30 | 20.136 | 2.523 | 23.351 | 126.358→126.759 |
| output | 143 | 32.489 | 3.891 | 38.961 | 180.732→208.884 |
| output-idle | 142 | 32.481 | 2.454 | 39.657 | 204.157→150.712 |
| cycles | 14 | 32.481 | 3.600 | 39.576 | 153.944→153.944 |
| final-idle | 143 | 32.481 | 3.600 | 39.576 | 155.687→148.830 |

恢复短时Dedicated峰值63.332MB；进入首次静置后Dedicated始终32.481MB，未随60轮会话持续上升。最终Shared首尾窗口3.600→0.549MB，goroutine范围16，句柄首尾中位1171→1171，线程139–141。相较预热线程93–97、句柄约944和private约127MB，仍存在保留；本次额外创建了Mica组合设备和窗口，末段活动会话也已关闭，不能称同界面、零泄漏、全部增长根因已解决或Mayoi性能对齐。不通过缩小终端历史/撤销历史、主动GC或强制清理来通过。

已完成的结论仅限本批有界资源、局部恢复和退出观察。该2026-10-23队列没有真实S0正向结果；2026-10-24后续用户实测已另列通过。多日真实项目、外部SSH长期网络及物理驱动重置仍没有本批设备证明。原较长队列、失败试跑和本次负面休眠控制分别保留，不拼接为更长驻留测试。

## 2026-10-24 用户实际 S0 休眠/唤醒通过

用户运行原检查包后，报告保留于 `build/windows-sleep-validation-20261023/runs/20261024-012649-7eec78/report`，未覆盖或重写原始结果。已本地重新校验真实System事件及原生完整证据，并将报告逐文件SHA-256留在 `.tools/sleep-real-20261024/verified.json`。

- 实际时间为日本时间2026-10-24 01:27:56.047进入、01:28:54.975恢复，约58.928秒；Kernel-Power 506→507，RecordId 700499→700503，均位于实际输出阶段。XML中的BootId=518、ScenarioInstanceIdV2=22匹配，SleepEntered=true。
- 全流程392.163秒，真实终端输出148100行、退出正文96193字节且首行正常淘汰、30次会话循环和最终正文可读通过；136个OS/GPU样本。源/兄弟/活动正文与HEAD/index保护通过。
- 应用正常退出后，首个job观察尚有Git/conhost，129.9571ms时自然归零；GPU本PID实例消失。未靠强制终止取得通过。
- `recoveryCycles=0`，本轮没有注入模拟power/组合失败；程序SHA-256仍为7AA9D5343CACF59DA8CB6A8440C6FCEC0EE4127D7F3FC920CDB713982BF922A1。既有无实际睡眠反向结果和两次试跑失败保留不变。

本项可结为“本机一次真实S0进入/退出及后续原生工作流验证通过”。事件DRIPS驻留为0，不能解释为深度省电驻留或S3验证。真实睡眠队列没有额外文件变化注入，不将它单独说成睡醒后的自动diff新增文件实测；自动diff外部变化证据仍来自前述局部恢复队列和普通原生smoke。也不扩展到多日使用、外部SSH网络恢复、未保存正文崩溃恢复或物理显卡重置。

无需重复本项或立即安排Mac测试。下一步继续Windows真实项目持续使用、最终候选一致性与分发收尾；不推送GitHub。
