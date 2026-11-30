# Mayoi 来源与复用记录

2026-11-08 macOS alpha：新增MANA自有可复现构建/ZIP校验/本机验收脚本与alpha专用状态、原生UI路径配置；沿用既有原生smoke及布局恢复，不更改普通版本目录、会话格式或回滚范围，无新上游实现/依赖更新。固定Ghostty提交 befcdfd2c3a1cb24d9ec886e93c95b2b5daa7028 的LICENSE逐字节保留于licenses/Ghostty-LICENSE.txt，SHA-256 386211873e5b7a02f663ae4d7adf96285999f91608f8f9f31fecfd0f4095e6f1，来自此前已校验完整分发；原MIT/版权保持。构建和实机范围见docs/macos-alpha-validation-20261108.md，不把arm64交叉构建写成M系列实机通过。

2026-10-26 Intel Mac本机接手：固定Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`、MyGo `f58e5a0d8ba9`、Ghostty及依赖不变，无新上游源码导入。MANA自有localization标签表对纯文本省去通用Catalog格式化，含ICU语法继续使用已引入的MyGo ParseMessage/Format；五语言逐项等价和fallback回归保持。MANA自有review/cache.go预先统计并分配合成数组，保持原导入Build/行模型、输入顺序、重复layer/path、折叠及旧缓存不可变性，不改忙读取节奏或HEAD/缓冲/过期保护。既有Mac测试夹具修正物理临时路径和⌘键前提，保留原失败；MIT/原版权均保持。原生smoke、相关回归、初始化与SCM独立样本及明确限制见[本机开发记录](docs/macos-development-20261026.md)。本地开发，不提交、推送、部署或运行Actions。

2026-10-24 main交付补验：仅调整MANA自有internal/updatetest/self_update_windows_test.go，让既有实际更新测试复用MANA_PACKAGE_TEST_SOURCE显式选当前分发资源，未设置时兼容旧路径，无效显式目录拒绝。更新引擎/产品代码/会话格式/回滚保护未改，无新上游源码导入，固定来源与MIT保持。最新源码实际更新/重启、普通包6次布局恢复、构件/CLI13项、应用4项各3轮、监听器3轮及root/更新标签vet通过；既有799项全量保持其原范围，未推送或运行Actions。详见docs/windows-release-followup-20261024.md。

2026-10-24 菜单多语言：复用固定 MyGo f58e5a0d8ba9 的 Catalog/CLDR/原生 locale API，节选其英文、简中、繁中 JSON 的原生角色翻译；MANA 添加日语、西语及命令翻译，不导入新的上游 Go 实现。原始路径、SHA-256、修改、MIT版权见 [catalog 来源](internal/localization/README.md)，测试与实机范围见 [多语言记录](docs/localization.md)。

当前待办以[未完成清单](docs/remaining-work.md)为准。本页保留方案或按批次的历史来源/验证，其中旧待完成不作为当前状态；不改写原失败或来源。

2026-10-23 Windows重复使用验证：新增MANA自有internal/changes/lifecycle_test.go及scripts/test-windows-package.ps1；复用现有应用项目关闭、重开和终端范围保护测试，不导入新上游源码或改变编辑器/会话/回滚实现。Mayoi/MyGo固定来源与原MIT/版权保持。两真实worktree12轮监听/外部保存及源/两会话HEAD/index保持通过，changes5项通过，三项应用用例各五轮通过，根vet通过。既有固定ZIP36文件校验后实际解压运行普通原生smoke通过；四类负面包验证拒绝，无上传或系统安装。生产源码/资源与上一434项候选保持，未重跑全量或新构建，不声称多日真实使用/无泄漏。详情见docs/windows-use-validation.md和docs/validation-local-stage.md，无提交/推送/Actions。

2026-10-23设置恢复收尾：沿用固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff的internal/settings/settings.go及既有MANA PersistPrefs适配，保存前增加与原JSON加载器相同的类型解析；MANA自有persiststate.go不再仅json.Valid，改为按State解析原内容，拒绝覆盖无法加载的数据。无新上游源码导入，不增加字段/依赖，不改正常存储格式，旧MIT与版权保持。先复现7子场景原文件覆盖，再通过settings19项、应用新2项及冻结源码434项全量（431PASS/3SKIP/0FAIL，902.972秒）；两截图补验通过并查看。构件/CLI13项、根vet、四目标构建/Windows原生smoke及当前源码真实签名更新重启通过，精确集合及源指纹保持。手动Actions体积门槛从过时21MB改为用户现行30MB，未运行云任务。详情见docs/validation-local-stage.md，公开发布门槛见docs/release-readiness.md；无提交/推送/Actions。

2026-10-23后续Windows恢复收尾：仅修复MANA自有internal/agent/config.go的固定临时文件覆盖问题，改用CreateTemp/Close/Rename并清理自有文件，不删除未知恢复数据，配置/会话格式保持。新增MANA自有internal/instance/crash_test.go，真实强制退出验证内核锁接管/旧端点/兄弟实例保护；无新上游源码导入，固定Mayoi/MyGo/原MIT版权与原生库保持。失败先在正常权限复现，15项模块、10项应用（VT补验）、13项构件/CLI及vet/四目标构建/Windows原生smoke通过，当前源码实际签名更新/重启再次通过。Mac A/B已返回候选约+4.76%，不采用；无需重测。详细证据见docs/validation-local-stage.md及docs/macos-scm-profile.md，无提交/推送/Actions。

2026-10-23 Windows交付收尾：新增MANA自有cmd/mana-package及测试，使用Go标准archive/zip与debug/buildinfo制作完整便携包；没有导入新的Mayoi/MyGo实现，固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff和MyGo f58e5a0d8ba9保持。Windows Ghostty SHA-256直接核对既有plugins/terminal/mygo-plugin.json，不修改原生库。构建元数据增加程序散列，旧字段保持，未改会话存储格式。新增CLI真实分发测试调用既有InstallPath/UninstallPath和Windows隔离注册表，原MIT/版权保留。构件校验、解压普通smoke及根vet通过，完整内部回归323PASS/13SKIP/0FAIL；新CLI构件测试另完整模块10PASS，应用432项没有本批重跑。详情与失败边界见docs/windows-distribution.md和docs/validation-local-stage.md。仅本地，无签名身份、公网发布、提交或推送。

Mac SCM后续排查：相同输入读回跳过模型重建的隔离候选12项相关回归及根vet通过，但4线程12样本仅约-1.83%、范围重叠且分配略增，未接入。原产品源码与此前Mac程序保持。现复用原始MANA/固定Mayoi二进制，另带Go1.27.2 pprof及完整许可制作单场景CPU诊断包；43文件内容/执行位读回、脚本语法/模拟漏样本拒绝通过，Mac调用栈尚待运行。无新上游源码导入，不根据局部结果宣称修复Mac差距，详见docs/macos-scm-profile.md。

2026-10-23 用户Intel Mac完整基准已返回coverage PASS（16入口/21场景/252样本），不再属于待运行。SCM状态帧中位2.416对Mayoi0.868ms，约2.78倍且范围无重叠；项目切换/SCM滚动及部分查询也有差距，性能等价未通过。仅收到最终三位小数汇总，原始样本/环境/profile未取得，详见docs/macos-performance-results.md；Windows结果不外推到Mac。

下一项Mac配合为同版本性能对照，而非重复功能验收。预编译测试包含固定Mayoi/当前MANA八个Intel测试程序；脚本要求16入口/21场景/252样本，完整模拟集合通过、漏样本拒绝，55个ZIP文件内容/Unix权限读回通过。尚未在Mac执行，不宣称性能等价，原许可和既有基准清理适配保持。包与集中步骤见docs/macos-performance-validation.md；本地开发/测试，无提交、推送或Actions。

2026-10-22 当前源码完整性能队列完成：固定Mayoi16入口/21场景/252有效样本，精确计数、零失败/跳过/清理错误且源码保持。九编辑场景本批中位均较低；SCM状态帧+0.22%（范围重叠），高亮+11.34%、一个模糊查询+4.82%和SCM空闲+0.56%仍保留，不宣称全面等价或把不同批次拼成累计提速。无产品源码更改，无新上游导入，原MIT保持。新Mac脚本复用原基准的预编译程序，实际Mac性能待独立运行；详见docs/performance-current-cohort.md。

2026-10-22 Intel Mac实际自更新/重启通过：用户返回完整 Native macOS signed update/relaunch PASS。报告目录 `/private/var/folders/v9/djcvb6692pq81ndbdyzfvlt80000gn/T/mana-mac-update-25243540`；PID12270→12429，版本0.42.1，feed与归档下载各1次，passed=true。原生更新窗口、脏缓冲阻止退出、取消保留、保存后重启、状态锁释放均为true；驱动确认文档/会话恢复及源/兄弟快照保持，工具确认完整分发逐文件核对及独立进程组清空。依据用户实机输出，不是交叉编译推断。此前“Mac实际更新待验”由本结果补充；不扩大为Apple签名公证、公开更新服务、物理点击或全部Mayoi性能通过。

Mac更新验证准备（2026-10-22）：复用固定MyGo f58e5a0d8ba9的原更新引擎与既有MANA诊断驱动，只在mana_update_smoke标签增加隔离.app目录布局；新增自有internal/updatetest/macprobe工具及签名篡改/文件集合/结果证据测试。无新上游源码导入，原MIT/版权保持。工具三项、布局一项七场景及root/Darwin vet通过，Windows实际更新E2E self-update-real-577011148再次PASS（PID5292→37280、feed/download各1）。Intel双版本本地包已交叉构建，43个ZIP文件内容和执行位读回核对；Mac实际更新仍待运行，不改普通分发、不推送、不启用公共渠道。详见docs/macos-update-validation.md。

2026-10-22 用户 Intel Mac 实机补验：完整包 `MANA-Code-Intel-Mac-20261021-220603-SCM-Startup` 的40项文件校验全部OK，`bash ./test-macos.sh` 返回 Native macOS smoke PASS，报告目录 `/var/folders/v9/djcvb6692pq81ndbdyzfvlt80000gn/T//mana-code-smoke.Sbkf7P`。双Ghostty、真实bell/notify、后台提醒、自动diff、hunk/撤销、源目录/兄弟会话保护、多窗口与恢复等报告项通过；随后 `open "./MANA Code.app"` 启动成功，用户初步检查功能可用。A/B diff单次观察均736ms，不作性能结论。未单独返回本轮environment.txt，未逐项确认菜单、中文IME或截图粘贴；Mac实际自更新/重启、签名公证、Apple Silicon和Linux实机仍未验证。此记录补充此前新bundle待验状态，不改写历史构建/测试日志或已测试ZIP。

