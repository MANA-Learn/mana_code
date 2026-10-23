# Intel Mac 固定基准对照

2026-10-23 用户Intel Mac完整基准已返回coverage PASS（16入口/21场景/252样本），不再属于待运行。SCM状态帧中位2.416对Mayoi0.868ms，约2.78倍且范围无重叠；项目切换/SCM滚动及部分查询也有差距，性能等价未通过。仅收到最终三位小数汇总，原始样本/环境/profile未取得，详见docs/macos-performance-results.md；Windows结果不外推到Mac。

Windows 当前源码的完整对照已完成，见 [当前性能队列](performance-current-cohort.md)。Intel Mac 已通过普通 `.app` 启动、自动 smoke、实际签名更新/重启，以及用户确认的中文输入/保存撤销和菜单快捷键；本轮Mac完整汇总已收到，见macos-performance-results.md；下述命令仅供复现，不需重跑。

## 本地准备与范围

预编译固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 与当前 MANA 的八个 Intel Mach-O 测试程序：两边各有 highlight、linediff、workspace 与应用。沿用已有基准和参考侧退出清理适配；不修改原计时体、100k查询/行diff、2000文件/1999差异/200评论夹具。SDK保持 MyGo `f58e5a0d8ba9`，原MIT、Mayoi/SDK/Chroma/Ghostty及依赖许可完整随包。

新增 `scripts/test-macos-performance.sh` 调度这些预编译程序，不需要在 Mac 安装 Go。两边使用相同4线程预算、200ms/count3及Mayoi/MANA/MANA/Mayoi顺序，共16入口、21场景、252样本；每场景每产品必须恰好六个样本。使用系统临时仓库与隔离HOME/配置，无agent或付费模型请求。每个进程保留Go测试超时和原清理检查，出现失败/跳过/漏样本立即失败，不自动重跑。

脚本已通过 Git Bash 语法检查，并用明确标注的模拟程序验证：完整集合可接受，少两个样本被拒绝，包含额外滚动指标时仍正确解析。模拟环境只验证脚本调度/计数，不是Mac程序运行或真实性能证明。八个测试程序已交叉编译，确认Intel Mach-O；55个ZIP文件已逐字节和Unix执行位读回核对。

## 测试包

`build/mac-performance-validation-20261022-010058/MANA-Code-Intel-Mac-20261022-010058-Performance.zip`

ZIP为32,694,996字节，SHA256 `099395413D9F0AFDC6EA3C8CCD6FB202EC913F7AD24281ED067E581864CD2A92`。这是包含双产品多模块测试程序的集合，不能用其大小替代单份产品的约24.5MB完整安装体积。

把整个包复制到Intel Mac并解压，进入目录运行：

```sh
bash ./test-macos-performance.sh
```

保持接电，关闭其他构建/测试任务，勿同时运行smoke。预计约15–40分钟，取决于机器与磁盘；脚本持续输出，不必逐行观察。结束后返回最后的summary表、PASS或失败原文与报告目录。若系统阻止未签名测试程序运行，保留提示原文即可。

日志、环境、252个逐样本TSV、中位/范围TSV及最终文件校验保留在打印的系统临时目录。脚本只报告 `benchmark coverage PASS`，不自动判断性能等价。测量是算法与headless帧构建，不包含原生启动/文档就绪、GPU、物理输入或整体内存。Mac完整汇总已收到，原始样本/环境/profile未取得；新SCM调用栈诊断单独待验。
