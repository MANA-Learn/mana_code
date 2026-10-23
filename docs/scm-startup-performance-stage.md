# SCM 与启动性能本地阶段

2026-10-22 用户 Intel Mac 实机补验：完整包 `MANA-Code-Intel-Mac-20261021-220603-SCM-Startup` 的40项文件校验全部OK，`bash ./test-macos.sh` 返回 Native macOS smoke PASS，报告目录 `/var/folders/v9/djcvb6692pq81ndbdyzfvlt80000gn/T//mana-code-smoke.Sbkf7P`。双Ghostty、真实bell/notify、后台提醒、自动diff、hunk/撤销、源目录/兄弟会话保护、多窗口与恢复等报告项通过；随后 `open "./MANA Code.app"` 启动成功，用户初步检查功能可用。A/B diff单次观察均736ms，不作性能结论。未单独返回本轮environment.txt，未逐项确认菜单、中文IME或截图粘贴；Mac实际自更新/重启、签名公证、Apple Silicon和Linux实机仍未验证。此记录补充此前新bundle待验状态，不改写历史构建/测试日志或已测试ZIP。

Mayoi 固定基线：`119343b4458453c0a52f9bce8238fc5903cd9eff`。沿用已迁移的实现、固定夹具与 MIT 来源；会话隔离、自动刷新、HEAD/index/文件身份与回滚检查保留。以下三组测量独立，不将其增益相加，也不转用旧252样本为当前全性能证明。

## SCM 批量按钮状态

`scmBatchAvailable`原遍历逻辑保持，只按不可变的`g.status`快照复用两个按钮的显示结果。快照换成nil、干净、暂存、未暂存、未跟踪或冲突状态时重新计算；同一快照不逐帧扫描全部条目。缓存仅用于显示，点击仍执行原`runSourceIndex`的当前Git读取与脏缓冲/会话/恢复记录保护；statusRead、历史重建及磁盘读取合并节奏不改。

原实现/候选的同六项Git/UI回归和两边根vet通过，覆盖实际批量按钮/脏缓冲、重命名取消暂存、折叠选择、周期正文/历史、排队发布与迟到仓库拒绝；候选另有快照切换保护一项通过。正式接入两个实现文件及新增测试，与已测候选字节一致。`scm.go` SHA256 `D7625CDE4C9F0C4C1EB562F0F7BE2C6352F9609830AB459272E1BD2F59B764E1`。

原2,000文件/1,999差异状态帧保持。同机200ms/count3，Mayoi/原MANA/候选/候选/原MANA/Mayoi，共18有效样本，每种六个，exit0、精确计数、无FAIL/SKIP，双边源码/输入指纹一致：

| 实现 | 中位数 | 范围 | B/op中位 | allocs/op中位 |
| --- | ---: | ---: | ---: | ---: |
| 固定Mayoi | 0.766825 ms | 0.747275–0.775532 ms | 120,046.5 | 1,925 |
| 原MANA | 0.856509 ms | 0.778434–1.031763 ms | 40,206.5 | 700 |
| SCM候选 | 0.818483 ms | 0.706280–0.857462 ms | 39,479 | 687.5 |

候选中位约低4.44%，仍比同批Mayoi高6.74%；范围重叠，不称稳定提速或统计等价。此队列在下面解压器复用接入前运行。证据位于本地`.tools/scm-availability`，包含全部六批原始日志及冻结清单。

## 压缩语法资源的注册开销

当前启动分段诊断中，279份XML语法的包初始化约17ms；窗口前还有状态锁/物理目录和恢复检查。分段构建带诊断输出，只用于定位，不混作普通程序样本。细分窗口创建后，约50ms位于SDK NewWindow内部；未以绕过原生窗口或安全检查来压低时间。

Chroma仍为v2.27.0、提交`a6d00fe2cdfc88da0b91396e577da16c75c9c7fb`，原XML/手写规则/注册和token化引擎保持。只修改MANA自有`compressed_fs.go`：通过`sync.Pool`复用关闭后的gzip.Reader工作空间。每个打开文件独占reader；关闭时先清空文件持有的指针，再归还pool，重复关闭不能释放其他活跃流。完整展开XML不缓存；不延后语言注册或首次高亮工作来改善启动数字。新增部分读取/重复关闭/活跃流交错及并发测试。

两边同五项顶层测试、全部279资源逐字节SHA/配置/规则、344个原始语料子用例均通过，零跳过/失败。嵌套模块vet使用既有`-composites=false`例外（上游位置式Rule字面量），根应用仍标准vet。12个注册诊断样本按原/候选/候选/原，每批200ms/count3，源码保持：

| 完整279 XML注册 | 原MANA | 候选 |
| --- | ---: | ---: |
| 中位 | 24.986574 ms | 12.625847 ms |
| 范围 | 22.668122–28.777862 ms | 12.006810–12.982189 ms |
| B/op中位 | 14,524,527 | 3,054,287 |
| allocs/op中位 | 34,581.5 | 33,192 |

注册诊断中位低49.47%，不能解读为整个启动快一半。正式压缩FS逐字复制已测候选，SHA256 `E405FDA634F449320BDFECA45F236C7EC3FB1698810224F2A48DE08F10AC7CD8`。原始资源、语言集合和包的许可文本不变；详细来源见UPSTREAM及第三方目录README。

## Windows 普通原生窗口对照

