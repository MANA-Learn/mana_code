# Intel Mac 主开发接手与本机验证

日期：2026-10-26。主开发迁至当前 Intel Mac，Windows 原目录保留用于真实设备回归。本轮仅本地开发、测试和诊断；没有提交、推送、部署、Actions、生产凭据或付费模型请求。

## 还原与环境

- 当前 main HEAD `76577d350a2d3c240e6bbd359e8e597fcd5bd1e2`，暂存区为空。保留交接已有的13份跟踪文件改动、23个未跟踪文件及主页源码。
- 交接目录 `Downloads/MANA-Code-Mac-Handoff-20261026` 的11个清单成员SHA-256全部通过；23个未跟踪文件逐字节散列匹配MANIFEST。工作区补丁在统一CRLF及移除diff索引行后内容一致（53571/54429字节），没有把GitHub旧main覆盖当前进度。原始补丁与接手status保留在忽略目录。
- 实机：Intel Core i5-8259U，x86_64，macOS 15.7.9 / 24G830；Apple Git 2.50.1，Xcode路径 `/Applications/Xcode.app/Contents/Developer`。
- 原PATH没有Go。下载官方 `go1.27.2.darwin-amd64.tar.gz`，SHA-256 `587b59182488b23aa6e5fc25110405a3e0e5b38ed2f5b2f46ed13c32aee356fe` 与官方元数据一致，解压至 `.tools/go`。模块/编译缓存分别位于 `.tools/gopath` / `.tools/gocache`，未修改系统工具链或shell配置。
- `third_party/mygo`、`third_party/chroma-lexers` 两个本地replace完整，固定依赖已下载；未升级依赖，go.mod/go.sum保持。Mac没有pwsh，当前分发按已有build.ps1同样的构建参数、资源、许可证和bundle结构用本地Python驱动组装，驱动保留在忽略目录。
- 旧Mac包、SCM A/B报告及CPU报告均保留。此前未迁入Windows交接包的 `mana-mac-scm.ReLjHb6A` 原始CPU profile现可在本机只读读取；旧队列不变为新源码数据。

从仓库根目录使用本机工具链：

```sh
export PATH="$PWD/.tools/go/bin:$PATH"
export GOPATH="$PWD/.tools/gopath"
export GOCACHE="$PWD/.tools/gocache"
go version
# 日常开发使用独立state，不覆盖旧Mac包或其他会话。
go run ./cmd/mana --state "$PWD/build/mac-dev-state"
```

## Mac 回归中发现的夹具问题

原失败日志保持。本轮修正测试，不改变产品路径解析或会话格式：

- 会话保存失败恢复路径：Git报告 `/private/var/...`，应用恢复信息可能保留等价 `/var/...`。改为提取明确恢复说明中的路径，以 `os.SameFile` 核对实际保留的worktree；registry、磁盘旧状态、HEAD正文和源目录保护断言保持。
- SCM打开子项目：公共打开入口使用物理根，测试却以逻辑临时目录作严格字符串断言。夹具改用物理临时根，仍检查实际活动项目、父缓冲、子项目HEAD及index，没有放宽20秒等待或回滚保护。
- 窗口恢复：直接调用内部打开入口的夹具使用Store.Create返回的实际Project根，匹配公共解析入口；检查独立会话和布局归属保持。
- 原生菜单重映射：测试在Mac绑定⌘S/⌘P，在Windows/Linux保留Ctrl；原生加速键移除、输入框/终端Undo归属检查保持。

默认沙箱首轮禁止loopback bind，导致实例测试环境性失败；原日志保留，随后真实Mac权限下重跑。没有通过跳过实例/路径保护或禁用监听使测试通过。

## 启动初始化

`internal/localization/localization.go` 原先通过Catalog逐项格式化五语言标签，连带解析全部词典并维护通用格式化缓存。现在直接加载固定JSON，对无ICU语法的纯文本复用原字符串；含括号/单引号的文字用既有MyGo ParseMessage/Format，缺失或无效条目仍走Catalog fallback。五语言表仍在首窗前完整生成，SDK Catalog注册和原生控件翻译保留，未把语言切换或首次标签工作延后。

逐项比较全部五语言labels/commands与原Catalog.Format结果，并验证ICU引号、参数、复数、未知与缺失键。12个原/候选/候选/原进程的inittrace诊断：localization初始化中位18.0→7.1ms，5,854,556→2,132,784字节，68,205→12,009次分配。这批与编译/正确性队列有重叠；完整`--help`进程观察68.84→80.59ms没有收益，**不宣称整个启动提速或窗口就绪达标**。原始全部样本保留，未重跑挑数字。

## SCM 诊断与候选

此前无收益的模型重建/epoch候选均不采用。本轮先用当前同源测试程序运行固定2,000文件/1,999差异、4线程状态帧场景，未替换夹具或减少读取。启动标签候选的独立12样本SCM中位2.0754265→2.0437465ms，范围重叠、分配波动，不能当成SCM提速证明。

首轮诊断驱动误把profile选项放入最后一批，计时未用于比较，原日志保留；后续独立四批均不带profiler。单独的CPU/alloc_space数据包含夹具初始化与后台任务，不把whole-process占比当成稳态帧占比。分配表中BuildCached合成及行key构建明显，继续关注模型合成、绘制与后台读取干扰。

