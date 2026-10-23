# Windows原生资源观察

更新：2026-10-23。本批使用普通分发中实际解压的MANA.exe，在登录的Windows桌面运行。仅增加本地诊断工具，没有修改编辑器、会话格式或回滚逻辑。它补充[重复使用验证](windows-use-validation.md)，不代替多日真实项目使用。

后续[内存来源定位](windows-memory-origin.md)已经找到外部刷新历史的整文复制保留路径，并记录共享文本优化与更长队列；本页保留原候选、原数据及当时未定位的边界，不把旧结果改写为优化后验证。

## 方法和范围

`scripts/native/resourcefixture`创建全新测试目录：源Git仓库预留未提交私有笔记，另建两个真实隔离会话。窗口预打开同一会话的8个固定大小文件；预热后约每两秒对其中一个文件进行外部原子保存，再通过真实CLI将文件转发到同一窗口。结束负载后停止写入，继续观察。没有调用模型、强制GC或为每次写入重启应用。

`scripts/test-windows-resources.ps1`要求PowerShell 7、独立期望程序散列和新输出目录；子进程APPDATA/LOCALAPPDATA、会话状态均隔离。每两秒记录主进程private bytes、working set、句柄、线程、GDI/USER对象及累计CPU时间。开始和负载结束使用既有MTA UI Automation观察器确认窗口中出现指定正文；仅有窗口句柄不算文件可读。正常关闭必须exit 0，自有Windows Job中的进程数归零。CLI转发/观察器分别等待退出，统计不含其独立内存。

结束后运行fixture的`check`：源/未操作会话的正文、HEAD和原始index散列保持，活动会话HEAD和index也保持。`summary.json`中的`sourceAndPeerVerified`初始为false，只有独立检查成功才写true。汇总脚本`report-windows-resources.ps1`拒绝没有完整结束/保护检查/进程清理证明的报告，输出各阶段min/median/max及首尾30秒窗口中位数，不内置“无泄漏”阈值。

## 分开的运行记录

- **试跑**：`build/windows-resources-20261023`，365.872秒，95转发/87写入/177采样，正文和源/其他会话检查通过。该版只隔离会话状态，遗漏SDK使用的APPDATA/LOCALAPPDATA隔离，因此只保留为工具校准，不能作为最终隔离长测；未擅自删除可能的用户缓存。
- **直接截断写入的中断队列**：`build/windows-resources-long-20261023`，约241秒时Windows拒绝写入“使用用户映射区域打开”的文件。写入器异常使负载中断，没有完整summary，不记稳定性通过，也不认定是编辑器崩溃或已查明映射来源。清理后源/其他会话及活动会话HEAD/index检查通过，原始采样与错误保留。
- **原子保存队列**：`build/windows-resources-atomic-20261023`，预热60秒、负载900秒、静置180秒，实际1146.530秒。432次保存、440次CLI转发、552个样本；本次无需写入重试。开始/结束正文证明、正常exit 0、自有Job进程归零及源/其他会话正文和全部会话HEAD/index保护检查通过。不能把三个队列拼接为同一次运行。

队列使用的脚本快照分别保存在`.tools/windows-resource-validation-20261023`的`pilot-script.ps1`、`interrupted-script.ps1`、`atomic-cohort-script.ps1`。当前工具进一步覆盖Windows替换文件时返回AccessDenied的锁定情形；它与已完成队列的快照有这一差异，锁定重试由独立控制试验验证，不能称该分支已经过同一长测。

## 完整原子保存队列结果

MB为十进制；首尾值取各阶段最前/最后30秒窗口中位数，不是单个最小/最大样本。

| 阶段 | 样本 | private bytes中位MB | 首窗口→尾窗口MB | working set中位MB | 句柄min/median/max | CPU平均，单核心100% |
| --- | ---: | ---: | ---: | ---: | --- | ---: |
| 预热 | 30 | 120.099 | 119.992→120.480 | 87.575 | 916/918/924 | 1.04% |
| 保存/转发负载 | 432 | 126.556 | 121.164→130.306 | 95.306 | 922/942/957 | 17.37% |
| 停止负载后静置 | 90 | 131.363 | 130.187→131.035 | 100.364 | 941/941/949 | 1.03% |

负载期线程88–91、GDI47–48、USER48–54；静置尾窗口句柄941/线程89/GDI47/USER49与该阶段首窗口一致。CPU按首尾累计时间之差除以采样时长计算，不含两个样本之外的边缘时段，不是整机占用率。

