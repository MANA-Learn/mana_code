# 0.16 自动审阅布局与并行刷新

日期：2026-10-17。Mayoi 固定 `119343b4458453c0a52f9bce8238fc5903cd9eff`，来源与 MIT 见 UPSTREAM.md；完整功能/性能迁移继续进行，不发起逐版本验收。

自动布局沿 Mayoi 每侧 80 代码列规则，按实际 diff 区域和所选字号判定；窄窗口行内排列，同时看到旧/新内容。SCM 和会话可选择自动、行内、左右；明确选择不会因主题或字体变化被重置。字体、字号、字重、OpenType 和行高应用到原生 diff RichText。两种布局分别缓存稳定行 key，变更导航跟随实际显示布局。

ReadLayers/ReadReview/ReadDiff 共享读锁，两个会话不再因读取彼此排队；创建、hunk、回退和恢复仍独占。新增并发读者与真实回退测试，核对源目录/另一会话及旧回退结果。没有修改会话数据格式或放宽检查点、Git index 和版本保护。

真实双会话基准使用两个 detached worktree，各修改同一短文本，每次并发读取两者完整层；设备 Windows/Ryzen 7 5800H，Go 1.27.2，benchtime=2s，count=3，修改前后独立运行。修改前 1,479,463,500 / 1,533,127,650 / 1,498,278,200 ns 每对；修改后 812,745,033 / 800,948,933 / 787,137,900 ns 每对，中位数约减少 47%。分配量相近，约 2.75 MB 与 27.6k allocations 每对。日志在忽略的 build/0.16/layers-before.log 和 layers-after.log。这是 MANA 局部读路径改善，不是原生帧延迟或与 Mayoi 的完整性能对照。

针对性回归已通过：已有 SCM/设置/审阅控件约 60 秒，新的宽度/字号/明确布局与并发隔离测试通过。960×800 截图验证旧/新内容均在可见区域，窗口变为 2400 宽时自动左右，增大字号后自动行内；明确选择继续有效。

完整回归仍在运行时，Windows 原生 smoke 全项通过（build/0.16/native-smoke-concurrent.json），保留原来的 3 秒 demo agent 写后运行窗口与所有通过条件；同时覆盖双 Ghostty、通知、前后台自动 diff、保存/撤销、hunk、组回退恢复、主题设置、Markdown/Vim。此一次负载下通过与前述独立基准构成局部改善证据，不代表所有负载已测完。CLI 仅 `codex --version`。

三平台分发构建通过：Windows x64 20,805,739 字节（20.806 MB）、macOS arm64 19,205,101 字节（19.205 MB）、Linux x64 20,442,650 字节（20.443 MB），包含原生库、说明和许可证，仍低于 21 MB。后两项为交叉构建。macOS/Linux GUI/IME 和外部 SSH 实机边界仍保留，不以交叉构建替代。

最终完整 `go test ./... -count=1 -timeout=10m` 和 `go vet ./...` 通过，cmd/mana 约 180 秒、sourcecontrol 约 167 秒、旧 workspace 回归约 346 秒；日志在 build/0.16/full-tests.log。包含现有系统 OpenSSH、hunk 与组回退，以及新增的并发读/回退隔离和布局回归。

提交 6d41ee5111d33b3e50b53d91e787b93ad8945bb4 的 GitHub Actions run 39020029525 已全部成功，覆盖 Windows、macOS、Linux 测试、vet、构建及体积门槛；仍不替代 GUI/IME 实机。
