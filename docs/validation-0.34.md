# 0.34 编辑区多终端与关闭重开

日期：2026-10-18。固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。来源 panel.go、reopen.go、columns.go、platform.go 及 app_test.go / columns_test.go，MIT 记录见 UPSTREAM.md。

New Terminal in Editor Area 在当前栏创建 shell，同栏可选择多个终端；Ctrl Tab/Shift Ctrl Tab 在文本和终端间循环。Move Terminal to Editor Area or Panel、相邻栏移动及锁栏保留 VT、目录和进程，面板与编辑区不重复显示同一终端。关闭 shell 不关闭兄弟进程或丢弃脏缓冲，关闭受管理 agent 标签返回面板并保留 agent。

编辑区 shell 关闭历史沿用每工作区 30 项元数据，不保存命令、环境、输出或未保存正文；重开在原栏和终端相对顺序启动新的系统 shell。布局保留多个 shell 的位置与选择，重启为 Start shell 入口；不自动执行命令。只匹配同一工作区 owner，不把后台恢复结果绑定到当前另一个项目；最多 16 个 shell。面板 shell 恢复、自动恢复进程、拖放及任意跨类型标签排序继续迁移。

评论发送选择同目录的当前终端，验证已知身份、VT、generation/running，使用 bracketed draft 且不按 Enter。退出、换代或不支持粘贴时复制并保留评论，不把 standalone shell 设为受管理会话。提醒按事件计算一次，处理 shell 后不留下重复 owner 亮点，Mark handled 清除所属 shell 提醒。

原生 VT 回归复现多栏渲染的焦点竞争及外层 Ctrl W 截走 shell 删词键。焦点请求绑定具体终端，切回文档取消旧请求；每个 VT 有独立焦点句柄。外层全局键按实际终端焦点过滤，复用 Mayoi shellSkips 并缓存快捷键解析。macOS 的 Command/Ctrl Tab 在无原生菜单路径下补 UI 路由。实际 VT 测试确认 Ctrl W 回传 `0x17`，Ctrl Tab 切换标签，输入不跨终端/文档。

本地实际 shell 与 VT/内存连接测试覆盖创建、同栏多标签、关闭重开、位置恢复、跨栏/面板移动、评论和提醒。Windows 测试清理需等原生 terminal.Close 的异步子进程退出后再删除临时目录，使用 Done 与五秒上限；产品关闭仍沿用原生非阻塞行为。完整应用回归、vet、三平台分发与新 smoke 的最终结果待补。

扩大原生回归 PASS（19.430 秒），随后全模块 tagged go vet PASS。最终冻结完整应用测试二进制 SHA-256：288ead40c3172b5e99bde768e8eb12d27980742b10a53435d0c706dd5ced4ef7，完整应用回归正在运行。完整分发含库、资源和许可证：Windows x64 19,581,806 字节（19.582 MB）、macOS arm64 18,070,944（18.071 MB）、Linux x64 19,253,533（19.254 MB）；后两项仅交叉构建。Windows 新 smoke 待运行，0.33 CI run 39101916344 仍在进行。

最终 288ead40 冻结快照在实际 Ghostty 库环境下完整应用回归 PASS（build/0.34/app-tests.log）。正在进行 Windows 原生 smoke 与顺序帧基准；不重复未变更的完整工作区长测。

Windows 原生 smoke 全项 PASS（build/0.34/native-smoke-final.json），新增 editor_terminal_tabs_close_reopen 与 standalone_shell_isolation 均为 true，保留既有全部闭环。0.33 CI 的 macOS/Linux 成功，Windows job 117599761505 复现 TestStandaloneShellProcessesStaySeparateAndBlockIndex 的 headless 输出等待超时；不是进程隔离断言失败。补充测试驱动帧后，三个实际 shell 用例各重复三轮 PASS（22.510 秒），govet 再次 PASS；等待仍为 20 秒，没有放宽断言/期限。此修复仅涉及测试，产品代码与通过原生 smoke 的构建一致。

帧成本在同一机器/夹具、1 秒每项、无并行重负载下顺序测量。首轮各三样本波动较大，追加 0.33/0.34/0.34/0.33 平衡顺序：Idle 0.33 为 0.586/0.589 ms，0.34 为 0.619/0.607 ms；Scroll 0.33 为 2.440/2.378 ms，0.34 为 2.461/2.473 ms。均值约增加 4.4% / 2.4%，后续界面收敛继续优化，不宣称零回归或完整性能对齐。实际日志 frames-0.33.log / frames-0.34.log 与 frames-balanced-*.log；该单文本 headless 场景不代替原生延迟、终端内存或完整 Mayoi 对照。
