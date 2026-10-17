# 0.13 源仓库 SCM 索引事务迁移记录

日期：2026-10-17。固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，MIT 与来源见 UPSTREAM.md。仍在持续迁移，不发起逐版本验收。

SCM 接入 Stage SCM file / Unstage SCM file、当前打开目录范围的 Stage all SCM / Unstage all SCM，提供独立 Undo SCM index。命令面板 Stage File / Unstage File / Stage All Changes 同时连接源码目录与原有会话入口。源码目录的 index 操作只发布 index，不回退工作文件或 HEAD/分支；旧会话 hunk、整文件、整组回退与 Undo 保持原事务。

MANA sourcecontrol.Manager 围绕既有 Mayoi Git Stage/Unstage 添加替代 index、独占锁、三次保存内容与 Git 元数据核对、发布前本地恢复记录，以及实际 index 的一次替换。恢复保存原始 index 字节，不受编辑器 2 MiB 文本预览或工作区 16/64 MiB 内容快照限制；Git 流式 hash-object 核对磁盘文件，测试覆盖 17 MiB 二进制。单个 index 和恢复记录设有大小边界；仍拒绝 symlink/submodule 目录项，完整冲突交互与更多 index 形态仍待补齐。

Undo SCM index 只在 HEAD、分支和当前 index 与操作后状态匹配时恢复，保留后来写入的工作文件。恢复内容先由 Git 解析验证，损坏记录拒绝发布。检查点保存失败不发布 index；外部 index.lock 不删除、不覆盖。Windows 本地锁核对文件身份，SSH 锁核对随机 token；断线清理失败报告待检查的锁/临时 index 位置。SSH 并非跨网络原子事务，失联后的远端状态需重连确认。

UI 会同时检查重叠项目中同一路径的脏缓冲与保存/打开状态，并在操作期间锁住这些缓冲与保存/重载回调。仍禁止操作正在运行 agent 的同一工作区。关闭或切换项目不会把操作转到另一个仓库。

本地与实际系统 OpenSSH 回环测试覆盖字面文件名、目录范围、二进制、未首次提交、外部文件/index/HEAD/分支变化、外国锁、恢复/再恢复、恢复失败不写入和另一会话不变。首次提交前已暂存内容又遇磁盘修改时，上游 Unstage 的 git rm --cached 会拒绝；适配为仅 index 的 -f，保持工作文件，另将取消/断线错误与缺少 HEAD 区分。

完整 `go test ./... -timeout=10m` 与 `go vet ./...` 通过；cmd/mana 约 114 秒、sourcecontrol 本地/SSH 约 70 秒、原 workspace 约 265 秒，日志在忽略的 build/0.13/full-tests.log。后续界面布局修正后，1280×860 和 960×800 的全部 SCM 实际控件测试再次通过，最终 vet 通过；截图 docs/images/prototype-0.13-source-index.png 与 build/0.13/source-index-narrow.png 已检查。

SCM 标题/导航与批量动作分行，窄窗口保持动作可见；暂存/取消暂存后自动跟随同一文件的当前分组，消失的条目清除旧预览，空组批量按钮禁用。查询中的选择变化即时清空旧模型，并通过 generation 拒绝旧查询结果。

Windows 原生联合 smoke 通过双 Ghostty 终端、bell/OSC、运行中/后台自动 diff、编辑保存/撤销、hunk、整组回退/恢复、Markdown/Vim 和运行中主题设置切换。这里只执行 CLI 的 `codex --version`，不发起模型请求。最终分发尺寸及三平台 CI 在构建/推送后补记；原生 Windows、交叉编译及 headless CI 均不替代外部 SSH、macOS/Linux GUI 或原生 IME 实机验证。

最终界面修正后的三平台构建与 Windows 原生 smoke 再次通过（build/0.13/native-smoke-final.json）。完整分发大小为 Windows x64 20,665,840 字节（20.666 MB）、macOS arm64 19,080,898 字节（19.081 MB）、Linux x64 20,305,823 字节（20.306 MB），含原生库、说明和许可，均在 21 MB 迁移上限内。

提交 `8de1f302619d5838ba6ef10c7ca31843fd710f6b` 的 [三平台 CI](https://github.com/MANA-Learn/mana_code/actions/runs/39014610265) 已全部通过测试、vet、构建与体积检查。
