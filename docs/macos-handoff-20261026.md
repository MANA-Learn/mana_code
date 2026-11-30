# MANA Code：Windows → Intel Mac 开发交接

交接日期：2026-10-26。用户已决定将主开发切到现有Intel MacBook，Windows工作目录保留，用于回归和历史证据。此前“Windows主开发、Mac人工测试”的安排是旧阶段计划，本次用户指示优先；两平台的产品和数据保护目标不变。

## 接手先读

依次阅读本文件、AGENTS.md、README.md、docs/remaining-work.md、docs/beta/validation-20261025.md、docs/macos-scm-profile.md、UPSTREAM.md。不要先重构、删状态、升级依赖或接入已被拒绝的优化候选。

Git基线为main `76577d350a2d3c240e6bbd359e8e597fcd5bd1e2`，但这不是完整当前进度：另有未提交的README/开发说明/公测文档、更新E2E入口和主页源码。交接包通过Git bundle、暂存/未暂存patch和未跟踪文件归档分别保存；恢复后仍保留未提交状态，不自动commit或push。

## 产品和当前候选

MANA Code面向agent编程：会话隔离/自动diff/受保护整组回退、注意力调度、多项目/多窗口、原生Ghostty终端，以及基础编辑、搜索、预览、Vim、SCM和SSH客户端已有实现。Go + MyGo原生UI + libghostty-vt；完整分发目标约20MB、现行上限30MB，功能优先。

Windows邀请制候选 `0.42.0-beta.2` 已在2026-10-25本地准备：普通未签名便携包，生产feed/key为空；ZIP SHA-256 `84e7e67e79860b08e222cbfe0c518251ebd41be8621ec735ffab99e2b777f6d1`，完整解压25,223,933字节。实际ZIP解压smoke、构件/CLI13项、root vet、独立beta.1→beta.2→beta.1→beta.2布局/正文往返通过。beta.2主要更新版本和说明，无产品功能或状态格式变化。候选资料包在交接包artifacts/中保留，Windows EXE不能在Mac原生运行。

主页另一个对话已在2026-10-24授权发布 `https://www.manatech.ai/manacode/`，现有beta.1 EXE/ZIP保持；本轮beta.2未上传。website/manacode/包含页面、三语脚本和安装器源码，属于未跟踪改动的一部分，也要接走。本次不修改服务器、现有下载、更新feed或生产身份，不复制部署密钥。

README/产品文档以MANA自己的功能为主，开源致谢在文末；确实复用了Mayoi的部分编辑/搜索/差异/预览/Vim等实现和测试，MyGo、Ghostty及其他依赖也有原始版权。不能表述为全部从零编写，也不要把产品介绍写成上游迁移日志。保留MIT及准确提交/路径/修改/测试记录，不删来源声明。

## 已有验证与不可扩大之处

- 冻结main产品代码根模块799项：783PASS/16条件SKIP/0FAIL；应用440项437PASS/3SKIP。不是beta.2新全量重跑，具体范围见localization.md。
- 最新源码Windows实际本机签名更新/重启通过，测试版本0.42.0→0.42.1、临时密钥和loopback feed；不等于正式发布者签名、公网更新或用户当前版本已变为0.42.1。
- Windows真实S0睡眠/唤醒已由用户配合通过一次；不需要再次为相同旧证据索要人工检查。
- Intel Mac此前原生smoke、实际更新重启、中文IME/保存撤销、菜单快捷键通过；用户未安装Claude Code，截图附件粘贴未测。不要求为测试安装CLI或发送付费模型请求。
- 当前新五语言/beta.2源码在Mac需要本机重新构建和相关验证；Apple Silicon/Linux只有相应交叉构建，不能外推实机支持。
- 原Windows设备仍保留原目录。Mac上可做Windows交叉构建，但Windows系统集成、ConPTY、睡眠等仍要回到真实Windows验证；集中安排，不每步切换主机。

## Mac 首轮工作顺序