三方普通程序：固定Mayoi、本轮已含SCM按钮复用的MANA、仅再加入解压器复用的MANA。相同Go1.27.2/stripped构建；MANA两边相同生产版本且无更新渠道。明确打开同一Git仓库/Go文件，独立状态、APPDATA/LOCALAPPDATA、匹配字体/主题；真实主窗口外框1280×820、DPI96。测量从Process.Start前到同PID主窗口出现并响应WM_NULL，包含探针轮询开销。每次正常exit0，Windows Job中后代归零，二进制、源码、夹具、HEAD/index散列保持。

本协议**只观察窗口**：没有读取文档文本，不验证可读/可编辑时刻、精确首帧、输入、GPU、冷缓存或总资源。未使用UIA，也没有把此前UIA超时的零散数据拼入本批。18次运行按Mayoi/原/候选/候选/原/Mayoi，每批三次，全部保留：

| 普通程序 | 窗口响应观察中位 | 范围 |
| --- | ---: | ---: |
| 固定Mayoi | 108.52045 ms | 103.9076–376.5326 ms |
| 原MANA | 137.58085 ms | 122.2847–340.0455 ms |
| 解压器复用候选 | 121.9189 ms | 117.7773–133.8846 ms |

候选中位比原MANA低11.38%，仍比同批Mayoi高12.35%，范围重叠。两产品长尾均保留，不把高值判成无效或以中位数宣布全部启动性能追平。首轮错误地使用Hidden启动参数，Mayoi未出现可见主窗口，15秒超时；该首轮、原驱动与快照保留，随后统一Normal参数产生独立v2批次，不混用数据、不重跑取较优值。

原始数据在本地`.tools/lexer-reader-pool`的`measurement-summary.json`、`window-v2-summary.json`及对应日志/快照。完整应用回归、普通四平台分发和原生smoke结果另记。macOS新`.app`的资源定位、菜单/输入和实际启动必须在Mac验证；交叉构建或此前裸程序PASS不能代替。无提交、推送、Actions或付费模型请求。

## 实际接入后的验证与分发

冻结当前源码，先用Go实际编译的测试枚举清单，再运行完整应用：精确431项，428PASS/3SKIP/0FAIL，1457.881秒；跳过为按需的TestFileViewScreenshot、TestProjectRailNativeShowcase及Windows真实符号链接权限不足的TestSaveAsRejectsPhysicalMetadataAlias。两个截图用例随后显式开启、单独运行2PASS（4.059秒），图像已实际查看：文件编辑器、文件树、高亮，以及项目提醒/分栏终端内容可见，无新发现的布局损坏；这是headless内容图，不是OS菜单/物理输入证明，未改写原完整批次的3个SKIP。

八个受影响核心模块原并行批次有一项失败：physicalpath的junction夹具创建返回exit1/空输出，尚未进入Resolve，原日志保留；其他用例通过。未改源码、未延长原5秒夹具超时，在无并行负载时隔离运行整个physicalpath包，4/4PASS、0.949秒。该失败根因尚未确认，不能据一次复测认定已修复。其他七模块90项与隔离路径包4项形成94个不同用例的通过记录，原失败单独记录，不算成首次全过。正式语法模块5项及344原始语料子用例再次通过；根标准vet与嵌套lexer的既有composites例外vet通过。完整验证、复测、构建与原生期间的Go/资源输入散列保持；具体JSON在scm-startup-followup/final-validation.json。

当前源码真实Windows签名安装/重启再次通过：self-update-real-4127864127，PID36168→36632、0.42.0→0.42.1，feed1次/归档1次，包耗时23.666秒。NativeWindow、DirtyQuitBlocked、CancelKeptBuffer、SavedBeforeRelaunch、LockReleasedBeforeRelaunch为true，保存文档恢复、源仓库/兄弟快照、安装散列和新进程正常退出由原E2E断言核对。沿用隔离诊断构建调用原生按钮同处理器，不宣称物理点击或公开更新渠道通过；普通分发不含自动更新操作桥。

普通四目标分发及两种未签名Mac bundle构建成功。Windows `native-smoke-scm-startup-followup-20261021-220321.json` passed=true，双Ghostty、真实bell/notify、后台明确处理提醒、自动diff、hunk/撤销、回滚/source保护及菜单/多窗口保持；CLI仅探测版本。单次diff观察3818/3159ms不是延迟基准，不作性能达标证据。Windows程序SHA256 `3F996B7433B20790749605AE10C2BAA74787B7659DFD52CEECEDB5E93C6FF2AB`。

完整平铺分发：Windows24,739,446B、Intel Mac24,479,789B、arm64 Mac22,566,183B、Linux24,189,475B；Mac bundle分别24,480,346B/22,566,740B，含原生库、资源和许可证，均低于30MB。Mac/Linux本轮只有交叉构建，旧裸程序Mac PASS不扩展到新包。

Intel验证包已生成：`build/macos-intel-validation-20261021-220603/MANA-Code-Intel-Mac-20261021-220603-SCM-Startup.zip`，10,532,052B，ZIP SHA256 `8B5A992077F7A775E79F5C9D0538135B5649C8B06231BC12C1042ED1F7912B99`。40个归档文件的内容SHA及POSIX权限已重读核对，主程序为Intel Mach-O，SHA256 `6D3F0D6C096E3A71891F1BF9D07CEB424746A1F46821D1A9E992666A44C7127B`；库SHA256 `421E98D2683B39555209C59395655B4A217DA0382E7669C92F6DFF3949832664`。脚本Bash语法检查通过，尚未在Mac运行；需按包内README-FIRST先自动smoke，再正常打开.app检查菜单/输入/显示。未签名/公证，无公共更新feed，没有提交/推送或Actions。
