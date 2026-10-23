# 固定 Mayoi 性能对照：本地阶段

这是分项测量记录，完整性能基线尚未完成。

## 当前源码全入口重测：252 个有效样本（2026-10-21）

当前review_follow.go为8E37095D…，包含提醒显式确认与评论副本优化。425项完整回归结束后，另在final-performance-20261021完成全部16顶层入口/21展开场景；核心72、编辑器108、SCM/项目栏72样本，每产品每场景六个，200ms/count3、Mayoi/MANA/MANA/Mayoi顺序。所有批次exit0、精确用例数、无FAIL/SKIP/清理失败、双边源码前后保持，编辑/SCM快照相同、共享核心一致，完整应用已测1545项也前后保持；complete.json与同一session终态exit0均取得。原始日志与旧252样本独立，不用新数据改写历史结果。

下面为本批耗时中位数相对固定Mayoi的变化，负数表示本批MANA中位数较低。保留全部六样本与范围；这些数值没有统计等价检验，也不代表GUI/GPU、物理输入或其他平台运行性能。

| 场景 | 耗时中位数变化 |
| --- | ---: |
| RelexTyping | -18.25% |
| LinesLargeFewEdits | +1.55% |
| Fuzzy100k/w | -4.06% |
| Fuzzy100k/widg | -6.18% |
| Fuzzy100k/compidx | -6.98% |
| Fuzzy100k/mod12widget | +3.88% |
| IdleFrame | -21.41% |
| IdleFrameTabs/1 | -14.64% |
| IdleFrameTabs/10 | -10.28% |
| IdleFrameTabs/30 | -0.46% |
| ScrollFrame | -15.27% |
| TypeFrame | -21.54% |
| WrapScrollFrame | -21.69% |
| WrapTypeFrame | -14.61% |
| ProjectSwitch | -20.05% |
| RailFrame | -59.50% |
| ScmIdleFrame | -7.07% |
| ScmScrollFrame | -28.06% |
| ScmStatusFrame | +11.22% |
| ReviewScrollFrame | -37.85% |
| ReviewLayout | -10.88% |

ScmStatusFrame为0.677298→0.753263 ms，分配120044→53682.5 B/op；较少分配不能抵消时间差异，独立CPU profile正在分析。ReviewLayout为0.817002→0.7281485 ms，分配117127→120626 B/op，仍有约3%分配差距；同原夹具2000文件/1999差异/200评论，当前视口实际加载可定位1条。此组200ms自适应迭代与此前18个200x和12个移动诊断样本分开，不合并比较或将200条总数据描述为全部已加载。完整性能门槛继续未完成。

后续current-status-frame-profile已完成双方独立10秒计时CPU采样，exit0、生产及参考源码保持；不计入252样本。profile包含夹具/后台IO及Windows syscall样本，不能把总样本中的SyscallN/cgocall归为帧内计算或直接作产品耗时比例。单独查看Status.Equal路径，参考约0.37秒、MANA约0.81秒（最终迭代17160/16387），MANA的projectSCMStatus及retainSCMStatus分别约0.41/0.43秒；这与源码两次比较相符，但不说明已解释全部11.22%差距。

在scm-single-comparison忽略目录准备单次比较候选：worker返回保留的不可变status与行投影；发布基准指针仍相同才复用，否则保留原对新鲜snapshot的比较。基准适配只跟随同一生产API/发布方式改变，原2000文件夹具、fresh copy、statusRead及实际帧保持，不采用只对共享slice生效的基准捷径。旧实现/候选同五项回归与根vet均通过，含新增真实Git后台回调前替换current status的等值/不同值两个场景、旧缓存/历史/迟到仓库保护与index不变。独立ABBA12样本正在运行，尚未接入正式源码，不据profile先宣称提速。

该12样本已全部完成：四批各3、每实现6、exit0、精确计数、无FAIL/SKIP/清理错误、正式及候选/基准/overlay指纹保持。旧/候选耗时中位735578→754681 ns（+2.60%），范围697063–870904 / 733690–773978 ns；分配中位40603.5→64948.5 B/op、709.5→880 allocs/op。范围重叠，帧测量亦包含现有后台活动；不能据此断言微小结构改动造成全部差异，但没有证据支持接入。候选及新增回归均留在忽略目录，正式三文件和测试集合不变，当前425项完整回归/252样本/原生分发仍对应同一正式实现。未为未采用候选重构建、推送或重复全量测试。

## 当前分发的原生对照：UIA 超时诊断（2026-10-21）

当前425项完整应用回归结束且进程退出后，current-review-native-performance以当前FBF69691… Windows程序和原固定Mayoi启动12次顺序协议，实际在样本1停止。样本0 Mayoi通过文本/几何/指纹/正常退出，窗口5969.1482 ms、UIA文本13827.1931 ms；样本1 MANA窗口424.9374 ms，但独立UIA探针20秒超时，文本观察无结果。两产品均正常exit0、Job无残留。该批不完整，仅1个有效样本，不能形成对照或性能通过结论；慢样本、失败样本及原始日志均保留。

另在current-review-uia-diagnostic为同一只读探针增加各API前的步骤日志，单次MANA诊断成功读到原文档标记，FindAll约10.25秒、文本观察11441.7473 ms。该运行受到日志插桩影响，性能有效样本数为0；没有据单次诊断宣布缺陷已解决、归因产品或环境。原产品/探针和超时/文本断言均未修改。随后在current-review-native-performance-v2新目录按原未插桩协议运行完整批次，旧失败记录不覆盖、不与后续样本合并；当前尚无该批终态。

第二批已取得失败终态：样本0–8共9个有效（Mayoi5、MANA4），样本9 MANA窗口104.8539 ms后UIA探针超时。全部自有产品正常exit0、Job无残留；未形成12次完整对照，停止重复原协议，不计算可替代完整批次的性能结论。该批有效慢样本也全部保留。

