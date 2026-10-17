# 0.11 SCM 浏览与 diff 缓存迁移记录

日期：2026-10-17。来源、精确路径和 MIT 保留说明见 [UPSTREAM.md](../UPSTREAM.md)。连续迁移继续进行，本批不代表全部 Mayoi 功能与性能已经对齐。

当前功能：

- Ctrl Shift G / 命令面板 Source Control 打开当前源目录或会话工作区的 SCM，按冲突、暂存、未暂存和未跟踪分组；提交列表沿用 Mayoi 图算法，支持分页、所有分支、引用徽标和提交详情。
- 点击改动查看固定版本的差异，点击提交查看它相对首个父提交的改动；Review all changes 把暂存与未暂存版本分别列在同一 diff 中。同文件可以出现两次，版本、折叠与词级缓存互不混淆。
- 保留未保存文档，预览显示已保存磁盘内容；源仓库浏览不写入 HEAD/index。现有会话的 hunk stage/unstage/revert、整组回退、检查点和自动 diff 仍使用原有入口与保护。整文件暂存、提交、分支及冲突写入继续迁移。
- 状态、图布局与分组在后台计算，界面使用虚拟列表；隐藏工作区不持续做状态 IO。查询范围限定到选择的目录，避免祖先仓库扩大扫描。
- 原生本地/SSH 查询能随工作区关闭取消，单查询取消不关闭其他项目共用的 SSH 主机。继承的 Git 元数据环境变量不会重定向查询；历史取消/断线不会被误认为空仓库。
- 复用上游词级缓存，恢复行内布局的配对行；缓存最多 1024 对，长行最多处理/显示约 2000 字节。相同模型中两侧共用结果，模型数据改变后清空缓存。

已增加实际控件、真实系统 OpenSSH 和数据保护测试：暂存/未暂存/首提交内容、全量分区、变更导航、工作区隔离、关闭取消、目录字面匹配、空提交、blob 大小预算、HEAD/index 字节不变、脏缓冲不变及缓存容量。截图位于 images/prototype-0.11-scm.png；已检查过列表、diff 与窄窗口布局。

完整 `go test ./... -timeout=8m` 与 `go vet ./...` 通过；布局最后调整后再次执行 SCM 实际控件测试和静态检查。Windows 原生联合 smoke 全项通过（build/0.11/native-smoke.json），包括真实双 Ghostty 终端、通知、自动 diff、hunk、回退/恢复、Markdown/Vim 与运行中主题设置切换。macOS arm64 和 Linux amd64 交叉构建通过。

完整分发测量约 Windows 20.57 MB、macOS 19.01 MB、Linux 20.20 MB，含原生库、说明与许可，仍在 21 MB 迁移硬上限内。BenchmarkCachedDiffWords 在 Ryzen 7 5800H / Windows 上顺序 1s × 3 次为约 29.7–30.7 ns/op，0 B/op、0 allocs/op；这只测已缓存行对查找，不等同于完整 diff 绘制或跨平台 GUI 性能。原始输出位于忽略的 build/0.11/。

提交 `93ad15658e1cc023f3b704595f22db8fa734346c` 的 [三平台 CI](https://github.com/MANA-Learn/mana_code/actions/runs/38994492683) 已全部通过（测试、vet、构建和体积检查）。Windows 原生运行与其他平台 headless/交叉构建分开记录；尚无 macOS/Linux GUI 或外部 SSH 主机实机验证，不据此声称跨平台原生性能已全部对齐。没有发起模型请求。
