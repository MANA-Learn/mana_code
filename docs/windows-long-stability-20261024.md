# Windows终端负载与较长静置（2026-10-24）

## 冻结输入与范围

本轮为Windows实际原生窗口、Ghostty/ConPTY诊断程序，冻结在面板翻译修改之前。SHA-256 `9a783451e6eb270f9fda4c5d803ceb4c3e83beb2537195929942773e1692dbff`，与本次面板最终分发不是同一程序。源码种子只读复制到私有夹具，不随持续开发变化；原项目源文件、源/兄弟worktree HEAD/index/全部文件和活动副本在结束后检查。未请求付费模型、未修改电源策略、未强制GC。

程序运行2232.175秒（37.203分钟），60秒预热、900秒终端输出、600秒输出后静置、60次会话关闭重开、600秒最终静置。完成887800行，终端最终文本102557字节，最旧行按scrollback预算淘汰。8次CLI转发、1023份OS/GPU样本、224份Go样本。运行中并行开发/测试，因此CPU耗时不是独立性能A/B。

## 观测结果

下表OS/GPU首尾为各阶段最初/最后30秒窗口中位，Go堆为独立10秒采样首尾，不当作同步原子快照。十进制MB。

| 阶段 | private bytes | 句柄 | Go HeapAlloc | 自然GC次数 | goroutine |
| --- | --- | --- | --- | --- | --- |
| 输出后静置 | 206.901 → 158.908 MB | 1097 → 1095 | 86.350 → 20.851 MB | 162 → 171 | 17–18 |
| 60轮关闭重开后静置 | 170.291 → 144.912 MB | 1037 → 1041 | 37.816 → 15.940 MB | 202 → 206 | 15 |

最终静置GPU Dedicated中位20.132MB，Shared首尾3.273→0.274MB。工作线程首尾90→90、GDI52→52，USER63→64。自有进程组正常归零，GPU本PID实例消失；源/兄弟HEAD/index/files及活动正文保持，诊断scenario和外部检查均PASS。

负载中的私有内存最高约214.692MB，结束后自然回落。这次未再现静置阶段持续单向增长，支持将该负载下的部分保留解释为可回收内存；不能把private bytes全部归因Go堆，也不能把最终窗口与预热作完全相同界面比较。没有据此增加强制GC、删除撤销历史或减弱会话保护。

## 保留的限制与复现

这是有界37分钟、单设备、项目源码副本与合成终端输出；不是多日用户工作流、外部SSH或物理休眠/驱动复位验证，也不证明零泄漏。此前regular-save队列的约9.56MB保留仍保持原范围，见[上一轮记录](windows-project-memory-20261024.md)。新面板的固定词典与状态缓存另有零分配/有界结构测试，不能冒充本次二进制长测。

沿用`scripts/test-windows-resources.ps1`：ProfileGoMemory、ProfileGpuMemory、TerminalLifecycle，WarmSeconds60、WorkSeconds900、SettleSeconds600、SessionCycles60。诊断程序带mana_resource_profile构建，helper为scripts/native/terminaloutput；fixture工具只复制cmd/internal Go种子。ReadinessProbe及ExpectedSHA256按该冻结程序填写。

本地原始证据位于`build/windows-long-panel-baseline-20261024`，包括summary/resource-report/go-memory-report/gpu-report、原始样本、heap/goroutine快照与scenario输出；生成工具记录在`.tools/panel-i18n-20261024`。这些日志/构件不入Git，文档保留结论和指纹。

## 最终日语构件补验（独立短队列）

普通production模式未签名程序SHA `574fc5ebb11b068c2cabfb5b4d8ca7006a2d311e9c63ee449b073e98585eaf81`，与本轮五语原生smoke相同。使用新的532文件只读源码种子副本，显式language=ja，实际UIA读到「ワークスペースのヘッダー」「セッション」「変更」「差分を更新」「一括復元をプレビュー」及原样的活动会话名/路径/源正文marker。

397.267秒，预热30秒、保存120秒、静置240秒；53次原子保存、61次转发、177个OS/GPU样本、无writer重试。源/兄弟HEAD/index/files与原种子散列保持，正常退出job0、GPU实例消失，完整PASS。此队列不含终端持续输出/会话循环，不冒充上方37分钟。

静置private首尾161.960→162.001MB（+0.041MB）、句柄1038→1046；Dedicated20.136MB、Shared1.360MB保持平台。相对预热153.965MB仍保留约8.04MB，不能据平台或退出释放声称保留全部解决。此普通程序没有Go堆诊断，尚不能将保留归因词典、文本历史或原生对象；继续保持多日/更长regular-save跟踪项。未增加强制GC或削弱撤销/会话保护。

原始证据`build/windows-panels-ja-resources-20261024`，与基线分开；外部report脚本要求completed/保护/exit0后才生成统计。初始化试跑分别因fixture父目录已存在与旧模板路径不存在拒绝，未启动应用，不计入本次397秒；使用全新父目录和实际smoke设置模板后执行，原目录保留。

基线heap的独立pprof读回也已完成：最终inuse采样可见slices.Grow、scene atlas、GPU Builder、glyph和terminal shape等保留；相对预热，fsnotify watch buffer采样约减少4.8MiB，与关闭生命周期/界面不同相容。此为概率采样、GC代次可能滞后，不能把单个平面符号直接归因所有private bytes，也没有用它解释后面的普通日语构件约8MB保留。原始top/diff保留在`.tools/panel-i18n-20261024/long-final-*.txt`。

## 同源码日语Go诊断补验

固定暂存树`6f1fe4332a5ccb0b3af80b24ad2d4618be71620d`导出的源码，单独带mana_resource_profile构建，SHA `a407128d72a282088294b2ec51a5e47b6b95a3c757f5d1b6a4093fa2245d9ff1`。与普通程序分开，不称其heap就是普通进程的原始heap。

750.549秒（12.509分钟），60秒预热/180秒保存/480秒静置及观测开销；79保存、87转发、326 OS/GPU与76 Go样本。532文件私有种子、源/兄弟HEAD/index/files及退出job0/GPU消失通过，forcedGC0。实际UIA日语面板及原始源正文marker均可读，没有付费模型请求。

静置private首尾164.221→162.791MB、句柄1015→1016；Dedicated20.136MB平台，Shared1.360→1.229MB。预热与最后HeapAlloc27.369→27.381MB，goroutine均16，静置自然GC58→64。Sys−HeapReleased的Go管理未归还估算：预热中位53.938MB、静置中位60.451MB，相差约6.513MB；进程相对预热末窗口保留约7.737MB。两个统计时钟/窗口不同，估算不是精确native归因，不能机械用差额解释所有保留。

独立inuse pprof差分的主要正采样约1.06MiB来自os.init.func1，负采样可见字节切片、sync.Pool及nativeMenu闭包；未见新标签/路径缓存持续单向增长。采样并不等同对象清单，不能据它证明没有原生泄漏。当前证据更偏向一部分运行时容量保留，未复现活对象/线程持续增长；因此不加主动GC或缩减功能，以多日/更长真实项目跟踪为下一步。

证据在`build/windows-panels-ja-profile-20261024`与`.tools/panel-i18n-20261024/final-ja-profile-*`，只提交摘要。它与上方普通397秒、翻译前37分钟队列各自保留源码/散列/条件，不合并成同一队列。