后续核对微软[UI Automation线程指南](https://learn.microsoft.com/en-us/windows/win32/winauto/uiauto-threading)：这类查询应在无窗口MTA客户端线程执行。既有独立控制台探针Main标为STA；在current-review-uia-mta只改为MTA及探针版本标识，两产品共用相同新探针，保留15秒内部期限、20秒进程等待、真实文档标记、几何、顺序及清理。产品源码/二进制不改。此为明确的测量端假设验证，不先行宣布根因已确立或编辑器提速；新的12样本批次进行中，所有旧批次独立保留。

MTA批次现亦失败：样本0–3有效（两产品各2），样本4 Mayoi窗口84.6951 ms后同样UIA探针超时；程序正常exit0、Job清空。MTA未解决超时，当前证据不支持将其称为根因修复，也不能将两产品均发生过的查询超时单独归因MANA。三批均未达完整12样本要求，分别保留，不拼接有效项、不放宽文本/超时、不再次整批重试。当前分发的原生性能证明仍缺失，旧完整批次只证明其历史源码。

## 直接只读定位判断的副本优化（2026-10-21）

第二候选保留原Follow循环，用相同Relocate纯函数读取将得到的位置/Outdated；仅在原同步预算内、无相关脏快照时判断。全部锚点未变化就不建立随后会丢弃的副本；任何一条变化仍深复制全部评论并执行原Follow循环，所有后台路径亦保留深复制、预算和model/generation发布检查。原实现与候选同19项回归及vet通过；接入后实际19项、根vet通过，接入SHA8E37095D…，分发/原生范围另记。

原场景的独立三方18样本（固定200x/count3、对称顺序、各产品六个）有效：Mayoi/当前MANA/候选中位耗时0.813/0.748/0.740 ms，中位B/op117,183.5/164,031.5/120,637.5，allocs1881/1847/1247。候选相对当前分配-26.45%、耗时中位-1.16%，时间范围0.723–0.760 / 当前0.734–0.826 ms重叠；未做统计等价检验，不把小幅中位差称为显著提速。相对Mayoi仍有约3%的B/op差值，不据此宣布全部性能达标。

额外移动场景保留2000文件/1999差异/200评论，不改原基准，两个MANA用同一附加函数。计时外选择实际已加载且可定位的末条评论，计时内每次把其提示坐标置为过期值，并要求完成重定位和可见首卡片。诊断明确视口中实际加载可定位的是1/200条（index0）；不把200条数据当作200条已加载定位工作。ABBA四批12样本有效：中位耗时0.769/0.752 ms、范围0.737–0.796 / 0.735–0.794 ms重叠，分配均约165 KB/op；候选1848 allocs/op对当前1847。该场景保持变化时原有副本成本，不宣称同样节省分配。

最初直接选择最后一条数据的诊断在正式实现上失败，原文件显示Waiting for viewport、0行、无有效性能样本；原失败源/日志保留review-changed-anchor-check。修订后样本保留review-changed-loaded-check，原场景第二候选在review-unchanged-direct，首候选在review-unchanged-anchors。各有效批均exit0、精确样本、无FAIL/SKIP/清理失败，生产/候选/基准/依赖清单前后保持。三组不混合；无原生延迟、GPU或完整平台性能结论。

## 锚点不变时避免废弃副本：首候选未接入（2026-10-21）

当前正式review_follow.go仍为30061448…，完整424项应用回归423PASS/1权限SKIP/0FAIL。隔离候选先在有预算的同步路径用评论值副本调用原Follow，全部锚点未变则避免之后会被丢弃的深复制；任何一条移动/失效以及所有后台路径仍深复制全部评论。新增混合稳定/移动/失效场景的旧快照与切片独立性检查；正式实现和候选同19项测试及vet通过。

固定200x/count3、Mayoi/当前MANA/候选/候选/当前MANA/Mayoi顺序18样本全部有效，每产品六个。原2000文件/1999差异/200评论及完成/可见卡片断言保持，两个MANA共用新增测试与相同等待逻辑；每批exit0、精确样本、无FAIL/SKIP/清理失败和完整测量清单前后保持。Mayoi/当前MANA/候选中位耗时0.807/0.785/0.826 ms，分配117,181.5/164,039.5/121,979 B/op，allocs1881/1847/1269.5。候选分配约少25.6%，但耗时中位数相对当前+5.25%、相对Mayoi+2.39%，范围重叠，不能只凭分配减少宣称整体更快。

该候选暂不接入，原始日志/清单留在review-unchanged-anchors。另备直接复用原Relocate只读函数、不复制临时整份评论的独立候选review-unchanged-direct，仍保留原Follow循环、变化时完整深复制和所有预算/过期保护；同19项回归及vet通过，性能另测，尚无收益结论。两组结果不合并或互相替代；当前产品代码、Windows原生包和Intel验证包未变化。

## 仅保留模型引用的候选与接入（2026-10-21）

后续窄候选保留原来源map分配方式，只把reviewSource.file改为不可变model.Files[i]引用。没有取消克隆、减少同路径版本、修改定位算法/预算或放宽旧模型和generation保护。候选及实际各18顶层/26含子测试及标准vet通过，接入源SHA30061448…；四架构分发和新Windows原生通过，范围见本地验证。

固定200x/count3、当前MANA/候选/候选/当前MANA四批12有效样本，每版本六个，原2000文件/1999差异/200评论和完成断言保留。每批exit0、精确样本、无FAIL/SKIP/清理失败，全部测量清单前后保持。中位B/op199,024→164,044.5（-17.58%）；中位耗时0.807→0.780 ms（-3.39%），范围0.774–0.877 / 0.749–1.003 ms重叠。原始日志在review-source-pointer；无新Mayoi运行样本，不把不同队列拼成三方结果，不声明完整性能通过。

## 来源引用候选（2026-10-21，未接入）

当前A9354CAF源码通过419项完整回归后，独立1000次ReviewLayout profile确认完成调度已减少开销，剩余ensureReviewAnchors仍有模型描述复制和评论克隆分配。该profile包含计时外夹具，不作为每次操作或常驻内存数字。候选改为引用不可变model.Files中的文件，并按评论数预分配来源map；评论克隆、全部同路径版本、脏缓冲快照和过期发布保护保持。候选18顶层/26含子测试及overlay vet通过，正式源码未变。

三方固定200x/count3、Mayoi/当前MANA/候选/候选/当前MANA/Mayoi顺序18个有效样本，各产品六个。源码、候选、基准和参考清单保持；每批exit0、精确样本、无FAIL/SKIP/清理失败。Mayoi/当前MANA/候选耗时中位数0.849/0.794/0.766 ms，分配117,149/196,054/153,392 B/op；候选相对当前分配约减少21.8%，耗时范围重叠，无统计等价结论。证据保留于本地review-source-reference。

该候选同时改变了文件表示和map预分配，不能把结果归因于引用一项。按评论总数预分配会在同一文件很多评论时浪费map空间，故不接入；另备保留原map分配方式的窄候选，随后测试、测量及接入见上节。419项回归和此前Intel测试包对应A9354CAF快照，不用于新候选或新源码全量证明。

## 有预算的同布局评论定位（2026-10-21）

复用固定Mayoi review.go noteRows在布局内对已加载内容调用Follow的调度：小工作量在当前布局完成；按每个评论累计最多256评论、4096源/片段行和64KiB字节，重复路径也重复计费。相关dirty snapshot和超预算输入继续原后台worker，model/generation迟到发布检查保持，既有定位算法未替换。新测试验证同布局完成、layer/old side、outdated及各预算回退/迟到保护；候选与实际各18顶层/26含子回归通过，根标准vet通过。

测量时另修正MANA基准等待：原pump即使已完成也会补绘一帧。旧/新MANA均使用相同的条件等待，待定任务仍必须完成锚点发布；末尾真实评论断言保留。旧报告不删除，但不将额外测试帧成本解释成产品优化。三方固定200x/count3、顺序Mayoi/旧MANA/候选/候选/旧MANA/Mayoi，共18有效样本，每产品六个；所有批次exit0、精确样本、无FAIL/SKIP/清理失败及源码/输入/基准/参考指纹保持，原始数据在review-inline-budget。

| 指标 | Mayoi | 旧MANA（相同等待修正） | 同布局候选 |
| --- | ---: | ---: | ---: |
| 中位耗时 ms | 0.891 | 3.617 | 0.837 |
| 耗时范围 ms | 0.863–0.906 | 3.555–3.744 | 0.802–1.067 |
| 中位B/op | 117,179.5 | 277,791 | 196,043.5 |
| 中位allocs/op | 1,881 | 3,216 | 1,847 |

候选耗时中位数相对旧MANA-76.85%、相对Mayoi-6.02%；B/op仍比Mayoi高约67%，新样本不证明全部性能等价。当前只覆盖此固定200评论布局工作量的headless构建，不证明GPU、实际按键或远端响应；其他入口保留各自冻结证据。没有统计等价检验，不以单项中位数宣布完整门槛通过。

实际接入源SHA A9354CAF…，新增预算/发布回归和基准等待修正；此前旧源码及原生分发保留。新三平台分发、Windows原生及全应用回归范围另见验证记录，不自动沿用旧417项或252样本为新源码全量证明。

## 评论定位索引优化已接入（2026-10-21）

下述候选后续完成同MANA UI的固定200x/count3、四批ABBA对照：12有效样本，每版本六个，所有批次exit0、精确样本、无FAIL/SKIP/清理失败，生产/候选及测量源码指纹保持。分配中位数1,050,270.5→309,850 B/op（-70.50%），allocs5638→3821；耗时4.555→4.468 ms（-1.93%），原实现范围4.400–4.894 ms、候选4.074–5.012 ms，不能据此断言显著提速。原始样本保留于review-anchor-candidate/comparison-summary.json；该固定次数自产品比较不是新的Mayoi比较，完整性能仍未通过。

实际接入字节与候选相同，review_follow.go SHA `7F577E55F4810971EACBD37923B7C45388BAA79714905CE38EFB03AE55D42838`，与252样本冻结清单比较仅这一源码文件变化。实际16顶层/18含子测试零失败/跳过、标准vet通过，新三平台构建与Windows实际分发原生smoke通过；Windows程序SHA `24D170CD4CB525C7115CBCB7F2C28CF14831DD1E2FC893A993FA82E3403AE7AE`。完整目录Windows19,762,187 B、macOS17,982,717 B、Linux19,354,042 B；macOS/Linux仅交叉构建。新分发单独保存在build/review-anchor-stage，旧分发及性能样本未覆盖。原生完整性能、真实输入/GPU和其他平台实机仍须验证。

## 评论定位 profile 与候选阶段（2026-10-21）

完整入口对照之后，独立运行同一ReviewLayout夹具1000次采集profile，生产源码保持74039051…，过程exit0、精确一个1000迭代样本、无FAIL/SKIP。该诊断包括计时外夹具/预热/清理，不混入ABBA比较。总alloc_space约1190 MB，ensureReviewAnchors的sources追加行累计约774 MB；只能定位累计分配，不能当作每帧或进程常驻内存，也不以CPU profile的cgocall占比推断这条Go语句主导CPU。

已准备仅索引有评论路径的隔离候选，所有版本和原顺序保留，原Clone/Follow、dirty snapshot及异步旧结果保护保持；不改生产，不用新缓存或减少评论来绕过问题。现有16顶层/2子测试及评论核心、根overlay vet通过。随后同MANA UI的固定200x ABBA对照单独运行；没有结果前不宣布收益，也不把本轮当作新的Mayoi跨产品比较。原始证据分别位于review-anchor-profile和review-anchor-candidate。

## 索引优化前的 SCM、评论与项目栏（2026-10-21）

本地scm-rail-baseline-20261021完成四批ABBA，200ms/count3，六场景共72有效样本，每产品每场景六个。每批exit0、18个精确样本，无FAIL/SKIP/清理失败；参考及MANA完整测量源码清单保持，且与前一编辑帧队列相同。使用原2000文件/1999实际差异、200评论和12项目/8文件夹具。参考只沿用已记录的计时外清理钩子；MANA ReviewLayout计时内等待实际异步锚点发布，并在末尾检查真实评论，未将暂时空卡片当作完成。

| 场景 | Mayoi中位数 ms | MANA中位数 ms | MANA相对变化 |
| --- | ---: | ---: | ---: |
| 12项目栏空闲 | 0.440 | 0.181 | -58.85% |
| SCM空闲 | 0.750 | 0.651 | -13.27% |
| SCM滚动 | 5.152 | 2.899 | -43.73% |
| SCM相同状态刷新 | 0.776 | 0.788 | +1.50% |
| 200评论滚动 | 6.399 | 3.054 | -52.28% |
| 200评论重新布局 | 1.141 | 4.420 | +287.38% |

评论重新布局MANA约1.05 MB/op，参考约117 KB/op，是当前明确需要继续处理的差距。异步完成路径及UI结构不同，数字是实际适配工作负载的诊断，不是同一实现的因果结论；无统计等价检验，不以较快场景抵消较慢场景。原始范围和分配见队列summary.json。

合并核心/编辑/SCM三组后，固定16个顶层Benchmark全部有有效测量，展开21场景、252样本；本地performance-coverage-current记录集合、组汇总SHA和相同源码核对。此覆盖结论对应review_follow.go `74039051F5025F0D41F265DA9A3AEED4FBEC9659B77086CF979854B9DBB812AD`，不把后续候选自动视为同批通过。入口全测并不意味着全部功能、GPU/真实输入、远端延迟或macOS实机已完成。

## 当前编辑帧与项目切换（2026-10-21）

`editor-baseline-20261021-fixture` 对当前底栏/窗口源码和固定Mayoi做九场景四批ABBA重测，200ms/count3，共108有效样本，每产品每场景六样本。Go参数、原始参考生命周期清理保持；所有批次exit0、精确样本数、无FAIL/SKIP/清理失败，生产/测试/夹具/参考源码前后指纹均保持。新测试数据与参考原文件SHA一致；历史批次保留，不混并。未为本轮修改生产代码。

| 场景 | Mayoi中位数 ms | MANA中位数 ms | MANA相对变化 |
| --- | ---: | ---: | ---: |
| 大文件空闲 | 0.806 | 0.627 | -22.21% |
| 1标签空闲 | 0.477 | 0.413 | -13.28% |
| 10标签空闲 | 0.598 | 0.571 | -4.58% |
| 30标签空闲 | 0.795 | 0.799 | +0.62% |
| 大文件滚动 | 3.487 | 3.046 | -12.63% |
| 大文件输入 | 3.876 | 3.312 | -14.55% |
| 折行滚动 | 3.634 | 2.863 | -21.24% |
| 折行输入 | 4.185 | 3.776 | -9.77% |
| 项目切换 | 3.582 | 3.113 | -13.09% |

这是headless帧构建，实际nativeFrame而非旧容器，双方1200×760测试窗口，编辑视口仍有952×638/952×639及边距、附加控件和异步调度差异。完整范围/分配保留于summary.json；没有统计等价检验，30标签正差值不被其他行抵消，也不将旧大差值或当前较小差值归因为某次修正。不能据此证明实际按键、GPU或全部性能。

## 固定输入的核心算法对照（2026-10-21）

高亮基准原相对路径在包迁移后失效，读取错误又被忽略；不把这种空输入运行当作有效性能。现在高亮与编辑帧共同读取受版本控制的 `testdata/mayoi/editor.go.txt`，缺失或SHA不符立即失败。该文件为固定上游原件26633字节，MIT许可保留，未加入产品构建；高亮仍按原算法重复十次，实际7481 split行。

本地 `current-core-performance` 保留完整输入/源码指纹、原始日志、精确枚举与汇总。Go1.27.2、Windows amd64、5800H、GOMAXPROCS16，四个顺序批次Mayoi/MANA/MANA/Mayoi，各200ms/count3，共72有效样本，每产品每场景六样本；所有批次exit0、无FAIL/SKIP且指纹保持。相关三个包测试及根标准vet通过。

| 场景 | Mayoi中位数 ms | MANA中位数 ms | MANA相对变化 |
| --- | ---: | ---: | ---: |
| 高亮中间输入后重算 | 2.055 | 2.058 | +0.14% |
| 100k行少量编辑diff | 0.543 | 0.557 | +2.52% |
| 100k文件模糊查询 w | 2.150 | 1.941 | -9.74% |
| 同上 widg | 2.530 | 2.374 | -6.18% |
| 同上 compidx | 3.494 | 3.269 | -6.43% |
| 同上 mod12widget | 1.895 | 1.869 | -1.38% |

完整范围、B/op及allocs/op见summary.json。例如高亮参考1.809–2.227 ms、MANA1.565–2.289 ms；行diff参考0.520–0.651 ms、MANA0.514–0.594 ms。未做统计等价检验；范围重叠不证明没有退化，也不将四个较快查询抵消其他项。本批不覆盖GPU、实际按键、终端、SSH往返或UI帧；完整性能门槛继续为未通过。

基线入口覆盖另见[性能基线覆盖核对](performance-baseline-coverage.md)：已从固定快照枚举16个顶层Benchmark入口，并定位现有对应项。该清单明确普通编辑帧不能替代rail、SCM/review和三个核心算法，也没有新增性能通过声明。

## 窗口几何对齐后的当前分发（2026-10-21）

实际Windows程序已更新为 `CF482AF8E3E81F0B1732F008162784E5EDDC93ACE6C9AF96469C6F1F4FC89CCF`，新窗默认1280×820、下限640×420，与固定Mayoi的这组窗口参数一致；有效已保存几何优先，过小旧几何受最小尺寸约束。完整分发Windows19,761,303字节、macOS17,982,345字节、Linux19,353,670字节，后两平台仅交叉构建。旧988B/A530/D908程序的性能数据仍只覆盖其冻结版本。

新的原生协议在窗口检测时间记录后、UIA探针启动前，以只读Win32调用记录真实外框/客户区/DPI，要求1280×820/DPI96；文档确认后仍统一1280×860客户区采资源。没有将同步WM_GETMINMAXINFO消息插入启动计时；尺寸下限由独立原生诊断验证。外观、品牌及额外产品UI仍是各自实现，不声称像素或纯代码条件完全一致，也不据几何对齐推断更快。

geometry-native-performance首轮样本1根UIA暂不可用，按规则停止且清理完成，整个未完成队列不用于结论。原始失败和旧探针不改动。新geometry-native-performance-v2独立队列使用同一新探针路径供双方调用；仅为根ElementNotAvailableException增加重取，沿用原启动时钟、75ms轮询和15秒截止，其计时包括重试与探针成本。不同探针协议和源码队列不直接合并，完整性能门槛继续false。

后续v2完整12样本已结束并通过核对：双方各6次、3组ABBA，全部初始外框1280×820/客户区1264×811/DPI96，文档marker有效，随后资源客户区统一1280×860；全部正常exit0、Job清空，夹具/索引/HEAD/两个程序/同一探针/窗口源码指纹保持。全部CPU采样点判为后台，不等同连续焦点跟踪。当前真实分发仍为CF482...，无生产代码为测量而修改。

| 指标中位数 | 固定Mayoi | 当前MANA | MANA相对差值 |
| --- | --- | --- | --- |
| 窗口检测 | 110.43965 ms | 115.276 ms | +4.379% |
| UIA文档可读观察 | 542.0657 ms | 566.86015 ms | +4.574% |
| GUI private bytes | 120,229,888 | 117,354,496 | -2.392% |
| GUI working set | 84,025,344 | 81,408,000 | -3.115% |
| GUI peak working set | 86,802,432 | 83,331,072 | -3.999% |
| 约5秒GUI CPU增量 | 70.3125 ms | 46.875 ms | -33.333% |
| 同期Job CPU增量 | 273.4375 ms | 46.875 ms | -82.857% |
| Job单核CPU占比 | 5.40624% | 0.92787% | -82.837% |

窗口范围Mayoi102.5326–119.4486 / MANA110.4292–144.8079 ms，文档观察528.8748–573.8771 / 509.362–641.8604 ms。两启动观察点的MANA中位数仍较高；未做显著性或等价性检验，不以范围重叠判为无回归。该text时间含探针启动、UIA遍历/轮询成本，不是第一像素呈现或物理输入延迟；GUI内存不包含GPU/DWM/整机资源，Job只计归入的进程与后继子进程。未声称冷启动或全平台性能。

新探针还将每个节点Name改为单次读取并在marker与folder状态一致后才结束，完整变更已记录在probe-change.json，不能说与旧探针只有一个catch差异。本轮root/element暂不可用计数全部为0，故**未证明原异常根因已消失，也不能把本轮成功或数值差异归功于重试**。原失败队列/原探针保留，双方仍使用同一绝对新探针路径；新旧协议不混合。完整16个Benchmark入口、GPU/输入和其他平台实机仍须继续，完整性能门槛false。

## 底栏接入后的测量边界（2026-10-21）

当前Windows实际分发为 `988BF8C69918E84966C263876C43042C78A38054C6498C71DE0168451117B6EE`，完整分发Windows19,761,148字节、macOS17,982,190字节、Linux19,353,515字节。资源、原生库与许可均计入；Mac/Linux仅交叉构建。本批新增状态行/格式操作、分支元数据读取及活动控件，没有重新采集跨产品性能数据，不将原D908或A530等冻结程序的测试/数值转用于当前源码。

分支状态复用现有worker，仅元数据变化时调用既有StatusWithin，无额外历史读取；该读器仍会枚举作用域内文件，不能仅凭触发频率断言大型Git仓库的IO/内存已经等价。底栏文本/图片/VT几何及实际项目栏宽度验证属于功能布局检查，原生smoke中的diff观察时间不作为延迟基准。完整性能、物理输入与其他平台实机门槛继续未完成。

## 隐藏标题栏接入后的测量边界（2026-10-21）

当前实际Windows分发已更新为 `A530FC6DA723F94F7A48D0F944E4A7DFECD25D4FF70146161A8336CF762EEFFE`，接入固定Mayoi的TitleBarHidden及交通灯位置，保留MANA1280×860初始尺寸和持久化布局。完整分发Windows19,709,948字节、macOS17,931,598字节、Linux19,303,851字节，包含库/资源/说明/许可；后两者仅交叉构建。

本批验证原生菜单及窗口控件，不是新性能队列。以前D908...及其他冻结程序的启动/内存/CPU数据保留为历史结果，不转移到本程序，也不把移除重复标题栏等同为性能达标。与参考初始高度仍不同；物理窗口拖动、实际键输入、GPU及其他平台运行需要各自证据。原生smoke的diff观察时间只是该次功能流程记录，不作为延迟基准。完整性能门槛仍false。

## 原生创建路径分段与启动条件核对（2026-10-21）

本轮只构建独立诊断overlay（main/native_frames/native_projects/native_menu_routing四文件），实际分发D908EB2DA6764DCE924AD45F3030CE2A9792AC55CDCEB82072439D026AF7EA75及生产源码未改变。诊断实际窗口成功加载相同文档、正常exit0且Job清空；单次外部窗口/文本观察118.6791 / 557.2679 ms，不计入原生ABBA样本。

从main入口计时，App.Run前8.884 ms、native-ready18.708 ms；初始状态持久化19.252→26.114 ms（约6.862 ms），mygo.NewWindow26.114→65.308 ms（约39.194 ms），settings/keybindings监控合计约0.529 ms，首个系统菜单安装70.606→80.764 ms（约10.158 ms）。菜单模型构造在当前标记精度下小于约1ms；文档/焦点变化后另有两次约3.811 / 3.203 ms的菜单安装。单次带诊断输出不能推导稳定成本或归因所有27ms差值。原始代码/overlay/日志与生产基线指纹为本地window-startup-trace/*，诊断exe位于build/native-performance/window-startup-trace，未替换分发。

继续核对固定Mayoi projects.go newFrame后确认初始创建参数不同：参考使用TitleBarHidden、1280×820、MinWidth640/MinHeight420和traffic-light位置；MANA现有newPhysicalFrame采用标准标题栏、1280×860，已有workspaceHeader具备TitleBar预留与DragWindow。此前原生协议是在UIA文档确认后再统一1280×860客户区，故**窗口与文本启动观察发生在统一尺寸之前**，原生标题栏/菜单模式及初始尺寸差异也可能参与结果，不能将窗口+26.87%直接解释为同条件纯代码回退。

原有启动数值继续保留，它们描述各自默认新状态窗口的实际观察；后续的资源采样在统一客户区并等待8秒后执行，所测GUI/Job范围和其他限制仍按原记录。没有因新发现删除不利样本或改写为达标。后续窗口外观迁移或等初始条件对照须先验证真实窗口控件、拖动和隐藏菜单的可达性，不能为优化观察点省略持久化/安全检查或削弱原生菜单证据。完整门槛仍false。

## 多标签固定次数复核与当前原生对照（2026-10-21，无生产源码变更）

上一组200ms自适应样本的10/30标签正差值分别3.17%/0.80%，原始范围明显重叠：10标签参考553,778–752,258、MANA591,123–681,158 ns/op；30标签参考779,827–1,040,762、MANA706,998–1,141,228 ns/op。另采各一份5秒30标签profile，仅作调用链诊断，不纳入性能样本；其中含初始化、预热和Windows阻塞I/O栈，不能把等待或跨产品累计样本数当成UI忙CPU差值。

夹具核对确认：pinnedRailWorkspace与固定Mayoi workspaceFixture均为相同八文件非Git目录，代码文件使用同一editor.go字节。参考本地读取同步完成，MANA计时前等待异步内容读取确认，再采用相同30帧/每帧5ms的原有预热。没有为了测量删除产品UI或停用现有能力。

随后使用12个独立go test进程、3次Mayoi/MANA/MANA/Mayoi循环，每进程count=1、每场景固定2000操作；1/10/30标签各有双方6个样本，共36个，全部exit0、场景/次数准确且生产/参考源码指纹保持。记录为本地fixed-multitab-performance/editor-abba-*、summary.json，独立保留，不与200ms数据或profile混合。

| 场景 | Mayoi 中位数 ms/op | MANA 中位数 ms/op | 本轮差异 | 三次循环均值差异 % |
| --- | ---: | ---: | ---: | --- |
| 1标签 | 0.403688 | 0.329239 | -18.44% | -18.48 / -17.21 / -19.03 |
| 10标签 | 0.539479 | 0.459404 | -14.84% | -14.78 / -13.33 / -6.37 |
| 30标签 | 0.709772 | 0.640375 | -9.78% | -12.81 / -12.44 / -0.37 |

本轮没有复现先前正差值，不把此结果解释成回退不存在或等价性已证明；只有三次独立循环，未作显著性/等价性检验。无GPU、相差1px内容视口和额外UI/异步调度等原有限制保留。

再以实际当前分发D908EB2DA6764DCE924AD45F3030CE2A9792AC55CDCEB82072439D026AF7EA75，与原固定参考0B2692D43EF106ED59881167B07F72FE1014A7E2524660AB0059D868D0FC8398进行12次原生ABBA。复用既有修正后UIA探针的同一个绝对路径，避免再为新目录复制探针；同一不可变Git仓库/文件、独立设置/状态、1280×860客户区、DPI96及原采样协议。12/12的文档标记、指纹、正常退出和Job清空均有效，双方各6次为采样观察点的稳定后台。本轮数据为current-native-performance/native-v2-*。

| 原生指标（中位数） | 固定 Mayoi | 当前 MANA | 差异 |
| --- | ---: | ---: | ---: |
| 窗口检测 ms | 100.9674 | 128.09725 | +26.87% |
| 可访问文本检测 ms | 581.1395 | 550.35875 | -5.30% |
| GUI私有提交 bytes | 119,738,368 | 115,359,744 | -3.66% |
| GUI工作集 bytes | 83,939,328 | 80,693,248 | -3.87% |
| GUI生命周期峰值工作集 bytes | 85,868,544 | 82,333,696 | -4.12% |
| 约5秒后台GUI CPU ms | 93.75 | 54.6875 | -41.67% |
| 同区间Job CPU ms | 281.25 | 54.6875 | -80.56% |
| Job单核归一化 CPU % | 5.56146 | 1.08247 | -80.54% |

本轮窗口范围为参考97.23–359.25、MANA111.18–252.74 ms，没有出现此前数秒长尾；不能据12次证明长尾被解决或归因于某个改动。窗口检测含外部轮询/Responding，文本检测含探针启动/可访问树查询，都不是物理首帧或输入响应。内存仅GUI进程，非整棵进程树/GPU；Job覆盖GUI和进程启动后纳入的子进程，CPU仅此采样区间，前台状态按采样点观察。缓存未控制为冷启动。窗口观察点仍较慢约27ms，资源中位数较低不能代替其验证；完整门槛仍false，其他平台实机/GPU/物理输入及更广场景仍未完成。

## 行坐标缓存接入后跨产品对照（2026-10-21）

实际接入的两份运行库源码保持冻结，复用此前相同九场景/固定fixture/四批顺序/每批count=3、200ms协议，另存于本地line-cache-editor-performance/editor-abba-*；108/108样本有效，生产及固定参考在四批中源码指纹均一致，零FAIL/SKIP/清理失败。没有把前后两轮合并或删去较慢样本。该批实际分发MANA.exe SHA256为D908EB2DA6764DCE924AD45F3030CE2A9792AC55CDCEB82072439D026AF7EA75。

| 场景 | Mayoi 中位数 ms/op | MANA 中位数 ms/op | 本轮差异 |
| --- | ---: | ---: | ---: |
| 大文件空闲帧 | 0.741887 | 0.684030 | -7.80% |
| 1标签空闲帧 | 0.489676 | 0.459316 | -6.20% |
| 10标签空闲帧 | 0.607005 | 0.626220 | +3.17% |
| 30标签空闲帧 | 0.895667 | 0.902826 | +0.80% |
| 滚动 | 3.477690 | 2.954406 | -15.05% |
| 输入 | 3.726635 | 2.921077 | -21.62% |
| 换行滚动 | 3.476775 | 2.583341 | -25.70% |
| 换行输入 | 4.088033 | 3.268203 | -20.05% |
| 项目切换 | 3.348006 | 2.540972 | -24.10% |

10/30标签两行仍高于参考，不能因其他行较低就判整体性能达标；未作显著性检验。这是无GPU的UI构建/软件绘制场景，视口、额外UI、异步调度等限制与前轮相同，不证明物理输入、整机CPU/RAM、原生启动或远程往返。前轮0.769851 ms与本轮0.684030 ms来自不同采样批，不把它们当严格因果加速比例；固定1000操作的12个同产品前后样本单独保留。三平台分发与Windows原生smoke通过（范围见validation-local-stage），其他平台只交叉构建；完整门槛仍false。

## 当前源码重新测量与行坐标缓存（2026-10-21）

快捷键JSONC批次后先冻结生产源码，沿用固定Mayoi editor.go夹具、同一九场景、四批Mayoi/MANA/MANA/Mayoi、每批count=3与benchtime=200ms；108/108样本有效，四批源码/参考指纹均一致，未出现FAIL/SKIP或清理失败。原始记录为本地current-editor-performance/editor-abba-*。此轮发生在行坐标缓存接入**之前**。

| 场景 | Mayoi 中位数 ms/op | MANA 中位数 ms/op | 本轮差异 |
| --- | ---: | ---: | ---: |
| 大文件空闲帧 | 0.724708 | 0.769851 | +6.23% |
| 1标签空闲帧 | 0.446029 | 0.401550 | -9.97% |
| 10标签空闲帧 | 0.641409 | 0.524416 | -18.24% |
| 30标签空闲帧 | 0.728426 | 0.724485 | -0.54% |
| 滚动 | 3.011877 | 2.924659 | -2.90% |
| 输入 | 3.296899 | 2.636475 | -20.03% |
| 换行滚动 | 3.087918 | 2.639785 | -14.51% |
| 换行输入 | 3.710599 | 3.207603 | -13.56% |
| 项目切换 | 2.918168 | 2.373629 | -18.66% |

这些是无GPU的UI构建/软件绘制分项，MANA编辑视口952×638、参考952×639及额外产品UI仍有区别；未作显著性检验，较低的八行中位数不抵消慢的一行，不证明整体性能、物理输入延迟或原生启动达标。两边各一份5秒IdleFrame profile独立保存，不计入108样本。Windows阻塞I/O栈也出现在profile中，未将fsnotify等待直接解释成忙CPU；另生成UI调用链焦点报告，定位到buffer.start反复执行既有rope.LineStart/Prefix查询。

隔离候选在ui/textbuffer.go为indexed UI buffer增加懒分配的64项行坐标memo，使用不可变root身份校验，复制buffer也共享同一带root标识的memo；替换快照/编辑时清空，普通字符串模式释放。仍调用原rope查询，不改文本、换行、UTF-16、输入法或坐标语义，不建立整篇文档的新索引或旧快照列表。缓存存在固定常驻成本，不能以每帧分配无增量代替整机RAM测量。

同产品前后固定1000次IdleFrame、四批各3次的12样本均有效，期间生产/候选源码指纹不变：基线中位数745,066 ns/op，候选515,304.5 ns/op，差异-30.84%；范围分别689,788–822,921 / 497,998–541,845 ns/op；双方B/op中位数53,348、allocs/op中位数317。记录为line-start-cache-port/fixed-idle-*。这是诊断性前后测量，不能当作候选与Mayoi的重新对照。

候选上游UI/text/rope 708项为706PASS/2SKIP/0FAIL（TestGlyphShades、TestEmacsKeys平台条件跳过），编辑器57项、相关应用51项、根/运行库vet通过；原测试和夹具从本地固定上游副本运行，overlay映射当前生产运行库及候选，未编辑模块缓存。候选随后已接入，实际运行库回归和根vet通过；三平台构建、原生及接入后跨产品测量另行记录，完整门槛仍false。

## 再后续启动日志检查（2026-10-20，本地未发布）

普通启动不再输出仅供诊断的 `native application ready` 日志，smoke模式仍输出，错误日志保留。隔离overlay分段诊断1记录main前置12.212 ms、native-ready21.225 ms、before-restore79.857 ms；诊断2增加唯一日志边界，before-ready-log22.761 / after-ready-log77.962 ms，表明该调用曾同步等待55.201 ms。Go的带本地时间戳日志路径可能首次加载Windows时区信息；仅凭这些分段数据不能证明每次调用均同样耗时，也不能证明全部等待来自时区读取。两诊断样本均不计入正式ABBA。产品本次改动保持诊断日志，不改变系统时区或全局日志时区。

实际MANA.exe SHA256 `76DF50B03A9CCD6B0C1A846ADF7B1E0E3BAD82908DE378F54DB0CCE0CB4B1D66`，固定参考不变。沿用上一批同一修正后的UIA探针、夹具、ABBA顺序与窗口/设置协议，12/12通过实际文本标记、指纹、客户区/DPI和退出清理检查。两边出现明显长尾，全部保留：Mayoi窗口98.32–3259.64 ms，MANA110.24–3497.71 ms。各六次启动样本全部参与启动统计，不能因慢而删样；CPU只比较稳定后台，本批Mayoi2次、MANA3次，样本很少。

| 指标（中位数） | 固定 Mayoi | 当前 MANA |
| --- | ---: | ---: |
| 窗口检测 ms | 188.17775 | 1627.7578 |
| 可访问文本检测 ms | 735.08385 | 2051.58365 |
| GUI 私有提交 bytes | 122,095,616 | 118,728,704 |
| GUI 工作集 bytes | 93,505,536 | 90,585,088 |
| GUI 生命周期峰值工作集 bytes | 95,819,776 | 91,770,880 |
| 稳定后台 GUI CPU ms（约5秒） | 164.0625 | 93.75 |
| 同区间 Job CPU ms | 359.375 | 93.75 |

正式原始日志/汇总位于忽略的 `.tools/startup-log-perf/native-v2-*`，此前所有批次保留。启动中位数相对Mayoi反而更差，不据移除同步调用宣称产品加速；没有查明长尾原因，不能将其归于环境或代码。窗口/可访问文本观察不等于物理呈现或输入响应，缓存未控制、没有显著性检验；内存/CPU统计范围与前述协议相同，完整性能门槛仍false。后续先冻结源码跑当前完整应用回归，再继续调查。

## 后续原生启动检查优化（2026-10-20，本地未发布）

分段诊断在 `before-folder-lookup` / `after-folder-lookup` 之间观察到约257.51 ms；此段包含目录和保存别名解析及同步 Git HEAD 检查，不能把全部耗时归为 Git 内部 CPU。现在目录身份仍同步验证，Git 能力读取改在原生窗口显示后执行。实际分发 MANA.exe SHA256 为 `3BFB034BB1ECA262BDF9A779759D701B6F21FBEAFCAE1A7FCBAE5EBD83189371`；固定参考仍为 `0B2692D43EF106ED59881167B07F72FE1014A7E2524660AB0059D868D0FC8398`。

新一组12次ABBA沿用同一不可变Git仓库/文件、独立状态、匹配字体设置、1280×860客户区和DPI96。所有样本均通过UIA实际文本标记证明、二进制/夹具/索引/HEAD指纹核对及正常退出，Job中无残留进程；本轮两产品各6次均为稳定后台。原始样本和汇总保留于忽略的 `.tools/startup-folder-perf/native-v2-samples.json`、`native-v2-summary.json`；旧批次不覆盖。

| 指标（中位数） | 固定 Mayoi | 当前 MANA | 本轮差异 |
| --- | ---: | ---: | ---: |
| 窗口检测 ms | 100.2291 | 168.17505 | +67.79% |
| 可访问文本检测 ms | 549.433 | 639.0019 | +16.30% |
| GUI 私有提交 bytes | 119,851,008 | 115,023,872 | -4.03% |
| GUI 工作集 bytes | 83,363,840 | 80,386,048 | -3.57% |
| GUI 生命周期峰值工作集 bytes | 85,669,888 | 81,969,152 | -4.32% |
| 约5秒稳定后台 GUI CPU ms | 62.5 | 46.875 | -25.00% |
| 同时段 Job CPU ms | 335.9375 | 46.875 | -86.05% |

窗口检测包含外部轮询/Responding；文本检测包含探针启动和可访问树查询，不等于物理首帧或输入响应。CPU只覆盖采样区间，Job为GUI及其后创建的子进程；内存不含全部进程树/GPU。缓存未控制为冷启动，无显著性检验；不能据此声称整体性能达到基线。上一批MANA窗口316.09 ms、文本751.33 ms与本轮不同批缓存/调度，且探针有下述容错变化，因此只作前后观察，不当作严格因果加速比例。

第一次新批在第6次测量因UIA读取原生菜单名称遇到 `ElementNotAvailableException` 终止，产品正常exit0、Job清空，不能算文本加载通过；该不完整批保留于 `.tools/startup-folder-port/native-v2-*` 并排除完整对照。新探针把同一元素的Name和TextPattern读取放入已有过期元素捕获范围，15秒期限及实际文本标记要求不变；两产品使用完全相同的新探针。此前有效批次、失败批和后续有效批均分开保存，没有丢弃有效慢样本或放宽文本断言。

## 100k 文件 fuzzy 匹配核心

2026-10-18 JST，同一台 Windows amd64 / AMD Ryzen 7 5800H，Go 1.27.2，GOMAXPROCS=16。Mayoi 固定为 119343b4458453c0a52f9bce8238fc5903cd9eff；MANA 使用当前本地源码。两边运行相同的 internal/workspace/fuzzy_bench_test.go 场景：100,000 个生成路径、四种查询、取前 60 项。

串行顺序为 Mayoi→MANA→MANA→Mayoi，每个批次 count=3、benchtime=200ms，因此每个查询各六个样本；测量期间没有并行构建或测试。模块只读，关闭下载。上游 index.go、fuzzy_bench_test.go 从固定 GitHub 提交核对一致；MANA 从 Fuzzy 函数起至文件末尾的实现与上游规范换行后完全一致。

| 查询 | Mayoi 中位数 ms/op | MANA 中位数 ms/op | 样本差异 | Mayoi / MANA 中位数 B/op |
| --- | ---: | ---: | ---: | ---: |
| w | 2.017 | 1.835 | -9.04% | 119025 / 119125.5 |
| widg | 2.391 | 2.284 | -4.48% | 120178.5 / 120182.5 |
| compidx | 3.261 | 3.007 | -7.77% | 122921.5 / 122906.5 |
| mod12widget | 1.730 | 1.789 | +3.44% | 125261.5 / 125257 |

时间与空间按六个样本计算中位数，差异由未四舍五入的数值计算。allocs/op 的中位数分别为 w 109.5/109，其余查询两边均为 109、122、122。两实现为同源算法，不能把这组短测中的差异解释成代码优化收益，也没有进行显著性检验。mod12widget 的 MANA 样本较慢，保留原值，不用其他查询的较快样本掩盖。

复现命令（分别在上游快照和 MANA 根目录运行，包路径对应替换）：

```powershell
$env:GOMAXPROCS='16'
$env:GOTOOLCHAIN='local'
$env:GOPROXY='off'
$env:GOSUMDB='off'
go test -mod=readonly -short -run '^$' -bench '^BenchmarkFuzzy100k$' -benchmem -benchtime=200ms -count=3 ./internal/workspace
# MANA: ./internal/mayoi/workspace
```

原始日志保留在忽略的 build/local-stage/perf-fuzzy-{mayoi,mana}{,-reverse}.txt；解析结果 perf-fuzzy-summary.json，来源核对 panel-perf-source-check.json。日志不进入版本控制。

## 尚待测量

以上只覆盖内存中的 fuzzy 匹配核心，不含索引 IO、快速打开 UI、搜索、文件首次打开、编辑/滚动、diff 构建/滚动、Markdown、SSH 往返、启动到可交互、空闲 CPU/RAM、多终端内存。还需覆盖 Windows/macOS 的真实设备与相同输入，不能用交叉构建、单机微基准或安装体积替代完整性能对齐。

## 12 项目空闲 UI 帧（headless，2026-10-19 JST）

固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff 的 cmd/mayoi/projects_test.go BenchmarkRailFrame 与 MANA BenchmarkNativeRailFrame12 对照。同机 Windows amd64 / Ryzen 7 5800H / Go 1.27.2 / GOMAXPROCS=16。复制上游 app_test.go workspaceFixture 的八文件数据，12 个无 Git 的目录、1200×760、30 次预热，每帧 Advance(16ms)+Frame。顺序 Mayoi→MANA→MANA→Mayoi，每批 count=3、benchtime=200ms，各六个样本，未与其他测试/构建/原生 smoke 并行。模块只读，关闭网络下载。

| 项目 | Mayoi 六样本中位数 | MANA 六样本中位数 |
| --- | ---: | ---: |
| ns/op | 555072.5 | 253133 |
| B/op | 58602 | 15748 |
| allocs/op | 1292 | 351 |

这是完整产品各自当前 UI 的 headless 帧布局/绘制命令构建，界面结构、默认偏好及 MyGo 本地补丁存在差异。不是单一 rail 函数的优化归因，不含真实 GPU 呈现/输入延迟/启动/进程 RAM/CPU、加载大文件或终端吞吐。短测没有显著性检验，不据此宣布全部性能基线完成。MANA 全局安装体积与平台实机结果另记。

原始日志位于忽略的 build/local-stage/perf-rail-{mayoi,mana}{,-reverse}.log，解析 perf-rail-summary.json。复现：上游根目录 go test -mod=readonly -run '^$' -bench '^BenchmarkRailFrame$' -benchmem -benchtime=200ms -count=3 ./cmd/mayoi；MANA 根目录增加 -tags mana_bundled，bench 改为 '^BenchmarkNativeRailFrame12$'，包 ./cmd/mana。使用相同 Go 和上述环境，顺序执行。

导航增补后的限制：上述 rail 数字来自导航修改前的候选，不能冒充最新包重新测量的结果。SSH 多文件可恢复暂存的本地回环 UI 复核观察到暂存 24.795 秒、取消暂存 23.045 秒；这是测试单次耗时，Windows Git Bash 测试主机环境，不是严格基准或远程生产主机性能。测试预算修正不作为性能优化结果。后续应继续复用固定上游 editor_bench_test.go 的 Tabs/Type/Wrap、projects_test.go 的 ProjectSwitch 和 scm_bench_test.go 的场景，随后再做实际原生启动/空闲/内存/终端与跨平台对照，目前这些仍未完成。

## 编辑器原生容器对照准备（2026-10-20 JST，未通过性能门槛）

固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff 的 editor_bench_test.go、projects_test.go 为来源。九个场景：IdleFrame、IdleFrameTabs/1/10/30、ScrollFrame、TypeFrame、WrapScrollFrame、WrapTypeFrame、ProjectSwitch。MANA 使用真实 nativeFrame，八文件工作区、1200×760 dark、AutoSave=true、16ms 帧推进、30帧和末帧预热，额外等待异步加载完成。输入场景实际调用 Select(5000,5000)，检查输入字节数，记录 start-scroll-px；项目切换测的是上游同样的 active 指针切换后构帧，不是用户切换与持久化总延迟。配置仅作用于临时基准。

原 editor.go 26,633字节，SHA256 59F17E66CB50F3F8BF804374CD757C3D78FCF5B70B1CA122AAA62025E09A5325；重复60次大文件1,597,980字节。缺少本地固定参考文件会明确 SKIP。平台 Windows amd64、Ryzen 7 5800H、Go1.27.2、GOMAXPROCS16，模块只读且禁止下载。-run '^$' -benchmem -benchtime=200ms -count=3，四批 Mayoi→MANA→MANA→Mayoi 顺序执行，没有并行构建、测试或原生 smoke。

原始 perf-editor-native-{mayoi,mana}{,-reverse}.log 位于忽略的 build/local-stage。最后参考批次 IdleFrameTabs/10 发生 TempDir 清理文件占用子失败，尽管总输出 PASS 且进程 exit0，也不得作为成功。该场景5/6样本，总计107/108；perf-editor-native-summary.json 明确 invalid-for-performance-gate。波动较大且选择光标后的视口存在差异（参考约2955/2923px、MANA约3160/3242px），sticky scroll 尚未迁移，所以不发布性能比，也不声称完整性能对齐。先完成视口/sticky与参考资源生命周期，再收集有效对照；本次单次夹具校验通过只能证明夹具执行，不能替代性能门槛。

后续 sticky/scrollToCaret 已接入生产编辑模块，来源与行为见 UPSTREAM.md。之前九场景 ABBA 的无效结论保持：不能将修改前的数字移用于当前候选。新功能虽通过核心/相关UI/Windows原生回归，尚需参考生命周期修复、同源夹具/几何重核对与重新独占测量，完整性能门槛仍未完成。

## 参考基准清理准备（2026-10-20 JST）

原九场景反向批次 IdleFrameTabs/10 的 TempDir 占用失败仍保留。固定参考 newHarness/railFixture 原本没有注册项目 shutdown；仅在忽略的参考副本 app_test.go/projects_test.go 增加测试层 opt-in hook，MANA_REFERENCE_BENCH_CLEANUP=1 且 testing.B 时才启用。原夹具先与固定 GitHub 提交规范换行比较相等，再备份到 .tools/reference-bench-original。mana_benchmark_cleanup_test.go 在 StopTimer 后使用既有 shutdown，主线程 drain 并有界等待 Git/index/ignored IO 标记结束，再关闭 highlighter；10秒未结束仍报告错误。不改上游产品文件、原基准循环或输入数据，不屏蔽 TempDir 失败，不杀用户 git 进程。

reference-cleanup-compile.log 仅编译通过（no tests to run），尚未验证实际清理生命周期。当前 MANA 348项应用回归运行期间没有启动性能采样；待结束后独占复核单次夹具、反向清理与对照，再决定是否可用于性能门槛。旧数字不沿用，全部性能仍未完成。

参考资源清理的普通生命周期测试已补验：reference-cleanup-lifecycle-test.log PASS6.521秒，其中真实index/Git异步启动与有界排空用例0.43秒。它只能证明该功能用例正常及Go TempDir清理未报错，尚不能证明原反向子基准失败已根治，也不是新性能样本。仍需独占运行实际九场景并检查每个子基准及清理错误，旧107/108样本继续无效。

## 参考实际基准复核：Git父仓库污染（2026-10-20 JST）

reference-cleanup-actual-benchmark-check.log的IdleFrameTabs/10在10秒有界清理失败；新增仅诊断goroutine输出后，reference-cleanup-worker-diagnostic.log再次失败16.469秒，栈显示refreshGit→Repo.Status→os.Process.Wait仍在等待。只读git -C $env:TEMP rev-parse --show-toplevel实际返回C:/Users/LLF：原workspaceFixture的无仓库TempDir会继承用户目录仓库，status --untracked-files=all意外扫描其范围。这是当前参考夹具不可靠的具体证据，不能据此推断此前全部失败只有这一原因。

进程级设置GIT_CEILING_DIRECTORIES=系统临时目录，限制向上发现；不改用户仓库、原产品代码、原基准循环或workspaceFixture文件数据。相同环境将用于MANA及Mayoi。reference-cleanup-git-ceiling-check.log实际IdleFrameTabs/10单迭代连续3次PASS1.842秒，无子失败/TempDir错误；这是生命周期检查，不是统计性能门槛。原失败及旧107/108样本继续无效，UI视口几何与完整新ABBA仍待复核。

两端九场景单迭代夹具检查均已完成：reference-nine-fixture-git-ceiling-check.log PASS5.438秒、mana-nine-fixture-git-ceiling-check.log PASS5.416秒，各九条结果且无FAIL/SKIP/TempDir错误。该证据仅证明本次夹具执行/清理，尚未完成统计采样或几何等价审计，不发布性能比。

下一批SCM基准已核对固定scm_bench_test.go源文（scm-benchmark-upstream-source-check.json），覆盖2000文件SCM空闲/滚动/状态与200评论滚动/重新布局。当前仅来源验证，尚未适配/采样，不能计为性能完成。当前359项应用回归期间不运行性能对照。

SCM前两项隔离夹具已实跑：scm-two-fixture-overlay-check.log PASS17.225秒，ScmIdleFrame/ScmScrollFrame各一迭代，1999变化文件断言和实际nativeFrame/Changes加载通过，无清理错误。来源为已核对的固定scm_bench_test.go，2,000输入文件中i=1正文不变，故实际1999项变化。单次ns/op不作统计性能结论。另三项status/review scroll/layout仍未适配；完整ABBA/几何/资源性能门槛尚未完成。

上述SCM前两项夹具已接入实际测试源码并PASS10.784秒、vet通过；只有单迭代夹具执行/清理证明，不作为统计性能通过。其余三项和全产品性能门槛保持未完成。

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

## SCM 五场景完整样本集（2026-10-20 JST，本地候选）

固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff，Windows amd64 / Ryzen 7 5800H / Go1.27.2 / GOMAXPROCS16。顺序 Mayoi→MANA→MANA→Mayoi；各批count3、benchtime200ms，五场景共60条，每侧每场景六条。perf-scm-abba-progress.json四批exit0、精确样本集合、无FAIL/SKIP/清理错误、MANA生产Go源码指纹保持。perf-scm-abba-summary.json记录原始样本/原始日志SHA256与中位数；源码清单是MANA生产cmd/internal的Go文件，不冒充所有参考文件的起始指纹。固定原scm_bench_test.go另按已核对SHA256检查，参考测试层清理扩展不进入计时循环。

| 场景 | Mayoi 中位数 ms/op | MANA 中位数 ms/op | Mayoi B/op | MANA B/op |
| --- | ---: | ---: | ---: | ---: |
| ScmIdleFrame | 0.704 | 0.691 | 119917 | 35805 |
| ScmScrollFrame | 5.005 | 3.355 | 289144.5 | 109757.5 |
| ScmStatusFrame | 0.728 | 1.258 | 120040.5 | 1884730 |
| ReviewScrollFrame | 4.837 | 3.206 | 307089 | 102607.5 |
| ReviewLayout（计时范围不同） | 0.983 | 4.634 | 117138.5 | 1041004.5 |

夹具为原两提交、2000输入文件/实际1999变化，以及200评论；使用1200×760 dark。MANA使用真实nativeFrame容器构帧及异步近视口内容读取，UI布局和后台调度不完全相同；这里只是headless帧/布局诊断，未测GPU呈现、真实输入延迟、进程RAM/CPU、启动与SSH往返，没有显著性检验，不能宣称四个较低数字是算法优化收益。ReviewLayout的MANA循环等待异步锚点/卡片发布，Mayoi测同步frame，禁止直接算作速度比或单一算法退化。

ScmStatusFrame的MANA分配/时间较高，需要继续优化；现源码每次独立正文刷新仍重建相同文件清单。保持正文/评论自动更新的前提下，隔离reuseManifest候选将复用不变清单。以上有效样本属于接入该候选前的源码，后续改动不能沿用为新候选统计证据。validSampleSet=true、performanceGatePassed=false；完整功能与全部性能、跨平台实机门槛仍未完成。未运行云端Actions或推送。

SCM清单候选验证进展：原路径诊断scm-manifest-old-path-diagnostic{-v2}.log两次失败属于测试接线（异步创建等待，以及误用了要求隐藏SCM侧栏的Open Changes断言；Open All Changes实际保留SCM侧栏）。修正为等待实际activeDiffTab并直接使用其state，没有修改产品UI行为。scm-manifest-old-path-diagnostic-v3.log在目标断言实际FAIL：同状态正文更新重建清单，3.184秒；这才作为优化缺口证据。

scm-manifest-candidate-targeted.log四项全部PASS12.824秒，包含真实Git两次正文更新/新文件重建/index保持、独立token/历史/私有缓冲边界，以及原评论锚点移动/过期片段和慢读合并。隔离候选尚未接入，现按精确名称枚举75项相关回归并核对三文件overlay指纹，成功后运行vet。原生产源码的60样本性能结果继续保留其范围；候选尚无统计性能或原生证据。

## SCM 相同文件清单复用已接入本地源码

固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff cmd/mayoi/git.go setStatus的未变投影语义继续适配为cmd/mana/scm_manifest.go reuseManifest和scm_live.go调用；没有额外整份上游文件导入。保留MIT/原版权；MANA新增独立正文世代、私有缓冲签名/历史边界与慢读token保护。状态/私有缓冲集合不变时复用files/byKey，推进空闲文件的磁盘读取世代，历史或文件集合变化仍走原清单worker，持久化格式不改。

scm-manifest-overlay-regression-summary.json实际75/75PASS、0SKIP/0FAIL，340.927秒，exactCases/sourceUnchanged=true；随后overlay vet exit0。核对原生产scm_live.go SHA256 0690334599161D0A843CFD01C95B50730469595D150950140806F9DF28CE7F03、三文件候选与完整回归指纹一致且两个新目标不存在后才复制；scm-manifest-integrated-source.json记录接入指纹。实际源码测试/五项夹具进行中，下一步独占构建/原生与同UI前后ABBA；未把旧60样本或旧Windows原生移用于新源码。未提交/推送/运行云端CI。

SCM清单复用实际源码验证：scm-manifest-production-tests.log六项定向全部PASS8.450秒（LazyReview两布局子用例另计），production-vet.log exit0，production-five-fixtures.log五项单迭代PASS35.535秒，无清理错误。单次status分配下降只作诊断，不能替代优化前后统计对照。

三平台构建scm-manifest-*-build.log全部成功；完整包Windows21,121,411字节、macOS19,388,581字节、Linux20,748,082字节，含原生库/资源/许可/说明，manifest=scm-manifest-distribution.json。macOS/Linux仅交叉构建。Windows程序SHA256 458CD7FEAE304235612448766F55EA95A40D7DFE2F8A686A0DEAD8706DC28767；native-smoke-scm-manifest-20261020-153557.json passed=true，真实双Ghostty终端、后台BEL/通知、持续/后台自动diff、多窗口搬移/关闭、hunk与恢复、source_preserved通过。该报告windows.png已实际查看，中文/emoji与关闭脏缓冲提示显示正常；不冒充Windows IME或Mac/Linux实机检查。

原生结束后才启动perf-manifest-status-*同MANA UI的before→after→after→before采样。before仅overlay原scm_live.go，SHA与接入前base一致（0690334599161D0A843CFD01C95B50730469595D150950140806F9DF28CE7F03），其他生产源码与夹具相同。每批count3/200ms，预期12条、每侧六条，仍在独占运行，无其他测试/构建/原生并发；最终结果未定。未提交或推送GitHub。

## SCM 相同清单优化：同 UI 前后完整采样（2026-10-20 JST）

perf-manifest-status-progress.json四批before→after→after→before全部exit0、各三条有效样本，无子失败/清理错误，生产Go源码指纹及before旧scm_live.go SHA256保持。共12条，每侧六条；同一MANA原生容器headless UI、同2000输入/1999变化夹具、同独立statusRead信号、同Go1.27.2/GOMAXPROCS16/Windows Ryzen75800H。before仅通过overlay换回接入前scm_live.go，其他生产源码和测试夹具相同；没有与其他测试、构建或原生运行并发。

| 指标 | 优化前中位数 | 优化后中位数 | 本组样本变化 |
| --- | ---: | ---: | ---: |
| ns/op | 1192033 | 818802.5 | -31.31% |
| B/op | 1884932 | 38678.5 | -97.95% |
| allocs/op | 11827.5 | 675 | -94.29% |

耗时范围before1.078–1.278ms、after0.767–0.917ms；B/op范围before1769493–1969588、after37640–63218。原始样本/逐日志SHA/范围保留于perf-manifest-status-summary.json。短测没有统计显著性检验；B/op是每次操作分配量，不是进程总RAM。此基准排除Git IO，不覆盖GPU呈现/输入延迟、启动、空闲CPU/RAM或远程往返。新功能的正文/新增文件/评论/慢读保护由75项相关回归、实际源码定向与Windows原生另证；本局部收益不是完整Mayoi性能或全部平台实机达标。summary维持performanceGatePassed=false。
SCM清单复用最终文档刷新后完整分发：windows-amd64 21121759 B；darwin-arm64 19388929 B；linux-amd64 20748430 B。scm-manifest-distribution-final.json保存逐文件hash/大小，Windows程序保持已通过原生的458CD7FEAE304235612448766F55EA95A40D7DFE2F8A686A0DEAD8706DC28767；全部生产Go文件与前后基准起始指纹/数量复核一致。macOS/Linux仅交叉构建。

## 会话链接预览：同 UI 数据路径修改前后对照（2026-10-20）

固定现有 BenchmarkTwoSessionLayers：两个真实 detached worktree，分别运行并发 Store.ReadLayers，含实际 Git IO。before仅将workspace/review.go、layers.go、workspace.go替换为本批接入前源码，after为同三文件候选；其他依赖/夹具相同。独占顺序before→after→after→before，每批count3、每样本benchtime3x，共12条有效样本。perf-progress.json四批exit0、各三条样本、无FAIL/cleanup/panic，生产、候选、before及夹具指纹保持。未与测试、构建、原生smoke并发。环境Windows Ryzen7 5800H，Go1.27.2，GOMAXPROCS16；本地进程Git ceiling保持。

| 指标 | 修改前中位数 | 修改后中位数 | 本组样本变化 |
| --- | ---: | ---: | ---: |
| ns/op | 974797150 | 1009052800 | +3.51% |
| B/op | 2826318.5 | 2826992 | +0.024% |
| allocs/op | 28518.5 | 28529 | +0.037% |

每侧六条；耗时范围before945.635–1059.453ms，after913.492–1088.390ms，存在重叠，未做显著性检验。不以这些短样本证明性能无回归或全局优化成功。B/op为操作分配而非总RAM；数据不包含远程往返、GPU/输入、启动、进程CPU/RAM，也不是完整Mayoi对照。详细逐样本、原日志SHA和限制存于.tools/session-entry-port/perf-summary.json，fullPerformanceGatePassed=false。安全与功能证据为独立workspace21项（20PASS/1权限SKIP）及后续实际源码/native记录。未提交、推送或运行Actions。

## 编辑器几何前置复核与当前限制

editor-geometry-port仅通过新诊断overlay调用现有benchmarkEditor/benchDoc/place/settle，未改固定原基准循环或editor.go夹具。参考源码editor.go仍26633B，SHA25659F17E66CB50F3F8BF804374CD757C3D78FCF5B70B1CA122AAA62025E09A5325。1200x760同窗口尺寸下，参考实际viewport={248,97,952,639}，MANA={254,156,940,554.6992}；内容区几何并不相同。初始MANA单次诊断还发现未换行caret x1313.9766越过右界1194。

复用固定Mayoi editor.go revealColumn和可见行测量缓存后，MANA新增真实Tab像素宽度与版本/范围/字体缓存失效，保留初始/返回定位及用户手动偏移，避免全文件每键重扫。集成保存读写协调后实际A54236EC源码单次production-geometry.log PASS7.454秒，placed caret x1139.5312、wrapped x1157.9766均在1194右界内；窗口/内容区尺寸未变。只使用GEOMETRY行作布局证据，probe输出的单迭代ns/op不进入任何性能统计。

内容区高度仍差84.3px，完整九场景对照应先复核UI几何与资源生命周期；旧107/108无效样本继续无效。之前清单复用前后、SCM、两会话IO的统计仍只属于各自当时源码/限定场景，不能移用于本次A54236EC完整产品。当前完整性能门槛保持未完成，后续优先移除重复工具/状态布局并重新采样。

## 紧凑布局与规则压缩后的有效九场景对照

2026-10-20 本地源码（Windows 分发程序 46F7465B33757E3268D65B6FAAEEF057FEB817AE617FC6B65AC834E978413B50）已移除重复工具/状态行。MANA viewport={248,98,952,638}，固定 Mayoi 参考={248,97,952,639}；夹具仍为同一26,633B editor.go、相同60份大文件及1200×760窗口。真实几何诊断与性能样本分开，不采用单迭代诊断的 ns/op。

compact-files-port/run-editor-abba.ps1 的四批 Mayoi/MANA/MANA/Mayoi 全部完成：每批27样本、每场景每产品6样本，共108条有效；全部exit0，无子基准/清理失败，生产/参考Go、模块及规则资源指纹保持。与此前107/108失败样本无关，不覆盖或修正旧日志。每批count=3、benchtime=200ms，GOMAXPROCS=16；采样期间没有并行的代理测试、构建或原生进程。

| 场景 | Mayoi 中位 ms/op | MANA 中位 ms/op | 诊断变化 |
| --- | ---: | ---: | ---: |
| IdleFrame | 0.749216 | 0.768222 | +2.54% |
| IdleFrameTabs/1 | 0.471824 | 0.398475 | -15.55% |
| IdleFrameTabs/10 | 0.585431 | 0.532004 | -9.13% |
| IdleFrameTabs/30 | 0.814999 | 0.730329 | -10.39% |
| ScrollFrame | 3.305547 | 3.051394 | -7.69% |
| TypeFrame | 3.652296 | 5.477501 | +49.97% |
| WrapScrollFrame | 3.206947 | 2.783753 | -13.20% |
| WrapTypeFrame | 4.064442 | 3.374812 | -16.97% |
| ProjectSwitch | 3.199499 | 4.468572 | +39.66% |

完整原样本、范围、B/op、allocs/op、额外start-scroll-px指标及日志SHA在editor-abba-summary.json，validSampleSet=true、performanceGatePassed=false。表中是UI Tester的headless frame/settle构造，非GPU、物理输入延迟、进程启动/CPU/RAM或远程往返；内部gutter/padding、MANA额外UI与异步调度仍不同，未做显著性检验。动态计时的B.N也不同，不能将这些诊断差值当作完全相同产品的总性能比值，较快场景不抵消普通输入和切换的慢点。

后续各产品/慢场景分别采集3秒CPU profile，四份profile已终结；这些运行不加入108样本。聚焦基准调用栈后，普通输入和切换的主要时间集中在文字排版/DirectWrite shape；没有把后台GetQueuedCompletionStatus等待样本当作CPU忙的结论。隔离布局计数进一步确认六次输入会因内容宽度变化重排204段，六次项目切换重排416段。

尚未接入的MyGo候选只在NoWrap且唯一变化为Width时保留不依赖宽度的布局：物理Left或Start的LTR段；Start的RTL段、居中/End/Right、换行和其他参数变化保持原失效路径。相同六操作诊断降至输入6段、切换256段；只是重复工作计数，不用诊断ns/op宣称提速。候选真实光标扩大/缩小测试在原实现和候选上均通过；复制固定MyGo的完整UI/text原测试为700PASS/2SKIP/0FAIL（text6.387、UI19.348秒），跳过是字体引擎条件TestGlyphShades和仅macOS的TestEmacsKeys。

最初直接对GOMODCACHE使用overlay被Go拒绝，未修改缓存；随后将固定完整源复制到.tools/layout-cache-port/upstream-mygo，核对模块/许可/textarea字节哈希再使用overlay。初始零padding末尾caret夹具在原实现同样返回fallback矩形，失败日志保留；改用内部caret并先跑原实现后再跑候选，未调整生产行为来迁就该夹具。实际编辑器/应用组合、标准vet和固定迭代次数的同产品前后ABBA仍待结束，生产UI运行库与19.605MB分发尚未接入此候选，整体性能门槛未完成。

## NoWrap 缓存实际接入后的结果

上述候选后续已完成editor57项、相关应用21项零跳过回归及根项目/运行库标准vet，并接入实际源码。固定100次操作、before/after/after/before共24有效样本：TypeFrame4.897013→2.555967ms（-47.81%，B/op -23.91%），ProjectSwitch4.953192→3.749451ms（-24.30%，B/op -32.62%）；源/候选/模块/资源指纹保持，逐样本及范围见layout-cache-port/fixed-abba-summary.json。固定操作次数让两侧的文本增长和切换次数一致；这是局部同产品前后诊断，不混入此前跨产品200ms动态迭代样本。

实际新程序Windows SHA256 09F81F27F0ED38A7C594099725B7FB26AFC084C72ADB0A5B0B55585F53A3A23A；实际caret测试/标准vet、三平台构建及Windows原生smoke通过。完整分发仍为19,606,151/17,876,553/19,230,262B（Windows/macOS/Linux），后两者仅交叉构建。没有通过删除Tab/CJK/emoji或语言规则来换取结果。

新源码再独占执行同一九场景四批ABBA，108/108有效、全部exit0、无清理/子基准错误且生产/参考源码与模块/规则资源指纹保持。新原样本和日志SHA在layout-cache-port/editor-abba-summary.json，旧compact-files-port的108样本继续保留且只属于旧源码。

| 场景 | Mayoi 中位 ms/op | MANA 中位 ms/op | 诊断变化 |
| --- | ---: | ---: | ---: |
| IdleFrame | 0.784916 | 0.774091 | -1.38% |
| IdleFrameTabs/1 | 0.475154 | 0.412389 | -13.21% |
| IdleFrameTabs/10 | 0.614771 | 0.569318 | -7.39% |
| IdleFrameTabs/30 | 0.786561 | 0.756139 | -3.87% |
| ScrollFrame | 3.351248 | 3.097064 | -7.58% |
| TypeFrame | 3.695744 | 3.036121 | -17.85% |
| WrapScrollFrame | 3.175743 | 2.980367 | -6.15% |
| WrapTypeFrame | 4.083415 | 3.488460 | -14.57% |
| ProjectSwitch | 3.324985 | 3.862183 | +16.16% |

八项中位数低于参考仍不代表整体性能达标：项目切换仍偏慢，内部布局/额外UI与异步调度存在差异，未做显著性检验，也没有GPU/物理输入、完整进程启动/CPU/RAM、远程往返或其他平台实机测量。performanceGatePassed仍为false。该源码启用可选截图的完整383项应用回归随后已终结：382PASS/1SKIP/0FAIL，sourceUnchanged=true，唯一跳过为Windows真符号链接权限。证据为layout-cache-port/full-application-summary.json；该结果属于布局缓存接入后的冻结源码，不能当作后续工具栏修改已重跑全量。未提交、推送或运行Actions。

## 短段落缓存接入后的本地项目切换对照

仅 indexed、非密码、无 IME preedit 且不超过4096字节的段落复用固定MyGo已有System.Layout；字符串自有、原LRU/字节/条目及过期预算均保留，不缓存UI/终端或整个文档快照。先以overlay运行相同100次操作的前后ABBA24有效样本：ProjectSwitch3.740807→2.601264ms（-30.46%，B/op -49.95%），TypeFrame2.532185→2.491902ms（-1.59%，变化较小，不作显著性结论）。source/candidate/module/resource指纹保持，完整逐样本在project-switch-port/fixed-abba-summary.json。

候选复制固定MyGo完整UI/text并使用overlay：703顶层，701PASS/2SKIP/0FAIL；跳过仍为字体引擎条件TestGlyphShades和仅macOS的TestEmacsKeys。新重建/私有文本/真实caret、Tab/CJK/emoji/双向/换行、IME与外部改变用例先跑旧实现再跑候选，均通过。完整编辑器57/57、相关应用32/32及根项目/运行库标准vet通过后按基底哈希复核接入；实际新增UI用例与vet又通过。原始全量测试并非全部复制入生产第三方目录。

接入后九场景四批Mayoi/MANA/MANA/Mayoi，108/108有效；每场景每产品6样本、200ms动态迭代次数，source/reference cmd/internal/module files与生产第三方/资源指纹保持，全部exit0，无失败/跳过/清理错误。该跨产品数据与上述固定100次同产品数据分开解释：
| 场景 | Mayoi 中位 ms/op | MANA 中位 ms/op | 变化 |
| --- | ---: | ---: | ---: |
| IdleFrame | 0.768054 | 0.821021 | 6.90% |
| IdleFrameTabs/1 | 0.482129 | 0.425401 | -11.77% |
| IdleFrameTabs/10 | 0.591044 | 0.594602 | 0.60% |
| IdleFrameTabs/30 | 0.816307 | 0.889267 | 8.94% |
| ScrollFrame | 3.511496 | 3.210407 | -8.57% |
| TypeFrame | 3.975220 | 3.436018 | -13.56% |
| WrapScrollFrame | 3.531896 | 3.346259 | -5.26% |
| WrapTypeFrame | 4.400813 | 3.623082 | -17.67% |
| ProjectSwitch | 3.418754 | 2.869324 | -16.07% |

本轮项目切换中位数已低于参考，三个空闲场景仍高0.60%至8.94%，performanceGatePassed继续false。保留原先项目切换+16.16%的历史数据，不能混作相同源码或互相抵消。没有显著性检验；MANA952x638与参考952x639、gutter/padding及额外UI/异步功能不同，仍为headless诊断，不证明GPU/物理输入、完整启动/CPU/RAM、远程往返或其他平台实机性能。原始日志/哈希/样本见project-switch-port/editor-abba-summary.json。


## Windows 原生进程启动与空闲资源对照

当前实际菜单批次程序 E0429564E53BF85D1F6B83EDC487072776B4BB3D159299824FD2DCE24FBB98EA，与固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff的Windows本地参考程序0B2692D43EF106ED59881167B07F72FE1014A7E2524660AB0059D868D0FC8398比较。参考以同一Go1.27.2、trimpath、-s -w -H windowsgui构建，未改参考生产源；MANA使用实际mana_bundled分发。首次把native Windows进程观察与此前headless帧测试分开登记，不借旧帧数据证明启动/RAM。

native-performance-port/native-v2-summary.json：Mayoi/MANA/MANA/Mayoi重复三次，共12/12结构有效样本，每产品6次；全部正常exit0、Job内子进程退出后active=0、二进制/探针/夹具/index/HEAD哈希保持。两款程序都显式打开同一Git仓库与26KB左右的Go夹具；独立APPDATA/LOCALAPPDATA、Mayoi数据目录和MANA --state，匹配dark/monospace13/weight400/lineHeight1.55、关闭自动保存。UIA读取DocumentRange确认相同唯一标记且没有No Folder Open，确认实际工作区/文本已加载；OS客户区统一1280x860、DPI96。观察后等待8秒，再采样约5秒CPU和主进程内存。

WindowDetected是进程创建到真实主窗口出现且响应的外部轮询时间；TextDetected包含只读UIA探针启动与查询的上界开销，不等同于精确首帧呈现或物理输入可交互时刻。默认titlebar/菜单处理和额外功能不同，文件系统/字体缓存未冷启动。内存是GUI主进程private commit/working set及这段生命周期的peak；不是进程树/GPU/合成器总内存。进程树CPU由创建后立即分配的Windows Job累计，采样包括后续Git等短生子进程；不保证分配前瞬间的startup子进程计入。UIA探针是独立后台进程，不计入编辑器Job。

CPU只比较两边各4个稳定后台样本，前台和mixed原样保留，不混入后台CPU。窗口/文本与内存保留全部6次，范围和3秒级长尾（两产品都有）见原始数据；不删异常值、不作显著性结论：
| 指标 | 固定 Mayoi | MANA | 样本范围 |
| --- | ---: | ---: | --- |
| windowDetectedMs | 132.948 ms | 316.088 ms | all six per product |
| textDetectedMs | 578.777 ms | 751.327 ms | all six per product |
| privateBytes | 120.695 MB | 116.988 MB | all six per product |
| workingSetBytes | 84.367 MB | 80.990 MB | all six per product |
| peakWorkingSetBytes | 87.116 MB | 83.548 MB | all six per product |
| idleCpuMs | 70.312 ms | 46.875 ms | stable background only |
| treeIdleCpuMs | 195.312 ms | 46.875 ms | stable background only |
| treeIdleOneCorePercent | 3.863 % 单核 | 0.928 % 单核 | stable background only |

本轮启动两个观察点仍慢，fullPerformanceGatePassed=false；CPU/RAM中位数较低不能抵消启动差距。启动观察范围：Mayoi窗口107.702～3075.333ms、MANA277.991～3569.023ms；UIA文本Mayoi533.763～3489.966ms、MANA681.304～3992.844ms。未证明冷启动、精确首帧、物理输入、GPU、所有进程树内存、多终端和远程或Mac/Linux实机性能。

诊断/无效数据另存：最初隐藏窗口策略及要求六菜单栏作为共同判据都不适合参考；MyGo的captionless窗口使用Alt/F10 popup，GetMenu为空是设计，不是参考没有菜单。旧PowerShell禁止脚本执行，未更改策略，改用本机.NET Framework编译的只读UIA程序；其首次旧编译器相对路径失败已修正。随后发现参考试测为Loose file而MANA为project，正式数据统一仓库。第一批正式采集因在菜单布局稳定前归一化尺寸而第二样本无效，整批不计；v2在文本证明后等待菜单布局稳定再统一尺寸，全部有效。失败日志/旧数据保留，不混入12样本。

另有单次GODEBUG inittrace/Git Trace2与忽略目录overlay分段构建，只用于定位，不计入ABBA。一例诊断在偏好/会话读取后的约9.740ms至before-App.Run约292.681ms之间停留约283ms；代码路径包括main中同步folderLookup.resolve→resolveFolder→git rev-parse --verify HEAD。包初始化约28ms，单次带日志诊断不能直接当正常程序的阶段占比。下一步细化并优化窗口出现前的仓库能力检查，保留物理目录/旧别名/会话创建与回滚保护；生产Go源码和分发未因本批测量修改。