本轮模型合成候选在 `internal/mayoi/review/cache.go` 先收集各文件不可变模型并统计行数，再一次分配合成数组，减少逐步扩容复制。输入顺序、重复layer/path项、section/折叠/行号/模型key及旧缓存不可变性保持；不改statusRead、diskEpoch、忙读取完成、HEAD/缓冲/过期结果保护。

### 本轮数组合成测量

两组各自采用原/候选/候选/原、每批3样本、GOMAXPROCS=4、200ms；没有并发正确性队列，没有profiler。两边使用同一词典初始化版本，仅cache.go实现不同，源码/程序和样本全部保留。

| 独立场景 | 原中位 | 候选中位 | 说明 |
| --- | ---: | ---: | --- |
| 1,999文件、8个已加载文件的不可变合成 | 2.5793405ms | 1.5844985ms | 约低38.57%；不等于整帧或整个启动 |
| 合成分配 | 5,544,691.5 B/op | 1,818,740 B/op | 约低67.20%；allocs 2067→2022 |
| 完整SCM状态帧 | 2.261130ms | 2.0591085ms | 约低8.93%，范围重叠 |
| 完整SCM分配 | 277,781 B/op | 160,504.5 B/op | 后台模型重建导致波动；allocs 2330→2252 |

完整状态帧原范围2.015937–2.683594ms，候选1.820242–3.695582ms；候选长尾明确保留，不能认定稳定提速或对Mayoi性能等价。保留候选的依据是精确数组分配减少了合成的扩容复制，且既有语义/保护回归通过；不是接回此前拒绝的lazy epoch或省略相同读回模型候选。后续仍需继续绘制、行key及长时间后台干扰定位。

## 证据与边界

本地原始日志、基线/候选二进制、overlay、profile与初始工作区快照保留于 `.tools/mac-handoff-20261026`；分发在 `build/`，均不进Git。所有原生smoke使用新建系统临时目录和独立state，不在源码或用户工作树执行回滚。最终测试与分发结果如下；不是完整799项根模块或所有设备重跑。

不把本轮自动smoke扩大为所有物理菜单/IME/截图粘贴、新实际更新重启、多日稳定性、Apple签名/公证、Apple Silicon或Linux实机结果。Windows仍需设备回归；Mac交叉构建不能替代ConPTY、系统集成或睡眠检查。

## 最终本机结果

- 应用选定87项顶层测试：85PASS / 2SKIP / 0FAIL，测试程序exit0；范围为SCM、StartupFolder、原生菜单/恢复/跨窗口回滚及Review/LazyReview。2项SKIP是Windows junction专用测试，不删除或冒充Mac通过。首批64项58PASS/2SKIP/4FAIL、第二批68项65PASS/2SKIP/1FAIL及后续菜单单项通过均保留，未拼接成最终结果。
- agent、instance、workspace、sourcecontrol、changes、settings、editor、localization八个相关完整包重跑通过。workspace第一次真实Mac队列的恢复路径断言失败保留，修正后完整包通过。最终review/localization的`go test -race -count=1`通过；独立MyGo terminal模块真实PTY/VT测试通过。
- 最终根模块 `go vet -tags mana_bundled ./...` exit0。最终Linux amd64普通程序交叉构建成功，仅证明构建，没有Linux实机结果。
- 最终完整Intel Mac bundle：`build/mac-native-scm-20261026/bundle-darwin-amd64/MANA Code.app`，36文件、24,947,703字节，含Ghostty、资源和链接模块/原始许可证，逐文件SHA256SUMS和链接模块许可证存在性核对通过，低于30MB。程序SHA-256 `508ede244f1d15469f7e6389dd87772beb00ba49ae1779b673ebcc012d48167c`；固定Ghostty SHA-256 `421e98d2683b39555209c59395655b4a217da0382e7669c92f6dff3949832664`。production构建、版本0.42.0-beta.2、feed/key为空，无发布者签名/公证或公开上传。
- 从该完整bundle执行 `scripts/test-macos.sh`，逐文件核对、真实进程exit0及原生smoke全部通过。报告 `mana-code-smoke.61LnxT`（系统TMPDIR）共44个字段，passed=true、无false字段；含双Ghostty、bell/notify、自动diff、hunk/undo、源/兄弟会话和原生多窗口生命周期等原检查。单次diff观测不作性能结论。此前原源码 `mana-code-smoke.gpn2c4` 和仅标签优化 `mana-code-smoke.El60xv` 的PASS独立保留。
- 最终再次确认HEAD未变、暂存区为空，23个交接未跟踪文件仍逐字节匹配；没有删除任何旧Mac包、状态或Windows证据。全部构建输出、Go工具链、缓存、日志和profile仍由.gitignore排除。

后续优先继续SCM绘制/行key与后台合成干扰、普通窗口/正文就绪与项目切换测量，再做Mac自己的长时资源曲线。当前SCM只是有界局部改善，启动只是初始化分段改善；旧拒绝候选、Mayoi差距、内存保留、多日使用、外部SSH及其他设备范围保持未结项。Windows新源码实机回归集中安排，不以本机交叉构建替代。
