# 本地阶段验证记录（未发布）

当前待办以[未完成清单](remaining-work.md)为准。本页保留方案或按批次的历史来源/验证，其中旧待完成不作为当前状态；不改写原失败或来源。

Mac SCM后续排查：相同输入读回跳过模型重建的隔离候选12项相关回归及根vet通过，但4线程12样本仅约-1.83%、范围重叠且分配略增，未接入。原产品源码与此前Mac程序保持。现复用原始MANA/固定Mayoi二进制，另带Go1.27.2 pprof及完整许可制作单场景CPU诊断包；43文件内容/执行位读回、脚本语法/模拟漏样本拒绝通过，Mac调用栈尚待运行。无新上游源码导入，不根据局部结果宣称修复Mac差距，详见docs/macos-scm-profile.md。

2026-10-23 用户Intel Mac完整基准已返回coverage PASS（16入口/21场景/252样本），不再属于待运行。SCM状态帧中位2.416对Mayoi0.868ms，约2.78倍且范围无重叠；项目切换/SCM滚动及部分查询也有差距，性能等价未通过。仅收到最终三位小数汇总，原始样本/环境/profile未取得，详见docs/macos-performance-results.md；Windows结果不外推到Mac。

下一项Mac配合为同版本性能对照，而非重复功能验收。预编译测试包含固定Mayoi/当前MANA八个Intel测试程序；脚本要求16入口/21场景/252样本，完整模拟集合通过、漏样本拒绝，55个ZIP文件内容/Unix权限读回通过。尚未在Mac执行，不宣称性能等价，原许可和既有基准清理适配保持。包与集中步骤见docs/macos-performance-validation.md；本地开发/测试，无提交、推送或Actions。

2026-10-22 当前源码完整性能队列完成：固定Mayoi16入口/21场景/252有效样本，精确计数、零失败/跳过/清理错误且源码保持。九编辑场景本批中位均较低；SCM状态帧+0.22%（范围重叠），高亮+11.34%、一个模糊查询+4.82%和SCM空闲+0.56%仍保留，不宣称全面等价或把不同批次拼成累计提速。无产品源码更改，无新上游导入，原MIT保持。新Mac脚本复用原基准的预编译程序，实际Mac性能待独立运行；详见docs/performance-current-cohort.md。

2026-10-22 Mac人工交互补验：用户明确确认两组通过：①正常.app中演示README的中文输入法组合/选词/取消、保存与撤销；②顶部菜单以及⌘P、⌘S、⌘⇧P作用于当前窗口。未安装Claude Code，截图附件粘贴未测；不要求为本次检查安装CLI。仅按这两组确认记录，不扩展为全部系统输入/剪贴板或所有菜单动作验证。

2026-10-22 Intel Mac实际自更新/重启通过：用户返回完整 Native macOS signed update/relaunch PASS。报告目录 `/private/var/folders/v9/djcvb6692pq81ndbdyzfvlt80000gn/T/mana-mac-update-25243540`；PID12270→12429，版本0.42.1，feed与归档下载各1次，passed=true。原生更新窗口、脏缓冲阻止退出、取消保留、保存后重启、状态锁释放均为true；驱动确认文档/会话恢复及源/兄弟快照保持，工具确认完整分发逐文件核对及独立进程组清空。依据用户实机输出，不是交叉编译推断。此前“Mac实际更新待验”由本结果补充；不扩大为Apple签名公证、公开更新服务、物理点击或全部Mayoi性能通过。

Mac更新验证准备（2026-10-22）：复用固定MyGo f58e5a0d8ba9的原更新引擎与既有MANA诊断驱动，只在mana_update_smoke标签增加隔离.app目录布局；新增自有internal/updatetest/macprobe工具及签名篡改/文件集合/结果证据测试。无新上游源码导入，原MIT/版权保持。工具三项、布局一项七场景及root/Darwin vet通过，Windows实际更新E2E self-update-real-577011148再次PASS（PID5292→37280、feed/download各1）。Intel双版本本地包已交叉构建，43个ZIP文件内容和执行位读回核对；Mac实际更新仍待运行，不改普通分发、不推送、不启用公共渠道。详见docs/macos-update-validation.md。

2026-10-22 用户 Intel Mac 实机补验：完整包 `MANA-Code-Intel-Mac-20261021-220603-SCM-Startup` 的40项文件校验全部OK，`bash ./test-macos.sh` 返回 Native macOS smoke PASS，报告目录 `/var/folders/v9/djcvb6692pq81ndbdyzfvlt80000gn/T//mana-code-smoke.Sbkf7P`。双Ghostty、真实bell/notify、后台提醒、自动diff、hunk/撤销、源目录/兄弟会话保护、多窗口与恢复等报告项通过；随后 `open "./MANA Code.app"` 启动成功，用户初步检查功能可用。A/B diff单次观察均736ms，不作性能结论。未单独返回本轮environment.txt，未逐项确认菜单、中文IME或截图粘贴；Mac实际自更新/重启、签名公证、Apple Silicon和Linux实机仍未验证。此记录补充此前新bundle待验状态，不改写历史构建/测试日志或已测试ZIP。

## 当前SCM与启动优化的完整批次

已接入不可变SCM快照的批量按钮显示复用，以及MANA压缩语法FS的gzip工作空间复用；不改实际Git写入、会话隔离、statusRead、回滚或语言规则。固定SCM18样本观察约-4.44%、仍比同批Mayoi高6.74%；独立普通Windows窗口响应18样本约137.58→121.92ms，仍高12.35%，范围/长尾保留。注册12样本约24.99→12.63ms只属279XML注册诊断，不代表启动快一半。详见scm-startup-performance-stage.md，旧完整性能队列不转用为当前源码全性能证明。

实际编译枚举的完整应用431项精确匹配：428PASS/3SKIP/0FAIL，1457.881秒；两个按需截图项随后单独2PASS、4.059秒且已实际查看，剩余真实symlink权限项仍未验证，不改写原完整日志的跳过。八核心模块原批93PASS/1FAIL：physicalpath junction夹具创建exit1/空输出，未进入Resolve；原失败保留。无源码/超时改动，在无并行负载时整个路径包4PASS/0.949秒，根因未确认；其他七模块90PASS及该包独立4项构成94个不同用例的通过证据。正式lexer5项/344语料与两处vet通过。输入快照一致，final-validation.json保留originalCoreBatchPassed=false及隔离复测字段。

当前实际签名更新/重启E2E通过（self-update-real-4127864127，包23.666秒）：PID36168→36632、0.42.0→0.42.1，feed/download各1；真实窗口、脏退出阻止/取消保留/保存重启、状态锁释放、新版本与文档恢复，以及源/兄弟快照、安装散列、新进程正常退出/Job归零均由原用例核对。使用诊断tag调用原原生按钮处理器，不证明物理点击或公开渠道。普通分发不含自动操作桥。

新四目标完整分发及Windows native-smoke-scm-startup-followup-20261021-220321.json通过，Windows程序3F996B7433B20790749605AE10C2BAA74787B7659DFD52CEECEDB5E93C6FF2AB；双Ghostty、真实提醒、自动diff、hunk/撤销、回滚/source保护与菜单/多窗口保持。单次diff观察3818/3159ms不算延迟性能证明。平铺Windows24,739,446B、Intel Mac24,479,789B、arm64 Mac22,566,183B、Linux24,189,475B；Mac bundle24,480,346B/22,566,740B，含全部库/资源/许可。构建/原生期间源码一致，Mac/Linux仅交叉构建。

新Intel .app ZIP已在build/macos-intel-validation-20261021-220603生成，10,532,052B、40文件内容/Unix模式已重读核对，SHA256 8B5A992077F7A775E79F5C9D0538135B5649C8B06231BC12C1042ED1F7912B99；主程序6D3F0D6C096E3A71891F1BF9D07CEB424746A1F46821D1A9E992666A44C7127B。脚本兼容完整.app与旧平铺包，Bash语法通过，Mac运行/菜单/输入待用户实机；旧Mac裸程序PASS不借用。没有提交、推送、Actions或付费请求。

## 当前本地行diff回溯空间优化

固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff的原Myers算法保持，只为已求出的最短操作列表预分配精确空间，避免长相等区间扩容复制。原BenchmarkLinesLargeFewEdits的10万行/两替换/一插入及计时不改；原实现/候选同六项回归与核心vet通过。三方平衡顺序72样本（原场景18，64/2000行及词级诊断54）全部exit0、精确枚举、无FAIL/SKIP且源码/输入散列保持。原场景中位Mayoi0.575980/旧MANA0.557417/候选0.437249ms，分配458440→246736B/op、36→15allocs/op；其他诊断部分范围重叠，不宣布整个UI提速或全性能通过。

实际六个核心模块81PASS、真实hunk事务9PASS、应用层59PASS及组合暂存确认补充1PASS，总150PASS/0SKIP/0FAIL，根vet通过。原应用批173.987秒、补充18.296秒；首次汇总因PowerShell大小写规则与Go不同，误算Preview/小写辅助函数，驱动exit1而Go原批59PASS。原失败驱动/清单/日志保留，按未变Go正则的大小写规则纠正静态枚举后59精确一致，未重跑原批；追加组合暂存用例与根vet后形成actual-validation.json。正式源码/夹具散列保持，不称全部应用全量回归。

普通四架构分发构建成功，Windows native-smoke-linediff-capacity-20261021-210018.json passed=true，双Ghostty、真实bell/notify、后台提醒显式处理、自动diff、hunk/撤销、回滚/source保护和原菜单/多窗口均通过。两会话diff观察3296/2395ms仅为功能smoke单次值。CLI只探测codex --version，无付费请求。Windows程序SHA256 CFB85BBC1D3B9B00E426210BC2518AC78C27E876D5797E80D509F80E015EE044，构建/原生完整输入快照一致。

完整平铺分发Windows24,740,470B、Intel Mac24,479,757B、arm64 Mac22,566,135B、Linux24,189,475B；未签名Mac bundle24,480,314B/22,566,692B，含全部库/资源/许可。体积与上一批相同但程序散列不同，低于30MB；本轮Mac/Linux仅交叉构建。详细数据/范围及原始证据路径见linediff-performance-stage.md，旧Mac实机和全入口252样本不转作本轮全部验证。未提交、推送、触发Actions或请求逐步验收。

## 当前本地SCM状态帧优化

固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff，原2,000文件/1,999实际差异夹具。只读状态相等结果复用已接入，发布基准变化时仍重新比较；每次成功读取的statusRead、历史重建、迟到与回滚保护保持。原实现/候选同五项回归与vet通过，独立三方18样本中位Mayoi0.724839/旧MANA0.847090/候选0.794187ms；候选比旧实现约低6.25%、仍比同批Mayoi高9.57%，范围重叠，不宣布等价或完整性能完成。

另一按需传播epoch候选虽在局部12样本中位1.966→0.13635微秒，独立18整帧样本仅约低2.50%且波动明显；补充真实读取探针发现改变忙读取结束后的刷新合并节奏，原实现通过而候选失败，因此未接入。保护测试已加入正式源码。首次比较驱动参数错误产生零有效样本，失败日志保留，修正后的v2批次独立记录；不挑选或混合批次。

实际源码相关应用精确62/62PASS、零跳过/失败，442.006秒；完整workspace/sourcecontrol共70项，66PASS/4SKIP/0FAIL，包耗时519.443/701.469秒。跳过为TestSessionLayersRealLinksShowOnlyPointerAndKeepRollbackGuard、TestSourceDiscardExecutableModeAndUndo、TestSourceIndexRejectsSymlinkScopeBeforeReadingOutsideFiles、TestSourceIndexRealSymlinkStageUndoAndRetargetProtection，分别涉及真实symlink权限和Windows不暴露POSIX可执行位。根go vet通过，五个接入文件哈希保持；这不是全应用回归或全性能重跑。

普通四架构分发与未签名Mac bundle构建成功，Windows native-smoke-scm-equality-20261021-204402.json passed=true，双Ghostty/真实BEL与notify/后台提醒/自动diff/hunk撤销/回滚/source保护与原菜单多窗口均通过。Windows程序SHA256为7EABF2B8BBC7CAD0716911085C33C81005A5D8B4393D54A5B592BDF94CFEF2D2。两会话diff观察2660/2527ms仅为单次功能检查，不是性能门槛结果。CLI只探测codex --version，无付费请求。

完整平铺分发Windows24,740,470B、Intel Mac24,479,757B、arm64 Mac22,566,135B、Linux24,189,475B；Mac bundle分别24,480,314B/22,566,692B，含全部库/资源/许可，低于30MB。构建/原生期间完整输入快照一致；新Mac/Linux仅交叉构建，旧Mac实机PASS不能代替新包验证。证据保存在scm-equality-adoption/validation.json、native-validation.json与build/scm-equality-stage；详细测量见scm-performance-stage.md。未提交、推送、触发Actions或请求逐批验收。

## Windows真实应用签名更新与重启

显式用例TestActualMANASignedUpdateAndRelaunch构建两个带诊断驱动的真实MANA应用；复用原Updater/原生session/签名安装/Relaunch，只以标签桥调用同原生按钮处理器，不使用物理输入。所有安装、state、MyGo user data和报告均隔离在build/self-update-real-*；生产密钥不生成，私钥仅临时内存/签名工具环境，模型不调用。Job收容本次进程与后代，不操作用户程序。

首轮4251427273：54.23秒失败，原生安装/脏退出/取消/保存均通过，新版本启动但未切到Files触发延迟标签恢复，故恢复超时；退出记录LockReleasedBeforeRelaunch=false暴露MANA独立锁在App.Run返回后的defer才释放、晚于MyGo finish重启的竞争。保留原失败，未称为更新成功。驱动改用既有Files操作，主程序在状态保存OnQuit后释放owner（defer仍兜底）。第二轮2741244964：23.44秒通过，18256→17756，0.42.0→0.42.1，feed1/download1，NativeWindow/DirtyQuitBlocked/CancelKeptBuffer/SavedBeforeRelaunch/LockReleasedBeforeRelaunch均true。保存文档在新实例恢复、源和兄弟快照不变、程序SHA与签名源匹配、Ghostty及许可证一致，新实例正常退出回调标记存在、整个Job归零，旧进程exit0。

相关应用/实例24顶层24PASS/0SKIP/0FAIL，标准/诊断/runner/SDK桥vet通过，JSON在self-update-live-validation。随后普通四架构生产模式完整分发通过，Windows native-smoke-self-update-owner-20261021-194108.json PASS，源码前后指纹保持，程序SHA256 67929369C328BA81D3BD5901D591E6863C7179E793BF62A929BAF04DADF7C9C2。完整目录Windows24,739,958B、Intel Mac24,479,725B、arm64 Mac22,566,103B、Linux24,189,475B，含库/资源/许可证，低于30MB；普通程序实际以exit2拒绝诊断参数，GoFiles清单确认桥/驱动未编译。Mac bundle为交叉构建未实机更新；旧Mac裸程序PASS不转用。没有推送、Actions或付费请求，公开feed/生产签名和物理输入范围仍未完成。

## 更新发布配置、签名与原安装器互通

用户已将当前上限调整为30MB，约20MB是优化方向，优先功能再性能。原样恢复固定MyGo updater_test.go / internal/update/update_test.go，签名下载/篡改拒绝/增量回退/Windows文件占用、归档/版本/release notes检查通过。新增四目标发布归档、完整VT/许可、执行权限和错配拒绝通过；真实 go run 发布命令使用临时密钥签名，loopback交给原checkUpdate/installUpdate，实际程序/VT/许可证及外部会话哨兵检查通过。应用六顶层精确6PASS/0SKIP/0FAIL，JSON在update-release-validation；根及MyGo发布工具/internal update/root vet通过。

四架构带版本、生产模式无更新源构建通过：Windows24,739,447B、Intel Mac24,475,582B、arm64 Mac22,566,072B、Linux24,189,476B。Windows native-smoke-update-release-20261021-185510.json PASS。原驱动最后快照检查失败，原因是运行中更新MANA_PATCHES.md，保留原exit1；逐路径source-differences.json显示旧清单仅该文档变化，另新增mana_release_integration_test.go，不宣称完整清单未变。原生报告和构建证据单独记录。

后续Mac plist短版本修正为数字0.42.0（运行时保留完整beta版本），显式feed/key配置夹具在Windows/Intel/arm64 Mac构建成功，两Mac XML/资源/BUILD-INFO检查通过。虚拟公钥/example.invalid夹具仅构建不启动、不分发；四种错误配置均在写输出前拒绝。BUILD-INFO以无BOM UTF8写入；普通无版本重建移除旧元数据，避免签错版本。旧425全量、252性能与Mac PASS保持原范围。公开服务、实际运行中MANA自更新/重启、Mac新bundle实机/签名/公证未完成，无推送/Actions/付费请求。见native-updates.md。

## 原生更新首批接入与体积预算

主程序注册既有原生 updater 插件，Enabled 才构造更新菜单；开发构建 Updater.Check 本地返回 ErrUpdatesDisabled。相关六顶层用例（含跨平台角色、原键盘/拥有者/终端路由）与根 go vet 通过。新增测试首轮 MenuRole/string 类型错误导致编译失败，修正测试后重测通过；不作为产品运行错误。四架构构建完成，Windows native-smoke-native-updater-20261021-184349.json PASS，构建期间源码指纹保持；实际主程序 SHA256 2ED60D08167A5646D727D69D54FEF06D2E7EB18B3D2C469428410139BFF58E70。

完整分发 Windows 24,738,287 B、macOS arm64 22,565,921 B、Intel 24,471,351 B、Linux 24,189,342 B，均包含原生库/资源/许可，证据在 build/native-updater-stage/native-updater-distribution.json。约20MB预算尚未满足，需要量化新增依赖和链接体积，未将插件接入称为发布就绪。实际网络检查、签名归档安装/重启尚未验证；macOS 上游安装逻辑要求 .app bundle，现有裸程序验证 ZIP 不具备这个安装条件，后续需准备 MANA 自有发布包/元数据及签名渠道。旧 Mac 实测与425全量/252性能均保持原快照范围。无推送、Actions或付费模型请求。

## Intel Mac 修复包实机自动检查通过

用户在同一 Intel Mac 上用新包执行 `bash ./test-macos.sh .`，返回全部文件 OK、Git 2.50.1、完整原生报告及脚本 `Native macOS smoke PASS`，报告目录为 mana-code-smoke.b4b4nw。`passed=true`、`ghostty_terminals=2`、`real_bell_and_notify=true`、`attention_requires_explicit_handling=true`，自动 diff、hunk/撤销、源目录保护及多窗口等报告字段均通过；两会话观察延迟 689/791 ms，仅为本次运行，不作为性能达标证据。环境沿用用户此前提供的 macOS 15.7.9/x86_64；本次没有另附 environment.txt 或独立可执行文件散列，仅按复测上下文关联新包。首次失败完整保留，新结果证明此复测已越过 stage 2 并完成共同原生流程，但不据此推断首次 IMK 日志的因果关系。

Intel macOS 不再仅为交叉构建证据；系统菜单、中文 IME、截图粘贴及视觉交互仍待人工验证，Apple Silicon/Linux 仍只有构建证明。当前不重复要求逐版本验收，不提交/推送、不触发 Actions；后续继续本地基线迁移。下文“待 Mac 复测”等表述为此次回报之前的历史记录。

## Intel Mac 首次失败与目录身份修复（2026-10-21）

用户返回 macOS 15.7.9/x86_64 的真实报告，包程序 SHA256 为 2288d5ce6a740e9b026ed0e7fc589c8a29d4263e10bb8232d0037bf14feebbd3、Ghostty 为 421e98d2683b39555209c59395655b4a217da0382e7669c92f6dff3949832664。所有文件校验通过，原生 stage 2 失败：missing real bell/notify events；两个演示进程退出 1、无 diff。没有取得原终端正文，不能把 IMK 日志或路径别名假设当作已证实根因。

发现 demoAgent 对 os.Getwd 与预期路径只做字符串比较，会拒绝 macOS /var 与 /private/var 或其他目录别名。改为 os.Stat / os.SameFile 并要求目录类型；仍拒绝不同目录、缺失路径及文件，原 managed worktree 与 Demo baseline 限制不改。新增真实 Windows junction 回归（非 Windows 使用 symlink），stage 2 失败报告增加真实 VT 正文。四项相关回归和根 go vet 已通过；旧 425 项全量、252 性能样本及旧分发只覆盖此前快照。本次四架构构建、Windows 原生与 Mac 复测另记，未宣布 Mac 通过，无推送或 Actions。

修复后的四架构完整分发构建通过：Windows amd64 19,781,615 B，macOS arm64 17,985,153 B、amd64 19,544,983 B，Linux amd64 19,372,446 B（含原生库与许可）。Windows 新分发原生 smoke 已通过，报告 native-smoke-mac-directory-fix-20261021-181201.json，程序 SHA256 36A967B588EDBA3FA5112A2F03F23BB36D17FC8F8AF64B32004D663B0758C8AA；构建前后源码指纹一致。新 Intel Mac ZIP 8,365,161 B，程序 SHA256 3A037F213BCED754F0B602DCB4407A5BF0289EE0B23501024CD414918AF25E16，ZIP SHA256 954E1C65DE9839FB7F2140D50062E8FC0501562EDCE149ED481272CACB712C8A；Mach-O、固定库、解压逐文件校验及 Bash 语法通过。脚本失败时自动打印报告/环境/stderr，减少手动提取；Mac 仍待用户实机复测。沙箱内 Git Bash 因 MSYS 命名对象权限失败，本机权限仅语法检查通过，未归因于产品。

## 当前源码的完整性能入口重测（2026-10-21）

当前源码425项完整应用回归及新分发原生smoke通过后，保持该1545项源码/资源清单不变，另在final-performance-20261021顺序重测固定Mayoi全部16入口/21场景。复用既有夹具、200ms/count3、ABBA与精确计数/清理/双边指纹检查；没有修改产品、原上游计时体或以UIA失败触发重复原生批次。已取得同一运行终态exit0：核心72、编辑器108、SCM/项目栏72，共252有效样本，每产品每场景六个；全部批次精确枚举、无FAIL/SKIP/清理失败，双边源码和完整应用已测1545项前后指纹保持。16入口/21场景清点、共同核心源码一致性及编辑/SCM快照相同检查通过。原始日志、清单、汇总和complete.json保留，不覆盖历史252样本范围。

编辑器九场景耗时中位数均未高于本批参考；核心行diff+1.55%、模糊mod12widget查询+3.88%、SCM状态帧+11.22%仍分别记录。ReviewLayout本组为0.817002→0.7281485 ms、分配117127→120626 B/op；200ms自适应迭代，与此前200x样本分开。全部样本包括慢项，无统计等价或完整性能通过结论；真实GUI/输入、当前原生测量和Mac实机仍缺证据。随后仅对ScmStatusFrame采集双方独立CPU profile以分析差异，分析运行不加入252样本。

为准备真实输入交互补验，读取Computer Use技能并仅尝试初始化官方node_repl / @oai/sky。首次及一次内核重置后均报failed to write kernel assets（系统找不到指定路径），尚未进入应用枚举、截图或输入动作。没有据此声称实际SendInput/IME或跨应用截图粘贴通过，也不把工具初始化失败当作产品缺陷；不使用未经支持的自建桌面协议绕行。Windows原生smoke和Mac待实机范围保持。

ScmStatusFrame单独双方10秒CPU profile已完成，代码/参考指纹保持，分析运行不混入正式252样本。已有worker投影与发布会各调用一次上游Status.Equal；忽略目录scm-single-comparison准备复用worker比较、并在发布基准指针改变时保留原重新比较的候选。旧实现和候选均以相同新增队列发布回归及四项既有保护测试运行，五顶层用例精确集合、零失败/跳过、根标准vet及完整源码前后保持。新回归实际替换回调前current status，包含等值及不同值，检查缓存身份/行投影和原index不变。独立性能测量仍进行中，正式三文件及新回归尚未接入；当前完整425项与分发范围不变。

隔离候选12样本现已取到同一进程终态exit0，精确计数及全部正式/候选/基准/overlay指纹保持。候选帧耗时中位+2.60%、分配中位更高，范围重叠，没有证实收益，故不接入。全部正式1545项已测源码/资源再次核对保持，新回归也未复制进正式目录；当前425项完整回归、全入口252样本和原生分发范围不变。失败/无收益候选不以重跑或挑样转换为通过，无提交/推送/Actions。

## 评论只读定位判断实际接入（2026-10-21）

旧正式实现与第二候选同19顶层回归及vet通过，包含混合稳定/移动/失效的独立评论快照与切片保护；接入后实际19项零失败/跳过、根标准vet通过。review_follow.go接入SHA8E37095D061BC298AB6B0B926132F58263544F2857D79B66799495AC330C73E5；相对完整424项快照仅此适配与review_follow_budget_test.go两文件变化，未转用旧全量结果。

三方18有效样本和额外移动场景12有效样本见性能记录：未变位置时分配约164→121 KB/op，必须重定位时仍完整深复制、分配约165 KB/op，时间范围重叠，无完整性能通过结论。最初移动末条未加载数据的诊断失败不作为有效样本，已保留并修正为实际加载目标。全部有效批次的源码、候选、基准及依赖指纹保持。

新四架构完整分发在build/review-unchanged-stage保留：Windows x64 19,780,591 B、macOS arm64 17,985,153 B、macOS Intel x64 19,540,887 B、Linux x64 19,372,446 B，包含原生库/资源/说明/许可证。逐文件及接入源码指纹复核；Windows程序SHA FBF6969190E62992F77779EAA1BE114A486425125AAB20AF58DFE7DA7FE5D168。native-smoke-review-unchanged-20261021-144600.json PASS，attention_requires_explicit_handling=true、两真实VT，既有自动diff/hunk/回滚/源目录保护及原生生命周期检查保持。Mac/Linux仍仅交叉构建；之前发出的Intel实机ZIP对应attention-stage-v2程序快照，不静默当作新评论优化版本。

当前425项完整应用回归于14:49启动，使用新分发真实Ghostty DLL，现已取得同一进程终态：424PASS/1权限SKIP/0FAIL，exit0、1161.667秒，精确用例集合和完整源码前后指纹一致。唯一跳过为TestSaveAsRejectsPhysicalMetadataAlias的Windows真实符号链接权限。原JSON/stderr、预枚举、源码清单与汇总在review-unchanged-direct/full-application-*；没有以旧424项或19项替代。本机测试进程退出后，才启动current-review-native-performance的新12次顺序原生对照，目前尚无该批完整性能结果。无提交、推送或Actions。

本轮另目视复核640宽度的attention-panel-640.png与新分发原生projects-terminal.png：前者文件/私有正文、终端标签、提醒计数与勾选控件均可见，后者真实PowerShell画面、项目栏和终端工具栏保持。原生截图捕获于确认提醒之后，不用该截图单独证明未确认计数；实际保留规则来自自动断言与原生报告。图片复核也不代表物理输入或macOS实机验证。

新原生性能批次在第2个样本因只读UIA探针超时停止，不能算性能通过；程序正常退出/Job清空。步骤日志诊断一次读到实际文档，发现FindAll耗时约10秒，未证明根因。原失败/诊断与后续使用原协议的新批次分别保留，详情见performance-local-stage；自动功能425项和原生smoke的结果保持各自范围。

后续原协议第二批在样本9 MANA同样超时；按微软指南仅将独立探针STA改为MTA的新批次在样本4 Mayoi亦超时。两产品均发生过该查询问题，MTA未解决，不归因单一产品、不称根因修复；全部程序正常退出/Job清空，未拼接有效样本构造完整结果，也不再整批重试。三批原生性能未形成当前分发完整证明，Mac实机与完整性能目标继续未完成。

## 评论副本优化的隔离比较（2026-10-21）

完整424项通过后，先在忽略目录准备未变化锚点的副本优化，未修改正式源码。正式实现和首候选同19项评论回归及vet通过，包括新增混合移动/失效旁的稳定评论也须保持独立切片。三方18有效样本的首候选分配减少但耗时中位数较当前高5.25%，故暂不接入；原始日志、源码和清单保留。第二候选直接调用同一只读Relocate函数并保留原Follow循环，同19项及vet通过，性能对照仍独立进行。当前review_follow.go仍30061448…，完整应用/原生/分发范围不变；未为未接入候选重构建或推送。

## 完整回归的旧提醒断言与重跑（2026-10-21）

首轮424项完整应用回归已取到终态：422PASS/1Windows真实符号链接权限SKIP/1FAIL，exit1、940.190秒，精确用例集合和完整源码前后指纹一致。唯一失败TestWorkspaceAttentionRemainsReachableWithSessionsHidden仍要求Next attention后计数清零；该断言未随本次显式确认规则更新。没有把这一轮记为通过，也未因观察超时重新启动进程。原JSON、stderr、枚举/源码清单与失败汇总保留attention-retention/full-application-*。

仅修改workspace_chrome_test.go：导航必须保留原2条提醒，原路由/私有正文断言保持，再通过实际UI按钮确认后要求0条、仍为原目标且正文/脏状态保持。全提醒及工作区顶栏、快捷键/宏共57项实际回归零失败/跳过（78.849秒）、根vet通过，完整源码前后保持。相对原生分发源码清单仅此测试文件变化；go list证实它属于TestGoFiles、不属于生产GoFiles，其他全部源码/资源和四架构分发文件集合/哈希均不变，runtime-continuity.json单独记录。此前Windows原生和Intel包仍对应相同生产程序，未为改测试重复打包。

新完整回归在attention-full-v2独立目录重新枚举424项，使用相同真实Ghostty DLL和独立截图/源码清单，已取得同一进程终态：423PASS/1权限SKIP/0FAIL，exit0、972.352秒，精确集合与完整源码前后指纹一致。唯一跳过仍为TestSaveAsRejectsPhysicalMetadataAlias的Windows真实符号链接权限，未当作通过。旧失败与新进程分别保留，没有以57项或原生通过替代全量结果。未提交、推送或运行Actions，完整功能/性能及Mac实机仍未宣布完成。

## 提醒保留、循环跳转与确认目标（2026-10-21）

正式源码已接入MANA提醒队列和显式确认：查看/切换终端与Next Attention保留通知，跨开放项目/窗口稳定循环，关闭目标不复活；编辑区终端在原列显示，锁栏、标签顺序、面板状态、VT/进程和未保存正文保持。终端勾选动作及Mark Terminal Handled命令只确认目标，原会话聚合Mark handled保留。新增游标不进入持久化格式。改编的终端/图标声明及唯一新增上游iconCheck来源、原始Git blob/换行差异见UPSTREAM。

早期360 DIP点击裁切标签失败，计数诊断显示提醒未被清除但目标未切换；窗口下限原已为640，完整标签交互按640/1200验证，360保留显式确认控件压力检查，不冒充360原生窗口支持。改用原Mayoi勾选图标，避免长文本按钮占据标签空间。测试按键类型和遗漏异步消息等待的失败另保留；候选30、31及实际31项曾先后通过，均按各自快照记录。

额外单独重现了真实缺陷：编辑器中的确认快捷键排队后切换同目录终端，旧动作会确认后来选中的终端。仅扩展既有终端捕获/迟到检查至session.markTerminalHandled，绑定当时终端、VT及generation；同目录切换和进程替换均应保留提醒，其他命令与宏判定不改。keybindings.go SHA50C4BD50D06589C34158595F645F6126D633BB1A4639635FAB519694896411CB；候选及实际各49顶层回归零失败/跳过、根标准vet通过，实际64.955秒。原重现red.jsonl及完整测量清单保留于attention-key-target。

首轮真实Windows原生在stage38失败：旧驱动假定shell优先，新队列中尚有未处理agent。未改变产品循环规则；驱动改为有界遍历真实队列，逐一检查计数不减少，找到目标后显式确认。原失败分发/报告保留build/attention-stage，修订后的build/attention-stage-v2/native-smoke-attention-20261021-132925.json PASS，新增attention_requires_explicit_handling=true，两真实VT、后台通知/自动diff、hunk/Undo、源目录保护、菜单/控件及多窗口保持。Windows程序SHA421A88AC9F3ABDC9F3450403C57B5C6B108B04332480889F7FD687D65F9CEC53；全部源码及分发文件指纹复核，真实原生截图已检查。自动按键事件不等同OS物理输入/IME证明。

最新完整分发含原生库/资源/说明/许可：Windows x64 19,778,243 B、macOS arm64 17,984,837 B、Intel x64 19,540,571 B、Linux x64 19,372,146 B。Mac两架构/Linux仍仅交叉构建。新Intel测试ZIP为8,361,633 B，解压19,551,392 B/38文件，ZIP SHA0AE2188F52BA1F5B52EF29FE91D103C989634AA90655280D64391FF7CA9B6357，逐文件解压校验及Mach-O x86_64检查通过；程序SHA2288D5CE6A740E9B026ED0E7FC589C8A29D4263E10BB8232D0037BF14FEEBBD3。Mac脚本新增要求真实显式确认字段，Windows Bash语法检查通过，不是Mac运行结果。旧Intel包保留原快照，没有静默替换。

当前源码完整应用回归已枚举424项，使用真实Ghostty DLL、独立full-screenshots及完整源码前后校验，目前仍运行中，证据attention-retention/full-application-*；不转用旧419项为新源码全量证明。当前16份接入文件清单及actual49/vet/native证明留于attention-retention和attention-key-target。完整功能/性能及Mac实机仍未完成，无提交、推送、Actions或付费模型调用。

## 评论模型引用实际接入（2026-10-21）

窄候选与实际接入均为review_follow.go SHA300614484CF14C14CD3FC184946E77821CDE9A2F006FE09322309365C4205EA5：只以指针引用不可变模型文件，原来源map分配、所有同路径版本/顺序、评论深克隆、预算和脏快照/过期结果保护保持。相对完成419项回归的全源码清单，仅此一文件变化，旧419项不转用为新源码全量证明。候选及实际各18顶层/26含子测试零失败/跳过、根标准vet通过。

同MANA固定200x/count3、ABBA四批12有效样本，精确计数、无FAIL/SKIP/清理失败、exit0及生产/候选/基准/参考清单保持。分配中位数199,024→164,044.5 B/op，耗时0.807→0.780 ms，范围重叠，未做统计等价；本批没有新Mayoi运行样本，不和此前三方样本合并。完整性能门槛仍未完成。

新完整分发build/review-pointer-stage：Windows x64 19,766,077 B、macOS arm64 17,983,551 B、macOS Intel x64 19,526,997 B、Linux x64 19,358,956 B，含原生库/资源/说明/许可，逐文件指纹复核。Windows程序SHA5301619A64EA348D264C23A6B7F883E501CE9F4F0CC626D022EAD0C9747E26D8，native-smoke-review-pointer-20261021-124715.json PASS：两真实VT、bell/OSC、后台提醒/自动diff、hunk/Undo及源目录保护、菜单/控件和既有原生路径保持。Mac两架构/Linux仅交叉构建；此前已提供Intel测试包保留其A9354CAF快照，未静默替换。integration.json记录actualTestsPassed/actualVetPassed/nativeSmokePassed=true，fullGoalComplete=false；无推送、Actions或付费模型请求。

## 有预算的评论定位、当前分发与 Intel Mac（2026-10-21）

实际接入的 review_follow.go 保留原定位算法、路径筛选和 model/generation 保护，小规模已加载输入在同布局完成；按每条评论累计行数/字节预算，脏缓冲或超预算仍用后台。新增同布局、重复路径、UTF8、数量预算、脏缓冲和迟到结果测试。实际18顶层/26含子测试全部通过（31.500秒）、根标准vet通过；初次新测试缺少Session初始化的失败日志保留，修正仅涉及夹具。

三方固定200x/count3、六批对称顺序共18个样本有效，各产品六个。旧/新MANA共用修正后的基准等待条件，原Mayoi计时体不改；0.891/3.617/0.837 ms中位数对应Mayoi/旧MANA/新MANA，分配117,179.5/277,791/196,043.5 B/op。新MANA分配仍高于Mayoi约67%，无统计等价或完整性能通过声明。原252样本及此前等待逻辑产生的额外绘制成本单独保留，不将测试修正当作产品收益。

新完整分发位于build/review-inline-stage：Windows19,765,850 B、macOS arm64 17,983,308 B、Linux x64 19,358,729 B，包含原生库/资源/说明/许可。Windows程序SHA B8CA8332D53A22FC74BDB08DE99B6826D40903303042ACEA664C2ED8B058C751，native-smoke-review-inline-20261021-120902.json通过：两真实VT、bell/OSC、后台提醒/自动diff、hunk/Undo及源目录保护、Markdown/SVG/Vim、多窗口、原生菜单/控件。CLI只运行版本探测，无付费模型调用。所有分发文件与三份实际变更源码指纹复核保持。

当前419项完整应用回归已结束（1211.107秒、exit0）：418PASS/1SKIP/0FAIL，精确用例集合与完整源码前后清单（含testdata/mayoi）一致。使用真实Ghostty DLL及截图，唯一跳过TestSaveAsRejectsPhysicalMetadataAlias为Windows真实符号链接权限条件；该边界不记为通过。证据为本地review-inline-budget/full-application-*，已从同一进程会话取得终态，没有用旧417项替代新源码结果，也未因输出间隔重复启动。

用户已有Intel Mac。darwin-amd64完整交叉分发19,526,770 B；程序和原生库均核对Mach-O x86_64。Ghostty使用固定mygo-plugin.json中的befcdfd2c3a1构件，lib SHA421e98d2683b39555209c59395655b4a217da0382e7669c92f6dff3949832664。Intel测试包ZIP8,359,039 B、解压19,537,326 B（38文件），ZIP SHA1E9CE0630064F7B7A738752D2ECE8CF10029009F0D03559A16C0E8005D1A116B，逐文件解压校验通过；包括所有许可、构建信息、隔离状态原生测试脚本和验证说明。脚本Windows Bash语法检查通过，不等于macOS执行。macOS实际GUI、IME、菜单、截图粘贴均待实机，无Linux GUI证明。包与原始证据仅留本地，无推送或云端Actions。

完整回归后另做来源引用隔离候选：18顶层/26含子测试及overlay vet通过，三方18个有效性能样本见性能记录。该候选同时预分配来源map，在同文件多评论场景有额外空间风险，暂不接入；另备只改模型引用的窄候选，尚未验证。正式review_follow.go仍为A9354CAF，原生包和419项结果范围保持，未重写为候选通过。

## 评论定位索引实际接入（2026-10-21）

候选前后固定200x、四批ABBA的12个样本全部有效，源/候选/依赖清单前后保持；B/op中位数减少70.50%，耗时中位数仅-1.93%，不视为主要性能差距解决。以原字节接入review_follow.go后，与252样本完整源码清单比较仅此文件变化，接入SHA7F577E55…。实际16顶层/18含子测试回归零失败/跳过（31.160秒）、根标准vet通过。

三平台新完整分发在build/review-anchor-stage，原分发未覆盖。Windows19,762,187 B、macOS17,982,717 B、Linux19,354,042 B，含原生库/资源/说明/许可；后两平台仅交叉构建。Windows程序SHA24D170CD…，实际native-smoke-review-anchor-20261021-114659.json通过，含两真实VT、bell/OSC、后台提醒/自动diff、hunk/Undo、源目录保护、多窗口/重组、菜单/窗口控件、Markdown/SVG/Vim等。隐藏标题栏的native_system_menu_bar=false属预期，真实弹出菜单及动作另通过。CLI只运行codex --version，无付费模型调用。

分发全部文件指纹、原生报告关键字段、生产源指纹已复核，最终本地integration.json记录actualTestsPassed/actualVetPassed/nativeSmokePassed为true；完整功能/性能门槛仍false，无推送。旧417全量与252性能各自冻结源码保持历史范围，不描述为新程序的全量或完整性能。

## 评论定位隔离候选阶段（2026-10-21）

在252个有效基准样本之后，生产1000次ReviewLayout profile确认sources索引追加处累计分配约774 MB；profile含计时外夹具，不是常驻RAM或完整性能证明。只在忽略目录准备路径筛选候选：每个有评论路径的全部diff版本/顺序保留，Clone/Follow、脏缓冲快照和model/generation发布保护不变，未改生产或新建缓存。

现有16个精确顶层测试全部通过，另有LazyReview inline/split两项子用例通过，32.407秒、零失败/跳过；评论核心测试和根overlay vet通过，生产SHA74039051…与候选7F577E55…保持。原验证包装器误将子用例算作顶层数导致包装器exit1，产品测试exit0/18PASS，原始JSON和误判validation.json保留；修正顶层/子测试核对后validated-summary.json独立记录，不删除失败报告、不重跑以凑结果。性能比较仍另测，尚未接入或重构建原生包。

## 基准入口完整采样（2026-10-21）

scm-rail-baseline-20261021最后四批已全部正常结束，每批18个精确有效样本、无FAIL/SKIP/清理失败、exit0，参考及MANA源码前后指纹保持。其冻结源码与前一编辑帧队列相同；共享核心代码与夹具源文件SHA匹配，额外核心夹具元数据另核对，未覆盖的清单范围不冒充相同。合计固定16个顶层入口展开21场景、252有效样本，原始日志、分组及合并清单保留于本地。

ReviewLayout中位数4.420 ms相对参考1.141 ms，约1.05 MB/op相对117 KB/op，仍有明确差距；完整性能未通过。所有报告对应评论定位包装源SHA74039051…，本批没有修改生产代码，也未重构建或冒充新全量应用回归。后续profile/隔离候选须单独验证，不改写该组结果。无GitHub推送。

## 首页与历史记录整理（2026-10-21）

旧README的597行完整保存在根HISTORY.md，前置归档说明，原内容逐字节SHA校验一致（`F417B077984CC12BDCFC91D96C6AAB77249C2A55B94315263A20C2F43ECF652B`）。新首页集中当前功能、证据范围、最近保存的分发体积和实际构建路径；修正旧build/0.11路径，明确自定义OutputRoot与run.ps1默认路径区别、未推送workflow与远端的边界。旧截图/历史数字不再混为最新结果。

分发指南去除过时的Windows必定高于20MB判断，保持以每次完整目录清单为准。首页/历史/指南共98个本地Markdown目标存在，diff空白检查通过。本批仅文档，无生产代码变化、无构建或Go测试重跑；已保存分发的字节/指纹不随源码文档改变而改写。归档校验保留于本地readme-refresh/stage-check.json，无推送。

## 基准夹具修正与核心算法（2026-10-21）

仅修改两个基准测试的输入加载与校验，新增固定Mayoi原件数据及原MIT许可；生产Go源码未变。高亮基准迁移后的旧路径失效且忽略读取错误，现读取受版本控制的26633字节原件并校验SHA，原十次重复/编辑算法保留。编辑帧同用此夹具，缺失不再SKIP。`.gitattributes`防止checkout转换夹具换行，测试数据不作为包编译或进入分发。

相关highlight/linediff/workspace测试与根标准go vet通过。第一次workspace测试在沙箱临时目录Git初始化时被拒绝写config，正常本机权限重测通过，保留失败事实，不更改测试或产品绕过检查。核心算法ABBA四批72个样本全部有效，精确入口、无FAIL/SKIP、exit0和源码/输入前后指纹均检查；本地current-core-performance保存证据，数值/限制见性能文档。

本批未重新构建产品，也未把测试夹具变更描述为原生smoke或全417项重跑；之前生产分发及各自验证范围仍单独有效。全部功能、性能和macOS实机尚未宣布完成；本地推进，无推送/云端Actions。

其后当前编辑帧/项目切换ABBA四批108个样本全部有效，每批27个精确样本，无FAIL/SKIP/清理失败，源码、资源、夹具及参考前后指纹保持；原始日志/汇总位于editor-baseline-20261021-fixture。30标签中位数仍+0.62%，不认定完整性能通过；实际视口及headless限制见性能文档。没有增加生产变更或触发原生重构建。

## 窗口默认值与原生约束（2026-10-21）

底栏冻结源码417项完整回归已结束：416PASS/1SKIP/0FAIL，exit0，精确用例集合和完整源码前后指纹一致（1235.394秒）；唯一跳过仍为Windows真实符号链接权限。会话32053及go/test进程已结束。随后仅native_projects.go的新窗1280×820/Min640×420选项变化，完整清单逐文件比较确认没有其他源码变化，证据window-geometry-port/full-source-diff.json；不把原417项描述成改变窗口参数后再跑了一遍。

Windows自有窗口探针五次记录真实外框、DPI96及WM_GETMINMAXINFO：旧版1280×860、无显式下限；候选新窗1280×820、下限640×420；旧版保存960×700后候选仍为960×700，旧版320×300后候选恢复为640×420。探针明确覆盖PathUserData到隔离目录，诊断回调不进入产品。仅改选项的候选还用原始恢复回调执行分窗/共窗各两次，保存文件/项目分组恢复全部通过，36项相关用例零跳过及候选/实际根vet通过。数据和原始日志保留于window-geometry-port的fixture/restore/candidate-*。

实际分发三平台构建通过：Windows19,761,303字节、macOS17,982,345字节、Linux19,353,670字节（含资源/原生库/许可）。实际Windows SHA256 `CF482AF8E3E81F0B1732F008162784E5EDDC93ACE6C9AF96469C6F1F4FC89CCF`，native-smoke-window-geometry-20261021-104505.json PASS；原终端、通知、自动diff/hunk/回滚、多窗口、预览和系统菜单/控件保持。MANA版本未推送/提交，Mac/Linux只有交叉构建证明。

新几何原生性能首轮在样本1的UIA根FindAll抛ElementNotAvailableException时按原脚本停止，已有样本0有效、1无效，退出0/Job清空；该队列整体无效，不用于性能结论。原探针已在单节点遍历内处理此异常，却未在根查询内处理。独立v2探针在同一15秒截止时间与同一启动时钟内重新取得根，仅处理该暂不可用异常，其他异常和严格marker/folder条件仍失败；同时要求marker与folder状态一致再结束等待。新旧探针/源码/失败报告分别保留，双方新队列均使用同一绝对新探针路径。当前v2队列仍须核对终态与完整12样本，不把重试或启动采样当作通过。

后续v2队列已取到终态：12/12有效、双方各6、初始实际1280×820/DPI96和文档标记通过、规范客户区1280×860、normal exit0和Job清空、全程程序/探针/夹具及窗口源码指纹一致；原探针SHA保持。CPU各6个后台样本。详细数字/范围及测量边界见performance-local-stage；窗口/可读观察中位数仍高4.379%/4.574%，不宣布达标。新探针还单次读取节点Name并等待marker/folder一致；本轮root/element重试均0，没有据此宣称原异常消失或修订导致变快。原始日志、证明、汇总和final-stage-check保留在geometry-native-performance-v2，旧失败队列未覆盖，没有提交/推送/云端任务。

## 底栏实际接入（2026-10-21）

当前实际源码417项全量应用回归已于10:21启动，使用真实Ghostty DLL、可选截图和完整源码前后指纹核对；当前进程已确认存活，尚无终态汇总，不能记为全量通过。日志/枚举/源码清单与最终汇总为本地statusbar-port/full-application-*。旧407项记录保留；后续先观察同一会话/实际进程，不能因输出间隔重复启动。

10份候选已实际接入，来源见UPSTREAM。新增图片尺寸/大小/适应、实际Ghostty OSC7目录与网格，区分专用Changes隐藏终端和SCM/终端共存；活动宏/传输按需换行，长文件名保留Cancel，取消独立。底栏按自身布局宽度收起项目，原生project rail不会被算作可用空间。候选组合24/24 PASS（应用52.776秒），真实UI图像已检查：activity-300图取消与行号均可见，其他1200/640/300文本图保留。早期两个失败源于宏测试未绑定列及SCM专用/共存上下文误设，原保护未放宽，失败与修订日志均保留。

接入后完整编辑核心58/58 PASS（测试输出16.191秒；含构建的package事件23.974秒），实际应用相关20/20 PASS（58.282秒），根标准vet通过。应用覆盖底栏与物理身份元数据、本地截图原生粘贴、真实系统OpenSSH loopback上传/进程generation保护及剪贴板权限；没有使用付费agent。10份实际源码在构建/测试前后保持，记录于本地statusbar-port/integrated-source.json及stage-check.json。

实际三平台构建通过，完整字节Windows19,761,148、macOS17,982,190、Linux19,353,515；清单为build/local-stage/statusbar-distribution.json。Windows实际程序SHA256 `988BF8C69918E84966C263876C43042C78A38054C6498C71DE0168451117B6EE`；native-smoke-statusbar-20261021-101749.json PASS，原终端、通知、自动diff/hunk/回滚、预览、多窗口、CLI归属、系统popup和控件检查通过。Mac/Linux仅交叉构建；旧407项全量与早期候选原生均不作为当前源码全量证据，完整功能/性能及其他平台实机仍未完成。未提交/推送/运行Actions。

## 底栏候选（2026-10-21，尚未替换生产）

隔离statusbar-port overlay验证文本状态项和原格式菜单：UI显示Tab/Unicode可视列、选中数、语言/行数/编码，沿固定上游顺序收起次要项；1200→300每20像素的边界和1200/640/300三张渲染截图通过。格式选择与转换分开，转换为原单次撤销，行尾格式与共享视图保持；原有保存/私有缓冲/只读保护继续使用。菜单覆盖原缩进与LF/CRLF功能；当前候选仍需补查图片/终端等状态和宏/传输同时存在的窄窗活动控件，不据文本场景宣布整个底栏完成。

初轮核心/UI6项通过，20项相关元数据/设置/文件回归通过（应用63.310秒）；包含真实Git checkout后不打开SCM仍更新分支、index字节和私有缓冲保持。增加嵌套仓库目标保护后8项核心/UI通过（应用25.237秒）；随后首次autosave观察的EOL-only补测通过，最终6项底栏交互及标准vet通过，包含只读/busy期间Go to Line仍可达。Mac/Linux最终候选交叉构建通过，编译前后8份候选指纹一致；没有相应平台运行证明。

Windows候选 `native-smoke-20261021-095621.json` PASS，沿用原真实终端、提醒、自动diff/hunk/回滚、多窗口及系统popup/控件检查。该程序在最后的autosave首次观察与只读导航修改前构建，结果只覆盖其当时快照，不能充当最后候选或实际分发的原生证明；最终接入需重建实际包并复测。候选文件、来源SHA、overlay和原始日志均位于忽略的statusbar-port；生产四份基线文件指纹保持，实际分发未替换，当前407项全量回归的范围仍为标题栏批次。未推送、触发Actions或进行付费模型请求。

## 隐藏标题栏本地接入（2026-10-21）

本批407项全量应用回归已在2026-10-21 10:04结束，exit0，406PASS/1SKIP/0FAIL（1224.426秒）。使用真实Ghostty DLL及截图，逐项枚举核对通过，完整源码清单运行前后保持一致；唯一跳过TestSaveAsRejectsPhysicalMetadataAlias为Windows真实符号链接权限条件，不能当作该平台边界已验证。原go/test进程已退出，同一session已取到终态；没有因观察超时重启。日志/源码清单/枚举/汇总为本地titlebar-port/full-application-*。此结果仅覆盖标题栏实际源码，不包含仍在隔离overlay的底栏候选，也不证明完整性能或其他平台实机。

固定Mayoi来源、SHA及MyGo测试钩子修正见UPSTREAM.md。隔离候选UI 7项（含4个左右控件/窄窗子场景）通过；窗口/归属相关59项中57PASS、2SKIP，可选截图未启用及Ghostty变量未设置。其后单独配置实际Ghostty DLL，PTY关闭保护补测PASS。实际接入后标题栏/菜单/PTY 6项全部PASS（13.895秒），根项目及原生Windows运行库标准vet通过。相关候选结果不能替代当前全量应用回归。

候选原生失败均保留：092737报告终端等待PowerShell模块信任提示，随后使用既有测试环境的系统PSModulePath解决，不改系统策略；093059/093332报告既有钩子因前台激活被拒提前返回，随后改用只针对已验证本进程窗口的SC_KEYMENU消息，无全局输入；093549实际标签把Edit/Go误记为分隔线，定位到GetMenuState子菜单数量位被测试钩子当成MF_SEPARATOR，修正读取后093808候选原生smoke PASS。没有因观察超时盲目重启活进程，也没有降低六组真实菜单断言。

三平台实际分发构建通过，完整字节数为Windows19,709,948、macOS17,931,598、Linux19,303,851。Windows实际exe SHA256为 `A530FC6DA723F94F7A48D0F944E4A7DFECD25D4FF70146161A8336CF762EEFFE`；`build/local-stage/native-smoke-titlebar-20261021-094047.json` PASS，实际弹出标签为File/Edit/Selection/View/Go/Git/Window，常驻菜单条=false、popup/reachable=true，三窗口按钮及最大化/还原/最小化/受保护关闭请求检查通过。原有真实终端、通知、自动diff、hunk/撤销/回滚、私有缓冲和多窗口检查继续通过。菜单消息与控件动作仅针对应用自己窗口；不声称实际物理按键/拖动、macOS/Linux实机或完整性能已经通过。分发清单、8份实际源码指纹和全部原始报告留于本地titlebar-port及build/local-stage，未推送或运行Actions。

窗口创建分段诊断（2026-10-21）使用四份隔离Go overlay和独立exe，未修改生产或覆盖D908...分发。window-startup-trace/folder-phases-samples.json记录文档标记有效、exit0、Job清空和运行指纹不变；输出用于定位状态持久化、NewWindow、监控与菜单安装，不混入原12样本。此前marker构建第一次因非唯一syncProjectTabs锚点而停止，尚未构建/启动程序；随后使用唯一锚点完成诊断，没有因观察超时重启进程。

核对固定Mayoi projects.go与当前native_projects/workspace_chrome发现初始标题栏和尺寸不同（参考隐藏式1280×820，MANA标准式1280×860）。既有原生协议在文本确认之后才规范客户区，因此启动观察不可当作完全相同初始几何/外观的纯性能差值；后台资源阶段已规范客户区，采样范围仍按原记录。已在performance-local-stage补充条件，旧样本原文保留、未重写为通过。当前没有接入外观候选，没有新增功能/平台通过声明，也未推送GitHub。

多标签/原生性能复核（2026-10-21）：本轮生产源码没有修改，实际分发仍为D908EB2DA6764DCE924AD45F3030CE2A9792AC55CDCEB82072439D026AF7EA75。核对固定八文件非Git夹具、同一editor.go、异步读取确认与原预热边界；12个独立go test进程、3次ABBA、固定2000操作的1/10/30标签36样本全部有效，生产/参考指纹逐批稳定。独立保存于fixed-multitab-performance，不替换或混入旧200ms数据；两份30标签profile另作诊断。本轮未复现旧正差值，不据此修改生产代码或声称完整等价。

实际程序再测12次原生ABBA，复用既有修正UIA探针同一绝对路径，文件/索引/HEAD/二进制/探针指纹保持，12次文档标记、1280×860客户区/DPI96、正常exit0与Job清空全部有效。双方各6个样本均按采样点判为后台。窗口检测中位数Mayoi100.9674 / MANA128.09725 ms，文本检测581.1395 / 550.35875 ms；资源数表、范围及测量限制见performance-local-stage。本轮未现数秒长尾，不能证明其已解决；窗口观察点仍有差距，完整门槛false。原始日志/报告为current-native-performance/native-v2-*，没有重新构建/运行无关功能测试，不新增Mac/Linux实机证明，不提交/推送/触发Actions，无付费模型请求。

行坐标缓存批次（2026-10-21）：隔离MyGo完整UI/text/rope 708项为706PASS/2SKIP/0FAIL（TestGlyphShades、TestEmacsKeys平台条件），编辑器57/57、相关应用51/51、根/运行库vet通过。固定本地上游测试/资源副本通过overlay使用当前运行库及候选源码，未修改模块缓存。实际接入后当前运行库UI回归及根vet通过；两份Go文件SHA在测试/构建/原生与性能测量期间一致，记录在本地line-start-cache-port/integrated-source.json。新测试覆盖超过64项容量的正逆查询、Tab/中文/emoji/双向文字/CRLF、编辑/更换快照、buffer值复制、普通字符串和空文档。此处不声称当前应用全部用例已经重新全量运行。

三平台完整分发为Windows amd64 19,682,294 bytes、macOS arm64 17,931,080 bytes、Linux amd64 19,303,333 bytes（包含原生库/资源/说明/许可）；后两者仅交叉构建。实际MANA.exe SHA256为D908EB2DA6764DCE924AD45F3030CE2A9792AC55CDCEB82072439D026AF7EA75，尺寸清单build/local-stage/line-start-cache-distribution.json。Windows native-smoke-line-start-cache-20261021-011604.json PASS、exit0，真实终端、通知/后台注意力、自动diff、编辑/撤销、hunk/回滚、多窗口、预览及系统菜单等报告项保持。

缓存接入前/后各一组108样本与同产品固定1000操作12样本分别保留，没有混合统计。接入后9场景跨产品全部有效且源码/参考指纹稳定，但10/30标签空闲帧中位数仍慢3.17%/0.80%，完整性能门槛继续false；软件帧测量不代替GPU/物理输入/整机资源或其他平台实机。数字与profile限制见performance-local-stage。不提交/推送/触发Actions，无付费模型请求。

快捷键JSONC文件批次（2026-10-21）：6文件接入保留专用安全修复面板，增加文件按钮/命令/兼容别名，并与设置JSON共享已知配置文件的私有打开/模板创建保护。新增2项UI Tester覆盖模板、JSONC注释/尾逗号、真实chord执行、无效保存保持最后有效映射、专用面板修复及丢失磁盘文件的中文emoji私有缓冲，原项目文件磁盘字节保持。两个偏好文件候选6/6 PASS（16.975秒），相关40/40 PASS（66.254秒），接入后偏好/退出9/9 PASS（12.721秒）；overlay及实际根项目标准vet PASS。未修改的internal/mayoi/settings、internal/mayoi/keymap检查为缓存PASS，未声称重新执行这些包的全部用例。候选/接入源码指纹及事件保留于keybindings-json-port。

三平台完整分发（含库/资源/说明/许可）为Windows amd64 19,677,309 bytes、macOS arm64 17,930,527 bytes、Linux amd64 19,294,764 bytes；后两者仅交叉构建。实际MANA.exe SHA256为72000CC090E405EB3FDE77DA269C5C334D3769852358EB59D8FD4AC6C055ECA4，尺寸/文件指纹为build/local-stage/keybindings-json-distribution.json。Windows native-smoke-keybindings-json-20261021-002849.json PASS、exit0，既有终端/后台通知/自动diff/hunk/回滚/多窗口/菜单等报告项保持；smoke没有新增OS键盘输入JSONC场景，UI Tester不等于OS实机文本输入。此前397项全量不覆盖之后配置入口和退出保护的修改，完整性能/其他平台实机仍未通过。不提交/推送/触发Actions，没有付费模型请求。

退出设置保护批次（2026-10-21）：先以隔离overlay提取原OnQuit Flush调用，3个顶层复现用例全部失败（含启动即无效JSON、加载后外部修改、无效state及blame尚未持久化）；原始失败及基线源码指纹保留于quit-settings-port/baseline-*。生产改为OnQuit调用既有PersistState、blame调用既有PersistPrefs，内部上游settings实现没有改动。候选相关15/15 PASS（37.096秒），整个internal/mayoi/settings包PASS（1.476秒），接入后3/3 PASS（2.116秒），overlay及实际根项目标准vet PASS。写入失败时blame原值保留，坏state被拒绝覆盖。3文件接入指纹见本地quit-settings-port/integrated-source.json。

三平台分发（含库/资源/说明/许可）为Windows amd64 19,673,862 bytes、macOS arm64 17,930,104 bytes、Linux amd64 19,294,389 bytes；后两者仅交叉构建。实际MANA.exe SHA256为1610F8909BAF346C013A55995B0292086C60E933C739FCCB6C3C84F30654B736；尺寸清单build/local-stage/quit-settings-distribution.json。Windows原生native-smoke-quit-settings-20261021-001704.json PASS、exit0，原终端/通知/后台注意力、自动diff、hunk/回滚、多窗口及真实菜单等报告项保持。

额外两次Windows原生正常退出验证为实际新分发程序（非overlay诊断程序），同一只读Git仓库/文件和独立状态目录。UIA先确认文档标记加载，分别以无效settings.json启动、或文档加载后从外部写入带futureOption的JSON，再通过窗口正常关闭请求退出。两例settingsBytesPreserved=true、exit0、Job清空、二进制/夹具/索引/HEAD指纹一致；不是强杀后的文件观察。原始记录为本地quit-settings-native/folder-phases-samples.json、folder-phases-fingerprint.json、functional-run.log和每次UIA/设置原件。此脚本复用既有只读UIA与Job工具，不把这两个功能样本当性能对照，不证明坏state的OS实机流程（该项是复现用例）。之前397项全量早于JSON与本次3文件修改，不借用为当前全量；完整性能及其他平台运行门槛仍未完成。不提交/推送/触发Actions，没有付费模型请求。

JSON设置批次已接入6文件：候选新增4/4 PASS（11.856秒），相关36/36 PASS（57.199秒），实际源码设置/显式文件打开8/8 PASS（13.374秒）；overlay及实际根项目标准vet通过。4项新增测试使用真实UI Tester、编辑器保存、设置监控及Windows junction，覆盖按钮/命令/别名、字体/主题/高级Vim选项热加载、原项目及中文emoji私有缓冲、无效JSON、缺失磁盘文件、另一窗口拥有者与元数据不写入。没有将UI Tester描述为系统窗口实机操作。

三平台完整分发构建成功，含库/资源/说明/许可证：Windows amd64 19,673,478 bytes、macOS arm64 17,929,768 bytes、Linux amd64 19,294,005 bytes；后两者仅交叉构建。实际MANA.exe SHA256为870EEE4851C09ECD6240EF18CCC433A9EF310E3D1B58DF4C4065ACAF51E468D4，尺寸/文件哈希清单为本地build/local-stage/settings-json-distribution.json。Windows原生native-smoke-settings-json-20261021-000705.json PASS、exit0，双Ghostty、通知/后台注意力、自动diff、hunk/回滚、多窗口与真实系统菜单等原有报告项保持通过；此smoke并未新增系统键盘输入JSON流程，不能借其证明新JSON按钮的OS实机编辑操作。6文件前后指纹保留于settings-json-port/integrated-source.json；此前397项全量早于本次6文件修改，当前401项没有重新全量运行。性能门槛继续未通过，不提交/推送/触发Actions，无付费模型请求。

启动日志批次完整应用回归已结束：397项实际枚举与397项结束事件完全对应，396PASS/1SKIP/0FAIL，exit0，1018.859秒。跳过项仅TestSaveAsRejectsPhysicalMetadataAlias（Windows符号链接权限）；完整生产源码清单在执行前后相同，清单SHA256为B72B2526EB8F823CE5D6A5A9DCB608A43259C7AB5BA4407177B636AD0A42DD38。独立记录为本地startup-full-regression/full-application-summary.json、full-application-regression.jsonl和full-application-source.json；对应普通分发MANA.exe仍为76DF50B03A9CCD6B0C1A846ADF7B1E0E3BAD82908DE378F54DB0CCE0CB4B1D66。该次回归包含菜单和两次启动适配，但不包含之后的隔离JSON设置候选，也不证明完整性能或macOS实机通过。

完整397项应用回归运行期间保持生产源码冻结。行为审计核对固定Mayoi commands.go的openSettings及keymap.go的openSettingsJson别名，发现MANA图形设置面板不能替代JSON编辑标签这一完整行为；隔离候选位于本地settings-json-port，明确尚未编译/测试/接入。其复用既有受保护文件批次和窗口/私有缓冲路由，拟保留面板并另加JSON命令/别名/按钮，避免无条件Flush覆盖无效或外部修改的JSON。相关来源指纹、生产基线和待验证项独立记录，不修改当前全量测试对应的生产源码。

再后续启动日志：main.go仅将普通ready诊断日志限定为smoke模式，6/6启动测试PASS（4.002秒），根项目标准vet PASS。Windows原生 `native-smoke-startup-log-20261020-234050.json` PASS，三平台分发构建成功（大小仍Windows19,665,922 / macOS17,912,692 / Linux19,285,425 bytes，含库/资源/许可证）；后两者仅交叉构建。实际MANA.exe SHA为76DF50B03A9CCD6B0C1A846ADF7B1E0E3BAD82908DE378F54DB0CCE0CB4B1D66。本地两个隔离诊断和一组12次正式原生测量单独保留，性能未达标，见performance-local-stage。当前完整应用回归已在startup-full-regression启动，源码清单/实际枚举/JSON事件均独立保留，完成前不宣称全量通过。没有commit/push/Actions或付费模型请求。

后续启动能力检查：候选相关回归28/28 PASS（38.069秒），接入后6/6新增测试PASS（5.011秒），根项目标准 `go vet -tags mana_bundled ./...` PASS。新增用例覆盖无Git时先解析目录、保存别名/旧状态字节不改、检查等待时打开文件及中文emoji私有缓冲保持、较新结果优先、真实HEAD与拥有者取消、Windows junction在UI队列期间重定向后拒绝。候选最初vet被忽略build目录里的性能夹具editor.go错误包导入干扰；在build目录增加忽略的独立go.mod模块边界后通过，未改变夹具仓库、HEAD或索引。未以本批局部回归代替全量应用测试。

Windows原生 `native-smoke-startup-folder-20261020-232838.json` PASS、exit0：双Ghostty、真实BEL/通知与后台注意力、已安装CLI版本探针、自动diff、编辑保存/撤销、hunk stage/unstage/revert/undo、回滚、共享状态/多窗口及真实Win32菜单栏等报告项保持通过；没有付费模型请求。分发包括原生库、资源及许可证：Windows amd64 19,665,922 bytes，macOS arm64 17,912,692 bytes，Linux amd64 19,285,425 bytes；后两者只交叉构建。尺寸清单为本地 `build/local-stage/startup-folder-distribution.json`。MANA.exe SHA为3BFB034BB1ECA262BDF9A779759D701B6F21FBEAFCAE1A7FCBAE5EBD83189371。

后续12次有效原生ABBA与一个失败UIA探针批均保留，详见performance-local-stage。该结果仍显示启动落后固定参考，完整性能门槛为false。不提交、不推送、不触发Actions；本批改动/测试/原生和平台验证范围不能外推为完整Mayoi基线达到。

多窗口路由批次：首窗接入组、同一 Store/recovery Manager 初始化、拥有缓冲/目录/MRU 归属、关闭成员/关闭项目过滤与目标窗口刷新已接入，来源见 UPSTREAM.md。两个 application 的独立 UI Tester 已验证中文/emoji 路径、磁盘文件丢失时的私有缓冲保持、Unicode 行列定位及原窗口数据不变；兄弟项目顺序不被覆盖。`window-routing-regression.log` PASS（24.693 秒），含旧 Launch/Loose files/布局恢复/项目轨道/关闭终端与注册表测试；仅可选旧 rail 截图展示因未设置截图环境变量跳过，不代替功能断言。

后续修正了已聚焦接收者仍须显式 redraw，以及关闭项目的 session 根不抢占请求；`window-routing-final-tests.log` PASS（9.059 秒），tagged vet PASS（`window-routing-vet.log`）。当前仍只有首个真实原生窗口，两个独立 UI Tester 不证明多原生窗口生命周期已完成；第二窗口创建、关闭恢复及命令入口继续迁移。不提交、不推送、不触发 Actions。

Windows 单窗口原生 smoke PASS（`native-smoke-window-routing.json`，进程 exit 0，日志 19:44:10–19:45:18 JST）。`single_state_owner_forward`、`cli_file_position`、`source_preserved` 为 true，双 Ghostty、bell/notify、后台注意力、自动 diff、hunk/回滚与其他既有报告项保持通过。CLI 探针仅 `codex --version`，没有付费模型请求；独占执行，临时防待机请求释放。验收说明另补多窗口迁移边界后重新打包；运行代码未改，最终 exe 哈希须与本次 smoke 的 `D40DDED684D51C55C4DE398B0F5836594D961A0E709FA1771562FD97B54C5752` 相同，不能以此声称第二窗口已验证。

最终三平台完整包构建/重新打包通过：Windows x64 20,733,040 B（20.733 MB），macOS arm64 19,050,306 B（19.050 MB），Linux x64 20,373,535 B（20.374 MB），含原生库、资源、许可证及更新的验收说明。Windows exe 哈希实测与上述 native smoke 相同；Mac/Linux 仍是交叉编译，不计实机验证。

多窗口基础批次：来源与范围见 UPSTREAM.md，尚未创建第二个真实原生窗口。`window-group-tests.log` PASS（32.351 秒），覆盖共享 Store/恢复管理器、不同 Store 拒绝、成员独立脏缓冲/读取中/事务、跨成员只读锁、运行 agent，以及原 index/批量 discard/关闭终端保留保护回归。fixture 初版误用 opening 类型并遗漏磁盘检查 map，编译/测试均已明确失败后修正 fixture，没有放宽断言。后续 `window-group-final-tests.log` PASS（10.918 秒），补充真实原生 Terminal 对象与受控连接：Close 后 Done 未关闭仍拒绝注销成员并保留 peer 的 index 保护，实际退出后解除。tagged vet PASS（`window-group-vet.log`）。

该注册表目前未接入 main 的原生窗口创建/关闭，也未改变 CLI 转交目标或原单窗口恢复；不能描述为多窗口功能已经可用。仍需完整生命周期、共享设置/布局及实际两个窗口验证。按用户要求留在本地，不提交、不推送、不触发 Actions。

该快照三平台完整分发构建通过：Windows x64 20,721,852 B（20.722 MB），macOS arm64 19,033,054 B（19.033 MB），Linux x64 20,360,811 B（20.361 MB），包含原生库、资源及许可证。Windows MANA.exe SHA-256 `BEDFDE463DC181C426828B6DE9D7D59E742F00FF279ACDE4A8F263B06B750142`。Mac/Linux 为交叉编译，不计实机验证；原生单窗口 smoke 结果单独记录，不替代两个真实窗口的验收。

对应 Windows 包独占原生 smoke PASS（`native-smoke-window-group.json`，进程 exit 0）。所有报告检查为 true，含双 Ghostty、真实 bell/notify、后台项目注意力、运行中/后台自动 diff、hunk stage/unstage/revert/Undo、回滚、原始源码保持、单实例转交/文件位置、远程与本地文件共存及终端列生命周期。CLI 探针为 `codex --version`，没有付费模型请求。独立状态目录，测试/构建未并行运行，临时防待机请求释放。这个结果证明当前单窗口路径的原生回归，不是两个窗口或新窗口入口完成的证据。

SCM 批量 discard 批次：固定上游选择/确认/Trash/SSH 删除规则及 MANA 恢复扩展来源见 UPSTREAM.md。`discard-batch-all-core-tests.log` 全部新旧 discard 回归 PASS（84.686 秒）：混合 tracked/untracked、二进制 before/after、整组 Undo/redo、去重、初始无 HEAD、外部路径拒绝、预览过期、恢复点写入失败、Trash 失败回滚、保留并发编辑、后续文件重建时整组 Undo 拒绝、作用域/记录校验、旧单文件/checkout filters/原 index 字节保持，以及真实系统 OpenSSH 批量丢弃→恢复（46.26 秒）。Windows POSIX executable mode 用例明确跳过；本机 Trash 使用注入的临时文件回调验证请求与失败，不冒充实际 OS 废纸篓验收。

`discard-batch-ui-regression.log` PASS（47.565 秒），含原生菜单选择整组确认/取消、未选中行单独确认、混合 binary 恢复与原 index 保持、旧单文件确认/Undo/过期编辑，以及 SCM 多选/行内 stage/rename/目录折叠与真实 SSH 目录回归。`discard-batch.png` 检查了实际相对路径列表、数量、确认/取消和上下文说明。Tagged `go vet ./cmd/mana ./internal/sourcecontrol` PASS（`discard-batch-vet.log`）。原会话数据格式未改；旧单文件恢复 JSON 继续走原解码路径，新增 Files 支持批量恢复。

文件系统不提供跨文件原子替换：先保存全组，再逐项操作；失败只对仍匹配本次写入的文件回滚，发生并发编辑则保留其内容并报恢复路径。单文件 16 MiB、before+after 合计 32 MiB 限额明确保留。未重跑终端系统 smoke，也未声称完整功能/性能/各平台实机已通过。所有修改仍在本地，不提交、不推送、不触发 GitHub Actions。

收尾进一步固定 worker 的 repo 身份和 generation 发布检查，避免后台重新绑定期间读取可变 repo 指针或恢复旧按钮。`discard-batch-late-tests.log` PASS（24.672 秒），覆盖迟到预览/执行结果拒绝、单文件确认/恢复/过期编辑及混合批量确认/取消/Undo；最终 tagged vet 再次 PASS。此前中间构建不作为此修正的最终二进制证据，最终分发另记。

最终三平台完整分发构建通过：Windows x64 20,701,372 B（20.701 MB），macOS arm64 19,016,462 B（19.016 MB），Linux x64 20,344,427 B（20.344 MB），含原生库、资源与许可证。Windows MANA.exe SHA-256 `62B398D0F3DC42D0069890E981A98694DB7BB4826F9A15F6B6BF60E71AAE984C`。Mac/Linux 为交叉编译，不计实机运行验证。

SCM index 多选批次：固定上游的选择/范围、同侧筛选、菜单/行内操作与测试来源见 UPSTREAM.md。应用定向回归 `scm-selection-final-tests.log` 全部 PASS（134.985 秒），包含平铺/树形范围与扩缩、真实系统 OpenSSH 回环批量 stage/unstage、菜单和悬停按钮、真实 rename 原路径、index 恢复点、脏缓冲保护、刷新/折叠清理，以及原提交预览/锁栏、共享 Changes 分层和树形目录回归。

初期编译发现同名文件中的原辅助函数被覆盖，已从原版本恢复；测试随后纠正了范围 fixture 的排序、原生菜单 ChooseMenuItem/异步完成等待，以及必须由 Git 确认带 Orig 的真实 rename fixture。实际修复是 MyGo pointer-down 双击与 pointer-up 点击引起重复 toggle，选择/目录现在只在 release 切换。截图检查后进一步调整选中行和行内按钮对比度，后续验证另记。没有删减 index 内容、其他文件或恢复断言来通过测试。

此批尚未接入批量 discard，未运行新的系统终端 smoke，也没有据此声称完整 Mayoi 功能/性能或其他平台实机通过。改动不提交、不推送，不触发 GitHub Actions。

对比度修正后的平铺/树形多选原生 UI 复核 PASS（17.699 秒，`scm-selection-contrast-tests.log`）；重新生成并检查 `scm-selection.png`，选中行的状态字母与 +/− 保持可读。最终 tagged `go vet ./cmd/mana ./internal/sourcecontrol` PASS（`scm-selection-final-vet.log`）。

该源码快照三平台完整分发构建通过：Windows x64 20,652,974 B（20.653 MB），macOS arm64 18,981,744 B（18.982 MB），Linux x64 20,294,493 B（20.294 MB），含原生库、资源及许可证。Windows MANA.exe SHA-256 `FDCF0DCC396EE46C249BD9DA5E8DB398E6D9115BC4E3FA786C645A0CCE861268`。Mac/Linux 交叉编译，不等同实机验证。

额外完整 sourcecontrol 包检查首轮到达整包 240 秒时限，日志中当时的 TestSourceOperationSSH 只运行了 28 秒，未产生断言失败；进程已终止后，改为 600 秒时限并启用逐项日志重跑。首轮超时保存在 `scm-selection-sourcecontrol-tests.log`，不能当作通过，也不据此宣称 SSH 卡死。重跑结果独立记录。

完整 sourcecontrol 包重跑 PASS（318.299 秒，`scm-selection-sourcecontrol-full-tests.log`）。包含真实 SSH index 事务/恢复/worktree 隔离（91.85 秒）、SSH Git 操作（66.12 秒）、merge/cherry-pick/revert/rebase Continue/Abort 及外部状态/锁/恢复点保护。Windows POSIX executable mode 用例明确跳过；符号链接作用域用例因当前进程缺少创建链接权限跳过，不能当作对应平台语义已验证。测试正常退出，临时防待机请求释放；此前超时日志保留。

SCM 树形列表本地批次：固定上游 scmDir/treeRows/toggleDir 与 TestTreeRows 来源见 UPSTREAM.md。接入目录排序/单子目录压缩、分组隔离折叠、持久 ScmTree 偏好、按 key 保持选择及缓存投影；目录 Space 不写 index，文件继续共享 Changes。最终相关回归 `scm-tree-snapshot-tests.log` PASS（50.962 秒），含本地与真实系统 OpenSSH 回环树形目录、共享 Changes 分层、提交预览/锁栏、分组刷新和 Space 暂存/恢复/脏缓冲保护；tagged `go vet ./cmd/mana` PASS。早期两次树形等待失败是测试误以绝对路径匹配相对 diff input，修正后按目标正文等待，并保留原 index 字节断言。`scm-tree.png` 检查实际加载的目标 diff 与列表布局。

此批只改 SCM 列表/偏好，未重新运行系统终端 smoke；此前 smoke 不作为此批新包证据。尚未运行当前全部应用测试、实体 Mac/Linux/远程主机或与 Mayoi 同机完整性能对照，完整 parity 仍未完成。不提交、不推送、不触发云端构建。

该源码快照三平台完整分发构建通过，含原生库、资源及许可证：Windows x64 20,634,379 B（20.634 MB），macOS arm64 18,964,509 B（18.965 MB），Linux x64 20,277,434 B（20.277 MB）。Windows MANA.exe SHA-256 `DCE25EDD492767C6EA0E0E3F8F5C9EF9BA458C0DEA81CCDBB5ED863CAF9157A1`。Mac/Linux 为交叉编译，不算实体设备运行；体积仍需持续优化。

用户已要求按实质阶段集中更新：本文件记录本地工作，不自动提交/推送小版本，不自动触发或重试 GitHub Actions。上次已发布提交为 3542198（0.42）。

CI 本地配置改为 workflow_dispatch；同分支取消旧手动任务；默认不上传产物，需要时保留三天。actionlint v1.7.7 本地检查 PASS，无云端 runner。远端旧 workflow 尚未因本地更改而改变。脚本增加 OutputRoot，支持将阶段测试包与历史验证包分开。

外部 Git 元数据刷新来源与适配见 UPSTREAM.md。初版 Go 编译检查与 tagged vet PASS；真实外部提交后 marks 自动清除、refs 更新、脏缓冲/另一 worktree 保持、非最大时间变化、packed refs 删除、取消/过期结果和隐藏工作区回归 PASS（12.529 秒），vet PASS。真实系统 OpenSSH 的取消单次 StatUnderContext 后连接仍可读取 PASS（2.402 秒）；完整远程应用回归加入外部提交后标记自动清除，PASS（67.436 秒），vet PASS。

首批阶段完整应用测试冻结 SHA-256 CF341F637E170B2AC649A94340BE1AB9413585C51BE3FB59FDDD2BC5336613D3，app-tests.log 全量 PASS；随后 remote 包全量 PASS（6.040 秒），包含实际 SSH 转发/重连及本次 StatUnderContext 取消。Windows 上游 POSIX fake-host 用例明确跳过，不替代 macOS/Linux 主机验证。验证进程正常退出，临时防待机请求释放，不改变永久电源设置。

首批独立 build/local-stage 完整分发构建通过：Windows x64 19,916,560 字节（19.917 MB），macOS arm64 18,367,986（18.368 MB），Linux x64 19,583,167（19.583 MB）。Windows release SHA-256 D8D7A5D35ABF58A3B6F9E013772E48EE695564B1880B108E8E387D7C4D94A746。Mac/Linux 为交叉编译，当前阶段没有云端或物理设备验证。原 0.42 构建保留。

随后补齐新建/移除嵌套仓库的重新绑定：最初测试发现原仓库缓存未失效，修正对应文档/SCM；首轮断言在异步重读完成前检查，后续往返检查又等待了隐藏编辑器，分别改为等待实际重读、回到 Files 后检查。真实往返现 PASS，同时保留脏文本与提交草稿、清除旧 amend/确认状态；实际 SCM 读取完成后人为延迟发布，旧 generation/旧 Git dir 两种迟到结果均拒绝。全部 metadata/迟到查找测试 PASS（19.565 秒），tagged vet PASS。后续最终快照回归、分发与 smoke 单独追加，首批记录不覆盖后续修正。

隔离复核进一步收紧重新绑定：父观察器只更新当前作用域或已知归属原仓库的别名，不把独立嵌套仓库当作父仓库缓存清空；blame 只随真正受影响的文档失效。新增独立子仓库草稿/确认/身份保留回归。metadata 与迟到 SCM 全部再次 PASS（19.993 秒），vet PASS。

仓库重新绑定后的相关冻结程序 SHA-256 1F6DDEBB7A9CA4DE202A0591A82236D7433B787B2C4B7E59ECC5776093EF1B1D，repository-final.log 全部 PASS：metadata/迟到 SCM、编辑器变更、blame、Open Changes/宏、SCM 提交/撤销/文件/index/hunk/Continue/Abort/目录保护、会话实时 diff、实际 OpenSSH（63.51 秒）。之后独立子仓库范围收紧由上述 19.993 秒定向全包及 vet 验证，未将前一冻结程序误作最后范围修正的二进制。

当前阶段三平台完整包已重建：Windows x64 19,919,653 字节（19.920 MB），macOS arm64 18,368,071（18.368 MB），Linux x64 19,583,188（19.583 MB）。最终 Windows release SHA-256 791B89F69D272F0B527EA64886B591865BDC8813B93F7CBBF5573EEC832AF18F。均为本地构建；Mac/Linux 交叉编译不计物理设备验证。

最终本地 Windows 包原生 smoke 全项 PASS（build/local-stage/native-smoke.json，21:32:44–21:33:40 JST），独占运行。双 Ghostty、真实 bell/OSC 与后台项目注意力、自动 diff、编辑/替换、hunk/恢复/回滚、源目录保护、Commit & Push 绑定、预览/Vim/主题和终端生命周期闭环保留。仅 codex --version CLI 探针，无付费模型。此结果验证本地快照，不是 GitHub 发布或完整 Mayoi parity。

尚未完成完整 Mayoi 功能/性能或平台实机验证。未保存缓冲实时 diff、近视口懒读、独立/混合 diff 标签、多窗口/CLI、更多 index 形态与其他清单项继续迁移；当前功能仍需最终相关回归、完整分发测量与原生 smoke。

## 后续本地批次：实时缓冲与按需 diff（验证中）

已接入 staged/working/history 的共用按需队列；工作侧使用不可变编辑器快照，历史侧固定首父/目标提交。四个并行读取、目标和近视口优先、150 ms 合并，取消和版本保护；取消旧整批 2000 文件/8 MiB 读取路径，单侧文本仍限制 64 MiB。文件比较结果分片复用，非活动缓存按估算 128 MiB 回收，不代表已证明总峰值内存有界。

前一轮实时缓冲/定位回归 PASS（24.840 秒）；100k CRLF/Unicode 未保存缓冲测试 PASS，局部样本约 266.8 ms，不是完整上游性能对照。当前新增历史按需测试及远程/定位回归正在运行。此前原生 smoke、二进制 SHA 与三平台大小均只证明前批元数据观察源码，尚未验证本批源码，不能复用为本批发布证据。

历史队列接入后，TestSCMSourceGroupsHistoryAndReadOnlyVersions、TestSCMLive*（含 40 文件历史按需/不可变、2005 文件清单、100k CRLF、迟到/关闭及缓冲 Undo）、TestSCMRemoteVersionsAndFolderScope、TestOpenChanges* 与上游 30 文件定位场景全部 PASS（43.165 秒）。go vet -tags mana_bundled ./cmd/mana ./internal/mayoi/review ./internal/mayoi/git PASS。首次运行暴露测试构造的 nil context，已增加 Background fallback 并复测通过；未运行付费模型或云端 Actions，未推送。

补充包级回归：internal/mayoi/review 全量 PASS（0.732 秒），internal/mayoi/git 全量 PASS（58.620 秒）；git diff --check 无错误。当前批次仍未构建新的完整分发或运行原生 smoke。

真实 OpenSSH 应用回归新增 staged 与更新未保存缓冲双层显示、磁盘/index 不写及 dirty guard。首轮发现同一 diff 刷新插入/删除前方行后光标留在旧偏移；修复模型发布按行键重新绑定 cursor，并让显式 reveal 等待最新 SCM 状态/清单。新增行内和左右布局的模型发布测试 PASS（6.228 秒）；SSH 综合、本地 live/定位与上游 30 文件场景复测全部 PASS（100.807 秒）。历史未加载删除文件头也按提交侧删除状态判断，避免误作当前可打开文件。当前全量测试与 vet 另行运行，结果不提前宣称。

本批三平台完整分发已构建：Windows x64 19,985,300 字节（19.985 MB），macOS arm64 18,420,166（18.420 MB），Linux x64 19,649,347（19.649 MB）。含原生库、资源及许可证；Mac/Linux 仍仅交叉构建。Windows release SHA-256 A9F60A37A968DFFCFB82FB383275866AF4B9130D7E76FF39E7634F7C073C1633。当前源码清单 SHA-256 5434F0771A09E34D43FCC14E8003CCCE9365D90F12D49BA35638621810B158F2（build/local-stage/live-source-hashes.json），不包括本记录后续追加文字。

本地 .tools/mayoi-baseline 是解包快照，没有独立 Git 元数据；不能用其目录下 git rev-parse 得到的父仓库 HEAD 证明上游版本。本批另从 GitHub 固定 119343b4458453c0a52f9bce8238fc5903cd9eff 读取 cmd/mayoi/diffview.go、git_test.go、git.go，逐一规范换行后与本地快照比较，全部一致；只读核对记录在 build/local-stage/upstream-source-check.json。

本批 go test -tags mana_bundled ./... -count=1 -timeout=15m 全量 PASS（应用 446.700 秒、sourcecontrol 343.120 秒、workspace 348.527 秒，其余包也通过，完整输出 live-full-tests.log）；go vet -tags mana_bundled ./... PASS（live-vet.log）。临时防待机请求已随测试进程释放。没有付费模型调用、云端执行或 GitHub 推送。原生 smoke 随后独占运行，结果单独记录。

上述 Windows release 独占原生 smoke 全项 PASS（native-smoke-live.json，22:28:31–22:29:28 JST，进程 exit 0）：真实双 Ghostty、bell/OSC/后台注意力、自动 diff、保存/替换、hunk/恢复/回滚、源目录隔离、主题与运行中终端、Vim/Markdown/SVG、终端分栏/关闭重开。只运行 codex --version CLI 探针，没有付费模型调用。此 smoke 证明新包保留既有原生流程；本批实时 SCM/历史懒读专属断言由前述原生 UI Tester 和实际 SSH 自动测试覆盖，不能据此代替 macOS/Linux 实机验证或完整性能对照。

SCM 宽窗与窄窗渲染回归分别 PASS（2.919/2.867 秒）；原生 UI Tester 截图 live-scm-wide.png、live-scm-narrow.png 已实际查看，行内 staged/unstaged 分区、实时缓冲提示、Previous/Next 与 Open file 均可见，未发现遮挡。此截图是 Tester 渲染，不能冒充平台物理 GUI/IME 验证。最终 git diff --check 无错误，所有改动留在本地。

## 后续本地批次：独立 diff 标签（验证中）

来源见 UPSTREAM.md。SCM Keep diff in editor 保留 all/file/commit 选择，每个标签单独取消上下文、live 队列、review ID 与布局，仓库状态查询共用。接入文件/终端/diff 命令焦点与循环、跨栏移动、锁栏目标、关闭重开、Diff/Layout/Full 元数据恢复；历史评论按标签所属 commit 绑定。关闭文本保留仍存在的 diff，空分栏按规则移除，迟到读取不得恢复已关闭标签。原 SCM 预览在隐藏后停止读取，避免重复工作/快捷宏等待。完整跨类型拖放、任意排序与 diff 滚动位置持久化还未完成。

首批独立标签/恢复/磁盘与 index/评论绑定测试 PASS（10.555 秒）；补关闭后的 queued-read 与现有 live/定位/锁栏相关回归 PASS（40.978 秒），vet PASS；原 SCM 停止后台读取修正后专项再次 PASS（11.701 秒）。diff-tabs.png 已实际查看，两栏分别显示历史提交与当前未保存内容，工具按钮可见；是原生 UI Tester 截图，不能替代各平台物理设备验证。

新增 SSH 流程首轮在旧测试按“所有列都只有文本”关闭时触发 nil 文档调用；改为仅关闭实际文本视图，断言保留远程 diff，并增加 closeFile 空/关闭工作区保护。SSH 修复复测与后续构建尚在运行。前批全量测试、SHA、19.985 MB 和 smoke 只属于前批源码，不证明本批。

独立 diff 的真实 SSH 应用复测 PASS（76.973 秒），全仓库 tagged vet PASS。保留后隐藏 SCM 的额外读取已停止；局部新增旧 settings.Tab.Split 清除回归，Auto 不再被旧标记覆盖，独立标签专项复测 PASS（12.567 秒），app vet PASS。完整应用测试的冻结程序启动于此两行兼容修正之前，后者由专项单独覆盖，完整结果待追加。

本批最终源码清单 SHA-256 5DE89580A2CB4F44C616F95BA5CEC140EDCF5DFBBB42F271B7FE24FB8F521AA9（diff-tabs-source-hashes.json）。三平台包重建：Windows x64 20,017,655 字节（20.018 MB），macOS arm64 18,437,833（18.438 MB），Linux x64 19,682,726（19.683 MB）。Windows release SHA-256 ADB40BF17429015B07637E3E715E62138313E1DF1C67F753E81E171B8894C9C1，Mac/Linux 仍仅交叉构建。columns.go、tabs.go、reopen.go、columns_test.go、app_test.go 均从固定 GitHub 提交取回，与本地快照规范换行后完全一致（diff-tabs-upstream-check.json）。

完整应用回归 PASS（439.564 秒，diff-tabs-app-tests.log）：覆盖所有应用用例，包括新增独立标签、关闭迟到结果、恢复、现有 Git 元数据/保护、宏/评论/终端/会话和真实 SSH（69.53 秒）。如前所述，该冻结程序编译于最后旧 Split 清除修正前；该兼容修正另有 12.567 秒专项与 vet 通过，最终分发已包含修正。当前最终包原生 smoke 正独占运行，结果不提前宣称。

最终 Windows 包（ADB40BF17429015B07637E3E715E62138313E1DF1C67F753E81E171B8894C9C1）独占原生 smoke PASS（native-smoke-diff-tabs.json，22:54:02–22:55:00 JST，exit 0），双 Ghostty、真实 bell/OSC/后台提醒、自动 diff/保存/替换、hunk/Undo/回滚/源目录保护、终端位置与关闭重开、主题、Vim/Markdown/SVG 均通过。该 smoke 覆盖新分发保留既有原生流程，独立 diff 具体交互由前述 UI Tester/真实 SSH 测试证明；没有付费模型、云端任务或推送，临时防待机请求释放。完整 Mayoi 基线仍未达成。

## 后续本地批次：默认 Open Changes 与位置恢复（验证中）

Open Changes 直接复用未锁栏中的独立 Changes，保留 SCM 手动入口；明确目标定位优先于已保存位置，等待最新清单/模型后才允许返回文件。默认打开/宏/30 文件/实时缓冲初版相关回归 PASS（34.078 秒）。补锁栏复用、普通目录与 clean 文件场景后，普通目录测试首轮误用了自带 Git 的 keyEditor 夹具；换为真正普通目录复测 PASS（7.669 秒）。代码已传播仓库错误并取消不能完成的 reveal，避免宏无限等待。

复用 Mayoi columns.go splitRight/restoreTab 的 diff 布局和完整行模式；新增文件/层/行号/像素锚点，目标懒读后恢复。MyGo ListState 增加选择使用的 ViewPosition/RestorePosition，不复制内部 handle；既有滚动请求分支保持。设置只添加可选位置字段，不存代码正文，保留旧 Split 迁移逻辑。原生列表小数像素/非法值/短内容 clamp 与实际 diff 关闭重开、Split Right、重启回归 PASS（8.234 秒）；另补显式 Open Changes 覆盖旧位置、越界/非有限值和正文不持久化检查，组合回归运行中。前批全量、20.018 MB 和 smoke 不作为本批源码的证据。

默认打开/位置/原生列表/实时 diff/独立标签/真实 SSH 的组合回归全部 PASS（117.291 秒）；settings 全包 PASS（1.391 秒）、review 全包 PASS（0.028 秒），全仓库 tagged vet PASS。补旧 ScrollTo/ScrollIntoView/ScrollToEnd 请求兼容实际 UI 回归 PASS（6.217 秒）；补 Full=true 的 Split Right 复制和关闭/重启/显式定位复测 PASS（8.249 秒）。本批没有重跑前批完整应用套件，不将前批 439.564 秒记录冒充本批全量结果。

当前源码清单 SHA-256 83CE61728826DBA76AFCBACD7ECFFCA38866C856C278373196848025D1A353A7（default-diff-source-hashes.json）。三平台完整分发构建 PASS：Windows x64 20,030,591 字节（20.031 MB），macOS arm64 18,455,169（18.455 MB），Linux x64 19,695,662（19.696 MB）；Windows release SHA-256 850ED9EFF6F6FCE8D926DCF6EF1DEF6A688758FAECAE121B44A3B8417CC4F1BB。包含原生库、资源和许可证；Mac/Linux 仍仅交叉构建。最终全仓库 vet 与 Windows 包原生 smoke 独占执行，结果另记。

最终全仓库 vet PASS；上述 Windows release（850ED9EFF6F6FCE8D926DCF6EF1DEF6A688758FAECAE121B44A3B8417CC4F1BB）原生 smoke 全项 PASS（native-smoke-default-diff.json，23:11:18–23:12:16 JST，exit 0）。独占运行，真实双 Ghostty、bell/OSC/后台注意力、自动 diff、保存/替换、hunk/Undo/回滚、源目录与项目关闭保护、终端/主题、Vim/Markdown/SVG 均保持。新默认打开和位置细节由原生 UI Tester/实际 SSH 组合测试覆盖，smoke 不冒充完整 Mayoi 性能对照或 Mac/Linux 实机验证。未运行付费模型、未触发云端任务、未推送；临时防待机请求已释放。

## 后续本地批次：混合标签（验证中）

固定上游来源及适配见 UPSTREAM.md。统一文本/终端/diff 顺序，覆盖显示、循环、原位置重开、序列化/恢复；内部拖放支持标签前、中间列、两侧新列与重复视图合并。作用域/迟到/关闭保护保留。主视图关闭后仍存在的共享缓冲继续进入 live diff。首次文本打开就建立列，迟到 nil 目标不能替换现有列。图片、外部系统文件、面板拖放和完整菜单未在本批完成。

初批现有导航/分栏/锁栏回归 PASS（22.308 秒）。实际鼠标重排/循环/原位重开/无进程恢复/过期投放拒绝/共享脏缓冲回归 PASS（11.421 秒）；边缘新列拖动首轮在下一帧区域绘制前查找，测试补一个原生拖动帧后 VT/generation/输入保持场景 PASS（7.598 秒）。相关终端/锁栏/后台脏确认/异步打开组合 PASS（17.732 秒），统一关闭与分栏/位置组合 PASS（24.629 秒），vet PASS。稳定 30 标签的顺序查询 AllocsPerRun=0，成员新增/删除可见；该专项和全部混合测试 PASS（14.002 秒），vet PASS。这只是局部热路径，不作完整 Mayoi 性能对照结论。渲染/顺序缓存清理关闭引用后启动完整应用测试，结果待追加，不提前宣称。

首轮完整应用测试完成（439.622 秒），发现三处：图片切换回图片失败；排队按键测试直接修改 f.active、未同步新列的活动文档；缺失文件测试仍要求无列而不是一个有效列。后两项改用实际激活 API 与“一个有效列且无空列”的断言，未减少文档/项目隔离检查。修复图片循环，并补图片可见时不暴露/关闭隐藏终端。三项定向复测 PASS（11.281 秒）；混合标签、全部 Image/Reopen、排队键、终端焦点、锁栏组合 PASS（29.902 秒），全仓库 vet PASS。首轮其余应用用例通过，包括实际 SSH、回滚保护、Commit & Push 原仓库绑定、终端退出期间保护等。未将首轮失败的完整日志描述为全量 PASS；完整日志 mixed-tabs-app-tests.log 保留。

首批构建为修正前快照（Windows 20.062 MB，SHA 64322E4E58A4E00A957FC00477EB0E11A47096A05281A99D310FB4A2C0731F7D），不用于最终验证；后续重新构建和原生 smoke 单独追加。固定上游 view.go 已从 GitHub 对应提交读取并与本地快照规范换行比较，一致（mixed-tabs-upstream-check.json）。

重排后的 mixed-tabs.png 已实际查看（原生 UI Tester），文本/终端/diff 标签、脏标记与 staged/unstaged 内容可见；截图捕获回归 PASS（7.990 秒）。修正后最终全仓库 vet PASS。最终源码清单 SHA-256 EBC8C7A53DA6CDE569280E873638B5571022CDD0E758D70A9B04C41D93E073D8（mixed-tabs-final-source-hashes.json）。最终三平台完整包：Windows x64 20,062,115 字节（20.062 MB），macOS arm64 18,472,981（18.473 MB），Linux x64 19,725,138（19.725 MB）；Windows release SHA-256 3CA6353D74B089E94A80F75607879ACE0D30870A1228FD334E9CF039E015CB70。Mac/Linux 为交叉构建，当前 Windows 原生 smoke 另记结果。

最终 Windows release（3CA6353D74B089E94A80F75607879ACE0D30870A1228FD334E9CF039E015CB70）独占原生 smoke 全项 PASS（native-smoke-mixed-tabs.json，23:44:20–23:45:17 JST，exit 0），真实双 Ghostty、bell/OSC/后台注意力、自动 diff、保存/替换、hunk/Undo/回滚、源目录/项目关闭、终端位置/关闭重开、主题与 Vim/Markdown/SVG 保持。新混合拖动具体交互由前述实际 UI Tester/原生 VT 连线测试证明；原生 smoke 不替代图片/面板拖放的后续迁移或完整性能对照。没有付费模型、云端任务或推送；临时防待机请求释放。最终 git diff --check 无错误。

## 后续本地批次：终端面板拖放与首组性能对照（验证中）

来源见 UPSTREAM.md。面板芯片可拖入编辑区顺序/边缘新列，编辑区终端可拖回面板；没有可见面板时，只为终端拖动显示临时投放区。复用原 VT 和 session，不启动新进程。已关闭、外目录和无效所有者拒绝，普通文件不被面板接收。移回面板清理空的非锁列；Ready shell 显示 Start shell，不自动运行。原生 VT 连线往返、generation/attention/输入/脏缓冲保持及 Ready/拒绝回归 PASS（8.776 秒）；面板/混合/锁栏/退出保护组合 PASS（30.412 秒），vet PASS。收紧所有者校验后的最终面板/混合/VT/退出组合 PASS（33.780 秒），全仓库 vet PASS。

同机固定 Go 的 Mayoi/MANA fuzzy 核心对照已完成，两种执行顺序、每查询六个样本，来源与数据见 docs/performance-local-stage.md；只是匹配核心，不能冒充完整 Mayoi 产品性能。原始日志和来源核对留在忽略的 build/local-stage。前批 20.062 MB 和 smoke 不是本批源码证据，最终构建/原生验证另记。

空工作区补充回归发现：渲染时立即建立默认列会改变异步打开/重开的来源列，使重开、共享缓冲和宏失败。已移除该副作用：无文件时仅在终端拖动期间提供编辑区投放目标，投放提交并复核工作区、布局及所有权后才创建列。布局恢复中或失败时不接受该投放。实际 UI 拖放验证空工作区仍向原 VT 输入，generation 保持。最终 TestTerminalPanel/TestFileLayout/TestReopen/TestMixedTabs/TestLockedColumn/TestMultipleTerminalColumns 组合 PASS（38.609 秒），全仓库 tagged go vet PASS。沙箱内首轮因临时 Git config 写入受限而失败；使用本地正常权限运行后取得上述结果。

修正后的完整分发构建 PASS：Windows x64 20,068,883 字节（20.069 MB），macOS arm64 18,490,245（18.490 MB），Linux x64 19,733,954（19.734 MB）；测量含当时随包文档、资源、原生库和许可证。Mac/Linux 仅交叉构建。Windows exe SHA-256 0297E88DAA5A8C6FDBA2EE06908782DEFB823F8F51C63E784CFE1494EBEEE37E，独占原生 smoke PASS（native-smoke-panel-drop-final.json，2026-10-19 00:16:39–00:17:38 JST，exit 0）。真实 Ghostty、bell/后台提醒、自动 diff、hunk 与回滚保护等报告项通过；空工作区拖放细节由上述原生 UI Tester 用例证明。未运行付费模型或云端任务，未提交/推送。临时防待机请求已释放。本批未宣称完整 Mayoi 基线达成。

## 后续本地批次：图片列（验证中）

面板批次冻结源码的完整 go test -tags mana_bundled ./... -count=1 -timeout=15m 全部 PASS（应用 518.209 秒，sourcecontrol 370.429 秒，workspace 376.134 秒）；日志 panel-drop-final-all-tests.log。包括真实 SSH 及 Git/会话保护；由于该程序在图片修改前编译，不作为图片源码的完整回归证据。

来源与修改见 UPSTREAM.md。固定提交 cmd/mayoi/columns.go 与 GitHub 原文件规范换行核对一致（image-columns-upstream-check.json）。图片加入混合标签的排序、选择、关闭、拖放、合并和布局恢复；分栏共享解码源，创建独立 View。后台可见图片不能被缓存淘汰；最后一个同路径视图关闭才取消观察。图片/布局/重开/混合/面板/锁栏初步组合 PASS（47.988 秒）。新增多列用例首轮发现旧图片焦点抢回，改为只由当前列完成焦点请求，避免渲染旧视图时重新激活其列；新增实际拖动/独立缩放/合并/重开/重启两项 PASS（10.062 秒）。继续运行更大组合与 vet，结果另记。面板批次的完整测试进程使用更早冻结源码，不代表图片源码全量通过；旧分发与 smoke 不用于本批。

当前图片源码扩大组合 PASS（66.379 秒，TestImage/TestFileLayout/TestReopen/TestMixedTabs/TestTerminal/TestLockedColumn/TestLockLast/TestColumnLock/TestSplit/TestMoveText/TestMacroStops），覆盖实际图片与终端拖动、关闭/退出、共享文档及锁栏，tagged go vet ./cmd/... ./internal/... PASS。异步打开文本完成前仍保持图片焦点，不将旧隐藏文本暴露为可编辑文档。当前图片分发与 smoke 另测。

实际双栏画面 image-columns.png 已查看：左右图片、混合标签与 150%/100% 独立缩放可见；截图回归 PASS（7.553 秒）。补终端移出只剩图片的列时按混合顺序选择相邻标签，图片/全部 Terminal/MixedTabs/MultipleTerminalColumns/AgentColumn 组合 PASS（34.525 秒），vet PASS。增加图片实际边缘拖动新列、返回后不留空列，用例 PASS（8.989 秒）。最终源码清单 SHA-256 D156D2FF90608D6F4F863821E1D700F4740E396A2E9CB12946FBCEE679900DC3（image-columns-final-source-hashes.json）。

初版图片包 smoke PASS（native-smoke-image-columns.json，00:28:21–00:29:20 JST，6B4263ADB4257C45E4A2A49D78EB13609F78F20E6FA7FA16D79726334CBFC608），编译在最后终端邻居选择修正前，不能冒充最终包。重建后的完整包：Windows x64 20,082,842 字节（20.083 MB），macOS arm64 18,491,340（18.491 MB），Linux x64 19,747,401（19.747 MB），均包含构建时的原生库/资源/许可证/文档；Mac/Linux 仍仅交叉构建。最终包 smoke 结果另记。

最终 Windows exe SHA-256 629ACEBA38099564B4A975AD9DE89D55A1DBA484402C0B0C1E8CAFFDDF055385，独占原生 smoke 全项 PASS（native-smoke-image-columns-final.json，2026-10-19 00:31:02–00:31:59 JST，exit 0）。保留真实 Ghostty/bell/后台提醒、自动 diff、保存/替换、hunk/Undo/回滚、源目录与项目关闭、主题/Vim/Markdown/SVG 流程；图片多列细节由前述 UI 测试证明。未启动付费模型、未调用云端构建、未提交或推送；临时防待机请求已释放。当前图片源码完整回归另行执行，不将面板旧源码的全量结果当作当前通过。

上述图片批次完整回归全部 PASS（go test -tags mana_bundled ./cmd/... ./internal/... -count=1 -timeout=15m，应用 521.905 秒，sourcecontrol 357.260 秒，workspace 367.557 秒）；日志 image-columns-final-all-tests.log。测试程序在后续终端 Split Right 修改前编译，覆盖图片批次而非终端新分栏代码。临时防待机请求已释放。

## 后续本地批次：终端 Split Right（验证中）

来源见 UPSTREAM.md。在当前终端同目录创建独立 shell，不复制 agent/VT；8 列/16 shell 容量拒绝不改布局。启动失败清理新增 shell/空列、还原权重和来源焦点；关闭/替换 generation 的迟到结果不写旧状态，后台失败不激活其他工作区。启动结果回调在 UI 线程执行，既有 launch 使用 nil 回调。SSH 无法准备命令时明确失败，拒绝空命令使终端库回落默认本地 shell。

初版三个分栏用例 PASS（11.873 秒），终端/独立 shell/布局/图片/混合/重开组合 PASS（74.914 秒），vet PASS；最后补充的 SSH 空命令防护与迟到回调用例另测。实际 loopback OpenSSH 测试首次因夹具仅接受 pty-req、实际使用管道而没有 CR→LF 转换，命令未执行；改测试输入为 LF。下一次已获得计算生成的输出标记与正确目录，但 Windows fixture 的交互 shell 输出 C:/ 路径、批量探针输出 /c/，路径断言失败；仅按夹具映射调整测试预期，不修改应用路径逻辑。结果继续追加，不将这两次失败描述为通过。

最终全部 TestTerminalSplit 用例 PASS（15.471 秒）：真实本地 shell、原 agent VT/输入/generation/提醒、失败恢复、容量拒绝、关闭 generation 的迟到失败，以及真实 loopback OpenSSH 的执行标记/工作目录和断线拒绝。tagged go vet ./cmd/... ./internal/... PASS。Windows SSH 测试主机使用 Git Bash 管道模拟 POSIX，不等同 Linux/macOS 的真实 PTY 实机验证。最终包构建与原生 smoke 另记。

最终源码清单 SHA-256 E5ACFCC4E8A0A73E3C82B1E18E4CD7DE5FA9A094D50E4699F33972BC2624F357（terminal-split-source-hashes.json）。三平台完整包构建 PASS：Windows x64 20,088,121 字节（20.088 MB），macOS arm64 18,508,619（18.509 MB），Linux x64 19,752,168（19.752 MB），包含构建时的资源/原生库/许可证/文档；Mac/Linux 仅交叉构建。Windows exe SHA-256 F4772FF7417CE654FE027CB3AB2B7C938C676245785C6580DD9B561A63F9E7C1，原生 smoke 独占运行，结果另记。

上述最终 Windows 包原生 smoke 全项 PASS（native-smoke-terminal-split.json，2026-10-19 00:43:47–00:44:45 JST，exit 0），启动结果封装仍保留真实双 Ghostty、bell/OSC/后台注意力、自动 diff、保存/替换、hunk/Undo/回滚、源目录和项目关闭保护及主题/Vim/Markdown/SVG。终端 Split Right 的创建/失败/SSH 细节由前述真实进程与 UI 测试证明；不将通用 smoke 冒充所有新细节或 Mac/Linux 实机验证。没有付费模型、云端任务或提交/推送，临时防待机请求释放。当前源码完整回归另行运行。

终端分栏批次完整回归全部 PASS（应用 522.871 秒，sourcecontrol 353.578 秒，workspace 363.897 秒，terminal-split-all-tests.log）；包括新增真实 shell/loopback SSH 和既有会话/Git/恢复保护。该测试程序在后续标签菜单修改前编译，不能作为菜单源码的完整回归。临时防待机请求已释放。

## 后续本地批次：标签菜单与活动标签定位（验证中）

固定 Mayoi tabs.go/columns.go/sidebar.go 与 GitHub 固定原文件规范换行比较一致（tab-menu-upstream-check.json），来源和修改见 UPSTREAM.md。标签选择变化时滚入视野，手动横向滚动不被每帧拉回；空列与移除文档释放旧 revealed 引用。右键接入关闭/关闭其他/关闭全部、锁栏、分栏/列移动、终端面板/锁定右列、预览/源码、Open Changes/Open File、文件树/文件管理器定位和复制路径。外部系统文件拖入、瞬态预览标签等仍继续迁移，不宣称全部标签功能完成。

关闭其他保留不能自动保存的最后脏视图；自动保存先等待现有安全保存结果，保存期间新编辑保留。关闭全部逐个 Save/Discard/Cancel，跳过已移出原列的视图，失败或取消停止；迟到菜单动作不作用于已切换工作区。首组实际菜单/横向滚动 PASS（12.662 秒）。扩展文件树测试首轮因异步菜单尚未执行时 treeRow=-1 的测试条件触发越界，补合法行号检查后，全部菜单/定位/冲突/保存期间新编辑/工作区保护 PASS（17.726 秒），vet PASS。

扩大混合标签/图片/全部 Terminal/布局/重开/分栏/锁栏/宏组合 PASS（73.953 秒），tagged vet ./cmd/... ./internal/... PASS。实际菜单的 Show Preview/Show Source、Split Right、合并移动和 Move to Panel 用例 PASS（7.869 秒），未调用付费模型；tab-menu.png 为原生 MyGo Tester 渲染，供布局检查。新分发与 smoke 另测，旧包结果不沿用。

已查看 tab-menu.png：标签与编辑器布局可见，但 Tester 的图像不包含原生 popup 菜单窗口，不能把它作为菜单外观的实机证据；菜单项与行为由 RightClick/ChooseMenuItem 用例证明。保存期间新编辑用例关闭后续独立 debounce 保存，只断言已启动的关闭保存不会丢弃新内容，避免计时导致测试歧义。

最终菜单/滚动用例复测 PASS（20.690 秒）。最终源码清单 SHA-256 C8783D944F23FD1264CE9D95C85739C9C85D34AAA74FD41E1212006B789554D2（tab-menu-source-hashes.json）。完整三平台分发构建 PASS：Windows x64 20,136,691 字节（20.137 MB），macOS arm64 18,542,981（18.543 MB），Linux x64 19,802,274（19.802 MB），包含构建时的资源、原生库、许可证及文档；Mac/Linux 仍仅交叉构建。Windows exe SHA-256 891257D6A0025F84D4B5E0C2F2B43F94E4A4157286AC41333DEE25A3A4F1AEE4，原生 smoke 独占执行，结果另记。

上述初版包原生 smoke PASS（native-smoke-tab-menu.json，2026-10-19 11:35:36–11:36:36 JST，exit 0），编译在下面的单标签关闭意图补充前，不作为最终修正的证据。

复核发现原单标签 Close → Save 只保存但未关闭，补可见工作区帧内 finishPendingTabClose；无新编辑且原视图仍被持有时完成关闭，不在后台 IO 回复中切换/关闭其他工作区。批量等待视图已移出原列时取消旧关闭意图。菜单/重开/共享编辑/后台脏提示组合 PASS（30.638 秒）；补 Save 后移列保护后最终组合 PASS（31.252 秒），tagged vet PASS。最终分发重新构建与 smoke 另记，未沿用初版通过结果。

最终修正源码清单 SHA-256 CCC3AE6FF21DD0A8E6DD08DCDE8EA09B0FE96B4816B9F18CAC4C0ADE4949F704（tab-menu-final-source-hashes.json）。重新构建完整包：Windows x64 20,137,436 字节（20.137 MB），macOS arm64 18,543,214（18.543 MB），Linux x64 19,802,507（19.803 MB），含当时的原生库/资源/许可证/文档。Mac/Linux 仅交叉构建。最终 Windows exe SHA-256 D0A9E52F5A161B7B7EED69823C47820569714526DEF00C55453D69D580F2879E，独占原生 smoke 全项 PASS（native-smoke-tab-menu-final.json，2026-10-19 11:41:02–11:42:00 JST，exit 0）。既有双 Ghostty、bell/OSC/后台提醒、自动 diff、保存/替换、hunk/Undo/回滚、源目录和项目关闭、主题/Vim/Markdown/SVG 保持。新菜单与单标签保存后关闭的细节由上述原生 UI Tester 用例证明，通用 smoke 不冒充所有新交互或弹出菜单视觉验收。未启动付费模型、云端构建或提交/推送，临时防待机请求释放。当前源码完整回归另行运行。

上述标签菜单批次完整回归全部 PASS（应用 568.109 秒，sourcecontrol 366.460 秒，workspace 375.654 秒，tab-menu-all-tests.log），包含单个保存后关闭、批量保存/移列/冲突、真实 SSH 和既有保护。程序在后续项目图标修改前编译，不作为图标新源码的完整回归；临时防待机请求释放。

## 后续本地批次：项目图标（验证中）

来源和修改见 UPSTREAM.md。projects.go/projects_test.go/viewer_test.go 已与固定 GitHub 提交规范换行核对一致（project-icons-upstream-check.json）。抽取 18 个纯核心上游测试，覆盖候选优先级、HTML/TSX/MyGo 声明、原生应用图标、SVG/PNG/ICO/ICNS、坏图回退、96px 缩小和伪造头拒绝，初轮 PASS（2.207 秒）。初次共享图像整包测试在沙箱内因 OpenSSH loopback 连接被拒绝而失败；普通本地权限复测通过，不将权限失败归为产品通过。

接入 ProjectIcons 偏好/命令和项目栏；同时扫描最多两个项目，其他后台项目继续排队，缺失结果一分钟缓存，关闭/关设置/同路径重新打开拒绝迟到结果。UI 三项回归 PASS（8.476 秒）；核心与共享 imageview（含实际 SSH）PASS（0.386/2.511 秒），vet PASS。图标读取保持上游 64 MiB，既有图片 32 MiB 不变，共用非阻塞常规文件读取。稳定项目列表不重复克隆，不在渲染线程读文件。

新增图标真实 SSH 用例首轮失败，定位为原 POSIX inDir 产生混合分隔符，与 Windows VFS.StatMany 的规范键不匹配。通过 remote.Split/remote.Path 统一路径后核心/图像整包 PASS（3.372/1.994 秒）；扩展远程坏候选回退、源码声明图标与断线后 PASS（7.823/1.923 秒）。这是实际 loopback OpenSSH/Git Bash fixture，不能当作远程 Linux/macOS 实机 PTY 验证。

已查看 project-icons.png，后台项目图标、提醒数字与脏点同时可见；图标关闭恢复缩写，设置持久化和会话保持有断言。扩大 ProjectIcons/ProjectRail/Theme/Settings/Image/FileLayout/Terminal/TabMenu 组合 PASS（57.871 秒），tagged go vet ./cmd/... ./internal/... PASS。最终构建/原生 smoke 另记，旧菜单包证据不沿用。

最终源码清单 SHA-256 E5CFEE6A97FA266F9D1DE7452E7BF8F04D8E2254751E6E568F35FF62DDCFEFEF（project-icons-source-hashes.json）。完整三平台构建 PASS：Windows x64 20,257,131 字节（20.257 MB），macOS arm64 18,645,501（18.646 MB），Linux x64 19,918,106（19.918 MB），包含构建时的原生库、资源、许可证与文档。Mac/Linux 仍仅交叉构建。Windows exe SHA-256 9E39DB91DF491CC5B004A2252A76EB2EFED50E4585E2006EE6F3C47C03306F86，原生 smoke 独占运行，结果另记。

上述最终 Windows 包原生 smoke 全项 PASS（native-smoke-project-icons.json，2026-10-19 11:58:53–11:59:56 JST，exit 0）。保留真实双 Ghostty、bell/OSC/后台注意力、自动 diff、保存/替换、hunk/Undo/回滚、源目录与项目关闭、主题/Vim/Markdown/SVG 既有流程。新图标细节由实际 MyGo UI 渲染/设置/缓存测试及真实 SSH 核心用例证明，不将通用 smoke 冒充所有图标交互或 Mac/Linux 实机验证。未启动付费模型、云端构建或提交/推送，临时防待机请求已释放。当前源码完整回归另行运行。

项目图标批次完整回归全部 PASS（应用 564.086 秒，projectlogo 17.513 秒，sourcecontrol 372.011 秒，workspace 382.965 秒，project-icons-all-tests.log）；该程序编译于后续 Untitled 修改前，不作为新源码全量证据。临时防待机请求释放。

## 后续本地批次：工作区内 Untitled（验证中）

columns.go/app.go/reopen.go 与固定 Mayoi GitHub 原文件规范换行比较一致（untitled-upstream-check.json），来源见 UPSTREAM.md。复用 newDocument/newEditor 与既有共享缓冲、保存快照、Relocate 和安全写入；增加显示标题与稳定无路径渲染键。New File 立即打开内存草稿，Save 路径对话框绑定原文档，Save All 串行提示；取消保留剩余草稿，关闭范围保存等待提示完成。无路径文档跳过磁盘检查、自动保存及其定时器、Git marks/blame、live diff 和重开记录；命名后回到原流程，布局只存已有路径元数据。

首轮四个场景及新建宏中，两项测试在同步建立弹层后未驱动绘制帧便点击输入框而失败；补测试帧后全部通过（14.315 秒），完整 editor 核心 PASS（8.357 秒），vet PASS。扩展实际 loopback SSH 首次保存，连同文件操作/关闭/自动保存/菜单/重开/宏组合 PASS（49.188 秒），tagged vet PASS。增加实际 state.json 不含草稿正文断言后的 Untitled 全组 PASS（16.930 秒）。没有启动付费模型。当前仅覆盖已打开工作区，任意路径/覆盖、无项目窗口和原生选择器仍未完成，未缩减总基线目标。新构建/smoke 另记。

最终源码清单 SHA-256 CDD435EA5419357B2E3735CA64756F7F7BB092C6D508EDDD1E9B43E6E80D40CB（untitled-source-hashes.json）。完整分发构建 PASS：Windows x64 20,268,364 字节（20.268 MB），macOS arm64 18,663,102（18.663 MB），Linux x64 19,927,291（19.927 MB），包含构建时的原生库、资源、许可证及文档。Mac/Linux 仅交叉构建。Windows exe SHA-256 C0BDFB45BA93FC5E54EA3526D05D65F62D7D950E7E1C7778D5D492DA70E19407，原生 smoke 独占运行，结果另记。

最终 Windows 包原生 smoke 全项 PASS（native-smoke-untitled.json，2026-10-19 12:17:29–12:18:28 JST，exit 0），既有编辑器键/IME、真实双 Ghostty、bell/OSC/后台提醒、自动 diff、保存/替换、hunk/Undo/回滚、源目录和项目关闭、主题/Vim/Markdown/SVG 保持。Untitled 具体交互和首次 SSH 保存由前述 UI/真实进程用例证明，不将通用 smoke 冒充无项目窗口/任意路径或 Mac/Linux 实机验证。没有启动付费模型、云端任务、提交或推送，临时防待机请求已释放；当前新源码完整回归另行执行。

Untitled 完整回归已全部 PASS（应用 572.852 秒，editor 19.755 秒，projectlogo 17.388 秒，sourcecontrol 366.842 秒，workspace 379.825 秒；untitled-all-tests.log）。该程序编译在后续 Save As 修改前，不作为 Save As 全量证据。

## 后续本地批次：Save As 与外部文档（验证中）

来源见 UPSTREAM.md；main.go/app.go 已与固定 GitHub 原文件核对一致（save-as-upstream-check.json）。首次下载受沙箱 DNS 限制，正常网络权限只读复核成功。接入异步原生保存选择器、覆盖计划与 WriteSave 指纹复核；保留 Undo、原文件及其他打开缓冲。原生选择器测试注入回调，替换确认按钮由 MyGo Tester 操作；不冒充系统对话框实机验收。

首轮 SaveAs/FileOperations/Untitled/FileLayout/Reopen 组合 PASS（34.022 秒）。扩大外部文档连续保存/关闭重开/重启、元数据与编辑授权保护后，重开用例因测试直接 discard 而未登记关闭历史超时（57.223 秒失败）；改用完整 rememberClosedFile + discard 流程后复测，结果另记。物理 .git 别名用例在无法创建目录符号链接的平台明确 Skip，不作为通过证据。布局只增加可选 manaExternal 路径标记，不存正文，旧越界状态保持拒绝。磁盘检查/blame 使用文档实际根；树已有 Watch 支持项目外父目录，无需另起观察器。

修正后扩大 SaveAs/FileOperations/Untitled/FileLayout/Reopen/Blame 组合全部 PASS（37.467 秒，save-as-final-tests.log），最终 tagged go vet ./cmd/... ./internal/... PASS。目录符号链接用例单独 verbose 证实 Windows 权限不足而 SKIP（save-as-alias-test.log），不计为运行通过。git diff --check 无错误。

最终源码清单 SHA-256 428E9CB07C52EB166F9BBE05D998997877CA90FF3B6977DE8035273854718B47（save-as-source-hashes.json）。完整分发构建 PASS：Windows x64 20,293,760 字节（20.294 MB），macOS arm64 18,697,778（18.698 MB），Linux x64 19,952,687（19.953 MB），含当时原生库/资源/许可证/文档。Mac/Linux 仅交叉构建。Windows exe SHA-256 9CC4DCD5DE08C3AF8845B2F8ACE0EB4DD2F882CA01E9C883492461AEFE815544；本轮独占原生 smoke 与全量回归结果另记，不沿用 Untitled 包的结果。

上述 Windows 包独占原生 smoke 全项 PASS（native-smoke-save-as.json，2026-10-19 12:36:07–12:37:05 JST，exit 0），保留双 Ghostty、bell/OSC/后台提醒、自动 diff、hunk/Undo/回滚、源目录与项目关闭、主题/Vim/Markdown/SVG 既有流程。新 Save As 保护由前述定向 UI/IO 测试证明，不把通用 smoke 当作系统保存对话框或 Mac/Linux 实机验证。没有启动付费模型、云端任务、提交或推送；临时防待机请求已释放。当前源码完整回归已启动，结果另记。

## 后续本地批次：明确选择本地文件（验证中）

Save As 前批完整回归现已全部 PASS（应用 609.341 秒，sourcecontrol 385.587 秒，workspace 396.090 秒，save-as-all-tests.log），含实际 loopback SSH、既有会话/自动 diff/hunk/回滚保护；临时防待机请求随进程 finally 释放。该程序于 Open Files 新代码前编译，不能作为后续投放批次的全量证据。

来源见 UPSTREAM.md，main.go/columns.go/viewer_test.go 已与固定 GitHub 提交核对一致（open-files-upstream-check.json）。增加 Open Files 命令及 Files 工具栏入口，保留原 Open Folder 快捷键；系统多选结果只授权选中文件，其他入口仍使用工作区根。外部图片带独立 readRoot，分栏、重开、布局及后台重载保留该根并重复验证。自动测试注入选择器回调，UI Tester 点击实际工具栏，不声称系统对话框人工验收。

OpenFiles/SaveAs/FileLayout/Image 组合全部 PASS（34.947 秒，open-files-focused-tests.log）。覆盖多选时原脏缓冲、外部文本保存/磁盘刷新、外部图片分栏/关闭重开/重启/重新加载，以及元数据/目录/二进制/内部越界拒绝、关闭项目后的迟到选择结果。Save As 前批全量进程仍在运行，其已编译程序不包含本批新代码；本批扩大标签/重开组合、vet 和分发结果另记。系统文件拖入、无项目窗口和完整多文件异步顺序仍未覆盖，不宣称完整任意文件基线。

扩大 OpenFiles/SaveAs/FileLayout/Image/Reopen/TabMenu/MixedTab 组合全部 PASS（74.363 秒，open-files-expanded-tests.log），tagged vet PASS。复核补同路径图片先普通越界拒绝、再明确选择后成功授权重试，以及完整外部路径标题；OpenFiles 全组再次 PASS（11.913 秒，open-files-final-tests.log），vet PASS。新增命令注册/快捷键组合 PASS（4.087 秒，open-files-command-tests.log）。随后修正外部 Markdown 预览使用文档目录，实际点击相邻文件链接成功，父目录越界和 .git 链接无可点击入口；OpenFiles/Markdown 组合 PASS（17.159 秒，open-files-markdown-tests.log），最终 vet PASS。旧包构建与 smoke 不作为该修正的运行证据；最终分发另记。

最终含 Markdown 修正的源码清单 SHA-256 016A5421A60E6AD1C1777C0FE3FA72F1428C663503E57FE7E8229F5874CAB237（open-files-markdown-source-hashes.json）。完整三平台分发构建 PASS：Windows x64 20,301,620 字节（20.302 MB），macOS arm64 18,698,726（18.699 MB），Linux x64 19,961,571（19.962 MB），含当时原生库/资源/许可证/文档。Windows exe SHA-256 81C97DE4A460E855700AC08554139521724870AF91E67F8E20C60D749CABEA73。Mac/Linux 仅交叉构建。新文件选择器通过注入回调和实际 UI Tester 验证；未在系统对话框人工操作，未重复运行覆盖范围相同的通用 smoke，不沿用旧包的运行结果来证明该包。没有提交/推送、付费模型调用或云端构建。

## 后续本地批次：系统文件投放与串行打开（验证中）

来源见 UPSTREAM.md；filedrop.go/filedrop_test.go/view.go 已与固定 GitHub 提交核对一致（filedrop-upstream-check.json）。复用既有 editor.Open/imageview.Load/共享视图与上传管线，按每工作区单批串行后台打开，混合标签按输入顺序插入。失败/纯目录边缘投放不创建空列；关闭目标列/项目拒绝迟到结果，更换活动标签/列不抢焦点。目录按 MANA 单窗口项目模型加入项目，不当作 Mayoi New Window 已完成。

MyGo Tester 新增两个可选方法，将已有 FileDragOver/FileDrop 事件送到正式引擎，生产路径保持，补丁已记。首轮 helper 因 SurfaceEvent 坐标 float64 而编译失败，修正转换后开始运行。首轮用例失败揭示动态投放区在 Drop 清掉 hover 后不再渲染而漏收事件，以及已有失败图片标签未接收新加载结果；均修正。另补测试队列派发屏障与新串行图片完成条件，避免未开始/未结束就断言。最终 FileDrop/OpenFiles 组合全部 PASS（19.102 秒，filedrop-final-tests.log）。

Windows 本地路径改为默认 PowerShell 的字面单引号转义，实际 powershell.exe 解析含空格/单引号/$() 的路径保持原值。真实原生 Ghostty 的编辑区及底部面板收到 bracketed paste，无 Enter；UI post 与上传完成均绑定原 terminal/generation。实际 loopback OpenSSH 验证上传字节一致、旧进程结果不粘贴，首组 Windows/SSH PASS（9.982 秒，filedrop-ssh-tests.log）。加入面板及 UI 迟到代际保护后的最终 FileDrop 全组 PASS（16.963 秒，filedrop-final-native-tests.log）。FileDrop/OpenFiles/TerminalPanel/TerminalColumn/Clipboard 扩大组合 PASS（36.271 秒，filedrop-expanded-tests.log），tagged vet PASS。

最终标签/图片/布局组合、三平台包和原生 smoke 另记。上述 UI 事件测试不替代真实 Explorer/Finder 手势或 macOS/Linux 实机验证；侧栏内部文件/搜索命中拖放、远程编辑区上传打开和全部新窗口行为尚未覆盖，不宣称完整功能/性能基线。没有启动付费模型、云端构建或提交/推送。

最终 FileDrop/OpenFiles/FileLayout/Image/Reopen/TabMenu/MixedTab/TerminalPanel/TerminalColumn 组合全部 PASS（73.215 秒，filedrop-final-combined-tests.log）。复核上游 pastePaths 后，将明确拖入路径接到原 Terminal.Paste，补普通未开启 mode 2004 的 shell 路径接收；远程上传的可选 fileDrop 分支同样使用普通 Paste，原截图/剪贴板默认 PasteDraft 保护保持。两种模式均不追加 Enter，新增/既有剪贴板回归与最终构建/smoke 另记，前版包不作为最终证据。

最终 FileDrop/LocalTerminalScreenshot/SSHTerminalClipboard 组合全部 PASS（21.866 秒，filedrop-paste-tests.log），覆盖普通/带 bracket 模式、编辑区/底部面板、PowerShell 字面路径、实际 SSH 字节/代际保护及原截图流程；最终 tagged vet PASS，git diff --check 无错误。

最终源码清单 SHA-256 9ECA37EE63EE1CF7A5F67D3D118018EDAFF582E64BBBE0D6394580A1E80C09F4（filedrop-final-source-hashes.json）。完整分发构建 PASS：Windows x64 20,332,876 字节（20.333 MB），macOS arm64 18,717,038（18.717 MB），Linux x64 19,991,291（19.991 MB），含当时的原生库/资源/许可证/文档。Mac/Linux 仅交叉构建。Windows exe SHA-256 458F31A3CB64CE246F07709152D835757DB9B98624C144909DE7A70B90C4170F。本轮原生 smoke 独占运行，结果另记，不沿用旧包结论。

该最终 Windows 包独占原生 smoke 全项 PASS（native-smoke-filedrop.json，2026-10-19 13:00:35–13:01:40 JST，exit 0）。保留真实双 Ghostty、bell/OSC/后台提醒、自动 diff、hunk/Undo/回滚、源目录和项目关闭、主题/Vim/Markdown/SVG；具体投放/上传交互由前述原生 VT、实际 UI 文件事件和真实 SSH 用例证明，不用通用 smoke 替代 Explorer/Finder 手势或 Mac/Linux 实机验证。没有请求付费模型、云端构建、提交或推送；临时防待机请求已释放。当前源码完整回归另行启动，结果另记。

## 后续本地批次：侧栏内部文件与搜索命中投放（验证中）

前批系统文件投放的完整回归已全部 PASS（应用 621.707 秒，sourcecontrol 389.698 秒，workspace 403.590 秒，filedrop-all-tests.log），包含真实 SSH/终端及既有会话、自动 diff、hunk 和回滚保护；临时防待机请求随 finally 释放。该程序编译在后续内部文件拖放修改前，不作为后者的新源码全量证据。

来源见 UPSTREAM.md。固定 sidebar.go/search.go 已逐文件规范换行核对一致（internal-file-drag-upstream-check.json），复用前批 filedrop.go/view.go 的固定来源。统一载荷把侧栏文件接到已有目标，内部打开保留根边界；SSH 通过已有安全 reader，同主机终端路径不上传。普通搜索点击与拖动共用指纹/范围/文本检查，增加 end < start 拒绝，转换 Unicode rune 后选择。

初版分别注册 fileDrag/tabDrag 泛型，首轮实际指针测试揭示 MyGo 同控件只保留最后接收类型，文件无法落入标签/边缘；统一为上游 dragItem 对应的 tabDrag 文件分支后修正。终端仅在文件拖动期间接收该载荷，避免拦截正常终端标签的父级面板目标。修正后树/共享脏缓冲、标签位置、Unicode/过期结果、其他工作区/越界/.git 拒绝、实际 SSH 打开/同主机终端路径、原终端标签往返全部 PASS（22.258 秒，internal-file-drag-unified-tests.log）。初期侧栏/过期搜索基础回归 PASS（13.824 秒）。后续增加远程底部面板及 UI 代际保护，扩大组合/vet/构建/smoke 结果另记，不沿用前批包结论。

加入 SSH 底部面板与旧 UI 投放 generation 拒绝后，WorkspaceFileDrag/FileDrop/OpenFiles/MixedTab/TerminalPanel/TerminalColumn/Search 扩大组合全部 PASS（67.648 秒，internal-file-drag-expanded-tests.log），最终 tagged go vet ./cmd/... ./internal/... PASS，git diff --check 无错误。

最终源码清单 SHA-256 D041D3EAC3A179A96E3EDA3CA10D9E376CA6B5955805373ED1C7B04538D5AEBF（internal-file-drag-source-hashes.json）。完整分发构建 PASS：Windows x64 20,345,282 字节（20.345 MB），macOS arm64 18,734,548（18.735 MB），Linux x64 20,004,209（20.004 MB），含当时原生库/资源/许可证/文档。Mac/Linux 仅交叉构建；Windows exe SHA-256 F1B85EC87E163E524ABC9EF4B124E9F1AF9E3F30F5A943EB168E7CDE5530B914。本轮原生 smoke 等待已确认存活的前批全量测试退出后独占运行，结果另记。没有模型调用、云端构建、提交或推送。

该 Windows 包独占原生 smoke 全项 PASS（native-smoke-internal-file-drag.json，2026-10-19 13:12:34–13:13:35 JST，exit 0），保留双 Ghostty、bell/OSC/后台提醒、自动 diff、hunk/Undo/回滚、源目录/项目关闭、主题/Vim/Markdown/SVG。具体树/搜索/内部 SSH 投放通过前述实际指针、原生 VT 和真实 SSH 组合验证，不以通用 smoke 替代所有侧栏交互或 Mac/Linux 实机。没有付费模型调用、云端构建、提交或推送，临时防待机请求已释放。当前源码完整回归另行启动，结果另记。

## 后续本地批次：启动所有权与 CLI 基础（验证中）

前批内部文件/搜索拖放完整回归已全部 PASS（应用 639.841 秒，sourcecontrol 393.932 秒，workspace 405.540 秒，internal-file-drag-all-tests.log）。实际 SSH、终端和既有保护均通过；临时防待机请求已释放。其编译在当前启动所有权修改前，不作为当前新源码全量证据。

来源见 UPSTREAM.md。main.go/windows_test.go 与固定 Mayoi GitHub 提交规范换行核对一致（launch-owner-upstream-check.json）；ArgPaths/SplitPaths 与 TestSplitPaths 已提取，但任意文件参数尚未接入 UI。单状态目录所有权/loopback 认证交接是 MANA 自己的跨平台实现，不冒充上游安装器已集成。

真实 loopback 请求原样转发、无认证/相对路径拒绝、关闭重新获取以及实际子进程被杀后锁释放全部 PASS（instance 初轮 2.183 秒，launch 路径初轮 0.954 秒）。最初应用 -run TestFolder 未匹配用例，只证明编译，不算目录行为通过。补实际 TestPlainFolders 和 TestLaunchQueue 后，最终组件 PASS（instance 1.387 秒，launch 0.035 秒，应用 9.643 秒；launch-owner-final-tests.log），含繁忙时保留请求、按序打开目录及原脏缓冲/项目保持；最终 tagged vet PASS。

所有权在 workspace.New/agent.Load 前获取，转发成功的第二进程不读取/写入会话数据；客户端失败保持失败，不退化成第二写入者。端点只绑定 loopback，token 不写日志，端点用原子替换且私有权限创建。Windows 原生 smoke 新增实际第二 MANA 可执行进程 --state/--repo 请求及 UI 接收/应用断言，结果与三平台构建另记。上一批内部文件拖放全量进程仍存活，不能与新 smoke 并行，也不能作为当前新源码的全量证据。

补 Windows 私有端点权限：在写 token 前设置当前用户唯一 ACE 的 protected DACL，Unix 显式 chmod 0600。初版测试用 SDDL 字符串匹配失败；改为直接检查实际 Control/ACL/ACE/SID 后全部 PASS（0.969 秒，launch-owner-acl-final-tests.log），包括实际子进程退出/锁恢复，最终 tagged vet PASS。该修正后的三平台包和原生交接 smoke 另记，不沿用初版构建。

最终源码清单 SHA-256 1C8FD5B580272E96A78198A1170348558B33D9C7E7EFBCBDA6165B1AC3D1D83D（launch-owner-final-source-hashes.json）。完整分发构建 PASS：Windows x64 20,389,373 字节（20.389 MB），macOS arm64 18,752,623（18.753 MB），Linux x64 20,037,548（20.038 MB），包含当时原生库/资源/许可证/文档。Windows exe SHA-256 18FC2CF6A00DC3743885DCFCA1B29FBE5F32F068452D6A24D9D2A003F617F14C。Mac/Linux 仍仅交叉构建；不将 Unix flock 的交叉编译当作实机锁验证。Windows 原生 smoke 独占运行，结果另记。

该最终 Windows 包独占原生 smoke 全项 PASS（native-smoke-launch-owner.json，2026-10-19 13:25:41–13:26:42 JST，exit 0），single_state_owner_forward=true：实际第二 MANA.exe 使用相同 --state 和 --repo，退出成功，原进程收到请求并完成目录打开。既有双 Ghostty、bell/OSC/后台提醒、自动 diff、hunk/Undo/回滚、源目录/项目关闭、主题/Vim/Markdown/SVG 保持；只做 codex --version 安装探针，未启动付费模型、云端构建或提交/推送。临时防待机请求已释放。完整任意文件/位置参数与安装器仍未接入；当前新源码完整回归另行启动，结果另记。

单实例基础批次完整回归已全部 PASS（应用 647.839 秒，instance 26.762 秒，sourcecontrol 410.669 秒，workspace 417.024 秒；launch-owner-all-tests.log）。该程序于后续 Loose files 修改前编译，不作新源码全量证据；临时防待机请求已释放。

## 后续本地批次：无项目文档与文件启动（验证中）

来源见 UPSTREAM.md；固定 app.go/columns.go/windows_test.go 已逐文件规范换行核对一致（loose-files-upstream-check.json）。独立元数据命名空间不作为 IO 根，树没有加载目录，搜索/索引/Git 目录轮询不落到 cwd，文档实际磁盘根仅来自明确所选文件；不把元数据标识渲染到 UI。已保存文档/图片沿用外部路径与恢复，草稿正文不落盘。

原 Untitled/FileLayout/PlainFolders 回归 PASS（28.664 秒，loose-files-initial-tests.log）。LooseFiles 三组实际 UI/IO 用例全部 PASS（12.274 秒，loose-files-focused-tests.log），覆盖草稿首存/取消、隐藏脏缓冲/项目切换、外部文本/图片、共享分栏/重启恢复，以及 index 只含自身路径、无树/搜索/元数据扫描、禁止伪目录操作。初步启动接入组合 PASS（应用 13.242 秒）。

文件启动/定位与组件组合全部 PASS（应用 14.827 秒，instance 0.126 秒，launch 0.038 秒，loose-launch-focused-tests.log）：连续文件序列不丢失，项目拥有者与 Loose files 正确，脏缓冲复用，中文/emoji 行列定位、普通冒号文件名不解释、非法位置拒绝、位置载荷原样 IPC 转发。扩大 LooseFiles/Launch/Untitled/FileLayout/OpenFiles/FileDrop/WorkspaceFileDrag/ScopeClose/ProjectClose/PlainFolders 组合 PASS（54.977 秒，loose-launch-expanded-tests.log），tagged vet PASS。

原生 smoke 新增真实进程 --goto 文件定位断言，分发/运行结果另记。工作区终端、目录操作和 index 发布仍从实际项目进入，本批不当作完整无目录终端/多窗口/CLI 安装器完成。没有模型请求、云端构建或提交/推送。

最终复核工作区命令可用性后，LooseFiles/Launch/Command/Keybinding 组合 PASS（16.558 秒）。增加“已在 Loose files 拥有且磁盘已删除的私有缓冲优先于项目目录推断”用例后同组 PASS（18.752 秒）。再补首次恢复布局后追加新启动文件的合并等待，LooseFiles/Launch/FileLayout/Command/Keybinding 最终组合全部 PASS（24.254 秒，loose-launch-layout-final-tests.log），最终 tagged vet PASS。只在后续成功构建的新包记录 smoke，不沿用修正前二进制。

最终源码清单 SHA-256 5D6E93D4CE146E6CF93B726C8D8D25722BF1FFE0CB049D31C3ACC00DECD2EA64（loose-launch-final-source-hashes.json）。完整分发构建 PASS：Windows x64 20,419,078 字节（20.419 MB），macOS arm64 18,787,112（18.787 MB），Linux x64 20,067,253（20.067 MB），含当时原生库/资源/许可证/文档。Windows exe SHA-256 0C4E8E98C115B39259CD050E54A9C49DA1146FDEDB566B68FCC736ED5934E934。Mac/Linux 仍仅交叉构建。本轮 Windows 原生 smoke 独占运行，必须包含实际 CLI 文件位置断言，结果另记。

该最终 Windows 包独占原生 smoke 全项 PASS（native-smoke-loose-launch.json，2026-10-19 13:46:18–13:47:22 JST，exit 0），single_state_owner_forward=true、cli_file_position=true：实际另外两个 MANA.exe 进程完成目录与 --goto 文件请求转发；原窗口打开 code.txt，正文不变、无脏状态，光标位置为第 1 行第 3 列。既有双 Ghostty、bell/OSC/后台提醒、自动 diff、hunk/Undo/回滚、源目录/项目关闭、主题/Vim/Markdown/SVG 保持。无项目容器的具体保存/恢复/隐藏脏缓冲由前述实际 UI/IO 测试证明，不冒充系统原生选择框人工验收或 Mac/Linux 实机结果。没有模型请求、云端构建、提交或推送；临时防待机请求释放。当前源码完整回归另行启动，结果另记。

Loose files/文件启动最终源码全量回归已完成：loose-launch-all-tests.log 全部 PASS（cmd/mana 665.692 秒，sourcecontrol 409.558 秒，workspace 417.715 秒）。该测试在 CLI 安装入口新增前编译，不能充当后续安装源码的全量结果。

## 后续本地批次：CLI 安装入口（验证中）

cli-install-ownership-final-tests.log：cli 1.380 秒、应用定向组合 14.171 秒全部 PASS。2026-10-19 14:03 JST 再次运行 tagged go vet ./cmd/... ./internal/...，exit 0。脚本实测使用 Git Bash 临时 fixture，验证引号/空格/字面 shell 字符、cwd、参数；Windows registry 适配器在唯一随机 HKCU Software 子键读取/写入/卸载和清理，保持 REG_SZ/REG_EXPAND_SZ。没有访问真实用户 Environment\\Path 或触发管理员授权。UI 用注入后端覆盖安装/卸载/取消，保留脏缓冲。

Windows 自有 PATH 迁移、原有条目保护、失败回退、检测并发修改、凭据所有权变化和空 PATH 段恢复均有隔离测试。macOS/Linux 系统安装与授权仅代码接入，仍需实机；Windows 真实用户安装同样未实测。分发构建及新包 smoke 另记；无模型请求、云端构建、提交或推送。
CLI 安装源码清单 SHA-256 E3AA5F5770A56AE0FA916E138E2CB2805F62F8028C108FCB8B9A39045F243FFA（cli-install-source-hashes.json）。三平台分发构建 PASS：Windows x64 20,448,412 字节，macOS arm64 18,804,510，Linux x64 20,088,395；含原生库、资源、许可证与当时验收文档。Windows exe SHA-256 C049CBC601B80E808A8C8F1F997A92EC15326CCEE89DED311F2C4D759799CFB6。Mac/Linux 是交叉构建。

该 Windows 包独占原生 smoke 全项 PASS（native-smoke-cli-install.json，2026-10-19 14:03:50–14:04:56 JST，exit 0）；single_state_owner_forward=true、cli_file_position=true。保留真实双 Ghostty、后台提醒、自动 diff、hunk/Undo/回滚和文件定位转发；仅 codex --version，无付费模型。此 smoke 不执行安装器、不修改真实用户 PATH，不能代替新命令系统授权实机验证。临时防待机请求已释放。当前 CLI 安装源码全量回归已另行启动，日志 cli-install-all-tests.log，最终结果另记。
## 后续本地批次：无目录终端（验证中）

在 CLI 安装全量测试编译后继续新增无目录 shell，故 cli-install-all-tests.log 结果不覆盖本批。Loose files 现在可创建底部或编辑区 shell，真实 cwd 为用户主目录，容器标识只参与所有权/元数据；存活终端的源目录保护使用实际 cwd。不扫描主目录，不创建项目；布局恢复只保留 Ready shell，手动重开新进程。

首轮真实 shell 用例被 Codex 宿主 PSModulePath 中的 PowerShell 7 模块发布者信任提示阻挡。测试已限制子进程模块路径为 Windows 系统模块目录；没有接受发布者、改变执行策略或修改用户配置。恢复用例修正为沿用现有显式重开启动新 shell 的语义；不将首轮测试算作通过。修正后结果、相关回归和新包 smoke 另记。
无目录终端修正后定向两组测试全部 PASS（loose-terminal-final-tests.log，应用 11.925 秒）：真实 Ghostty shell 输出实际主目录、容器/项目隔离、无文件扫描、真实 cwd 的存活进程保护、项目切换/移动/关闭、Ready 布局恢复和显式重开。测试使用系统模块路径，不变更用户执行策略。更广组合与 tagged vet 正在运行，结果另记。

无目录终端扩大 Loose/Shell/TerminalSplit/Launch/Command 组合全部 PASS（loose-terminal-expanded-tests.log，应用 41.151 秒），tagged go vet ./cmd/... ./internal/... exit 0。当前完整回归仍是前批已编译 CLI 安装快照；不以其充当无目录终端全量证据。新源码分发与原生 smoke 另记。

无目录终端中间构建三平台通过（loose-terminal-source-hashes.json，14955DEF2BA5C301C3813B76ED0DC6CE0E8951D45193470A7BAC6FD457A15579）：Windows 20,449,448 字节、Mac 18,805,050、Linux 20,093,015；Windows exe A89E9CA655E7F8EBB4281A22D293938A96B5501E5DDC24C00E4A14B960AAF0FE。该包早于后续 Next attention 容器路由修正，不作为最终新源码或原生 smoke 证据；最终构建另记。

后台 attention 返回 Loose files 的修正后组合全部 PASS（loose-terminal-attention-tests.log，应用 32.126 秒），tagged vet exit 0。用真实运行 shell，在其他项目收到提醒后通过 Next attention 返回，断言项目为空、原容器/VT 保留、提醒清零；未把内部标识交给目录树。

无目录终端及 attention 修正的最终三平台构建 PASS。源码清单 loose-terminal-final-source-hashes.json SHA-256 879E343C433EEA755B730750FB6028B2C2702AA1C8D51C872481E437752231B6；Windows x64 20,449,960 字节，macOS arm64 18,805,050，Linux x64 20,093,015，含原生库/资源/许可/当时验收文档。Windows exe SHA-256 4D118E3EBC51FCBC01BF92C5A9103C56EBD70284C71B8BE2C0893717A5FC10C6。macOS/Linux 仅交叉构建；新包尚未原生 smoke，等待前批全量回归结束以独占运行。

后续原生 smoke 新增 loose_terminal_home_attention：从 Loose files 启动真实 shell，读取 pwd 输出确认主目录，无主目录扫描；切回项目再产生独立提醒，Next attention 返回原 Loose files 终端，关闭不移除项目。该 smoke 增加三个异步阶段，超时从 70 秒调整为 90 秒；其余条件保留。新增前一包及前批完整测试不作此新版 smoke 代码的执行证据，待当前完整测试结束后独占运行。tagged vet 编译检查通过。

新增无目录终端 smoke 阶段后最终三平台构建 PASS：源码清单 loose-terminal-smoke-source-hashes.json SHA-256 26FF983BBCBA0816DA294D7B2E420F9B4D3684844AAA8DC4009D6D7174D57362。Windows 20,454,568 字节，macOS 18,805,098，Linux 20,093,015；Windows exe SHA-256 08F33915FD43D5C668FC7BC91EF509159BE0720EAA803B5DA8A073D969ADB0AD。Mac/Linux 仍仅交叉构建，原生 smoke 执行结果另记。

CLI 安装批次完整回归全部 PASS（cli-install-all-tests.log，cmd/mana 717.563 秒、cli 6.445 秒、sourcecontrol 447.252 秒、workspace 454.118 秒，ALL_TESTS_EXIT=0）。该测试二进制编译于无目录终端及新版 smoke 修改前，不充当后续源码全量证据；临时防待机请求已释放。

无目录终端最新 Windows 包独占原生 smoke 全项 PASS（native-smoke-loose-terminal.json，2026-10-19 14:17:33–14:18:40 JST，exit 0）；loose_terminal_home_attention=true、single_state_owner_forward=true、cli_file_position=true。实际默认 shell 的 pwd 输出为用户主目录，无伪项目/树/Git 扫描；项目切换后注意力返回 Loose files，关闭不移除项目；既有终端/通知、自动 diff、hunk/恢复/回滚和源目录保护均保持。仅测试进程 PSModulePath 限制为系统模块目录，以排除 Codex 宿主模块信任提示；没有修改信任策略或用户 PATH。无付费模型、云端构建或推送，临时防待机请求释放。此结果对应 08F33915FD43D5C668FC7BC91EF509159BE0720EAA803B5DA8A073D969ADB0AD 包，后续 SCM 拖放修改另测。
## 后续本地批次：SCM 文件行拖动（验证中）

SCM 普通文件行接入统一带范围 fileDrag，右侧审阅区域接收后切回编辑器打开，删除项/submodule 不提供文件载荷；不写入 Git 或文件。首轮实际指针/临时 Git 测试全部 PASS（scm-file-drag-focused-tests.log，应用 9.327 秒），两个分组复用原私有脏缓冲，index 与磁盘原样；真实删除行无法开始拖动。更广 SCM/WorkspaceFileDrag/OpenChanges/DiffTab 组合与 vet 在运行，结果另记。完整 SCM 侧栏/编辑器统一布局仍待迁移。本次修改晚于上一包原生 smoke，不沿用该包作为新源码运行证据。
SCM 拖动源码清单 scm-file-drag-source-hashes.json SHA-256 822D5F625A2FCAE9880B999371D19EC91A0A11C4683862933AFD71D3AD71E9E9。三平台分发构建 PASS：Windows 20,455,498 字节、macOS 18,805,516、Linux 20,093,433，含原生库/资源/许可/当时验收文档；Windows exe SHA-256 A9981C4979E1255332556D78241D64479F8AF8771E779653E44F8664443E8F7B。Mac/Linux 仅交叉构建。SCM 拖动由真实 UI 指针/临时 Git 测试验证，当前包尚未再次执行完整原生 smoke，不混用前包二进制证据。

SCM 拖动扩大 SCM/WorkspaceFileDrag/OpenChanges/DiffTab 组合全部 PASS（scm-file-drag-expanded-tests.log，应用 124.497 秒），随后 tagged go vet ./cmd/... ./internal/... exit 0。当前没有仍在运行的本批测试；该包不新增终端/启动行为，真实 SCM UI 指针和原有 diff/SSH 拖放回归覆盖本次变更。全量应用与新包原生 smoke 的证据仍分别对应前述明确快照，未冒充当前所有源码全量通过。没有提交、推送、云端构建或付费模型调用。

## 后续本地批次：Explorer 系统文件复制投放（验证中）

已提取固定上游 filecopy.go 的完整复制/跨主机助手，接入树文件行、目录行和根空白区。复制使用空闲名字，保护已存在磁盘/私有缓冲；MANA 校验目标范围/.git/目录别名并后台执行，关闭取消进度，不移动源文件。上游 FreeName/CopyInto 在 Windows 执行 PASS（0.837 秒）；POSIX 执行位与不可用的 symlink 不冒充 Windows 已验证。

首轮 UI 测试编译因不存在的 remote.Join 助手失败，已改用实际 remote.Path API；不记录为通过。修正后本地/SSH 定向测试运行中，最终结果另记。暂未连接 Clipboard Copy/Paste、独立上传/下载操作和全部跨主机 UI；不把核心 helper 可调用当作完整功能验证。
修正 API 后实际定向测试全部 PASS（explorer-copy-focused-final-tests.log，filecopy 0.063 秒，应用 15.387 秒）：真实 native file events 投放到文件父目录/目录行、同名 copy/copy 2、源与磁盘/脏缓冲保持、非法/.git/旧工作区目标拒绝，以及真实 loopback SSH 根目录上传。随后新增目录别名递归和部分成功/原内容保留的包测试，组合回归在运行；别名测试在 Windows 无创建链接权限时会明确 Skip，不能据无详细输出宣称该用例实际执行。

Explorer 复制扩大组合全部 PASS（explorer-copy-expanded-tests.log：filecopy 1.042 秒，应用 32.142 秒），tagged vet exit 0。复核任务调度后发现错误返回会跳过完成回调，已修正为始终先清理 fileBusyRoot/copyProgress 再显示错误；新增真实部分成功/失败用例。修正后同组全部 PASS（explorer-copy-error-final-tests.log：filecopy 0.068 秒、应用 41.211 秒），tagged vet exit 0。

最后增加 SSH 的 Cancel file upload 入口，透传 Progress.Cancel，取消正常显示 File upload canceled；本地复制没有中途取消 UI。最终包详细测试 explorer-copy-core-final-tests.log：部分成功/命名/普通目录复制 PASS（0.072 秒）；目录别名测试明确 SKIP，原因是 Windows 当前进程无创建符号链接权限，不宣称该用例已实际执行。最终上传入口/错误清理组合与 vet 结果另记。
最终上传入口/复制/部分失败清理组合全部 PASS（explorer-copy-upload-final-tests.log，应用 17.386 秒），tagged vet ./cmd/... ./internal/... exit 0。本批实际文件投放、同名/部分成功/错误释放及 loopback SSH 上传有运行证据；取消按钮已连接既有远程取消 API，尚不以这些用例声称实际传输中点击取消完成了实机验证。

Explorer 复制最终三平台构建 PASS，源码清单 explorer-copy-source-hashes.json SHA-256 1865D9964CCF7636D71B4EAD9106673E338F199616FF53CA2D261C3FBE3E122F。完整分发 Windows x64 20,529,362 字节，macOS arm64 18,889,716，Linux x64 20,171,905，包含原生库/资源/许可/当时验收文档。Windows exe SHA-256 6ADFD5FB2085CBF75F021D8DEB9DE2EDC49F22A2B4BD236149539CE993CA6D61。macOS/Linux 仅交叉构建；复制由前述本地实际 UI/IO 与 loopback SSH 验证，本次未把前包 native smoke 当作当前包已运行。无提交/推送/云端构建或付费模型请求。

## 后续本地批次：Explorer 文件剪贴板（验证中）

单击预览保留侧栏焦点、Enter/双击进入编辑器，空自定义键表仍处理系统 Copy/Paste。复制以 FileList/URIList 传递本地路径；远程路径使用与上游相同的文本记忆，剪贴板改变后失效，原生文件列表优先。粘贴目标/来源在输入时快照并绑定原工作区。菜单 Copy/Paste 也接入同一流程。

首轮三组定向全部 PASS（explorer-clipboard-focused-tests.log，应用 19.071 秒）：实际 UI 命令焦点/文件列表、重复副本、磁盘/脏缓冲保持与 Enter；文本失效和本地文件优先；真实 loopback SSH 下载/同主机 copy 命名/跨主机经本机暂存的文件内容相同。该测试通过 ui.Tester Services 的文件数据，不是用户系统剪贴板或 macOS/Linux 实机；没有覆盖或恢复用户剪贴板。后续扩大异步文本/图片/菜单、编辑器正文 Copy、拖放、侧栏和键表回归正在运行。
扩大回归首轮在新正文 Copy 断言失败（81.226 秒）；该夹具程序化 Document.Select 后没有推进一帧，尚未应用待执行编辑器焦点，已加 Frame 后发送系统命令。仅修正夹具后四组剪贴板定向全部 PASS（explorer-clipboard-selection-tests.log，20.271 秒），生产路由未因该断言改动。

随后将取消入口从只判断目标远端改为“来源或目标任一远端”，统一 Cancel file transfer / File transfer canceled，下载/跨主机也能取消。新增实际 SSH 下载预先取消、真实 UI 点击取消控件、无目的文件发布与作用域/进度状态释放的测试，不依赖大文件或网络速度。最终扩大组合与 tagged vet 正在运行，结果另记。
剪贴板最终三平台构建 PASS。源码清单 explorer-clipboard-source-hashes.json SHA-256 3C04A148C45CB6457DAD77861BECE404FC3D1123F0AEA253FF484BC988D60E70；Windows x64 完整分发 20,541,271 字节，macOS arm64 18,890,425，Linux x64 20,184,838，含原生库/资源/许可/当时验收文档。Windows exe SHA-256 159B8F89A5BFF5BF39FBC0DF2D93C004074B9C35053DFE4CB66CC6C729376774。Mac/Linux 仅交叉构建；新包原生 smoke 尚未开始，等待扩大回归退出。

最终扩大 ExplorerClipboard/Explorer Copy/WorkspaceFileDrag/FileSidebar/Keymap 组合全部 PASS（explorer-clipboard-final-tests.log，应用 85.852 秒），随后 tagged go vet ./cmd/... ./internal/... exit 0。实际覆盖菜单 Copy/Paste、异步文本与图片预览侧栏焦点、Enter 与正文 Copy、文件名副本/私有缓冲、loopback SSH 下载/同主机/跨主机内容一致，以及预先取消下载后控件可操作、无目标发布、进度/作用域锁释放。测试只使用独立 headless 剪贴板；系统跨应用互操作与传输中任意时刻取消不据此宣称完成。当前 Windows 包已独占启动 native smoke，结果另记；没有并行测试/构建。

当前 Windows 包独占原生 smoke 全项 PASS（native-smoke-explorer-clipboard.json，2026-10-19 14:39:23–14:40:39 JST，exit 0）。single_state_owner_forward=true、cli_file_position=true、loose_terminal_home_attention=true；既有双 Ghostty、bell/OSC/后台注意力、运行中/后台自动 diff、hunk/恢复/回滚、源目录/关闭保护、主题/Vim/预览与分栏保持。只 codex --version，无模型请求；没有读写用户系统剪贴板。对应 Windows exe 159B8F89A5BFF5BF39FBC0DF2D93C004074B9C35053DFE4CB66CC6C729376774。剪贴板内容/焦点/跨主机的专属验证由前述 Tester/SSH 组合承担，不能用 smoke 冒充系统跨应用互操作。临时防待机请求释放。当前完整源码回归已另行启动，explorer-clipboard-all-tests.log，最终结果另记；无提交或推送。

## 后续本地批次：独立远程上传/下载（验证中）

首轮真实菜单/loopback SSH 两组全部 PASS（remote-transfer-dialog-focused-tests.log，应用 20.511 秒）：空白树 Upload 到远程根；Download 到明确选择的本地目录，已有同名文件保留并生成 copy/copy 2；Reveal 动作出现、私有缓冲/作用域锁保持；词法 .git 目录拒绝及选择器返回前切换到 Loose files 不启动传输。选择器是注入 fixture，未打开实际系统对话框或外部文件管理器。

后续扩展远程目录成员下载、选择器取消/错误与剪贴板/投放组合，结果另记。下载源校验使用原根下父目录的范围检查与 Lstat，最终 symlink 交由上游 tar 复制语义处理，避免把只读下载错误收窄为只允许普通文件；符号链接的创建仍受目标平台权限限制，不能把文件/目录用例当作 symlink 实测。当前源码修改晚于前批全量回归的编译快照，explorer-clipboard-all-tests.log 不覆盖本批。
独立传输扩大 RemoteTransfer/ExplorerClipboard/Explorer Copy/FileDrop/WorkspaceFileDrag 组合全部 PASS（remote-transfer-dialog-expanded-tests.log，应用 94.546 秒），tagged vet exit 0；该编译早于来源末级链接范围修正。最终来源父目录检查后的 RemoteTransfer 文件/目录/同名/取消/选择器错误/过期回归全部 PASS（remote-transfer-dialog-final-tests.log，应用 25.521 秒），tagged vet exit 0。注入系统选择器，仅验证选项和返回逻辑；未打开原生对话框、点击外部文件管理器或实测符号链接复制。

独立上传/下载最终三平台分发构建 PASS。源码清单 remote-transfer-dialog-source-hashes.json SHA-256 A2A2A2943106A85886B7C3D3AB98743C24D30A1C16649A7180C66AED84194F70；Windows x64 20,557,743 字节、macOS arm64 18,907,729、Linux x64 20,197,726，含原生库/资源/许可/当时验收文档。Windows exe SHA-256 9986A9BEF109FA1BF719718DE301CA281657FB65B8B93E5B05D4606282659FEC。Mac/Linux 仍为交叉构建，当前包未重跑原生 smoke，不沿用上一包作为本次系统选择器实机证据。前批剪贴板快照完整回归仍在其已确认存活的进程中运行，日志 explorer-clipboard-all-tests.log，结果另记；无提交、推送、云端构建或付费模型。

剪贴板快照的完整回归全部 PASS（explorer-clipboard-all-tests.log，cmd/mana 913.692 秒、filecopy 1.309 秒、sourcecontrol 558.806 秒、workspace 570.543 秒，ALL_TESTS_EXIT=0）；临时防待机请求已释放。这是独立上传/下载和混合本地文件修改前的编译快照，不能据此声称后续源码全量已通过。

## 后续本地批次：远程容器中的本地文件（验证中）

核对固定上游 filedrop.go/columns.go 后纠正旧清单概括：远程编辑区投放本机文件直接打开本机路径，不自动上传。已接入本地文档/图片的真实 Root、External 标记、选择器默认本机 home；增加远程树本地文件惰性 fsnotify，按文档 Root 判断自动保存等连接状态。本地 Save As 的明确选择使用本地写入范围，远程树不会接收本地路径。初始远程布局仍等待连接，不宣称完整离线布局恢复。

首轮断线本地投放/自动保存/真实磁盘监听/Save As 用例通过；第二组超时实际发生在图片重开，诊断证明文本/图片已成功打开（批次 expected.image 已更新，两个文本分栏存在）。夹具直接调用 closeImage 释放图片而未记录关闭历史，已改用实际 closeImageTab 用户入口。首轮/诊断失败不记为通过；修正后的两组最终结果另记。没有上传投放到编辑区的本机文件，没有用户系统剪贴板操作或模型请求。
修正实际关闭入口后，混合文件两组最终定向全部 PASS（remote-local-files-final-tests.log，应用 6.011 秒）：本机文件投放无上传；实际 SSH 断开后自动保存、fsnotify 磁盘变化跟随和明确本地 Save As；选择器从本机 home 开始；图片重开/共享分栏与 External 标记布局恢复（恢复时 SSH 在线）。原项目私有缓冲保持。扩大文件操作/监控/布局/关闭/SSH 回归和 tagged vet 正在执行，结果另记。

第一次扩大混合文件回归的测试主体全部 PASS（remote-local-files-expanded-tests.log：应用 198.620 秒，workspace Tree 6.076 秒）；随后 vet 碰到并发新增夹具中不存在的 ChangesPending 方法，命令整体 exit 1，不能记为 vet 通过。夹具已改用实际 Changes 的版本==Document.Version API。

按文件实际 Root 修正 hunk 暂存的仓库与 PreviewEditorHunk 范围，避免本机文件借用远程 SCM repo/Undo 状态；保留跨缓冲、运行终端、版本/路径、索引恢复与扩展确认保护。修正后 RemoteEditorLocal 三组全部 PASS（remote-local-files-staging-final-tests.log，16.899 秒）：SSH 离线时实际只更新临时本地 Git index，原文件仍是 base、私有缓冲仍脏且解锁、本地恢复记录存在，远程容器 repo 仍 nil/Undo false。最终相关 hunk/本地文件/保存/布局组合及 vet 正在运行，结果另记。
最终暂存/混合本地文件/SaveAs/OpenFiles/FileLayout 组合全部 PASS（remote-local-files-scope-final-tests.log，应用 56.059 秒），tagged vet exit 0。后续预览 Open file 结束待确认预览再返回原实际文档，当前源码再次 tagged vet exit 0。

第一份混合文件三平台构建 PASS（remote-local-files-source-hashes.json，DC9D9B2EA9442161D14E1AC82185B4C35E4BD31CA965A577338F066B2C0449BF）：Windows 20,559,749 字节、Mac 18,908,743、Linux 20,198,708；Windows exe BA5CB254DFA3172BF6C55F5D761EDE1508860771FBA1CFFF52B7A20192BDAC39。该包早于新增混合文件 smoke 阶段，不作最终执行证据。

原生 smoke 新增 mixed_remote_local_files：使用一个不连接的合成离线远程命名空间作为容器，明确打开当前 smoke 临时仓库的本机 code.txt，检查文档 Root/路径仍本地且无复制进度，再写入本机磁盘并确认清洁。该场景只证明真实窗口的离线容器/本地 IO；真实 SSH 断线、图片/重开/布局与 fsnotify 另由前述用例证明，不冒充实体远程主机实机。未发起该合成主机的连接、无模型请求或用户路径操作。
新增混合本地文件 smoke 后最终三平台分发构建 PASS。源码清单 remote-local-files-smoke-source-hashes.json SHA-256 68B3A671062AA0694FF86E01FF3D355F3108E8A241E51E42A2DD0E87F857EA05；Windows x64 20,563,333 字节，macOS arm64 18,908,775，Linux x64 20,206,900，含原生库/资源/许可/当时验收文档。Windows exe SHA-256 4C4F6068F0ECE197AF55E54CDD1E38B399F28DCCD1A02B02F05353B51E703938。Mac/Linux 仅交叉构建，Windows 当前包原生 smoke 独占运行，结果另记。

当前 Windows 包独占原生 smoke 全项 PASS（native-smoke-remote-local-files.json，2026-10-19 15:09:12–15:10:25 JST，exit 0）：mixed_remote_local_files=true、single_state_owner_forward=true、cli_file_position=true、loose_terminal_home_attention=true。新增实际窗口验证离线合成远程容器读取并保存本机临时 code.txt，文档 Root/磁盘为本机且无复制进度；合成主机未连接。原双 Ghostty/bell/OSC/后台注意力、运行中/后台自动 diff、hunk/恢复/回滚、源目录/关闭保护、主题/Vim/预览/分栏保持。实际 SSH 断线、图片/布局/fsnotify 与本地 hunk 暂存由前述 loopback/UI/Git 用例证明，不把合成容器当作 SSH 实体主机或 macOS/Linux 实机。对应 exe 4C4F6068F0ECE197AF55E54CDD1E38B399F28DCCD1A02B02F05353B51E703938；只 codex --version，无付费模型、用户系统剪贴板操作、云端构建、提交或推送，临时防待机请求已释放。

## 后续本地批次：diff 标签换行

改编固定 Mayoi diffview.go 的 wrapsDiff/toggleDiffWrap/keepTopRow 和 columns.go ownWrap；详细路径与修改见 UPSTREAM.md。会话、SCM、独立标签接入 Alt+Z/Wrap diff lines；原始模型行、评论、摘录与 hunk 索引保持。既有每行 2,000 字节显示截断继续保留，未宣称任意长行或完整性能基线。

初轮相关回归发现新增 RichText 标签覆盖原文本语义，三项按文本定位的评论/布局用例失败；已删除该覆盖，保留单元格标签。修正后相关 diff 换行、滚动位置、独立标签、评论、布局及 lazy 恢复测试全部 PASS（diff-wrap-review-final-tests.log，54.644 秒），随后 go vet -tags mana_bundled ./... exit 0。增加长行右键评论原逻辑范围验证后再次 PASS（diff-wrap-comment-test.log，8.330 秒）。diff-wrap-request-priority-test.log 的跳转与缩窗组合也 PASS（8.175 秒），无需新增 MyGo 滚动 API。截图 diff-wrap-split.png 已实际查看：中文/emoji、行末、左右单元格高度正常。上述均为 Windows 原生 Tester，不等同完整系统 GUI smoke；本批未修改终端/通知/启动/自动刷新路径，没有重跑原生 smoke，旧包 smoke 不能作为当前包证据。

三平台本地分发构建 exit 0，含原生库、资源、验收文档与许可证：Windows x64 20,572,079 字节，macOS arm64 18,926,017，Linux x64 20,215,646。Windows MANA.exe SHA-256 57C200C3C91EA4FC5670E139CA56DE0582D803067C5C00094618EE9EDAAFEAE9。Mac/Linux 是交叉构建，无新实机验证；完整已提交 0.42 之后的全量回归仍需按最终阶段快照重跑，不能用这批相关测试替代。git diff --check 通过（只有已有换行规范提示）。无付费模型、云端 CI、提交或推送。

## 后续本地批次：diff 横向阅读范围（验证中）

核对固定 Mayoi diffview.go maxDiffLine 后确认上游同样采用每行 2,000 字节限额，保留该行为。补齐的是限额内文本横向可达性：后台模型缓存显示宽度，原生字体测量扩展内容范围；固定分界/行号/标题和操作，文本通过既有 ScrollWith 同步滚动。首轮直接加宽两列把右侧起点挤出视口，已改为固定视口；进一步像素验证发现原文本节点仍只有一屏宽，导致滚到尾部被裁掉，已给节点实际内容宽度。上述失败不记为成功。

修正后 diff-horizontal-paint-final-test.log PASS（10.478 秒），验证 native text 像素实际改变、长行末尾仍可见、分界不动、换行后范围及偏移归零；diff-horizontal.png 已查看，END_OF_LONG_LINE 可见。模型用例验证远处 Unicode/Tab 长行、缓存替换缩短及旧模型不变、shaping 字节预算。最终相关回归/vet 结果后记。本批当前三平台包仍是上一批换行快照，不能把旧包体积/原生 smoke 当作本次源码验证。无付费模型、提交或推送。

横向范围最终相关回归全部 PASS（diff-horizontal-complete-tests.log，review 0.034 秒、cmd/mana 45.429 秒），随后 go vet -tags mana_bundled ./... exit 0；涵盖缓存复用/缩短、Unicode/Tab、换行、位置/独立标签/恢复、评论和布局。截图夹具补上根文字颜色后同一像素/滚动断言再次 PASS（diff-horizontal-screenshot-test.log，8.211 秒），最终截图已查看。裁剪后 Find 返回可见矩形，因此用实际像素变化而不是其 X 坐标推断文本滚动；对齐断言仍检查固定单元格位置。

最终三平台分发构建 PASS：Windows x64 20,580,467 字节、macOS arm64 18,926,261、Linux x64 20,219,938，含原生库、资源、许可证和验收文档；Windows exe SHA-256 1857597FC69CF4EFB892A5450D23B06FDB729400D7912D8DF3220FC5C843D79D。Mac/Linux 仅交叉构建。未重跑完整应用全量回归或原生终端 smoke，不以旧包结果代替；本批实际覆盖为相关原生 Tester/模型回归及 vet/构建。git diff --check 通过，仅已有换行规范提示。继续本地开发，无 Git 提交/推送、云端 CI 或付费模型请求。

## 后续本地批次：每栏临时预览（验证中）

来源见 UPSTREAM.md：固定 Mayoi columns.go previewFile/previewIn/keepTab/keepEdited、tabs.go 和 search.go openMatch。Files 单击文本/图片、搜索命中预览、斜体/双击/Keep Open、编辑和受保护状态保留、异步过期拒绝与同路径显式升级、跨栏固定、关闭清槽和 Transient 布局标记已接入。SCM previewCommit 直接临时标签入口未接入，现有 Keep diff in editor 保持。

首轮预览两个场景 PASS（transient-tabs-tests.log，9.510 秒）。补充损坏图片保留、真实布局文件重启恢复和共享脏视图后 PASS（transient-tabs-final-tests.log，11.312 秒）。相关文件树/SSH剪贴板、图片、布局、菜单、重开、锁栏回归 PASS（transient-tabs-regression-tests.log，73.278 秒），随后 tagged vet exit 0；这是后续搜索焦点修改之前的快照，不能作为最终搜索交互证明。

搜索接入后原相关搜索/标签回归 PASS（transient-search-tests.log，21.449 秒），但新增真实结果点击/Enter 测试发现后台搜索清空结果并重置选中行，首轮缺少第二条结果，随后 Enter 仍指向标题行。已同步点击选择，并在同查询后台刷新期间保留结果、按路径/原字节范围/文本恢复当前命中；查询改变仍清空，原内容指纹拒绝过期选区。搜索结果单独使用焦点类型，避免冒用文件树剪贴板。修正后的实际点击/焦点/Enter 用例 PASS（transient-search-refresh-test.log，9.287 秒）；进一步加入最终命中跨刷新验证，综合回归结果后记。上述失败不计通过，无付费模型、提交、推送或云端 CI。

最终搜索/预览/宏/快捷键焦点/布局/菜单相关回归 PASS（transient-search-complete-tests.log，52.768 秒），随后 go vet -tags mana_bundled ./... exit 0。补充实际临时标签截图并复验 Keep Open 菜单 PASS（transient-tabs-visual-test.log，8.833 秒），transient-tabs.png 已实际查看。相同查询后台刷新保留可用结果与匹配语义锚点，是 MANA 对异步搜索的适配，不冒充直接导入整个上游搜索状态机。

当前三平台分发构建 PASS，含原生库、资源、验收文档、许可证：Windows x64 20,597,340 字节，macOS arm64 18,943,982，Linux x64 20,241,419；Windows exe SHA-256 379FB7FB83D2A365E501F2AFB1AFD5B670A4EDF2843238ED33A47D93A8093D38。Mac/Linux 仅交叉构建。没有本批完整应用全量回归或新原生终端 smoke；不沿用旧包结果作为当前包系统运行证据。本批为相关原生 Tester/IO/SSH夹具、vet 与构建；未启动付费模型、用户系统剪贴板操作、云端 CI、Git 提交或推送。git diff --check 通过，只有既有换行规范提示。

## 后续本地批次：SCM 提交预览与编辑栏共存（验证中）

来源 UPSTREAM.md：固定 Mayoi diffview.go commitTab/showCommit/previewCommit，复用已有统一预览槽、标签/分栏及独立 Git diff 读取。SCM 保留左侧列表，右侧挂现有 fileColumnsView；单击临时预览并留列表焦点，Enter/双击保留并进入右栏，已有保留 hash 复用。可见审阅、换行、文本命令分清旧独立预览区与右侧编辑栏，不把历史提交变成可写 hunk；切换文本保留 SCM 列表。

首轮旧 SCM 用例仍从 g.review 读取提交，现已改为检查实际可见 commitView，并继续验证工作区隔离、根提交、HEAD/index 和脏缓冲。扩展相关回归的唯一失败是新提交点击用例等待条件未绑定本次 commit hash（scm-commit-tabs-regression-tests.log，整体 exit 1 / 115.668 秒），不计整批通过。修正为点击后先派发帧并等待精确 hash，随后实际提交点击/焦点/替换/Enter/保留复用/锁栏引用/文本预览替换两项 PASS（scm-commit-tabs-identity-tests.log，15.268 秒；子项 6.39/2.23 秒）。其余相关回归此前无失败；最终定向回归/vet 后记。旧预览自动替换不污染关闭历史，原文件仍在磁盘；无付费模型、提交、推送或云端 CI。

精确 hash 等待修正后的一次最终定向回归仍复现真实焦点竞争：所选提交、预览槽和可见状态均正确，但 SCM entries 未持有键盘（scm-commit-tabs-final-regression.log，整体 exit 1 / 14.806 秒），因此不把此前偶然通过当作焦点完成。已将列表 Focus 请求移至右侧编辑栏挂载之后，并在显式保留时清除待聚焦列表标志；进行三轮重复定向验证，结果后记。上一份三平台构建虽通过，但早于此焦点修改，不作为最终包证据。

后续复现证明仅调整聚焦顺序/延迟仍不足：只读诊断显示 focused ID 的 state 已不存在，随后发现 SCM 列表未设显式 key，上方 Refreshing 提示的增删会改变自动身份。已添加稳定 scm-entries key，撤掉延迟聚焦方案和临时反射诊断；真实后台刷新不再切回旧独立审阅区。稳定 key 后同一点击/Enter 用例连续三轮 PASS（scm-stable-list-key-tests.log，21.659 秒），再加入实际刷新开始/完成时焦点与编辑栏保持的断言，最终结果后记。该记录取代前段对聚焦顺序方案的暂时判断；此前失败与诊断日志均不算通过。

最终增加真实 SCM 刷新进度增删、刷新完成时编辑栏/列表焦点保持后，SCM 提交/源目录隔离/独立 diff 定向回归 PASS（scm-commit-stable-refresh-final-tests.log，24.766 秒），随后 go vet -tags mana_bundled ./... exit 0。三轮稳定 key 回归结果见前段；临时反射运行时诊断已从测试源码删除。其余较广相关回归此前除该新焦点用例外无失败，但整体 exit 1，不能称那批全绿。当前没有重跑完整应用全量测试。

最终当前三平台分发构建 PASS，含原生库/资源/许可/验收文档：Windows x64 20,604,713 字节、macOS arm64 18,944,731、Linux x64 20,246,232；Windows exe SHA-256 622326C67DB02A1EBE88F94F4780053C6F2E836B3A8CCE2B6413C14167EE4695。macOS/Linux 仅交叉构建，未作实机声明。

该 Windows 包独占原生 smoke 全项 PASS（native-smoke-scm-commit-tabs.json，2026-10-19 16:18:23–16:19:37 JST，exit 0）。真实双 Ghostty、bell/OSC、后台注意力/自动 diff、编辑保存/撤销、hunk stage/unstage/revert/Undo、回滚/source 保护、运行中主题、Vim/Markdown/SVG、共享分栏、工作区替换、单实例/CLI文件定位、无项目 shell 与混合本地文件均保持。新提交点击/刷新焦点由前述原生 Tester 证明，不把既有 smoke 当作覆盖全部新 SCM 交互；混合远程容器仍是既有合成离线场景，不是远程实体主机测试。只 codex --version，无付费模型或用户系统剪贴板操作；临时防待机请求已释放，无提交/推送/云端 CI。git diff --check 通过，只有既有换行规范提示。

## 后续本地批次：SCM 工作文件往返（验证中）

files.go 在同一 SCM 的 Open file 成功时保留侧栏并使用既有编辑栏；复用原文档 Root/共享脏缓冲，旧单文件独立审阅提升后停止其后台读。迟到结果检查当前 SCM/工作区状态，不重新打开已离开的侧栏。来源与 MANA 适配见 UPSTREAM.md。

初轮 local/SSH 均在第二次 Open file 处超时，不计通过。可见边界诊断显示父栏宽 1086 DIP，但缓存 diff 的 viewport 为 0，按钮落在 200 DIP 占位区；已有模型不再有 IO 回调来请求下一帧。review.go 在零宽度时请求重排，修正后本地完整往返 PASS（scm-working-file-layout-test.log，9.282 秒；子项 2.76 秒），两次提交 diff 按钮和视口均恢复实际宽度。随后去掉临时日志、保留重挂载尺寸/隐藏 worker 检查，运行完整相关场景与 vet，结果后记。SSH 是本地真实系统 OpenSSH 回环服务，不是实体远程主机。无模型请求、提交、推送或云端 CI。

最终相关回归 PASS（scm-working-file-final-tests.log，68.407 秒），随后 go vet -tags mana_bundled ./... exit 0。进一步单独输出真实 OpenSSH 子项及离开 SCM 的迟到读取断言：scm-working-file-ssh-late-tests.log 全部 PASS（28.187 秒；SSH 19.64、late read 1.92 秒），未跳过。覆盖历史→工作文件→同一私有缓冲、旧单文件审阅提升、隐藏读停止、IO 根及 index/磁盘保持；没有远程实体主机/macOS/Linux 实机声明。

最终本地三平台分发构建 PASS，含原生库、资源、许可与验收文档：Windows x64 20,606,930 字节、macOS arm64 18,945,492、Linux x64 20,246,913；Mac/Linux 仅交叉构建。当前 Windows 包原生 smoke 独占运行，结果后记；未以旧包 smoke 当本次运行证据。完整应用全量回归仍待最终阶段快照，不由定向测试替代。

当前 Windows 包独占原生 smoke 全项 PASS（native-smoke-scm-working-file.json，2026-10-19 16:30:14–16:31:34 JST，exit 0；exe SHA-256 99DEEB6826AA7EB56A361F7D6C4E97AC598C8A9CD2885ED992406371C48961DB）。真实双 Ghostty、bell/OSC、后台注意力与自动 diff、编辑保存/撤销、hunk/回滚/Undo、来源保护、单实例/文件位置、工作区替换、无项目 shell 和既有主题/Vim/预览/分栏均保持。新 SCM 工作文件往返以本批 local/SSH Tester 断言为证，既有 smoke 不覆盖所有新点击路径；mixed remote/local 仍是既有合成离线容器，不冒充远端实体实机。仅 codex --version，无付费模型、用户系统剪贴板操作、云端 CI、Git 提交或推送；临时防待机请求已释放。git diff --check 通过，仅既有换行规范提示。

## 后续本地批次：SCM 共享工作 Changes（验证中）

核对固定上游 scm.go openChange 后纠正最初描述：普通文件行打开共享 Changes 并定位，不是双击打开工作文件；Merge Changes 才打开文件。现已复用既有全层 read/model/cache，在同一未锁工作 Changes 标签按路径和 Staged/Unstaged 层导航，文件行、Review all changes 和 Open All Changes 命令共用入口。提交保持独立；旧保存的 per-file 标签兼容恢复。stage/unstage/revert 复用原确认和恢复，历史当前可见时不展示旧文件按钮。

新精确层定位用例 PASS（scm-file-tabs-layer-tests.log，8.958 秒；子项 2.41 秒）。首轮较广 UI 用例有三项失败：旧断言假定第一个 input 即所选层、清洁时必须销毁预览，以及同一路径两层共用行选择标签导致摘录选中了 staged。现按可见比较和真实 layer 取值，清洁状态验证空模型，行选择标签显式含层名；index/磁盘/脏缓冲/评论断言保留。修正后该组 UI 回归 PASS（scm-file-tabs-ui-final-tests.log，49.043 秒）。随后统一命令入口并增加 revealLayer 的恢复/错误/新选择清理，较广 SCM/审阅/独立 diff/位置回归运行中，结果另记。未以中间通过替代最终源码验证，无付费模型、提交、推送或云端 CI。

较广回归结束（scm-shared-changes-regression.log，266.629 秒，整体 exit 1）：仅 TestSCMCommitDisclosesStagedPathsOutsideOpenedFolder 与 TestSCMLiveMoreThanTwoThousandFilesUsesViewportReads 仍等待旧独立 g.review/g.live，未把该批称为全部通过。现分别改为读取当前可见比较与其 worker；保留范围外暂存须披露/确认、index/HEAD/未暂存内容检查，以及 loaded <=64、并行读数 <=scmDiffReads、远处文件未急读和工作文件内容断言。其余该批用例无失败。最终定向复测/vet 结果后记。

最新导航/恢复与命令统一定向 PASS（scm-shared-changes-navigation-final.log，12.026 秒），共享标签截图 scm-shared-changes.png 已查看：同一路径的 Staged 与 Unstaged 分区、选中文件目标、Unstage 操作、Changes 标签与保留 SCM 列表均正常。截图不是其他平台实体运行证据。

剩余两项及最新文件层定位/命令/位置复测 PASS（scm-shared-changes-final-tests.log，21.477 秒），随后 go vet -tags mana_bundled ./... exit 0。真实本地/OpenSSH 回环共享标签层定位再分别 PASS（scm-shared-changes-local-ssh-tests.log，23.050 秒；local 2.49、SSH 14.16 秒），未跳过；两层反复选择和 Review all changes 始终复用同一标签，index 字节保持。较广那批仍按其 exit 1 如实记录，修正的 UI 断言以本次结果为证，不改称旧批全绿。未重跑所有应用包全量测试；当前三平台分发与原生 smoke 另记。

当前三平台本地分发构建 PASS，含原生库/资源/许可证/验收文档：Windows x64 20,613,259 字节、macOS arm64 18,946,205、Linux x64 20,255,802。Mac/Linux 仅交叉构建。当前 Windows 分发原生 smoke 独占运行，结果另记；未以旧包 smoke 代替。git diff --check 通过，仅已有换行规范提示。没有模型请求、提交、推送或云端 Actions。

当前 Windows 包独占原生 smoke 全项 PASS（native-smoke-scm-shared-changes.json，2026-10-19 16:50:41–16:51:51 JST，exit 0；exe SHA-256 BD7BF318C52F162C86AA9A315A0F0FD2B14E0D8BF5A15EE958972979CF6C52F3）。真实双 Ghostty/bell/OSC、后台注意力和自动 diff、编辑保存/撤销、hunk stage/unstage/revert/Undo、回滚/来源保护、单实例/CLI定位、工作区替换、主题/Vim/预览/共享分栏/无项目 shell 均保持。该既有 smoke 不覆盖全部新 SCM 文件点击路径，新层定位与范围披露/懒读由前述 UI/local/OpenSSH 回环断言证明；mixed remote/local 为既有合成离线容器，不是实体远端实机。仅 codex --version，无付费模型、用户系统剪贴板操作、GitHub CI、提交或推送；临时防待机请求已释放。完整应用全量及其他平台实体运行与性能对照仍未完成，不据此标记整体 parity 完成。

## 后续本地批次：SCM 分组与键盘列表

来源见 UPSTREAM.md：固定 Mayoi scmRows/scmHeader、Space toggleStaged 规则。保留原 worker 行，缓存可见投影，无折叠直接复用原行；标题按原生 List.Header 排除键盘选择并提供 Label。提交/Load more 明确属于 Commits，选中索引跟随可见 key；折叠在 UI 更新中应用，不在行构建途中改数量。

首轮 Space 暂存/取消暂存、恢复记录与脏缓冲保护通过；折叠测试因 HasText 子串匹配（Staged Changes 包含 Changes）失败，已改精确 Find，不计首轮整体通过。修正后的折叠、刷新保持、提交映射、Space 与 local/SSH 层定位通过（scm-list-final-tests.log，34.246 秒）。随后加入 Home/End 跳过标题、Enter 保留，并完成默认无折叠的免复制路径：相关暂存/披露/2,005 文件近视口/键路由回归 PASS（scm-list-regression-tests.log，54.427 秒），随后 go vet -tags mana_bundled ./... exit 0。

缓存局部基准 PASS（scm-list-benchmark.log，Windows amd64 / Ryzen 7 5800H / Go 1.27.2，100k 行预热后一次 200 ms 样本）：2.414 ns/op，0 B/op，0 allocs/op。它只测重复缓存访问，不是投影重建、原生 GUI 帧耗时或与上游同机性能对照，不据此宣称完整性能基线。

视觉夹具先在刷新后的读回调完成前截到 Waiting for viewport，已加实际 Unstaged=disk 内容与 worker 完成的等待；分组标题左对齐。最终折叠/内容/键盘/Space 复测 PASS（scm-collapse-layout-final-tests.log，11.436 秒），scm-collapse.png 已查看，折叠只隐藏左侧组，右侧真实 staged/unstaged diff 保持。最终三平台包结果后记。本批未改终端/通知/启动/自动 diff 管线，不重复原生 smoke；上批包的 smoke 不作为当前包系统运行证据。完整应用全量、多选/树形 SCM 和实体 macOS/Linux 验证仍未完成。无付费模型、云端 CI、Git 提交或推送。

最终标题对齐源码的 tagged go vet 再次 exit 0，git diff --check 通过（仅已有换行规范提示）。最终三平台分发构建 PASS：Windows x64 20,621,071 字节，macOS arm64 18,963,489，Linux x64 20,264,638，含原生库、资源、许可证与验收文档；Windows exe SHA-256 05553AB075F3635484E2C184A7F90527226F6F3324942DCA4E89D986B52A0988。Mac/Linux 仍仅交叉构建。未重跑当前包原生 smoke 或完整应用全量，验证范围为本批相关 native Tester/本地与 SSH 夹具、vet、截图和构建；不以旧包 smoke 代替当前包。无 Git 提交/推送、云端 CI 或付费模型。

## 本地阶段：独立原生窗口生命周期（未发布）

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`：参照 `cmd/mayoi/main.go` openWindow/showing 和 `cmd/mayoi/commands.go` chooseFolderWindow，接入 `cmd/mana/native_frames.go`、`window_sessions.go` 及命令入口，保留 MIT 与原许可证。共享 Store/settings/recovery，复用已有文件、终端和窗口视图；MANA 增补跨窗口脏缓冲/写入/回滚保护、每窗监听与 PTY 清理、全局退出取消和会话重新绑定。已关闭 PTY 完成退出前保留其保护和会话所有权，不提前转交。

Open Folder in New Window…（Alt+Ctrl/⌘+O）显式创建物理窗口，同目录复用原窗口；普通 Open Folder 继续支持一个窗口管理项目。设置跨窗生效，局部关闭确认只作用于本窗，Quit 先处理所有窗口脏缓冲。会话重开使用已有 ID/工作目录，不创建替代会话。ProjectTabs 自动聚合/拆分与重启窗口分组恢复尚未实现；macOS/Linux 原生生命周期仍须实机验证。

定向 native-window 测试 PASS（native-windows-session-tests.log，19.138 秒），包含保存会话关闭重开、真实 loopback SSH 连接保留、共享设置/管理器、选择器取消及全局退出取消；相关 hunk/文件操作回归 PASS（61.599 秒），go vet 通过。原生 smoke 新增真实双窗口、中文/emoji 脏缓冲、CLI 归属定位、局部/全局关闭取消、保留其他窗口真实 shell；初次通过，最终源码重建后仍须复测。无付费模型请求、云端 CI、提交或推送。此记录取代前文“第二原生窗口入口未开放”的当前状态，不代替完整 parity 证据。

最终跨平台修正与验证：原文件名 native_windows.go 被 Go 当作 Windows 专用源，首次 macOS 构建缺失窗口方法而失败；已更名 native_frames.go，测试同步更名 native_frames_test.go。更名后 Windows 窗口定向测试 PASS（native-frames-final-tests.log，13.667 秒），go vet -tags mana_bundled ./... exit 0。macOS arm64 与 Linux x64 交叉构建通过；不等于实体平台运行。

更名后的最终 Windows exe SHA-256 0F03791A6A52FDF5E36AC78C48648A450E7ED1460D04B979D8D1687C105036FB，原生 smoke native-smoke-native-frames-final.json exit 0 / passed=true / native_multiwindow_lifecycle=true，启动与退出时间见相邻 .json.log。实际双窗口脏缓冲关闭确认截图 .json.windows.png 已检查；全部既有 smoke 字段通过。仅普通 shell 与 codex --version，无付费请求。当前完整分发大小：Windows x64 20,796,624 字节，macOS arm64 19,118,370，Linux x64 20,431,487，含库/资源/许可/验收文档。没有提交、推送或云端 CI。完整应用全量回归、ProjectTabs 聚合/拆分、重启窗口分组恢复、其他平台实机与完整性能对照继续推进，不据此宣布整体完成。

## 本地阶段：原生窗口分组重启恢复（验证中）

来源：固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff 的 cmd/mayoi/main.go launch、internal/settings/settings.go Window ID/Focused 与 cmd/mayoi/windows_test.go 场景。native_frame_state.go 改编为 MANA 物理窗口/共享 Store 的分组与 MRU/会话恢复；MIT 声明及许可证保留。既有 Mayoi Windows 和项目 Sessions 布局不替换；新增 State.NativeFrames/manaNativeFrames 只保存物理分组、活动项目/会话与稳定数字 ID。Loose files 第一个窗口保留原 key，其他窗口按 ID 分开，避免相互覆盖；未保存正文不进入 JSON，不自动重启 agent。

main.go 在 watcher/原生 frame 创建前分配已有 sessionView，保留 manifest ID 和 worktree；显式 --repo 聚焦已有拥有者。初始根验证与既有 ProjectOrder 共用，拒绝相对路径/NUL/.git、重复归属与已关闭项目。全局退出先保存完整窗口列表，关闭回调不逐个削减；局部关闭移除本窗并清理其 Loose files 布局，末窗关闭保留下次恢复。每个窗口都显式 Show，最后聚焦保存的 MRU；稳定 ID 用于原生几何 StateKey。

测试：重启分组/会话/旧状态/无项目/跨窗保护相关首批 PASS 38.322 秒。新增 scoped Loose files 测试的首轮因测试夹具未初始化 Sessions map 而 panic，修正后定向 PASS 9.687 秒。settings 测试首轮沙箱临时目录原子 rename 被拒，正常本地执行 PASS 0.513 秒。真实恢复首轮夹具写错 external 字段（应 manaExternal）；修正后仍发现后台窗口仅构建而未 Show，已修复。scripts/test-window-restore.ps1 使用正确状态字段，连续两轮实际原生启动/退出 PASS，各两窗/两份命名文本和独立 Loose files；截图已检查。旧失败日志保留，不计通过。最终相关回归/vet/完整原生 smoke/三平台分发结果后记；ProjectTabs 聚合/拆分与全部性能/其他平台实机未完成。无提交、推送、云端 CI 或付费模型。

最终本批回归：窗口/CLI/Loose files/原生窗口组/跨窗保护 PASS 48.784 秒（native-frame-state-regression.log）；旧 ProjectOrder/根校验/关闭流程 PASS 8.231 秒；随后修复 close_scope.go 关闭本窗项目时遗漏兄弟窗口的全局 ProjectOrder，定向 CloseFolder/CloseProject/新跨窗顺序断言 PASS 14.364 秒（native-frame-state-peer-close-tests.log）。最终 go vet -tags mana_bundled ./... exit 0，git diff --check 通过（仅换行规范提示）。未重新运行完整应用全量，不用定向结果替代全量。

最终 Windows 包 E3A34CEC22F504EE6A9E6585D02C1E22CD4C71CDD75E18BB0AE174F4C82219A4：scripts/test-window-restore.ps1 两轮原生恢复 PASS（native-frame-restart-current-run.log；隔离 state restore-window-3dbcb6c17d7946d990218a2e799be759）；两窗项目/Loose files 实际截图已检查。完整独占原生 smoke PASS，native-smoke-frame-state-final.json exit 0，2026-10-19 20:52:35–20:53:45 JST，所有既有布尔字段及 native_multiwindow_lifecycle=true。仅 codex --version 和普通 shell，无付费请求；临时防待机请求已释放。

三平台构建通过，随后同步分发来源说明并复核 exe hash 不变；最终完整分发（含库/资源/许可证/文档）Windows x64 20,818,595 字节，macOS arm64 19,136,885，Linux x64 20,453,458。后两者仅交叉构建，未实机运行。ProjectTabs 自动聚合/拆分、全部应用回归、其他平台实机与完整同机性能对照仍未完成；不宣布全基线完成，不请求阶段验收。按用户节奏继续本地开发，无 Git 提交/推送或云端 CI。

## 本地阶段：ProjectTabs 容器最终验证

来源与适配见 UPSTREAM.md 的 ProjectTabs 条目。首批相关应用用例整体 FAIL 51.540 秒，唯一新用例把相对路径传给既有绝对路径入口；其他旧窗口/隔离/恢复用例各自通过，未将那次整体计为 PASS。修正后 NativeProject PASS 3.109 秒，编辑共享视图/几何 PASS 1.443 秒。真实首次同窗启动进一步复现隐藏 owner 未初始化 palette 的 nil panic（隔离 state restore-window-3316d78b295148dc9ee2aa97fb1c4bb5 的 diagnostic.stderr.log，进程 exit 2），改为 rail 使用当前 active palette 并在容器绘制前初始化；增加未绘制 owner/真实容器的 UI Tester 断言后 PASS 9.718 秒。最后补独立 Undo/Redo、顶部对齐与脏文件标记，定向 PASS 9.714 秒（native-projects-final-tests.log），go vet -tags mana_bundled ./... exit 0；未重新运行完整应用全量。

最终 Windows exe SHA-256 AFFC8B6309B4FAED3BB7592E615B98CF28654BB1D68D3BFC017FC65EE7C3F643：scripts/test-window-restore.ps1 分窗两轮 PASS（native-projects-final-separated.log；state restore-window-a85cf22ea1ef4e0baf7deef75e4c73a0），加 -ProjectTabs 同窗两轮 PASS（native-projects-final-grouped.log；state restore-window-6570b96746cd4750ac99564c4e79b27b）。每个逻辑 owner 实际切换后检查命名文本、磁盘一致和独立 Loose files 并保存截图；同窗第二轮恢复确实读回 hostId=11 的两个 owner。最终顶部对齐截图已查看。

最终完整独占原生 smoke PASS：native-smoke-projects-current.json，exit 0，2026-10-19 21:11:19–21:12:27 JST；native_project_tabs_reparent=true，先真实两窗，聚合到同窗后再拆回两窗，保留相同 shell/PTY、running 状态、私有正文与 Unicode 光标；随后全局/局部关闭取消及父窗 shell 仍存活。所有既有自动 diff/终端响铃/注意力/hunk/回滚/CLI/预览/Vim 字段均通过。此检查证明进程与模型保留，迁移后 terminal GPU 画面专项对照仍待补充。仅 codex --version 与普通 shell，无付费模型，临时防待机请求已释放。

三平台构建成功；分发来源说明同步后重新量完整大小，数值见本批随后记录，exe hash 不变。Mac/Linux 仍仅交叉构建。明确剩余：旧单 application 多项目的逐项目拆分、聚合 rail 拖放/完整上下文菜单/滚动、跨逻辑组 Next attention、完整应用全量、实体 macOS/Linux 与全部性能对照。没有提交/推送或云端 CI，不宣布整体基线完成。

本批最终完整分发（同步来源说明后，含原生库/资源/许可证/文档）：Windows x64 20,846,573 字节，macOS arm64 19,155,487，Linux x64 20,483,484。Windows hash 与上述最终原生 smoke 一致；仅分发来源文本随后同步，未改可执行文件。git diff --check 通过，只有既有 LF/CRLF 规范提示。

下一步实现方向：旧多项目 application 可优先在启动时、任何文件/监听/PTY 创建前拆成项目 owner，复用当前 NativeFrames/hostId 在同一物理窗显示；运行期新目录经窗口容器路由创建 owner。避免在运行中移动已捕获原 application 的文件/会话回调。此为下一步方案，尚未实现；并需补跨 owner Next attention 与迁移后真实终端画面验证。

## 本地阶段：旧组项目 owner 与跨组注意力

固定来源、MIT 与适配见 UPSTREAM.md。本批 native-owners-tests.log PASS 37.535 秒，覆盖真实 Store manifest/两个 worktree/管理别名/布局引用、旧组拆分幂等与拒绝移动活文档、同窗/分窗运行期目录和排队路径、跨 owner Next attention、原窗口/CLI/rail 回归。原 rail 展示截图用例因未设置 MANA_TEST_SCREENSHOTS 明确 SKIP。随后实际 SSH UI/搜索/保存/重连回归 PASS 89.447 秒（native-owners-ssh-drop-tests.log；该筛选只有 SSH 实际匹配，不算 FileDrop 覆盖）；Windows 不能建立原生 symlink 的子项范围明确跳过。独立补跑 FileDrop 与 owner 回归 PASS 27.384 秒（native-owners-background-drop-tests.log），修复后台投放已有目录时不得重置该 owner 的所选会话/SCM，新增目录还原原前台。

最终 owner UI 流程 PASS 19.074 秒（native-owners-queue-final-tests.log），新增真实 UI Tester 渲染隐藏 owner 队列，验证目录创建后剩余文件继续到新 owner、1-based 行列到第 3 行第 2 列，以及原私有正文保留。native_projects.go 为隐藏 owner 推进 launch 请求，避免仅 active.view 驱动时的停滞。最终 tagged go vet exit 0，三平台构建通过。没有重跑全部应用包全量。

中间 Windows 包 A2CF2A6136FD6FDEFCA7296498881DE4CD7B943062D86C7BF75206ABA42412A3 的 12 次恢复及完整 smoke PASS（native-smoke-owners.json，2026-10-19 21:26:34–21:27:43 JST），但其 projects-terminal.png 实际仍是跳转前的编辑器画面，不能据此声称迁移后终端画面通过。已新增 nativeFrame.shown：restore probe 和跨 owner 终端捕获都等待目标 owner 的实际 UI 构建完成；终端发送真实 BEL+MANA_NATIVE_REPARENT 输出，Next attention 从其他 owner 跳转后才截图。旧错误截图和中间日志保留。最终包当前复测结果后记。

scripts/test-window-restore.ps1 新增 LegacyGroup（有 NativeFrames 的旧多项目组）、LegacyState（无 NativeFrames 旧 state），各自可叠加 ProjectTabs；不变更用户状态，三种来源×两种模式×两轮原生启动。Startup 拆分发生在文件/监听/PTY 前，关闭项目旧 UI view 丢弃，manifest/checkpoint/worktree 保留。既有受管理 worktree 别名继续同属原 session owner，独立项目才分离。

最终原生与构建证据：Windows exe SHA-256 68AC4C898015A450F559FA63CAD9BB5643A9FB13AE1D4D531F873B508D45A240。native-owners-current-{separated,grouped,legacy-group-separated,legacy-group-grouped,legacy-state-separated,legacy-state-grouped}.log 六组各连续两轮 PASS，共 12 次真实启动恢复；最新等待 shown 的探针逐 owner 实际绘制后捕获文本。完整独占 native-smoke-owners-current.json exit 0 / passed=true，2026-10-19 21:36:55–21:38:04 JST，native_cross_owner_attention/native_reparent_terminal_capture/native_project_tabs_reparent 及全部既有布尔项为 true。

最终 projects-terminal.png 已人工查看，确实是原 shell 面板，显示 [Console]::Write([char]7) 后的 MANA_NATIVE_REPARENT 输出与提示符，取代中间错误截图证据；source/child 的私有正文、Unicode 光标、原 PTY 与退出保护检查仍通过。原生多窗口 fixture 的新目录现经实际 switchFolder 高层路由创建。仅普通 shell/BEL 与 codex --version，无付费请求。临时防待机请求已释放，测试过程中无并行构建或测试。

三平台最终构建通过；Mac/Linux 仅交叉构建。来源文档同步后完整字节数随后追加，exe hash 保持上述值。Go vet 通过，相关广回归 37.535 秒、owner/ProjectTabs 20.661 秒、SSH 89.447 秒、FileDrop/owner 27.384 秒、最终 owner 与隐藏队列 19.074 秒分别见上述日志；不将这些定向结果称为整个应用全量通过。聚合 rail 的滚动/拖放/完整菜单、全量应用回归、实体 macOS/Linux 和全部同机性能对照仍未完成。没有提交、推送或云端 CI。

本批最终完整分发（来源文本同步后）：Windows x64 20,867,507 字节；macOS arm64 19,173,669；Linux x64 20,501,346。可执行文件与最终原生 smoke hash 相同，macOS/Linux 尚未实机运行。

## 本地阶段：项目栏滚动/菜单/拖动与受保护关闭

来源 UPSTREAM.md。相关目录/会话/关闭/ProjectTabs/顺序回归 PASS 34.321 秒（native-rail-regression.log）。逐步补齐菜单项、末尾排序、LF 响铃提示、目录投放与更严格角标位置后，最终独立 NativeRail UI 测试 PASS 7.357 秒（native-rail-all-tests.log）；测试实际 Scroll/Press/Move/Release/RightClick/ChooseMenuItem/DropFiles。Copy Path 写入 headless 剪贴板，不改用户系统剪贴板；Reveal 未自动启动系统文件管理器。关闭用例覆盖 Keep open、Save and close 等待异步保存、Discard 保持磁盘、Close Others 取消停止、坏 state 保留私有缓冲；容器移动失败恢复状态。

最终 tagged go vet exit 0，三平台构建 PASS。Windows exe SHA-256 85F6EBA977797A8BFF485BD85F54296D39870B78C6D8C5422E25D98D8C2E1BAD，12 次三类状态/同窗分窗恢复 PASS（native-rail-restore-*.log）。完整独占 native-smoke-rail.json exit 0 / passed=true，2026-10-19 22:13:12–22:14:31 JST，新增 native_project_rail_move_close=true：在原运行 PTY/私有缓冲不变时排序，创建第三个项目，脏关闭取消，再明确丢弃仅该项目，磁盘仍是原正文、父 shell 继续运行、同一原生窗口和另外两个 owner 保留；之后既有分窗/关闭/全局取消仍通过。全部既有自动 diff/hunk/回滚/实际 BEL/CLI/Vim/预览字段通过。projects-terminal.png 已查看，实际原 shell 输出仍正常。

12 项目 headless 性能对照（六样本/同机 ABBA）与限制见 performance-local-stage.md，不将局部较快样本解释成整体达标。Mac/Linux 仍仅交叉构建，系统 Reveal、第一至第九项目快捷键/全部命令覆盖、完整应用全量和真实平台/全性能审计仍待继续。临时防待机请求已释放，无付费请求、Git 提交/推送或云端 CI。

本批最终完整分发（来源文本同步后）：Windows x64 20,913,728 字节；macOS arm64 19,225,490；Linux x64 20,548,079。exe hash 与最终原生 smoke 相同，仅来源文档随后同步。Mac/Linux 没有实机运行。

2026-10-19 22:17:53 JST 已启动当前候选的全部 Go 包回归：go test -tags mana_bundled -count=1 -timeout=40m ./...，日志 build/local-stage/full-go-tests-local.log；此时仍在运行，不能计为全量 PASS。测试期间不并行构建/原生 smoke/基准，源码保持当前候选；临时防待机请求将在该进程结束时释放。后续结果另记。

全量运行期间只读审计发现尚待修正的入口差异：Next/Previous Project 的 cycleProject 仍遍历旧 application.projects，不能切换聚合后的 nativeFrame.tabs；固定上游 commands.go shortcuts/showTabKey 的数字标签/项目快捷键尚未接入（1–8 选择对应项，9 选择最后一项）；Loose files 的 Quick Open 按钮/默认快捷键可用，但命令表 available 限制为 project 非空，导致命令面板和自定义绑定不可用；Close Project 命令仍进入旧单根关闭，与新项目栏的整个逻辑项目关闭范围不同。这些是当前未修复项，项目栏定向通过不覆盖它们。另确认 agent 配置在各 owner 以值复制，保存后的回调只更新当前 owner，需补跨 owner 配置更新/避免旧副本覆盖其他绑定的回归。待当前全量结束后修改源码并另记结果。

该全量命令最终 exit 1：应用包耗时 1303.361 秒，唯一失败为 TestSCMRangeSelectionAndSpace/ssh-tree，批量暂存处达到 commitHarness 的 20 秒 UI 等待上限，状态仍为 Preparing reversible SCM index operation。内部所有有测试包通过，其中 sourcecontrol 667.505 秒、workspace 577.159 秒；无测试文件的生成演示目录不计覆盖。此结果不是全量 PASS，也不能仅凭超时推断产品数据错误或环境原因；接下来先独立复现同一 SSH 路径，再处理。测试期间候选源码保持不变，临时防待机请求随进程释放。

## 本地阶段：导航、配置共享与全量失败复核

全量唯一失败的 SSH 多选暂存独立重现三次（full-failure-ssh-selection-repro.log，exit 1，104.618 秒），均在原 20 秒 commitHarness 等待预算到期，不能归为全量竞争才出现。仅测试 harness 的远程预算调整为有界 90 秒，本地仍 20 秒，产品事务安全检查未删减。完整 list/tree/ssh-tree 用例通过（ssh-selection-budget-tests.log，85.057 秒）：SSH 暂存实际 24.795 秒、取消暂存 23.045 秒，验证三个选定文件、未选文件、原有暂存内容、恢复记录与索引结果。此处修正等待预算，不把它描述成远程性能优化或已经达到性能基线；原全量 FAIL 结果保留，未重写为全量通过。

新增导航首轮 navigation-config-tests.log FAIL：无控件焦点项目的数字快捷键需要上游 Context.Shortcut 全局入口；Loose files 夹具未显式传本地 Root、关闭夹具未绘制提示。后续 v2 仅剩混合标签夹具把“插入当前标签之后”的 diff 当作末尾，已明确把 diff 排到末尾，覆盖超过 9 项的真正末尾选择。两个失败日志保留；宏取消后停止调度是另由源码审计发现并补用例，不把它误述为首轮已经运行的失败用例。

navigation-config-tests-v3.log 最终 PASS 14.151 秒，8 项全部实际执行，包括 Ghostty DLL/内存连接真实 VT 按键拦截、终端自定义绑定和过期代际；不计为物理按键/系统剪贴板实机完成。其余覆盖 12 项目实际 UI 键盘/重排循环、原会话/私有正文/光标、数字末尾/当前列/混合标签、自定义绑定/移除/和弦、隐藏宏不续写、Loose files 命令面板/自定义入口和整个 owner 关闭取消、跨 owner agent 选择/配置顺序保存及失败不发布。未运行付费 agent，未提交、推送或触发 CI。既有流程回归、最终构建及原生复测后记。

既有流程回归 navigation-legacy-regression.log PASS 79.446 秒：宏串行/异步保存/失败停止/确认/终端代际、原键绑定覆盖/热加载/焦点、关闭/坏 state/会话和别名归属、Loose files、真实回环 SSH 窗口关闭、旧项目组/隐藏队列、跨 owner 注意力、项目栏保存取消/排序/菜单/投放与 ProjectTabs 聚合拆分。Go vet -tags mana_bundled ./cmd/... ./internal/... 与最终 navigation-final-vet.log 均 exit 0。

Windows amd64、macOS arm64、Linux amd64 本地构建全部通过（navigation-*-build.log）；后两者仅交叉构建。Windows 最终 exe SHA-256 C50A43A70E2E7FFDCBB6A9BEE001240C9D46815B29DF931EC4F6B654EEA730C1。本批完整分发（含库/资源/许可/来源/验收文本）：Windows 20,922,924 字节，macOS 19,227,134，Linux 20,553,691。随后仅来源文本的同步若改变体积会另记，exe 不变。

最终 Windows 原生 native-smoke-navigation-diagnostic.json exit 0 / passed=true，2026-10-19 22:57:22–22:58:41 JST，native_project_command_navigation=true：真实原 PTY/私有缓冲保持时，通过 Next/Previous Project 切换再返回；通过 Close Project 命令取消关闭，再丢弃仅第三 owner，父 shell/兄弟项目继续。所有既有 BEL/自动 diff/hunk/回滚/窗口聚合拆分与本地/远程混合文件检查通过，仅普通 shell 与 codex --version。原终端 projects-terminal.png 和脏缓冲关闭 windows.png 均已查看。

首轮 native-smoke-navigation.json 保留 passed=false/stage46 的 Loose files shell 路径等待超时；该轮 exe exit0 不是 smoke PASS。第一次包装器使用有符号十六进制参数导致临时防待机调用/释放转换失败，原生程序仍正常启动并完成失败报告；没有建立该请求。第二次改用明确 uint32 数值，并按既有 loose_terminal_test.go 对测试环境隔离 PSModulePath，只供本次 Windows PowerShell 使用系统模块，未更改用户执行策略或产品 shell 行为。确认宿主原环境含 Codex 运行时 PowerShell 模块目录；在规范后的环境、相同产品断言和 120 秒期限下整套通过，但首轮没有终端文本诊断，不能断言卡住的具体模块/提示。源码随后增加失败时终端输出字段，便于后续排查；最终原生 exe hash C3E5519F7023EDBA28ECDCB81AC007DD412CF19C038C4B03B45926DC0AD541D7，取代本批先前构建 hash。第二次临时防待机请求正常释放，运行期间没有并行测试/构建/基准。

当前仍未完整功能/性能达标：完整全量 Go 回归的失败已定位为测试等待预算，修正后的相关回归通过，但尚未在最新全部源码上重新跑完整套；macOS/Linux 实机、系统剪贴板/IME/真实安装/Trash、全性能对照继续。原生截图还显示聚合项目栏旁的旧项目/会话导航和多层工具栏占用较大，需继续简化布局并保留会话/注意力入口。此次未提交、推送或运行云端 CI。

最终同源分发已完成：Windows x64 20,923,243 字节；macOS arm64 19,227,469；Linux x64 20,558,106，包含 native 库/资源/许可和更新后的来源/验收文本，Windows exe 仍为上面的 C3E5519F…541D7。最终 Go vet 明确记录 exit0 于 navigation-final-vet.log；先前空输出经 Tee 未生成 navigation-vet.log，不把缺失文件作为证据。git diff --check exit0。所有本轮测试/构建/原生进程已结束。没有 Git 提交/推送或云端运行。

## 本地阶段：紧凑顶栏与按需会话面板

来源见 UPSTREAM.md。固定 view.go titleBar/commandCenter/keyed main-sidebar 及 app_test.go TestCommandCenterFitsNarrowWindow 改编。workspace_chrome.go 复用原命令注册表，不复制 SSH/文件/agent 后端；原生 main/sidebar 稳定 key 保留文件视图。文件模式默认不显示旧会话导航，Changes 审阅自动显示；显式开关为 owner 的运行期 UI 选择，ProjectTabs 聚合/拆分不应重置。全局 Next attention 始终可用，小于 600 px 的 Sessions/Settings 在菜单中。

首轮 compact-chrome-tests.log FAIL：测试把 legacy rail 的 48 px 计入展开差值、异步菜单未消费回调；修正夹具（没有删减缓冲/光标断言）后，v2/v3 分别通过。最终 compact-chrome-final-tests.log PASS 14.882 秒：实际 UI 验证反复展开/收起 260 px 面板恢复原宽度、原私有文本/光标/文档身份保持、菜单从 Loose files 返回原 source、隐藏列表仍有 Launch agent、后台注意力跳原终端及固定上游 760/360 尺寸/目录让位/名称边界。另检验 720 px 下全部主要顶栏控件可见。headless compact-editor.png 已查看，含私有 Unicode 样例；该截图不计实体窗口截图。

较广 compact-chrome-regression.log PASS 92.832 秒：编辑侧栏/右侧/快捷键/Vim让位、宏串行/失败/确认/作用域、混合标签拖放/共享缓冲/VT、项目栏/窗口聚合与旧 owner/队列/注意力、导航/命令/关闭保护均通过；ProjectRailNativeShowcase 因未设环境变量明确 SKIP，不计完成。窄窗最终补丁后，设置/主题/查找替换/Markdown+Vim/键绑定冲突和当前宽窄布局回归 PASS 13.269 秒（compact-chrome-focus-regression.log）。Go vet 初轮与该补丁后 exit0。未运行付费模型、提交/推送或云端 CI。

界面仍有需要继续整理的区域：列锁定/标签/编辑工具仍是多行；极窄窗同时显式打开 Sessions 与 Files 两栏的布局尚须继续优化；完整应用全量、平台实机和全部性能不由上述定向通过代替。最终 ProjectTabs 面板保留用例、构建和真实 Windows smoke 结果后记。

最后新增的 ProjectTabs/Sessions 独立性及相关工作区回归通过（compact-chrome-layout-tests.log，40.468 秒），同时覆盖真实回环 SSH 文件拖放和替换/旧磁盘冲突保护；最终 go vet exit0 明确记录于 compact-chrome-final-vet.log。原生 owner 的 ProjectTabs 命令不再重置 Sessions 的显式开关，旧 non-native host 保留 legacy rail 的折叠行为。

三平台最终同源构建通过（compact-chrome-*-build.log）；macOS arm64 和 Linux amd64 仍只交叉构建。Windows exe SHA-256 909BC54B294918225518F6417102537A96903CDD6FAD0E57BC83289FBD8F9F0B。构建时完整分发字节数：Windows 20,939,205，macOS 19,245,703，Linux 20,572,020，含库/资源/许可证与来源/验收说明；随后仅来源文本同步会另记。git diff --check exit0。Windows 原生正在独占复测，未提前计通过。

最终 Windows 原生 native-smoke-compact-chrome.json exit0 / passed=true，2026-10-19 23:19:28–23:20:46 JST；所有既有自动 diff/hunk/回滚、真实 BEL/Notify、原 PTY、项目命令/关闭、聚合拆分、CLI、Markdown/Vim/预览及工作区替换字段通过。原生 projects-terminal.png 与 windows.png 均已查看：紧凑中心顶栏已实际绘制，编辑/终端区域不再常驻旧项目/会话列表，原 shell 显示 MANA_NATIVE_REPARENT，关闭确认保持 Unicode 私有正文。source/caret/原进程保护检查通过。仅普通 shell 与 codex --version，隔离状态与既有系统 PowerShell 模块测试环境；临时防待机请求正常释放，期间没有并行构建、测试或基准。最终 hash 与上述 909BC54B…F9F0B 相同。UI Tester 的 360/760 px 不能替代所有平台实体窗口/IME 验证，完整应用全量与完整性能仍未完成。

本批来源文本同步后完整分发：Windows x64 20,939,499 字节；macOS arm64 19,245,997；Linux x64 20,572,314。可执行文件保持最终原生 hash。所有本轮进程已结束，未提交、推送或运行云端任务。

## 本地阶段：列内工具/原生基准准备

来源 UPSTREAM.md。固定 tabs.go/view.go 的标签末尾操作/预览按钮改编于 mixed_tabs.go/document_tools.go，Lock/Split 合入 35px 栏，移除独立 Working column 行，正文 drop 区按新栏高更新。菜单回调保留原 workspace/tab 解析保护，宽列按钮仍同步打开原文档的查找/评论；Save/预览保持可见，窄列不撑高工具栏。新增跨 owner Vim 偏好发布，保留旧 editor.json。

编译时误用未提供的 ToggleWordWrap API，立即改为调用已有 view.wordWrapTab。column-tools-tests.log 初轮 FAIL：Split 夹具忽略了锁定自动产生工作列，以及改变了可见 Replace 按钮的同步行为；修正原列按钮点击/等待条件及同步操作后，column-tools-tests-v2.log PASS 11.630秒。新增用例覆盖真实鼠标锁定/分栏、共享 Undo/Redo、后台列菜单绑定、窄列控件边界、不写私有正文及后台 owner Vim 开关；Markdown/Vim 旧用例仅改选择菜单入口，原隔离/输入/保存/预览断言保留。

较广回归 column-tools-regression.log PASS 68.038秒，覆盖锁定空列/恢复/上限、图像列/缓存、混合标签拖放/终端 VT/私有缓冲、数字导航、评论/预览、tab 关闭保存/冲突/迟到回调、Markdown/SVG 和宽窄主框架。最终 Go vet exit0（column-tools-final-vet.log）。性能采集和下述诊断期间没有并行测试/构建/原生 smoke。

性能夹具改用真实单 nativeFrame 容器，避免旧 a.view 夹具额外显示 legacy rail；复用八文件数据、原始 editor.go 字节、60倍大文档、1200x760 dark、AutoSave=true 对齐上游 Default、16ms 帧时间及30帧+末帧预热。MANA额外等待异步文件加载完成，临时文件中验证每次输入确实新增一个字节。源文件 SHA256 59F17E66CB50F3F8BF804374CD757C3D78FCF5B70B1CA122AAA62025E09A5325，26,633字节，大文件1,597,980字节。缺少本地固定参考时基准会明确 SKIP，不计 CI完成。

夹具首次1x检查因错误要求选中光标后 scrollY仍为4000而失败。忽略目录额外加入上游几何诊断测试（原产品/原基准不改），首命令工具路径cwd错误未运行，正确命令通过；原选择后实际约2955/2923px，MANA实际Select路径约3160/3242px，后者作为 start-scroll-px 记录；几何/视口/sticky行为仍有功能差异，已登记继续迁移。column-tools-bench-fixture-check-v2.log 单次全部运行成功，只作为夹具校验。

四批 ABBA（Mayoi→MANA→MANA→Mayoi，Go1.27.2/Windows amd64/Ryzen5800H/GOMAXPROCS16/只读模块/200ms/count3）实际均运行到结束；但最后参考批次 perf-editor-native-mayoi-reverse.log 存在 BenchmarkIdleFrameTabs/10 的 TempDir RemoveAll 文件占用子失败，虽输出末尾 PASS 且进程 exit0，不能计为基准成功。该项只有5/6有效样本，其他各6，合计107/108样本。较大波动、视口/sticky差异和参考资源清理问题均未消除，所以 perf-editor-native-summary.json 明确 invalid-for-performance-gate，不发布速度比或据此判断达标。原始四日志与全部样本保留，未来应先完成视口/sticky与参考生命周期再重测。Windows原生/分发结果后记；未提交、推送、CI或付费模型。

## Windows 原生确认复核（2026-10-20 JST）

保留 native-smoke-column-tools.json 与 native-smoke-column-tools-ack.json 两次 stage2 失败。前一 Go 确认逻辑没有覆盖 Windows 实际 PowerShell helper，尾参数未绑定；已补显式 switch，普通 demo 及 notify-only 保持原行为。实际 PowerShell 子进程等待测试 PASS 13.327秒（column-tools-windows-helper-tests.log），包含超过普通3秒尾部仍存活和确认后退出的检查，避免只测试另一平台的 worker。

最终修复候选 native-smoke-column-tools-ack-v2.json PASS，报告 auto_refresh_while_running、native_project_command_navigation、后台注意力、真实 BEL/PTY、双窗/重挂接/关闭保护、会话cwd、Markdown/Vim/SVG、hunk/回滚/undo和 CLI 转发均 true。两份文件 ModTime 到界面观察的估计延迟分别2197ms/1965ms；这是单次 smoke 观测，不是性能基准或刷新优化承诺。全局120秒测试截止没有放宽，没有付费 agent 请求。检查实际 projects-terminal/windows 截图，PTY 重挂接内容仍在，中文/emoji 私有正文和关闭取消界面正常，列锁/分栏与菜单/Save 位于紧凑栏。Windows 包20968066字节（包含原生库/说明/许可）；最终三平台重建与完整测试另记。

修复确认路径后最终 vet exit0（column-tools-windows-helper-vet.log），同源交叉构建 macOS arm64为19264100字节、Linux x64为20598321字节；Windows x64为20968066字节，exe SHA256 EA03464ADD1E17858CA8CCC60CA96C8F521E7DF89363F81E4820F291BCD23491。包括 native lib、资源、说明与许可证；macOS/Linux未实机运行。go test -tags mana_bundled ./... -count=1 -timeout15m 的完整候选回归已启动，运行结果后记，尚不以定向通过替代全量结果。三个候选的生产源码与完整测试启动后保持一致。

## 完整旧候选回归结果与后续（2026-10-20 JST）

column-tools-full-tests.log 退出1：cmd/mana包达到15分钟总预算，当时 SSHProjectFilesSearchSaveAndReconnect 仅运行5秒，不据此称该SSH用例自身超时或全套通过；其他 internal 包均通过（editor19.140秒，sourcecontrol563.941秒、workspace488.594秒等）。应用另有 ProjectOrderRestore 的拖动等待失败，独立21.830秒再次失败。位置诊断明确源标签位于标题栏 X751/Y11，而非48px项目栏：紧凑 command center 新增了同名文件夹文本，旧 tt.Find 取到了它。给 legacy 项目按钮增加 Project tab 可访问名称，测试用精确按钮名并断言源位置在 rail 内，继续验证真实拖动，不放宽等待或替换成直接 moveProject。完整旧候选结果不可冒充新 sticky 源码全量通过。

sticky 来源、失败实验与 overlay/接入分界详见 UPSTREAM.md。actual internal/mayoi/editor 全部通过10.897秒；最终生产源码的应用侧回归、vet、三平台构建继续。完整性能对照仍 invalid-for-performance-gate，新增功能通过不替代重新测量；本轮未提交/推送或云端CI。

后续来源核对与接入：完整原样上游六文件+editing.go的规范换行比较均相等；具体 hash 保存在 sticky-upstream-source-check.json。置顶缓存改为显式接收每帧解析的 palette，保持 Configure(nil) 跟随系统主题，不把临时 fallback 写回全局偏好。新增系统明暗切换用例通过。最终编辑包全部 PASS 11.537秒（sticky-editor-final-tests.log），vet exit0（sticky-final-vet.log）。应用相关回归 PASS 37.130秒（sticky-app-regression.log），其中项目排序已用明确 Project tab 名称和 rail 边界继续真实拖动/持久化/脏缓冲断言。sticky-editor.png 实际检查显示函数/if/for置顶行和原行号，正文接续正确；不是系统原生窗口截图。

sticky 最终同源分发：Windows x64 20997060字节、macOS arm64 19299078字节、Linux x64 20628339字节（sticky-*-build.log，均包含原生库、资源与许可文本）。Windows exe SHA256 512A2532F1353DBEF26EF1ACE912D3737D13B75FEDB2CA2CDADE1D189717DEC5。macOS/Linux只交叉构建，未实机运行。

native-smoke-sticky.json 最终完整 PASS（2026-10-20 00:40 JST），终端/BEL、双会话存活时自动diff、hunk/回滚/undo、原生多窗/项目重挂接、SSH混合本地文件、Markdown/Vim/SVG和CLI转发标志保持。文件观察估计2399/2174ms仅单次 smoke，不作为性能基准。原生运行独占，没有并行测试/构建/基准或付费请求。完整应用回归随后枚举全部顶层用例，按最多60个一批独立进程、保留 -json 每例结果/每批退出码/明确跳过、核对全部名称与源码指纹（sticky-app-batches-*），结果尚待完成，不冒称全部通过。

## 面包屑隔离准备（尚未接入候选）

固定 Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff view.go breadcrumbs、icons.go ChevronRight 已与 GitHub 固定源规范换行比较一致（breadcrumb-upstream-source-check.json）。.tools/breadcrumb-port 提取原 innermost-two scopes、scopeLabel、按钮样式和 jumpToScope 路径；保留现有单行文件路径/tooltip，作用域以原 buffer/version token 绑定，点击经既有 postTabAction 按原文档/列执行，避免迟到回调跳进替代文本/工作区。preview不显示代码作用域，窄列继续保护菜单/Save。当前348项回归源码指纹未改变，此准备只在 Go overlay 生效，不能称已整合进生产包。

首次新增长文件精确视口测试 FAIL（breadcrumb-overlay-scope-position.log）：Focus/resync 的旧 pin 覆盖了显式作用域定位。隔离 API 在原 jumpToScope 后取消旧 pin/reveal；复核PASS（v2）。核心测试含末两级/Unicode/纯文本Markdown排除/同buffer兄弟光标/foreign/version/close与队列后变化，实际UI含后台列导航/私有正文不写盘/窄列边界/迟到工作区。隔离完整编辑包PASS12.528秒、相关应用PASS30.027秒、vet exit0（breadcrumb-overlay-editor-final/app-final/vet.log）；breadcrumb-editor.png 已检查两列路径与不同作用域、Save仍可见。等全量旧候选结束后再决定接入与正式构建，未把overlay通过替代生产包验收。

参考性能清理扩展另补普通功能测试（不是benchmark采样）：主动启动真实Git lookup/index IO，再执行同一有界shutdown/drain/关闭highlighter，并由Go的TempDir清理检测残留目录锁。reference-cleanup-lifecycle-test.log PASS6.521秒（用例0.43秒）。这个结果证明该功能夹具可清理，不证明旧ABBA失败一定仅由此引起，也不证明正式反向测量/完整性能已通过。

## Windows 实体路径与 junction 修复（本地验证中）

旧 sticky 候选的348项应用回归已核对完成：345 PASS、3 SKIP、0 FAIL，6批退出0且名称集合/源码指纹一致（sticky-app-batches-summary.json）。跳过为两个显式截图开关以及目录symlink权限不足；symlink未运行不冒充通过。该结果属于Windows哈希512A...的旧候选，不能转用于以下已修改源码。

为补Windows物理目录别名覆盖，真实mklink /J测试先发现 filepath.EvalSymlinks 返回原别名（windows-junction-overlay-tests.log）；改用 os.Stat/os.SameFile 确认目标身份后，直接证明 validateLocalFile 接受了指向 .git 的junction（windows-junction-overlay-validation.log），普通目录对照正常。当前Go1.27.2 os/types_windows.go把mount-point视为ModeIrregular，filepath的symlink遍历不等于所有物理别名解析，不能只修测试断言或依赖特权symlink用例。

新增 internal/physicalpath：Windows使用metadata-only CreateFile+GetFinalPathNameByHandleW、共享read/write/delete、始终关闭句柄，按API返回的UTF16长度扩容，规范DOS/UNC并保留Volume GUID命名空间；失败返回错误，不降级为字符串路径。其他平台继续原filepath解析（绝对路径）。API合同核对微软官方 GetFinalPathNameByHandleW/CreateFileW 文档，不复制Go实现；MANA代码MIT。10处既有本地路径校验/身份比较文件改用同一解析：instance、workspace、sourcecontrol/index、editor/api、filecopy、Markdown preview、folders、layout、remote_transfer_dialog、save_dialog；原SSH分支与数据格式保持。checkpoint额外比较物理父目录与预期相对位置，拒绝重定向到会话外、会话内另一目录或Git元数据。

真实junction（非symlink替代）测试通过：physicalpath 0.135秒、instance1.274秒、editor14.726秒、Markdown8.448秒、workspace18.203秒、app12.836秒（physical-path-junction-boundaries.log）。覆盖metadata/外部/普通目录、单实例同状态别名、Unicode/超过260字符、DOS/UNC/GUID格式、回滚到另一受管会话被拒绝且源与peer完整快照保持、打开目录和下载保护。UNC/GUID仅格式单测，不冒称网络共享/未挂载卷实机。普通工作区内别名编辑允许，checkpoint对重定向父目录保持更严格拒绝。原symlink权限跳过仍独立记录。

面包屑overlay亦已按上一节验证后正式接入（column_view/icons与新增editor模型/UI/test），不再仅存在隔离目录。组合候选正在先定向、vet，再-p1完整internal测试与新一轮全部app枚举分批，防止Git密集包并行拖慢。本批完成前不宣称全量通过或发布，之后重建与native验证。

组合候选实际源码定向应用 PASS12.291秒（physical-breadcrumb-app-targeted.log），执行管线通过go vet退出码检查后才进入internal完整测试（vet空输出未创建Tee日志文件，不以缺失日志当作另外一次运行）。新源码保持冻结，internal全量采用-p1，已完成包的输出见physical-internal-full-tests.log，最终结果与后续physical-app分批待完成。对应旧sticky-app分批348/345PASS/3SKIP的完整结果仍独立保留，未用来覆盖新源码验证。

组合候选三平台构建完成（physical-breadcrumb-*-build.log）：Windows x64 21011221字节，macOS arm64 19300615字节，Linux x64 20637892字节，含原生库/资源/README/来源/许可；Windows exe SHA256 877799FEF63392EAB76F041DE6A8AB2C5A662629B69D4BA2FCB853F8FDB34C19。Mac/Linux仅交叉构建。此包已经包含junction修复与面包屑；native-smoke-sticky.json来自此前候选，不能作本包原生结果，新完整内部/app测试进行中，待终结后独占native复验。没有提交/推送、云端Actions或付费agent测试。

## 组合候选完整回归（2026-10-20 JST）

physical-internal-full-tests.log 所有internal包通过（-p1），包含sourcecontrol417.269秒、workspace320.270秒和真实junction/实例/编辑/Markdown。physical-app-batches-summary.json complete=true，352项精确枚举全部结束：349 PASS、3 SKIP、0 FAIL，每批退出0/名称集合一致/源码指纹保持。跳过仍为两个截图开关和Windows目录symlink权限，不能改为PASS。此结果对应Windows21011221字节的物理路径+面包屑候选；下一节尚未接入的兼容适配不在这352项结果中。

## 旧目录别名兼容：隔离验证

legacy-junction-reopen-diagnostic.log 证实旧UI根为junction别名时，重开同一路径新增物理根项目，原私有正文/评论留在旧空间。新 .tools/legacy-alias-port 仅overlay：主线程快照现有/保存的根键与打开文件（脏缓冲优先），后台匹配实际路径并复用原键，不迁移会话ID或重写旧state；覆盖Open Folder/新窗口/rail目录投放/文件批次/CLI/启动参数，SSH解析保留原路径。CLI与文件批次按父目录识别已打开文件，叶文件即便已删除仍交回原缓冲，不读另一份磁盘正文。内部文件批次不额外扫描目录身份。

新增缓存重定向测试先FAIL（legacy-alias-overlay-edge-tests.log）：同一worker内旧junction缓存可选到已改指向.git的根；选择旧根改为重新解析后拒绝复用。五个overlay用例最终全部PASS6.933秒（v2）：旧项目/私有正文/评论复用、缺失文件跨窗口CLI和位置保持、启动只读恢复旧键、重定向metadata拒绝、批次复用私有缓冲。第一次准备脚本的字符串拼接导致暂存Go语法错误，格式检查报错后修正，未改生产源码，不当作测试通过。相关较广overlay回归/vet进行中，生产候选仍保持上一节源码。

## 本地保护补充：目录别名与既有缓冲（隔离验证）

旧目录别名兼容 overlay 的五项真实 junction 测试通过，较广打开/CLI/窗口/文件投放回归通过130.756秒，随后 go vet exit0；该结果仅对应 .tools/legacy-alias-port，尚不冒充生产源码验证。新保存诊断实际复现：打开 alias 后把它改指向含相同原文的另一目录，旧 hash 校验仍可写入新目录。失败证据 save-scope-junction-diagnostic.log 保留。

.tools/save-scope-port 的候选修复在打开时记录校验后的实际文件路径，保存请求携带该身份，worker 复核并在实际路径读取/写入；UI/layout 仍保留原逻辑路径。磁盘观察也传入 UI 捕获的身份，防止 Reload 从改向目录取回内容。Save As 的明确新目标仍用原导出/覆盖确认流程，SSH 保持原远程路径与 stamp 检查。整包编辑测试 PASS10.671秒；增强测试同时验证未改向别名可读、改向后观察拒绝，PASS1.432秒。应用组合回归/接入/重建/原生仍待完成。此为MANA保护扩展，不是新增Mayoi导入，不声称原子消除所有文件系统竞争。

## 本地阶段：旧目录别名兼容与保存身份保护（已接入，验证中）

固定Mayoi来源版本继续为119343b4458453c0a52f9bce8238fc5903cd9eff；本批没有额外导入上游源文件。此前隔离的folder_lookup.go及打开/启动/窗口/CLI/文件批次适配已接入cmd/mana，保留旧根键、会话ID、私有缓冲和评论，不改保存数据结构。新增文件按MANA-Learn MIT声明，既有上游模块版权/许可不变。

internal/mayoi/editor/api.go增加共享documentState的物理文件身份：Open使用已验证实际路径读取但保留逻辑显示路径；PrepareSave携带原身份，WriteSave拒绝已改向路径并在校验后的实际路径操作。ReadDisk接受可选期望身份，cmd/mana/files.go在UI捕获后交worker，防止强制刷新混入另一个目录正文。Relocate在已完成的rename/SaveAs后重新捕获；ExportSave保持显式另存救援能力。远程IO保持原ResolveUnder/stamp流程。新增save_scope_windows_test.go、save_scope_app_windows_test.go验证真实junction在保存前后改向和clean/dirty强制刷新；不声称消除所有文件系统竞态。

编辑包overlay全量10.671秒通过；目录别名兼容较广130.756秒通过及vet exit0；增强read/save定向1.432秒通过。组合overlay168.442秒失败于移动标签后保存一次，记录保留，原因未定；诊断版该用例与应用强制刷新各10次通过26.442秒，不把重复通过当成首次失败已解决。另一次无防休眠重复运行出现长时间执行/观测间断后被Go超时终止（原因未证实），28571.403秒结果无效，不算通过。实际源码已接入，新回归/构建/原生仍待完成，保持本地开发，不提交或推送。

实际源码保护回归已完成：save-scope-production-vet.log exit0；完整编辑包save-scope-production-editor-tests.log PASS10.468秒；save-scope-production-app-tests.jsonl/summary.json共50项，49PASS/1SKIP/0FAIL，应用包180.360秒。包含真实junction保存/强制刷新、旧别名/CLI/文件批次、SaveAs/Untitled/远程本机混合文件、SSH、共享分栏、自动diff请求、关闭与替换保护。原移动标签保存用例本轮PASS1.36秒；首次组合失败仍未解释，不将此次通过写成已查明修复。先前352项完整回归对应旧候选，本轮50项不是新源码的全部应用用例。当前正在本地重建与独占Windows原生验证，无GitHub推送。

## 实际候选构建与原生验证（2026-10-20 JST）

save-scope-*-build.log三平台构建成功；save-scope-distribution.json逐文件列出大小与SHA256，Windows x64 21027714字节、macOS arm64 19318100字节、Linux x64 20658993字节，包含库/资源/README/来源/许可。后两者仅交叉构建，不是实机验证。构建完成后无并行测试/构建/性能采样，独占Windows原生smoke，native-smoke-save-scope-20261020-121012.json passed=true。实际终端/响铃/后台注意力、跨窗口与项目搬移、自动diff/保存撤销、hunk/回滚、主题与设置保持全部原生断言通过；没有付费模型请求或GitHub推送。2761/1997ms只是单次文件观察诊断，不能当成刷新性能基线。

本结果对应已接入旧目录别名和保存/强制刷新保护的实际候选。编辑包全量及本轮50项应用定向通过，完整全部应用新源码回归仍未重跑；先前移动标签保存首次失败保留未解释状态。性能对照、其他平台实机和完整Mayoi基线仍未完成，不发起验收。

## 参考实际基准复核：Git父仓库污染（2026-10-20 JST）

reference-cleanup-actual-benchmark-check.log的IdleFrameTabs/10在10秒有界清理失败；新增仅诊断goroutine输出后，reference-cleanup-worker-diagnostic.log再次失败16.469秒，栈显示refreshGit→Repo.Status→os.Process.Wait仍在等待。只读git -C $env:TEMP rev-parse --show-toplevel实际返回C:/Users/LLF：原workspaceFixture的无仓库TempDir会继承用户目录仓库，status --untracked-files=all意外扫描其范围。这是当前参考夹具不可靠的具体证据，不能据此推断此前全部失败只有这一原因。

进程级设置GIT_CEILING_DIRECTORIES=系统临时目录，限制向上发现；不改用户仓库、原产品代码、原基准循环或workspaceFixture文件数据。相同环境将用于MANA及Mayoi。reference-cleanup-git-ceiling-check.log实际IdleFrameTabs/10单迭代连续3次PASS1.842秒，无子失败/TempDir错误；这是生命周期检查，不是统计性能门槛。原失败及旧107/108样本继续无效，UI视口几何与完整新ABBA仍待复核。

上述Windows实际候选MANA.exe SHA256 FABEACA1525702386B0D31451467B6BD478E69345A9988286B934934AA0C11CC。

两端九场景单迭代夹具检查均已完成：reference-nine-fixture-git-ceiling-check.log PASS5.438秒、mana-nine-fixture-git-ceiling-check.log PASS5.416秒，各九条结果且无FAIL/SKIP/TempDir错误。该证据仅证明本次夹具执行/清理，尚未完成统计采样或几何等价审计，不发布性能比。

## 目录别名打开身份的进一步验证（隔离候选）

moved-save-repeat-diagnostic.log：实际源码移动标签保存连续30次PASS53.315秒，首次组合失败仍无确定原因，不声称已修复。

lookup-opened-scope-diagnostic.log新增真实junction用例实际FAIL：既有文档保持原private正文时，alias改指向另一目录，folderLookup在改向前/后捕获两种情况下，都将另一目录同名文件重定向到旧buffer，并把另一实际根选成旧workspace。保存/刷新已有保护不能替代打开路由保护。

候选仅在.tools/lookup-scope-port overlay：Open的同一次验证同时记录实际workspace根与文件（共享documentState），不从文件的相对层级推算root，以兼容workspace内普通目录alias；Relocate后重新捕获。folderLookup只捕获UI已有身份给worker，私有文件按原实际路径匹配、root只有当前实际位置仍匹配原身份才复用，同一root捕获冲突身份时拒绝复用；不在UI额外扫描路径，不改Session/settings序列化。未新增上游导入，MANA保护扩展保留MIT与原模块版权。

定向overlay原保存边界PASS2.005秒、app7.396秒；扩充实际openFileBatch另文件打开后保留两个buffer通过6.747秒，改向前/后snapshot均覆盖。完整编辑/相关应用/vet仍在运行，暂未接入生产源码；上次save-scope原生结果对应原候选，不能算本修复已随包验证。

候选已接入实际源码：上述四个overlay文件（api.go、folder_lookup.go及两份测试）已复制到真实模块。隔离完整编辑包PASS12.479秒；48项应用44PASS/4SKIP/0FAIL，159.490秒，随后vet exit0。跳过范围另列，不计为终端功能通过。新实际源码开始go vet、完整编辑核心及精确枚举全部app分批回归，生产Go源码在过程中保持不变；本次采用进程Git临时目录搜索边界，不修改用户Git配置。上次原生/三平台包仍为旧save-scope候选，不能用于声明本次打开路由修复已原生验证。

实际源码go vet exit0（lookup-scope-production-vet.log），完整编辑核心PASS9.919秒（lookup-scope-production-editor-tests.log）；全部应用精确枚举359项，正在分6批进行，lookup-scope-app-batches-cases/source/summary与每批jsonl保留名称、源码指纹和终结状态。未结束的运行不算全量通过；已有真实Ghostty DLL通过MANA_TEST_GHOSTTY供本批使用。overlay的4项SKIP具体为三项未提供DLL的VT用例（TestFileDropOnNativeTerminalPastesPathsWithoutEnter、TestFileDropRemoteTerminalUploadsAndRejectsChangedGeneration、TestTabMenuPreviewSplitMoveAndTerminalPanel）及真实symlink权限。完整app回归结束前不启动native/性能测量。

已核对下一项SCM性能来源：固定GitHub119343b4458453c0a52f9bce8238fc5903cd9eff cmd/mayoi/scm_bench_test.go与本地参考规范换行相等，scm-benchmark-upstream-source-check.json记录SHA256 171423774E5EAC984BAEB69ECB11BFB91B86603E1C2B40C726257434232561BA。原五项SCM/review基准尚未适配至MANA或开始采样；核对来源不当作性能迁移完成。

## 后续命令完整性核对与隔离准备

当前全量应用回归期间未修改生产Go源码。固定commands.go已与GitHub119343b4458453c0a52f9bce8238fc5903cd9eff规范换行核对一致（command-registry-upstream-source-check.json）；静态字面ID共121，MANA themes/appearance七项动态注册已有，实际发现file.reveal与remote.openFolder未注册。file.reveal此前只在标签菜单可用，remote.openFolder此前只有通用SSH URL连接入口，不能宣称完整目录选择已迁移，Mayoi清单已纠正。

仅.tools/command-parity-port准备：改编固定keymap.go revealActive/platform.go revealActiveLabel到reveal_active.go，复用MANA activeTabPath与MyGo系统文件管理器，新增命令/用户快捷键别名及本机/remote/untitled守卫测试；系统操作采用每application注入以避免测试打开Explorer。另从固定commands.go准备121项命令注册前置检查，注册存在仍不证明行为完整；remote.openFolder目前缺失，该检查尚未运行，不能算通过。commands/main完整副本只用于overlay，未接入生产。

keymap.go/platform.go/remotepicker.go均已与固定GitHub源码规范换行核对（command-parity-upstream-source-check.json）。remotepicker.go原文件和MIT许可证只保存到忽略的.tools/remote-picker-port作为后续迁移源，尚未做MANA适配、编译或集成，不描述为已实现远程目录浏览。

SCM性能夹具也仅.tools/scm-perf-port准备空闲与滚动两场景，复用固定scm_bench_test.go的两次提交/2000文件数据及MANA真实nativeFrame；注意原i=1文件仍为println(1)，实际1999项变化。尚未编译、执行或集成，另外三项状态/评论基准仍待适配，不计性能完成。

## 打开身份候选完整应用回归已完成

lookup-scope-app-batches-summary.json complete=true：359项精确枚举全部终结，356PASS/3SKIP/0FAIL，各批exit0、名称集合一致，开始/各批/结束源码指纹保持。三项SKIP仍为两个截图环境开关与真实Windows目录symlink权限；实际Ghostty DLL提供后VT用例均运行，不能把overlay缺DLL的三个SKIP用于冒称早已通过。go vet exit0及完整编辑核心9.919秒另有实际日志。此结果对应已接入lookup-scope修复的实际生产Go源码，尚不包含隔离remote-picker/reveal/SCM benchmark候选。接下来重建三平台并独占Windowsnative；前候选的native报告不作为本轮结果。

## Remote Folder 选择器：隔离适配进展

固定Mayoi remotepicker.go现已改编到.tools/remote-picker-port/remote_picker.go，保留完整host/connecting/folder三阶段、最近/config主机、ssh -G解析、目录读取/过滤/隐藏项、~/父目录/Tab、错误与取消UI。UI helpers复用固定quickopen.go quickFooter/matchSpans、theme.go floating/dialogBack、view.go keycaps/caps；icons.go新增七个原路径，原MIT/ISC许可保留。helpers/icons与remote_test.go/remote_ui_test.go均已远端规范换行核对，来源JSON分别记录。算法测试直接复用TestPickDir/TestExpandHome，UI场景改编TestConnectBoxListsHosts/TestFolderBoxKeys，新增真实本地OpenSSH回环、meta目录保护、私有buffer和过期list回调测试。

MANA适配采用独立picker指针与owner/open校验，worker旧结果不修改替代picker；打开目录先走既有安全resolveFolder与switchFolder，项目watchSSH接管连接后选择器才放开。由于MANA旧watchSSH未用Conn.Acquire/Release，候选ssh.go按owner增加一份引用，并用sync.Once保证unsubscribe仅释放一次，避免取消picker断开其他项目。原SSH URL入口保持。native owner关闭释放picker，MANA原数据格式不变。释放完成通道仅为运行期生命周期状态，不序列化。

本批全部仍在忽略的overlay目录。首轮机械guard插入破坏同一行闭包，gofmt报错后已修正，未触及生产；第一版overlay编译PASS6.308秒（no tests to run），不计功能通过。之后新增释放状态和测试尚未运行。当前lookup-scope原生独占运行期间，不运行本候选UI/SSH测试或性能；待其终结再验证。不能把原359项或当前原生结果写成Remote Folder已集成。

lookup-scope实际候选已重建：Windows x64 21030816字节、macOS arm64 19318658字节、Linux x64 20659535字节，lookup-scope-distribution.json含逐文件SHA256/大小。后两者交叉构建。native-smoke-lookup-scope-20261020-124037.json passed=true，独占运行，实际终端/后台通知/自动diff/多窗搬移/hunk与回滚保护均通过。本结果对应已完成359项全部app回归的候选，不包含隔离Remote Folder/reveal/lease代码。性能与macOS/Linux实机仍未完成，未发布/推送。
Windows SHA256 E9E1E380390C34CA79CCFF8EDC16D3695B9F49E9E468D0CECAB50560AB040963

Remote Picker隔离功能验证：remote-picker-overlay-tests.log首轮两项失败为MANA dispatch队列未排空的测试适配（Tab/自定义reveal别名）；补pump后remote-picker-overlay-tests-v2.log全部PASS21.920秒，含121项ID注册前置条件、原路径/~/主目录测试、hosts过滤/Escape、真实loopback目录打开/隐藏过滤/父目录/Tab、metadata保护、保留连接/私有正文和旧listing结果隔离。remote-picker-overlay.png已实际查看，原生渲染的选择框/路径/host badge/目录与键盘提示正常，不当作系统选择器或macOS实机证据。

新增真实loopback黑洞SSH banner取消/拒绝测试继续暴露问题：首轮测试使用不存在的MAYOI_SSH_CONFIG变量未到达测试端口，改为已有Conn.ConfigFile。随后20秒仍失败；清理后的state误导为picker关闭，重新在清理前记录确认picker仍open/Connecting而transport已Offline。remote-picker-refusal-dispatch-diagnostic.log记录posted100034/delivered5279：MANA适配把上游合并invalidate改为actor逐条post，pickConnecting每次重建设置timer造成回调洪泛。

候选修正为每picker一个待处理tick，直到UI回调执行前不追加；离开连接阶段/取消/关闭停止timer，generation丢弃旧tick。保留原1秒elapsed更新和原测试20秒预算，不隐藏失败。remote-picker-cancel-refusal-coalesced-tests.log PASS9.775秒（真实场景3.59秒），posted=11/delivered=11；该数字是本用例诊断，不冒充全产品性能。原失败日志保留。另保留MANA Linux/macOS远程主机OS约束，打开失败不关闭选择框。

现在运行更广overlay回归，精确枚举SSH/Remote/窗口/Launch/FileDrop/Keymap/主题设置等用例并核对候选指纹，再vet；全部仍未复制到生产源码。原lookup-scope的359项/原生通过结果保持其范围，不代替新候选验证。

当前隔离候选的60项扩展回归仍在运行，remote-picker-overlay-{cases,source,regression,regression-summary}记录精确名称、源指纹与结果，终结后才判断并运行vet。生产Go源码继续保持lookup-scope已验证候选。补充：连接取消/拒绝场景最终PASS3.59秒、UI回调11/11；121项命令注册前置检查及其他八项定向通过，但注册存在不等于所有交互/性能达标。脚本prepare.ps1只用于首次生成，已加存在保护，禁止重跑覆盖手工修正的actor/timer/lease适配。

接入前仍需完成：扩展回归/vet；在MANA菜单保留明确的原SSH URL入口并补Open Remote Folder/文件定位入口；为这部分新增UI路由验证；核对stage完整main/commands/native_frames/ssh副本仍基于当前源码；接入后实际源码测试、三平台构建和独占原生。SCM基准隔离准备仍未编译/执行，性能/其他平台实机仍未完成，不标记全基线达标。

## Remote Folder / 文件定位已接入本地源码

扩展overlay回归remote-picker-overlay-regression-summary.json：60项精确枚举全部PASS，0SKIP/0FAIL，sourceUnchanged/exactCases=true，随后overlay vet exit0。此结果在菜单追加前取得。随后添加MANA菜单Open Remote Folder / Reveal Active File和明确Connect via SSH URL…，保留原sshDialog流程；注册remote.connectURL额外兼容命令。菜单/旧URL/私有buffer/Chrome定向PASS12.999秒。对main/commands/native_frames/ssh/workspace_chrome/remote/config的生产base哈希与已完成359项候选核对一致后才复制，避免覆盖其他改动。

已接入cmd/mana/remote_picker.go（固定remotepicker.go），remote_picker_bridge.go（theme.go floating/dialogBack、quickopen.go footer/matchSpans、view.go keycaps/caps）、remote_picker_icons.go（固定icons.go七路径，原MIT/ISC许可），reveal_active.go（keymap.go revealActive/platform.go label），及原算法/UI适配测试、121项命令ID注册前置测试。main挂载modal/运行期字段，commands/menu提供入口，native_frames在owner关闭释放picker，ssh.go以sync.Once配对每owner Conn引用。MANA新增安全resolver、过期picker身份/生成检查、timer合并和loopback资源生命周期保护，不序列化这些运行期状态。

internal/mayoi/remote/config.go的ssh -G调用复用已有hideSSH，避免Windows解析别名时弹出辅助控制台；原解析/缓存/配置含义保持。实际源码完整remote模块PASS3.052秒（remote-picker-production-remote-tests.log），新增/菜单/原算法/注册共12项全部PASS30.776秒（production-app-tests.jsonl/summary），实际go vet exit0。系统文件管理器动作通过注入验证路径/guards，没有冒充Explorer/Finder实际GUI操作；Win/Mac/Linux最终构建与本包原生下一步验证。原359项与旧native的范围不扩大，完整基线性能/macOS实机继续，未提交/推送。

## Remote Picker实际候选构建与原生验证完成

remote-picker-*-build.log三平台成功，初始分发manifest为Windows21116953字节、macOS19387131字节、Linux20742600字节，含库/资源/许可；后两者仅交叉构建。Windows MANA.exe SHA256 2E32E2D375178CE36C9C6927D0011050CA3C14FF7EB185DC756B0110041C4E85，native-smoke-remote-picker-20261020-130307.json passed=true。原生运行独占，没有并行测试/编译/性能采样，终端/后台bell/自动diff/多窗搬移/hunk/回滚与源保持均通过；新picker的真实OpenSSH/交互证据来自前述自动UI与loopback测试，系统Explorer/Finder动作仍只验证注入路径。原359全量属于上批，不能扩称当前新源码已重跑所有case。

README本次整理了当前进展、平台体积与新的SSH菜单操作，后续补拷README/来源说明到包时仅文档变更，最终体积另记；程序SHA与原生验证适用。没有GitHub推送或Actions运行。完整基线/性能与其他平台实机未完成。

SCM空闲/滚动同源夹具已复制到cmd/mana/scm_performance_test.go，保留原MIT与固定scm_bench_test.go/app_test.go/git_test.go来源。实际源码单迭代两场景PASS10.784秒（scm-two-fixture-production-check.log），govet exit0（scm-two-fixture-production-vet.log）。只添加测试代码，不进入应用二进制；没有因它重复原生smoke。原2000输入/实际1999变化、nativeFrame与异步加载断言保持。SCM另外三项状态/评论滚动/评论布局继续，统计对照和完整性能仍未完成。

README当前进展/平台表/SSH新旧入口已整理并补拷三平台包README/来源摘要。remote-picker-distribution-final.json记录最终逐文件大小/hash，只有文档刷新，Windows程序SHA保持上述原生验证值；Mac/Linux仍仅交叉构建。未触发GitHub Actions或推送。

最终文档刷新后完整分发精确体积：Windows21112652字节、macOS19382830字节、Linux20738299字节；README平台表约21.11/19.38/20.74MB。程序SHA不变，final manifest与实际文件匹配。

## SCM状态复用与五项性能夹具（隔离候选）

固定scm_bench_test.go原五项场景继续适配，git.go setStatus从固定GitHub119343b4458453c0a52f9bce8238fc5903cd9eff核对规范换行一致（scm-status-upstream-source-check.json）。真实Git新回归先FAIL（scm-periodic-projection-diagnostic.log）：相同周期状态重新分配可见行；新增文件、同HEAD历史分页和index保持检查同时保留。候选在.tools/scm-complete-port使用上游Status.Equal，保留相等状态对象和不可变rows；历史重新读取时仍重建rows，保留现有repoGeneration/路径守卫与后台IO，未把投影构建移入UI。

第一次只保留rows后仍替换status对象，会使状态身份相关缓存失效；已补完整setStatus语义。scm-status-identity-overlay-tests.log PASS9.050秒（用例2.83秒），同状态对象/可见行保持、新文件及时出现、同HEAD历史分页更新、index字节不变。scm-status-identity-fixture-check.log单迭代通过5.534秒；内存数字仅诊断，不能作统计收益。

scm-five-fixture-overlay-check.log五项单迭代全部PASS29.929秒：SCM idle/scroll/status与200评论scroll/layout，2,000输入/实际1,999变更保持。200条评论采用原行号/片段/文字并确认首卡真实渲染；MANA评论锚点异步发布，所以layout循环等待anchors ready与卡片可见，时间包含夹具UI排空，不能无说明地与上游纯同步frame ns/op作性能比。原UI输入/快照/会话数据不改。

一次来源读取出现约5095秒执行/观测间断，原工具句柄继续追踪直至exit0，没有重启；其后的实际Go回归按独立日志完成，不把间断算作性能样本。目前73项相关应用overlay回归与vet运行中，候选尚未接入生产。参考基准的忽略测试清理额外等待history与diff实际running标记，原计时循环/产品源码未改，尚需实际SCM五项复核，不能以旧editor九项结果代替。

SCM状态复用首轮73项overlay回归实际FAIL（scm-complete-overlay-regression-summary.json）：72PASS/1FAIL/0SKIP，340.113秒，源码指纹与名称集合保持。失败TestReviewAnchorsMoveWithDiffAndKeepOutdatedSnippet在文件内容变化后超时，候选未接入生产。根因：既有scmLive把status指针变化兼作disk/index重新读取信号；仅缓存状态对象会漏掉相同XY状态下的正文变化，不能为缓存收益牺牲自动diff/评论锚点。

隔离候选新增运行期statusRead计数，每次成功读回独立递增，编辑区diff状态接收该计数，live manifest按对象或计数变化更新diskEpoch；保持慢读取running时不提前改变其token，原历史提交和取消/过期保护保留。基准状态场景也发布该计数，不用少执行真实刷新来获取低数字。三项关键定向PASS11.616秒（scm-status-read-generation-overlay-tests.log），含锚点移动/过期片段、慢读合并与列表对象缓存/新文件/同HEAD分页/index保持。下一次完整相关回归使用-v2独立日志，原失败证据不覆盖。后续将研究固定diffview.go的tree.Watch/diskStale细粒度失效；本批尚未宣称全部性能对齐。

## SCM 周期状态缓存与独立正文刷新已接入（本地未发布）

固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff：cmd/mayoi/git.go 的 setStatus/Status.Equal 语义改编到 cmd/mana/scm_status_projection.go 与 scm.go；scm_performance_test.go 扩充原 scm_bench_test.go 五项场景。保留 MIT/版权；MANA 将 rows 构建留在后台，并以运行期 statusRead 独立驱动 scm_live.go、diff_tabs.go 的磁盘正文刷新。相同 Git XY 状态下 agent 再次写入仍会重读；相同状态/历史不重建列表投影，同 HEAD 的历史分页仍更新。持久化格式不变。

scm-complete-v2-overlay-regression-summary.json 实际 73/73 PASS、0 SKIP、0 FAIL，328.749 秒，exactCases/sourceUnchanged=true；overlay vet exit0。旧首轮 72/73 FAIL 保留，未隐藏。核对 production-base.json 四个原文件哈希后才接入六个文件，integrated-source.json 记录实际源码指纹。相关回归含原慢读合并、评论锚点和 Git 写入/会话保护；这不是整应用/全部平台/全性能通过的证据。实际源码定向与五项夹具验证继续，随后独占构建/原生；未提交、推送或运行 Actions。

SCM 接入后实际源码验证：scm-status-production-tests.log PASS5.388秒，覆盖评论锚点移动、两种布局下懒读光标保持和真实Git周期投影/新增文件/历史分页/index保持；production-vet.log exit0；production-five-fixtures.log 五项单迭代 PASS31.430秒，无清理错误。注释另补齐五场景来源，不改变可执行逻辑。单次数字不作统计结论。

三平台实际构建全部成功，macOS/Linux仅交叉构建。Windows程序 SHA256 C92539188F5521E8309A498F5BF52797327617325F9A7D7A28619C41787B37A2；native-smoke-scm-status-20261020-150324.json passed=true，真实双Ghostty终端、后台BEL/通知、持续/后台自动diff、窗口搬移、hunk与恢复、source_preserved均通过。构建时完整包Windows21,119,513字节、macOS19,387,195字节、Linux20,746,696字节，逐文件manifest=scm-status-distribution.json；后续仅说明文档刷新另记最终体积。参考五项夹具独占验证继续，未与上述原生并行。

SCM 最终仅文档刷新：scm-status-distribution-final.json 记录完整目录 windows-amd64 21120390 B；darwin-arm64 19388072 B；linux-amd64 20747573 B。Windows 程序 SHA256 仍为 C92539188F5521E8309A498F5BF52797327617325F9A7D7A28619C41787B37A2，原生验证适用。reference-scm-cleanup-lifecycle-tests.log PASS6.394秒，固定五项单迭代 reference-scm-five-fixture-check.log PASS33.759秒，无子失败/清理错误；只证明本次夹具与生命周期，完整ABBA在独占运行，结果未定。

### SCM 同清单正文刷新候选（尚未接入）

为继续对齐固定 Mayoi git.go setStatus 的未变状态投影复用，在 .tools/scm-manifest-reuse 准备 scm_manifest.go/reuseManifest 与 tickLiveSCMState 的调用适配：status 身份与私有缓冲集合相同时保留已有 files/byKey，仅推进独立磁盘读取世代；在途读取 token 保持，状态/私有缓冲集合变化仍走原清单 worker，历史提交不进入这条路径。原 MIT 与固定提交路径保留。新增 token/对象保持与重建边界测试，尚未编译/执行，不声称已集成或性能提升。

当前原有源码的四批性能对照仍在独占运行，第一批固定 Mayoi 15样本全部完成，精确集合/源码指纹一致且无子失败；尚未形成完整对照。候选只位于忽略的隔离目录，不改变被测生产 Go 源码，也没有并行运行候选测试。

性能对照阶段状态：perf-scm-abba-progress.json 已确认正向 Mayoi、MANA 各15条样本，分别271.201秒、254.427秒完成，exit0、精确样本集合、MANA生产源码指纹保持且无子失败；反向两批仍在原句柄6639运行。仅有正向结果不发布完整对照/性能门槛结论。summarize-performance.ps1 已完成语法检查，只有四批全部有效才接受60条并计算各侧六样本中位数；ReviewLayout保留异步完成与同步frame的范围差别，不计算直接比值。

SCM隔离候选追加真实Git/UI用例 TestSCMLivePeriodicDiskChangesReuseManifestAndNewFilesRebuildIt：两次相同XY正文变化必须更新原比较并保持清单身份，新增文件则必须重建，index字节保持；同目录纯token测试保留慢读、历史与私有缓冲边界。候选仍未编译/测试/接入，相关结果不能提前计作通过。当前采样没有并行其他测试、构建或原生运行。

SCM五项四批独占采样已完成：perf-scm-abba-summary.json接受60/60条，四批精确样本、无子失败/清理错误且MANA生产源码指纹保持。正反向上游271.201/274.438秒，MANA254.427/250.572秒。状态刷新中位数Mayoi0.728ms/120040.5B，MANA1.258ms/1884730B，作为下一项优化诊断；评论布局异步/同步计时范围不同。完整数表、范围和限制见docs/performance-local-stage.md，未宣称全部性能门槛通过。当前隔离候选的新增UI测试首轮未等待异步Changes标签出现而失败，已补pump；保留首轮诊断日志，不将这个测试适配失败描述为产品缺陷或优化通过。

SCM清单候选验证进展：原路径诊断scm-manifest-old-path-diagnostic{-v2}.log两次失败属于测试接线（异步创建等待，以及误用了要求隐藏SCM侧栏的Open Changes断言；Open All Changes实际保留SCM侧栏）。修正为等待实际activeDiffTab并直接使用其state，没有修改产品UI行为。scm-manifest-old-path-diagnostic-v3.log在目标断言实际FAIL：同状态正文更新重建清单，3.184秒；这才作为优化缺口证据。

scm-manifest-candidate-targeted.log四项全部PASS12.824秒，包含真实Git两次正文更新/新文件重建/index保持、独立token/历史/私有缓冲边界，以及原评论锚点移动/过期片段和慢读合并。隔离候选尚未接入，现按精确名称枚举75项相关回归并核对三文件overlay指纹，成功后运行vet。原生产源码的60样本性能结果继续保留其范围；候选尚无统计性能或原生证据。

## SCM 相同文件清单复用已接入本地源码

固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff cmd/mayoi/git.go setStatus的未变投影语义继续适配为cmd/mana/scm_manifest.go reuseManifest和scm_live.go调用；没有额外整份上游文件导入。保留MIT/原版权；MANA新增独立正文世代、私有缓冲签名/历史边界与慢读token保护。状态/私有缓冲集合不变时复用files/byKey，推进空闲文件的磁盘读取世代，历史或文件集合变化仍走原清单worker，持久化格式不改。

scm-manifest-overlay-regression-summary.json实际75/75PASS、0SKIP/0FAIL，340.927秒，exactCases/sourceUnchanged=true；随后overlay vet exit0。核对原生产scm_live.go SHA256 0690334599161D0A843CFD01C95B50730469595D150950140806F9DF28CE7F03、三文件候选与完整回归指纹一致且两个新目标不存在后才复制；scm-manifest-integrated-source.json记录接入指纹。实际源码测试/五项夹具进行中，下一步独占构建/原生与同UI前后ABBA；未把旧60样本或旧Windows原生移用于新源码。未提交/推送/运行云端CI。

SCM清单复用实际源码验证：scm-manifest-production-tests.log六项定向全部PASS8.450秒（LazyReview两布局子用例另计），production-vet.log exit0，production-five-fixtures.log五项单迭代PASS35.535秒，无清理错误。单次status分配下降只作诊断，不能替代优化前后统计对照。

三平台构建scm-manifest-*-build.log全部成功；完整包Windows21,121,411字节、macOS19,388,581字节、Linux20,748,082字节，含原生库/资源/许可/说明，manifest=scm-manifest-distribution.json。macOS/Linux仅交叉构建。Windows程序SHA256 458CD7FEAE304235612448766F55EA95A40D7DFE2F8A686A0DEAD8706DC28767；native-smoke-scm-manifest-20261020-153557.json passed=true，真实双Ghostty终端、后台BEL/通知、持续/后台自动diff、多窗口搬移/关闭、hunk与恢复、source_preserved通过。该报告windows.png已实际查看，中文/emoji与关闭脏缓冲提示显示正常；不冒充Windows IME或Mac/Linux实机检查。

原生结束后才启动perf-manifest-status-*同MANA UI的before→after→after→before采样。before仅overlay原scm_live.go，SHA与接入前base一致（0690334599161D0A843CFD01C95B50730469595D150950140806F9DF28CE7F03），其他生产源码与夹具相同。每批count3/200ms，预期12条、每侧六条，仍在独占运行，无其他测试/构建/原生并发；最终结果未定。未提交或推送GitHub。

SCM同UI前后采样已完成：perf-manifest-status-summary.json接受12/12条，生产源码/旧路径指纹保持、各批无子失败/清理错误；before→after中位数1192033→818802.5ns/op、1884932→38678.5B/op、11827.5→675allocs/op。六样本短测的局部结果，B/op不是总RAM，不含Git IO/GPU/启动/远程/全部平台；详表范围见性能记录。README与验收说明更新，Windows原生仍对应SHA458CD7FEAE304235612448766F55EA95A40D7DFE2F8A686A0DEAD8706DC28767；后续仅文档刷新另记体积，未发布/提交/推送。
SCM清单复用最终文档刷新后完整分发：windows-amd64 21121759 B；darwin-arm64 19388929 B；linux-amd64 20748430 B。scm-manifest-distribution-final.json保存逐文件hash/大小，Windows程序保持已通过原生的458CD7FEAE304235612448766F55EA95A40D7DFE2F8A686A0DEAD8706DC28767；全部生产Go文件与前后基准起始指纹/数量复核一致。macOS/Linux仅交叉构建。

## 子模块提交指针预览（隔离候选，尚未接入）

下一项明确差距：固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff cmd/mayoi/diffview.go refreshDiffFile会把子模块Git/index/工作侧显示为Subproject commit及-dirty；当前生产scm_live.go仍只显示子模块提示。已在.tools/subproject-port按该分支和internal/git/git.go Show/gitlink/WorkSubproject、internal/git/git_test.go TestSubmodule适配，未额外导入整份上游文件；原MIT/版权保留，MANA新保护代码同为MIT。

候选路径：internal/mayoi/git/git.go的gitlink改为literal-pathspecs/NUL记录/精确路径/stage0，并让WorkSubproject保留仓库范围与owner取消；object.go在原有有界固定OID读取失败时，只有gitlink模式查询仍匹配同一已解析OID才返回短提交指针文本，继续执行字节限额，不悄悄跟随改变后的index/ref。cmd/mana/scm_read.go新增entry-aware共享读法，scm_live.go移除旧占位提示并沿用懒读/过期保护，scm_subproject.go验证真实工作目录（包括Windows最终junction和remote既有路径守卫）。普通文件成功路径、既有会话/写入/回滚保护保持；符号链接与子模块暂存/回滚限制尚未在本批解除。

subproject-bounded-git-overlay.log首轮上游子模块/原有有界对象用例通过，但新增不存在通配路径的Show断言失败；放宽错误码后v2进一步发现Windows Git旧Show会返回提交文本。该旧API当前只有测试调用（生产UI使用有界ReadBlob），并未宣称全局Show问题已解决。修正测试目标为精确gitlink元数据查询和有界预览绝不发布其他对象内容，保留原失败证据。v3目标五项全部PASS8.501秒，含上游子模块扩展、大小限额、固定对象读取、取消/仓库范围、字面路径及index保持。

subproject-app-overlay-tests.log实际本地staged/working/history与live UI预览PASS13.752秒（场景7.43秒），旧占位提示已在候选中由真实gitlink差异替换，父index、子HEAD和未提交正文均保持。追加最终目录改向与loopback SSH场景后，正在运行完整Git模块和三项应用定向；源码仍仅在隔离目录，尚无新候选完整相关回归/vet/构建/原生结果。现有已通过75项和458CD7FE Windows包仍属于生产清单复用候选，不扩大证据范围。未提交/推送。

子模块隔离候选扩展定向已结束：subproject-git-full-overlay.log完整Git模块执行PASS76.544秒（普通非-v输出，未单列跳过统计，不声称零SKIP）；subproject-app-overlay-tests-v2.log三项全部PASS32.802秒，真实系统OpenSSH loopback读取17.56秒、真实Windows目录junction拒绝1.86秒、本地staged/working/history与live UI7.08秒。父index、子HEAD/未提交文件和peer工作树保持检查通过；remote仅本机Git Bash POSIX模拟host，不替代外部主机或Mac/Linux实机。

首轮后台日志在Go包结束前尚未落盘，曾出现一次读取不存在日志的观测错误；同句柄13657/CIM继续核实，没有重复启动，最终包与三项定向均终结成功。现启动精确枚举的扩展应用回归（预期78项，以实际cases/summary为准）、八映射Go文件指纹和vet，日志前缀subproject-overlay。候选仍未复制生产源码；符号链接/子模块写入及整组回滚的能力边界继续保留，后续还需实际源码/构建/原生与其他基线迁移，不请求阶段验收、不推送。

## 子模块指针差异已接入本地源码（未发布）

subproject-overlay-regression-summary.json实际78/78 PASS、0SKIP/0FAIL，358.368秒，exactCases/sourceUnchanged=true；overlay vet exit0。核对5个原生产文件与production-base.json哈希一致、8个映射文件与已完成回归指纹一致，3个新目标原先不存在后才复制；subproject-integrated-source.json记录接入指纹。当前实际源码定向Git/应用测试、五项夹具和vet进行中，后续独占三平台构建及Windows原生。普通文件预览原有大小/固定OID读取、会话数据格式、自动diff、清单缓存和所有写入/回滚边界保持；旧Show无效表达式的Windows表现仅作继承问题记录，不声称全局修复。

来源仍为固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff internal/git/git.go Show/gitlink/WorkSubproject、cmd/mayoi/diffview.go refreshDiffFile及internal/git/git_test.go TestSubmodule。实际目标为internal/mayoi/git/{git.go,object.go,git_test.go,subproject_read_test.go}与cmd/mana/{scm_read.go,scm_live.go,scm_subproject.go,scm_subproject_test.go}。没有整份新上游文件导入；原MIT/版权保留，新增MANA边界测试/物理路径保护亦MIT。未发布、提交或推送，旧458CD7FE原生包及清单复用阶段性能样本不能代替本批实际新构建验证或全性能门槛。

子模块实际源码验证已完成：subproject-production-git-tests.log五项PASS8.151秒；production-tests.log七项全部PASS33.712秒，包含旧评论锚点/慢读/状态与清单复用及新remote16.58秒、最终目录改向2.48秒、staged/working/history和live UI6.80秒。production-vet.log exit0；production-five-fixtures.log五项单迭代PASS30.833秒，包含真实1999文件及200评论的构帧/渲染断言，无清理错误；单次数字不作统计性能结论。

subproject-*-build.log三平台构建成功。Windows程序SHA256859FA03985E246C1F14C8A2458600EB05A9B022B7E16367E0341389ADC370C8D；native-smoke-subproject-20261020-160930.json passed=true，真实双终端、后台BEL/通知、持续/后台自动diff、窗口搬移/关闭、hunk/恢复、source_preserved全部通过。新子模块场景的具体GUI/loopback证据来自上述定向UI测试，原生smoke是整体运行/保护回归；Mac/Linux仍仅交叉构建，不代替实机。初始完整包Windows21128485B、macOS19390023B、Linux20757716B，含库/资源/许可证/说明，逐文件见subproject-distribution.json，后续仅文档刷新另记最终值。

基线边界复核：固定cmd/mayoi/scm.go的行内和菜单Discard均排除Submodule；openLabel为Open Folder，stage/unstage仍允许Gitlink。故后续明确缺口是子模块暂存/取消暂存和文件夹入口、符号链接条目等，不能把子模块Discard的禁用误当成待解除限制。当前MANA保护保持，未提交/推送/触发Actions。完整性能与平台实机、其他功能及一次早期移动标签保存未解释记录继续保留。
子模块预览最终仅文档刷新：windows-amd64 21128597 B；darwin-arm64 19390135 B；linux-amd64 20757828 B。逐文件manifest=subproject-distribution-final.json；程序保持859FA039原生验证SHA256，八个接入Go文件指纹复核一致。Mac/Linux仅交叉构建。

## 子模块 index 与路径打开（隔离候选，尚未接入）

固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff cmd/mayoi/scm.go toggleStaged/scmFileMenu/openLabel、Git Stage/Unstage与internal/git/git_test.go TestSubmodule为行为/测试来源。候选在.tools/gitlink-index-port，未整份导入新上游文件；既有MIT/版权保留，MANA目录物理校验与事务/拥有者测试亦MIT。生产源码仍为已验证子模块预览候选859FA039，未改动。

internal/sourcecontrol/index.go对Git状态中的子模块/未跟踪嵌套仓库目录，验证原父路径及最终物理目录后使用WorkSubproject的子HEAD作暂存指纹；普通目录不递归授权。原有临时index、重复校验、原index恢复记录和锁发布不变，取消暂存不以子工作文件/HEAD变动作为拒绝条件，既有父HEAD/index/目录保护保持。新增gitlink.go物理目录守卫。保留子模块Discard禁用，并在旧SCM工具按钮处补齐同一排除，不触碰agent/session写入保护。

cmd/mana/scm_selection.go补Open File/Open Folder菜单，scm_open_path.go复用现有folderLookup/switchFolder/SSH引用；UI只快取已有私有文档，类型/目录检查在worker，关闭或切换的拥有者丢弃过期结果。review.go头部也复用此路径：working/staged已知子模块显示Open folder，历史name-status缺少模式时在worker判定真实工作目录，打开当前目录而非checkout旧提交；普通文件的私有缓冲和会话review旧入口保持。

初始定向：gitlink-index-local-overlay.log已跟踪/未跟踪嵌套仓库事务均PASS16.610秒；gitlink-index-ssh-and-scope-overlay.log SSH事务68.27秒与真实Windows最终junction拒绝2.52秒，包70.826秒。随后追加对子index原始字节保持的断言，等待完整模块验证；不把之前结果冒充新增断言已运行。GUI首轮菜单测试PASS12.545秒，v2三项PASS34.620秒（local/SSH/关闭拥有者）；头部统一和fixture整理后v3最终五项PASS65.624秒，含既有普通文件local3.02秒/SSH17.02秒、working/history头部7.65秒、菜单6.71秒、remote连接/父缓冲保留22.24秒、关闭/切换拥有者2.69秒。

现运行完整sourcecontrol模块精确枚举与相关应用SCM/Review/Diff/GitMetadata/EditorSave/NativeProject/NativeWindow/RemotePicker/RemoteFolder/SSH回归及vet；源指纹覆盖八个映射Go文件。统一句柄50080，日志gitlink-index-sourcecontrol-*及gitlink-index-overlay-*。没有并行构建、原生或性能测量。候选未接入、尚无完整组合/实际源码/新原生证据；符号链接等缺口继续迁移，不请求阶段验收，不提交或推送。

Gitlink隔离组合回归第一阶段完成：gitlink-index-sourcecontrol-regression-summary.json精确46/46项终结，44PASS/2SKIP/0FAIL，526.651秒，exit0、exactCases/sourceUnchanged=true。跳过为TestSourceDiscardExecutableModeAndUndo（Windows执行位差异）及TestSourceIndexRejectsSymlinkScopeBeforeReadingOutsideFiles（本机缺少创建真symlink权限），不算通过。新增gitlink三项全部通过：tracked/nested-untracked16.16秒、真实SSH74.15秒、最终目录junction拒绝2.69秒；这轮已执行追加的子index原始字节不变断言，另保留父index恢复/子HEAD/正文与过期拒绝检查。

同一脚本/句柄50080已进入98项相关应用回归，日志gitlink-index-overlay-*，完成后才运行vet。模块运行期间曾出现日志按4096字节缓冲、tail暂未刷新，CIM确认go.exe30172/sourcecontrol.test.exe35140仍存活，始终跟踪原进程，没有因观测延迟重复启动。模块通过不代替当前应用/实际源码/原生结果；八文件候选仍未接入生产，未提交、推送或运行Actions。

## Gitlink index 与文件夹入口已接入本地源码（未发布）

第二阶段gitlink-index-overlay-regression-summary.json实际98/98项PASS、0SKIP/0FAIL，548.405秒，exit0、exactCases/sourceUnchanged=true；包含SCM/Review/Diff、既有普通文件本地/SSH、RemotePicker/RemoteFolder/SSH、NativeProject/NativeWindow等选择范围；overlay vet exit0。模块阶段46项中44PASS/2SKIP的范围与原因保持记录，不把它合并写成144项零跳过。当前源码未据此声称整应用/全部基线测试已重跑。

接入前核对4个原生产文件（sourcecontrol/index.go、cmd/mana/scm_selection.go/scm.go/review.go）与production-base.json哈希一致，8个映射候选与完整两阶段指纹一致，4个新目标原先不存在。复制后gitlink-index-integrated-source.json记录实际指纹。新增sourcecontrol/gitlink.go/gitlink_test.go、cmd/mana/scm_open_path.go/scm_gitlink_index_test.go；复用固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff的Stage/Unstage、scmFileMenu/openLabel、openPath行为及TestSubmodule，没有整份新上游文件导入，保留MIT/版权。

实际源码的gitlink事务三项（含子index保持）/普通文件与工作/历史目录入口/SSH/评论/慢读定向、vet和五项夹具正在顺序执行，脚本加系统唤醒配对释放，尚无本批实际源码/新构建/原生结果。当前859FA039原生包和旧局部性能样本仍属于上批子模块预览/清单复用阶段。写入仍由原事务锁/临时index/重复校验/恢复记录发布，不写子工作文件、子index或子HEAD，不改变持久化格式或解除现有会话/缓冲保护，子模块Discard继续禁止。未提交、推送或运行Actions。

Gitlink index本批实际源码验证完成：gitlink-index-production-git-tests.log三项全部PASS94.060秒（tracked/nested-untracked16.78秒，SSH74.63秒，真实最终junction拒绝2.61秒），包括父index原样恢复、子index/HEAD/工作文件保持及过期子HEAD拒绝；production-tests.log七项PASS61.951秒（普通文件local2.98/SSH17.55、工作/历史头部7.73、菜单7.15、remote连接20.75、拥有者关闭2.58、评论与慢读），production-vet.log exit0，production-five-fixtures.log五项单迭代PASS32.529秒，无清理错误。单迭代只证明夹具/渲染，没有新统计性能结论。

三平台gitlink-index-*-build.log成功。Windows程序SHA256 E2E8FF746AAD10CC7DE27DCCD852D65D1E6A48C02D52BE330D2250CA91A34AE0；native-smoke-gitlink-index-20261020-165956.json passed=true，真实双Ghostty终端、后台BEL/通知、持续/后台自动diff、窗口搬移/关闭、hunk/恢复、source_preserved均通过。新gitlink动作的具体行为来自定向UI/IO测试，原生是整体运行/保护回归；未将交叉构建冒充Mac/Linux实机。初始完整包windows21141632B、darwin19424626B、linux20767279B，包含原生库/资源/许可/说明，逐文件gitlink-index-distribution.json，后续仅文档刷新另记最终数。

可用Linux环境只读探针：本机存在wsl.exe，但--list --quiet返回exit1，正确按UTF16读取后的wsl-existing-runtime-probe.log明确Windows子系统尚未安装。没有执行安装或更改系统组件，不以此当Linux运行验证；本机POSIX执行位/真symlink的两项跳过仍待其他主机补验。没有创建新进程替代尚存活验证，所有本批测试/构建/原生顺序独占完成；未提交/推送/触发云端CI，完整性能与其他基线及早期移动标签保存未解释记录继续保留。
Gitlink index最终仅文档刷新：windows-amd64 21141677 B；darwin-arm64 19424671 B；linux-amd64 20767324 B。逐文件manifest=gitlink-index-distribution-final.json；Windows程序仍为E2E8FF746AAD10CC7DE27DCCD852D65D1E6A48C02D52BE330D2250CA91A34AE0，八个接入Go文件指纹复核一致，原生报告适用。Mac/Linux仅交叉构建，未推送。

## 符号链接隔离候选（未发布、尚未接入生产）

`.tools/symlink-port/overlay.json` 映射原 workspace/index/SCM 读取与缓冲路径投影，并新增 vfs/link、git/symlink 及测试。production-base.json 记录四个原文件基准，candidate-tested-source.json 记录本轮测试文件哈希。没有改变会话持久化格式，也没有放宽工作文件保存/恢复路径的父目录边界。

已完成：占位链接 stage/unstage/原始 index Undo 与外部目标保持 PASS（5.228 秒）；Git 原始链接文本/120000/取消/非法范围 PASS（2.469 秒包总耗时）；ReadlinkContext 预取消 PASS。真实 symlink 读取因 Windows 缺少创建权限 SKIP。Windows 实际 junction 私有缓冲路径与根别名保持 PASS（6.416 秒包总耗时）。首次候选 Conn.Run 参数不匹配和一次测试 docs 类型编译错误已修正，原失败日志保留；这些编译修正不声称功能完整。candidate-regression.log 的 index/gitlink/live-diff 组合仍运行中，尚无本批完整回归、vet、构建或 native 结果。

来源 raw 三文件 SHA 与规范化缓存比对见 upstream-verification.json，全部规范化文本相同。仅本地开发；没有提交、push 或 Actions。

## 链接边界已接入及实际源码验证（本地未发布）

接入前核对四个原文件与 production-base.json 一致、九个新目标均不存在，13文件记录于 integrated-source.json。隔离组合回归 candidate-regression.log 实际26PASS/3SKIP/0FAIL，sourcecontrol包237.493秒、应用73.323秒；新增junction保护/缓冲归属三项PASS，overlay vet exit0。范围为SourceIndex/StageSymlink/Readlink/SCMLive/SCMGitlink选择，不能当作整应用或完整sourcecontrol回归。三项SKIP是旧作用域真链接保护、新真链接事务、新Readlink真链接读取，本机均缺少创建权限。

一次补充测试错误地预期Windows junction可按symlink暂存/读取，candidate-junction-tests.log保留失败；检查Go实际ModeIrregular后改为明确检查原拒绝行为，生产代码没有为此放宽。修正后的candidate-junction-guards.log：事务保护1.82秒、预览拒绝1.29秒、缓冲归属0.06秒均通过。真实junction与真file symlink分别描述，不用前者冒充后者。

实际源码production-tests.log 8PASS/2权限SKIP/0FAIL（sourcecontrol7.907秒、Git2.383秒、VFS0.059秒、应用8.860秒）；production-vet.log exit0。Windows/macOS/Linux构建成功；完整分发windows21148858B、darwin19425708B、linux20776553B，逐文件symlink-distribution.json，含原生库/资源/许可证/随包说明。Windows仍超出早期21MB迁移上限，约20MB目标及整体性能门槛未完成；Mac/Linux仅交叉构建。

Windows程序SHA256 5D6A22E395F245248F892BF7FFC66325603C8E589CE7AD598D6AD852230B46F4，native-smoke-symlink-20261020-173310.json passed=true。真实双Ghostty终端、后台BEL/提醒、运行中/后台自动diff、窗口生命周期/迁移、主题设置保留终端、hunk及恢复/source_preserved通过。installed_cli_probe仅codex --version，无付费模型调用；commit_push_bound_repository为临时本机测试仓库，不是向用户GitHub推送。后续新增SSH边界测试只修改测试文件，不改变该程序源码/二进制。

继续完整Git/VFS/workspace模块回归，日志core-regression.jsonl/stderr，句柄41464，包含新SSH末项边界与真POSIX链接换行目标测试。真链接创建失败须明确SKIP，不会改变机器权限或安装WSL。尚未宣称SSH真链接、会话特殊条目、全平台实机/全部性能完成；未提交、推送或触发Actions。

链接阶段完整核心回归已结束：core-regression-summary.json 对照 go test -list 逐包精确枚举，workspace 18/18 PASS（385.176秒）、git 38/38 PASS（92.539秒）、vfs 13PASS/2SKIP（8.949秒），所有exactCases=true、零FAIL。VFS跳过为本机真实链接读取及Git Bash真实POSIX链接的换行目标用例；SSH末项父目录/跨主机/metadata边界实际PASS。工作区包含SSH隔离/hunk/离线拒绝/回滚、源目录与peer保护，未将这些核心包结果冒称整应用全量或完整性能。

随后仅收紧 link_test.go 的跳过条件：先断言远程临时目录存在，只有Windows Git Bash创建真链接失败可SKIP，POSIX主机失败须报FAIL。final-ssh-boundary-tests.log 定向再次1PASS/1SKIP，3.212秒；VFS vet再次exit0。该测试文件是本次原生构建后唯一改动的13文件映射项，生产Go实现和Windows程序未改变，原生报告继续适用。后续来源/测试指纹见final-source.json；最终分发字节仍为symlink-distribution.json记录值，本次只更新未随包的验证文档。

以上工具句柄全部终结，无待运行本轮测试或重复原生进程。未提交、push或触发Actions。下一批继续会话特殊条目/完整功能审计与性能；真实符号链接和Mac/Linux实机仍未验证，Windows分发约21.15MB、早期21MB迁移上限仍未达成，目标保持进行中，不请求逐版本验收。

## 本地隔离候选：会话预览的链接边界

审计发现 internal/workspace/layers.go 的 readLayer 经 readPreview 打开末项时，旧本机路径会跟随文件 symlink。本批候选只在 .tools/session-entry-port overlay 中修改 review.go/layers.go/workspace.go，尚未接入正式源码。沿用固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff cmd/mayoi/filecopy.go 的 Readlink 元数据方式，经上一批已接入的 vfs.Readlink；没有导入新的上游整文件。MIT/原有许可保持。

MANA 适配：会话 Session/Unstaged 和未跟踪原始 diff 的入口用 ResolveEntryPath 验证父目录，只对末项读取链接文本。readPreview 先Lstat，链接不打开目标，irregular/directory拒绝；本机普通文件打开后在读正文前比对SameFile，发现条目替换拒绝本次读取。已有Lstat的Session/raw diff调用readPreviewEntry复用元数据，避免再添远程stat往返。正常保存、checkpoint Capture、Apply/Undo和会话数据格式未改；这不是所有平台上的并发文件系统原子读保证，亦未声称已支持会话链接破坏性回滚。

定向候选 candidate-tests.log：6PASS/1真symlink权限SKIP，15.504秒，含三层占位链接边界、真实junction拒绝、源/peer checkpoint保护、并发读取/回滚及旧review基线。随后调整元数据复用并启动完整workspace回归/vet，句柄82241，日志workspace-regression.jsonl/stderr。新真symlink用例验证外部目标正文不进入raw/Session/Unstaged、指针文本和原回滚拒绝；本机缺少创建权限明确跳过，不能冒充已验证。production-base.json/tested-source.json保留三原文件/四映射指纹；未提交、推送或触发Actions。

## 会话链接预览已接入本地源码（未发布）

完整workspace候选workspace-regression-summary.json精确21/21终结，20PASS/1真symlink权限SKIP/0FAIL，375.906秒；exactCases/sourceUnchanged=true，随后完整cmd/internal overlay vet exit0。普通回滚、整文件/hunk、并发层读取、真实SSH隔离/离线/恢复与源/peer边界均在此包；真链接正向内容验证因本机权限未执行，不能冒充通过。元数据复用后的候选即本次最终实现，不移用先前15.504秒旧候选结果当作最终完整证据。

独占双会话Git IO前后ABBA已完成，perf-progress.json四批均exit0、各三条有效样本，无cleanup/panic/FAIL，源/候选/before/夹具指纹保持，共12样本。ns/op中位数974797150→1009052800（+3.514%）、B/op2826318.5→2826992（+0.02383%）、allocs/op28518.5→28529（+0.03682%）。耗时区间重叠，未作显著性检验；这不证明性能无回归或完整Mayoi性能达标，详细范围见performance-local-stage。接入前确认三原文件base与四候选hash一致、新entry_preview_test.go不存在，四个实际文件记录integrated-source.json。

实际源码production-tests.log六PASS/一权限SKIP，15.987秒；production-vet.log exit0。三平台构建成功，完整分发windows21150666B、darwin19426492B、linux20777337B（session-entry-distribution.json逐文件hash/大小），包含Ghostty/资源/许可/说明。Windows约21.15MB且仍超早期21MB迁移线；Mac/Linux仅交叉构建，体积目标和全部平台/性能门槛仍未完成。

Windows程序SHA256 B83CEBC4B6953DE2D4488FF4AEFCB9A6277540356A2A5272C64A080C4641583B；native-smoke-session-entry-20261020-175804.json passed=true，真实两个Ghostty终端、BEL/后台提醒、运行/后台自动diff、原生窗口迁移/生命周期、hunk与恢复/source_preserved通过。installed_cli_probe为codex --version，无付费模型请求；提交/推送场景仅用临时本地仓库。四个实际Go文件hash与接入一致，旧会话/恢复格式未改变，未将原checkpoint对特殊条目的拒绝说成完整支持。

原生/构建/性能都终结后，已开始实际源码全应用回归。application-cases.json枚举381项，application-source.json记录cmd/internal全部Go源指纹，日志application-regression.jsonl/stderr，工具句柄70275，go test -tags mana_bundled ./cmd/mana -count=1 -json -timeout 30m。已实际进入用例运行，不以枚举数量代替通过；后续跟踪同一句柄，不因缓冲或观测超时重复启动。此处尚无全应用完成结论。当前未提交、push或触发Actions；后续继续完整会话特殊条目、功能审计/性能与真实平台验证，不请求逐版本验收。

## 分发上手指南整理（待构建复核）

审计当前分发README实际复制整个docs/prototype-acceptance.md，约75KB且混有多个历史阶段的当时限制。新增docs/distribution-readme.md（3228B）供用户启动/打开演示、使用常用快捷键、配置agent、了解状态目录与平台边界；scripts/build.ps1只改变README复制来源。仓库完整验收记录保留，所有LICENSE/THIRD_PARTY_NOTICES、UPSTREAM与licenses复制规则保持。没有额外上游代码导入，也未改变应用Go代码。

三平台旧分发逐文件before-distribution.json保留在.tools/package-guide-port，实际后续构建须核对程序/原生库/全部资源/完整许可文件集合与哈希，只允许README改变；构建后才记录安装体积节省。新的说明不是所有Mayoi功能/性能通过的声明，也没有用缩减说明替代代码体积优化。当前381项全应用回归70275仍运行，尚无完成结论；为保持回归环境，此时未并行构建、native或性能采样。

## 全应用回归、分发说明与编辑器几何（2026-10-20，本地未发布）

会话链接预览阶段的 application-regression-summary.json 已结束：精确381/381终结，378PASS/3SKIP/0FAIL，1105.279秒，sourceUnchanged/exactCases=true。该指纹范围为当时cmd/internal Go源码，对应B83CEBC4 Windows程序；不是后续横向定位/保存协调修改的全量结果。跳过分别为可选MANA_SCREENSHOT、MANA_TEST_SCREENSHOTS两项渲染，以及TestSaveAsRejectsPhysicalMetadataAlias因本机真symlink权限不足。随后显式启用两项渲染，用同一Go源码运行optional-render-tests.log，2/2PASS3.106秒；files.png和prototype-0.35-project-rail.png已实际查看。它们是UI Tester光栅结果，不冒充新增系统原生窗口或macOS/Linux实机。原生B83程序的既有报告保持。

分发构建已改为复制独立的docs/distribution-readme.md（3228B），完整prototype-acceptance历史保留于仓库，未删许可证。重建三平台并逐文件对比：除了README，程序、Ghostty、资源、全部许可文件集合/内容hash均保持，Windows仍B83CEBC4。最终windows21078388B、darwin19354214B、linux20705059B，各节省72278B。before-distribution/after-distribution的首次大小汇总因PowerShell对ordered dictionary的Measure-Object属性处理得到null，原错误after-distribution-invalid-size.json保留；用显式提取bytes后重算，并与实际FileInfo长度总和一致，before-distribution-corrected.json/after-distribution.json为有效测量。此处只节省随包说明，不声称代码体积优化或约20MB目标完成；Windows仍高于早期21MB线，其他平台仅交叉构建。

独占geometry诊断未修改原基准循环：参考viewport={248,97,952,639}，MANA={254,156,940,554.6992}（固定1200x760原生容器headless fixture）；MANA内容区约矮84.3px，原placed caret x=1313.9766超出可见右界1194。参考placed caret x1046.125。参考/MANA两probe均成功且只把GEOMETRY当诊断，不使用单迭代ns/op作为性能结果。忽略的editor-geometry-port保留原始日志及夹具SHA。该发现说明垂直chrome/可比几何和完整九场景性能仍未完成。

## 横向光标定位与保存协调已接入，实际源码回归运行中

复用固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff cmd/mayoi/editor.go revealColumn/caretMoved/可见行测量缓存，document.go的每视图状态与editing_test.go harness；保留MIT/原版权。MANA适配：沿用现有24px右padding、按当前font/tab实际像素计算可见行宽并缓存（版本、范围、字体）；初始整文件字符估计失效后不继续把旧宽度用于新版本，避免每键全文件扫描；显式首次定位在viewport未测量时延后一实际帧。已有用户手动水平偏移、共享缓冲/恢复格式保持。

隔离候选保留初次Tab/Mixed、短文档旧宽度、首次定位失败日志；不是删减案例后宣称成功。最终caret-column-port/editor-regression-v3.jsonl全编辑器57PASS/0SKIP/0FAIL14.441秒，含ASCII/Tab/CJK/emoji/mixed、返回行首、手动水平偏移、正文变短以及首次打开定位；v2几何复测caret x1139.5312回到1194右界内，但内容区垂直差异尚未修复，未宣称全性能已达标。

组合应用v3曾在TestMarkdownVimWorkflowWithIsolatedSessions失败：原子替换README.md返回Access is denied，app-tests-v3.log保留。代码审计确认workspace.readPreviewEntry仍直接os.OpenFile，未加入VFS现有Windows自有读写协调表。MANA新增OpenLocalReadNonblocking复用原openLocalRead锁/Close生命周期，保留非阻塞、regular/SameFile/字节上限检查；外部不允许delete-sharing的锁仍拒绝替换，不绕过。save-read-port/vfs-tests.log五项PASS0.887秒（含新非阻塞reader与原子写入、外部锁拒绝、长Unicode路径、删除/恢复）；workflow-ten.log同一Markdown/Vim流程10/10PASS48.120秒。该修正覆盖已发现的自有预览句柄协调缺口，不声称消除所有外部占用/OS错误。

合并候选完整cmd/internal go vet通过后，核对caret三个原Go文件和save三个原Go文件base哈希、reveal_column_test新目标不存在，再复制七映射到实际源码，save-read-port/integrated-source.json记录。随后实际全editor/VFS/workspace三个包回归已启动，句柄98100，production-core.jsonl/stderr，尚无本轮完整结束结论。当前分发B83程序尚未包含这七个Go修改，须待实际源码回归后重建、原生及新的性能复核；不得移用381项全应用结果声称最新源码全部通过。无提交、push或Actions，不请求逐版本验收。

## 横向定位/保存协调本批实际源码收尾（本地未发布）

production-core-summary.json逐包枚举核对：editor57/57PASS18.158秒，VFS16项14PASS/2真链接能力SKIP6.866秒，workspace21项20PASS/1权限SKIP378.583秒；94/94终结、91PASS/3SKIP/0FAIL，各exactCases=true。七个实际Go文件与integrated-source.json哈希保持。随后实际production-app.log定向11/11PASS40.113秒（含Markdown/Vim、本机保存触发后台diff、编辑器Git/hunk、large file、面包屑与保护），production-vet.log exit0。候选app v3曾保存拒绝的日志继续保留；新非阻塞reader文件锁测试与流程十次重复是另行证据，没有把过去失败隐藏或改成通过。

新三平台save-read-*-build.log成功；save-read-distribution.json完整分发Windows21082412B、Darwin19371278B、Linux20709595B，含原生库/资源/全许可/新上手指南。Windows仍高于21MB早期迁移线及约20MB目标，其他平台仅交叉构建。Windows程序SHA256 A54236ECC23AA30CEEFA28363AB48290CFD885895D57942FAC976AAF7578A39F；native-smoke-save-read-20261020-185026.json passed=true，真实双Ghostty终端、BEL/后台提醒、持续/后台自动diff、原生窗口搬移/生命周期、hunk/恢复/source_preserved通过。installed_cli_probe仅codex --version，无付费模型请求；commit/push场景仅临时本地测试仓库。

原生结束后实际源码production-geometry.log单次诊断PASS7.454秒：相同1200x760 nativeFrame headless夹具，viewport仍{X254,Y156,W940,H554.6992}；unwrapped placed caret x1139.5312，wrapped x1157.9766，均落在右界1194内。这证明本次实际位置，不是统计性能样本；参考viewport639高、MANA554.6992高的约84.3px差距未解决，完整九场景ABBA/帧/GPU/启动/CPU/RAM/终端/远程与其他平台实机仍未完成。之前381项全应用结果属于B83快照，不能替代此七文件更改后的完整全应用结果。

当前已确认工具句柄70275/93073/77441/42343/23755/77595/98100/5881/27193均终结；当前没有待运行本轮测试。README及验收文档已更新最新源码/包边界，分发指南在独立文件，因此本次只改仓库验证记录未改变已测包；final-source-check.json记录七文件无漂移及程序指纹。未提交、push或触发Actions；下一批优先减少内容区重复工具/状态行并复核几何，再推进完整功能、性能及跨平台证据，不请求逐版本验收。

## 本地紧凑文件区：已接入

固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff的cmd/mayoi/sidebar.go侧栏开关/标题/文件操作、view.go单一statusBar与紧凑内容区、icons.go侧栏与文件图标为复用来源。已重新下载固定raw源并按规范换行核对本地缓存逐字一致，compact-files-port/upstream-verification.json保存三个原始SHA；保留MIT/原版权与Lucide/Feather许可。没有声称整份上游文件导入。

MANA适配：files.go移除跨编辑区的文件工具整行；compact_files.go将Files/Search、New file/New folder/Refresh与Open files菜单放入侧栏顶端。窗口顶栏保留侧栏开关，窄窗用紧凑菜单并按TitleBar左右预留计算空间；sidebarRight使用对应图标。column_view.go减少列间空白和重复状态行；main.go移除外层文件区留白，将当前文档行列/Vim模式与运行状态放入全局底栏，保留操作状态tooltip；私有文档/缓冲/恢复、agent/SSH/锁与数据格式未变。Vim模式不随剩余文档状态一起压缩。

geometry-initial.log相同1200x760夹具实际viewport={X248,Y98,W952,H638}，相比原{254,156,940,554.6992}增加83.3px可见高度并对齐宽度；固定参考为{248,97,952,639}，仅保留活动列上边界1px差。单次probe只记录GEOMETRY，不作统计性能结论。candidate-ui-tests-v4.log九项全部PASS19.209秒，含两新交互/几何用例及既有侧栏/私有缓冲/会话控制，candidate-vet.log exit0；此前失败日志保留（首轮取消按钮名称、窄窗控件重叠、状态元素静态Label影响断言、Vim查找后缀），都已按真实行为修正而非删除案例。

candidate-render-tests.log只运行了两个可选UI渲染，均PASS9.142秒；当时严格正则排除了新测试，不把它计为四项通过。两张实际图像已查看，编辑区更紧凑、会话/终端仍存在；随后补了底栏元素间距。新交互测试由v4独立证明。该图为UI Tester光栅，不冒充真实系统窗口/其他平台验证。

确认六个原生产文件与production-base.json哈希一致、两个新目标不存在后，八个映射接入实际Go源码，integrated-source.json记录。完整实际应用回归已启动：application-cases.json383项，application-source.json记录cmd/internal Go指纹，application-regression.jsonl/stderr；工具句柄87009，未完成前不并行构建、native或性能统计，不把已枚举383项当作通过。

该完整回归现已终结：383/383 精确匹配、源指纹保持，379 PASS / 3 SKIP / 1 测试 FAIL，1087.844 秒，进程 exit 1。失败为 TestOpenFilesNativeMultiSelectPreservesDirtyBuffersAndExternalSave 仍直接点击已移入菜单的 Open files…；日志原样保留。summary 的 fail=2 为一个测试失败事件加一个包失败事件，不能当作两个独立失败测试。跳过为两个未启用截图输出的可选渲染测试及一个缺少真实 symlink 权限的测试。

仅将该测试导航改为 Files actions → Open files…，保留其多选、脏缓冲、外部保存和磁盘刷新断言。该项和两项新紧凑布局测试 count=3 全部通过（9 次、20.133 秒），随后实际 cmd/mana、editor、vfs、workspace 的 go vet exit 0。完整回归的原始失败不改写成全量通过；这次补测未重跑其余 382 项。三平台构建和 Windows 原生 smoke 已顺序启动，尚无本批最终安装包/原生结论；没有提交、推送或触发 Actions。

本批构建和原生现已完成：compact-files-distribution.json 逐文件记录 Windows 21,087,436 B、macOS 19,371,694 B、Linux 20,714,107 B；含原生库、资源、说明与许可。Windows 程序 SHA256 3D12DB91F526F0726811FC884CFCFAB5AF8026CE078C608C215E04950D5C53E2；native-smoke-compact-files-20261020-194207.json passed=true，真实终端/BEL/后台注意力/自动 diff/多窗口/移动终端/hunk/回滚及 source_preserved 等保护通过。Mac/Linux 仅交叉构建；Windows 仍高于约20MB目标，完整性能未完成。

实际源码几何诊断 actual-geometry.log PASS 7.275 秒：编辑区 {248,98,952,638}，选择与换行后的光标均在边界内；单次诊断不采用 ns/op 作统计结论。此前两个未启用的可选渲染测试已显式启用输出，actual-render-tests.log 2/2 PASS 2.601 秒；图像在 actual-screenshots，属于 UI Tester 渲染，不替代 OS 窗口验证。原来的 symlink 权限跳过仍未补验。此次没有修改生产 Go 源，菜单测试仅改变导航；未提交、推送或触发 Actions。

## 本地规则压缩：完整包回到20MB预算内

Chroma v2.27.0/a6d00fe2cdfc88da0b91396e577da16c75c9c7fb 的 lexer 子包及全部279 XML接入独立第三方模块，原许可/版权/逐文件SHA保留。21个原Go文件逐字节不变，仅lexers.go改枚举与资源FS；新FS按原名解压，不删语言或更换core/regexp2。原模块既有Rule位置字面量造成的显式composites vet报告保留，第三方其余analyzer通过，根应用标准vet通过。详细来源和重建方法见UPSTREAM及第三方README。

首次候选差分因测试无限收集原JSONata空token而达到约4GB内存，已核对拥有者终止并保留日志/诊断。加迭代上限后确认原库与候选的JSONata/Jungle都会在相同无效输入下不前进；279文件内容及786名称/别名、344原始样例均保持。MANA新增合并前的无进展保护，保留普通token合并、原文本和后续工作能力；仅在合并后检查的第一版真实三分钟超时记录保留。最终高亮/Markdown完整15项零跳过及vet通过，此修正没有改原XML规则。

接入实际源码后，integrated-regression-summary.json记录：第三方3/3 PASS 9.499秒，core72/72 PASS（highlight16.840、markdown17.418、editor30.493秒），应用8/8精确PASS14.234秒，均零跳过/失败。integrated-status.json确认源指纹保持和根标准vet通过；production-deps.txt确认生产不再链接原未压缩lexer包。库单独启动的20次ABBA诊断见UPSTREAM，不代表整体编辑器启动/RAM。

最终本批分发：Windows19,605,151B、macOS17,876,065B、Linux19,229,774B；全部库/资源/说明/许可证已计入，chroma-compression-distribution.json逐文件留档。Windows程序SHA256 46F7465B33757E3268D65B6FAAEEF057FEB817AE617FC6B65AC834E978413B50；native-smoke-chroma-compression-20261020-200326.json passed=true，真实终端/BEL/后台注意力/自动diff/窗口与移动终端、hunk/回滚/source保持等通过。Mac/Linux仍仅交叉构建，旧真symlink/执行位权限缺口不算通过。实际截图两张均已查看，未覆盖其他平台OS窗口。

当前源码已开始九场景编辑器ABBA对照，脚本compact-files-port/run-editor-abba.ps1，句柄9580。四批各27样本（每场景每批3次）须全部有效、无清理/子基准失败且生产/参考Go、模块及资源指纹保持后才汇总；不并行其他Go测试、构建或native，不改相关源码。整体性能/实机/完整应用重跑仍另记，没有提交、推送、云端任务或逐阶段验收请求。

## 本地 NoWrap 排版缓存已接入

上轮九场景已完整有效108样本，慢点为普通输入+49.97%、项目切换+39.66%，未判整体性能通过。CPU profile和隔离计数定位Width变化引发的重复shape，详见performance-local-stage。固定MyGo f58e5a0d8ba9的area.sync仅增加NoWrap/仅Width变化的布局复用，保留RTL Start和其他对齐/样式/换行的失效路径；不改文本、缩进、会话、终端或恢复格式。来源/原hash和新测试见UPSTREAM及MANA_PATCHES，原许可保持。

上游完整UI/text原测试在隔离完整副本overlay执行702项：700PASS/2条件SKIP，text6.387、UI19.348秒；跳过TestGlyphShades与macOS Emacs keys，不冒充通过。实际MANA候选editor57PASS20.075秒、应用21PASS40.972秒，根项目及运行库标准vet通过；同产品固定100次操作ABBA24样本有效，TypeFrame4.897013→2.555967ms（-47.81%，分配-23.91%），ProjectSwitch4.953192→3.749451ms（-24.30%，分配-32.62%）。这是局部headless诊断，无显著性检验，非完整产品性能。

确认原UI文件8E81DFA7…未变、候选与冻结测量源一致、新测试目标不存在后接入两个Go文件。实际源码UI9B90FCF8C96549345B589F4CF9A12AD404C1F74838FABB5EBDC23E22179119F6，新测试FD1B03053E985084AB8033E06BEA0C6D0D3CC0D6CE15A278CE63474578DFB697。实际运行库新caret测试与标准vet、根项目标准vet通过；本地裁剪的internal/text无测试文件，另记package skip，不将其算测试通过。

新三平台完整包layout-cache-distribution.json：Windows19,606,151B、macOS17,876,553B、Linux19,230,262B，全部原生库/资源/说明/许可证已计入。Windows程序09F81F27F0ED38A7C594099725B7FB26AFC084C72ADB0A5B0B55585F53A3A23A；native-smoke-layout-cache-20261020-204519.json passed=true，真实终端/后台注意力/BEL/自动diff/窗口与hunk/回滚/source保护通过。Mac/Linux仅交叉构建。

实际新源码九场景四批正在独占采样（layout-cache-port/run-editor-abba.ps1，句柄59728），完成后才顺序启动启用两个截图输出的完整应用回归。该全量计划精确枚举并记录cmd/internal/两第三方模块及模块文件hash，在运行期间不改相关源码；不能把先前383项中的旧入口失败或各局部测试改写成已完成的干净全量。本批未提交、推送或触发Actions，不请求阶段验收。

当前分发仍A54236EC旧文件区布局，需完整实际回归后重建/Windows原生与几何复测。完整九场景/全部性能、约20MB目标、会话特殊条目和Mac/Linux实机继续；旧统计不得移用。未提交、push或触发Actions，不请求逐版本验收。

## 当前最终复核：紧凑文件区、规则压缩与排版复用

上面的A54236EC/21MB及“进行中”属于早期快照；当前本地实际分发已由layout-cache批次替代。Windows19,606,151B、macOS17,876,553B、Linux19,230,262B，全部原生库、资源、说明与许可计入；Windows程序SHA256 09F81F27F0ED38A7C594099725B7FB26AFC084C72ADB0A5B0B55585F53A3A23A，native-smoke-layout-cache-20261020-204519.json passed=true。Mac/Linux仍仅交叉构建。MIT/原版权及精确来源见UPSTREAM，未删减语法语言。

本轮最终顺序验证现已全部终结：九场景四批108/108有效、源码/参考模块与规则资源指纹保持，无清理或子基准失败；八项中位数低于固定参考，项目切换仍+16.16%，不判整个性能门槛通过。逐样本、范围、局限和与上轮的区别见performance-local-stage及layout-cache-port/editor-abba-summary.json。相同100次操作的同产品前后24样本分别记录，不能与动态迭代次数的跨产品结果混作一套。

随后完整实际应用回归full-application-summary.json：exit0，expected=completed=383、exactCases/sourceUnchanged=true，382PASS/1SKIP/0FAIL，1140.988秒。唯一跳过TestSaveAsRejectsPhysicalMetadataAlias为Windows真symlink权限，未视为通过；cmd/internal、两第三方模块的全部文件与模块文件在运行中保持。此前旧入口失败日志保留；本轮测试通过的是已修正菜单导航的实际源码，未以局部补测冒充全量。

启用的FileViewScreenshot/ProjectRailNativeShowcase均通过；main_test.go同样使用MANA_SCREENSHOT，故最后覆盖该路径为会话demo。原editor.png保留并复制为session-review.png；另独立跑TestFileViewScreenshot生成files.png，project-rail图也保留，三场景均实际查看。属于UI Tester软件渲染，OS窗口证据仍来自Windows原生smoke，不能替代Mac/Linux实机。避免把共享输出路径的会话图误标为文件图。

最终git diff --check通过。原入口定位失败、无限token测试终止、合并后保护超时、GOMODCACHE overlay拒绝和末尾caret夹具的原实现失败日志均保留，不以当前通过改写历史。完整性能/系统交互/其他平台实机及剩余界面整理继续；没有提交、推送、Actions或付费模型请求，不请求阶段验收。

## 后续本地终端面板紧凑标题栏

复用固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff的panel.go横向终端chips/图标操作，以及icons.go六个原图标；两份固定raw已重新取回并匹配缓存，SHA/URL记录panel-chrome-port/upstream-verification.json。保留原MIT/ISC版权与随包许可，没有整份导入panel.go，也没有改编本批之外的agentBar/编辑区终端。

terminal_panel.go将原标签/动作两行替换为terminal_panel_header.go的32px标题栏，保留原命令处理器、可访问名称/tooltip、拖放载荷、注意力、VT/generation、焦点和持久化；图标功能不因收窄被移除。新真实VT/脏缓冲/提醒与360/720/1200布局用例，加既有面板/拖放/锁栏/关闭保护，共17/17 PASS32.361秒、零跳过/失败，go vet通过。面板截图另启用输出并实际查看，属于UI Tester渲染。

新三平台完整分发panel-chrome-distribution.json：Windows19,610,124B、macOS17,876,958B、Linux19,238,843B，全部原生库/资源/说明/许可计入。Windows程序5B243A12D7C6C40C5B1A43B1ADF1FD72FEE082535B7DFDEFEF3667F75A01A758；native-smoke-panel-chrome-20261020-212458.json passed=true，实际终端、BEL/后台注意力/启动/自动diff/窗口、hunk/回滚/source保护通过。Mac/Linux仅交叉构建。

final-source-check.json确认相对前批383项快照仅icons.go、terminal_panel.go改变，新增terminal_panel_header.go/test；四Go文件与回归时哈希保持，当前程序一致。前批完整383项与九场景统计仍只属于之前源码，不当作本批重跑；整体性能、其他平台实机与剩余界面继续推进，未提交、推送、Actions或付费模型请求。

## 后续本地会话审阅与 agent 启动栏

review_chrome.go 改编固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff 的 cmd/mayoi/diffview.go diffButtons 布局菜单，icons.go 复用同提交 iconSettings，保留 MIT/ISC 与原版权。固定 raw/cache 匹配与 SHA/URL 见 review-chrome-port/upstream-verification.json。范围/hunk/回退控件保持原样，agentBar 移除重复命令行，配置/展开使用保留原标签的图标；所有原启动/生命周期处理器继续使用，不修改配置或会话格式。

targeted-tests-2.jsonl 与 test-summary.json 记录10/10顶层PASS、零跳过/失败，含四个窄窗/运行状态子用例，耗时58.476秒，七个改动Go文件哈希在验证中保持。覆盖实际菜单导航、审阅范围、私有会话与自动diff、hunk stage/unstage/整文件及确认/取消、跨owner配置、真实VT展开/收回与脏缓冲。首次独立UI夹具因没有调用applyPalette导致nil palette panic，原日志保留；仅修正夹具初始化后重跑通过，未以修改生产保护来迁就测试。根项目标准go vet通过，TestPrototypeLayout独立截图已生成并实际查看，为UI Tester渲染。

三平台完整分发 review-chrome-distribution.json：Windows19,611,506B、macOS17,877,316B、Linux19,239,201B；含库/资源/说明/许可，Mac/Linux仅交叉构建。Windows程序SHA256 1A7F15E50E2BF2F20E83B7470A9B4A557BABF8EAC10DEDA19689F7C7D213495C；native-smoke-review-chrome-20261020-213837.json passed=true，包括2个Ghostty、saved-profile启动（已安装CLI只探测codex --version）、BEL/后台跨owner提醒、自动diff、多窗口/项目移动、hunk与Undo/回滚/source保留。未进行付费模型请求。

前批完整383项与九场景性能统计仅属于此前冻结源码，本批不声称重跑全量或已达到完整功能/性能基线。未提交、推送、Actions或逐步验收；继续项目切换性能与平台/完整系统交互验证。

## 后续本地项目切换短段落缓存

基于已固定MyGo f58e5a0d8ba9 的 textarea.go area.paraLayout 与原 text.System.Layout；在 indexed、非密码、没有 IME preedit、段落不超过4096字节时复用已有自有字符串/LRU/字节/条目/过期缓存，其余继续Shape。没有增大预算、缓存整个文档或持有UI/终端状态，原NoWrap宽度修正保留。原MIT/版权与精确改编已登记UPSTREAM、运行库MANA_PATCHES及分发来源说明。

project-switch-port保存当前MANA和固定Mayoi的两个ProjectSwitch CPU profiles（继承脚本的旧footer仍写Four，但实际仅上述两个文件；不计为四个）；profile只定位重建/排版热点，不拿单次profile耗时作性能验收。隔离候选固定100操作前后ABBA四批24/24有效，代码/候选/模块/资源指纹保持、无退出/清理错误：项目切换3.740807→2.601264ms（-30.46%，B/op -49.95%）；输入2.532185→2.491902ms（-1.59%，不作显著性结论）。原始/候选与日志/逐样本哈希见fixed-abba-summary.json。

候选使用隔离的完整固定MyGo副本overlay运行UI/text：703顶层，701PASS/2SKIP/0FAIL；跳过为TestGlyphShades字体引擎条件和仅macOS的TestEmacsKeys。新视图重建测试先在原实现跑，再跑候选；含Tab/CJK/emoji/双向文字/换行、真实光标、两个私有缓冲的编辑/IME/外部修改互不污染。完整编辑器57/57（19.704秒）与相关应用32/32（63.170秒）零失败/跳过，根项目/运行库标准vet通过。复核旧生产基底9B90FCF8C96549345B589F4CF9A12AD404C1F74838FABB5EBDC23E22179119F6和候选后接入；textarea.go最终0921300BCA04082EC6A87FE7B6C55CB7D2BFF3BB4CB58A1703B2D65B144A0BE8，新重建测试格式化后1E7EBB32D4CEB46C0DF9308943D8C6C3129981C14676775AB02100EC2991D2C4。实际运行库两项新/前批caret测试与root/runtime vet重新通过，不把第三方目录没有保留的原始测试描述为已经导入。

实际新源码独占执行九场景四批108/108有效，完整source/reference cmd/internal/module files与生产第三方/资源指纹保持，全部exit0，无失败/跳过/清理错误。新project-switch-port/editor-abba-summary.json中项目切换Mayoi3.418755/MANA2.869324ms（-16.07%）；三个空闲场景MANA仍高0.60%～8.94%，performanceGatePassed=false。其余数表见performance-local-stage；不同于前批项目切换+16.16%，不混作同一源码或互相抵消。属于headless非完全相同UI的中位数诊断，未做显著性检验，不代表GPU/输入延迟/完整进程启动/CPU/RAM/远程或其他平台实机。

三平台完整分发paragraph-cache-distribution.json：Windows19,612,384B、macOS17,877,682B、Linux19,239,567B，含所有库/资源/说明/许可。Windows程序8C00A5E1CF14C143E2893DE59C97DD9361E5E91E3C937853A167FDDD7891BF8C，native-smoke-paragraph-cache-20261020-215250.json passed=true，双Ghostty/BEL/后台跨owner提醒、保存profile启动、自动diff、多窗口/项目移动、hunk/Undo/回滚/source保护等通过；CLI只运行codex --version。Mac/Linux仅交叉构建，未进行付费模型请求。

随后已冻结当前源码并启动完整应用回归：枚举387个顶层测试，full-application-source.json/cases.txt与运行中JSONL已产生，进程尚未终结，不能宣称全量通过。前批383项及本批定向测试不替代该完整结果。当前仅本地开发，未提交、推送、Actions或请求逐步验收；空闲性能、完整系统交互及其他平台实机继续。

短段落缓存批次的完整应用回归现已终结：full-application-summary.json exit0，expected=completed=387、exactCases/sourceUnchanged=true，386PASS/1SKIP/0FAIL，1134.718秒；唯一跳过仍是TestSaveAsRejectsPhysicalMetadataAlias的Windows真symlink权限。此结果属于菜单集成前冻结源码，不能借给后续菜单改动。启用截图输出的editor.png最终为会话demo（FileView与PrototypeLayout共用变量、后者覆盖），已实际查看，不把它标成文件编辑器图。新原生菜单缺口已核对，候选仅在忽略目录中隔离验证，尚未接入生产；完整基线和其他平台实机继续，未推送/Actions/付费请求。

## 后续本地系统菜单实际接入

源码核对发现此前没有注册完整MANA系统菜单，运行库默认菜单与窗口内精简菜单不能替代基线；菜单命令注册测试不证明该入口完成。固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff的commands.go menu/menuAccel、main.go setMenu/run重新取回并匹配缓存，SHA/URL见native-menu-port/upstream-verification.json，实际改编文件/路径与MIT/版权见UPSTREAM。

native_menu.go沿用完整分组、Recent、偏好/主题与评论状态，MANA额外提供Open files/Sessions/Continue/Abort，不导入Mayoi更新地址或尚未配置的更新安装器。native_menu_routing.go在Windows/Linux按原生窗口、macOS按活动应用/Dock接入；native_projects.go/window_group.go保存轻量签名并在视图后同步，仅偏好/焦点/键表/Vim模式/Recent/评论或owner变化才重建。Recent克隆检测原地重排；延迟菜单复核frame/active/root/成员，未知窗口不回落到MRU；真正操作继续走原runCommand保护。输入框/终端Undo/Redo使用原生角色且取消其全局原生加速键，自定义覆盖/移除、shellSkips及Vim Ctrl原归属保留。

首个隔离菜单测试两处失败日志保留：断言Continue/Abort原始菜单没有该入口，按MANA补入；Vim夹具最初只发文本而未用真实KeyI/队列泵，修正夹具后验证Normal→Insert。candidate-tests-2四项通过；后续完整相关candidate-regression.jsonl为33/33顶层PASS、零跳过/失败，65.526秒，标准vet通过。按三文件旧基底核对后接入八文件（修改native_projects/window_group/smoke，新增菜单/路由/测试与两平台helper）；actual-menu-tests四项与实际标准vet重新通过。8个Go文件哈希在接入、测试、构建/原生中保持。

Windows原生smoke增加真正GetMenu/GetMenuStringW只读查询，核对File/Edit/Selection/View/Go/Git六个native bar组，不用Go菜单模型当OS已安装的证据。native-smoke-native-menu-20261020-222043.json passed=true、native_system_menu_bar=true，原双Ghostty/实际BEL/跨owner提醒、启动/自动diff/多窗口移动、hunk/Undo/回滚/source保护等同时通过。CLI仅探测codex --version，无付费请求。原生运行中的窗口内容截图已实际查看（UI内容捕获，不把它冒称含OS菜单chrome的桌面截图），真实菜单栏证明来自Win32查询。

完整分发native-menu-distribution.json：Windows19,657,851B、macOS17,911,885B、Linux19,276,842B，含全部库/资源/说明/许可证。Mac/Linux仅交叉构建，不能证明Dock/系统菜单/运行行为。缓存源码387项全量与108个性能样本属于此前冻结快照，不能声称菜单改动已重跑全量或全部性能达标。未提交、推送、Actions或请求逐版本验收；继续整体性能、完整系统交互与平台验证。

本批Windows程序SHA256：E0429564E53BF85D1F6B83EDC487072776B4BB3D159299824FD2DCE24FBB98EA；final-stage-check.json记录源码/原生/差异检查。


## 后续本地Windows原生性能采集

未修改生产Go源码；当前实际程序仍E0429564E53BF85D1F6B83EDC487072776B4BB3D159299824FD2DCE24FBB98EA。固定参考原生程序同编译器/stripped flags构建，源MIT文本随本地参考保存。native-performance-port/native-v2-summary.json与raw/log/fingerprint含12/12有效顺序ABBA样本：每产品6次启动/主进程内存，CPU只取各4次稳定后台；UIA确认共同Git仓库与同一Go文本、1280x860/DPI96、隔离状态/匹配偏好，全部正常退出且Job子进程清零、哈希保持。没有付费模型请求、GitHub/Actions或系统脚本策略变更。

新证据：窗口观察中位Mayoi132.948/MANA316.088ms，UIA文本观察578.777/751.327ms；后者包含探针启动/查询，不称为精确首帧。GUI private commit120.695/116.988MB、working set84.367/80.990MB；稳定后台Job CPU约3.863/0.928%单核，约5秒窗口包含短生Git进程。范围、长尾、前台/mixed保留及所有局限见performance-local-stage；整体性能门槛仍false。

所有失败/试测独立保留并排除：不适用的隐藏窗口/菜单判据、旧PowerShell脚本限制及只读编译探针替代、旧编译器路径、Loose/project负载不同，以及第一批菜单布局后客户区改变造成的无效样本。原生参考captionless使用菜单popup，不能把GetMenu为空说成没有菜单。v2修正协议后才形成完整12样本，没有挑选启动异常值来宣称通过。

启动单次诊断的Go init/Git Trace2与main分段overlay另存，不替换分发、不混入正式样本。一次约9.740→292.681ms区间位于prefs/session之后至App.Run之前，包括同步目录能力/Git HEAD检查；原包初始化约28ms。后续继续定位并优化该路径，不能以测量协议改进代替代码优化或完整性能/其他平台实机。

## 2026-10-23 当前待办整理与会话创建失败恢复（本地）

当前任务统一到docs/remaining-work.md；五份旧状态文档按原字节归档到docs/history/before-current-audit-20261023，INDEX.md保留原路径/SHA-256。旧updater、Mac启动/中文菜单、布局迁移等待办依据实际证据移出当前清单，UPSTREAM原始来源/失败不改写。当前页面51处本地链接检查无缺失。

已先读本文件并检查固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff的worktree入口；其分支worktree辅助不包含MANA检查点/会话状态发布事务。本批没有新导入上游源文件；internal/workspace/create.go、create_failure_test.go及workspace.go的Create改动为MANA自有MIT增强，原上游版权/许可不变，不记作新增Mayoi移植。

Create先解析固定HEAD并检查已提交树，拒绝检查点不支持的gitlink、symlink及超限内容，checkout使用相同OID；Capture继续检查hook/filter后的实际内容。检查点失败不发布会话，状态保存失败恢复原Sessions切片；新checkout可能含数据，保留并提供恢复路径，不强制删除。源目录脏内容和index、已有会话/磁盘旧状态及既有JSON格式保持。不是扩展特殊条目整组回滚支持。

新失败用例在修复前真实失败（3个顶层/5个子场景），原日志create-before.jsonl保留：子模块/大文件留下checkout、链接被接受、状态保存失败泄漏内存会话、checkout后失败无保留路径。修复后workspace完整23PASS/1权限SKIP（274.228s）；应用定向9PASS/1缺原生库SKIP（75.199s），给定已核验DLL后该关闭/进程保护项单独PASS（1.271s）；agent/CLI完整11PASS。合计44个不同顶层PASS，真实symlink权限仍缺。root go vet -tags mana_bundled ./...通过，旧431项全量不升级为本批全量。

四目标普通生产构建通过，完整目录Windows24,745,078B、Intel Mac24,483,885B、Apple Silicon22,566,183B、Linux24,197,667B；Mac bundles分别24,484,442/22,566,740B，含原生库/资源/许可，均低于30MB。Windows实际native-smoke-current-work-audit-20261023-025711.json passed=true：真实双VT、bell/通知、自动diff、源/会话保护、窗口及菜单链路通过，两个截图实际查看。没有付费模型调用，仅探测CLI --version；没有提交、推送、云Actions。Windows程序SHA256为27F17D6F29B44AC11D3561452222EC84AEFF57D35957CEEBD4F914334945D4DF。构建/原生期间源码指纹保持。

本批Mac/Linux只是交叉构建；此前Intel Mac实际结果保持原包范围。SCM候选未接入，用户稍后提供原基线调用栈，不等待或反复催测。日志、归档清单及指纹保存在本地.tools/current-work-audit-20261023与build/current-work-audit-stage；新Mac源码回归列入下一次集中验证。
## 2026-10-23 原生正文观察与agent配置启动恢复（本地继续）

收到用户Intel Mac SCM专项摘录：三项现有保护测试PASS，正反12样本中位MANA2.633ms/Mayoi1.076ms，范围2.036–3.569/0.882–1.373。摘录截于frame CPU表头，没有热点行和最终脚本PASS；不假设取得profile。mac-scm-received.json逐项记录原始ns/op/分配及CPU身份，旧完整21场景不拼接。Windows本地CPU诊断单独保留，完整pprof含夹具及系统调用，不将其cgocall大占比解释为稳态构帧根因；此前低收益模型重建候选仍未接入。

新的只读Windows观察器从已有MANA自有诊断源码改STAThread为MTAThread及版本标签，不改marker、期限或断言。两次试跑后独立12次ABBA均读到真实正文、尺寸/DPI/退出/进程树及指纹保持，观察器源码按字节保存scripts/native/WindowsReadinessProbe.cs（MANA MIT），未加入普通包。无新Mayoi源文件导入。原三批STA超时、试跑参考程序5.95秒异常值保留；试跑继承脚本的最终行误写twelve，实际数组只有2个，boundary.json明确更正，不计入12样本。

测量对象是此前会话创建修复程序27F17D6F29B44AC11D3561452222EC84AEFF57D35957CEEBD4F914334945D4DF，不是之后配置恢复包。六次/产品，正文外部观测中位475.18955/462.5208ms（+2.739%，范围重叠），窗口107.05295/91.9498ms（+16.425%，保留高值）；GUI私有118210560/120289280B、working set83060736/85061632B；全部后台进程树约5秒CPU中位31.25/187.5ms。原始尺寸1280x820/DPI96，正文证明后client1280x860、8秒等待，资源与startup时刻分开。仅Windows重复启动观察，包含UIA进程/查询开销，不代表冷启动、物理输入、GPU/整机内存、显著性或全平台性能达标。docs/windows-native-startup.md说明全部范围。

发现internal/agent.Load错误在main中log.Fatal，损坏agents.json使整个编辑器退出。旧普通程序实际面对Profiles空列表退出1，原文件不变，错误日志保留。MANA自有MIT修复internal/agent/config.go：错误返回安全默认profile及非序列化只读标记，不发布部分解析命令；Clone保留标记，Save拒绝覆盖原文件。main不再因agent配置退出；agents.go展示路径/修复提示及Reload按钮，加载成功后跨窗口发布、重算绑定、关闭旧表单，不启动/替换终端。失败重载不发布；JSON盘格式、会话目录和回滚范围保持。会话存储本身损坏仍明确失败，不默默重置。

新增internal/agent/recovery_test.go及cmd/mana/agents_recovery_test.go，覆盖截断JSON、空profiles、NUL命令、不可读目录、克隆保存拒绝、原字节/无临时文件、人工修复重载、跨窗口绑定/Launch/Save拒绝及终端generation保持。agent完整4项及应用相关3项零失败/跳过，最终root vet通过。另故障相关11项、settings完整17项通过，终端缺命令/迟到关闭回调、状态写失败、异常配置与Git本地失败均使用私有夹具，无付费模型调用。

四目标普通构建及Windows常规smoke再次PASS，程序SHA48BE61E55D592C35A08B479DCD8D22A66A63E0CCE3D0A3778CC8ABBC70DEE63A。损坏配置专门原生流程也成功打开准确正文、正常退出/进程树归零、原agents.json逐字保持，报告在native-agent-recovery-20261023；该单次不是速度对照。完整平铺Windows24752246B、Intel Mac24492093B、Apple Silicon22566199B、Linux24201763B，仍含库/资源/许可并低于30MB。新Mac/Linux仅构建，不外推Windows原生结果。应用432项完整回归已冻结源码运行，最终结果另记，不提前声称全量通过。

详细日志在.tools/recovery-startup-20261023、.tools/native-mta-pilot-20261023、.tools/native-mta-cohort-20261023及build/agent-recovery-stage，未提交、推送或运行云Actions。
### 2026-10-23 配置恢复最终全量结论

冻结源码432个顶层应用用例集合与go test -list精确匹配，429PASS/3SKIP、809.728秒、进程exit0且源码指纹保持。两项为按需截图，另一个TestSaveAsRejectsPhysicalMetadataAlias为真实目录symlink权限不足。截图补测首次只启用MANA_TEST_SCREENSHOTS，project rail PASS而editor仍SKIP；随后设置其专用MANA_SCREENSHOT单独PASS，两个实际PNG已查看。原始跳过/补测分开保留，不将全量改写为零跳过。此前431项原快照不改动。

新恢复界面另用私有overlay测试（未改冻结产品源码），360/720宽度实际PNG已查看，Reload按钮边界、坏文件重载拒绝、修复后实际点击成功与终端generation不变通过。不将这项诊断计入正式432集合。12个原生性能样本的原始UIA JSON也逐项复核，准确正文marker及FIXTURE/fixture目录名均存在，不仅检查窗口句柄。当前新增49处文档链接原检查通过，后续新增故障指南再核对。

本批不发布、不提交、不推送、不触发云Actions；新Mac/Linux程序仍只有交叉构建。全量结果、源码、包指纹与前述普通/损坏配置原生测试共同保存在recovery-startup-20261023记录。
## 2026-10-23 CPU补充、启动候选与运行中配置保护

用户附件已按原字节保留startup-scm-followup-20261023/mac-full-diagnostic.txt，SHA7187CC1BE8C4AAFF4E83F8B2E71C98B9D3CB85AB8F2DE7A22FD1A222FE93B86E。四个CPU top12及最终diagnostic coverage PASS已收到，不继续列为缺表；仍无原始profile。frame含reuseManifest flat0.11/cum0.12s、内存和绘制；整体profile的memclr1.21/0.43s含夹具/后台且采样时长不同，不据绝对值归因全部2.45倍差距。

独立main阶段插桩构建不进入产品，读到实例获取约6.4ms、SDK ready18.2ms、create包装阶段25.0→149.5ms等单次诊断。日志/首次插桩生成导致的编译错误保留并修正，不将插桩或首次新程序启动当性能样本。固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff cmd/mayoi/main.go WhenReady先Load/settings再Theme.SetSource的流程用于隔离外观候选参考；SDK modules.go SetSource会广播而非同值短路。无新整文件上游导入、原MIT保持。

外观候选仅在建窗前初始化设置/外观，后续同值source不重复广播且所有窗口显式重绘。首版漏ensureSettings，真实启动nil pointer/exit2，普通产品未变，失败二进制与不完整A/B保留。修正后10项相关顶层回归零失败/跳过，独立12次原/候选/候选/原：窗口中位106.52595→107.40345ms(+0.824%)，正文480.1122→478.18165ms(-0.402%)，范围重叠。没有明确启动收益，未接入、不删341ms异常值、不重跑找更好数字。原MTA对Mayoi12样本保持原范围。

另隔离SCM候选为每文件增加已观察poll代次，延迟写回；读取完成确认期间到达poll，保留原简单lazy候选曾丢失的完成节奏。原有10项SCMLive/保护回归全PASS（含未修改的epoch cadence），未修改benchmark计时体或2000文件夹具。4线程200ms/count3原/候选/候选/原12样本：中位0.8398615→0.8201295ms(-2.349%)，范围0.776895–0.895516/0.743671–0.876323，分配中位67599.5→67202.5B、900.5→897.5次，重叠且收益不足，仍未接入。Mac A/B隔离包比较两个MANA同源程序，不再混称Mayoi；交叉构建/ZIP校验不代替Mac运行。

实际修复internal/agent/config.go：启动时有效配置若后被外部改成无效或不可读，Save在写临时文件前重新Load并拒绝覆盖。新external_failure_test.go在修复前确实失败，原记录保留；修复后agent+instance模块合计13项全PASS，新增instance/recovery_test.go验证endpoint发布失败保留障碍/原配置/兄弟端点、无临时密钥遗留、释放锁后可重试，以及目录lock不被替换。cmd/mana/agents.go增加有效配置的编辑表单Reload入口，支持修复后显式重载；相应旧恢复测试改为真实os.WriteFile人工修复，不能用Save绕过保护。JSON格式/会话数据/回滚范围不变。仅保护检查时的无效/不可读内容，不承诺合法外部编辑的自动合并或不合作写入者的原子CAS。

应用相关13项全PASS，最后表单改动后4项再PASS；root vet最终PASS。四目标普通构建、Windows真实VT/bell/通知/启动/自动diff/源及会话回滚保护smoke PASS，程序SHA137294CA92B90DF1AB6727E74DB4EE8BF3B8145BD77755E2B18C18A446A6E5EA，完整包尺寸仍Windows24752246、Intel24492093、arm6422566199、Linux24201763B。未重跑新源码432项全量，上一432/429PASS/3SKIP保持原源码范围；当前只报告相关回归。新Mac/Linux普通包只有交叉构建。

所有改动为本地MANA自有恢复逻辑/诊断，不声明新Mayoi模块导入；现有版权与许可保留。未提交、推送、触发Actions或付费模型请求。日志在.tools/startup-scm-followup-20261023、native-appearance-abba-20261023、native-appearance-v2-abba-20261023及build/runtime-recovery-stage。Mac包首次脚本模板裁剪定位失败保留，改为定位实际profile循环后完成，不属于产品失败。
# 2026-10-23 Windows发布交付链收尾

本节是最新追加批次，后续原记录保留其原范围。按用户要求固定Windows主开发，本机主要工作收敛后再集中进入Mac阶段；Mac A/B由用户按既有安排运行，不阻塞本地工作。

- 新增MANA自有`cmd/mana-package`，Go标准ZIP、构建信息/平台/标签、固定原生库、基础及实际链接依赖许可、程序散列和30MB完整预算检查。允许范围包含固定许可文件，拒绝未知文件/目录/链接，不静默过滤状态。不覆盖已有输出；读取有界快照后写包；失败输出保留。没有新上游源码导入，不改变运行时/会话数据格式。
- `scripts/build.ps1`给BUILD-INFO增加executableSHA256，原字段保持。trimpath省略链接器参数，首轮误用-ldflags静态校验导致测试失败；修正为构建元数据与程序散列绑定，不声称独立证明注入版本/生产标记。首轮新目录下载因DNS不可用失败，复用本地固定散列原生库及已有许可后成功，未降低校验。
- 构件测试3项顶层及8个子用例通过：全部ZIP成员/散列/体积、相同输入重建ZIP相同、原输出不覆盖、超限拒绝、混入状态/日志/未知许可拒绝、缺基础/链接依赖许可拒绝、错误DLL与过期程序校验信息拒绝。证据`.tools/windows-release-readiness-20261023/package-tests-reproducible.jsonl`，旧失败日志保持。
- 最终便携ZIP：`build/windows-release-readiness-20261023/MANA-Code-0.42.0-beta.1-windows-amd64-candidate.zip`，10,773,639字节，SHA256 `A11A0CFF66998A947E75A3839C1FCC10F974723F3181ADFAD4DC77FD6E16CDDC`；36文件解压共24,756,141字节（含SHA256SUMS）。不含测试工具、状态、开发缓存或发布私钥。它是本地候选，尚未公开发布或提供正式发布者身份认证。
- 从最终ZIP解压执行普通Windows native smoke通过，真实VT/BEL/notify、自动diff、hunk/恢复、源目录和会话保护均保持。程序SHA256 `137294CA92B90DF1AB6727E74DB4EE8BF3B8145BD77755E2B18C18A446A6E5EA`与此前运行中配置保护普通程序相同；本批无编辑器运行时代码改动。报告`build/windows-release-readiness-20261023/portable-native-system-modules.json`。第一轮stage46被继承Codex运行缓存PSReadLine的不可信发布者询问阻塞并超时，原失败`portable-native-smoke.json`保留；重验只为子进程设置系统PSModulePath，没有改系统执行策略/信任或应用实现。
- 新增Windows真实CLI构件检查：隔离注册表InstallPath后，子进程PATH实际解析并启动解压后的MANA.exe --help，检查repo/goto/state入口；UninstallPath保留原注册表文本/类型及程序文件。模块10PASS/0SKIP/0FAIL。未修改真实用户PATH，未运行付费模型，不证明真实用户系统环境刷新和物理菜单操作。
- 根内部模块全量336项顶层：323PASS/13SKIP/0FAIL，sourcecontrol包428.158秒；原始`internal-tests-native.jsonl`和精确清单`internal-summary.json`。该队列在新CLI构件测试加入前启动，该模块随后独立全量10项通过，不把新用例冒充原队列已包含。SKIP含上游环境选择、POSIX执行模式、真实符号链接权限及SSH链接夹具能力；逐项记录保持。首轮沙箱Git夹具写config被拒，原失败`internal-tests.jsonl`保留；正常本机权限重验通过。未绕过产品Git保护。
- 根`go vet -tags mana_bundled ./...`通过。四目标完整普通分发：Windows24,752,554/Intel Mac24,492,401/Apple Silicon22,566,507/Linux24,202,071字节；Mac两个bundle也构建。Mac/Linux本批仅交叉构建，不请求重复实机验收。旧432项应用全量保持原快照，不称本批重跑。
- 发布计划/当前清单/README/验收入口更新；随包README清除Intel Mac全无实测及特殊条目仍待扩展的过时描述。Windows/macOS独立满足发布门槛，30MB包含原生库/说明/许可。公开更新渠道、正式身份、外部设备与多日使用仍缺，不宣布全面Mayoi性能或正式发布达标。没有提交、推送、Actions或付费模型请求。


# 2026-10-23 Windows恢复后续与Mac A/B回收

本批未导入新上游源码，修改仅在MANA自有agent保存实现及测试，固定Mayoi/MyGo/原生库/许可保持。不更改会话或配置JSON字段，不放宽源目录、其他会话和回滚保护。Mac A/B用户结果已纳入当前清单，不发起重测。

- Mac报告 `/private/var/folders/v9/djcvb6692pq81ndbdyzfvlt80000gn/T/mana-mac-scm.xW1WKOfP`：原/候选各6样本，3项保护及最终脚本PASS；精确原中位2047538.5ns、候选2145007ns，约+4.7602768%，范围重叠，无采用依据。普通源码保持原SCM实现。原始ns数组及选择记录在`.tools/windows-recovery-followup-20261023/mac-ab-results.json`，不与旧Mayoi测量混合。
- 新回归复现agent保存占用固定agents.json.tmp，覆盖并移走已有恢复文件。首次沙箱运行受重命名权限影响，正常本机权限再次运行明确证明原恢复文件消失；均保留原失败日志。修复为CreateTemp的私有文件、写入/关闭/重命名并只清理自有文件。新测试证明原恢复数据保持、配置保存成功且私有临时文件无遗留。不是对合法外部编辑的自动合并或完全并发事务。
- 新增真实子进程完整Acquire强制退出测试：活进程期间其他Acquire只转发；强制Kill/Wait后旧launch.json仍在，由内核锁允许新拥有者重建端点，原sessions.json字节和兄弟实例端点及实际转发保持。不宣称编辑器异常退出可恢复未保存正文或原终端。
- agent/instance模块15项顶层PASS/零SKIP/零FAIL；应用相关首轮9PASS/1SKIP，VT项因未提供MANA_TEST_GHOSTTY跳过，提供已校验库后独立PASS，合计10项唯一应用用例通过。原首次错误测试环境变量的记录保留。构件及实际CLI模块共13项顶层PASS/零SKIP/零FAIL；根go vet通过。未重跑完整应用432项或内部336项，旧全量保持原源码适用范围。
- 四目标完整构建：Windows24,754,090B，Intel Mac24,492,401B，Apple Silicon22,566,507B，Linux24,206,167B。Mac两个未签名bundle24,492,958/22,567,064B。Mac/Linux仅交叉构建。Windows普通原生smoke PASS，报告`build/recovery-release-stage-20261023/native-smoke-recovery-followup-20261023-143009.json`；冻结构建/native期间源码指纹保持，Windows程序SHA256 F703BF34B151794DE92678D2B81B99F308B30F54E2FA227179CF8BFBAA8B7CD7。
- 本地新ZIP `build/recovery-release-stage-20261023/MANA-Code-0.42.0-beta.1-windows-amd64-recovery.zip`，10,775,017B，36文件解压24,757,677B，SHA256 454BFDEB4E16AFBC1447326361CBBF8011B5FB10C67B5A66950AF69737BDEE6F。内容/同输入重建/故障拒绝与真实CLI回归通过；本轮native运行来自普通目录，不冒称新ZIP再次解压执行，上一包解压smoke保持原快照。
- 当前源码实际Windows签名更新/重启PASS，22.66秒。独立`build/self-update-real-1465600007`安装/状态，临时测试密钥和loopback下载，PID27864→32396、0.42.1，feed1次/下载1次；脏退出阻止、取消保留、保存后重启、锁在重启前释放、源/兄弟快照及分发散列、新进程正常退出/自有进程组归零均由原测试检查。未改用户安装或公开签名身份；程序化调用原生同按钮处理器，不冒充物理鼠标验收。
- README、当前清单、验收、Mac诊断及故障恢复文档已更新。所有原始结果保留在`.tools/windows-recovery-followup-20261023`，build与.tools保持Git忽略。无提交、推送、云Actions或付费模型请求；当前无需用户设备配合，公开渠道/正式身份/长时间使用仍为剩余门槛。

# 2026-10-23 设置/布局保存保护与冻结完整回归

本批继续Windows本地收尾，无发布/提交/推送/Actions。既有Mayoi/MyGo固定来源及MIT版权保持；无新上游源码导入、无新增依赖或持久化字段。原始证据保留`.tools/settings-release-recovery-20261023`。

- 先在正常本机权限复现7子场景：state.json语法合法但为数组/字符串或字段类型错误，ReadState拒绝而PersistState原仅json.Valid后覆盖；图形偏好保存也会覆盖损坏/类型错误的settings.json。两个顶层新测试首轮均失败，原始before.log保留。
- 在既有MANA PersistPrefs与PersistState适配增加checkExistingJSON，复用encoding/json和原加载目标类型，在写临时文件/发布内存之前拒绝无法加载的原文。错误包含路径和先修复提示；正常缺失/旧字段/默认配置语义保持。不替换解析器、不改变字段，也不承诺合法外部编辑合并或完整并发事务。设置可通过原Settings JSON修复；布局应备份、退出后修复再启动。
- settings完整19项PASS/零SKIP/零FAIL，含修复后正常保存；新增应用2项验证Apply保留当前设置/表单/原文并报告路径、退出拒绝覆盖错误类型布局，均PASS。不是仅测试辅助函数。
- 冻结当前cmd/internal/固定依赖/夹具/go.mod/go.sum后，列出精确434项顶层应用用例并执行全量，902.972秒，431PASS/3SKIP/零FAIL、exit0；完整已测集合与列出集合精确一致，开始/结束源码散列保持。后续native/更新/打包后再次核对源码仍一致。根go vet通过。未重跑内部模块336项，旧模块全量保留原快照范围。
- 原3SKIP是TestFileViewScreenshot、TestProjectRailNativeShowcase及TestSaveAsRejectsPhysicalMetadataAlias。截图首轮补验FileView PASS，Rail因该新进程未设置MANA_TEST_GHOSTTY再次SKIP；提供已校验库后同断言独立PASS。两张图片实际查看：编辑器文字/树、项目栏提醒/代码/终端分栏显示正常。首次读取未生成Rail图片的文件不存在错误保留，不是产品故障；不把headless渲染当物理交互或真实模型请求。真实symlink权限仍缺，不修改原全量SKIP为PASS。
- 四目标完整平铺分发Windows24,754,090B、Intel Mac24,492,401B、Apple Silicon22,566,507B、Linux24,206,167B；Mac两个未签名bundle24,492,958/22,567,064B，仅交叉构建。Windows普通原生smoke PASS，native-smoke-settings-recovery-20261023-145617.json，终端/提醒/自动diff/hunk/回滚/源与会话保护保持。程序SHA256 4FF49775967B94B9C92C2C306693905A3B400157EF2615610713AA7ABCFD63D8，构建及native期间源码保持。
- 新普通分发构件/CLI模块13项顶层PASS/零SKIP/零FAIL。ZIP `build/settings-recovery-stage-20261023/MANA-Code-0.42.0-beta.1-windows-amd64-settings-recovery.zip`，10,782,362B，36文件完整解压24,757,677B；SHA256 BBFE01F4E4AD730165AFB3C3985FBBBB479F3CEC425879AD33D3FB423992F4E7。内容/程序散列/同输入重建与错误输入拒绝检查通过。本轮native来自普通目录，未称新ZIP已再次解压启动；上一包解压测试保持原范围。
- 当前源码实际Windows签名更新与重启PASS，20.78秒，独立build/self-update-real-1517507758，PID15792→15272，0.42.1，feed1/下载1。脏退出阻止/取消保留/保存恢复、重启前锁释放、源/兄弟快照、完整安装散列与新进程正常退出/自有进程组归零由原测试验证。仅loopback临时测试密钥，不替换日常安装、不提供生产身份。
- 手动工作流的旧21MB门槛改为现行30,000,000B；workflow_dispatch保留，无push/pull_request触发。仅本地静态核对，不声称云任务已运行。新增release-readiness.md区分本机证据与公开托管、生产密钥、平台身份、上传后匿名校验和持续使用门槛；没有生成生产密钥或购买证书。
- README/验收/当前清单/恢复/更新与发布计划同步。Mac当前无需额外配合，先前SCM A/B无收益候选继续不采用；外部SSH、真实symlink、Apple Silicon/Linux运行、截图跨应用与多日真实项目仍保留设备/持续使用边界，不宣布全面Mayoi性能对齐或正式发布达标。

# 2026-10-23 Windows有界重复使用与解压交付验证

证据目录`.tools/windows-use-validation-20261023`。本轮仅新增MANA自有测试和PowerShell 7包验证脚本，没有修改运行时代码、会话格式、回滚范围、依赖或来源许可，没有导入新上游代码。非_test源码及资源与上批完整434项候选逐项散列/集合一致；不称所有源码（含新测试）未变化，也不声称重跑全量。

- changes生命周期新测试使用两个真实Git worktree，源目录预先有未提交私有修改。12轮启动/关闭共24监听器生命周期，24外部原子保存、480刷新请求，定期创建嵌套目录。最终版先等真实文件事件读回再发送请求，防止手动刷新掩盖自动监听故障；源正文/HEAD/index和两会话HEAD/index保持，写一会话时另一会话正文保持。所有监听器等待Done后重复Close/Request不复活读取。另一新测试关闭进行中的真实监听器，读取返回不发布迟到结果。
- 首轮新增测试把Git返回字节切片直接比较导致编译失败；修正为bytes.Equal后模块5项通过，原日志保留。初版请求先于等待事件，随后加强顺序，再补两会话自身HEAD/index断言，最终完整changes5项PASS/零SKIP/零FAIL，35.867秒。每版均保留日志，不把多轮合计当作同一次更长常驻或选择性能数字。不声称进程内存/句柄无泄漏。
- 复用三项应用测试，各五轮：TestNativeRailCloseDirtyCancelSaveAndOtherProjects、TestReopenClosedShortcutRestoresTextAndSharedDirtyColumn、TestClosingTerminalKeepsIndexAndParentScopeGuardUntilExit。3项唯一用例/15次执行全部PASS，无跳过；16.433秒，不说15项独立功能。根go vet通过。
- 新scripts/test-windows-package.ps1要求PowerShell 7，先核对独立期望ZIP SHA256，输出目录必须新建，再完整解压、核对SHA256SUMS全部成员/未列出文件/30MB预算/程序元数据。默认不执行，-Smoke才启动原生应用，ProcessStartInfo.ArgumentList保持路径参数，PSModulePath仅限子进程，超时仅清理自有进程树，不改系统策略/信任/PATH。脚本不是安装器、生产签名或公网下载验证。
- 四类负面路径实际拒绝：错误外部ZIP散列（未创建输出）、已有输出目录、包内散列错误、未列出的debug.log（后两项是小型人工ZIP，给定其正确外部散列验证成员检查，均在原生启动前拒绝）。本轮没有运行假程序。对应JSON记录与原始失败/输出目录保留。
- 固定原候选ZIP BBFE01F4E4AD730165AFB3C3985FBBBB479F3CEC425879AD33D3FB423992F4E7实际解压36文件、24,757,677B并逐项散列通过，真实原生smoke PASS。新目录build/windows-use-validated-package-20261023，报告native-smoke.json/validation.json；独立测试state不在应用目录，不更改日常安装。真实VT/BEL、自动diff、hunk/回滚/源保护保持。此结果补齐该特定ZIP的实际解压执行，旧批次未执行ZIP的描述保留其历史范围。
- 本轮不重新构建或运行完整434项/内部全量/实际更新测试；这些保留上一候选适用范围，运行时代码与资源保持。不声称Mac新运行、真实用户PATH修改、跨应用截图、外部SSH、正式发布身份或多日真实项目通过。没有模型请求、公开上传、提交、推送或云Actions。目前无需新增用户设备/渠道配合。

# 2026-10-23 Windows原生资源与退出清理观察

本轮新增MANA自有诊断工具scripts/test-windows-resources.ps1、scripts/report-windows-resources.ps1、scripts/native/resourcefixture/main.go，复用既有WindowsReadinessProbe.cs及MyGo真实PTY关闭测试；没有导入新Mayoi/MyGo源代码，没有修改编辑器运行时、依赖、会话格式或回滚范围。现有来源/许可证保留。非测试运行时1313文件散列与完整434项应用候选一致，实际解压程序SHA256 4FF49775967B94B9C92C2C306693905A3B400157EF2615610713AA7ABCFD63D8。

证据目录.tools/windows-resource-validation-20261023及build/windows-resources-atomic-20261023。完整队列预热60/负载900/静置180秒，实际1146.5298818秒，432原子保存、440真实CLI转发、552样本，写入重试0。开始/负载后MTA正文证明、正常exit0、Job自有进程归零及源/兄弟正文/HEAD/index、活动会话HEAD/index检查通过。子进程APPDATA/LOCALAPPDATA/state隔离，不改真实用户PATH/策略，不发模型请求。统计仅主进程，不含GPU分配、持续终端输出、全部CLI进程的合计内存。

private bytes负载首尾30秒窗口中位121.163776→130.306048MB，静置130.187264→131.035136MB；句柄静置首尾窗口941、线程89、GDI47/USER49。单逻辑核心CPU平均预热1.0422%、负载17.3677%、静置1.0279%。存在内存保留，不能据此排除泄漏或宣称长期稳定/Mayoi资源对齐；仍需更长相同负载与归属分析。完整表及复现步骤见docs/windows-resource-validation.md。

365.872秒试跑仅校准：SDK APPDATA隔离遗漏，不作为最终隔离长测；未擅自删除用户缓存。随后直接截断写入队列约241秒因Windows用户映射区域拒绝写入而中断，无完整summary，不记PASS、不认定映射来自MANA，清理后保护检查通过。两失败/试跑不与完整队列拼接。三版脚本快照单独保存。当前工具额外捕获替换时AccessDenied，此分支不冒充同一长测覆盖；实际锁控制先失败（初版仅IOException），修正后短暂锁3次重试成功、持续锁明确拒绝、原目标保持/临时文件清理。夹具已有父目录拒绝，源/兄弟文件/活动index三种人为变化实际拒绝，恢复后通过。汇总缺summary、保护未验证、自有进程残留三种输入拒绝。

复用TestCloseDuringDeferredPTYStartWaitsForRealProcessExit真实WindowsConPTY测试10次，10PASS/0SKIP/0FAIL，23.621秒，不说10种不同功能或终端内存曲线。Go夹具编译检查通过（无专属Go测试），root go vet -tags mana_bundled ./...通过。未重跑434项全量或重新构建平台包，旧结果保持原快照范围。文档更新后进行本地链接及diff检查；无提交/推送/Actions、公开上传、生产密钥或Mac新增运行。目前不需要额外用户设备操作。

# 2026-10-23 内存来源、较长资源队列与保存故障收尾

证据目录.tools/memory-origin-20261023。没有新上游导入，Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff/MyGo f58e5a0d8ba9和原MIT保留。原Mayoi takeText/history保留外部刷新撤销；本批MANA自有reload_text.go缩小整文buffer mutation，使历史共享未变块，history.go仍保留原一整步撤销/选区/共享视图/版本语义。独立控制显式两次GC仅用于存活堆归属：8文件432/864/8000/16000刷新，旧HeapAlloc4.176848/7.563728/63.391120/63.391232MB，候选0.924320/1.024304/2.568808/2.536904MB；两边各1000步撤销及关闭释放保持。纯buffer24样本显示局部修改受益，全部重写存在额外旧正文扫描/分配，1MiB中位旧1.591/候选2.503ms、B/op约1.094/2.142MB，不称全场景提速。

诊断tag只显式开启时本地写Go统计与heap，普通构建排除该文件，未开网络端点/强制GC/改变采样率。原实现诊断约1080秒因退出/无响应合并检查中断，不记通过；没有匹配宿主错误事件不等于无崩溃。共享候选2490.234秒、852保存/860转发/1181 OS与250 Go样本完成，但事后确认夹具State相对，应用cwd不同而实际为松散文件；此结果不算会话监听。fixture入口已Abs，资源工具拒绝相对字段且开始/结束要求Active resource fixture标题；先前19分钟队列State本来绝对、标题存在，保持原范围。

正确会话首次诊断尝试UIA初始20秒超时未进入负载，保护检查通过，失败保留。普通同场景控制128.630秒完成；旧Go驱动停止后独立诊断复核初始通过，再按固定时长运行。普通队列build/memory-bound-final-long-20261023：2167.7175876秒、695保存/703转发/1019样本，private中位124.719104/131.268608/132.366336MB（warm/work/settle），负载首尾窗125.216768→131.940352MB，静置132.202496→132.829184MB，句柄977→967、线程90→89。CPU单核心平均0.6833/16.1204/0.5620%。诊断队列build/memory-bound-profile-retry-20261023：1590.2640352秒、414保存/422转发/741 OS与160 Go样本、NumForcedGC0；private静置133.038080→133.300224MB，Go HeapAlloc静置首尾10.425088→7.908328MB、GC782→804。两组正文/会话标题、exit0、Job归零及源/兄弟正文/HEAD/index和活动HEAD/index保持。各队列分开，CPU不是AB速度结论，静置仍有保留，不称多日/终端输出/GPU/零泄漏。

首全量434项430PASS/1FAIL/3SKIP，960.566秒，settings.json rename AccessDenied；新4读取者/200原子保存用例修复前第0次同样失败。Settings.edited改用现有vfs.ReadFile协调，settings20PASS/vfs14PASS/2SKIP（SSH/真实链接条件），并发用例及原失败应用用例各五次通过。修复后Go驱动无结束记录，确认自有PID/父命令后停止，原数据不拼接通过，末尾用例独立通过。首次直接执行同源测试程序完整结束仍430PASS/1FAIL/3SKIP：另存后external.txt再保存rename拒绝。新增真实Windows读锁控制在旧代码复现短暂锁立即失败；不推断实际外部持有者。

本地WriteSave现仅对Windows rename AccessDenied/SharingViolation追加5次有限等待合计300ms，每次重做原ValidatePath/expectedPath/正文SHA；remote与其他平台不加重试，不放宽外部锁，不改变回滚/会话格式。编辑器完整62PASS/零SKIP/FAIL；新增等待期间junction改指另一会话且相同正文的用例与另2项各三轮通过。两个原失败应用用例各五轮通过。最终重新冻结并编译独立测试可执行文件，直接执行434项精确集合：431PASS/0FAIL/3SKIP、exit0，冻结1250文件散列保持。原3SKIP为两按需截图及真实file symlink权限项；两截图在最后保存补丁之前的文本共享/设置协调源码另通过并实际查看，不改写最新SKIP。没有把多次失败/补测合为一次无失败历史。

最终标准root vet通过，四目标普通构建及build/memory-save-retry-native-20261023/native-smoke.json真实Windows原生通过，VT/BEL/自动diff/hunk/撤销/源与会话保护保持。Windows程序SHA EAEAEFDCAA8D90A2E80D66035DE9E0E4BB7C3AF32657DDFBE23C46DC366F4FEC；完整平铺Windows24756650、IntelMac24496497、arm64Mac22566507、Linux24206167B，均含原生库/资源/许可证。Mac/Linux只构建；较长资源二进制C9AA686A31FF7865BF2FEBD7750E2A85010558991E31A997EC66815770CC87A0与诊断57BC365020B8809B3D5CA9C1DBF02F8E0F271FC7DDC2732B2F319EFAC4A769E2在最后保存重试之前，不冒充当前最新长测。未重跑实际更新E2E/新ZIP/新Mac实机或多日使用。

工具本身控制：相对状态错误保留、绝对字段与会话标题拒绝防护新增；退出原因分类/日志保留用独立自有强制退出(-1)验证，源/兄弟保持。人工汇总输入/占位heap仅检验报告控制，明确不算原生证据。首次错误模块测试命令、离线缺库/许可证DNS失败均保留，改用正确路径/已验证缓存后完成，不更换依赖。README/验收/当前清单/恢复/来源及发布门槛同步。本轮无提交、推送、Actions、付费请求或公开发布，目前无需用户新增Mac操作。

## 2026-10-23 持续终端输出、会话循环及静置内存

新增MANA专用诊断场景与console输出器，调用实际launchWithResult、Ghostty/ConPTY面板、原会话关闭/选择入口。开关只作用于本进程，后代继承被清除；阶段保留未强制GC的heap/goroutine。固定2MiB scrollback与1000步撤销预算不变，源/兄弟内容和HEAD/index及活动HEAD/index独立复核，另增加只读check-pristine验证活动正文仍与夹具初始兄弟快照一致。其专门控制接受原文、拒绝活动修改、恢复后再次通过。

完整基线build/terminal-resource-long-20261023：1931.4371302秒、60循环、592300行、956 OS/194 Go样本，强制GC0、正常退出/job0、正文与保护通过。输出阶段private中位187.58MB，关闭后同工作区静置中位132.83MB；末静置135.51→128.62MB，goroutine15，句柄首/尾932→933，GDI47。约380秒profile差分主要新增ui.Shape/terminal.shapeRun约19MB，关闭自然GC后不再主导。不是零泄漏或精确native归因，末静置活动会话已关闭，与预热不是完全相同界面。

无窗口独立terminalmemory控制十轮各10秒、静置120秒通过，关闭后应用goroutine为1；自然private57.237504MB、两次显式GC55.500800MB、FreeOSMemory53.714944MB。控制强制计数0/2/3，不混入原生自然队列；低采样堆pprof权重不能当精确对象大小。

在固定MyGo复现关闭无下一帧的输入对象保留；MANA测试旧实现真实失败。复用原view.release在Close锁内同步释放，viewOf发布使用同锁，无额外UI帧依赖。隔离overlay与原实际退出保护用例各10次通过，落地完整terminal包count5通过。未改会话/回滚范围或数据格式，版权/MIT保持。基线原始terminal.go/view.go留存并与冻结散列一致，其32.2分钟不冒充新补丁运行。

修正后较长资源阶段完成但即时job计数不为0，原build/terminal-resource-release-20261023保持未通过退出门槛，未制造完整summary。驱动改为最多20秒记录真正归零；独立控制自然退出接受、持续子进程拒绝（控制期限2秒）。同一修正程序build/terminal-resource-release-quit-observed-20261023完整211.3423076秒/40循环/59300行、103 OS/22 Go样本、forcedGC0、保护与正常退出通过；job首个14.458ms观测有Git/conhost，131.7462ms自然归零。没有调用强制清理换取PASS。首次GUI输出器超时与3轮试跑Go cycles漏样本的分析拒绝也保留，不升级为完整结果。

最终应用完整434项精确集合431PASS/0FAIL/3SKIP，895.0420707秒，exit0；1255项应用相关Go/模块/输出器输入保持，漏项/重名0。SKIP为两按需截图和真实file symlink权限，本补丁未补验。普通Windows完整分发程序5AFAC2B5F9CE08B396A63242BDE5FA8451F41167EF2D2078DF9B102D908575E2原生smoke通过；root普通/诊断vet及四目标构建通过，首次完整目录字节Windows24757162/Intel24496497/arm6422566507/Linux24206167，含库资源许可证；新Mac/Linux仅构建，未重跑更新E2E/便携ZIP。

README、验收、当前清单、发布门槛、UPSTREAM与vendor补丁记录同步。详细工具/样本/指纹见.tools/terminal-resource-20261023及docs/windows-terminal-resources.md。没有产品仓库提交/推送、Actions、外部发布或模型请求，本轮无需用户追加Mac操作。

## 2026-10-23 GPU/恢复收尾

完整Windows诊断队列17.195分钟、296100行输出/60循环/8局部原生恢复、472 OS-GPU与104 Go样本、强制GC0通过；实际正常退出、job自然归零与GPU本PID实例消失，源/兄弟/活动内容及HEAD/index保持。普通程序重建逐字相同且原生smoke再通过。相关7项各三轮、普通/诊断root vet、Linux诊断交叉构建通过；默认沙箱rename权限失败及两次诊断试跑失败独立保留。19项合成工具控制及392.290秒真实无睡眠反向队列正确拒绝假阳性；不是实际休眠PASS。1274项输入保持。完整数据、程序散列、局部composition/power与真实S0区别见[GPU/休眠说明](windows-gpu-resume.md)。本批不重跑应用434项全量、不升级旧Mac实机范围，不推送GitHub。首发收尾顺序见[首个可用版本](first-usable-release.md)。

## 2026-10-24 Windows实际S0回报核验

用户检查包runs/20261024-012649-7eec78完整报告已只读核验：真实Kernel-Power506→507、同BootId/ScenarioInstanceIdV2、SleepEntered=true，JST01:27:56.047→01:28:54.975（58.928秒）。392.163秒/30会话循环/148100行输出/136 OS-GPU样本，源/兄弟/活动正文与HEAD/index保护、正常退出与job129.9571ms自然归零、GPU本PID实例消失通过。原文件散列留在.tools/sleep-real-20261024；未修改原始报告。无模拟power注入；S0单次通过不代表DRIPS驻留（实际为0）、S3、多日或物理显卡reset。未额外注入睡醒后文件变更，自动diff范围不扩大。详见[专项记录](windows-gpu-resume.md)。本批只更新验收文档，无代码/依赖变化、无需重复Go全量，无提交/推送/Actions。

## 2026-10-24本地未签名候选交付

按用户选择准备本地便携包，公开托管/生产feed延期。最终ZIP10790959B、36文件/解压24762213B，SHA99ef773c9e408517a3bc0c2749b902c80fdb262a0ccd9e508bec334575d7bde1；普通程序仍5AFAC2B5F9CE08B396A63242BDE5FA8451F41167EF2D2078DF9B102D908575E2。最终ZIP实际解压原生smoke、最终CLI10项、构件3顶层/8子用例、根vet及Linux普通构建通过。更新E2E仅私有overlay改资源路径，最终同源码本机临时密钥/真实重启保护通过，不称普通ZIP公网更新已配置。528源码副本/663.730秒/132保存/140转发/297资源样本完整保护与退出/GPU实例消失通过，另六goto及首次诊断单次main.go单列。工具2项通过；原434应用全量保持原代码/原SKIP范围，本轮未重跑。

额外活动源码核对的初始种子比较因正常Git CRLF转换失败，改用创建负载前的PeerBefore原字节快照后528份全一致；原MANA源散列、隔离源/兄弟和活动HEAD/index保持。仅八个指定文件变化，无未跟踪文件。静置保留、多日与外部/其他设备验证仍开放，不拼接原队列为更长测试。具体产物/失败/边界见[本地候选](windows-local-candidate.md)；本批无提交/推送或云/模型请求。

## 2026-10-24集中入库前干净源码验证

本批从Git暂存树210b6ad7cfc983c3f7b414be86b8364b034db8b6导出独立源码，不含.tools/build/会话/日志；使用声明的模块缓存和已校验Ghostty库，普通构建与本地已验收程序SHA5AFAC2B5F9CE08B396A63242BDE5FA8451F41167EF2D2078DF9B102D908575E2逐字相同。完整根模块788顶层用例772PASS/16SKIP/0FAIL、1049.299秒/exit0，run与完成集合相等且无重名；应用434项431PASS/3SKIP。跳过按原能力/显式SSH环境保留，本机真实loopback SSH工作区用例通过，不外推外部主机。

普通/诊断root vet、独立SDK终端3项零跳过通过。随后仅整理文档/一个linediff测试EOF空行，该包6项再通过；新增开发文档与基线快照，未改变产品逻辑。上游性能夹具原CRLF/hash保持59f17e66cb50f3f8bf804374cd757c3d78fcf5b70b1ca122aaa62025e09a5325；专用whitespace=cr-at-eol属性允许原行尾，不改原输入或降低应用检查。原始日志/归档只保留.tools/milestone-20261024。本次按用户明确授权集中推送main，Actions仅手动触发，无构件/状态/密钥/原始日志入库，不发付费请求。产品与开发入口见development-baseline-20261024.md及development.md。