MANA Code 第一期以 [Mayoi](https://github.com/sorrycc/Mayoi) 为功能与实现基线，优先复用已有代码和测试，再进行产品适配与跨平台修复。

## 固定基线

SCM/启动优化实际批次补充：完整应用编译清单431项精确一致，428PASS/3SKIP/0FAIL（1457.881秒）；两按需截图项随后显式2PASS并实际查看，不改写原SKIP。核心原并行junction夹具失败保留，无源码/超时改动隔离physicalpath包4PASS，根因未确认；其他七模块90PASS、正式lexer5项/344语料及标准根vet/既有例外lexer vet通过。当前真实Windows签名安装/重启再次通过，self-update-real-4127864127，PID36168→36632、0.42.1、源/兄弟保护与正常退出保持。

普通四架构构建及Windows原生通过，报告native-smoke-scm-startup-followup-20261021-220321.json，程序SHA256 3F996B7433B20790749605AE10C2BAA74787B7659DFD52CEECEDB5E93C6FF2AB，输入散列一致。Intel.app ZIP 8B5A992077F7A775E79F5C9D0538135B5649C8B06231BC12C1042ED1F7912B99（40文件内容/Unix模式验证）已备妥，尚无新Mac运行结果。完整范围/失败与重测证据见docs/scm-startup-performance-stage.md；不声称全部性能或全平台通过，无提交/推送/Actions。

SCM/启动后续本地优化：固定Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 的scm.go既有按钮/状态适配继续保留；cmd/mana/scm.go、scm_selection.go按不可变状态快照复用批量按钮显示结果，原scmBatchAvailable逻辑及实际Git写入/脏缓冲/恢复记录检查不改，新增scm_availability_test.go。无新上游源码导入，原MIT/版权保持。相同六项Git/UI回归及两边根vet通过，候选额外快照切换测试通过；固定2,000/1,999夹具18完整帧样本，中位旧MANA0.856509/候选0.818483/Mayoi0.766825ms，范围重叠，未声明稳定提速或追平。接入scm.go SHA256 D7625CDE4C9F0C4C1EB562F0F7BE2C6352F9609830AB459272E1BD2F59B764E1。

启动侧仅改MANA自有third_party/chroma-lexers/compressed_fs.go，复用关闭的gzip.Reader工作空间；每个活跃文件独占，关闭时先断开引用，避免重复关闭将其他流归还。Chroma v2.27.0/a6d00fe2cdfc88da0b91396e577da16c75c9c7fb的279份XML原字节、手写规则、原注册/token化引擎与MIT/COPYING不改。新增reader_lifetime_test.go及目录README说明，没有复制新Chroma/Go实现。两边同五项顶层、279资源SHA/配置/规则及344原始语料子用例均通过，嵌套模块沿用位置式Rule的vet-composites例外，根vet保持标准。compressed_fs.go SHA256 E405FDA634F449320BDFECA45F236C7EC3FB1698810224F2A48DE08F10AC7CD8。

独立12注册诊断中位24.986574→12.625847ms、分配14,524,527→3,054,287B/op；普通Windows三方18窗口响应观察中位Mayoi108.52045/旧MANA137.58085/候选121.9189ms，正常退出/Job归零/二进制与源码及HEAD/index指纹保持，范围/长尾全部保留。此协议不使用UIA，不证明文档就绪；首轮Hidden参数无可见Mayoi窗口的无效批次完整保留，统一Normal后的v2独立记录。完整应用回归、四平台分发及Windows原生验证范围另记，不借旧252性能样本或旧Mac裸程序PASS证明当前完整性能/新.app。scripts/test-macos.sh仅新增完整.app路径选择与环境报告，Bash语法检查通过，Mac实机待验。详见docs/scm-startup-performance-stage.md；无提交/推送/Actions/付费请求。

本轮行diff空间优化实际验证补充：六核心模块81PASS、真实hunk事务9PASS、应用59PASS及组合暂存确认1PASS，共150PASS/0SKIP/0FAIL，根vet通过；原汇总大小写枚举驱动失败保留，按原Go正则修正静态枚举后精确一致，不重跑原批。普通四架构构建和Windows原生smoke通过，源码/输入散列保持，Windows程序CFB85BBC1D3B9B00E426210BC2518AC78C27E876D5797E80D509F80E015EE044，报告native-smoke-linediff-capacity-20261021-210018.json。Mac/Linux仅交叉构建，旧全量/全性能证据保持各自范围，无提交/推送/Actions；详见docs/linediff-performance-stage.md。

行diff回溯空间本地优化：基于固定Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 的internal/linediff/linediff.go，原件SHA256 F61C210A3A8695735D5A5323B9A723084AE28564316678CED41BE6A67AE16DC7；接入前MANA仅四行来源声明不同，规范化换行后已逐字核对。本次不导入新上游文件，只在既有internal/mayoi/linediff/linediff.go的backtrack预分配最短脚本长度，Myers搜索/取舍、回溯、hunk/marks、上限和回退保持，保留原版权/MIT。接入SHA256 ABB239A708EA41D2CC969EEF73D8B7B92E839C39BCB7366D6B6855D30C3E0781；新增capacity_test.go验证10万行稀疏修改的精确hunk、单组应用、反向恢复与行标记，上游原测试不改。

原实现/候选同六项核心回归和vet通过。固定原BenchmarkLinesLargeFewEdits与补充64/2000行、词级诊断三方72有效样本，源码/输入散列保持；原10万行中位旧MANA0.557417/候选0.437249/Mayoi0.575980ms，分配458440→246736B/op、36→15allocs/op。短输入部分范围重叠，无统计等价/整体UI性能通过声明。正式源码逐字复制已测候选，诊断bench留在忽略目录；接入后实际回归与分发范围另记，详见docs/linediff-performance-stage.md。无提交/推送/Actions。

此前SCM比较结果改动接入后，实际相关应用62PASS、完整workspace/sourcecontrol66PASS/4平台能力SKIP/0FAIL及根vet通过；排队状态身份与真实读取节奏两项新保护测试已纳入正式源码。普通四架构构建/Windows原生smoke通过，构建期间完整输入快照及五个接入文件散列一致。Windows程序SHA256 7EABF2B8BBC7CAD0716911085C33C81005A5D8B4393D54A5B592BDF94CFEF2D2，报告native-smoke-scm-equality-20261021-204402.json。详细路径/测量/体积与跳过项见scm-performance-stage.md及validation-local-stage.md；Mac/Linux仅交叉构建，本轮不扩展旧Mac结果。无新增上游文件导入、无提交/推送/Actions。

SCM状态比较结果本地接入：在固定Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` git.go/setStatus既有适配上，cmd/mana/scm_status_projection.go 返回只读相等结果和行；scm.go仅在发布基准仍相同时复用，否则保留原完整比较。statusRead、历史重建、关闭/仓库代次/目录身份与原回滚检查不改，不增加持久化字段或导入新上游源码，MIT保持。scm_performance_test.go只随生产API适配调用，原2,000文件/1,999差异夹具与计时范围保持。候选/原实现同五项回归及vet通过；三方18有效样本中位Mayoi0.724839/旧MANA0.847090/候选0.794187ms，分配120045.5/41251.5/40924B/op，范围重叠，无统计等价/全性能通过声明。

另一个惰性disk epoch候选虽通过原13项并有局部12样本和整帧18样本，但补充排队读取节奏探针原实现PASS/候选FAIL，改变合并时机，未接入。只读结果三份源码按已测字节接入，新增排队发布和实际读取/节奏保护测试；接入后的扩展回归与分发结果另记。两轮原始/失败记录均保留，无推送或Actions。详见docs/scm-performance-stage.md。

真实进程更新验证：沿用固定MyGo f58e5a0d8ba9 的Updater.Check/Install、原生session.Respond及login.go Relaunch→app.go finish→updater.go relaunchNow，不复制或替换更新引擎。新增MANA own cmd/mana/update_smoke*.go 与 internal/updatetest/self_update_windows_test.go，SDK的plugins/updater/mana_smoke.go只在mana_update_smoke标签提供当前会话观察和原Respond桥；普通分发不编译此入口。主程序原插件注册移动到等价默认包装，并在现有状态保存OnQuit之后注册owner.Close，保留defer兜底，修正MANA独立实例锁晚于SDK重启释放的竞争。无新上游源码导入，原MIT/版权保持。

首轮真实进程测试因未触发既有Files延迟恢复而超时，报告同时证明LockReleasedBeforeRelaunch=false；原失败构件self-update-real-4251427273保留。驱动改用既有Files操作、实际主程序修复锁时序后，self-update-real-2741244964通过：PID18256→17756，0.42.0→0.42.1，feed1次/归档1次，真实原生窗口、脏退出阻止/取消保留/保存重启、恢复文档及源/兄弟快照均通过；安装散列/VT/许可证、新进程退出回调与Job归零通过。24项相关回归/vet、普通四架构完整构建和Windows原生smoke通过，普通程序以exit2拒绝测试参数。MyGo原生按钮同处理器被程序调用，不宣称物理点击通过；Mac更新、公开发行和签名公证仍未完成。

原生更新发布适配第二批：复用固定 MyGo f58e5a0d8ba9 的 cmd/mygo/updates.go（原导出 SHA256 50E5BF75FA25020795AA2DB3DA0E1DBD557528079C42CB2E7DF2AEE346C16369）writeArchive/writeSigned，窄适配到 third_party/mygo/cmd/mana-update-release。使用原 Manifest、Sign/Verify 和 archive writer，不上传、不生成生产密钥。原 updater_test.go（49F43A465829E793034747935C64B372124DAD1302A53EE934F4A81CCCEDD33B）和 internal/update/update_test.go（1672A35B2846D5DF1C7E0904E9F39A64BDC5FC5B54859CF80DA9536BE92C59F5）逐字恢复；导入前 root updater.go/internal update.go 与固定源一致。原 internal/update/update.go SHA256 26DED2FB439CEDA9EAF1FF09771658FD0377FC6FA2FADF6D5A2AF0AB839AABCD；现增加显式可执行路径的窄包装，仅补跨Windows打包的POSIX x，旧WriteArchive语义保持。版权/MIT保留，详见MANA_PATCHES.md。

主程序仅增加版本注入/App.SetVersion，保持原App.Name；构建脚本支持生产模式/显式HTTPS feed及公钥/未签名Mac bundle。固定更新测试、新四目标归档/错配拒绝及真实发布工具→原安装器loopback互通、根与工具vet、六项应用回归通过；临时测试密钥不生成生产凭据。四架构生产模式构建及Windows原生报告PASS；原runner因运行中更新MANA_PATCHES.md在最终快照校验失败，保留失败并逐路径确认只有说明变化和后加测试，未将exit1改写为exit0。Mac配置夹具仅构建，不启动、不分发。用户新设30MB上限，约25MB不再阻止功能推进。公开服务、实际MANA自更新/重启与Mac bundle实机仍未完成，无推送/Actions/付费请求。

原生 updater 首批本地接入：固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 的 `cmd/mayoi/main.go`（本地导出 SHA256 744985678DB3D41595B73D3DDDC8F7292CF28F0BA237CBA1C5DAE535A3CA9919）注册 native.Plugin，`cmd/mayoi/commands.go`（CBBB0DDFE1360EEC8CC76F6D00BE2010822C31A4E2F199B427DC921472BEDE2F）按 Enabled 将更新菜单置于 Mac About 后或其他系统 Help 内。已适配至 cmd/mana/main.go、native_menu.go，平台菜单小函数便于测试启用/禁用分支。直接复用已固定 vendored MyGo plugins/updater/native，不改其源码、不使用 Mayoi feed/key；原版权/MIT保持。

六项相关回归及根 vet 通过，首次新增测试因 MenuRole 类型不匹配编译失败，改正测试类型后通过；未绕过菜单检查。四架构完整构建和 Windows 原生 smoke 通过，证据在本地 native-updater-integration/native-validation.json；原生程序 SHA256 2ED60D08167A5646D727D69D54FEF06D2E7EB18B3D2C469428410139BFF58E70。完整分发增加到 Windows 24.738 / Intel Mac 24.471 / arm64 Mac 22.566 / Linux 24.189 MB，未满足约20 MB预算；体积来源仍待量化，不根据静态依赖就认定 WebView 是全部原因。无发布 feed/签名配置或实际更新安装证明，Mac 旧 PASS 不转用于此新包。无提交、推送或 Actions。

Intel Mac 修复包后续实机结果：用户返回 macOS 15.7.9 同机完整原生报告和脚本 PASS，真实双终端、bell/notify、明确确认提醒、自动 diff、hunk/撤销及源目录保护均通过。无新上游导入，原许可保持；原失败记录保留。菜单、IME、截图粘贴等人工检查仍未执行，不据自动 smoke 宣布完整功能/性能或其他架构实机通过。详见 docs/macos-intel-validation.md 与 docs/validation-local-stage.md。

Intel Mac 演示目录修复（2026-10-21）：仅修改 MANA 自有 demoAgent 的 cwd 校验，从路径文字比较改为 os.Stat/os.SameFile 的真实目录身份比较，兼容 /var 与 /private/var 等别名；托管 worktree 与 Demo baseline 验证保持。smoke 的 stage 2 失败报告增加终端正文。新增真实别名、不同目录、缺失路径和文件拒绝回归，四项相关 Windows 测试及根 vet 通过。没有导入新上游源码或改动 MyGo/Ghostty，MIT/版权保持。首次 Intel Mac 实测 stage 2 失败，尚未证明本缺陷就是该次退出根因，后续实机结果另记；旧全量和性能证据保留其原快照范围。

未变化锚点的副本优化（2026-10-21）：复用已从固定Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` review.go 提取的Note.Relocate/Follow/Clone。仅在原预算允许、无相关脏快照的同步路径，用同一个只读Relocate判断坐标/Outdated是否变化；没有变化则避免旧流程会丢弃的深复制。任何一条变化仍深复制全部评论并调用原Follow循环，所有后台任务亦保留原深复制、model/generation检查与预算。未引入定位引擎/缓存或新持久化字段，未新增上游代码导入，MIT声明保持。接入review_follow.go SHA `8E37095D061BC298AB6B0B926132F58263544F2857D79B66799495AC330C73E5`，扩展review_follow_budget_test.go验证变化旁的稳定评论也保留独立切片。

正式实现与候选同19项回归及vet通过。首个整份值复制候选18样本虽减少分配但耗时中位数+5.25%，未接入；直接Relocate候选的独立18样本中，Mayoi/当前MANA/候选中位0.813/0.748/0.740 ms，分配117,183.5/164,031.5/120,637.5 B/op。候选分配约-26.45%、耗时中位约-1.16%，范围重叠，不宣称统计等价或全部性能通过。额外移动场景只比较两种MANA，12样本中位0.769/0.752 ms，分配均约165 KB/op；每次必须完成实际已加载评论的重新定位。最初误选未加载末条评论的无效诊断无有效样本，保留日志；原2000文件/1999差异/200评论夹具及原基准不改，视口内实际可定位评论为1条，不把200条数据说成200条都已加载。实际源码/分发范围另记，旧424项仅覆盖接入前快照。

实际接入后19项及标准vet通过，新四架构完整分发与Windows原生smoke通过。当前425项完整应用回归终态424PASS/1Windows真实符号链接权限SKIP/0FAIL，exit0，精确用例集合及完整源码前后指纹一致；原始证据在本地review-unchanged-direct，分发在review-unchanged-stage。Mac/Linux仍仅交叉构建，不据此声明平台实机或全部性能完成。

后续当前源码全部16基准入口/21场景/252有效样本完成，保留固定夹具、双边源码与完整应用已测清单，原始证据final-performance-20261021；SCM状态帧本批中位+11.22%，没有宣布全部性能完成。只在忽略目录准备既有git.go/setStatus派生逻辑的单次比较候选及同生产API的基准适配，保留发布基准变化时原重新比较保护；双方同五项回归及vet通过，但12样本未证实收益（中位+2.60%、分配更高），未接入。没有新增上游源码导入，版权/MIT保持；正式源码、425项测试集合和分发指纹不变。

提醒显式处理本地接入（2026-10-21）：`cmd/mana/attention.go` 为MANA自身注意力扩展（SHA `8A617C2BD6D1BD3CFF7CC4B00A7BBF5E7131813B6A48CFCD1804F65383B07551`）。沿用已有终端身份、项目/窗口拥有者、列选择和焦点处理器；agent与独立shell在查看、标签切换、Next Attention后保留提醒，队列稳定遍历仍开放的拥有者，跳过关闭目标。编辑区终端在原列显示，不改标签顺序、锁栏或底部面板状态；确认通过终端工具栏与 `session.markTerminalHandled` 命令，会话卡片的原聚合确认保持。新增游标仅为内存字段，不改旧会话/设置存储格式，不以普通bell推断任务完成。

本批新上游导入仅为固定Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` `cmd/mayoi/icons.go` 的 `iconCheck` SVG路径，原样复用到已有 `cmd/mana/icons.go`。原Git blob为 `0ed572a638803e5ba17e9f343a9db21ab80e4db5`，原始LF字节SHA256 `7FB77E3CAF30EB2833B29CAD8642561CCA36410F358356A265D34D689BD53B19`；本机导出快照SHA `D8A14910F2BE00FB4A32421EC372A1CDB0767A15477E80AFFC31A6DE760051B9` 仅为CRLF换行差异，归一化逐字一致，实际复制路径另与原blob核对。既有版权、MIT/ISC及Lucide/Feather许可保持；不把MANA队列逻辑称作新导入Mayoi通知代码。

候选与实际各31顶层相关回归及标准vet通过，含跨共窗/分窗循环、查看保留、显式单终端/会话确认、外来/关闭目标、原列/锁栏/VT/私有正文保持、命令与自定义快捷键。完整交互检查640/1200 DIP，360仅超出原生640下限的确认控件压力检查；早期裁切标签点击、测试按键类型和未等待消息派发的失败日志保留。首轮Windows原生在stage38因旧测试假定shell优先而失败；驱动随后改为遍历真实待处理队列、检查所有计数不减少再显式确认，实际31项及vet再通过，原失败包保留。

额外复现了排队确认快捷键切换到另一终端后误清提醒的问题；沿用已导入Mayoi keymap.go/MANA keybindings.go的终端捕获与迟到检查，只让 `session.markTerminalHandled` 即使从编辑器触发也绑定当时终端、VT和generation，不改变其他命令/宏的原判断。接入keybindings.go SHA `50C4BD50D06589C34158595F645F6126D633BB1A4639635FAB519694896411CB`，新增同目录切换和替换进程代次检查。候选及实际各49项提醒/快捷键/宏回归、根vet通过；Windows新包native-smoke-attention-20261021-132925.json PASS，含真实保留/显式确认及原保护，源码与完整分发指纹保持。四架构分发和Intel测试包另记；当前424项全量运行中，Mac/Linux仍仅交叉构建，完整功能/性能未宣布完成。无推送、Actions或付费请求。

评论来源引用本地接入（2026-10-21）：在现有固定Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` review.go 派生定位适配上，`cmd/mana/review_follow.go` 的来源条目改为引用不可变 `model.Files[i]`，不再复制完整文件描述；保留全部同路径版本及顺序、Note.Clone/Follow/RelocateIn、预算、dirty snapshot和model/generation发布检查，原map分配方式不变。未导入新上游代码，原版权/MIT保持；正式源由A9354CAF…接入为 `300614484CF14C14CD3FC184946E77821CDE9A2F006FE09322309365C4205EA5`，与此前419项完整回归清单比较仅此一个文件变化。

先前“引用+按评论数预分配map”隔离候选18顶层/26含子回归及vet通过，三方18样本有效，但同文件大量评论时可能浪费map空间，未接入。窄候选保留原map分配，18顶层/26含子回归及overlay vet通过；同MANA固定200x/count3、ABBA四批12有效样本，生产/候选/基准/依赖指纹保持、各批exit0且无FAIL/SKIP。分配中位数199,024→164,044.5 B/op（约-17.58%），耗时0.807→0.780 ms、范围重叠，不作为显著提速或完整Mayoi达标声明。原始日志和候选保留于本地review-source-reference / review-source-pointer；实际测试与新分发结果另记，不转用旧419项为本次源码全量证据。

Intel macOS 分发（2026-10-21）：沿用当前已记录的 MyGo / libghostty-vt 依赖，不导入新的终端实现。darwin-amd64 原生库取自固定 `third_party/mygo/plugins/terminal/mygo-plugin.json` 的 Ghostty `befcdfd2c3a1cb24d9ec886e93c95b2b5daa7028` 构件，SHA256 `421e98d2683b39555209c59395655b4a217da0382e7669c92f6dff3949832664`。原生库逐字节保留，与全部许可一起分发；本地新增 `scripts/test-macos.sh` 和 `docs/macos-intel-validation.md` 作为隔离状态测试入口和实机检查说明。Windows 上的 Bash 语法、Mach-O x86_64 架构、ZIP 解压校验通过，仅为交叉构建和包完整性证据，macOS 运行尚未验证。

有预算的评论同步定位本地接入（2026-10-21）：固定Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` `cmd/mayoi/review.go` noteRows 在布局内对已加载侧调用原follow；原件SHA `209AC12946CA430F4E2094944F7E7FAAA04FF9D9FFA89E31761EE1918EFEE665`。候选保留已导入Note.Follow/RelocateIn及source路径筛选，只改变完成调度：至多256评论、按每个评论累计至多4096行/64KiB源和片段字节，在当前布局完成；同一路径的多条评论重复计入预算，不按唯一文件低估。相关dirty snapshot及超预算输入继续原worker，model/generation发布复核保持，不引入新定位或缓存引擎。

候选18顶层/26含子测试零失败/跳过通过，包含同布局完成、staged/working/old side、outdated片段、重复路径累计预算、UTF8字节、大量评论、dirty snapshot以及迟到generation/model；根overlay vet通过。首轮新夹具未初始化Session指针导致panic，修正测试初始化后原日志保留，候选生产逻辑不改。同步路径性能另用三方对照验证；发现MANA基准pump在完成时也补绘一帧，旧/新MANA同用修正等待条件，仍要求待定任务实际完成和评论可见；不删除原报告或以修正等待逻辑冒充产品优化。

后续三方固定200x/count3、Mayoi/旧MANA/候选/候选/旧MANA/Mayoi顺序18个有效样本完成，每产品六个；每批精确计数、exit0、无FAIL/SKIP/清理失败，生产、候选、基准及参考源码指纹保持。双方MANA共用修正后的等待逻辑；Reference计时体不改，既有生命周期清理在计时外。耗时中位数0.891/3.617/0.837 ms，候选相对旧MANA-76.85%、相对Mayoi-6.02%；分配117,179.5/277,791/196,043.5 B/op，候选仍高于Mayoi，未做统计等价检验或宣布完整性能达标。旧252样本与此前4.42–4.47 ms原始报告保留，额外测试帧成本不计作产品优化收益。

实际以原字节接入 `cmd/mana/review_follow.go`（A9354CAF57EDC0C8998DA4927B863920A528E14BBABCCA1E9C73A876E6EB0202），新增 `review_follow_budget_test.go`（27057BFF60A4F137E522AAE580B8CB1BA911AF6C023946C96F574E088C49BFB0），仅修改 `scm_performance_test.go` 的等待条件（29A472B0EE469986403AE5B7D9317CE991DABB9C1DF90FC6400DDCD919D6B03C）；没有改变原2000文件/1999差异/200评论夹具或完成断言。实际18顶层/26含子回归及根标准vet通过；随后完整419项应用回归418PASS/1Windows符号链接权限SKIP/0FAIL、1211.107秒、exit0，精确集合和完整源码前后指纹一致。三平台实际分发、Windows原生与Intel交叉构建另记。本地review-inline-budget保留候选、失败夹具、全部日志与清单；MIT和原定位实现不变，无推送。

评论定位索引本地接入（2026-10-21）：保留原Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 的review.go已提取Note.Clone/Follow/RelocateIn及既有MANA后台适配。先在忽略目录review-anchor-candidate验证，再以相同字节接入 `cmd/mana/review_follow.go`，让sources索引只包含克隆评论所查路径，同时保留该路径全部staged/working/history版本及顺序；不新增定位引擎，不缓存可能变动的模型，不删异步发布、model/generation复核、dirty snapshot或outdated保护。原生产SHA `74039051F5025F0D41F265DA9A3AEED4FBEC9659B77086CF979854B9DBB812AD`，接入SHA `7F577E55F4810971EACBD37923B7C45388BAA79714905CE38EFB03AE55D42838`；无新上游源码导入，版权/MIT保持。

完整固定基准16个顶层入口/21场景/252样本已测，仍不代表性能达标；ReviewLayout中位数4.420 ms相对1.141 ms。其后独立1000次profile含夹具/预热，alloc_space在sources追加处累计约774 MB，不将此值当作产品常驻内存；原始程序、源码清单及逐行报告保留于review-anchor-profile。候选现有16顶层及2子用例全部通过、零失败/跳过，覆盖历史/layer/脏缓冲/移动锚点/终端等，原评论核心与根overlay vet通过，生产/候选指纹保持。第一版验证包装器因将2个子测试算入顶层而误判计数失败；原始零失败JSON保留，另按16个精确顶层集合核对，无需重跑或改产品。上述为隔离候选阶段证据；接入及原生结果见下段，不据此宣布完整性能达标。

随后同MANA UI固定200x、四批ABBA共12样本有效，分配中位数1,050,270.5→309,850 B/op（-70.50%）、allocs5638→3821，耗时4.555→4.468 ms（-1.93%），范围重叠且未做等价检验；不称主要耗时差距已解决，不把此批当作新Mayoi跨产品比较。接入后标准vet及实际16顶层/18含子测试回归零失败/跳过通过（31.160秒）。与完成252样本的源码清单比较，只有review_follow.go一处变化；三平台分发与Windows原生验证另记，完整性能仍未完成。

基准输入修正（2026-10-21）：新增 `testdata/mayoi/editor.go.txt`，逐字节复用固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 的 `cmd/mayoi/editor.go`，26633字节，SHA256 `59f17e66cb50f3f8bf804374cd757c3d78fcf5b70b1ca122aaa62025e09a5325`。原文未修改，仅用txt扩展名避免作为产品包编译；同目录保留原始MIT LICENSE及版权/来源说明，gitattributes禁止换行转换。该夹具不进入原生分发。

`internal/mayoi/highlight/highlight_test.go` 的原基准相对路径在迁移后失效，且原代码忽略读取错误，可能测量空输入；现改为读取上述受版本控制的夹具并在读取失败或SHA不符时直接失败。保留原十次重复、初始化与逐次编辑算法，固定输入实际为7481个split行。`cmd/mana/performance_test.go` 同用该夹具及指纹检查，移除对忽略目录的输入依赖，缺失时不再跳过。未改生产高亮/编辑算法；旧高亮结果不能用作有效非空基线。

相关highlight/linediff/workspace测试及根标准vet通过；首轮沙箱中的workspace测试因临时Git配置写入权限失败，随后正常本机权限重测通过，失败未归因于产品。随后核心算法四批Mayoi/MANA/MANA/Mayoi对照共72个有效样本（六场景，每产品每场景六个），各批exit0、无FAIL/SKIP、输入及源码前后指纹一致；原件及日志保留于本地current-core-performance。结果与限制见性能文档，不将本批作为完整性能达标结论。

随后当前编辑帧/项目切换四批108样本完成，各批精确枚举、exit0、无FAIL/SKIP/清理失败，生产/测试/输入/参考源码前后指纹一致；本地editor-baseline-20261021-fixture保留原始证据。参考仅沿用之前记录的基准清理钩子，不改原计时体；该钩子在计时外等待现有IO并关闭高亮器，失败仍使队列失败。无新生产导入，不据headless数字声明全部性能完成。

原生窗口选项后续接入（2026-10-21）：仅修改 `cmd/mana/native_projects.go` 的 newPhysicalFrame 选项，复用固定Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` `cmd/mayoi/projects.go` newFrame 的1280×820新窗默认值及MinWidth640/MinHeight420。来源SHA为 `AC51650AA7A0811D3CAA3EEF258BFAA19D9C9C90E25181ADABB87B74E8143DC2`；保留原MIT/版权。StateKey、内容、窗口归属和运行库恢复算法不改动，未新增/更换状态格式；之前“保持1280×860初始值”只描述此前冻结分发。

Windows隔离探针读取本进程窗口的真实Bounds、DPI和WM_GETMINMAXINFO，证明旧版1280×860/无显式下限、候选新窗1280×820/640×420，以及旧版保存960×700在候选保持、320×300在候选恢复为640×420。探针仅在忽略目录替换诊断回调，明确隔离PathUserData，不进入产品；数据/程序和原始报告保留于window-geometry-port。仅改选项的候选另用原始未替换恢复回调执行分窗/共窗各两次，全部通过；现有相关36项及标准vet通过（84.257秒），不以诊断程序替代实际分发证明。

接入前底栏冻结源码417项完整应用回归已结束（1235.394秒）：416PASS/1Windows符号链接权限SKIP/0FAIL，精确枚举/完整源码前后指纹一致。接入后与该完整清单比较，仅native_projects.go发生上述窗口选项变化，记录full-source-diff.json；本批实际构建/原生检查另记。完整功能/性能及其他平台实机仍未据此完成，旧启动样本不转用于新几何。

窗口选项实际源码的标准vet、三平台完整构建和Windows实际分发原生smoke通过；程序SHA/字节见阶段记录。后续性能入口清点只枚举固定原测试16个顶层Benchmark和现有对应函数，没有新上游生产源码导入；原件与当前文件SHA在本地performance-coverage。原生性能首轮UIA暂不可用导致队列失败后，仅在独立忽略目录修正自有只读探针，原探针及失败样本保留，不改变MANA/Mayoi实现或降低文档证明；修订队列的结果与范围单独记录，不作为性能已达到的声明。

底栏实际接入（2026-10-21）：此前隔离候选后续已扩展并接入10份实际文件，指纹位于本地statusbar-port/integrated-source.json；此前候选/原生报告仅保留各自历史范围。`cmd/mana/workspace_status.go` 改编固定Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 的view.go statusVisibility/statusFit/statusBar、git.go branchLabel/branchMenu和viewer.go viewerStatus/sizeText；`internal/mayoi/editor/status.go` 为原文档状态与格式操作的窄封装，重用columns、reindent和highlight.DisplayName，不引入新编辑/历史引擎。原MIT及版权保留；五个原件的SHA在statusbar-port/upstream-source.json。

main.go接入状态行，git_metadata.go在既有worker/取消/身份发布管线中按元数据变化读取分支状态，保留当前Git读器的GIT_OPTIONAL_LOCKS=0；不为底栏增加历史读取。autosave.go同时观察版本与CRLF，首次观察也处理纯格式脏缓冲。key_macro.go和terminal_clipboard.go仅调整活动取消按钮尺寸/标签，处理器保持；仅活动期间新增换行区域，取消传输与宏独立，长文件名保留前置Cancel。图片显示已加载尺寸/大小和适应视图操作，终端只读取现有Ghostty目录/网格；隐藏终端不泄露状态，SCM/终端共存正常显示，不从绘制发起IO/进程。底栏以自身实际宽度适配原生项目栏，不假设整个窗口都可用。

候选24项核心/UI/宏/剪贴板/终端组合回归全部通过，应用52.776秒，标准vet通过；其中早期两个失败分别是测试宏未绑定列而被原保护取消，以及误把专用Changes视图当作SCM/终端共存，按真实上下文修正用例后通过，没有移除取消/隐藏保护。新测试覆盖真实VT OSC7/网格、图片适应、1200/640/300布局、原生项目栏内容区、独立取消及私有缓冲。原有compact_files_test.go改为检查可点击的独立位置项，仍检查真实全局底栏和编辑区。最终实际包/平台和完整回归范围见阶段记录，旧407项全量仅覆盖接入前标题栏源码，不能转用于本批；完整功能/性能及其他平台实机仍未完成。

实际接入后完整编辑器58/58 PASS、相关应用20/20 PASS（58.282秒，含真实本机SSH上传/本地截图粘贴与原生剪贴板权限）、根项目标准vet通过。三平台完整分发构建与Windows实际分发原生smoke通过；10份实际源码在测试/构建期间指纹保持。字节/程序SHA与测量范围见阶段记录，macOS/Linux仅交叉构建，完整功能/性能不据此宣布完成。

底栏迁移候选（2026-10-21，尚未接入生产）：忽略目录statusbar-port保存隔离Go overlay及固定来源指纹。参考固定Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 的 `cmd/mayoi/view.go` statusVisibility/statusFit/statusBar、`app_test.go` TestStatusBarDropsTheLeastNeededFirst、`git.go` branchLabel/branchMenu，复用已导入editing.go reindent、columns及高亮语言名。候选status.go只暴露原文档格式操作/状态，不改文本/历史引擎；工作区格式菜单继续核对活动文档/拥有者和只读锁。只读或busy期间行号导航仍走既有go.line；LF/CRLF改变保存字节但不改规范化正文，autosave候选同时观察文本版本与行尾格式，第一次观察也处理脏格式。缩进转换仍为原单步撤销，共享视图格式保持。

候选git_metadata.go复用既有worker/取消/物理归属管线，仅元数据变化时重用原StatusWithin读取分支与ahead/behind，不开启额外历史查询或每帧Git。显示嵌套/外部仓库分支时菜单先提供Open Repository Folder，不将父项目作为写操作目标；原全仓库保护继续由既有命令执行。宽窄适配、私有缓冲、真实外部checkout/index保持、EOL-only自动保存、只读导航已有候选UI/IO验证；初轮20项相关回归、后续定向/标准vet与Mac/Linux交叉构建通过。一次Windows候选原生smoke通过，但构建早于最后的autosave首次观察与只读导航修订，不作为最后候选或实际分发的原生完成证据。当前生产源码/分发仍为标题栏批次，407项全量回归另跑；本候选不描述为已经导入，也未证明全部底栏状态/活动控件窄窗、完整性能或其他平台实机。来源版权/MIT保留，接入时另记实际源码指纹与最终验证。

隐藏标题栏本地接入（2026-10-21）：复用固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 的 `cmd/mayoi/projects.go` newFrame 的 `TitleBarHidden` 和 `TrafficLightPosition{14,13}`，接入 MANA `cmd/mana/native_projects.go`。原文件 SHA256 `AC51650AA7A0811D3CAA3EEF258BFAA19D9C9C90E25181ADABB87B74E8143DC2`；保留原 MIT/版权。现有1280×860初始尺寸、StateKey、持久化布局与之前已导入的 workspace_chrome.go 控件预留/DragWindow 布局保持，不声称与参考1280×820具有相同初始几何。

`native_chrome_test.go` 为 MANA 回归，使用原有 MyGo Tester.SetTitleBar 验证左右控件预留、640像素窄窗、快速打开和中文emoji私有缓冲。相关UI 7项通过；窗口/归属等59项中57通过、2跳过（可选截图及未配置Ghostty），其后配置真实DLL单独补测PTY保护通过。候选根项目及原生运行库标准vet通过。`native_chrome_smoke.go`、native_menu_windows/other.go、smoke.go 增加仅原生smoke使用的证据，复用固定 MyGo `f58e5a0d8ba9` `internal/windows/testhooks.go` 的 CaptionButtons/PressCaptionButton/Popups/EndMenu；`nativetest/window_probe_windows.go` 为 MANA MIT窄桥接。菜单消息只发送给已有钩子确认属于本进程的隐藏标题栏窗口，不发送全局按键，不声称测试了物理Alt/F10输入。实际Win32弹出标签必须含File/Edit/Selection/View/Go/Git；可见菜单条=false是隐藏标题栏的预期，不以Go菜单模型替代证据。

同时修正固定 MyGo `internal/windows/testhooks.go` popupLabels 的原生读取：GetMenuState 对子菜单返回的数量位可能与 MF_SEPARATOR 重叠，读取 GetSubMenu 后只将无子菜单项识别为分隔线。未改菜单构造/路由或OS行为。修正前真实弹出标签把Edit/Go误记为分隔线的失败报告保留，修正后候选原生smoke通过，含真实窗口最大化/还原/最小化和受保护关闭请求。测试用可丢弃窗口，不关闭项目或脏文档；完整许可证保留。候选和实际分发的验证范围分别记录于阶段文档，不将本批作为完整功能/性能达标结论。

实际接入后标题栏/菜单/PTY 6项（13.895秒）及根/原生运行库vet通过；三平台分发构建和Windows实际分发原生smoke通过，真实标签额外记录Window菜单。完整分发字节/指纹与平台限制见validation-local-stage，macOS/Linux仅交叉构建，完整性能与物理输入未据此证明。

标题栏源码后续完整应用回归407项已结束（1224.426秒）：406PASS/1Windows符号链接权限SKIP/0FAIL，精确枚举和完整源码前后指纹一致，原进程正常退出。原始证据位于本地titlebar-port/full-application-*；不将此结果转用于尚未接入的底栏候选、完整性能或其他平台实机。

后续原生创建诊断（2026-10-21）只有隔离overlay/文档变化，没有生产导入：固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff的projects.go newFrame选项与MANA native_projects.go现有选项已核对，标题栏模式和初始高度不同。MANA workspace_chrome.go已有前批来自view.go titleBar的预留/拖动布局；本轮未声称已接入TitleBarHidden、窗口控件或隐藏系统菜单。四份诊断源和生产SHA独立保留于window-startup-trace，实际分发未改；启动/资源采样的初始几何边界已补记，不以诊断程序或不等初始条件证明性能达标。

后续多标签/原生复核（2026-10-21）只增加本地诊断与文档，没有新的生产源导入或产品改动。固定Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 的workspaceFixture、同步openFileIn及原预热与MANA既有bench夹具逐项核对；36个固定操作/独立进程样本和12个当前实际分发原生样本分别留档，旧样本不覆盖。参考benchmark-only清理扩展及全部许可证保持。数据和未完成门槛见performance-local-stage/validation-local-stage，不将诊断脚本描述为产品实现，也不以本轮数据声明完整性能达到。

行坐标memo本地补丁（2026-10-21）：基于固定MyGo `v0.4.9-0.20261016072702-f58e5a0d8ba9` 的 `ui/textbuffer.go` buffer.start/next，以及 `internal/rope/rope.go` LineStart/Prefix。后两查询原实现复用、不改动；新增64项惰性memo是MANA MIT适配，原运行库MIT/版权保留。不可变root身份位于共享memo上，避免buffer值复制后错误命中；编辑/快照替换清空并释放旧root引用，普通字符串模式释放memo。没有建立新文本引擎或整篇索引，已有NoWrap/短段落/IME等补丁保留。

新ui/textbuffer_line_memo_test.go为MANA回归，使用源字符串坐标验证超出缓存容量的正逆顺序、Tab/中文/emoji/双向文字/CRLF、插入/不同快照、buffer值复制、普通字符串和空文档；不把它描述为上游原测试。候选708项上游UI/text/rope中706PASS/2平台SKIP/0FAIL、编辑器57项、相关应用51项、根/运行库vet通过；原测试/夹具从固定本地副本运行，映射当前运行库/候选，不编辑模块缓存。固定1000操作12个同产品前后样本空闲帧中位数-30.84%，实际接入后运行库、根vet、三平台构建和Windows原生smoke通过。另测接入后108个跨产品样本全部有效，10/30标签仍有差距；接入两文件及基线SHA保留于本地line-start-cache-port，平台/数字范围另记，不据此宣称完整基线达标。

快捷键JSONC文件入口本地适配（2026-10-21）：固定Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 的 `cmd/mayoi/keymap.go` openKeybindings及workbench.action.openGlobalKeybindingsFile别名为来源，模板复用已导入的 `internal/keymap/keymap.go` Template；原件路径/指纹记录在本地keybindings-json-port/upstream-source.json。`cmd/mana/keybindings_json.go` / commands.go / key_aliases.go 新增file.keybindingsJson及文件别名，`keybindings_settings.go` 增加按钮，保留原专用修复面板；MIT/原版权保留，不声称整文件重新导入。

`settings_json.go` 将前批已验证的私有缓冲/跨窗口路由、worker、显式文件批次和O_EXCL/物理目录验证提取为两个已知偏好文件共享的私有方法；不接受任意命令参数授予项目外路径权限。现有文件不被模板覆盖，缺失文件使用同一保护创建，JSONC注释/尾逗号保留。保存复用原编辑器及现有keymap监控，无效保存保留最后有效映射，专用面板仍可修复。原设置JSON入口、退出state-only及blame显式持久化保护保持。

新增2项为MANA真实UI Tester扩展，验证按钮/命令/别名、模板创建、保存热加载后实际chord执行、无效规则及面板修复、丢失磁盘文件的中文emoji私有缓冲和原项目文件不被保存。候选两个偏好文件相关6/6 PASS（16.975秒），相关40/40 PASS（66.254秒），接入后偏好/退出保护9/9 PASS（12.721秒），根项目标准vet、三平台构建和Windows原生smoke通过；未改动的设置/keymap包检查使用已有缓存并通过。原生范围另记阶段记录；此前397项全量早于这些后续改动，不作为当前全量结论。

退出设置保护本地适配（2026-10-21）：继续基于固定Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` main.go的退出Flush及blame.go的toggleBlame流程，保留MIT/原版权，未导入新的上游整文件，也未改动internal/mayoi/settings。`cmd/mana/native_frames.go` 把OnQuit的通用Flush替换为既有MANA PersistState，仅保存应用状态，错误记入现有日志；有效/无效或刚外部修改的settings.json不因退出而被旧内存值序列化覆盖，损坏state.json由原状态写入保护拒绝覆盖。`cmd/mana/blame.go` 复用既有PersistPrefs，明确保存成功后才切换live blame，跨窗口失效/刷新既有blame视图；不再依赖退出Flush补存延迟的开关选择。

新quit_settings_test.go为MANA回归。基线隔离overlay只提取原有Flush回调用于调用，3个顶层用例均失败，复现无效/外部JSON被覆盖、损坏状态被接受和blame尚未持久化；原始失败与提取源码指纹保留于本地quit-settings-port/baseline-*。候选相关15/15通过（37.096秒），原设置包测试通过（1.476秒），接入后3项及标准vet通过。三平台构建、Windows原生smoke和两次真实窗口正常退出的实际设置字节核对通过，平台/范围另记阶段记录；之前397项全量早于JSON和本批改动，不作为当前全量结论。

本地JSON设置入口（2026-10-21）：`cmd/mana/settings_json.go` 改编固定Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 的 `cmd/mayoi/commands.go` openSettings，`commands.go` / `key_aliases.go` 对应 `cmd/mayoi/keymap.go` openSettingsJson别名；保留MIT/原版权。原路径缓存SHA256分别为CBBB0DDFE1360EEC8CC76F6D00BE2010822C31A4E2F199B427DC921472BEDE2F与295C820A32EEBDBC40779195C2071F6893367B0FF022F80CF5D375BFD5E67F20；原件及指纹保留于本地settings-json-port/upstream-source.json，不声称重新导入整个commands/keymap文件。

MANA保留图形设置面板，新增file.settingsJson、设置页按钮，并将workbench.action.openSettingsJson路由到JSON标签；读取复用既有受保护显式文件批次，跨窗口用既有ownerForPath/openLaunchTarget优先显示私有脏缓冲。没有照搬无条件Flush：现有JSON（含无效/外部修改）不因打开而覆盖，缺失文件在worker验证逻辑/物理目录、拒绝Git元数据后以O_EXCL创建，使用解析后的父目录；正常保存仍走原编辑器冲突/路径保护，保存后由原设置监控应用。图形面板未应用的草稿不自动保存。

新增测试为MANA扩展：真实按钮/命令/兼容别名、保存热加载和高级Vim选项、原项目及中文emoji私有正文、缺失磁盘文件和另一窗口拥有者、真实Windows junction元数据保护。候选4/4通过（11.856秒），相关36/36通过（57.199秒），接入后设置/显式文件打开8/8通过（13.374秒），标准vet、三平台构建及Windows原生smoke通过；实际范围另记阶段记录。此前397项全量覆盖菜单与启动批次，不包含本次6文件修改，不能据此声称后续源码已经全量运行。

本地后续启动日志适配：仅修改MANA `cmd/mana/main.go`，将 `native application ready` 日志限定为 `--smoke-report` / `--smoke-window-restore-report` 对应诊断模式，普通启动及错误处理不变；未导入新上游源码，也未修改固定Git实现。两个独立诊断overlay均未接入产品，后一个定位到ready日志调用22.761→77.962 ms，不能把诊断程序当正式启动数据。实际main.go接入SHA256为2269EE6A428B31AE418E139EF76E90E144CDE6C182E2D768EECD0AA5C15389FD。6项启动测试、标准vet、三平台构建和Windows原生smoke通过；后续12次测量出现双边长尾，性能门槛仍false，完整应用回归另跑，详情见阶段记录。完整许可证/来源保留，没有新来源需要冒称已导入。

本地启动检查优化：`cmd/mana/folders.go` 将既有目录/物理路径校验与 Git HEAD 能力检查拆开；`folder_lookup.go` 保留固定 Mayoi 适配后的已保存目录别名匹配规则，`main.go` 在原生窗口显示后启动能力读取。新增 `folder_capability.go` 复用已导入的固定 Mayoi `internal/git` 对应实现（MANA 路径 `internal/mayoi/git`）`Repo.WithContext` / `Head`，没有重新导入或改写整套 Git 实现。新增文件为 MANA MIT 适配，原有版权/许可证保留。检查以物理路径读取，10 秒上下文上限；读取前后及 UI 发布时复核目录身份，取消或较新结果优先。检查期间拒绝新隔离会话，但不持有全局写入锁，文件与搜索可用。数据格式、回滚和其他会话保护不变。候选相关28项及接入后6项通过，根项目标准 vet 通过；Windows原生smoke、三平台构建和12次有效启动对照完成，macOS/Linux未实机运行，完整性能门槛仍未通过，详见阶段记录。实际六文件指纹保留于本地startup-folder-port/integrated-source.json和final-stage-check.json。

Windows原生性能对照准备与测量不属于新生产源导入：固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff以当前Go1.27.2、trimpath、-s -w -H windowsgui构建于忽略的build/native-performance/reference，附Mayoi MIT原文；实际MANA程序仍为菜单批次E0429564E53BF85D1F6B83EDC487072776B4BB3D159299824FD2DCE24FBB98EA。只读Windows UIA/C#与Job采集代码为MANA本地诊断，位于忽略的native-performance-port，未导入生产或改变系统脚本策略。12次有效ABBA、样本/探针/夹具哈希与范围见性能及验证记录；另一个main.go计时overlay仅构建诊断程序、不替换分发、不计入正常样本，不把诊断源码描述为产品已修改。此测量确认启动仍有差距，不宣称完整基线达到。

原生菜单本地接入：固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 的 `cmd/mayoi/commands.go` menu/menuAccel 与 `cmd/mayoi/main.go` setMenu/run 已重新下载，规范化匹配固定缓存；URL/SHA 见本地 native-menu-port/upstream-verification.json。`cmd/mana/native_menu.go` 改编完整 File/Edit/Selection/View/Go/Git 分组、Recent、主题/偏好与评论状态，保留 MIT/原版权；MANA 增加 Open files、Sessions 与 Continue/Abort，复用既有受保护命令注册表。未配置 MANA 升级后端，未导入 Mayoi 更新地址或安装器。

`native_menu_routing.go` 改编 setMenu/run 与活动 frame 归属：Windows/Linux 每原生窗口独立菜单，macOS 活动应用菜单和 Dock recents；UI帧只在所属项目、偏好/模式、键表/焦点、评论/Recent 变化时重建，Recent 克隆以检测原地重排。`native_projects.go`/`window_group.go` 接入缓存与视图后同步，不修改会话/布局格式。菜单延迟发布复核 frame/active/root/membership，拒绝关闭/移动/替换后的旧动作；真正执行仍使用 runCommand 的 IO/脏缓冲/终端/会话保护。

nativeMenuAccel 除上游自定义键覆盖/移除规则，还沿用 MANA 终端 shellSkips 与 Vim Ctrl 归属；输入框/终端的 Undo/Redo 交还原生文本角色，取消其原生全局加速键，让既有 UI 输入路径处理。`native_menu_test.go` 的分组、实际状态、原地 Recent、空闲签名分配、按窗口与队列过期、重映射、终端和真实 Vim Normal→Insert 用例为 MANA 扩展。候选相关33/33、实际四项和标准vet通过；Windows真实菜单栏证明由 `native_menu_windows.go` 只读 Win32 查询及 smoke.go 验证，最终结果/平台范围见阶段记录，不能用模型构造代替 OS 实机。

本地项目切换排版缓存：继续基于 MyGo `f58e5a0d8ba9` 的 `ui/textarea.go` `area.paraLayout`，复用该固定运行库现有 `internal/text/layout.go` 的 `System.Layout` 字符串自有、LRU/内存与条目预算机制。MANA MIT 本地补丁仅在 indexed buffer、非密码、没有 IME preedit 且段落不超过 4096 字节时使用共享缓存，其余仍用 `Shape`；不增加缓存容量，不缓存整个文档或 UI/终端状态。原 NoWrap 宽度修正保留。`ui/textarea_recreated_test.go` 参照同版本 textarea/textbuffer input 夹具增加真实重建、Tab/CJK/emoji/双向文字、输入法、外部修改与私有缓冲检查；未声称导入全部上游测试。

隔离候选完整 UI/text 703 项为 701PASS/2SKIP/0FAIL，编辑器57项与相关应用32项通过，根项目/运行库标准 vet 通过。固定100操作前后24样本项目切换中位数 -30.46%、B/op -49.95%，只属于同产品前后诊断。原始/候选、生产接入两文件哈希与逐样本保留于本地 project-switch-port；实际接入后的跨产品/原生与平台范围另见阶段记录，不据此宣称整体达标。

本地后续审阅工具栏：`cmd/mana/review_chrome.go` 改编同一固定提交 `cmd/mayoi/diffview.go` 的 `diffButtons` 布局菜单，沿用 Auto / Split / Inline 的单入口选择；只替换会话审阅中的三个布局按钮，保留 MANA 原 `setReviewLayout`、范围选择、自动 diff、hunk 与回退确认。`icons.go` 从固定 `cmd/mayoi/icons.go` 复用 `iconSettings`（原 MIT/ISC 版权与许可保留）。两份 raw 与本地固定缓存规范化匹配，URL/SHA 记录于本地 `review-chrome-port/upstream-verification.json`。

`agents.go` 的紧凑启动栏属于 MANA 适配：配置/展开图标保留原可访问名称、tooltip 和处理器，命令移到选择器及运行名称的 tooltip，Launch agent / Open shell / demo 仍为直接动作；未改动 agent 配置格式、启动或会话生命周期。验证范围见本地阶段记录，不将此小批改动描述为完整基线达成。

Mayoi 固定为 `119343b4458453c0a52f9bce8238fc5903cd9eff`（MIT）；MyGo 固定为 `f58e5a0d8ba9` 并保留本地补丁记录。每批按原路径、修改与验证单独登记，原版权和完整许可证随源代码及分发保留；尚未迁移的能力以 docs/mayoi-parity.md 为准。

## 本地阶段：临时预览标签（未发布）

后续多窗口路由批次：`cmd/mana/window_routing.go` 改编固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 的 `cmd/mayoi/main.go` showing/openFile 归属规则，并参照 `cmd/mayoi/windows_test.go` 的归属/焦点场景扩展 MANA 测试。保留 MIT。已有私有脏缓冲优先于目录归属，目录按最深根匹配，已关闭成员不再接收请求，未归属目标转交最近活动成员；文件位置随原请求保留。即使目标已聚焦也显式请求其 redraw，避免 IPC 经另一窗口更新时队列不前进。

MANA 适配：launch_owner.go 分别计数/唤醒接收者；project_rail.go 只替换调用窗口的项目槽位、保留兄弟窗口的全局记录。main.go 已把首个原生窗口接入组并记录焦点/关闭状态；recovery Manager 在 attach 时初始化并共享，worker 读取不再惰性改写成员指针。本批两个 application 的验证使用独立 UI Tester，含丢失磁盘文件的中文/emoji 私有缓冲和行列定位，不冒称已创建两个系统原生窗口。第二窗口创建、共享原生生命周期/关闭恢复和相应命令仍未完成。

后续多窗口基础：`cmd/mana/window_group.go` 参照固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 的 `cmd/mayoi/main.go` mayoi.wins/openFolder 成员统一管理方式，保留 MIT；此批只接入共享成员/状态与保护基础，未声称已导入完整原生多窗口生命周期。所有成员必须共享同一 Store 指针及 recovery Manager，不能以相同路径重建第二个 Store 或混用另一个窗口组。组清空后也不更换状态拥有者。

MANA 适配：scm_index.go 的脏缓冲/读取中/事务检查与只读锁覆盖全部成员，解锁后的磁盘检查归属各自 application；sourcePathLocked 与 fileops 检查跨窗口写入锁；terminal_scope.go 聚合已关闭但尚未退出的 terminal lifetime。注销成员前须没有写入任务及未退出终端，不能因窗口关闭先丢失 agent/PTY 保护。测试以两个独立 application、共享 Store、独立文档和原生 Terminal/受控退出连接检查，而非两个真实系统窗口。首窗注册及 CLI 路由在后续批次接入；第二窗口创建与关闭/恢复流程仍待接入。

后续 SCM 批量 discard：固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 的 `cmd/mayoi/scm.go` discardChosen/discard、scmFileMenu 与悬停动作，以及 `cmd/mayoi/scm_selection_test.go` TestScmSelectionDiscard 为选择/确认来源。`cmd/mana/scm_discard.go`、scm_selection.go/scm.go 改编其选中范围、未选中行只作用自身、排除 staged/冲突/submodule、本机 Trash 与 SSH 删除的交互规则，保留 MIT 版权。UI 测试改用 MANA 原生菜单 API 和混合 tracked/untracked fixture，额外验证实际确认/取消及恢复，不冒称已导入上游全部文件。

`internal/sourcecontrol/discard_batch.go` 延伸 MANA 既有单文件 Plan、index 锁、原生 checkout filter 与恢复记录：写入前全组预检、保存全部 before/after；失败仅回滚仍匹配本次写入的内容，并保留完整草稿供检查，不宣称跨文件系统原子写入。旧 source-discard 单文件 JSON 仍由原路径读取，新增 Files 支持整组 Undo/redo；后续用户编辑、仓库/作用域变化、校验损坏均拒绝。原文件 16 MiB 限额保留，整组双向数据 32 MiB、记录 64 MiB，上限明确记录而不声称无界能力。native Trash 复用既有 mygo.Shell.TrashItem，测试注入临时文件回调检查调用/失败，不清空用户废纸篓。SSH 验证使用真实系统 OpenSSH 回环，范围见阶段记录。

收尾适配：单文件与批量 discard worker 捕获启动时的 repo，批量/单文件预览用 discard generation 拒绝过期发布，应用结果以 repo generation 校验；git_metadata 重新绑定清除批量确认，宏把批量确认视为待处理输入。测试模拟预览/应用过程中重新绑定，迟到结果不恢复旧确认或旧恢复按钮。此处为 MANA 原生后台发布管线的修正，未描述为上游完整实现的直接导入。

后续 SCM 多选 index 批次：`cmd/mana/scm_selection.go` 改编固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 的 `cmd/mayoi/scm.go` selectScmRow/scmActionEntries、scmView 的键盘范围/全选、scmRows 不可见选择清理及 scmFileMenu/stage 小按钮规则；`scm_selection_test.go` 改编 `cmd/mayoi/scm_selection_test.go` 范围、切换、分组与重命名用例。保留 MIT；该文件中原有 scmBatchAvailable/refreshedSCMChoice 同时保留，未删除选择刷新兼容逻辑。

MANA 适配：每工作区独立 selection/anchor，Windows Ctrl 与 macOS Cmd 均可切换/全选；可见投影变化时清除已隐藏或换组 key。scm_index.go 收集同侧选择并去重，取消暂存包含 rename 原路径，仍经同一 sourcecontrol.Request/Manager 的预览、恢复和范围/脏缓冲/agent/IO 保护。原生菜单动作经 UI 队列执行。MyGo 双击在 pointer down、普通点击在 release 分别报告，scm.go 将选择和目录切换限于 release，避免两次 toggle；普通双击仍可保留 diff。未迁移批量 discard，不将 index 多选描述为完整多选文件操作。验证详见本地阶段记录。

后续 SCM 树形列表批次：`cmd/mana/scm_tree.go` 改编固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 的 `cmd/mayoi/scm.go` scmDir/treeRows/toggleDir；`scm_tree_test.go` 改编 `cmd/mayoi/scm_unit_test.go` TestTreeRows，并增加 MANA 分组、UI、index 保护与 SSH 路径用例。保留原 MIT 版权。目录优先排序、单子目录压缩、以 group/path 为 key 的独立折叠沿用上游；文件保存原 worker 行身份及元数据，不重建 Git 读取或写入管线。

MANA 适配：scm_list.go 缓存可见树投影，纳入树形偏好与目录 generation；切换视图按 key 保留选择，目录展开经 UI 更新队列执行。scm.go 接入目录行、缩进、View as tree，settings.go 复用既有 ScmTree 偏好保存和热加载。目录不可拖成文件，Space 不对目录写 index；文件继续使用共享 Changes 与既有保护。测试与验证范围见本地阶段记录，尚未宣称完整多选或全部性能基线。

后续 SCM 列表批次：`cmd/mana/scm_list.go` 与 scm.go 改编固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 的 `cmd/mayoi/scm.go` scmRows/scmHeader 及 Space toggleStaged 调用规则。保留 MIT。MANA 保留 worker 的不可变原始行，按原始切片身份和折叠状态缓存可见投影，默认无折叠直接复用原行；折叠只在 UI 更新中应用，维持选中 key，不在行构建中改行数。原生 List.Header/Label 使标题不被键盘选中并支持键盘查找；提交与 Load more 的 group 元数据补为 Commits，提交选择用可见索引。

Space 仅作用于当前可见文件行，通过既有 runSourceIndex/范围确认/恢复记录执行暂存或取消暂存；没有绕过脏缓冲、IO、agent 或 SSH 状态保护。折叠状态按工作区在内存中保持，刷新不展开；没有声称已迁移完整 SCM 多选、树形目录或全部性能。测试/局部基准与平台范围见阶段记录。

后续共享 Changes 批次：`cmd/mana/scm_commit_tabs.go` showSCMChanges 改编固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 的 `cmd/mayoi/scm.go` openChange 和 `cmd/mayoi/diffview.go` changesTab/openChangesTab/showChanges。文件行与 Open All Changes 复用同一未锁工作 Changes 标签，按文件路径及 Staged/Unstaged 层定位；Merge Changes 依上游打开工作文件，而非把双击误解为打开工作文件。提交仍有独立标签，旧保存的 per-file 标签继续恢复，不据此声称删除了兼容性。保留 MIT。

MANA 适配：scm.go 在旁侧编辑栏保留原文件 stage/unstage/revert 入口，复用现有确认、index/磁盘恢复和范围保护；历史提交当前可见时隐藏旧文件按钮。scm_live.go/open_changes.go 添加显式 revealLayer，扩展原近视口读取和文件定位，不重写 diff；恢复/错误/新选择清理旧层目标。review.go 的行选择标签包含层名，避免同路径两层的无障碍/测试定位歧义。UI 测试改从当前可见比较读取，而非假定已隐藏的 g.review；按实际层检查内容，未放宽磁盘/index/脏缓冲和评论断言。验证范围见阶段记录。

后续提交入口批次：`cmd/mana/scm_commit_tabs.go` 改编同一固定提交 `cmd/mayoi/diffview.go` 的 commitTab/showCommit/previewCommit，复用前批每栏预览槽、标签/布局和独立 diff 读取。scm.go 将提交单击/双击/Enter 接入，在左侧保留 SCM 列表、右侧挂现有 fileColumnsView；不导入第二套编辑器或重新实现 Git 读取。保留 MIT。scmReviewVisible 区分旧独立审阅区和旁侧编辑栏，activeReview/activeDiffTab/换行及文本命令定位可见标签；跨标签切换保留 SCM。锁栏引用不作为隐式打开目标，已有保留提交按 hash 复用，替换预览取消原 worker，原文/index/HEAD 保持。该批验证见阶段记录，不将前批“尚未迁移提交入口”的历史描述当作当前源码状态。

MANA 接入修正：SCM 列表使用显式稳定 key，避免 Refreshing 提示增删改变自动身份而丢失焦点；后台刷新在旁侧编辑栏模式下只更新列表/状态，不重新打开隐藏的独立审阅区。这些是本地集成适配，未改动固定上游/MyGo 的焦点实现。测试增加实际刷新开始/完成时的列表焦点与提交标签保持断言，临时运行时诊断已移除。

后续工作文件往返：files.go 在 SCM 的 Open file 入口保留同一侧栏，成功读取/复用文档后提升到已有编辑栏，停止隐藏独立审阅的 worker；不会强制重新打开用户已离开的 SCM。改编仍基于上述固定 diffview.go/columns.go 的工作文件打开规则，这部分是 MANA 分离式 SCM 布局的接入适配。review.go 修复缓存 diff 重挂载时视口未测量且没有 IO 回调触发下一帧的问题，零宽度时请求重排。测试通过真实系统 OpenSSH 回环与本地仓库检查历史→工作文件→私有缓冲往返、legacy 单文件审阅提升、实际 IO 根、index/磁盘与可见命令；不冒充远程实体主机或其他平台实机。

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`：`cmd/mana/transient_tabs.go` 改编 `cmd/mayoi/columns.go` 的 previewFile、previewIn、keepTab、keepEdited；mixed_tabs.go/tab_menu.go 对应 `cmd/mayoi/tabs.go` 的斜体、双击及 Keep Open；search.go 改编 `cmd/mayoi/search.go` openMatch 的单击预览/显式保留策略。布局复用既有 MIT settings.Tab.Transient，并按 columns.go 的 rememberTabs/restoreTabs 记录恢复。原版权与许可证保留。

MANA 每栏用统一 columnTab 保存唯一预览槽；文本/图片成功读取后才替换旧槽，复用既有共享缓冲释放与图片清理，不把自动替换写入关闭历史。后台请求以对象身份拒绝过期结果，同一路径读取期间的显式打开升级为保留；脏缓冲、保存、待关闭确认与受保护文件操作保留旧标签。搜索列表使用独立焦点类型，避免复制粘贴被当成文件树操作；单击保留结果列表焦点，Enter/双击进入编辑器。跨栏移动固定标签，关闭清理预览槽；布局兼容现有数据，不保存缓冲正文。

本批覆盖 Files 文本/图片、搜索命中、统一槽和已保存 diff 的预览标记恢复。当前 SCM 仍使用独立预览区域与显式 Keep diff in editor，尚未迁移上游 previewCommit 的直接临时 diff 标签入口，不描述为该交互已完成。测试与平台范围见本地阶段记录。

## 本地阶段：diff 标签自动换行（未发布）

后续横向滚动补齐：`internal/mayoi/review/display.go`、model.go、cache.go 改编同一固定提交的 `cmd/mayoi/diffrows.go` clipLine 及 `cmd/mayoi/diffview.go` requestDiff 中 widest 元数据计算；`cmd/mana/review.go` 改编 `cmd/mayoi/diffpaint.go` diffViewUI 的内容宽度与固定行号/分界策略。保留 MIT。MANA 原有 shownDiffLine 的 Tab/省略号规则移至共享 DisplayLine，非 ASCII 保守预留两列，以所选原生字体粗体 W 测量列宽；不是导入上游整个自绘渲染器。使用现有 MyGo TrackScroll/ScrollWith/Translate，让行号、分界、文件标题和操作固定，只同步移动文本。宽度在模型构建/缓存合并时更新，修改为短行会缩回；换行时偏移和范围归零。原文、2,000 字节 shaping 限额和操作保护不变。

`cmd/mana/review_wrap.go` 改编固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff` 的 `cmd/mayoi/diffview.go` 中 wrapsDiff、toggleDiffWrap、keepTopRow，以及 `cmd/mayoi/columns.go` 的 ownWrap 策略，保留原 MIT 版权。commands.go/review.go 接入 Alt+Z 和工具栏开关；diff_tabs.go/reopen.go 复用既有 Tab.Wrap 保存独立选择，并在全局 WrapGen 改变后清除旧覆盖，包括尚未加载的标签。

MANA 使用既有 MyGo RichText 对原始高亮片段布局，没有导入上游 wrapAt，也不向文件或复制结果插入换行。一条逻辑 diff 行仍对应一个模型行，左右单元格共用实际高度；宽度、字体或布局改变时映射逻辑行锚点，不重建 diff 模型。现有每行 2,000 字节显示截断与预览限额仍保留，不据此宣称任意长行完整展示。测试覆盖中文/emoji、左右高度、行内布局、原文摘录、标签关闭重开、全局覆盖失效、缩窗/布局切换和跳转与缩窗组合。验证范围见本地阶段记录。

## 本地阶段：CLI 命令安装入口（未发布）

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`internal/mayoi/cli/unix.go`、`dirs.go`、`system_unix.go` 改编 `internal/cli/cli.go` 的 Install/Uninstall、脚本所有权、shellQuote、Dirs/ShellPath 及 runAsAdmin/writeAsAdmin；`cli_test.go` 改编上游 `internal/cli/cli_test.go` 的安装/卸载与目录选择测试。`cmd/mana/cli_install.go` 改编 `cmd/mayoi/main.go` desktop.installCLI/uninstallCLI，通过 MANA job 和命令面板接入。上述三个原文件已按规范换行与固定提交核对一致（cli-install-upstream-check.json），保留原 MIT 版权/许可。

品牌命令改为 mana；Unix 启动脚本转发 cwd/参数给实际二进制和既有单实例传输，替代 macOS bundle 打开。Windows `path.go/system_windows.go` 是 MANA 新增实现：官方 MANA.exe 目录加入 HKCU 用户 PATH，保留 REG_SZ/REG_EXPAND_SZ，记录是否由自身新增；不复制可执行文件及 Ghostty。重装可迁移自有目录，卸载保留预先存在或不属于自身的条目/凭据。写前复读可发现的并发 PATH 修改并拒绝覆盖，失败回退仅属于本次的凭据；这不是跨外部程序的原子事务。

验证覆盖真实 Git Bash 执行临时脚本（空格/引号/字面 shell 字符/位置参数/cwd），内存 PATH 所有权及失败/并发夹具、真实 Windows 注册表随机 Software 子键及类型保持、命令 UI/取消和脏缓冲保留。未改动真实 Environment\\Path，未运行真实系统安装/提权。macOS AppleScript、Linux pkexec 仍须实机授权验证；pkexec 用户取消的 126 语义参照官方 https://www.freedesktop.org/software/polkit/docs/latest/pkexec.1.html 。本批不宣称完成完整多窗口或所有 CLI 系统验收。
## 本地阶段：外部 Git 元数据刷新（未发布）

后续无项目文档与文件启动批次（本地验证中）：loose_files.go/files.go/main.go 改编固定 Mayoi app.go blank/folder、columns.go newFile 与 windows_test.go TestBlankWindow 的空窗口规则，复用既有文档/分栏/保存和关闭保护；三原文件已与固定 GitHub 提交规范换行核对一致（loose-files-upstream-check.json），保留 MIT。MANA 增加不可能作为文件路径使用的独立元数据键，仅用于拥有和恢复 Loose files；不加入项目栏，不加载当前目录或目录树。文档磁盘根只来自明确原生选择的实际父目录；空窗口可新建、选择文本/图片、取消保存、切换项目后返回、共享分栏/撤销及外部路径恢复，草稿正文仍不写元数据。

main.go/launch_owner.go 现接入前批提取的 ArgPaths/SplitPaths：初次及转发启动支持本地文件/目录位置参数，按已知项目/会话最长根选择原拥有者，否则进入 Loose files；序列等待读取/布局恢复，避免连续请求丢失。Location 是 MANA 新增的显式 --goto file:line[:column] 解析，普通位置参数不解释冒号；位置随有界 IPC 请求转发，复用原 editor.GoTo 的 Unicode 光标定位。打开已拥有的文件继续复用脏缓冲。smoke 增加实际第三个 MANA.exe --goto 进程并断言原窗口路径、光标和磁盘正文；不启动模型。

启动归属补充：已有文档拥有者优先于目录推断，Loose files 的脏/缺失磁盘文件可直接返回原视图，不重新 stat/读盘；多份拥有者以当前容器、脏缓冲和实际根优先确定。首次进入 Loose files 会先开始恢复；新启动文件重新排队等恢复完成再合并，避免取消旧标签恢复。实测包括磁盘文件已删除时返回私有缓冲，以及从保存布局追加新文件不丢旧标签。

目录树/全局搜索/目录变更/工作区终端和 index 发布仍要求实际工作区，Loose files 本批只覆盖文档拥有与文件启动，不冒充完整无目录终端、多窗口或 CLI 安装器迁移。原项目/会话的上述能力和回滚保护保持；来源、范围和验证见阶段记录。

后续启动入口基础批次（本地验证中）：internal/mayoi/launch/paths.go 提取固定 Mayoi cmd/mayoi/main.go 的 argPaths/splitPaths，导出方法名；paths_test.go 改编 windows_test.go TestSplitPaths，仅以临时文件夹/文件代替完整 workspaceFixture。main.go/windows_test.go 已与固定 GitHub 提交规范换行核对一致（launch-owner-upstream-check.json），保留 MIT 版权。该路径算法已提取测试，尚未接入任意位置参数/行列定位，不描述为完整 CLI 已迁移。

internal/instance 是 MANA 新增单状态目录写入者交接，与上游 macOS open-by-bundle 实现不同：Windows LockFileEx、macOS/Linux flock 持有内核锁，随机 loopback 端口与私有随机 token 接收有界请求，原子写入端点；无认证/相对路径拒绝、队列满/连接失败不允许另起状态写入者，进程退出后内核自动释放锁。main.go 在读取/修改会话之前取得所有权，再次启动只转发聚焦或既有 --repo 目录请求并退出；launch_owner.go 在原 UI 线程排队执行，忙碌时保留请求，不清除原项目/脏缓冲。最小化时恢复，其他情况保持原窗口状态。

端点临时文件在写入 token 前设置私有权限：Windows 显式设置当前用户唯一授权的受保护 DACL，Unix 使用 0600，再原子替换。Windows 测试直接检查实际 ACL 控制位、唯一 ACE 及用户 SID，不依赖 SDDL 文本表示；令牌不进入输出/源码/日志。旧端点仅在持有内核锁时替换，关闭只清理仍属于自身 token 的端点。

旧 --repo 扩展到原有 resolveFolder 的普通本地文件夹，Git 会话能力仍由原检测决定。smoke 增加实际第二可执行进程的 --state/--repo 转发与接收计数验证；不启动模型。上游 internal/cli 的安装器本批只分析，未导入/连接，安装/卸载、位置文件参数、行列定位、无项目窗口与完整多窗口仍待迁移。验证见阶段记录。

后续侧栏内部文件投放批次（本地验证中）：cmd/mana/internal_file_drag.go 改编固定 Mayoi cmd/mayoi/filedrop.go 的 fileDrag/dragFile/dropFile/dropFileBeside/dropFileOnColumn/showDropped，file_sidebar_view.go/search.go 对应 sidebar.go 的文件行与 search.go 的文件/命中行 dragFile 接入；sidebar.go/search.go 已与固定 GitHub 提交规范换行核对一致（internal-file-drag-upstream-check.json），filedrop.go/view.go 及原测试沿用前批固定核对。保留 MIT。

MANA 采用与上游 dragItem 对应的统一 tabDrag 载荷（文件、终端、文本/图片/diff），避免同一 MyGo 控件只保留最后一个泛型接收类型；文件拖动期间才在终端挂对应接收，保持普通终端标签移回面板的父目标。复用前批串行打开/位置/边缘分栏；内部入口先核对原工作区，不授予项目外单文件权限。SSH 内部文件沿用该根的 ResolvePath/editor.Open/imageview.Load，终端直接接收原主机路径，不走本地上传。

搜索命中随载荷保存不可变内容指纹、字节范围及匹配文本，打开后转换为 Unicode rune 选区；与普通搜索点击共用 selectSearchDrop，过期内容只刷新搜索，不覆盖缓冲/选区。UI post 继续绑定原 VT/generation。实际指针、共享脏缓冲、Unicode、跨工作区/越界、SSH 打开与终端投放验证见阶段记录。SCM 文件行、侧栏文件移动/复制以及远程编辑区接收本地上传仍继续迁移，不将本批描述为完整文件管理基线。

后续文件投放批次（本地验证中）：cmd/mana/filedrop.go / mixed_tabs.go / columns.go 改编固定 Mayoi cmd/mayoi/filedrop.go 的 dropFiles/dropFilesBeside/dropOnColumn 与 view.go takeFiles/dropZones，filedrop_test.go 改编其 TestDroppingFiles 的顺序、既有标签、边缘新列、二进制失败不留空列与文件夹场景。原文件及测试/view.go 已与固定 GitHub 提交规范换行核对一致（filedrop-upstream-check.json），保留 MIT。新 UI Tester.DragFiles/DropFiles 仅给既有引擎派发标准原生文件事件，MyGo 补丁另记。

MANA 将同步循环适配为每工作区串行后台读：混合文本/图片按所选/投放顺序插入，重用脏缓冲和共享视图；边缘列在首个文件成功后才建立，关闭目标列/项目拒绝迟到结果，用户更换焦点后不激活后台目标。原生多选也复用该批次。文件夹按 MANA 单窗口项目模型打开，文件仍属于原工作区；没有据此声称 New Window 已完成。普通文件树/参数打开边界保持。

编辑区及底部终端接收明确文件投放：复用上游 Terminal.Paste，无 Enter，程序请求时使用 bracketed paste，否则发送路径文本；Windows 默认 PowerShell 使用单引号加倍转义，并有实际 shell 解析验证。远程复用已有 terminalPaste/uploadClipboard 的进度/取消/代际保护，不复制传输实现；可选 fileDrop 分支在上传后使用普通 Paste，原截图/剪贴板仍沿用既有 PasteDraft 保护。UI post 也绑定当时的 session、VT 与 generation。此批未包含侧栏内部文件/搜索命中拖动、远程编辑区文件上传打开及所有跨类型文件夹/新窗口行为，不宣称完整拖放基线。

后续 Open Files 批次（本地验证中）：cmd/mana/open_dialog.go 改编固定 Mayoi cmd/mayoi/main.go desktop.choosePaths 的异步 Dialog.Open/Multiple；files.go openFileRoot 复用已迁移的 columns.go openFileIn 共享缓冲、异步打开和列归属保护，images.go 复用 viewer.go 的图片加载/重载。main.go/columns.go/viewer_test.go 已逐文件规范换行核对固定 GitHub 提交（open-files-upstream-check.json），保留 MIT。新增 Open Files 命令和 Files 工具栏入口，不覆盖原 Open Folder 快捷键。明确选择的本地文件才授予项目外单文件读取权限；普通树/搜索/参数打开不改变边界。

MANA 图片增加可选 readRoot，分栏共享原图并保留该根，布局/关闭重开复用已有 manaExternal 标记，后台重载重复校验元数据和常规文件限制；文本同样复用原保存/磁盘冲突与共享撤销。原生选择器自动测试注入回调，UI 测试点击实际入口，不冒充系统对话框人工验收。此批支持已打开本地项目的明确文件选择，未宣称无项目窗口、系统文件拖入/终端路径粘贴、跨类型投放位置及批量异步打开顺序等完整基线已完成。

外部 Markdown 沿用既有 markdown.Parse/safeDestination 及预览渲染：资源/本地链接以文档实际目录为界，点击相邻文件复用受保护打开入口，父目录越界及 .git 继续拒绝。修正同路径图片先被普通入口拒绝后，明确选择可以更新授权并重试的情况；标题显示完整外部路径。验证另记。

后续 Save As 批次（本地验证中）：cmd/mana/save_dialog.go 改编固定 Mayoi cmd/mayoi/main.go desktop.saveAs 的异步 mygo.Dialog.Save，fileops.go/untitled.go 继续适配 app.go saveDoc/saveActiveAs；main.go/app.go 已逐文件与固定 GitHub 提交规范换行核对一致（save-as-upstream-check.json）。保留 MIT 版权。MANA 增加可取消的覆盖计划，显示目标后明确 Replace file，沿用 WriteSave 指纹复核，不覆盖其他已打开缓冲；本地原生选择器只授权所选单文件，编辑路径后回到原工作区边界。重新检查词法与物理父路径，拒绝 Git 元数据、符号链接目标及非常规文件。

本地外部保存的文档保留原项目归属，IO 使用目标父目录；磁盘检查/blame 跟随实际文档目录。layout.go/reopen.go 复用原布局和重开流程，settings.Tab 增加可选 manaExternal 元数据标记，旧未标记越界路径仍拒绝；恢复时再次检查物理路径，不保存缓冲正文、不启动 agent。SSH 继续使用受保护的工作区相对路径，未添加远程原生选择器。完整任意文件打开/拖入、无项目窗口等仍继续迁移；测试与构建范围见 validation-local-stage.md。

后续未命名文档批次（开发验证中）：cmd/mana/untitled.go / editor.NewUntitled / document.title/name 改编固定 Mayoi cmd/mayoi/columns.go newFile 与 app.go saveDoc/saveActiveAs/saveAll；reopen.go 沿用上游不保存 Untitled 文本/关闭历史的规则。原 MIT 保留。复用既有缓冲、共享视图/撤销、Relocate/ExportSave/WriteSave 和工作区独占新路径保存。渲染键使用稳定 Untitled 标题区分多个无路径文档；首次 Save 转入 Save As，Save All 串行排路径提示，取消保留剩余草稿。关闭文件夹等待这些提示，不把草稿写入会话元数据。

MANA 适配保持普通目录/会话/SSH 原工作区归属，Untitled 不进入磁盘观察、自动保存、Git marks/blame 或 live diff；命名后才恢复已有文件流程。新建宏在首次保存路径提示等待，取消停止；旧宏测试改为确认 Save as，而不是提前创建文件。当前实现覆盖已打开工作区内的新草稿与受保护首次保存；无项目工作区、任意路径/覆盖确认与原生路径选择器仍继续迁移，不将本批描述为完整 New File/Save As 基线。

后续项目图标批次（开发验证中）：internal/mayoi/projectlogo/logo.go 提取固定 Mayoi cmd/mayoi/projects.go 的 logoCandidates 至 decodeDIB（候选优先级、HTML/TSX 图标声明、MyGo/原生应用图标、ICO/ICNS 解码和 96px 缩小），logo_test.go 提取其 projects_test.go 的纯图标测试及 viewer_test.go 的 writePNG/testSVG 夹具，共 18 个上游用例。保留完整 MIT 版权。MANA 复用已有 imageview 的非阻塞/常规文件读取，抽为 ReadLimit：普通图片原 32 MiB 不变，项目图标保持上游 64 MiB 上限。inDir 通过 remote.Split/remote.Path 规范远程虚拟路径，适配 Windows VFS key，避免混用分隔符找不到图标。

cmd/mana/project_logo.go / project_rail.go 改编 projects.go projectLogo/needsLogoScan/scanProjectLogo，图标开启时扫描后台项目，缺失图标一分钟后重试；最多两项并行，不在渲染线程做文件 IO。关闭项目、关掉设置、同路径重新打开后的迟到结果不恢复旧缓存；稳定项目列表不重复分配，徽标/脏点与会话保持。接入现有 ProjectIcons 设置、命令和 24 DIP 图标显示；不导入上游品牌插画，不访问图标声明中的外部 URL。验证、Windows 远程路径修正与范围见 validation-local-stage.md，不沿用菜单批次的分发或 smoke。

后续标签菜单批次（开发验证中）：tab_menu.go / mixed_tabs.go 改编固定 Mayoi cmd/mayoi/tabs.go 的 tabStrip 活动标签 ScrollIntoView、tooltip、tabMenu/columnLockMenu，以及 columns.go 的 closeOthers/closeTabs。file_sidebar_view.go 的延后文件选择和 tab_menu.go 的 revealTabFile 改编 sidebar.go revealInTree/selectInTree。原 MIT 保留。MANA 的批量关闭逐项复核原列/所有权，跳过已移动视图；等待既有保存/冲突检查，取消即停止，保存期间新编辑不被丢弃；关闭其他保留非自动保存的最后脏视图。迟到菜单动作校验当前工作区，不作用于其他项目。活动标签仅在选择变化时滚入视野，保留用户手动滚动。原生菜单/保存/取消/定位/真实横向滚动测试见 tab_menu_test.go，验证另记。

标签关闭补充：将上游 closeTab 保存后继续关闭的意图适配到 MANA 可见工作区帧；保存成功且原视图仍被持有、没有新编辑时完成单个关闭。批量等待视图已经移出原列时取消旧意图；后台 IO 回复不直接关闭其他工作区视图。保存写入与冲突检查继续复用既有 editor API。

后续终端 Split Right 批次（开发验证中）：terminal_shell.go / columns.go 改编固定 Mayoi cmd/mayoi/columns.go splitRight 的终端分支与 cmd/mayoi/panel.go newTerminalTab/startTerminal，使用相同目录新建独立 shell，不复制 agent 命令或 VT。保留 MANA 异步 launch，增加 UI 线程的结果回调；失败时清理新 shell/空列并还原权重，回调只作用于仍被持有的 generation，后台失败不激活别的工作区。原 MIT 保留。新 terminal_split_test.go 用真实本地 shell 与原生 VT 验证原 agent 输入/generation/提醒、脏缓冲、失败恢复与 8 列/16 shell 容量限制，不调用模型。

后续图片列批次（开发验证中）：images.go/mixed_tabs.go/columns.go 改编固定 Mayoi cmd/mayoi/columns.go 的 colTab.view、showingImage、openImage、splitRight 的图片分支及 moveTab 合并规则；layout.go/reopen.go 适配该提交 rememberTabs/restoreTab/reopen 的原栏顺序。图片纳入文本/终端/diff 混合标签，分栏共享解码源但创建全新 imageview.View，不复制 UI handle/缩放手势。MANA 保留每工作区异步加载上限、迟到结果拒绝和写入保护；缓存不淘汰其他可见列的图片，关闭最后一个同路径视图才取消文件观察。原 MIT 保留。新测试 image_columns_test.go 覆盖原生鼠标重排、独立缩放、焦点、合并、重开和无进程重启；本批证据另记，不沿用前批 smoke。

后续面板拖放批次：terminal_drop.go / terminal_panel.go 改编固定 Mayoi panel.go 的 panel/terminalToPanel（芯片拖动、仅接收终端）与既有 view.go dropInColumn/dropZones；复用 MANA 的 tabDrag、terminalToColumn/terminalToPanel、原 VT/generation 与作用域校验。隐藏面板为终端拖动提供临时投放区，普通文档拖动不显示该提示；Ready shell 复用已有 sessionTerminalView 的显式启动按钮，拖放不启动进程。参考 columns_test.go TestDraggingTerminals，原生连线回归覆盖往返、输入、attention、关闭/跨目录拒绝、普通文件不接收与 Ready 状态。原 MIT 保留。panel.go 已从固定 GitHub 提交核对一致，证据与本批范围见 validation-local-stage.md。

首组上游性能对照复用已导入的 internal/workspace/fuzzy_bench_test.go BenchmarkFuzzy100k；固定源码 index.go / 基准文件逐一核对，Fuzzy 起至文件末尾实现一致。数据、命令、样本范围与未覆盖项见 docs/performance-local-stage.md，不宣称完整产品性能已达标。

面板拖放的空工作区适配：column_view.go 仅在实际终端拖动时提供无列投放区；投放后通过既有 dropMixedTab 创建/激活列。未照搬上游同步列生命周期，以保留 MANA 异步文件读取、重开宏和失败布局保护。对应原生拖放及布局/重开组合测试见 validation-local-stage.md。

后续混合标签批次：cmd/mana/mixed_tabs.go 改编固定 Mayoi columns.go 的 colTab/moveTab、tabs.go tabStrip、view.go 的 dragItem/dropInColumn/dropZones/dropBeside，参考 columns_test.go TestDraggingTabs/TestDraggingTerminals 及已登记的重开场景。MIT 版权保留。文本、终端、diff 使用同一顺序，原所有权集合继续负责关闭/IO/回滚保护；显示、Next/Previous、重排、跨列/边缘新列、重复视图合并及设置 Columns.Tabs 顺序一致，未改变 JSON 格式。原位重开保留混合索引；后台关闭不应改变另一列焦点。图片目前仍使用原查看路径，系统文件拖入、终端面板拖入/拖回、完整菜单等仍继续迁移，不宣称全部标签场景完成。

MANA 增补同工作区/有效所有者/关闭和迟到投放保护，移动终端复用原 VT/generation，合并文档视图不写共享脏缓冲。修复主视图关闭后仍由另一视图持有的缓冲未进入 live diff 的情况；只读审阅仍使用现有版本/恢复保护。普通文本首次打开即建立列；迟到的 nil 目标不覆盖已建立的分栏。稳定顺序增加无分配检查，成员变化才重建；渲染缓存尾部清理关闭对象引用。相关测试与最终完整应用/分发证据追加在 validation-local-stage.md。

后续默认打开与位置恢复：Open Changes 改编同一固定 Mayoi diffview.go 的 changesTab/openChangesTab/showChanges/openChanges，直接进入独立 Changes 标签，复用未锁栏中的相同标签，保留原 SCM 入口；向目标文件定位优先于旧滚动状态。columns.go splitRight/restoreTab 适配 diff 分栏与 Full/Layout 恢复。MANA 的虚拟列表行随懒读变化，因此 diff_position.go 额外保存文件/层/行/像素偏移，并在目标读取完成后重定位，不保存代码文本。settings.Tab 只添加可选 manaDiffScroll/manaDiffCaret 元数据，旧会话兼容。MyGo f58e5a0d8ba9 的 ui/list.go 增加选择使用的位置读写接口及请求分支，修改及验证见 third_party/mygo/MANA_PATCHES.md；原默认滚动分支保持。默认打开、锁栏、普通目录错误、宏、位置/关闭/分栏/重启验证追加在 validation-local-stage.md，不沿用旧包证据。

后续本地独立 diff 标签：cmd/mana/diff_tabs.go 改编固定提交 cmd/mayoi/columns.go 的 colTab/activate/restoreTab、tabs.go 的 diff 标签选择/关闭，以及 diffview.go 的 changesTab/openChangesTab 身份与复用规则；reopen.go 保留原栏/位置恢复。测试场景参考 cmd/mayoi/git_test.go TestDiffTab、columns_test.go 和 app_test.go 的 TestReopenClosedTabInItsColumn/TestReopenClosedTabBringsBackItsColumn。MIT 版权保留。当前通过 SCM 的 Keep diff in editor 显式保留，已有 Open Changes 路径仍兼容保留；未宣称已完成 Mayoi 的跨类型拖放/排序或完整 diff 滚动位置恢复。

每个 diff 拥有 scmState、取消上下文、live 队列和唯一 review ID；仓库状态读取仍复用所属工作区。文件/终端/diff 的显示、命令焦点、跨栏移动、锁栏、关闭重开及布局元数据恢复已接入。历史评论按实际 diff 绑定提交，不借用当前 SCM 选择。恢复仅使用已有 settings.Tab 的 Diff/Layout/Full 字段，不恢复内容或启动 agent；MANA 双层 all-changes 使用 mana:all 标记。验证进展追加在 validation-local-stage.md；旧分发和旧 smoke 不作为本批源码证据。

本地后续批次改编同一固定提交 cmd/mayoi/diffview.go 的 listDiffFiles/listCommitFiles/refreshDiff/refreshDiffFile/diffDoc，以及 cmd/mayoi/git_test.go 的 TestDiffTab/TestDiffScrollsToTheFileChosen。cmd/mana/scm_live.go 保留 MIT 版权，接入未保存文档快照、四个并行文件读取、150 ms 合并、目标及近视口优先；历史提交清单只读取一次，文件内容固定首父提交与目标提交，不读取当前缓冲。MANA 增加关闭取消、版本与作用域校验、64 MiB 单侧读取上限和估算 128 MiB 非活动缓存回收；internal/mayoi/review/cache.go 按文件复用既有 review.Build 结果，行键计算移入 worker。旧的整批 2000 文件/8 MiB reader 已移除。当前仍在本地验证，不沿用前批二进制的 smoke/体积结论，也不据此宣称完整性能 parity。

仍固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。cmd/mana/git_metadata.go 改编 cmd/mayoi/git.go 的 refreshGit/gitMeta/remoteGitMeta/tookGitMeta：HEAD、index、logs/HEAD、FETCH_HEAD、packed-refs 和 refs 目录元数据，工作树与公共 Git 目录分别读取；本地 1500 ms、SSH 3 秒节奏。复用 internal/remote/fs.go StatUnder 的单次批量读取，增加 StatUnderContext，调用者超时/关闭仅取消子请求，不断开共享连接。原 MIT 版权保留。

MANA 将本地/远程 IO 均放入 worker，只调度当前可见工作区；一个在途读取、10 秒上下文、关闭/切换/SSH 状态失效。仓库位置缓存，常规轮询不启动 Git；.git 标记变化才重新定位，也检查活动文件到仓库根之间的标记。对逐路径 size/mode/mtime 做排序摘要，代替只取最大时间，检测删除/时钟偏移造成的非最大时间变化。缓存刷新只失效对应仓库的编辑器 Git marks/blame 与 SCM/history；已加载工作树的 HEAD/index 变化请求原会话 monitor，保留缓冲和所有恢复格式。初次读取也清理已有缓存，避免初始化竞争。

cmd/mana/git_metadata_test.go 的提交后标记清除场景改编 cmd/mayoi/gitmarks_test.go TestGitMarksFollowEdits，去掉手动 gitChanged，验证自动观察；MANA 增补工作树隔离、refs/时钟偏移/删除、过期关闭与隐藏工作区保护。验证、范围及后续修正见 docs/validation-local-stage.md。当前为本地开发，不描述为已发布版本；后续随实质阶段集中提交推送。

本地补充：新建/移除嵌套仓库时同时失效原 Git dir 与新作用域内的文档缓存；SCM 保留提交草稿和缓冲，清空旧仓库读取、恢复可用性与确认界面，关闭旧分支选择和暂存预览。SCM lookup 增加 repository generation/expected Git dir 校验，拒绝迟到响应恢复旧仓库；文档仍只在可见时重新比较。真实嵌套仓库往返、脏缓冲/草稿及迟到查找测试通过，结果追加于阶段记录。

## 0.42 Open Changes 定位与往返

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。cmd/mana/open_changes.go 改编 cmd/mayoi/diffview.go 的 openChanges/showChanges/lineAt；复用既有 readSCMSelection、review.Model 和 ListState。打开当前文本/图片对应的已保存 Git 改动，复用同一 SCM 视图并定位文件 header；同路径同时 staged/unstaged 时优先 unstaged。所选 diff 行返回当前工作文件，旧侧删除行沿用上游的最近前置新侧行映射，脏缓冲保持。

cmd/mana/open_changes_test.go 改编 cmd/mayoi/git_test.go TestDiffScrollsToTheFileChosen 的 30 文件、双分区、目标入视口、视图复用和无改动提示场景；补行内/左右布局、删除行/文件边界、跨工作区/路径保护、缓冲和 index 不写、宏与真实 OpenSSH 往返。保留 MIT。30 文件测试还复现并修复 MANA 的周期 SCM 刷新使长读反复过期：同一选择的在途读取不因周期刷新失效；新选择和发布时 HEAD 校验保留。宏等待模型与目标定位，避免抢跑。

当前 all-changes 仍是有界已保存快照，未接入 Mayoi diff 对未保存缓冲的实时更新、近视口懒读和独立 diff 标签布局，不据此宣称完整 parity。验证见 docs/validation-0.42.md。

## 0.41 编辑器 Git 变更

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。internal/mayoi/gitmarks/gitmarks.go 改编 internal/gitmarks/gitmarks.go，复用既有 internal/linediff；internal/mayoi/editor/hunks.go 改编 cmd/mayoi/hunks.go 的导航、hunkAt、peek、replaceHunk 与浮层。editor/view.go 改编 editor.go 的 gutter 绘制；font.go 修正 MANA 四位最小行号宽度，评论增加独立间隔，横向滚动时固定 gutter。测试参考 cmd/mayoi/gitmarks_test.go、git_test.go 的编辑器 hunk 场景，保留 MIT。

MANA 的 Marks 属于共享文档，150 ms 合并后台比较，使用有界 Git blob、10 秒读取上下文、路径/Git dir/generation 与关闭保护；文本转换和比较均在 worker。按 HEAD 标记当前未保存缓冲，光标及行旁入口共用；Revert Change 是共享缓冲的一次编辑撤销，不直接写磁盘，原存盘 hunk/revert 路径保留。浮层约束在视口内、支持窄窗、大 hunk、旧行滚动与 Unicode 缩略；Escape 同时保留 Vim 退出插入模式。

sourcecontrol/editor_hunk.go 改编 stageHunk/overlapping；index.go 将 StageText 纳入现有 alternate-index、原始 index 恢复与重复校验。精确映射 HEAD 区间到当前 index，保留相邻独立暂存行；边界歧义时保留上游组合 hunk 行为，先用既有 review.Build/splitDiffView 显示“当前 index → 提议 index”，必须确认后才发布。预览版本/路径变化、HEAD/index/磁盘变化、外部锁与恢复失败均拒绝。Git StageText 的 ls-files 改为 literal pathspec，并传递读取错误，避免静默降级文件模式。当前限定已在 index 的常规文本，更多 index 形态仍继续迁移。

cmd/mana/editor_changes.go 绑定原工作区，允许所选缓冲未保存，保护其他脏/保存/打开中的缓冲、运行/关闭中的同仓库终端；发布后刷新所属会话的自动 diff。命令、键位、确认、UI 像素/滚动、100k 跟踪文件输入、EOF/Unicode、共享撤销、CRLF、恢复与真实 OpenSSH 均有回归。最终整包与分发验证见 docs/validation-0.41.md；完整 Mayoi 基线仍未达成。

## 0.40 行内 Blame

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。cmd/mana/blame.go 改编 cmd/mayoi/blame.go 的停留、格式与开关；internal/mayoi/editor/view.go 改编 editor.go 的行尾测量/淡色绘制，api.go 增加无 IO 缓存回调。复用已导入 internal/git/git.go BlameLine、settings.Prefs.Blame 和 GitLens 别名映射；测试参考 cmd/mayoi/git_test.go TestBranchesAndBlame，保留 MIT。

MANA 使用每工作区单 worker、不可变缓冲快照、10 秒上下文、取消与 generation/path/version/视图关闭校验；快速切行只保留下一目标。光标/分栏焦点、换行/评论避让沿用基线，文件树/仓库刷新/设置/SSH 状态变化使缓存失效；后台隐藏工作区不新增 Git 轮询。CRLF 测试复现规范化缓冲导致已提交行归属消失，现由 api.go UsesCRLF 提供编码信息，在 worker 恢复原换行后交给 Git；core.autocrlf 两种设置均通过。设置字段已存在，未改变会话/缓冲格式。实际控件、未保存行、迟到/关闭、原生分栏绘制与真实 OpenSSH 断言通过；全量及分发验证见 docs/validation-0.40.md，仍不宣称完整 Mayoi 基线已达成。

## 0.39 Continue / Abort

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。cmd/mana/scm_operation.go 改编 cmd/mayoi/git.go continueOp/abortOp/abortOpOf；internal/mayoi/git/operation.go 及 git.go 复用已导入 internal/git/git.go Continue/Abort 并补检查式状态读取、sequencer todo 类型与目标树路径读取。internal/sourcecontrol/operation.go 为 MANA 恢复适配层，测试参考 internal/git/git_test.go TestConflictContinueAbort/TestRebaseConflict，保留 MIT。

MANA 在原生 Git 执行前保存 HEAD/branch、原始 index、操作元数据（含 autostash 线索）、当前修改，以及潜在 checkout 目标处被忽略/未跟踪文件的内容；执行前重复检查。Git 自行管理 sequencer 与真实索引锁；不使用替代 index 执行 Continue/Abort，也不宣称操作后的自动撤销。记录单文件 16 MiB、合计 64 MiB、修改路径 20,000、元数据项 4,096 上限；非普通修改文件/逃逸路径拒绝。原会话及检查点格式不变，新增 source-operations 手工恢复记录。

原生 SCM 控件/命令绑定原仓库、锁全仓库缓冲，阻止受管会话与运行/关闭中的所属终端；Abort 及子目录 Continue 确认整个仓库范围。继续前要求解决和暂存；非 rebase 可自定义消息，再次冲突保持暂停，新草稿不被旧回调清除。四类 Continue/Abort、过期/foreign lock/持久化失败、重复冲突、ignored collision、SSH loopback、窄窗实际控件与冲突暂存测试通过；全量与原生验证结果见 docs/validation-0.39.md。仍不表示完整 Mayoi 基线已达成。

## 0.38 Commit & Push

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。cmd/mana/scm_commit.go 改编 cmd/mayoi/scm.go commit(push) 的成功后推送与 stage-all 选择，复用既有 MANA CommitPlan、索引锁及恢复记录。internal/mayoi/git/git.go 的 Push 提取共同实现，普通 Push 行为保留；commit_push.go 添加完整提交 OID、所属分支检查、固定 refspec 及首次 tracking 设置。测试参考 cmd/mayoi/git_test.go TestPushPullFetch 与已导入 internal/git/git_test.go，保留 MIT。

CommitWithResult 在既有提交事务内取得 HEAD/branch 和持久恢复记录，旧 Commit API 保持兼容。仅提交完整成功后进入绑定原 Repo 的 push；切换 UI 项目不改变目标，提交后外部 HEAD 已变化则拒绝，pre-push hook 中变化也不会扩大已固定的内容。首次 push 用已有 fetch refspec 解析 tracking 目标，Git branch 命令写 upstream；没有隐式 force。推送拒绝保留本地提交和恢复记录，不重做提交；新草稿不被旧完成回调清空。Stage-all 和目录外暂存确认保留推送意图，取消后清除；detached 会话在 stage/commit 前拒绝组合动作，普通 detached Commit 保留。

本批还固定测试源仓库/本地 bare remote 的签名与 hooks 路径，避免夹具继承用户设置；产品仍沿用真实 Git hooks/签名配置。窄窗口 UI、首次 tracking、自定义 fetch、提交/推送失败、非 fast-forward、跨项目、固定 OID 与恢复记录等定向测试通过。整包与原生 smoke 结果见 docs/validation-0.38.md，仍不表示完整 Mayoi 基线已经达成。

## 0.37 全局替换

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。internal/mayoi/search/replacement.go 改编 cmd/mayoi/search.go replacementsIn/replaceText/replaceInFile/replaceInDoc；cmd/mana/search_replace.go 与 search.go 改编 replaceMatches/replaceAllInFiles/showSearch/searchHeader/searchMatchRow/matchPreview，复用 view.go plural。保留 MIT，图标复用已导入的 Lucide iconReplace，未新增品牌资源。测试改编 search_test.go TestReplaceInFiles/ReplaceOneMatch/SearchViewKeys，扩展 Unicode、上限、窗口布局及跨工作区保护。

MANA 的打开文档使用已导入 editor.ApplyEdits：每个共享缓冲一次撤销，超过 500 个匹配沿用整缓冲编辑；不自动保存。未打开文件逐个在 worker 使用现有 editor.ReadDisk/WriteSave，保留 CRLF、权限和外部修改检查。确认冻结搜索 generation、匹配指纹、范围和替换模板；过期正文拒绝，失败按文件报告，成功项保持，不宣称跨文件原子事务或闭合文件的编辑器撤销。相比原单项直接替换，MANA 当前三个入口均确认范围与磁盘写入影响。

单条、单文件和全部结果入口及 Ctrl/⌘ Shift H 已接入。搜索保留脏缓冲、include/exclude、大小写/单词/正则与系统 OpenSSH；替换拒绝重叠工作区、运行/关闭中终端及 Git/保存/打开任务。Windows 本地路径别名复用打开缓冲，远程 POSIX 名称保持大小写敏感。正则捕获在完整搜索正文中取得，相对偏移供预览展开，避免片段丢失词边界/锚点；基准后改为仅替换预览开启时采集，普通搜索沿用原路径，无捕获模式不增加捕获数组分配。大预览缩略，最多记录 32 组供预览，实际替换仍重新匹配验证。模板、输入/输出、打开文档计划和最坏捕获索引均有上限。完整回归、原生 smoke、分发测量与搜索 worker 基准见 docs/validation-0.37.md。

## 0.36 关闭文件夹与项目

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。cmd/mana/close_scope.go 改编 cmd/mayoi/app.go closeFolder、columns.go closeTabs/closeAll、session.go closeKeeping 及 projects.go closeProjectThen/dropProject；保留 MIT。测试参考原 app_test.go/projects_test.go 的脏关闭、保存、保留布局及项目释放场景，扩展 MANA 目录/会话所有权与异步退出保护。并非照搬 Mayoi 的多窗口关闭；MANA 关闭最后项目后保留欢迎窗口。

Close Folder 释放当前源目录或当前隔离会话的文件、所属终端和监控；Close Project 释放该逻辑项目及其会话并移除项目栏项。先完成 CAS 保存或明确丢弃、持久化布局/关闭状态，再释放资源；保存冲突、损坏状态文件均保持打开。会话记录、worktree 和 checkpoint 不删除，其他项目缓冲与共享 SSH 主机连接保留。显式作为独立项目打开的 worktree，其缓冲和自有 shell 不随原项目关闭；补 shellPlaceholder 所有权判断。

复用 settings.State/Session 并增加可选 manaClosedProjects、manaActiveProject、manaActiveSession 与 manaClosed；旧 JSON 不变更结构要求，空活动项目表示保持欢迎页。关闭的项目不因 Store 会话重新出现，显式 Open Folder/会话选择可重开布局和监控，不自动启动 agent。关闭前失效 monitor/review/terminal generation，真实进程退出前保留目录保护。0.35 macOS CI 发现双 shell 测试只等待第一个 Done，现等待两者；没有放宽产品退出保护。验证记录见 docs/validation-0.36.md。

## 0.35 紧凑项目栏与界面收敛

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。project_rail.go 改编 projects.go railView/railTab/railDrop/move/projectWords；测试扩展 projects_test.go 的 rail、后台任务、保持编辑器与排序场景。MANA 保留单窗口和独立 worktree，会话头像沿用同一栏，白点表示未保存、数字表示待处理提醒；既有展开导航和创建会话入口保留。ProjectTabs 偏好控制紧凑/展开布局，新配置默认紧凑，已有偏好保持。

State.manaProjectOrder 保存路径顺序，最多从保存项恢复 64 个、不保存命令/正文。新增目录先作为元数据，首次选择/本地自动恢复仍走异步 resolveFolder 校验，拒绝 .git/逃逸入口；远程元数据不自动连接，CLI/已选会话优先。坏 state.json 拒绝覆盖并恢复排序，保持 Sessions/Review/Columns/TerminalPanel。完整跨窗口合并与自定义项目图标继续迁移。

icons.go 提取原 icons.go 的七个 Lucide 小图标以及 view.go iconButton，路径未修改；只把调色板字段适配到 MANA。Go helper 为 Mayoi MIT，图标为 Lucide ISC / Feather MIT，完整官方许可证另行保留并随分发复制。许可证固定来源 lucide-icons/lucide `e715245d62667c800e7f54c94b1b023692e900a3:LICENSE`，SHA-256 `b495047bd93a9b06913511076f504daba17d5bbeb3e0650f3bb53a4220329c57`。不导入 Mayoi 品牌或应用插画。

文件工具栏使用项目短名和完整路径 tooltip，保留所有按钮/快捷键/可访问标签，减少长路径溢出。运行中 agent 收敛禁用的启动控件，Configure/Expand 继续可用。补具体终端关闭后的焦点恢复、普通仓库最大化、栏内 agent Expand 保留 VT、键设置中禁止关闭隐藏终端，以及显式 --repo 优先于旧会话选择。另修复 0.34 CI 暴露的 macOS Ctrl 反引号路由遗漏与 MyGo deferred PTY 启动取消过早 Done。third_party/mygo/plugins/terminal/terminal.go 在未发布进程被关闭时排空输出，沿用两秒 hangup/kill 并等待真实退出；私有 startPTY 测试注入在 spawn/发布间确定性暂停。原行为通过 Go overlay 复现 Done 早于退出，修复后三轮通过。应用对已启动和关闭中的 VT 保留运行期目录登记，退出前继续索引/hunk/回退保护，结束后清理；不把运行期句柄写入会话数据。测试/原生 smoke/体积和性能见 docs/validation-0.35.md。

## 0.34 编辑区多终端与关闭重开

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。继续改编 panel.go newTerminalTab/terminalToColumn/removeTerminal、reopen.go 的 termDir 元数据与恢复、columns.go 标签选择/相邻栏移动、platform.go shellSkips/shellSkip；terminal_keys.go 保留 MIT。测试扩展原 app_test.go TestReopenClosedTerminal / columns_test.go TestTerminalInAColumn 与已导入的终端/审阅测试夹具。

MANA 按工作区保存终端身份与上限，多终端同栏共享布局、各自保留 VT/进程；构造仍异步，焦点绑定具体目标。关闭编辑区 shell 只保存目录和位置，重开默认 shell；关闭受管理 agent 标签返回面板并保留进程。布局恢复 shell 为独立就绪入口，不自动执行命令；保留旧 Terminal 标记的 agent 行为。

Windows Ctrl W 原生回归复现外层全局关闭快捷键截走 shell 输入，现按实际终端焦点过滤外层快捷键，复用 Mayoi shellSkips，缓存解析。macOS 在无原生菜单路径下补 Command 与 Ctrl Tab 的 UI 路由，Ctrl 行编辑键继续给 shell。输入、评论发送和 SSH 粘贴保留目标/目录/generation 保护；提醒按真实事件计数，清除 owner 与子终端一致。完整拖放/任意混合排序、面板恢复及自动恢复进程继续迁移。验证见 docs/validation-0.34.md。

## 0.33 独立工作区终端

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。terminal_shell.go 改编 panel.go 的 startTerminal/spawnTerminal/newTerminal；terminal_scope.go 与输入路由改编 panel.go/keymap.go 的 keyTerm 身份。保留 MIT 声明。复用已有 Ghostty 启动、字体/主题、SSH TerminalCommand 和原生剪贴板；不创建伪 checkpoint 或替换 agent 会话。MANA 加入工作区最多 16 个 shell、owner/目录/generation 校验、晚到构造结果关闭、独立关闭及重叠目录的进程保护。

面板可选择现有 agent 或独立 shell，移动继续复用 VT/进程。主题热更新和 SSH 断开覆盖所有终端；退出仅通知所属会话，不对 shell 调用会话存储刷新。保存的 TerminalKind 区分 shell，当前重启不恢复 shell，也不自动启动 agent。实际本地双 shell 回归由既有原生终端测试场景扩展；完整结果见 docs/validation-0.33.md。

## 0.32 会话终端右侧锁栏

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。terminal_columns.go 改编 columnlock.go terminalToLockedRight/moveTerminalToLockedRight 与 panel.go terminalToColumn/terminalToPanel；保留 MIT。复用原有会话、Ghostty VT 和进程，移动不调用 launch/terminal.New；面板与栏只显示一个视图。已有文本栏保持共享缓冲，锁栏仍避让隐式文件打开。终端栏复用返回面板和锁栏空位，不重复创建同一会话终端。

Column/Tab.Terminal 保存位置；恢复仅重新关联同一工作区的已加载会话，不自动启动 agent，重复终端标记不产生多视图。活动终端栏不提供隐藏文档为当前文档，移动保留 generation、输入、会话目录和脏缓冲/Git 保护。用户返回编辑器时取消旧的待焦点请求；关闭最后文档可显示同栏终端，含锁栏时保留工作栏。

真实 VT/内存连接测试覆盖移动、返回、单次输入、画布边界、焦点切换、现有面板、布局恢复与不启动进程。原生 smoke 增加实际运行的演示进程跨栏往返并检查同一 VT/generation/running，保留原自动 diff/回退闭环。当前接入现有会话终端；完整多终端创建、终端关闭历史/拖放及全部跨类型标签继续迁移。见 docs/validation-0.32.md。

## 0.31 文件与搜索侧栏

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/file_sidebar.go` 改编 view.go 的 toggleSidebar/toggleSidebarRight/splitter，复用已导入 settings.Layout；保留 MIT。file_sidebar_view.go 仅从 MANA 原 files.go 提取已有文件树/搜索，不引入第二套文件逻辑。编辑区与侧栏使用固定 key，在隐藏或左右重排后保留视图，并继续使用已有重挂载选区恢复。

MANA 增加可聚焦的分隔条、左右键调宽、160–600 限额及按可用宽度约束。隐藏/宽度按工作区保存，SidebarRight 为全局偏好。单独合并 Layout，全部旧标签不可用时也不覆盖 Columns/Review/TerminalPanel；坏 JSON 拒绝覆盖。Explorer/Search 打开侧栏，输入控件可用全局键；Windows/Linux 的 Ctrl B 只在聚焦的 Vim 编辑器、VimCtrlKeys 开启时让给 Vim。

当前接入文件/搜索侧栏；项目/会话导航及 SCM 的完整统一布局仍继续迁移。测试覆盖隐藏释放编辑宽度、共享脏缓冲、鼠标/键盘调宽、右移、偏好/状态、绑定覆盖、Vim 与搜索输入框、不可用标签及坏状态。见 docs/validation-0.31.md。

## 0.30 重开关闭标签

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/reopen.go` 改编原 reopen.go 的 closedTab/rememberClosed/reopenClosed/closedColumn，保留 MIT。文本/图片关闭历史上限 30 条，按工作区隔离，仅记路径、原栏/顺序、权重、选区/滚动、预览及当前代换行选择。未确认的脏关闭/取消不进入历史；确认丢弃后重开磁盘正文，不复活丢弃文本。文件删除操作不记为用户关标签。

保留 MANA 异步 IO 和路径验证。后台打开完成后复核源操作锁、工作区/栏/当前标签和 generation；取消/导航使旧结果失效，关闭未发布文档并保留描述。仍打开的文件复用共享缓冲/撤销，不重读覆盖脏正文；原栏已移除时在原位置重建，历史中同栏的其他条目跟随新栏。不可用文件跳过，所有失败报告错误。快捷键 Ctrl/⌘ Shift T 在空编辑区仍可用，命令宏等待读取并跟随自己恢复的栏。当前不包括终端/diff 关闭历史，也不持久化关闭历史。

验证场景从 Mayoi app_test.go 重开文件/图片/预览及分栏改编，并补 MANA 脏缓冲/取消/范围保护、宏与系统 SSH，见 docs/validation-0.30.md。

另外直接编译固定 Mayoi 未修改的应用/原 editor_bench_test.go，用临时 modfile 指向同一 MyGo fork，和冻结 MANA 0.29 顺序测量 headless 单文件空闲/滚动帧。此为有限场景比较，布局与功能接入程度不同；没有将基线源码/测试二进制作为产品代码导入，也不宣称完整性能对齐。条件与全部样本见 docs/performance-frames-2026-10-18.md。

## 0.29 锁栏与标签换行

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/columnlock.go` 改编原 columnlock.go 的 fileColumn/toggleColumnLock，保留 MIT：隐式文件打开绕开锁栏，显式选择/移动仍可进入；锁栏清空后保留，无工作栏时在左侧创建。使用既有共享文档和异步 open，不把锁栏当作只读文件。MANA 的八栏上限要求保留一个工作栏；全锁的旧布局在上限内恢复一个工作栏。布局继续复用 Column.Locked/FileColumn。

editor/views.go 的独立 wrap/WrapGen 与命令 view.wordWrapTab 改编原 wrap.go 的 wraps/toggleTabWrap 及 columns.go ownWrap；仍调用已迁移原生换行几何。全局 WordWrap 变化后标签重新跟随全局；Fork 继承当前选择，之后每视图独立，恢复时复制指针值。全局修改会刷新布局持久化，隐藏标签不残留旧代选择。暂不宣称 diff 标签独立换行完成。

原生 UI 测试从 columnlock_test.go/wrap_test.go 的场景适配，覆盖文件打开目标/焦点、空锁栏、重启、上限、Alt+Z、全局变化及多视图；修复分隔条不应抢焦点、空栏焦点和切栏键先于文本导航。见 docs/validation-0.29.md。

## 0.28 文件布局恢复

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/layout.go` 改编原 `cmd/mayoi/columns.go` rememberTabs/restoreExpanded/restoreTab/restoreEditor/restoreTabs，复用已导入 settings.Column/Tab/Session 结构；保留 MIT。editor 的 ViewState/RestoreViewState 提取原选区截断和滚动恢复，应用保存各视图、当前栏、栏宽、图片标签、Markdown/SVG 预览和展开目录。

MANA 将恢复读取改为两个后台 worker，UI 线程一次应用，重复文件只打开一个共享缓冲；旧任务通过 generation/关闭/取消检查丢弃并关闭未发布文档。目录和文件重新经过工作区/VFS 校验；拒绝越界、Git 元数据与逃逸链接。图片恢复缓存上限 128 MiB，淘汰后保留标签并按需重载。最多恢复八栏、256 个唯一文件及 256 个目录。

布局变动 250 ms 去抖，关闭窗口前冲刷已变更状态；只写 state.json 的布局字段，保留 Review/TerminalPanel，不序列化未保存正文。不自动重启 agent。取消或全部文件不可用时保留旧布局，显式打开成功或 Retry 后继续；损坏状态拒绝覆盖。当前恢复文本/图片，不宣称 diff/终端跨类型栏恢复、拖放与锁栏已完成。验证见 docs/validation-0.28.md。

## 0.27 共享文档与文本分栏

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`internal/mayoi/editor/views.go` 与 api/document/view 的改动复用原 `cmd/mayoi/document.go` newEditor/release/main 及 `columns.go` splitRight 的共享 document / 独立 editor 结构；Root、Saving、Conflict/Missing 提升为共享 API 状态，primary 只做工作区缓冲登记，不因一个视图关闭而关闭 highlighter。复用原 editor.go 的 resync/parked/setSelection/inView/offsetInView 思路，保留非活动栏的逻辑光标和视口，以及重新挂载后的选区。帧检查沿 view.go 的 c.Now/shownFrame；共享状态全部在 UI 线程变更。

`cmd/mana/columns.go` 改编原 columns.go 的文本分栏、激活、循环焦点、标签移动/目标去重和空栏移除；分隔条沿原 view.go splitter/列权重。`column_view.go` 从已有 MANA 单编辑区提取，不复制另一套编辑器；文件/Git 锁、快捷键、Vim、查找、评论、两类预览继续调用原接入。共享缓冲归属检查和 canonical disk/autosave 调度保持一个文件的一份 IO/冲突状态，异步打开绑定原栏，关闭后不重建旧栏。

此批首先接入最多八个文本栏，图片仍使用现有完整查看区；不宣称原 Mayoi 全部跨类型拖放/锁栏/终端分栏和布局恢复已完成。核心/UI 测试覆盖共享编辑/撤销/保存期间继续编辑、独立光标/滚动、背景视口停放/恢复、只读锁/冲突、primary 视图关闭后脏缓冲仍阻止 Git、当前栏保存、异步打开、拖动调整和移动目标去重；记录见 docs/validation-0.27.md。

## 0.26 SVG 预览

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/svg.go` 改编 `cmd/mayoi/viewer.go` followSVG 与 `viewer_test.go` TestSVGPreview，保留 MIT。使用同一 MyGo ui.ParseSVG 和已迁移 imageview 的几何/绘制；MANA 以源代码/预览分栏接入现有文件缓冲，将解析移到 worker，250 ms 去抖、单 worker、不可变文本快照、generation/版本与关闭状态检查，坏输入保留上一张有效 SVG。

增加 2 MiB 文本限额、有限正数尺寸验证，保留 float32 小数尺寸；不引入 WebView 或额外浏览器渲染器。SVG 支持范围沿用固定 MyGo（不含 SVG 文本、嵌入图片、pattern、marker、filter）。图片与 SVG 的自定义键绑定各自 viewer 身份，宏等待 SVG 解析，关闭/重命名/Save as 取消旧任务。

原生 UI 回归覆盖未保存更新、无效/恢复、分栏画布的实际尺寸、缩放、旧快照丢弃、关闭、尺寸/大小限制和宏 open→preview→zoom；截图检查实际复现并修复 percent 尺寸在自动 flex 栏内导致画布为零的问题。原生 smoke 增加隔离会话 SVG 的打开、未保存更新、undo 与源目录/另一会话不出现该文件的检查，结果见 docs/validation-0.26.md。

## 0.25 原生图片查看器

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`internal/mayoi/imageview/view.go` 提取 `cmd/mayoi/viewer.go` 的 fitScale/maxScale/scaleIn/place/zoomAt/zoomBy/viewerInput/checkers/checkTileOf/intersect，保留 MIT；viewerView 绘图适配导出的 MANA palette，无上游图标/品牌。`load.go` 改编 readImage/decodeImage，先校验工作区及解码尺寸，再创建位图；与原上游对大图先解码再缩小不同，MANA 当前对超限图明确拒绝。

`cmd/mana/images.go` 接入原 open/reload/zoom/tab 行为，沿用已有 VFS 与 editor.ValidatePath，后台 worker 不更改 UI 状态。每工作区最多两个解码任务、128 MiB 非活动位图缓存；保留标签/缩放状态，重新激活时加载。文件树更新、既有重命名/删除与当前文档命令接入图片，隐藏文本不能因图片快捷键而被编辑。宏等待当前图片读取，自定义键绑定原 viewer 身份。

核心和应用测试改编原 `cmd/mayoi/viewer_test.go` 的打开/重复打开/缩放/滚动/拖动/磁盘跟随场景；测试保留原注释所述 Tester 滚轮不携带修饰键的约束，通过显式 InputEvent 验证修饰滚轮。MANA 新增解码前限额、范围、真实系统 SSH、脏缓冲保持、重命名/关闭旧结果、两 worker 排队和缓存淘汰。SVG、图片标签完整布局持久化和超限大图继续迁移，记录见 docs/validation-0.25.md。

## 0.24 终端面板与异步结果保护

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/terminal_panel.go` 改编 `cmd/mayoi/view.go` main/splitter 与 panel.go 的高度约束、顶部拖动、隐藏/最大化。保留 MIT，使用原有会话终端，不另造终端核心。MANA 增加分隔条焦点/键盘微调、按工作区持久化的 manaTerminalPanel 字段，释放拖动后保存，合并已有 Session/Review 状态；旧文件缺字段保持默认。坏 state.json 保留并报告失败。

0.22 CI run 39035966242 macOS/Linux 成功、Windows 应用测试出现评论复制和保存后 diff 等待失败。MANA 修复评论 revision（用户修改）与 gen（含后台定位）混用导致合法复制丢弃；保存完成主动请求匹配会话 diff，不仅依赖文件系统通知。重复三次原失败场景通过，新增隔离监视目录的测试验证保存请求。继续保留真实用户修改时的过期结果保护。

原生 UI 测试覆盖拖动/键盘调整、隐藏/最大化/恢复、原 terminal/generation/未保存缓冲保留、工作区隔离、持久化、评论保留和损坏状态拒绝。完整终端标签/分栏尚未迁移，结果见 docs/validation-0.24.md。

## 0.23 命令宏与参数动作

固定 `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/key_macro.go` 改编原 `cmd/mayoi/keymap.go` 的 runCommands/chainStep/pumpChain；`key_arguments.go` 改编 vscode.open、Explorer 文件命令参数处理，保留 MIT 头。`key_macro_test.go` 参考原 keymap_test.go 的 runCommands/open 场景，接入现有原生 UI 和真实临时 Git 仓库。

MANA 的宏等待现有异步打开/保存、任务与 SCM 刷新，确认框暂停后续步骤；失败/取消停止，已完成步骤保留。与上游跳过未知命令的行为不同，此处遇到未知命令即停止，以避免继续写入。限制每层 256、总计 1,024 步，防止嵌套无限扩展。每步通过 UI 队列推进，避免同帧重建重复推进；原工作区和终端 generation 约束仍保留。应用错误状态统一经 reportError 计数，使异步失败能终止等待中的宏。

文件参数调用现有 editor.Open/VFS 及确认流程，保留工作区范围、Git 元数据、symlink、脏缓冲和运行中 agent 保护。当前只开放工作区内路径，不宣称任意外部文件已支持。验证覆盖嵌套 open/type/save、保存后 stage、保存冲突不暂存、未知/缺失/元数据文件停止、取消创建、作用域/预算、真实 VT 进程替换，以及中文/空格 file URI 与 Explorer 目标。详见 docs/validation-0.23.md。

## 0.22 快捷键配置与焦点路由

固定 `119343b4458453c0a52f9bce8238fc5903cd9eff`。继续复用已导入 `internal/keymap` 的 JSONC、按键/组合键、when、Lookup/Removal/Last/Watch。新 `cmd/mana/keybindings.go` / `keybindings_settings.go` 改编原 `cmd/mayoi/keymap.go` keyPlace、takeKeys/keyInput/keyStroke/windowKeys、whenContext、commandNames 与 load/open 流程；`key_aliases.go` 原样提取 vscodeCommands 映射，保留 MIT。只有已接入的 guarded registry 命令实际运行，未实现的参数动作不会伪装为成功。

MANA 使用原生配置面板编辑 JSONC，复用 settings.persistJSON 原子写入，保存前复核外部修改；坏解析/规则保留上一份有效 map。面板自身不运行自定义字符键，模板注释改 MANA 名称。编辑器 API 接入路由、暂时文本阻止、只读查询与按选区插入；先保留文件/Git 输入锁，再处理自定义键，随后原有 Vim/编辑逻辑。所有应用输入框、树、diff、终端和窗口路由分别标记焦点。别名表按命令预索引，默认编辑键只解析一次，空 map 跳过额外输入回调。

排队动作绑定原项目/文档与 terminal pointer/generation，切换工作区取消旧组合键；窗口失焦清除 held/chord。测试改编原 `cmd/mayoi/keymap_test.go` 的编辑器组合键、输入框、不泄漏字符、覆盖/移除场景；MANA 补充实际 VT、锁、外部保存冲突与热加载、跨文档/项目/进程保护。完整 runCommands 宏、vscode.open 与文件参数动作仍待迁移。

补测先复现提交消息框抢先处理已重绑的 Ctrl/⌘ Enter、原生 Outline 抢先处理已重绑的 Right。MANA 默认提交/保存/选择器快捷键逐个让位，并为文件树接入原生选择/焦点与 Enter 打开。固定 MyGo 的 ui/handler、element、context、runtime、input、api_gen 增加显式 opt-in HandleKeyFirst，仅在聚焦且非 disabled/inert 元素上先试用户 keymap；返回 false 保留原先顺序，文本/IME/keyup 继续 HandleInput，过渡快照不保留该回调。编辑器仍先检查活跃文件锁。实际 UI 回归覆盖方向键覆盖及原生回退、Escape 仅取消组合键、覆盖提交键不提交；详见 third_party/mygo/MANA_PATCHES.md。

文件树名称点击同步行选择、目录展开/收起与 Enter 打开改编原 `cmd/mayoi/sidebar.go` 对应流程，补齐原 MANA 只处理文件名点击的接入。原生列表保持未映射方向键；Explorer 命令请求焦点。打开文件/搜索/SCM 关闭偏好面板，隐藏 diff 不参与评论选区。

## 0.21 终端剪贴板与远程上传

固定 `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/terminal_clipboard.go` 改编原 `cmd/mayoi/transfer.go` terminalPaste/uploadPaths/quotePaths/transferStatus 与 `filedrop.go` shellQuote，保留 MIT；复用已导入 `internal/remote/transfer.go` Conn.Upload、临时目录、tar 流、进度和取消。支持本机文件/文件夹及纯 PNG 向 SSH 终端上传；跨主机复制与通用文件传输 UI 仍待接入。

MANA 使用 OnPaste 收到的明确 Data 快照，PNG 校验/临时文件写入在 worker，单张 32 MiB；本地临时文件私有并在结束后删除，远端文件供目标程序继续读取。完成时严格检查原 session、terminal 指针、generation、存活状态与 bracketed paste，不追加 Enter；不在不支持时裸发送多行。退出/重启/断线取消上传，其他会话不受影响。原生 ClipboardAsk 和 OnPasteStatus 接入，不修改 MyGo 剪贴板协议；本地截图走已有 Ghostty 协议。测试用实际 DLL、内存连接与临时系统 OpenSSH，包含本地空粘贴触发、远端字节/特殊文件名、取消、旧 generation 和 OSC 52 Allow/Deny。未请求模型。

`internal/sshtest` 将临时主机 TMPDIR 指向其私有测试目录，上传夹具随测试清理，不使用外部主机。完整终端布局、跨主机传输和平台实机图片验收继续进行。

## 0.20 随包原生库分发配置

Mayoi 基线不变。MyGo 固定 f58e5a0d8ba9，`plugins/terminal/internal/library/library.go` 的 download 原函数移至 `download.go`，默认行为不变；`mana_bundled` 标签改用 `download_bundled.go`，正式程序缺库时提示恢复分发文件。保留显式环境路径、资源/程序旁/缓存查找，构建脚本继续下载并核对固定 SHA-256 后附带原生库。该标签仅排除运行时开发下载路径，不关闭 Go 内联，不改变 UI、VT 或 SSH 协议。详见第三方补丁记录与 0.20 验证。

构建脚本与 CI 使用同一标签，新增依赖包测试验证缺库不发 HTTP 请求、错误可操作以及显式覆盖路径。分发来源摘要和许可证继续保留，完整逐文件历史在本文件；不宣称全部性能已对齐 Mayoi。

## 0.19 行内评论、范围摘录与导航

固定 `119343b4458453c0a52f9bce8238fc5903cd9eff`。`internal/mayoi/reviewnote/excerpt.go` 改编原 `cmd/mayoi/review.go` excerpt；`note.go` 增加原 byPlace / stepIn。保留 MIT，摘录复用已有 diff 的 unified 行，不重新比较文件；MANA 增加版本边界、20,000 行与字节限额。RelocateIn 保留最近匹配及平局取较早位置，慢路径改 KMP，增加随机参考对照和极端持久化行号测试。

`cmd/mana/review_inline.go`、`review_selection.go`、`review_editor.go` 参照原 review.go 的行内卡片、commentDiff/copyExcerpt、goToNote/stepReviewNote、followNote 流程；`internal/mayoi/editor` 接入原生行旁提示和菜单。MANA 保留基础 diff 行索引，卡片加入行内可变高度；按工作区、Session/Unstaged/Staged/Commit 与新旧侧过滤，异步快照及 generation 检查防止过期定位覆盖新编辑。未找到原文保留引用，未保存缓冲不写盘。导航使用既有 CommitInfo 和 SCM key；仅展开目标折叠区。没有导入上游品牌或图标。

`review_follow.go` 为 MANA 后台定位适配，`review_inline_test.go` 覆盖版本隔离、历史/删除侧跳转、未保存标记、折叠展开、Shift 鼠标/键盘范围与混合摘录；核心摘录/定位测试独立运行。0.18 三平台 CI run 39023308806 已通过。完整 Mayoi 功能与性能对照继续进行。

## 0.18 审阅评论基础

固定 `119343b4458453c0a52f9bce8238fc5903cd9eff`。新 `internal/mayoi/reviewnote/note.go` 提取原 `cmd/mayoi/review.go` 的 note identity、relocate/relocateIn、where/ref、fence、formatReview、restoreReview；保留 MIT，字段通过既有 settings.ReviewNote 持久化。`note_test.go` 改编原 `cmd/mayoi/review_test.go` TestRelocate/TestFormatReview。MANA 增加极端持久化锚点的溢出/搜索边界，保留原片段与 outdated 标签。

`cmd/mana/review_comments.go` / `review_comments_view.go` 适配原 editorExcerpt、startDraft/saveDraft、copyReview/sendReview、clearReview/restoreNotes 的流程；原生浮层与命令/文本菜单接入 MANA 的源目录和会话。settings.ReviewNote 增加可选 ID/Layer，使用 settings.Session.Review 保存，坏 state.json 不覆盖；清理最近项目保留未发送评论。旧数据字段不删除。磁盘/SSH 读取转入 MANA 后台任务；复制带代码围栏和位置，粘贴绑定同一会话与进程 generation。

固定 MyGo f58e5a0d8ba9 的 `plugins/terminal/paste.go` 增加 MANA PasteDraft：仅 bracketed paste 模式排队 Ghostty 编码，不加 Enter、不回退为裸多行输入；普通 Paste/PasteData 保留。来源和局部补丁详见 `third_party/mygo/MANA_PATCHES.md`。实际 VT + 内存连接回归检查编码、终止序列过滤与目标变化，无 shell/模型请求。此批不宣称上游全部评论交互已迁移：行内卡片、完整 diff 范围选择与评论导航继续进行。

## 0.17 源文件撤销与 Git 操作状态保护

固定 `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/scm_discard.go` 的文件 discard/确认交互来自 `cmd/mayoi/scm.go`，保留 MIT 声明；接入 MANA 原有文档 IO 锁、目录范围与独立文件恢复。`internal/mayoi/git/git.go` 原 Discard 增加 literal pathspec；新 index_file.go 的普通 Git mode/大小/checkout filters 沿用 MANA 已有 `workspace/file_actions.go` wholeFileTarget 的做法，先准备内容再写工作文件，保留原始字节和暂存边界。

`internal/sourcecontrol/discard.go` 为 MANA 新增的源目录事务适配：真实 index 锁、替代 index、文件原始/目标准备、发布前记录、校验和与严格 Undo。16 MiB/文件，先支持 index 中的普通文件；未跟踪删除、批量 discard 和 symlink/submodule 仍保留缺口。不会将源目录伪装成 Store 受管会话。

`internal/mayoi/git/operation_idle.go` 状态名沿原 git.go InProgress，保留 MIT；MANA 改为读取 Git 目录并传播失败，再补 sequencer/bisect，用于不保存 Git 操作元数据的写路径。旧会话/SSH 的预览、hunk、组回退/恢复及 source index/commit undo、分支/Pull 加入检查，读取 diff 不受此限制。测试先复现 resolved merge 与预览后新增标记仍会改文件的问题，修复后拒绝；新增文件恢复、UI、实际系统 SSH 与损坏记录回归。

## 0.16 自动审阅布局与读路径优化

继续固定 `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/review.go` 的自动布局判定复用原 `cmd/mayoi/diffview.go` splits 的每侧至少 80 代码列规则，保留 MIT 声明；适配为 MANA 实际可用区域与字体字号。原生 RichText、词级缓存与 MANA 审阅模型继续沿用，增加行内/左右分别稳定的行 key，字体/字重/OpenType/行高偏好以及自动、行内、左右三种选择。设置变化不抹掉手动选择，除非修改默认布局。

`internal/workspace` 为 MANA 原有的会话/回滚层；本批仅将只读 ReadLayers/ReadReview/ReadDiff 改为共享读锁，所有创建、hunk 与回退写入继续独占。新增真实双 worktree 基准和读取与回退并发隔离回归；没有更改上游许可或会话数据格式。基准与平台/原生验证分开记录，不宣称整体 Mayoi 性能已对齐。

## 0.15 分支与网络同步

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/branchpicker.go` 复用原 `cmd/mayoi/branchpicker.go` 的分支列表、远端同名去重、当前分支优先、模糊选择和输入新名称创建流程；`branchpicker_test.go` 从原 `cmd/mayoi/git_test.go` TestBranchPicker 改编，保留 MIT 声明。MANA 使用已有原生浮层，绑定原工作区，增加仓库范围说明、打开/保存/脏缓冲与受管会话保护。

继续接入已经导入的 `internal/mayoi/git/git.go` BranchList、Switch、Fetch、Pull、Push。Switch/Checkout 保留被忽略文件，创建分支与 tag 使用参数分隔符；新增 branch.go 校验名称及查询 upstream。Pull 沿配置的 upstream fetch 后，固定目标提交做 ff-only merge，并明确 no-overwrite-ignore；Push 明确当前分支 refspec，避免 push.default=matching 推送其他分支。未增加强推或自动 stash。`internal/sourcecontrol/branch.go` 是 MANA 新写的预览复核和操作前 HEAD/index 记录；原生 switch/merge 自己持有 Git 锁，记录不宣称能自动恢复任意后续工作文件。

本批新增临时裸仓库网络测试、被忽略文件保护、过期 index/恢复记录失败拒绝、分支控件键盘与 Escape、受管会话/兄弟目录打开保护。现有系统 OpenSSH 与会话回退回归继续运行。完整历史操作、冲突操作和源目录 discard 尚待迁移。

## 0.14 Git 提交与撤销提交

继续固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/scm_commit.go` 的多行草稿、amend、缺少暂存时 stage-all、提交后清空/撤销后恢复草稿流程来自 `cmd/mayoi/scm.go` commit message / commit / undoCommit，保留 MIT 声明；增加打开目录外暂存路径披露、仓库审阅入口、工作区状态隔离和原生缓冲保护。

仍使用已导入的 `internal/mayoi/git/git.go` Commit；新 `internal/mayoi/git/commit.go` 复用原 `internal/git/git.go` UndoCommit 的父提交/浅克隆检查，保留 MIT，增加固定提交元数据、无工作区扫描的暂存路径查询和 expected-old-value ref 更新。`internal/sourcecontrol/commit.go` 为 MANA 新增 index/HEAD 恢复记录与操作适配，复用 0.13 的 index 锁和替代 index。原会话 owned/detached/组回退规则不改写。

`internal/mayoi/remote/path.go`、git.Contains、vfs/resolve.go 增加 MANA 远端 POSIX 范围比较，Windows 上也严格区分路径大小写与主机；新增边界回归。测试覆盖真实 Git hooks（仅自有测试脚本）、首次提交、amend、过期 index/HEAD/分支、外部锁、目录外范围确认、跨工作区草稿、旧会话回退兼容和实际系统 OpenSSH。网络推送、分支和完整冲突 UI 仍未标为完成。

## 0.13 源仓库 SCM 索引事务

继续固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`（MIT）。既有 `internal/mayoi/git/git.go` 的 Stage/Unstage 是原 `internal/git/git.go` 实现，本批增加字面路径、明确替代 index 与 context 环境；首次提交前的 Unstage 仅 index 强制取消，保留磁盘内容，并仅将 Git 的缺失 HEAD 状态视为空。`internal/mayoi/git/index.go` 是 MANA 新增的流式文件 hash、元数据读取与 index 解析接口。

`internal/sourcecontrol/` 为 MANA 新写的源目录索引事务和恢复适配层，围绕复用的 Stage/Unstage 操作增加锁、过期校验、范围约束、原始 index 恢复记录、损坏恢复拒绝和 SSH token 清理。`cmd/mana/scm_index.go` 为产品接线，控件位置和单文件/批量动作沿用原 `cmd/mayoi/scm.go` stage、unstage、stageAll / entryPaths 思路，保留改动前已导入源码的 MIT 声明。未将 source worktree 伪装为受管 agent 会话；源码目录与旧会话回退各用明确的权限与恢复入口。新增本地、实际 OpenSSH、真实控件和重叠缓冲保护测试；提交/分支、源目录 discard、完整冲突/更多 index 形态继续迁移。

## 0.12 会话整文件与批量暂存

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，MIT 声明保留。`internal/workspace/file_actions.go` 的 Git 操作沿用 `internal/git/git.go` Stage/Unstage/Discard，接入本项目既有 hunk 替代 index、锁与 journal 事务；整文件回退通过固定 tree 对象及 checkout filters 准备内容，适配新增、删除、二进制、CRLF 和缺失父目录。使用字面路径参数，批量操作仅覆盖受管会话根目录。`cmd/mana/hunks.go`、review.go、main.go 和 commands.go 为 MANA 控件与命令接线；新增测试及原 hunk/SSH 流程扩展验证数据保护。源目录写入、提交/分支及大仓库检查点限制尚待继续迁移，未标为完整实现。

## 0.11 SCM 浏览、分区 diff 与词级缓存

来源固定为 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，原始 MIT 声明保留。

| MANA 路径 | 原始路径 | 实际接入与改动 |
| --- | --- | --- |
| cmd/mana/graph.go、graph_test.go | cmd/mayoi/graph.go、graph_test.go | 保留完整提交图布局算法与测试主体，调整 Git 包命名空间 |
| cmd/mana/scm_groups.go、scm_graph.go | cmd/mayoi/scm.go groupStatus、graphColor、paintGraphRow | 保留分组与绘图主体，接入 MANA 导出的调色板；计算结果按工作区缓存 |
| cmd/mana/scm.go | cmd/mayoi/git.go refreshGit/refreshHistory；scm.go 分组虚拟列表 | 适配为各工作区独立的异步状态、历史分页、所有分支、提交详情与版本浏览；后台排序/图布局，关闭后取消查询 |
| cmd/mana/diff_words.go | cmd/mayoi/diffpaint.go 的每行对 words 缓存 | 同一模型共用两侧结果；增加 1024 对 FIFO 上限、2000 字节长行处理预算；不同 Git 层隔离缓存 |
| internal/mayoi/review/model.go | 延续此前导入的 diffrows/foldRows 模型 | 保留上游 peer 字段供行内词级强调；增加暂存/未暂存分区和独立折叠键 |
| internal/mayoi/git/git.go、vfs/vfs.go、remote/conn.go | 延续相同固定路径 | 增加目录范围查询、字面路径参数、所有者 context 取消，以及 VFS Git 环境重定向保护；SSH 单查询取消不切断共享连接 |

`cmd/mana/scm_read.go` 是 MANA 版本读取适配层；`internal/mayoi/git/object.go` 从本项目已有 workspace/layers.go 提取有界、固定 blob ID 的读取算法，共用于原有 hunk/diff 和新的可取消版本查询。源仓库浏览不执行 write-tree，不改动 HEAD/index 或未保存文档。暂存、未暂存和历史数据明确标注来源；源码树 SCM 写入操作仍继续迁移，既有会话 hunk/回滚入口保留原保护。

上游 Git Log 的“空仓库”分支仅将 HEAD 不存在视为空，取消/断线错误向上传递，避免误清空历史。范围查询避免打开子目录时扫描上层仓库的其他目录；测试夹具额外隔离开发环境的祖先仓库。新增测试覆盖字面目录名、空提交历史、进程取消、继承 GIT_DIR 等变量、blob 限流、同路径跨层折叠/词级缓存与源仓库只读校验。

## 0.10 普通目录、最近项目与 SSH 端口转发

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，MIT 声明继续保留。

| MANA 路径 | 原始路径 | 适配与状态 |
| --- | --- | --- |
| cmd/mana/ports.go | cmd/mayoi/ports.go | 端口提示、localhost 链接重写、端口菜单；明确绑定原主机，切换项目不改变目标；转发失败不打开本机同端口 |
| internal/mayoi/remote/forward.go、conn.go | internal/remote/forward.go、conn.go | 共用 Windows 无 ControlMaster / ConfigFile / keepalive 参数，隐藏 SSH 进程；并发转发去重、关闭竞态处理、停止时取消 SSH 子进程 |
| cmd/mana/folders.go、recentpicker.go | cmd/mayoi/app.go openFolder；recentpicker.go | 保留当前工作区并切换目录；沿用最近目录模糊匹配和选择；普通目录无需 Git，隔离 agent 会话仍须初始提交；目录边界保护和最近状态独立保存 |
| internal/mayoi/settings/persiststate.go | MANA 新增，复用 0.8 显式保存的原子写实现 | 状态不写入 preferences 文件；损坏设置不隐藏有效状态，损坏状态拒绝自动覆盖 |
| internal/mayoi/git/ | internal/git/ 全部 Go 源码及测试 | 为后续完整 SCM 准备的后端，尚未接入产品操作入口；命名空间适配，Windows worktree 路径归一；测试固定 core.autocrlf=false，Windows 非法路径夹具改为空格/Unicode，另保留特殊路径 NUL 解析测试 |

临时 SSH 测试服务增加 direct-tcpip 通道，仅允许回环目标，用于通过实际系统 OpenSSH 核对 HTTP 传输、重连和停止；该服务与凭据只用于测试，不链接到程序。没有新增代理协议或线上服务。普通目录不会绕开会话 worktree 与回滚的所有权检查。

## 0.9 编辑与导航迁移批次

来源继续固定 `119343b4458453c0a52f9bce8238fc5903cd9eff`，保留原始 MIT 版权和许可证。

| MANA 路径 | Mayoi 原始路径 | 适配 |
| --- | --- | --- |
| internal/mayoi/find/、editor/replace.go、findpaint.go；cmd/mana/find.go | cmd/mayoi/find.go；search.go replacementsIn | 提取正则/匹配/替换模板；基于完整快照保留边界与捕获组语义；异步扫描、版本校验、工作区隔离和单步撤销；可见区域高亮 |
| cmd/mana/commands.go、commandpalette.go、command_caps.go 与测试 | cmd/mayoi/commands.go、commandpalette.go、commandpalette_test.go、command_caps.go、command_caps_test.go | 共享带保护条件的命令入口；分组、模糊查询、最近使用；尚未接入的命令不注册；修复过滤/排序修改缓存的问题 |
| internal/mayoi/keymap/ | internal/keymap/ 全部 Go 源码及测试 | 保留 JSONC、条件、组合键解析；目前只将 ParseAccel 接入默认快捷键，自定义绑定交互继续迁移 |
| internal/mayoi/editor/transforms.go、bracket_command.go、commands.go | cmd/mayoi/keymap.go toCamelCase/camelCase/sortLines；editing.go goToBracket | 提取既有编辑操作并接入命令面板、只读保护及单文档历史 |
| cmd/mana/fileops.go | cmd/mayoi/sidebar.go askNewEntry/askRename/renamed/newRemoteEntry/trash | 本地系统回收站、远程显式删除；复用工作区路径保护、独占创建、保存校验；重命名保留缓冲和历史；脏缓冲及运行中的 agent 阻止删除 |
| internal/mayoi/symbols/；cmd/mana/symbols.go | internal/symbols/ 全部源码及测试；cmd/mayoi/symbols.go documentSymbols 和 quickopen.go quickSymbols | 原算法保留，异步不可变快照与版本缓存；符号选择、Unicode 和 Markdown 标题导航 |

文件操作 UI、共用 ResolvePath 接口和新增集成保护测试为 MANA 接入代码。VFS Create 增强为独占创建，防止覆盖并发写入者。MyGo 的原生文本回调补丁及原因单独记入 third_party/mygo/MANA_PATCHES.md；新增跨帧锁与中文/emoji 组合输入回归。当前 Save As 限于工作区内新路径，完整 untitled/任意文件路径、全局替换、自定义键位等仍在清单中，不标为完成。

## 0.8 主题与基础设置

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，原始 MIT 版权和许可证保留。

| MANA 路径 | Mayoi 原始路径 | 适配与验证 |
| --- | --- | --- |
| internal/mayoi/theme/palette.go、apply.go | cmd/mayoi/theme.go 调色板/derive/paletteFor/themeSource/applyTheme；panel.go termTheme | 导出字段和选择器、应用当前 context；固定 Hex 色改为等值 RGB，减少初始化解析；未导入品牌素材 |
| internal/mayoi/theme/upstream_test.go | cmd/mayoi/theme_test.go contrast/TestButtonContrast | 保留全部主题的按钮/正文对比度测试主体，适配导出名 |
| internal/mayoi/settings/ | internal/settings/settings.go、settings_test.go | 完整存储/迁移/热加载模型；增加显式保存错误返回、原子写、无效 JSON 加载保护、减少动画偏好和 Windows 路径归一；TestSessions 夹具改用平台分隔符 |
| internal/mayoi/editor/font.go、geometry.go | cmd/mayoi/editor.go 字体度量；wrap.go geometry | 保留字体测量/Tab/行号与换行几何；接入独立 Document，动态字号和字重，更新 Vim 滚动行高 |
| cmd/mana/rain.go | cmd/mayoi/rain.go | 保留算法，接入欢迎页、聚焦与减少动态效果控制 |
| cmd/mana/autosave.go | cmd/mayoi/autosave.go 的延迟/版本校验/失焦保存生命周期 | 按 MANA 工作区隔离，复用既有冲突保护保存接口；关闭/丢弃缓冲不再自动写入，回滚锁与断线阻止写入 |
| cmd/mana/settings.go 的 terminalFont | cmd/mayoi/panel.go termFont | 保留字号与字体回退规则，实时更新已有终端，不重启进程 |

原生设置面板和旧 editor.json 的迁移接入为 MANA 新代码。Markdown 和两种 diff 使用主题调色板，设置单独存储，不改动 agent、会话和恢复检查点格式。完整基线差距按 `docs/mayoi-parity.md` 的 120 个原始命令继续推进；此批不代表已完成全部功能和性能对齐。

0.7 的 `internal/mayoi/remote/transfer_test.go` 同步调整上游 `TestWriteFileIf`：保留无 stamp 创建文件测试；有 stamp 的文件被删除后必须返回 ErrChanged 且保持删除，匹配 MANA 的冲突保护。

0.7 延续相同固定 commit，开放此前作为依赖保留的 SSH/VFS。`internal/mayoi/remote/{conn,fs,path}.go` 保留 MIT 头，新增 Windows 系统 OpenSSH（无 ControlMaster）、隐藏子进程、严格会话目录终端、系统分隔符虚拟路径及同目录原子写入/删除冲突校验。原始路径仍为上游 `internal/remote/`。POSIX 继续使用上游连接复用与 framed shell 协议。

`editor/{api,document}.go`、`search/core.go`、`markdown/{preview,view}.go` 改为通过已有 VFS 读取远程数据；新增 `vfs/resolve.go` 是 MANA 的工作区、.git 与符号链接保护层。`cmd/mana/ssh.go` 和 `internal/workspace/ssh.go` 是 MANA 接入代码，复用上游 Conn/ConfigHosts/TerminalCommand，加入连接 UI、重连提醒、远程独立 worktree、三层 diff 和带检查点的 hunk 操作；未复制上游品牌与素材。`internal/sshtest/` 是本项目的临时 SSH 协议测试服务，仅用于测试，不打入应用。验证详见 `docs/validation-0.7.md`；早期章节的“本轮未开放 SSH”描述对应当时版本。

| 项目 | 内容 |
| --- | --- |
| 上游仓库 | https://github.com/sorrycc/Mayoi |
| 初始分析与迁移基线 | 119343b4458453c0a52f9bce8238fc5903cd9eff |
| 原始版权 | Copyright (c) 2026 chencheng <sorrycc@gmail.com> |
| 上游许可 | MIT，完整原文保留在 licenses/Mayoi-LICENSE.txt |
| 当前状态 | 0.7 已接入跨平台 Remote SSH；已导入文件树、索引、基础编辑、全局搜索、左右 diff、hunk、Markdown 预览和基础 Vim；没有导入品牌或美术资源 |

当前 MyGo 运行时固定为 sorrycc/mygo 的 f58e5a0d8ba9 修订，源码子集保存在 `third_party/mygo`，通过 go.mod 的本地 replace 引用。保留运行时 Go/汇编源码、嵌入资源、模块元数据和 MIT LICENSE，省略 CLI、示例、文档、上游测试及测试夹具。功能补丁位于 `internal/text/dwrite_windows.go` 和 `internal/text/pango_linux.go`：分别保留 DirectWrite 和 Pango 不绘制的 Tab 字符宽度及光标几何，修复零宽缩进；不修改文件里的 Tab 字节。来源、差异和验证见 [MANA_PATCHES.md](third_party/mygo/MANA_PATCHES.md)。它是独立的第三方依赖，许可与 Mayoi 应用源码分开记录。

## 迁移顺序

1. 固定并获取上游基线，保留原始来源和许可证，先构建和运行其测试。
2. 优先迁移文件与文档模型、基础编辑、文件树、快速打开和全局搜索。
3. 迁移聚合 diff、左右对照、hunk 操作及现有 review 交互。
4. 迁移 Markdown、常用 Vim、终端布局、设置与主题；分别检查资源的来源与许可。
5. 补齐 Windows Remote SSH，并在 Windows、macOS、Linux 验证核心工作流。
6. 将现有会话分组、配置启动、自动刷新和可恢复回退接入基线，避免维护两套相同的基础能力。

## 每次导入的记录规则

每次复制、改写或合并上游模块时，在下表增加实际记录，并在提交说明中写出上游仓库、准确 commit 和原始路径。派生文件保留原有版权与许可证声明；必要时增加来源注释和本项目修改说明，不把上游作者替换成 MANA 的作者。

升级基线时记录旧、新 commit 以及验证结果。主题、图片和品牌资源单独核对，不因为应用代码采用 MIT 就假定所有外部素材具有相同授权。

| MANA 路径 | Mayoi 原始路径 | 上游 commit | 本地修改 | 验证 |
| --- | --- | --- | --- | --- |
| internal/mayoi/workspace/ | internal/workspace/ 全部 Go 文件及测试 | 119343b4458453c0a52f9bce8238fc5903cd9eff | 调整 import；索引先验证 Git worktree；非 Git 测试隔离祖先仓库 | 原有树监听、索引、fuzzy 排序、glob 测试 |
| internal/mayoi/highlight/ | internal/highlight/ 全部 Go 文件及测试 | 同上 | 调整 import 和来源头 | 原有分词、高亮、缓存测试 |
| internal/mayoi/vfs/ | internal/vfs/ 全部 Go 文件及测试 | 同上 | 调整 import 和来源头；保留 Windows 隐藏子进程支持 | 原有 VFS 测试 |
| internal/mayoi/remote/ | internal/remote/ 全部 Go 文件及测试 | 同上 | 调整 import；测试路径斜线归一；Windows 跳过依赖 POSIX fake SSH 的测试 | 解析与配置测试；真实 SSH 测试需环境变量 |
| internal/mayoi/editor/history.go、autoclose.go | cmd/mayoi/history.go、autoclose.go | 同上 | 提取为 editor 包 | 移植的输入、补括号、撤销测试 |
| internal/mayoi/editor/editing.go | cmd/mayoi/editing.go | 同上 | 保留独立编辑算法；移除 app 键路由和依赖装饰层的 goToBracket | 缩进、换行、Home 与撤销测试 |
| internal/mayoi/editor/document.go | cmd/mayoi/document.go 的读取、新建、编码、保存、宽度计算部分 | 同上 | 精简为独立文档；新增磁盘 SHA256，用于保存冲突检测 | CRLF、Unicode、保存中继续输入、冲突测试 |
| internal/mayoi/editor/view.go | cmd/mayoi/editor.go 的文本区域生命周期、editing.go 键路由 | 同上 | 适配 MANA 布局、高亮颜色和行号；保留连续输入分组语义 | 真实 TextArea headless 输入测试 |
| internal/mayoi/editor/upstream_test.go | cmd/mayoi/editing_test.go | 同上 | 独立 harness；保留 TabIndents、TabWithSpaces、EnterKeepsIndent、AutoClose、SmartHome、ShortDocumentDoesNotScroll、AutoCloseForgetsDeletedCloser 测试主体 | Windows 本地通过 |
| cmd/mana/gotoline.go | cmd/mayoi/quickopen.go 的 gotoLine | 同上 | 调整包与 import | 快速打开 :line:column UI 测试 |
| internal/mayoi/search/core.go | cmd/mayoi/search.go 的 searchMatch/searchFile、searchFileText、readSearchText、foldQuery、matchesAt、runeStart；cmd/mayoi/find.go 的 compileQuery | 同上 | 提取为本地搜索包；保留 CRLF、Unicode、预览和匹配语义，省略 Remote 与替换功能 | 复用 fold-query 与正则一致性测试，补充过滤、缓冲、限额、取消和边界测试 |
| internal/mayoi/search/search.go 的 isBinary | cmd/mayoi/document.go 的 isBinary | 同上 | 保留 UTF-8 检测逻辑，其余为 MANA 并发/索引适配 | 二进制跳过与搜索用例 |
| internal/mayoi/search/upstream_test.go | cmd/mayoi/search_test.go 的 TestFoldQueryMatchesAsRegexp | 同上 | 调整包与 import，测试主体保留 | Windows 本地通过；三平台 CI 运行 |
| internal/mayoi/linediff/ | internal/linediff/ 全部 Go 文件及测试 | 同上 | 原算法保留，增加版权与来源头 | 上游 Myers/hunk/word diff 测试 |
| internal/mayoi/review/rows.go | cmd/mayoi/diffrows.go 的 rowKind、diffRow、lineRow、lineRows、foldRows 等基础类型和布局算法 | 同上 | 提取为独立包，去除 app/SCM/review 评论依赖 | 行对齐、增删改、折叠和展开测试 |
| internal/mayoi/review/model.go 的 splitLines/hunkHeader | cmd/mayoi/diffview.go 的 splitLines；cmd/mayoi/diffrows.go 的 hunkHeader | 同上 | 保留拆行；简化 hunk 标题，省略代码 scope；MANA 补充末尾换行与文件元数据提示 | 空文件、删除、末尾换行和 full/context 布局测试 |

0.4 的 `cmd/mana/search.go`、`review.go` 与 `internal/workspace/review.go` 是本项目的接入代码：搜索使用上游索引和匹配器，按工作区隔离并合入脏缓冲；diff 使用上游比较与行布局，基线仍为会话开始快照，后台读取与回滚共用 Store 锁。左右视图只读，未加入 stage/hunk revert。搜索结果通过字节内容校验后选中，过期结果触发重搜。当前只开放本地全局搜索，不开放搜索替换和 Remote SSH。

`editor/api.go`、`editor/api_test.go` 与 `cmd/mana/files.go`、`files_test.go` 是本项目新增适配层：分别提供磁盘冲突保护和多工作区 UI，并调用上述上游组件。快速打开直接复用 `workspace.Index/Fuzzy`，文件树直接复用 `workspace.Tree`；没有移植上游整套 app 状态。Remote 作为 VFS 依赖随迁移保留，本轮没有开放 Remote SSH 产品入口。

基线测试记录：Windows 运行原始 `internal/workspace` 时，非 Git 测试临时目录意外位于用户主目录 Git 仓库之下，导致包含 node_modules；迁移测试增加 `GIT_CEILING_DIRECTORIES` 隔离该夹具。原始 highlight 测试通过。原始编辑 UI 测试依赖完整 app，本轮采用上述独立 harness 运行已迁移的测试主体。POSIX fake SSH 测试未被当作 Windows 已验证功能。

MANA Code 是独立维护的项目，不代表 Mayoi 或其作者的官方版本。产品名称与自身图标单独维护；上游贡献在 README 和第三方声明中持续列出。

## 0.5 hunk 操作迁移

仍固定 Mayoi commit `119343b4458453c0a52f9bce8238fc5903cd9eff`，保留 MIT 原文与版权。

| MANA 路径 | Mayoi 原始路径 | 本地修改与验证 |
| --- | --- | --- |
| internal/mayoi/hunks/hunks.go | cmd/mayoi/hunks.go 的 overlapping / inverted；internal/git/git.go 的 StageText | 保留算法，将 Git 方法改为命令回调，操作受管备用 index；上游测试及真实 Git 回归 |
| internal/mayoi/hunks/upstream_test.go | cmd/mayoi/scm_unit_test.go 的 TestOverlappingAndInverted | 保留测试主体，调整包/import，增加本地 hunk 构造函数 |
| internal/mayoi/hunks/apply.go | 对上述助手和 internal/linediff 的 MANA 组合适配 | 精确匹配已展示 hunk，拒绝已变化的重叠 hunk |

`internal/workspace/hunks.go`、`layers.go` 与 `cmd/mana/hunks.go` 为 MANA 新增安全与界面接入层：区分 Session / Unstaged / Staged；校验受管 worktree、HEAD、index、全部检查点文件；Git index 排他锁与备用 index 发布；hunk revert 确认及完整检查点；脏缓冲与运行中 agent 拒绝。沿用原会话、配置与检查点格式。新建/删除文件、二进制、EOF 换行变化和混合换行不开放 hunk 操作。0.4 段落记录的是历史迁移状态，0.5 已在两种 diff 布局加入上述操作。

## 0.6 Markdown 预览与基础 Vim 迁移

继续固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，保留原始 MIT 版权与许可证。

| MANA 路径 | Mayoi 原始路径 | 本地修改与验证 |
| --- | --- | --- |
| internal/mayoi/markdown/core.go | cmd/mayoi/markdown.go 的 inline/block/cache 类型、markdownPath、markdownFrontMatter、markdownParser、parseMarkdown、markdownHTMLText、markdownHasText、markdownCode | 提取本地原生解析；Windows 根相对路径适配；图片和本地链接限定当前工作区，增加图片数量/像素限额；复用解析夹具与测试 |
| internal/mayoi/markdown/view.go | cmd/mayoi/markdown.go 的 markdownSpan / Size / Spacing / Text / Link / Image / View | 原生 RichText、List、表格、任务框与图片布局保留；改为固定 MANA 配色/字号和本地打开回调，任务图标改文本，不导入美术资源 |
| internal/mayoi/markdown/preview.go 的 readImage/decodeImage | cmd/mayoi/viewer.go 的 readImage/decodeImage | 保留非阻塞、常规文件检查和限量读取；本地预览不开放 Remote；先校验像素再解码，超限保留替代文字，不做全尺寸解码后的缩放 |
| internal/mayoi/markdown/upstream_test.go | cmd/mayoi/markdown_test.go 的 markdownFixture、TestMarkdownBlocks、markdownRunsText | 保留夹具/测试主体；目标路径断言按平台标准化 |
| internal/mayoi/editor/vim.go | cmd/mayoi/vim.go，除 app 专属 vimTakesKeys / toggleVim | 保留命令解析、模式、移动、文本对象、操作符、寄存器、重复和编辑语义；独立 engine，使用窗口 Services 剪贴板及现有固定行高；Vim 模式内接管 Ctrl R/F/B |
| internal/mayoi/editor/vim_brackets.go | cmd/mayoi/decorations.go 的 closers / openers / matchBracket、maxBracketScan | 提取供 Vim % 与文本对象使用，40,000 rune 扫描限制保留 |
| internal/mayoi/editor/vim_upstream_test.go | cmd/mayoi/vim_test.go 全部测试与按键助手 | 接入已有独立文档 harness；去除未导入的 Open Recent 状态断言，模式开关改文档 API，其余测试语义保留 |

`cmd/mana/markdown.go` 参照上游 followMarkdown 的 250 ms 去抖、generation、单 worker 和缓存生命周期接入 MANA UI：从当前缓冲读取；以工作区与文档身份隔离，关闭/过期结果不发布，预览关闭后取消任务，保留滚动位置。`vim_adapter.go`、`preferences.go` 为 MANA 接口：偏好默认关闭，独立 editor.json，不改变现有会话/agent/检查点格式。编辑器 View 使用上游在命令后绑定滚动的顺序，并以原生轮廓显示 Normal/Visual 光标。磁盘重新加载会清除未完成 Vim 操作符和旧重复状态；hunk 只读锁及脏缓冲保护保留。

依赖 Goldmark 固定 v1.7.13，与基线一致，MIT 原文由构建脚本随包复制。没有采用 HTML renderer/WebView，没有移植 Markdown 远程文件、主题/字体设置或 Vim ex 命令、宏与配置系统。本轮是基础 Vim 迁移，不宣称与完整 Vim/Neovim 等价。

0.30 Windows 修复：MANA 新增 internal/mayoi/vfs/read.go、localio_windows.go/localio_other.go 与测试。固定 64 个路径分片锁协调自有读取、原子写入、重命名与文件删除；保持标准 os.Rename/os.Remove 和外部锁语义，无按文件增长的锁表。workspace 的单文件删除经过同一 VFS 协调，读操作按实际字节数再限额。测试保留真实读取句柄，验证写入等待读完后继续、删除/恢复、外部锁和长 Unicode 路径。

初次尝试 delete sharing/POSIX 原生替换在集成 smoke 中出现回滚恢复路径失败，已撤回，不进入最终产品。Windows 共享语义参考 Microsoft CreateFile 文档：https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-createfilew 。

## 本地阶段：无目录终端（验证中）

继续固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，`cmd/mana/terminal_shell.go` 与 `loose_terminal_test.go` 改编原 `cmd/mayoi/panel.go` 的 workDir/startTerminal/newTerminal，复用既有 panel/column/恢复及终端测试 harness。原 MIT 版权保留。未打开项目时从 os.UserHomeDir 启动，不以 cwd 创建伪项目。MANA 新增 sessionView.shellDirectory：data.Dir 仍是原文档容器标识，启动和存活终端保护使用真实 cwd；所有权、拖动、标签、关闭/重开和布局继续沿用同一容器。恢复布局只生成 Ready shell，显式重开才启动新进程；原 SSH/agent 根保持。主目录不作为树/搜索/index/Git 扫描入口。真实主目录 shell、隐藏/切换、移动、保护、恢复/重开及窗口可见性由后续定向测试验证，分发与 smoke 结果另记。
## 本地阶段：SCM 文件行拖动（验证中）

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，`cmd/mana/scm.go` 改编 `cmd/mayoi/scm.go` 的 scmFile 中 dragFile 接入：按当前分组的状态字母排除 D，排除 submodule；复用已迁移 filedrop.go 的统一带工作区 fileDrag。已阅读固定本地快照的原实现，scm.go 文件 SHA-256 7661820AE900E281F8A4D7BD9B6D66EEE7221620565A3E4618E9AEC1F7ED2D46，原 MIT 版权保留。

MANA 当前 SCM 是独立视图，增加右侧审阅区域接收目标，投放后沿用既有受保护批量打开进入编辑器；源范围/目标身份与异步保护共用文件树/搜索逻辑，复用已有脏缓冲，不把历史版本当作工作文件。上游直接拖到已显示分栏的完整布局仍由后续统一 SCM/编辑器布局迁移，本批不描述为完整布局对齐。`scm_drag_test.go` 采用既有 pinned filedrop_test.go 指针流程/实际 Git fixture，验证暂存/未暂存行打开私有脏缓冲而 index/磁盘不变、删除行不提供文件载荷。组合与构建证据见阶段记录。
## 本地阶段：Explorer 系统文件复制投放（验证中）

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`internal/mayoi/filecopy/copy.go` 提取 `cmd/mayoi/filecopy.go` 的 transferInto/toHost/hostPaths/fetchInto/copyInto/freeName/copyEntry，改导入路径、临时目录品牌和导出 Into 接口，复用原 remote.Transfer 上传/下载/同主机复制与跨主机暂存。`upstream_test.go` 提取原 `cmd/mayoi/filecopy_test.go` 的 TestFreeName/TestCopyInto，Windows 不断言 POSIX 执行位，无法创建符号链接时仍运行普通文件/目录复制而不把链接算作已验证。保留 MIT 原版权/许可。

本地目录复制增加真实路径包含检查，防止目录别名递归；不同 Windows 盘可复制。特殊设备/管道拒绝，普通文件以 O_EXCL 创建，不覆盖同名项。上游命名规则保留：name、name copy、name copy 2。不删除来源；出错可能保留已复制项，完整原子批次不是本功能保证。

`cmd/mana/explorer_copy.go`/`file_sidebar_view.go` 改编上游 sidebar.go 行 DroppedFiles/FileDragOver 与 filecopy.go copyPathsInto/pasted：系统文件投放到目录复制进去，投放到文件复制到它的父目录，空白树区域复制到工作区根；远程目标沿用上游上传。MANA 新增范围/目录重定向/.git 检查、后台 worker、关闭取消与原容器发布，保持原缓冲与旧工作区不变。Clipboard Copy/Paste UI、单独 Upload/Download 命令及完整统一布局尚未接入，不将已提取的跨主机助手描述为全部产品入口已完成。验证见本地阶段记录。
本批固定本地快照原文件 SHA-256：filecopy.go 382BEC2634113A6D46995B00EA007F979166F34A58FAD3F89673512EF9C7924D；filecopy_test.go 1E5BC54E7E78AC7E515788D157B917CAD10155A30CEB0246FD0546B40AE78F3E。UI 定向实际指针/本地 Git/loopback SSH 通过；设备/管道拒绝与别名守卫为本项目补丁，非上游原始行为。

## 本地阶段：Explorer 文件剪贴板与预览焦点（验证中）

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/explorer_clipboard.go` 改编原 `cmd/mayoi/filecopy.go` 的 copiedRemote/explorerInput/copyFiles/clipboardSources/pasteFiles，远端文本路径格式取 `cmd/mayoi/remote.go` hostPath。采用既有 MyGo Services 的 FileList/URIList 数据接口代替上游 macOS host.copyFiles/clipboardFiles，从而共用 Windows/macOS/Linux 原生剪贴板实现；原 MIT 版权/许可保留。原文件哈希沿用前批记录。

侧栏 Copy/Paste 入口接入系统 InputCommand 与上下文菜单；不依赖用户自定义按键非空。远程路径共享记忆仅在剪贴板文本仍匹配时有效，系统文件列表优先；只读文本不解析成任意远程指令。Paste 在输入时保存文件列表/目标目录与原工作区，再沿用前批受保护 copyPathsInto，迟到请求不得落入另一个项目。

file_sidebar_view.go/files.go 改编上游 sidebar.go 单击打开但不夺走侧栏键盘的规则：鼠标预览保留 Explorer 焦点，Enter/双击进入编辑器；MANA 新增 keepExplorerFocus 取消待执行的文本/图片/终端聚焦，异步文本仅在侧栏仍有焦点时返回侧栏。正文 Copy/Paste 与自定义键路由保留。`explorer_clipboard_test.go` 复用原 filecopy_test.go TestExplorerCopyPaste 的真实 UI 流程，并增加菜单、图片/异步焦点和跨主机夹具。

定向已验证系统文件数据形态的 headless 原生 UI Services、实际磁盘/私有缓冲保持，以及真实 loopback SSH 下载/同主机/跨主机传输；没有修改用户系统剪贴板。操作系统与其他应用的剪贴板互操作尚需平台实机，不能把 Tester 的文件列表当作该项已实机通过。完整多窗口、独立 Upload/Download 与其他清单项继续迁移。
后续取消接入补充：copyRemote 标记来源或目标任一远端，统一传输取消控件和状态文案，覆盖远程下载与跨主机；不提供误导性的本地大文件中途取消按钮。实际 SSH 取消用例在发起网络 IO 前先取消，再点击控件并断言无目标发布，不能据此宣称传输中任意时刻取消已全部实机验证。

## 本地阶段：独立 SSH 上传/下载选择器（验证中）

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。`cmd/mana/remote_transfer_dialog.go` 改编原 `cmd/mayoi/transfer.go` askUpload/askDownload/download 与 `cmd/mayoi/main.go` desktop.choosePaths；`fileops.go`/`file_sidebar_view.go` 改编原 sidebar.go 远程文件行和空白树的 Upload/Download 入口。原 transfer.go 本地快照 SHA-256 CBF70B3BBCAD10B35D21CCC81DD7D705A8364846D3DE9F94B12326D30DBACA60。原 MIT 版权和分发许可保留。

Upload 使用系统多文件选择器，本机 home 为初始路径；Download 使用本地目录选择器，初始 Downloads，可创建目录。复用前批 filecopy.Into/进度/取消/命名，不另写复制算法。MANA 新增：选择器返回仅对原工作区有效；外部下载目录只由明确原生选择授予，校验本地绝对目录及词法/物理 .git；远程来源保持原根和父目录范围，最终 symlink 由既有 tar 复制语义处理。完成的外部下载不把本地路径塞入远程树，改为内存中保存完成项并提供 Reveal downloaded file，状态不持久化该路径。

`remote_transfer_dialog_test.go` 使用真实 UI 菜单、注入原生选择器与 loopback SSH，覆盖上传/下载、同名副本、目录成员、取消/错误、元数据保护及过期结果。注入选择器不等于实际 OS 对话框实机操作，Reveal 外部文件管理器也未在自动用例中启动；平台和 symlink 权限范围继续单独记录。
## 本地阶段：远程工作区打开本地文件（验证中）

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。本批先核对 `cmd/mayoi/filedrop.go` dropFiles 和 `cmd/mayoi/columns.go` openFileIn：上游在远程项目中投放本机文件时读取该本机路径，不自动上传。之前清单中“远程编辑区接收本地上传”属于未实现时的错误概括；本批按实际代码纠正为本地文件与远程文件共存，上传仍只发生在明确的侧栏/终端传输入口。

filedrop.go 去掉远程容器对显式本地文件的拒绝，沿用原批量打开/分栏/过期保护和局部 Root；Open Files 同样允许在远程项目中选择本机文件，选择器从本机 home 开始。layout.go 的 External 仍只允许明确标记的绝对本地路径，远程跨主机路径不得伪装成本地授权；原标记/会话格式兼容。图片 readRoot、分栏共享、关闭重开和预览继续复用原实现。

MANA 适配：保存/自动保存/标记/Blame 的网络可用性按文档真实 Root 判断；明确本地 Save As 可在远程断线时继续，本地与远程写入范围保持。internal/mayoi/workspace/tree.go Watch 为远程树中明确打开的本地文件惰性建立已有 fsnotify 监听，避免 SSH 离线阻止本地磁盘变化；不是扫描本地主目录，也不是把本地目录加入远程文件树。关闭原树释放本地 watcher；OnChange 不读取已离线的远程文档。

初始远程布局的恢复仍等待该项目连接（沿用原流程），此处不冒充已实现离线混合布局的独立分阶段恢复。已打开本地文件的离线编辑、保存与事件监听由本批测试验证。来源、平台权限与实际验证范围见 validation-local-stage.md。
混合仓库暂存补充：editor_changes.go 按文档 Root 打开仓库并限定 PreviewEditorHunk 的作用域，以 ChangeRepository 校验真实仓库身份；所属容器不是该仓库时不替换其 SCM repo/Undo 状态。扩展确认预览的版本/路径/文档保护保留，预览 Open file 返回原文档实际路径。实际临时本地 Git 暂存且 SSH 离线的用例验证 index 内容、磁盘/脏缓冲保持和本地恢复记录，远程 SCM 不被写成该本地仓库。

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

本批最终相关回归/vet 与 Windows 独占原生 smoke 通过，窗口关闭时的全局 ProjectOrder 也已保留兄弟窗口；完整应用全量尚未重跑。两轮真实恢复验证及最终三平台含许可体积、exe 哈希见 docs/validation-local-stage.md。本批分发 UPSTREAM.md 已同步来源，MIT 文本保留；未推送 GitHub。

## 本地阶段：ProjectTabs 原生窗口容器（验证中）

固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff：cmd/mayoi/projects.go frame/newFrame/activate/projectTabsChanged、cmd/mayoi/app.go park/post 队列及 cmd/mayoi/view.go hideEditor，改编为 cmd/mana/native_projects.go 和既有 main.go/native_frames.go。MIT 声明保留。窗口容器持有多个原 application，切换只改容器归属，不搬移 document/workspace/PTY，不重建 Store、恢复管理器或会话。编辑器 Park 使用已提取实现的 resync/光标接口，保留视图/撤销。MANA 回调队列独立于旧 Window.Update：合并关闭旧原生窗后，已排队回调仍由新容器派发；共窗关闭逐个检查脏缓冲/写入，取消清除整组 discard approval。

NativeFrames 新增 hostId 表示逻辑 application 的物理窗口归属，旧无 hostId 状态仍独立恢复，Loose files key 继续使用稳定逻辑 ID。窗口合并/拆分保留 watcher/终端，忙碌/保存中延后，物理几何 ID 避免与在用容器重复。Project Tabs 开启时新项目加入当前窗；关闭时分离现有 application 窗口组。注意：旧 MANA application 内本来包含多个项目的状态仍保留原组，逐个项目彻底拆分、聚合 rail 拖动/完整上下文菜单及完整性能基线尚未实现；本批不冒称全部 ProjectTabs 对齐。

首批相关窗口/恢复/保护回归整体 FAIL 51.540 秒，唯一新 gather/split 用例误用相对路径，其他旧用例通过。修正测试绝对路径后 NativeProject 定向 PASS 3.109 秒；编辑共享视图/几何回归 PASS 1.443 秒。后续实际原生 gather/split/终端保持与最终构建结果另记。没有 Git 提交/推送或付费模型。

ProjectTabs 后续实际同窗启动捕获 palette 未初始化崩溃，已按当前 active 窗口主题修复，并加入真实容器首次绘制断言。最终相关测试、独立 Undo/Redo、四轮原生恢复与实际两窗→同窗→两窗的 PTY/私有缓冲检查通过；完整 smoke 新字段 native_project_tabs_reparent=true。失败记录、最终 exe hash、平台和仍缺功能见 docs/validation-local-stage.md；MIT 来源随分发同步。本批未提交/推送。

## 本地阶段：旧项目组启动拆分与跨组注意力（验证中）

固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff：参照 cmd/mayoi/main.go launch 的每项目 application，以及 cmd/mayoi/commands.go switchFolder/showFolder/newWindow。native_project_owners.go 在任何文件、监听和 PTY 建立前拆分旧 MANA 多项目 application；已有 sessionView 按原 Project 分配，保留 Store/manifest ID、worktree 和 Sessions 布局引用。管理的 worktree 别名跟随原会话 owner，关闭项目的旧 UI view 不保留，但 manifest/checkpoint/worktree 不删除；重开由同一个持久会话重新绑定。拒绝运行期移动已捕获 owner 的文件/终端回调。

main.go 在恢复 NativeFrames 后规范旧项目组；hostId/稳定 ID 保留共窗归属，ProjectOrder 独立用于 rail 顺序，焦点/MRU 不替代显示顺序。folders.go switchFolder 是运行期目录路由：已有目录回到原 owner，新目录为独立 owner，按 ProjectTabs 同窗或分窗，保留 MANA 既有项目和私有缓冲。原 activateFolder 保留为低层工作区绑定入口。系统 Open Folder、快速/最近目录、SSH、SCM Review repository、投放目录和 CLI 目录接入 switchFolder；排队文件在消费时重新判断归属，跟随刚创建的目录 owner。后台投放恢复原前台选择。

跨 owner Next attention 是 MANA 扩展，先处理本 owner，随后在共享组按 MRU 顺序循环其他可用 owner；跳过已关闭成员/会话，激活原终端/会话，正文不重载。来源复用保持 MIT，未把 MANA 调度逻辑描述为上游原样实现。

相关回归 PASS 37.535 秒（native-owners-tests.log），含真实 manifest/两个 worktree、别名/布局/rail 顺序、拒绝移动活跃文档、同窗/分窗运行期路由、排队文件定位及跨 owner 注意力；原 rail 展示截图测试因未设置 MANA_TEST_SCREENSHOTS 明确 SKIP，不计截图完成。Go vet 通过。三种状态（正常、旧单组、没有 NativeFrames 的旧 state）× 同窗/分窗 × 连续两轮，12 次实际启动/文本恢复全部 PASS，原生日志见 native-owners-restore-*.log。终端/真实 BEL/最终分发验证后记。无 Git 提交/推送、CI 或付费模型。

旧组 owner 后续补强：后台投放已有目录不重置其所选 session/SCM，新目录恢复原前台；nativeFrame 对隐藏 owner 继续 advanceLaunchRequests，实际 UI Tester 验证批量目录后的文件/行列定位不断流。最终 12 次分窗/同窗/两种旧状态恢复、实际 SSH、FileDrop、真实 BEL 跨 owner Next attention 和等待 shown 后的原终端截图通过。固定源与 MIT 保留，完整证据/原生 hash 和未完成项见 docs/validation-local-stage.md；未提交/推送。

## 本地阶段：聚合项目栏交互与受保护关闭（验证中）

固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff，cmd/mayoi/projects.go 的 railView/railDrop/move/railTab/closeProjectThen/dropProject/closeOthers 改编于 cmd/mana/native_project_rail.go、native_project_close.go；保留 MIT 与作者声明。native_projects.go 接入 Scroll/项目图标扫描、排序/原生菜单/目录投放，菜单为 Reveal、Copy Path、Close Project、Close Other Projects。Loose files 有独立铃声角标、未保存标记与通知原因提示；管理别名按 owner 整组移动/关闭，菜单明确 Project Group。

MANA 适配：排序同时保存 ProjectOrder/hostId，失败恢复容器和状态；跨容器保留同一文档/会话/PTY/回调队列，空旧窗只作 merged 清理。普通 ProjectTabs 会聚合到一窗，常规用户拖动表现为同栏排序。关闭复用 close_scope.go 的异步保存/Untitled/冲突/取消机制，owner 范围包括别名与 Loose files；先持久化关闭记录再释放对象，不删除 worktree/checkpoint，PTY 退出前继续保留保护。Close Others 串行，Keep open 停止后续。现有单 owner 窗口关闭行为保持。回到原生窗口时重新激活其项目并唤醒 idle 文件树。

测试来源：cmd/mayoi/projects_test.go TestRailReorders/TestRailMenu/TestRailMarksAttention 和 BenchmarkRailFrame，以及 app_test.go workspaceFixture/step。MANA 的 native_project_rail_test.go 改编为真实 UI Tester、32 项目滚动/鼠标拖动、菜单项/后台复制、异步保存关闭/取消/状态失败、目录投放、Loose files 提示/原终端跳转和排序持久化；没有将未移植的全部上游测试称为集成。12 项目基准复制原八文件数据、1200×760、30 次预热和每帧推进 16 ms。两个产品界面与 MyGo 补丁不同，局部结果不代替完整性能基线。

初次补 move-to-end 断言把 32 项目当作 3 项目，导致整体 FAIL（native-rail-final-tests.log 的旧失败已由后续定向日志区分）；修正断言后相关 UI 用例通过。参数类型也曾误写 float32，改为 Tester 所需 int。最终 native-rail-all-tests.log PASS 7.357 秒，较广的目录/会话/关闭/窗口组回归 PASS 34.321 秒；新声响角标断言限定在 LF 方块内，避免把版本号字符当作角标。完整原生与三平台包结果后记。无提交、推送、云端 CI 或付费模型。

项目栏最终 UI 用例/原生 move-close/12 次恢复通过，Windows 原生 hash 85F6EBA977797A8BFF485BD85F54296D39870B78C6D8C5422E25D98D8C2E1BAD。基准按固定上游数据/视口/时序执行 ABBA 六样本对照，结果与限制见 performance-local-stage.md；不是全部性能完成。测试中的早期失败日志曾被后续测试覆盖，不把当前通过日志当作早期失败的存档。新增项目的测试清理已覆盖动态 owner，避免 watcher 留到后续测试。最新验证记录见 validation-local-stage.md；没有 Git 提交/推送。

## 本地阶段：项目/混合标签导航与命令入口（验证中）

固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff：cmd/mayoi/commands.go shortcuts/showTabKey、platform.go tabMod、projects.go stepProject/showProject 改编为 cmd/mana/navigation_keys.go 与 commands.go 的 cycleProject；数字 1–8 选对应项，9 选最后项，macOS 用 Super、Windows/Linux 用 Alt，项目另加 Ctrl 且仅 ProjectTabs 开启时生效。保留 MIT 声明。复用上游的 Context.Shortcut 全局入口和 keymap.Binds 让位规则，接入 MANA 原混合标签顺序/当前列，不创建替代文档、会话或终端。terminalKey 复用同一路由并校验原终端代际/作用域；隐藏 owner 的迟到数字导航不执行。

Close Project 命令接入已改编的 nativeFrame.closeProject，覆盖 owner 的别名及 Loose files，并保留既有保存/确认/取消/回滚保护；非原生旧调用仍复用原范围关闭。Quick Open 命令去除 project 非空条件，复用已有 Loose files 明确拥有文件索引，不扫描 cwd。MANA 适配另补项目切换取消所属宏，宏取消后不继续访问退役 owner；agent.Config 保存成功后向共享 Store 的所有 owner 发布，防止旧副本覆盖其他项目配置，不是上游功能的原样移植。

新增 navigation_keys_test.go 的 UI 场景由上述导航规则改编，检查 12 项目排序/循环/9 选末尾、覆盖/移除/和弦、混合文档/终端/图片/diff 与当前列、命令面板和 Loose files、整个 owner 关闭/取消。agents_shared_test.go 为 MANA 独立配置回归，仅保存命令文本，不运行 agent。首轮测试 FAIL（navigation-config-tests.log）：全局焦点路由和宏取消后调度待修正，另修正夹具显式本机 Root 和提示绘制时序；最终结果后记，暂不计通过。

导航最终结果：新增 8 项 UI/真实 Ghostty VT 回归 PASS 14.151 秒，既有宏/键绑定/原生项目/会话保护等回归 PASS 79.446 秒，Go vet 通过。Windows 原生在隔离的系统 PowerShell 模块测试环境下完整通过，新增 native_project_command_navigation=true；实际命令切换返回原 PTY、整个 owner 关闭取消和丢弃保持兄弟项目均验证。首轮继承宿主环境的原生超时与包装器参数错误保留记录；未据第二轮通过声称已证明首轮具体原因。最终原生 hash C3E5519F7023EDBA28ECDCB81AC007DD412CF19C038C4B03B45926DC0AD541D7。来源/测试限制/全量唯一超时及相关复核见 validation-local-stage.md；macOS/Linux 仍仅交叉构建，完整目标继续。

## 本地阶段：紧凑主界面与按需会话导航（验证中）

固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff 的 cmd/mayoi/view.go titleBar/commandCenter 以及 keyed main/sidebar 布局，改编到 cmd/mana/workspace_chrome.go 与 main.go；38 px 顶栏、中心 Quick Open、按可用空间显示文件/目录、24 px 默认状态行和稳定的 main/sidebar key，保留 MIT 声明。MANA 增补独立 Sessions 列表入口和跨 owner Next attention，常用文件/SSH/设置入口仍使用原命令注册表及原实现，经 MANA 应用菜单调度；不新造文件/SSH/agent 后端。

文件模式默认收起旧项目/会话面板，审阅所选会话的 Changes 模式默认展示；显式展开/收起只影响该 owner 的运行期 UI，不改变 manifest、会话、PTY 或现有布局格式。原生聚合 rail 不重复展示每个 owner 的单根项目列表；显式多工作区别名保留。非原生旧 host 保留 legacy rail。主内容留白从 18 px 减为 6 px，文件工具栏去掉重复 Quick Open；会话标题/消息合并为紧凑行。Source Files/Loose Files/Toggle Sessions 增加可绑定命令；Source Files 从 Loose files 返回同一 owner 的原 source，保留原私有文档。

workspace_chrome_test.go 增补真实 UI 点击、面板宽度/私有缓冲/光标保持、应用菜单往返、隐藏列表仍可 Launch agent 和跨 owner 注意力的用例。首轮 FAIL 原因是 legacy rail 的 48 px 影响测试的宽度差，以及夹具没有消费异步菜单回调；修正夹具后 4 项 PASS（compact-chrome-tests-v3.log，12.516 秒）。原上游 app_test.go TestCommandCenterFitsNarrowWindow 的 760/360 尺寸场景已读，正在继续补齐；此时尚未把 720 px 测试称为完整窄窗对齐。最终既有回归、原生及分发结果后记。

后续已补齐固定 app_test.go TestCommandCenterFitsNarrowWindow 的 760/360 尺寸与目录/文件名边界；小于 600 px 时 Sessions/Settings 移入同一命令菜单，Next attention 保留。最新 5 项紧凑界面用例通过（compact-chrome-final-tests.log，14.882 秒）。前一较广的编辑侧栏/键绑定/宏/混合列/项目/注意力/关闭回归通过（compact-chrome-regression.log，92.832 秒）且 vet exit0，截图专用 ProjectRailNativeShowcase 因未设截图变量明确 SKIP，不计原生截图完成。最终源码与原生/平台结果后记。

紧凑界面最终验证：6 个新增 UI 场景及 ProjectTabs/工作区拖放/替换回归 PASS 40.468 秒；原编辑/宏/导航回归 PASS 92.832 秒，设置/主题/Markdown/Vim/焦点补测 PASS 13.269 秒，最终 vet exit0。Windows native-smoke-compact-chrome.json 完整通过，原 PTY/自动 diff/hunk/回滚/真实 BEL 与窗口命令保持；实际紧凑终端与关闭确认截图已检查。原生 exe hash 909BC54B294918225518F6417102537A96903CDD6FAD0E57BC83289FBD8F9F0B，macOS arm64/Linux x64 同源交叉构建通过，实机未完成。初轮夹具失败与仍需优化的列内/窄窗双侧栏、完整全量/性能见阶段记录；没有提交或推送。

## 本地阶段：标签栏/文档工具与原生容器性能夹具（验证中）

固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff 的 cmd/mayoi/tabs.go tabStrip 末尾列操作、view.go previewButton/路径栏改编到 cmd/mana/mixed_tabs.go、document_tools.go、column_view.go；列锁定与 Split right 图标和标签同在 35 px 栏，去掉单独 Working/Locked column 一行。文件/内部标签的原 drop 载荷、顺序与过期保护继续复用，正文 drop 起点随标签栏调整。锁定/分栏通过原 toggleColumnLock/splitFileRight，操作绑定原 workspace/column；空锁列仍保留可解锁入口。

icons.go 复用固定 icons.go 的 iconLock、iconColumns、iconImage 路径（MANA 命名 iconPreview），保留 Mayoi MIT 和现有 Lucide/Feather ISC/MIT 声明及许可证。文档工具去除重复大按钮，Editor actions 菜单复用原 Undo/Redo、Vim、wrap、Save As 与预览刷新；宽列保留 Find/Comment/Replace，窄列从同一菜单操作，Save/Markdown/SVG 预览保持可见。菜单按原 tab 解析当前拥有列，不在延迟回调中修改替代文档；可见按钮保留同步查找流程。Vim 保存后使用原 applyPreferences 跨 owner 发布，保留 editor.json 兼容文件，修复后台 owner 模式陈旧；测试不启动 agent。

新增 document_tools_test.go 检查真实鼠标锁定/分栏、后台列菜单定位、共享 Undo/Redo、不写私有正文、窄列控件边界和跨 owner Vim。markdown_vim_test.go 仅把旧直接 Vim checkbox 点击改为 Editor actions 菜单/等待回调，其余隔离/输入/预览/撤销断言保留。初次编译误用不存在的 ToggleWordWrap API，改为复用已有 view.wordWrapTab 命令。初轮测试 FAIL（column-tools-tests.log）：夹具忽略锁定自动补工作列，以及异步化可见 Replace 按钮破坏原流程；修正后定向 PASS 11.630 秒（v2），较广列/图像/分栏/评论/关闭/预览/输入回归 PASS 68.038 秒（column-tools-regression.log）。最终构建/原生另记。

performance_test.go 复用固定 editor_bench_test.go 的 Idle/Tabs/Scroll/Type/Wrap，以及 projects_test.go BenchmarkProjectSwitch、app_test.go workspaceFixture/step/settle。MANA 改为真实 nativeFrame actor/container，移除旧单 a.view 基准额外的 legacy rail；8 文件数据、原 editor.go 字节（SHA256 59F17E66CB50F3F8BF804374CD757C3D78FCF5B70B1CA122AAA62025E09A5325）、60 倍大文件、1200x760 dark、输入位置5000、帧推进16ms、30帧+末帧预热对照。MANA 先确认异步文件加载完成再预热，基准 AutoSave=true 对齐原 Default，仅临时文件，产品默认不改变；明确 .tools/mayoi-baseline 缺失会 SKIP，不冒称 CI 自动完成该对照。

夹具单次检查曾 FAIL，因为错误要求选择光标后的 scrollY 仍是4000。在忽略的上游副本新增 mana_benchmark_geometry_test.go 诊断（原产品与原基准不改）确认原选择操作会自动显露光标到约2955/2923px；MANA 改用实际 Select 路径，并检查每次输入字节数，记录 start-scroll-px。首个诊断命令因 cwd 的工具路径错误没有运行，随后正确命令通过（column-tools-upstream-geometry.log）。当前两产品视口策略/sticky scroll 与 UI 几何仍不同，原生容器的单次夹具校验通过（column-tools-bench-fixture-check-v2.log），但不是性能结果或严格等价的输入视口证明。后续 ABBA 只作诊断，不作为全部性能达标；该差异将继续迁移。

补充原生验证控制：首轮 native-smoke-column-tools.json 在 stage2 明确 FAIL（A=true/B=false），原普通 demo 写文件后仅继续3秒，不能据此直接判断丢失或单纯环境问题。记录保留。MANA 专用 --wait-for-smoke-ack 只在隔离 smoke 的两个 demo 命令使用，普通 demo 参数/3秒尾部行为保持。两进程写真实文件/BEL 后，等待 GUI 实际观察两组 live diff、活跃主题和终端搬移检查通过再由父进程确认；ack 文件位于已校验的隔离 Store 下 native-smoke-acks，工作树外，不参与 diff/回滚。每个 demo 最长等待15秒，未观察到仍失败，全局120秒未放宽；成功报告另记录按文件 ModTime 估计的观察延迟，失败报告含两个 demo 的 revision/error/diff/running 诊断。该内容是 MANA 验证扩展，不冒充上游功能或刷新性能优化。

握手未确认等待/有界失败/工作树无额外文件、刷新丢弃旧 watcher、监控生命周期与原列/Vim回归通过（column-tools-live-ack-tests.log：app8.901秒、changes7.853秒），最终 vet exit0（column-tools-live-ack-vet.log）。接下来重新验证实际 native 后再记录结果；没有通过延长固定 sleep 或改读退出后结果来满足 live 标记。

Windows 确认路径复核：native-smoke-column-tools-ack.json 仍在 stage2 FAIL，新增诊断显示两份最终 diff 均存在，但未同时在存活状态观察到。检查发现 Windows 使用 demo.go 生成的 PowerShell 控制台脚本，并不执行 main.go 的 Go demoAgent；前轮通用尾参数在脚本未绑定，不能声称 Windows 握手已经生效。现为脚本增加显式 -WaitForSmokeAck switch 和同一工作树外15秒有界确认；非 Windows 仍使用 --wait-for-smoke-ack。普通 demo/notify-only 不改变。新增实际 PowerShell 子进程测试，写真实文件后继续等待4秒以超过普通3秒尾部，再确认并要求退出，避免仅 Go helper 单元测试掩盖平台路径遗漏。column-tools-windows-helper-tests.log PASS 13.327秒（包含原握手用例）。保留两份失败原生报告，后续结果另记。

Windows helper 修正后的完整 native-smoke-column-tools-ack-v2.json 已 PASS，两个实际进程存活时观察到各自 diff，再由隔离父进程确认退出。原生双窗/重挂接/后台注意力/PTY与回滚保护均保持，实际列工具/关闭取消和终端画面已检查。2197/1965ms 仅单次文件 ModTime 到观察估计，不冒充性能对照。两份失败报告保留，平台路径错误与补测如上；全部功能/性能基线仍未完成。

## 本地阶段：sticky scroll 与光标显露（验证中）

固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff 的 cmd/mayoi/sticky.go、linewindow.go 完整改编到 internal/mayoi/editor 同名文件；editor.go scrollToCaret/stickyAt、editing.go jumpToScope 与 pointer 跳转提取到 viewport.go/view.go。保留 MIT 版权和已有许可证。七份相关上游文件已经从固定 GitHub 提交读取、规范换行逐一比较，sticky-upstream-source-check.json 记录相等与 hash；本地解包目录没有独立 Git 元数据，git -C 的父仓库 HEAD 不作版本证据。

MANA 适配为各 editor view 自有 scopes/window/sticky/绘制缓存；字体与调色板来自既有提取模块，共享正文与历史不复制。置顶最多5行/不超过视口三分之一，非代码不启用；绘制随横向滚动并保留行号与语法色，点击置顶行执行原 jumpToScope，不编辑正文，写锁状态仍允许这项导航。Git 点击区从置顶区域下方开始，覆盖的评论标记不拦截置顶行。原文件/会话/回滚/SSH 数据格式不改。

复用 cmd/mayoi/sticky_test.go 的完整作用域/置顶算法用例，editing_test.go 的 longGo、TestCaretMovesKeepTheView、TestCaretStaysBelowStickyLines；MANA 采用既有独立800x600 harness调整视口高与 per-view metrics。wrap_test.go 的末尾/远行显露场景扩为严格整行可见。首轮先在 .tools/sticky-port 的 Go overlay 测试，保留完整候选源码不变；记录中 staging/overlay 通过不当作已接入，随后才复制到实际编辑模块。

换行新增测试确实失败（v2/v3）：30帧预热后目标仍在视口外。先调整目标行 Rows 测量先于 height/top，单独不足；一次布尔延期也失败（v4/v5），因为一个 Tester/native 帧可多次重建。最终按实际 frame 递延一次布局后显露（v6 PASS），避免同帧消费，用户滚动/点击及 Park/Restore 清除，不让普通空闲帧追随光标。此为 MANA 原生适配，不冒充上游原实现。隔离完整编辑包最终 PASS 11.794秒；接入后实际源码完整编辑包 PASS 10.897秒（sticky-editor-tests.log），含只读点击、换行末尾/远行、手动滚动取消、共享缓冲更新缓存、被覆盖评论/Git标记和原分栏/undo/写锁用例；实际截图另核对。生产包重建/应用回归结果后记，完整性能尚未达标。

系统主题适配收尾：stickyCache 接受本帧 palette，不把 fallback 固定到 Document.pal，新增系统明暗切换用例；最终编辑核心全量 PASS11.537秒、vet exit0。项目栏失败的位置诊断见 column-tools-project-order-label-diagnostic.log（X751而非rail）；legacy按钮增加 Project tab 可访问名称后，相关真实拖放/文件/评论/Markdown/Vim/分栏应用回归 PASS37.130秒。完整旧候选应用包15分钟总超时与该定位错误均保留为失败，不冒称新源码应用全量通过。后续将按枚举的全部顶层测试分批运行并核对数量，避免整体预算把正常刚开始的SSH用例截断；不省略SSH/终端等慢用例。

sticky 最终 Windows 原生完整 smoke PASS（native-smoke-sticky.json），当前包三平台重建成功，精确体积/Windows哈希/交叉构建限制见阶段记录。此结果替代本批“生产包/原生后记”的待验证状态，应用全量分批与完整性能/其他平台实机继续，未达到全部基线。没有提交或推送。

参考性能夹具准备（不是产品导入）：固定 app_test.go/projects_test.go 先与 GitHub119343...逐字规范换行核对相等并保存原件，再在忽略的副本添加 manaReferenceBenchmarkCleanup 测试层 hook，仅 testing.B + MANA_REFERENCE_BENCH_CLEANUP=1 启用。计时结束后调用既有 shutdown/drain，等待已知 Git/index/ignored IO（10秒上限、失败仍报），关闭 highlighter。原生产文件、editor_bench_test.go和BenchmarkProjectSwitch计时循环未改；本地编译通过6.147秒（no tests to run），不当作清理验证或性能达标。等MANA应用回归结束后再独占测量，修改来源/适用边界见性能记录。

下一批面包屑仅隔离准备：固定 view.go/图标规范换行核对一致，源码尚在 .tools/breadcrumb-port，经 Go overlay 完整编辑测试12.528秒、相关应用30.027秒、vet通过；348项生产候选源码不改变。改编原末两级作用域与定位，MANA额外原buffer/version/列作用域保护；焦点pin覆盖定义定位的新增失败与修正、可视截图、未整合边界见阶段记录。禁止将此段视为已随包集成。参考清理扩展普通生命周期测试另通过6.521秒，不是性能测量或历史失败原因的充分证明。

## 本地阶段：Windows物理目录身份（验证中）

这是MANA新增Windows适配，不是声称导入Mayoi已有Windows支持。新internal/physicalpath（MANA-Learn MIT）依微软CreateFileW/GetFinalPathNameByHandleW合同解析实际文件系统对象；metadata-only、全共享、延迟关闭、UTF16长度/长路径/DOS/UNC/GUID处理，失败闭合。修改的既有上游提取模块原版权和MIT保持：internal/mayoi/editor/api.go、filecopy/copy.go、markdown/preview.go仅把本地EvalSymlinks换为统一解析；cmd/folders、layout、remote_transfer_dialog、save_dialog及MANA instance/workspace/sourcecontrol/index同样接入，完整路径清单 physical-path-callers.json。checkpoint核对物理父目录与预期相对位置，Session数据结构不改，SSH解析分支不替换。

来源依据：本机Go1.27.2 os/types_windows.go的mount-point ModeIrregular观察，以及 https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-getfinalpathnamebyhandlew 和 https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-createfilew 。实现没有复制Go BSD源码；构建仍随包保留原Go/xsys/MyGo/Mayoi等许可。独立fixture证实真实junction会绕过原SaveAs metadata检测，失败日志保留；修复及跨编辑/预览/实例/回滚/传输的定向验证见阶段记录，不把symlink权限SKIP改写成PASS。

面包屑隔离准备已按前述通过内容接入当前源码：新增internal/mayoi/editor/breadcrumbs.go与测试、cmd/mana/document_breadcrumbs.go与测试，column_view使用原路径工具栏、icons增同源ChevronRight。原buffer/version/列保护及Focus pin取消保留。本批组合全量/原生/分发待完成，原348项通过只对应旧候选。

物理路径+面包屑组合完整结果已明确：全部internal通过；352项app349PASS/3SKIP/0FAIL且所有枚举/指纹核对完成，见physical-*测试记录。Windows本包native仍待运行。新的旧目录别名兼容仅在.tools/legacy-alias-port隔离准备，不能算入上述全量或宣称已随包：保留旧根键/私有缓冲/评论而只在worker比较实体路径，启动与CLI/拖放/打开入口沿用既有scope与队列；metadata别名重定向缓存新增失败已修正，五项通过6.933秒，较广回归后再接入。此为MANA兼容适配，不声称固定上游已有Windowsjunction迁移。

## 本地阶段：旧目录别名兼容与保存身份保护（已接入，验证中）

固定Mayoi来源版本继续为119343b4458453c0a52f9bce8238fc5903cd9eff；本批没有额外导入上游源文件。此前隔离的folder_lookup.go及打开/启动/窗口/CLI/文件批次适配已接入cmd/mana，保留旧根键、会话ID、私有缓冲和评论，不改保存数据结构。新增文件按MANA-Learn MIT声明，既有上游模块版权/许可不变。

internal/mayoi/editor/api.go增加共享documentState的物理文件身份：Open使用已验证实际路径读取但保留逻辑显示路径；PrepareSave携带原身份，WriteSave拒绝已改向路径并在校验后的实际路径操作。ReadDisk接受可选期望身份，cmd/mana/files.go在UI捕获后交worker，防止强制刷新混入另一个目录正文。Relocate在已完成的rename/SaveAs后重新捕获；ExportSave保持显式另存救援能力。远程IO保持原ResolveUnder/stamp流程。新增save_scope_windows_test.go、save_scope_app_windows_test.go验证真实junction在保存前后改向和clean/dirty强制刷新；不声称消除所有文件系统竞态。

编辑包overlay全量10.671秒通过；目录别名兼容较广130.756秒通过及vet exit0；增强read/save定向1.432秒通过。组合overlay168.442秒失败于移动标签后保存一次，记录保留，原因未定；诊断版该用例与应用强制刷新各10次通过26.442秒，不把重复通过当成首次失败已解决。另一次无防休眠重复运行出现长时间执行/观测间断后被Go超时终止（原因未证实），28571.403秒结果无效，不算通过。实际源码已接入，新回归/构建/原生仍待完成，保持本地开发，不提交或推送。

实际源码保护回归已完成：save-scope-production-vet.log exit0；完整编辑包save-scope-production-editor-tests.log PASS10.468秒；save-scope-production-app-tests.jsonl/summary.json共50项，49PASS/1SKIP/0FAIL，应用包180.360秒。包含真实junction保存/强制刷新、旧别名/CLI/文件批次、SaveAs/Untitled/远程本机混合文件、SSH、共享分栏、自动diff请求、关闭与替换保护。原移动标签保存用例本轮PASS1.36秒；首次组合失败仍未解释，不将此次通过写成已查明修复。先前352项完整回归对应旧候选，本轮50项不是新源码的全部应用用例。当前正在本地重建与独占Windows原生验证，无GitHub推送。

## 实际候选构建与原生验证（2026-10-20 JST）

save-scope-*-build.log三平台构建成功；save-scope-distribution.json逐文件列出大小与SHA256，Windows x64 21027714字节、macOS arm64 19318100字节、Linux x64 20658993字节，包含库/资源/README/来源/许可。后两者仅交叉构建，不是实机验证。构建完成后无并行测试/构建/性能采样，独占Windows原生smoke，native-smoke-save-scope-20261020-121012.json passed=true。实际终端/响铃/后台注意力、跨窗口与项目搬移、自动diff/保存撤销、hunk/回滚、主题与设置保持全部原生断言通过；没有付费模型请求或GitHub推送。2761/1997ms只是单次文件观察诊断，不能当成刷新性能基线。

本结果对应已接入旧目录别名和保存/强制刷新保护的实际候选。编辑包全量及本轮50项应用定向通过，完整全部应用新源码回归仍未重跑；先前移动标签保存首次失败保留未解释状态。性能对照、其他平台实机和完整Mayoi基线仍未完成，不发起验收。

参考夹具实际复核发现TempDir向上继承C:/Users/LLF仓库，后台status扫描未结束；失败栈与受控Git搜索边界重验见docs/performance-local-stage.md。该环境仅用于两端本地基准，不修改产品/用户Git配置。单迭代连续3次清理通过，不计完整性能达标。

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

SCM前两项隔离夹具已实跑：scm-two-fixture-overlay-check.log PASS17.225秒，ScmIdleFrame/ScmScrollFrame各一迭代，1999变化文件断言和实际nativeFrame/Changes加载通过，无清理错误。来源为已核对的固定scm_bench_test.go，2,000输入文件中i=1正文不变，故实际1999项变化。单次ns/op不作统计性能结论。另三项status/review scroll/layout仍未适配；完整ABBA/几何/资源性能门槛尚未完成。

SCM空闲/滚动同源夹具已复制到cmd/mana/scm_performance_test.go，保留原MIT与固定scm_bench_test.go/app_test.go/git_test.go来源。实际源码单迭代两场景PASS10.784秒（scm-two-fixture-production-check.log），govet exit0（scm-two-fixture-production-vet.log）。只添加测试代码，不进入应用二进制；没有因它重复原生smoke。原2000输入/实际1999变化、nativeFrame与异步加载断言保持。SCM另外三项状态/评论滚动/评论布局继续，统计对照和完整性能仍未完成。

README当前进展/平台表/SSH新旧入口已整理并补拷三平台包README/来源摘要。remote-picker-distribution-final.json记录最终逐文件大小/hash，只有文档刷新，Windows程序SHA保持上述原生验证值；Mac/Linux仍仅交叉构建。未触发GitHub Actions或推送。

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

## 本地候选：符号链接的 diff/index 边界（尚未接入）

固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`：候选 `internal/mayoi/git/symlink.go` 改编 `internal/git/git.go` StageText 的 hash-object/update-index 序列；链接模式固定为 120000，链接文本不经过普通文件 clean/eol filter。`internal/mayoi/vfs/link.go` 的本机元数据读取参考 `cmd/mayoi/filecopy.go` copyEntry 的 os.Readlink；SSH 使用 MANA 既有 CommandContext/参数引用与共享连接生命周期。保留原 MIT/版权。不是完整上游文件的直接导入；上游 `cmd/mayoi/diffhunks.go` readWork 使用 ReadFile，候选为 MANA 的外部目标保护改用不跟随末项的元数据读取。

候选 workspace.ResolveEntryPath 仅供 index/链接预览验证父目录，普通文件与恢复仍走原 ResolvePath；sourcecontrol/index.go 继续使用原临时 index、重复预检和恢复记录，捕获链接文本的签名，拒绝预览后换目标。gitlink 被目录别名替换仍拒绝。cmd/mana/scm_live.go/scm_link_document.go 用文档打开时固定的实际路径，把通过目录别名打开的私有缓冲投影至目标相对路径，保留工作区根别名的 UI 身份。上述修改目前只存在 `.tools/symlink-port` overlay，未写入生产源码。

本轮从固定 GitHub raw 地址重新读取上述三份来源，upstream-verification.json 记录 SHA256；与本地缓存仅换行/BOM 差异，规范化文本逐字一致。占位文件 stage/unstage/Undo 测试已通过；Git 原始链接文本/模式/取消/范围测试通过，真实 Windows junction 私有缓冲归属测试通过。真实 symlink 读取测试因本机缺少创建权限明确跳过，不能代替其他平台实机验证。组合回归仍在运行，尚不描述候选已集成或完整符号链接能力已完成。

候选后续已接入本地源码：接入前四个原文件哈希与 production-base.json 一致、九个新目标不存在；13 文件 integrated-source.json 记录接入哈希。组合回归 26 PASS/3 权限 SKIP/0 FAIL，sourcecontrol 237.493 秒、app 73.323 秒；新增真实 Windows junction 保护与缓冲归属三项 PASS，overlay vet exit0。junction 测试发现 ModeIrregular，应保持拒绝而不是当作 file symlink；初次错误测试期望的失败日志保留，生产代码未因此放宽。实际源码/构建/原生验证继续，不能以候选结果替代真 symlink 或 Mac/Linux 实机。

本批收尾：实际源码核心完整回归 workspace18/18、Git38/38通过；VFS13通过/2真链接能力SKIP，逐包精确枚举。最终SSH边界补测1PASS/1能力SKIP及vet通过；三平台构建和Windows原生passed=true，细节/字节见阶段记录。链接真实主机/会话特殊条目与全性能仍待完成。没有提交或推送。

会话预览链接边界隔离候选（尚未接入）：internal/workspace/review.go/layers.go/workspace.go 参考固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff cmd/mayoi/filecopy.go copyEntry 的链接元数据读取，复用现有 vfs.Readlink，不导入整份上游代码。MANA 增补末项元数据读取、本机普通文件 SameFile 复核及已有stat复用，checkpoint/会话数据格式保持。定向6PASS/1权限SKIP，完整workspace与vet仍运行；来源/范围见阶段记录。

会话预览候选已接入本地：完整workspace精确21项，20PASS/1权限SKIP、零FAIL，375.906秒，源指纹保持；overlay vet通过。双会话实际Git IO前后ABBA共12样本均有效，耗时中位数974.797ms→1009.053ms（+3.51%），分配2826318.5→2826992B（+0.024%），区间重叠且未作显著性检验，不宣称完整性能通过。核对三原文件base/四候选哈希后接入，integrated-source.json记录；实际源码/原生验证继续，未提交或推送。

会话链接预览实际源码定向六PASS/一权限SKIP（15.987秒）、vet、三平台构建及Windows原生passed=true均完成；Windows B83CEBC4 程序与四文件hash已核对。Mac/Linux仅交叉构建，真symlink/特殊条目完整回滚与全性能未完成。随后已启动381项全应用回归（70275），尚无完成结论；没有提交或推送。

本地横向光标/宽度增补：internal/mayoi/editor/viewport.go、view.go、document.go改编固定119343b4458453c0a52f9bce8238fc5903cd9eff cmd/mayoi/editor.go revealColumn/可见行缓存、document.go每视图状态；测试沿用editing_test.go harness。原MIT/版权保留；MANA增加真实Tab像素宽度缓存、旧版本宽度失效、首次测量后的显式定位，未导入整个上游文件。编辑器57项候选通过，但完整组合曾出现保存占用失败，失败记录保留。VFS自有读写协调新增非阻塞入口并将会话预览接入，为MANA既有read.go实现延伸，不描述为新上游源码导入。五项文件锁回归和Markdown/Vim十次重复通过，合并vet通过后七文件接入，当前实际editor/VFS/workspace完整回归98100尚运行。分发仍B83旧源码、381项全应用证据属于此前快照；阶段细节见validation-local-stage，未推送。

本地本批验证完成：实际editor57PASS，VFS14PASS/2能力SKIP，workspace20PASS/1权限SKIP，逐包精确枚举；应用定向11PASS、vet、三平台构建及Windows原生通过。Windows A54236EC程序和七Go文件指纹核对一致，源/peer/自动diff/hunk/回滚保护保持。实际几何复测光标已在可见右界内，但内容区仍比参考矮84.3px；不宣称全部功能/性能、真链接或Mac/Linux实机完成。详细来源/失败保留/当前验证边界见阶段记录，未推送。

本地紧凑文件区：新增cmd/mana/compact_files.go/test，files.go/file_sidebar.go/workspace_chrome.go/column_view.go/main.go/icons.go适配固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff sidebar.go标题/开关/文件操作、view.go statusBar/内容布局及icons.go三图标；raw来源SHA和规范化一致性见compact-files-port/upstream-verification.json。保留原MIT/版权及Lucide ISC/Feather MIT。MANA保留原处理器、侧栏状态/缓冲/agent保护，合并重复工具和状态行，新增窄窗TitleBar预留。九项定向19.209秒/vet通过、可选渲染二项通过并实际查看；viewport638px对参考639px，非统计性能结论。核对base后八文件接入，实际383项应用回归87009进行中；当前A542包尚未含本批，不描述为完整基线完成，未推送。

紧凑区完整应用回归后续：383 项精确终结，379 PASS / 3 SKIP / 1 FAIL，1087.844 秒且运行期间 Go 源指纹保持。唯一失败为旧测试仍直接查找 Open files…，未跟随新菜单；仅更新该导航后与两个紧凑区测试连续三轮全部通过（20.133 秒），原有缓冲/保存/刷新断言保留，实际四包 vet exit 0。原始失败记录保留，不以补测冒充干净的全量重跑；原生与安装包结果另记。

## 本地 Chroma 规则压缩与无进展高亮保护（未发布）

来源是现有依赖 github.com/alecthomas/chroma/v2 v2.27.0，提交 a6d00fe2cdfc88da0b91396e577da16c75c9c7fb；Go 模块校验和 h1:FodwmyOBgJULFYmDqibcp9pvfDLWdtPRh9v/r5BXYZs=。原 lexers/ 下 22 个生产 Go 文件与 lexers/embedded/ 下全部 279 XML 资源现复制到第三方子模块 third_party/chroma-lexers；每个原路径、字节数及 SHA256 见其中 UPSTREAM-FILES.json，原 COPYING 完整保留，MIT/版权随包保留。没有更换 Chroma core 或 regexp2 版本，没有删减语言。

只改编 lexers.go 的资源枚举与 filesystem，新增 MANA MIT 的 compressed_fs.go，在原 XML 名称下按需解压 gzip；手写 lexer 保持原实现。pack-data.ps1 检查全部原始哈希后重建资源。根模块通过本地 replace 导入该子模块，原 highlight.go 与 markdown/core.go 的两个 lexer import 改用它。独立子模块明确保留上游 Rule 位置字面量：显式标准 vet 会报告 composites，原失败日志保留；子模块检查其余 analyzer，根应用仍运行标准 go vet，不把该例外推广至新应用代码。

候选资源逐字节/注册表及分词差分/344 份原始样例三项通过，candidate-v2-tests.jsonl 包 PASS 9.969 秒。首次通用输入差分测试没有迭代上限，遇到 JSONata 无进展分词而持续分配，已核对拥有者并终止，原日志与 aborted-candidate-diagnostic.json 保留；添加诊断边界后证实原库与候选的 JSONata/Jungle 都会连续返回空 token，XML 字节并未变化。

MANA highlighter 新增 progress.go，在原始迭代器与 Chroma Coalesce 之间设置 64 个连续空 token 上限，保留普通 token 合并和文本，余下部分显示普通文本；Markdown fenced code 复用此入口。原本仅在 lex 外层检查的尝试仍会在 Coalesce 内循环，真实三分钟超时日志保留，没有宣称该尝试成功。修正到合并前后实际 highlight/markdown 共 15 项零跳过通过（16.981/11.794 秒），标准 vet 通过，真实 JSONata/Jungle 输入及后续 Go 高亮均有测试。这是 MANA 保护扩展，未修改原语言规则。

独立库进程五轮 ABBA 共 20 样本：原/候选程序 6,672,384/5,185,024 B，名称含别名均 786；启动中位数 52.1074/55.41795 ms，初始化累计分配约 3.19/15.68 MB，GC 后堆约 790/815 KB。只说明此库进程的体积与开销，不代表完整编辑器启动、驻留内存或性能门槛。正式源码组合、真实安装包体积和原生结果仍待本批验证；未提交、推送或触发 Actions。

实际接入验证后续完成：vendor-provenance-check.json 确认 22 原 Go 文件仅 lexers.go 改动、COPYING 与原文哈希一致。第三方模块三项全部通过（9.499 秒、含全部资源及 344 原样例）；实际 core 72 项全部通过（highlight 16.840、markdown 17.418、editor 30.493 秒），相关应用 8 项精确枚举零跳过通过 14.234 秒。根项目标准 go vet 通过；第三方仅保留已说明的原 composites 例外，其余 analyzer 通过；integrated-status.json 确认组合源指纹保持、生产未链接原未压缩 lexer 包。

三平台完整分发 chroma-compression-distribution.json：Windows 19,605,151 B、macOS 17,876,065 B、Linux 19,229,774 B，含原生库/资源/许可/说明。Windows 程序 SHA256 46F7465B33757E3268D65B6FAAEEF057FEB817AE617FC6B65AC834E978413B50，native-smoke-chroma-compression-20261020-200326.json passed=true。真实 Ghostty/后台 BEL/注意力/自动 diff/多窗口与 hunk/回滚/source 保持通过，无付费模型请求；后两平台仅交叉构建。体积达到约20MB预算不等于全部功能或性能完成，九场景有效对照另记；未提交、推送或触发 Actions。

## 本地 NoWrap 宽度变化的排版复用（已接入，未发布）

来源为已固定的 sorrycc/mygo v0.4.9-0.20261016072702-f58e5a0d8ba9（提交 f58e5a0d8ba9）的 ui/textarea.go area.sync，原文件 SHA256 8E81DFA7C6FD2BA0187BA2DC95CCA0EDC93BBE85832D469CBB2704E2D826A7C6；原 MIT/版权与随包许可保留。MANA 仅在参数唯一变化为 Width 且 NoWrap 时，保留物理 Left 或 Start 的 LTR 段布局。Start 的 RTL 段重新排版，居中/End/Right、换行、字体/其他参数变化继续原路径，避免改变 RTL 对齐或 Tab/CJK/emoji 几何。没有更改原始文本、编辑缓冲、会话格式或终端/恢复协议。

新增 third_party/mygo/ui/textarea_width_test.go 为 MANA MIT 测试，扩展固定 ui/textarea_test.go 的对齐夹具；不是导入其完整测试文件。固定完整上游源已复制到 .tools/layout-cache-port/upstream-mygo，仅用于运行原 UI/text 全套测试，未声称 92 份 UI 原测试已接入生产仓库。Go 拒绝在模块缓存内 overlay 的初始诊断保留，未改缓存；零 padding 文本末尾的初始 IME fallback 夹具也在原实现复现，改用内部 caret 后原/候选七场景均通过，失败记录保留。

候选完整上游回归702项中700PASS/2SKIP/0FAIL（UI19.348、text6.387秒）；跳过为条件字体引擎 TestGlyphShades、仅macOS的TestEmacsKeys。MANA editor57/57 PASS20.075秒，相关应用21/21 PASS40.972秒，根项目与实际运行库标准vet通过。隔离计数六次输入段落重排204→6、六次切换416→256，不采用诊断ns/op作性能结论。

同产品固定100次操作/样本、before/after/after/before四批共24有效样本，无清理/子基准错误，源/候选/模块/资源指纹保持：TypeFrame中位4.897013→2.555967ms（-47.81%）、B/op -23.91%；ProjectSwitch4.953192→3.749451ms（-24.30%）、B/op -32.62%。这是两个headless场景的局部前后测量，无显著性检验，不代表整个Mayoi性能通过；九场景旧对照仍独立有效。

接入前复核原文件与base hash一致、候选与fixed-abba-source.json一致、新测试路径不存在，随后只复制已测的实际源码/新测试，integrated-source.json记录两份哈希，MANA_PATCHES.md记录改动。当前19.605MB/46F7465B分发仍属接入前，实际源码组合/新构建/原生及完整性能结果另记；未提交、推送或触发 Actions。

本批实际源码验证后续：运行库新caret测试及实际运行库/根项目标准vet通过，internal/text在本地裁剪的运行库内没有测试文件，不把该package skip算作新增通过。实际UI源码SHA256 9B90FCF8C96549345B589F4CF9A12AD404C1F74838FABB5EBDC23E22179119F6，与已测候选一致；新测试FD1B03053E985084AB8033E06BEA0C6D0D3CC0D6CE15A278CE63474578DFB697。

layout-cache-distribution.json最终本批完整分发Windows19,606,151B、macOS17,876,553B、Linux19,230,262B；Windows程序SHA256 09F81F27F0ED38A7C594099725B7FB26AFC084C72ADB0A5B0B55585F53A3A23A。native-smoke-layout-cache-20261020-204519.json passed=true，真实双终端/后台BEL/自动diff/窗口移动/关闭、hunk/回滚/source保持均通过。Mac/Linux仅交叉构建。新实际九场景对照和启用截图的完整383项应用回归按顺序执行，结果另记，不将旧源码性能/全量结果套用于本批；无提交、推送、云端任务或付费模型请求。

本批完整应用现已终结：full-application-summary.json exit0、383/383精确匹配，382PASS/1权限SKIP/0FAIL，1140.988秒，sourceUnchanged=true（包括cmd/internal、两个第三方模块及模块/资源文件）。唯一跳过为TestSaveAsRejectsPhysicalMetadataAlias，Windows缺少真symlink权限；不算通过。两个可选渲染场景本轮均执行，MANA_SCREENSHOT被文件与会话两个测试共用会覆盖输出；原始结果保留，另单独运行TestFileViewScreenshot生成files.png，session-review.png和project-rail图均已查看，属于UI Tester渲染。git diff --check通过，未改写先前完整回归的入口失败记录。

当前实际九场景第二套108样本全部有效、源码/模块/规则指纹保持，八项中位数低于参考但ProjectSwitch仍+16.16%，performanceGatePassed=false。原始/当前两套样本和固定100次同产品前后测量分开保存，详情见performance-local-stage。未宣称整体性能、完整系统交互或Mac/Linux实机完成；当前保持本地开发，未提交、推送或触发Actions。

## 本地终端面板紧凑标题栏（已接入，未发布）

复用固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff cmd/mayoi/panel.go的panelHeadH标题/横向终端chips/图标动作，icons.go的Plus/ToEditor/Trash/Maximize/Minimize/X六图标。两份固定raw源已重新取回并与缓存规范换行一致，精确SHA及URL在panel-chrome-port/upstream-verification.json；原MIT及Lucide ISC/Feather MIT版权/许可保留。没有导入整份新panel.go。

新增cmd/mana/terminal_panel_header.go/test，terminal_panel.go将原两行标签/动作合并为可横向滚动的32px标题栏，icons.go增加原图标。MANA原terminalToPanel、move/maximize/hide/new/close处理器、拖放载荷、注意力清除、VT/generation、焦点、持久化与窗口/会话保护保持；图标保留原可访问标签及tooltip，不改快捷键或数据格式。agentBar及编辑区终端本批未改编，不将其描述为已完成全部终端界面整理。

实际相关17项零跳过/失败PASS32.361秒，包含新360/720/1200控件边界、最大化/还原VT保持、切换只清选中提醒和脏缓冲，以及既有面板resize/持久化/真实拖放/锁栏/关闭保护；go vet通过。另启用面板截图测试PASS并实际查看，四个实际Go文件记录integrated-source.json。当前完整383项/09F81F27分发属于接入前，不能据此冒充本批已全量或原生完成；三平台构建与Windows原生另记。未提交、推送或触发Actions。

本批构建/原生现已终结：panel-chrome-distribution.json完整包Windows19,610,124B、macOS17,876,958B、Linux19,238,843B，含全部原生库/资源/说明/许可。Windows程序SHA256 5B243A12D7C6C40C5B1A43B1ADF1FD72FEE082535B7DFDEFEF3667F75A01A758；native-smoke-panel-chrome-20261020-212458.json passed=true，真实双VT/后台BEL/通知、启动、自动diff/窗口移动与关闭、hunk/回滚/source保持等通过。Mac/Linux仅交叉构建。final-source-check.json确认相对前批全量只改变两个原Go文件并新增两份Go文件，四文件在回归/构建/原生期间保持，与当前程序匹配；不把前批383项或108性能样本升级为本批证据。未提交、推送或触发Actions。

## 2026-10-23 当前待办整理与会话创建失败恢复（本地）

当前任务统一到docs/remaining-work.md；五份旧状态文档按原字节归档到docs/history/before-current-audit-20261023，INDEX.md保留原路径/SHA-256。旧updater、Mac启动/中文菜单、布局迁移等待办依据实际证据移出当前清单，UPSTREAM原始来源/失败不改写。当前页面51处本地链接检查无缺失。

已先读本文件并检查固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff的worktree入口；其分支worktree辅助不包含MANA检查点/会话状态发布事务。本批没有新导入上游源文件；internal/workspace/create.go、create_failure_test.go及workspace.go的Create改动为MANA自有MIT增强，原上游版权/许可不变，不记作新增Mayoi移植。

Create先解析固定HEAD并检查已提交树，拒绝检查点不支持的gitlink、symlink及超限内容，checkout使用相同OID；Capture继续检查hook/filter后的实际内容。检查点失败不发布会话，状态保存失败恢复原Sessions切片；新checkout可能含数据，保留并提供恢复路径，不强制删除。源目录脏内容和index、已有会话/磁盘旧状态及既有JSON格式保持。不是扩展特殊条目整组回滚支持。

新失败用例在修复前真实失败（3个顶层/5个子场景），原日志create-before.jsonl保留：子模块/大文件留下checkout、链接被接受、状态保存失败泄漏内存会话、checkout后失败无保留路径。修复后workspace完整23PASS/1权限SKIP（274.228s）；应用定向9PASS/1缺原生库SKIP（75.199s），给定已核验DLL后该关闭/进程保护项单独PASS（1.271s）；agent/CLI完整11PASS。合计44个不同顶层PASS，真实symlink权限仍缺。root go vet -tags mana_bundled ./...通过，旧431项全量不升级为本批全量。

四目标普通生产构建通过，完整目录Windows24,745,078B、Intel Mac24,483,885B、Apple Silicon22,566,183B、Linux24,197,667B；Mac bundles分别24,484,442/22,566,740B，含原生库/资源/许可，均低于30MB。Windows实际native-smoke-current-work-audit-20261023-025711.json passed=true：真实双VT、bell/通知、自动diff、源/会话保护、窗口及菜单链路通过，两个截图实际查看。没有付费模型调用，仅探测CLI --version；没有提交、推送、云Actions。Windows程序SHA256为27F17D6F29B44AC11D3561452222EC84AEFF57D35957CEEBD4F914334945D4DF。构建/原生期间源码指纹保持。

本批Mac/Linux只是交叉构建；此前Intel Mac实际结果保持原包范围。SCM候选未接入，用户稍后提供原基线调用栈，不等待或反复催测。日志、归档清单及指纹保存在本地.tools/current-work-audit-20261023与build/current-work-audit-stage；新Mac源码回归列入下一次集中验证。

本批三个Go文件SHA-256：
- internal/workspace/create.go: d5b94c7fa4a15166d7d68278e142825f9fc39e89907b9b83f2fb2894ebd92efc
- internal/workspace/create_failure_test.go: 53e843d3bf2a400e751cd3fb7cb38a6a8d1b7f66fa06169c211964a20c56c1ba
- internal/workspace/workspace.go: 06c7040d8c97107a8e2df76b06458e6afa5592ad3c4abba994a06fdde82debde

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

2026-10-23 原生资源观察：新增MANA自有PowerShell采样/汇总及Go隔离夹具，复用现有Windows MTA正文观察器和MyGo TestCloseDuringDeferredPTYStartWaitsForRealProcessExit（10次通过）；本批无新增上游导入或运行时代码变化。普通Windows进程19分钟队列完成432原子保存/440转发/552样本，退出清理及源/会话保护通过；内存仍保留增长，不声明长期稳定或性能对齐。试跑隔离遗漏、直接写入中断及锁重试初版失败均单独保留，当前工具与已运行快照差异明确。来源、结果、边界和复现见docs/windows-resource-validation.md、docs/validation-local-stage.md；无提交/推送/云运行。

2026-10-23 内存来源及受保护保存收尾：固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff、MyGo f58e5a0d8ba9不变，无新增上游导入/依赖。复核Mayoi cmd/mayoi/app.go takeText与cmd/mayoi/history.go的可撤销外部刷新语义；在已导入internal/mayoi/editor/history.go的整文编辑buffer mutation处调用MANA自有reload_text.go，共享未变前后缀，保留原整文选区/共享视图、版本、1000步撤销及锁。原MIT/版权保留。独立8文件16000刷新控制旧63.391MB/候选2.537MB存活Go堆，1000步撤销保持；原生采样记录ReadMemStats/pprof，不将强制GC控制当原生结果。

沿用已导入Mayoi internal/settings/settings.go，在MANA settings.edited中将os.ReadFile改用已有vfs读取协调，先复现自己的读取与Windows原子保存冲突。后续完整应用又发现普通另存后保存rename拒绝；MANA自有editor/api.go原本地WriteSave路径/正文检查移入save_local.go，每次Windows短暂rename重试前重复原检查，新增平台分类/真实句柄与alias重定向测试，不改remote条件写入、其他平台重试行为、vfs外部锁拒绝、session格式或回滚范围。每次最多追加20/40/60/80/100ms，永久锁/外部改动/路径变化仍拒绝。

新增自有诊断tag、采样/汇总、reloadmemory控制及绝对路径夹具修复。较长普通/诊断会话队列36.1/26.5分钟通过，进程归零及源/兄弟/活动HEAD/index保持；最后保存补丁在这些队列之后，未冒充最新长测。先前41.5分钟诊断因相对state只覆盖松散文件，原18分钟中断及UIA超时均保留，不合并为通过。两份430PASS/1FAIL/3SKIP分别发现设置及普通保存问题，中间Go驱动未完成保留；最终冻结源码直接执行434项精确集合431PASS/0FAIL/3SKIP、exit0和源码保持。根vet、四目标普通构建及最新Windows原生smoke通过；最新Mac/Linux只有交叉构建，不称实际更新E2E/新ZIP/实机重跑。详情见docs/windows-memory-origin.md、docs/validation-local-stage.md。本地开发，无提交、推送、Actions、公开上传或模型请求。

2026-10-23 终端与会话资源：固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff及MyGo f58e5a0d8ba9不变，无新上游导入/依赖更新。复核固定MyGo plugins/terminal/terminal.go Close与view.go build/release；复用已有release修复关闭后不再绘制时键盘/鼠标编码器及选择手势原生对象未释放，Close持有原终端锁、viewOf发布同锁。原MIT/版权、VT库、实际进程退出前Done/会话Git保护保持；新增MANA terminal_release_test.go实测旧失败、overlay两有效用例各十次及落地完整终端包count5通过。vendor MANA_PATCHES.md同步。

自有mana_resource_profile工具清除后代继承的采样开关，增加阶段heap/goroutine；新增原生持续输出/会话循环驱动、独立console输出器及无窗口终端分配控制。32.191分钟基线592300行/60循环、956 OS及194 Go样本、无强制GC、正常退出与源/兄弟/活动保护完整通过；该二进制在输入释放修正之前，两个原始文件与指纹另存，不冒充最新源码长测。修正后中间较长队列因即时job断言未通过，保留失败；新增有界job观察与自然/持续子进程控制，最新同源40循环211.342秒完整通过，捕捉Git/conhost约132ms自然归零，未靠强制清理通过。独立无窗口控制的GC/FreeOSMemory与原生自然观察分开。

修正后完整应用434项精确集合431PASS/0FAIL/3SKIP、895.042秒、exit0及1255项应用输入指纹保持；普通/诊断root vet、四目标普通构建与Windows原生smoke通过。截图/真实file symlink跳过不删除，非Windows仅交叉构建；未重跑新更新E2E或ZIP。字形缓存回落不代表所有内存来源/多日/GPU/Mayoi性能等价已完成。详细范围及失败见docs/windows-terminal-resources.md与docs/validation-local-stage.md；全程本地，产品仓库未提交/推送、无Actions或付费模型请求。

## 2026-10-23 Windows GPU与恢复诊断来源

固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff、MyGo f58e5a0d8ba9、Ghostty原散列不变，无新上游源文件导入。读取固定MyGo internal/e2e/e2e_test.go TestVibrancyWindowControls（组合失败/removed-event恢复序列）及internal/windows/testhooks.go TestLoseComposition/TestComposed，复用其已有实现。MANA自有MIT适配在cmd/mana/resource_recovery_diagnostic_windows.go、third_party/mygo/internal/windows/mana_recovery_probe.go和nativetest/recovery_probe_windows.go；只在mana_resource_profile Windows诊断构建启用。普通生产用完全相同参数重建，SHA5AFAC2B5F9CE08B396A63242BDE5FA8451F41167EF2D2078DF9B102D908575E2与此前逐字相同，不把诊断加入普通体积或声称新功能迁入。

诊断只操作两个自有Mica窗口、自己的hidden app power消息及私有worktree。等待异步PowerWatching与composition对象真实替换，保持未保存草稿、真实终端generation与监听器，再用实际文件变化验证自动diff。首版缺异步订阅等待失败；第二版四次恢复完成但SetText恢复原文留下Dirty，后续会话循环拒绝。两组失败均保留，改为诊断自己的Undo并检查保存版本，不修改产品Dirty语义或保存草稿。源/兄弟及活动原文保护均独立通过。

新增MANA PowerShell GPU进程计数/汇总、实际System事件对验证、合成正反控制与实际休眠驱动。不全局broadcast、不重置物理显卡、不执行系统睡眠、不修改电源策略。GPU指标重叠，缺数据不计零；本机S0/禁用唤醒计时器使实际睡眠需操作者手动进入/唤醒。真实睡眠正向证据尚缺，不由模拟消息替代。完整队列最终结果另记；详见docs/windows-gpu-resume.md。本地继续，无提交/推送/云Actions或付费模型请求。

2026-10-23 GPU/休眠工具验证补充：19项合成汇总/事件正反控制全部通过；真实主机相关editor4项、application3项各count3零失败/跳过，默认沙箱保存rename权限失败仍保留。普通产品同散列原生smoke再通过，诊断root vet及Linux amd64诊断交叉构建通过，未称非Windows实机。无真实睡眠的独立完整负载392.290秒、30循环/178 OS-GPU样本及源/兄弟/活动保护、实际退出GPU实例消失通过；sleep-report明确false，外层negative-control明确接受此拒绝，不误标物理睡眠成功。脚本与事件判定源于本机已安装Microsoft-Windows-Kernel-Power provider42/107、506/507定义；不借合成事件声明设备PASS。

2026-10-23 GPU/恢复最终队列：build/gpu-resume-long-v3-20261023完整1031.719秒、296100行/60会话循环/8局部恢复、472 OS-GPU/104 Go样本、forcedGC0通过；源/兄弟/活动正文及HEAD/index、正常退出/自有job0、GPU本PID实例消失通过。独立first-exit观察6.8832ms已归零。Dedicated恢复后32.481MB平台，瞬时峰63.332MB；最终Shared首尾3.600→0.549MB，private155.687→148.830MB；相对预热保留与额外composition设备范围明确，不称零泄漏。程序7AA9D5343CACF59DA8CB6A8440C6FCEC0EE4127D7F3FC920CDB713982BF922A1，1274项诊断相关输入保持。详见docs/windows-gpu-resume.md，真实S0仍缺，未将模拟power或负面控制变成物理睡眠PASS。无产品功能变更、提交、推送、云运行或模型请求。

2026-10-24 Windows实际S0验收补充（无源文件导入或代码改动）：用户执行既有诊断包，runs/20261024-012649-7eec78报告只读复核成功。Kernel-Power506/507真实事件同BootId518和ScenarioInstanceIdV2=22，SleepEntered=true，约58.928秒；完整392.163秒、30会话循环/148100行输出/136 OS-GPU样本、源/兄弟/活动内容及HEAD/index保护、正常退出/job自然归零/GPU实例消失通过。实际DRIPS驻留0，不称S3/深睡性能；实际睡眠未额外注入文件变动，不将局部恢复自动diff证据扩大到该场景。原始文件与逐文件SHA保留，当前清单/README/验收边界更新。未提交/推送/云运行或付费模型请求。

2026-10-24 Windows本地测试交付准备：用户选仅本地测试包、明确标注的未签名便携发行，公开渠道后定。固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff/MyGo f58e5a0d8ba9/Ghostty保持，无新上游导入。普通程序仍5AFAC2B5F9CE08B396A63242BDE5FA8451F41167EF2D2078DF9B102D908575E2，未改产品功能、会话格式或回滚范围。新scripts/native/resourcefixture/main.go仅自有诊断工具：显式cmd/internal Go源文件只读复制至私有project子树，记录原SHA、拒绝symlink/超限/空种子、排除配置与构建，两个工具测试和根vet通过。528文件副本用于更大仓库持续使用队列，不称多日真实用户使用。初版额外导航误写app.go，修正commands.go，原工具版本保留。

随包readme补齐未签名/无公开feed、换包时保存退出与保留状态/工作树，distribution-upstream补齐已有历史共享/设置协调/Windows受保护保存/配置恢复和终端输入释放的来源摘要，既有MIT/版权保持。最终ZIP36文件、10790959B、解压24762213B、SHA99ef773c9e408517a3bc0c2749b902c80fdb262a0ccd9e508bec334575d7bde1；最终实际解压native smoke、真实CLI10项、构件3顶层/8子用例、root vet及Linux普通交叉构建通过。现有真实更新E2E用私有Go overlay只将测试资源路径指向最终构件，未改原测试源；临时密钥/本机服务下真实0.42.0→0.42.1安装重启及脏缓冲、锁、源/兄弟保护通过。此为同源码测试hook/feed构建，不能称普通ZIP做过公网更新。1277项输入保持。队列最终结果另记，详细docs/windows-local-candidate.md。本地保留旧构件，无提交/推送/Actions或付费模型请求。

2026-10-24冻结候选持续使用收尾：build/windows-candidate-use-20261024普通同散列程序663.730秒、528个真实项目Go源码副本、132原子保存/140常规转发、297 OS/GPU样本完整通过。另六成功实际源文件goto与初版停止前一次main.go转发分开计数；最终正文可读、源/兄弟/活动HEAD/index与原项目源码散列保持、job首个9.1162ms观察自然归零、GPU本PID实例消失。活动复制源码按创建时PeerBefore快照528份逐字一致，只有八个预期fixture文件修改；初次误用种子字节核对因Git LF→CRLF转换拒绝，查明并保留更正记录，未改Git配置或样本。

静置private首尾161.493→162.120MB、句柄1056→1050，Dedicated中位20.132MB、Shared2.556→1.360MB，仍有相对预热保留；非同界面、非Go堆归因，不能称零泄漏或多日用户项目已完成。源码/脚本/随包文档1277项保持，未更改产品功能或会话兼容；无提交/推送/Actions/模型请求。用户选只本地未签名便携包、公开渠道后定，详见docs/windows-local-candidate.md。

2026-10-24阶段基线入库：本批未新导入上游实现。补充产品/架构/取舍/测试边界开发快照和复现指南；固定Mayoi性能夹具字节/哈希不动，仅专用.gitattributes允许其原CR行尾，保留-text；文档与一个测试文件末尾空行清理，linediff6项复验。Git暂存树独立导出的完整根模块788项772PASS/16SKIP/0FAIL、1049.299秒、exit0与精确集合匹配，应用434项431PASS/3SKIP；普通程序与已验收SHA逐字相同，普通/诊断vet与独立SDK终端3项通过。许可证和原版权保留，真实loopback不代外部主机、交叉构建不代设备。用户授权集中提交并推送main作为后续迭代基线；Actions只手动、无构件/状态/密钥/原始日志进入Git，详细入口见docs/development-baseline-20261024.md。

## 2026-10-24 五语言面板与右键菜单集中补齐

固定Mayoi119343b4458453c0a52f9bce8238fc5903cd9eff、MyGo f58e5a0d8ba9和Ghostty基线不变。继续复用SDK Catalog/CLDR/原生locale流程，无新Go实现导入。目录扩展为固定SDK internal/l10n/messages/en.json、locales/zh-Hans/zh-Hans.json、locales/zh-Hant/zh-Hant.json的完整183项mygo.* 控件文字（编辑/查找替换/折叠/终端/权限/角色菜单），原ICU参数/复数/选择式保持；三份原文件精确SHA见internal/localization/README.md。SDK Copyright (c) 2026 MyGo contributors、MIT原文保留分发；MANA新增日语/西语、应用文字和测试，新增部分MANA MIT。无Mayoi品牌图形导入。

改动位置为cmd/mana菜单、面板及右键菜单显示调用，internal/mayoi/editor/{view,hunks}.go、markdown/view.go只接显示翻译，settings/settings.go增加可选language偏好。原Mayoi版权/MIT保持，未改Git路径/操作ID/会话盘格式/rollback范围。动态菜单显示与操作值分离，命令面板保留原英文/ID检索；SDK/应用固定词典预计算，所属视图只缓存最后一个动态状态。设置输入补可见标签和标题换行。原生Windows smoke读取五语言实际系统菜单；其余UI保护/截图/回归证据及构件范围见docs/localization.md，未把headless菜单测试写成Mac实机。

另冻结翻译前原生诊断基线完成2232.175秒/887800行输出/60会话循环、1023 OS-GPU和224 Go样本，forcedGC0，源/兄弟/活动正文及退出释放通过；静置private与Go堆自然回落，不新增产品GC策略或缩减撤销/会话保护。不是最终面板构件的多日验证，见docs/windows-long-stability-20261024.md。所有构件、状态及原始日志本地忽略；本次按用户授权集中提交/推送主分支，云Actions保持仅workflow_dispatch。

本轮资源最终补验：普通最终日语程序397.267秒/53保存/61转发/177 OS-GPU样本；同源码诊断变体750.549秒/79保存/87转发/326 OS-GPU及76 Go样本、forcedGC0；源/兄弟与退出GPU释放通过，未改运行时GC或保护行为。词典首轮全量因编译旧词典与后来源码扫描混用保留1FAIL，随后固定暂存树6f1fe4332a5ccb0b3af80b24ad2d4618be71620d独立导出重跑，具体最终结果见docs/localization.md。原始诊断和构件不入Git。

五语最终冻结全量：树6f1fe4332a5ccb0b3af80b24ad2d4618be71620d完整根模块799个顶层run/结束精确匹配，783PASS/16SKIP/0FAIL、exit0；应用440项437PASS/3SKIP、915.813秒。原1FAIL首轮保持799项780PASS/18SKIP/1FAIL，未改写；本轮提供实际生产目录消除两个环境跳过，保留16项外部主机/截图/权限或平台边界。76个改动Go/词典输入与冻结树按Git行尾规范一致，之后只补文档。根vet、四目标构建及Windows原生五语smoke通过。用户授权本次集中推送main，详细范围见docs/localization.md，未触发云Actions或付费模型请求。


2026-11-08 alpha全量发现并修正：MANA自有internal/mayoi/vfs/link.go的SSH readlink输出改为GNU/BSD共同支持的-n无分隔符方式，保留链接目标自身的尾随换行；原实现假定固定追加换行，在真实Mac loopback中丢失一个目标换行。新增普通目标、一个/两个尾随换行、中文/Tab/空格目标的真实SSH链接覆盖，保留父目录/元数据/取消/共享连接保护。本轮没有新上游源码导入。五项应用测试使用物理临时根匹配已有公共目录解析，保留原操作、私有缓冲与归属断言，不更改产品路径权限或回滚范围。首轮777项755PASS/16SKIP/6FAIL原日志与候选包保持，最终冻结队列另记。


## 2026-11-30 Linux GTK menu lifecycle correction

Pinned MyGo remains `f58e5a0d8ba9` (`v0.4.9-0.20261016072702-f58e5a0d8ba9`); no new upstream import or native-library update. MANA modifies the already vendored `internal/linux/menu.go` and `internal/linux/window.go`; original MIT/copyright notices remain. Before this patch, menu.go SHA-256 was `15c9e65c97aeb35c7ad0e8f80582c80cd22143bf74ac847174867562e7e4d081`.

On Ubuntu 24.04.5 x64 / Xfce X11 in an Intel Mac Lima VZ VM, the first actual beta tar passed terminal/notification/diff/default-profile smoke but crashed on its second two-window restore. GDB located the crash in gtk_container_propagate_draw; temporary instrumentation observed old menu destruction while the Cairo draw context was active. MANA now defers menu replacement beyond surface drawing using the existing GLib idle/timer and pending-callback registry, coalesces the latest request (including removal), retains intervening item-state changes and cancels window references at cleanup. No renderer switch, skipped restore assertion or session-format change.

Prespecified interleaved original/fix comparison: original 5 passes / 5 SIGSEGV failures; isolated candidate 10 passes / 0 failures. Two added MANA regressions cover queued item changes across windows/submenus and cleanup cancelling retained callbacks; both and Linux SDK vet passed before landing. These diagnostics are not formal acceptance of the rebuilt distribution. Fresh four-target packages and native validation must bind to their own source fingerprint. This is Linux VM/X11 evidence, not Linux bare metal, Wayland, physical IME or GPU validation. Original failed package and logs are retained locally.


## 2026-11-30 Linux default text foreground correction

Pinned MyGo commit is `f58e5a0d8ba901996a2a7fc7a0172de3483e9fde`. Original `internal/text/pango_linux.go` SHA-256: `57c2e6384fdfbd2621b77b74a67b814fdc589fe537758d791afeb2e40e8222d0`. MANA changes only the glyph-discovery pass to use grayscale unless antialiasing is explicitly disabled. Desktop defaults can inherit LCD from fontconfig: treating unequal coverage channels as a color font made ordinary text bypass its foreground color. Explicit LCD rendering and true color emoji remain available. Font shaping/layout/session data are unchanged.

Reused exact upstream `internal/text/pango_linux_test.go` from that commit, SHA-256 `2d407a69e1723afa27aa61f1fcba2c35bf4b45de43a1529268448a1c37ae5837`, with no modifications. The vendored directory MIT/copyright license remains. New MANA `mana_pango_mask_test.go` covers desktop defaults, none/gray/LCD mask discovery, explicit LCD output and installed Noto Color Emoji. Original fails the default-mask regression; isolated fix passes all three new tests and both upstream wrapping tests. Actual XGetImage X11 desktop comparison confirms readable Latin/CJK and preserved emoji. The pre-fix candidate 02 root regression had 763 PASS / 16 SKIP / 0 FAIL plus vet/terminal/race, yet visual review correctly rejected its Linux text display. Fresh candidate 03 is validated separately; this is Ubuntu 24.04.5 x64 / Xfce / Lima VZ VM evidence, not bare metal or Wayland.

## 2026-11-30 开源里程碑：Mac交接后本地优化来源补记

本次集中收录2026-10-26以来的MANA本地改动，不更新固定Mayoi/MyGo/Ghostty版本。`internal/mayoi/review/cache.go`在已经导入的review模型上精确统计/分配合成数组，保留重复layer/path顺序、section与旧缓存不可变性；不是新导入上游SCM算法，也不接回曾被拒绝的lazy epoch候选。`internal/localization/localization.go`对固定文字直接读取已导入词典，ICU语法与缺失条目继续原解析/回退，五语完整比较保留。原版权/许可不变，测量与失败范围见docs/macos-development-20261026.md；局部合成/初始化收益不作为整体启动提速或全面Mayoi等价结论。

公开前整理新增英文/中文README、贡献/安全说明和项目进展入口，原始私有部署主机资料不进入新增网站说明；没有新的产品源文件导入或运行时改动。候选03的产品输入指纹、Intel同二进制原生复验与既有全量、Linux最终全量及独立上游回归分开记录，不将文档提交或仓库可见性当作公开软件发行。许可证文本和原始上游测试逐字保留。
