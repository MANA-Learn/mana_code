# 0.33 独立工作区终端

日期：2026-10-18。固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，改编 panel.go 的启动/创建/面板选择，以及 keymap.go 的终端身份路由；MIT 来源见 UPSTREAM.md。

普通仓库与隔离会话目录可新建多个 shell，每工作区最多 16 个。复用系统 shell、Ghostty、SSH TerminalCommand、字体/主题和剪贴板路径。面板选择、锁栏移动、独立关闭不创建 checkpoint，也不将 shell 当作受管理 agent。键绑定和宏绑定具体 VT/generation，主题热更新与 SSH 断开覆盖所有终端。响铃/退出沿用提醒，Next attention 可定位独立 shell。

运行中的 shell 与 agent 都阻止重叠目录的索引、组回退、hunk 及删除/重命名；退出或单独关闭后解除对应进程保护。晚到的构造结果在工作区关闭或 generation 变化时释放，保留其他会话与脏正文。

真实本地双 shell 测试和既有面板/锁栏/SSH 路由回归 PASS（16.830 秒）；输入分别到各进程，关闭一个保留另一个。全模块 tagged go vet PASS。冻结完整应用测试二进制 SHA-256：`7f31f034195ef9be4ab6802de758af80b199e886720d77f98ff73cfa768b3644`，完整回归进行中。首次全测启动时库环境路径写错，已中断；只采用显式绝对 Ghostty DLL 路径的 app-tests-native.log 最终结果。

完整分发含原生库、资源与许可证：Windows x64 19,542,624 字节（19.543 MB）、macOS arm64 18,037,346（18.037 MB）、Linux x64 19,216,399（19.216 MB）。后两项为 Windows 交叉构建，不代表 GUI/IME 实机验收。Windows 新 smoke 增加双 shell 独立输出与关闭检查，待最终结果。

0.32 CI run 39082679854 完成且 success。当前 shell 不自动重启恢复，布局单独标记 shell 类型并跳过，避免误关联 agent；原命令别名、终端关闭历史、完整混合标签与拖放继续迁移。没有付费模型调用，也不宣称完整 Mayoi 对齐。

最终冻结 7f31f034 快照完整应用回归 PASS（build/0.33/app-tests-native.log），设置兼容测试 PASS（1.412 秒）。Windows 原生 smoke 全项 PASS（native-smoke-final.json），新增阶段实际启动两个 shell，核对各自输出、索引保护和独立关闭后才完成；原自动 diff/hunk/回退、运行中终端跨栏往返与预览闭环均通过。CLI 仅 codex --version，无付费请求。未改变的完整工作区长测本批不重复，继续下一批迁移。