**内存保留仍需调查**：负载首尾窗口约增加9.142MB，静置期间首尾窗口仍增加0.848MB，没有回到预热基线；这次数据不能区分Go/native缓存保留和持续增长问题。句柄末段平稳、窗口可响应与退出清理通过也不能冲销这个现象。后续需要更长同负载队列及对应内存归属证据，再决定是否优化；不据此宣布长期稳定性或Mayoi资源对齐。

完整数据：`summary.json`、`samples.jsonl`、`samples.json`、`initial-editor.json`、`final-editor.json`、`resource-report.json`。独立fixture检查及工具控制日志位于`.tools/windows-resource-validation-20261023`。汇总拒绝缺失完整summary、未做保护检查及自有进程未清空的三类输入；未将失败队列生成成成功报告。

## 故障控制与复用回归

原子写入使用私有临时文件后替换，仅对指定Windows锁定错误做最多10次/100毫秒间隔重试，记录每次错误；到期失败，清除自己的临时文件。实际文件锁控制试验：短暂锁定后3次重试成功；持续锁定明确失败，原目标保持，私有临时文件清理。最初只捕获IOException没有覆盖AccessDenied，失败记录保留，修正后独立控制通过。创建fixture时已有目录也实际拒绝，哨兵文件保持。

另外在独立夹具中分别人为改动源文件、另一会话文件、活动会话原始index，三个检查均实际拒绝；还原自建夹具后检查通过。不仅依赖未改文件时的成功分支。

复用现有`TestCloseDuringDeferredPTYStartWaitsForRealProcessExit`真实ConPTY用例运行10次，10PASS/0SKIP/0FAIL，23.621秒；确认延迟启动期间关闭终端仍等到实际子进程退出。不是10种不同功能，也不是终端连续输出的内存曲线。

根`go vet -tags mana_bundled ./...`通过，fixture工具Go编译检查通过（没有专属Go单测，不称其用例通过）。已有完整434项应用回归不在本轮重跑；其1,313个非测试运行时文件散列与本轮一致。程序SHA256：`4FF49775967B94B9C92C2C306693905A3B400157EF2615610713AA7ABCFD63D8`。没有新增上游导入，现有Mayoi/MyGo版权及MIT来源记录保持。

## 复现入口

使用仓库固定Go工具链和已有原生分发；先编译`./scripts/native/WindowsReadinessProbe.cs`为MTA观察器（需要.NET Framework的UIAutomationClient、UIAutomationTypes、WindowsBase、System.Web.Extensions引用）。命令示例中的目录必须全新，示例不是要求用户现在执行：

```powershell
go run ./scripts/native/resourcefixture create build/resource-fixture-new/fixture.json
./scripts/test-windows-resources.ps1 `
  -Executable 'build/windows-use-validated-package-20261023/MANA Code/MANA.exe' `
  -ExpectedSHA256 4FF49775967B94B9C92C2C306693905A3B400157EF2615610713AA7ABCFD63D8 `
  -Fixture build/resource-fixture-new/fixture.json `
  -ReadinessProbe .tools/native-mta-cohort-20261023/UiaProbe.exe `
  -OutputRoot build/resource-observation-new `
  -WarmSeconds 60 -WorkSeconds 900 -SettleSeconds 180
go run ./scripts/native/resourcefixture check build/resource-fixture-new/fixture.json
if ($LASTEXITCODE -ne 0) { throw 'Fixture protection check failed' }
$path = 'build/resource-observation-new/summary.json'
$summary = Get-Content -LiteralPath $path -Raw | ConvertFrom-Json
$summary.sourceAndPeerVerified = $true
$summary | ConvertTo-Json | Set-Content -LiteralPath $path -Encoding utf8
./scripts/report-windows-resources.ps1 -ReportDirectory build/resource-observation-new
```

其他程序候选必须提供对应独立期望散列。任何命令失败都应保留原始报告并停止汇总，不人工补写完成字段。工具只终止自己创建的进程，不按名称扫描或关闭用户应用。

## 尚未覆盖

这里观察的是固定8文件、本机原生编辑器和会话监听场景。持续终端输出/多agent并行、GPU分配、多日真实仓库、休眠唤醒、外部SSH和不同硬件尚不能由这批结果推断。资源增加可能包含正常Go/native缓存；窗口响应、正常退出或末段平稳也不能单独证明没有泄漏。当前无需新增Mac操作或公开渠道信息；正式发布门槛继续见[发布清单](release-readiness.md)。
