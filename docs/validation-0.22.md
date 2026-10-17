# 0.22 快捷键配置

日期：2026-10-17。固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`；MIT 来源见 UPSTREAM.md。完整迁移继续，不发起逐版本验收。

复用上游 keymap 核心及应用组合键/焦点逻辑，接入原生 JSONC 配置面板、原子保存、外部热加载、布尔 when、默认覆盖/移除、命令别名与 type 参数。原有文件/Git 输入锁先于自定义路由，Vim 与正常编辑在未处理时继续。配置编辑区不运行自定义字符键，避免锁住规则编辑。

针对性原生 UI / 实际 Ghostty 回归通过：编辑器 ctrl+. e s 排序且 e/s 不进入正文；错误续键丢弃后恢复输入；中文 type 按选区插入；锁中拒绝；移除 Save 不写磁盘、覆盖 Quick Open 不打开旧入口；快速打开组合键不污染查询；终端前缀不发送 PTY、只发送明确参数；排队动作不跨文档、项目或进程 generation。JSONC 注释/尾逗号保存原样、坏规则保持磁盘和 live map、外部修改冲突及 Watch 热加载均通过。

补测实际复现已重绑的 Ctrl/⌘ Enter 仍触发 Git 提交，以及原生文件树 Right 抢先处理用户绑定。修复默认快捷键让位、文件树选择/焦点，并给 MyGo 加 opt-in HandleKeyFirst；false 时回到原路由。文档输入锁仍优先，disabled/inert 与过渡快照不接受该回调。补充用例覆盖提交不发生、树/diff 条件、映射 Right 不展开树而未映射 Right 正常展开、选择器 Down 不双重执行、Escape 只取消等待组合键。

Windows Ryzen 7 5800H / Go 1.27.2，同一现有大文件 headless fixture、1200×760：空 map 的 IdleFrame 567,912 / 584,344 / 660,645 ns/op，245–248 次分配；ScrollFrame 2,394,974 / 2,431,446 / 2,385,398 ns/op。默认命令键只解析一次，别名按 ID 预索引，空 map 不额外绑定文本处理。它是局部检查，不是 Mayoi 全面性能对照或原生输入延迟。

完成原生按键优先级与文件树选择接入后，在无完整回归并行的负载下复测：IdleFrame 614,081 / 595,296 / 699,864 ns/op，248–255 次分配；ScrollFrame 2,543,685 / 2,745,137 / 2,544,916 ns/op。中位数约 0.614 / 2.545 ms。此前与完整应用测试并行的探测更慢，保留为负载影响记录，不据此宣称相对 Mayoi 的性能提升。

三平台完整分发构建通过：Windows x64 19,256,694 字节（19.257 MB）、macOS arm64 17,763,976 字节（17.764 MB）、Linux x64 18,938,149 字节（18.938 MB），含原生库、运行说明、来源与完整许可证；后两项为交叉构建。Windows 原生 smoke（build/0.22/native-smoke.json）全项通过：终端、提醒、前后台自动 diff、编辑保存/撤销、hunk、组回退恢复、Markdown/Vim 与运行中设置。JSONC 面板截图已查看。

0.21 CI run 39032886112 三平台全部成功；该流水线先构建原生库，再运行实际 Ghostty 回归，仍不等于各平台 GUI/IME 或真实 agent 图片验收。完整 tagged 回归与 vet 结果完成后补记。完整 runCommands、通用 vscode.open/文件参数动作、原生菜单等仍有缺口；外部 SSH 主机及 macOS/Linux GUI/IME 未实机验收。

第一轮完整 tagged 回归与 vet 已通过：cmd/mana 198.468 秒、sourcecontrol 193.354 秒、workspace 342.239 秒。随后完成上述真实 UI 抢键修复，最终全部应用/编辑器/设置/keymap 回归、vet、原生 smoke 与分发测量继续验证。

最终抢键修复版再次构建并通过 Windows 原生 smoke（build/0.22/native-smoke-final.json）全项。完整分发更新为 Windows x64 19,260,827 字节（19.261 MB）、macOS arm64 17,780,557 字节（17.781 MB）、Linux x64 18,942,282 字节（18.942 MB），含当前紧凑来源摘要和许可证，保持 21 MB 上限。

最终补齐名称点击与原生选中行同步（直接点名称此前只让树获得焦点，未更新 cursor），并接入目录名称展开/收起与 Explorer 焦点。未映射 Right 回退测试使用包含子文件的目录，重复三次通过。全部 keymap/UI 针对性回归通过，根模块及依赖 MyGo UI 的 tagged vet 通过。冻结的最终应用测试快照 SHA-256 为 `2756fccde299053153a73a1e6a5e2b8344508d3a370a3107663d332e89745b73`，在包目录运行完整应用测试全部 PASS，178.288 秒；日志 build/0.22/final-app-tests.log。

最终发布快照完整分发为 Windows x64 19,262,363 字节（19.262 MB）、macOS arm64 17,780,557 字节（17.781 MB）、Linux x64 18,946,378 字节（18.946 MB）。Windows 原生发布 smoke（build/0.22/native-smoke-release.json）全项通过。完整宏与参数动作、原生菜单和其他 Mayoi 功能继续迁移。
