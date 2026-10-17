# 0.23 命令宏与参数动作

日期：2026-10-17。固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`；MIT 来源与行为差异见 UPSTREAM.md。完整迁移继续，不发起逐版本验收。

runCommands 复用上游串行/嵌套步骤设计，接入 MANA 的异步 IO、Git 状态与确认屏障。每步经 UI 队列推进，等待保存及 SCM 刷新；失败或取消停止后续操作，已完成步骤不自动撤销。宏绑定工作区；终端来源还绑定原 session、终端指针和 generation。每层最多 256 步，总预算 1,024 步。

针对性原生 UI 回归通过：排序→保存→暂存的磁盘/index 一致；嵌套打开→输入→保存只改新文档；未知命令、缺失文件、.git 元数据、磁盘保存冲突均停止；取消创建不改旧缓冲；新建确认后才写新文件；切换工作区和替换终端进程停止。终端用例使用实际 Ghostty DLL 和内存连接，不运行模型。中文/空格 file URI 正确打开；Explorer 参数沿用所选目录和确认入口，确认前不修改文件。

vscode.open 限定当前工作区；全局外部文件、完整终端布局、原生菜单与其他 Mayoi 功能仍继续迁移。不把交叉构建当作 macOS/Linux GUI 验证。

根模块 tagged vet 与依赖 MyGo UI tagged vet 通过。完整分发三平台构建通过：Windows x64 19,287,708 字节（19.288 MB）、macOS arm64 17,797,774 字节（17.798 MB）、Linux x64 18,971,211 字节（18.971 MB），含原生库和全部许可证，均低于 21 MB 迁移上限。Windows 原生 smoke（build/0.23/native-smoke.json）全项通过，包含两个 Ghostty 终端、真实 bell/notify、前后台自动 diff、保存/撤销、hunk/组回退、Markdown/Vim 与运行中主题设置；CLI 只运行 --version。

完整应用测试冻结为 build/0.23/mana-tests.exe，SHA-256 `b722195cef310a91ada82e4f8d20f1c0b1082d404dac2ba34c9d0905d0a95fa0`；在包目录、实际 Ghostty DLL 环境下完整运行 PASS（build/0.23/app-tests.log）。该快照尚未包含下一批终端面板改动。
