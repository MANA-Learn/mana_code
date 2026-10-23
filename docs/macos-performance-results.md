# Intel Mac 实测性能结果（2026-10-23）

用户返回上一轮预编译包的最终汇总与coverage PASS：16入口/21场景/252样本，4线程预算。报告目录 `/private/var/folders/v9/djcvb6692pq81ndbdyzfvlt80000gn/T/mana-mac-performance.2CR57XQ3`。本地记录来自用户输出，没有取得252个原始样本、environment.txt或CPU profile；表内数字仅有0.001ms精度，因此变化百分比为近似值，不与Windows的16线程数据直接横向比较。

| 场景 | Mayoi中位 ms | MANA中位 ms | MANA变化约 |
| --- | ---: | ---: | ---: |
| Fuzzy100k/compidx | 6.598 | 6.896 | +4.5% |
| Fuzzy100k/mod12widget | 3.525 | 3.844 | +9.0% |
| Fuzzy100k/w | 3.763 | 4.225 | +12.3% |
| Fuzzy100k/widg | 4.724 | 5.299 | +12.2% |
| IdleFrame | 1.000 | 0.900 | -10.0% |
| IdleFrameTabs/1 | 0.523 | 0.506 | -3.3% |
| IdleFrameTabs/10 | 0.694 | 0.694 | 0.0% |
| IdleFrameTabs/30 | 0.831 | 0.887 | +6.7% |
| LinesLargeFewEdits | 0.602 | 0.538 | -10.6% |
| ProjectSwitch | 3.143 | 3.952 | +25.7% |
| RailFrame | 0.505 | 0.232 | -54.1% |
| RelexTyping | 1.901 | 1.850 | -2.7% |
| ReviewLayout | 1.099 | 1.074 | -2.3% |
| ReviewScrollFrame | 9.259 | 8.951 | -3.3% |
| ScmIdleFrame | 0.857 | 0.893 | +4.2% |
| ScmScrollFrame | 9.073 | 10.241 | +12.9% |
| ScmStatusFrame | 0.868 | 2.416 | +178.3% |
| ScrollFrame | 3.604 | 3.489 | -3.2% |
| TypeFrame | 3.662 | 3.854 | +5.2% |
| WrapScrollFrame | 3.658 | 3.177 | -13.1% |
| WrapTypeFrame | 3.623 | 3.425 | -5.5% |

SCM状态帧是首要差距：2.416对0.868ms（约2.78倍），MANA范围2.216–3.436ms，Mayoi0.797–0.916ms，无重叠。项目切换约+25.7%、SCM滚动约+12.9%、四个模糊查询约+4.5%至+12.3%也需跟进。行diff、项目栏、部分编辑与审阅场景较低，不能抵消较慢场景或认定全性能达标。

功能实机PASS及本轮benchmark coverage PASS均保留；性能等价未通过。当前排查自动diff完成读取后的模型重建：候选只在完整输入不变且文件已加载时复用模型，实际读取、statusRead/diskEpoch、慢读完成节奏、过期结果与原保护必须保持。候选尚未接入，也尚不能认定已解释Mac根因；不复用此前被拒绝的惰性epoch方案。

不需要用户重复运行全部21场景。候选先在Windows的隔离overlay做相同预算的定向对照、相关测试和vet；如需Mac，再提供集中且更小的定向包。旧包、旧原始记录与失败保留；不提交或推送GitHub。