1. 核对恢复后main提交、暂存/工作区改动、未跟踪文件与交接MANIFEST；不要把GitHub旧main覆盖当前工作。
2. 核对`uname -m`（预计x86_64）、`sw_vers`、Git、Xcode Command Line Tools和Go环境。先使用与Windows一致的Go1.27.2建立可比结果，不先升级MyGo/Ghostty或Go主版本。Windows的.tools工具链和缓存不迁移；缺工具时在Mac配置，不复制Windows可执行文件。
3. 先确认go.mod本地replace目录完整，下载依赖，使用独立开发state运行。原旧Mac测试包和其报告保留，不在日常仓库自动回滚。
4. 先完成当前源码的Mac原生启动、终端/通知/自动diff及会话/回滚相关检查，再处理SCM状态帧、启动、项目切换等性能差距。沿用已有场景和固定基准，不用Windows计时代替Mac结论。
5. 继续Mac实际使用与故障恢复。签名/公证、公开渠道和生产密钥待用户决定；不要先生成生产凭据或上传构件。

源码初跑可参考（先确认Git/Go已可用）：

```sh
go version
go mod download
go run ./cmd/mana --state ./build/mac-dev-state
```

原生测试需要登录图形桌面和匹配架构的libghostty-vt；实际构建/测试方式见development.md及macos-intel-validation.md。scripts/build.ps1依赖PowerShell7，Mac没有pwsh时不能直接照搬Windows命令；可先go run建立环境，再按现有脚本/固定依赖补齐完整构建。不要以“编译通过”代替Mac原生运行。

## 性能线索

用户Intel i5-8259U完整Mac基准16入口/21场景/252样本已返回。SCM状态帧MANA中位2.416ms、Mayoi0.868ms，有明确差距；覆盖PASS不等于等速。

后续同源MANA A/B：base中位2.0475385ms，candidate2.145007ms（约+4.76%，范围重叠），候选未采用。原始报告在用户Mac临时目录mana-mac-scm.xW1WKOfP，CPU诊断报告mana-mac-scm.ReLjHb6A；不要清理这些仍存在的报告。Windows收到的CPU表与结论在macos-scm-profile.md，原始profile不在本交接包，不能假称已取得。

关注SCM完整状态帧中的manifest/可用性/绘制与后台读取干扰。必须保留忙读取完成节奏、HEAD/缓冲/过期结果保护；此前简单lazy epoch方案改变节奏已失败，不能直接接回。

Windows静置保留继续跟踪：main源码副本37分钟队列含30分钟静置，private首尾170.426→170.099MB，相对预热仍+9.400MB；Go容量均值变化+7.469MB，空闲堆和栈明显。无持续增长证据，不是零泄漏或全部归因。不要强制GC、删历史或关监听压数字；Mac需要自己的曲线，不拼接各批次。

## 本交接包不迁移什么

不复制.tools、Go模块/编译缓存、Windows DLL工具链、原始测试状态、.mana、用户工作树、凭据、SSH私钥、浏览器登录或Codex账号配置。不复制整个Windows .git/config和hooks，改用bundle重建适合Mac的仓库。

Windows原build/.tools日志、诊断overlay、历史测试构件留在Windows原目录，没有删除；只有本轮选定的Windows候选资料包随包带走。需要原始profile或较早候选时明确向Windows原目录取证，不凭摘要声称已重现。

迁移的是开发源码与进度，不是用户编辑器会话数据。不要将Windows受管worktree直接拷贝到Mac冒充可用会话；路径和Git登记可能不同。也不复制Codex聊天数据库；接手聊天通过本文件和仓库文档恢复上下文。

## 接手后的工作约定

Mac作为主开发，Windows保留验证环境；持续本地开发，不逐功能等确认、不自动push或触发Actions。保持会话兼容、源目录/兄弟保护和恢复记录。源码/文档/版本迁移不等于正式发布；有新增功能或保护变化时运行相关Go测试、vet和必要原生smoke。

首次接手先报告环境与还原核对结果，再开始当前Mac基线验证；遇到真正需要设备交互或账户身份的事项，集中给用户具体步骤，不为每个阶段索要验收。
