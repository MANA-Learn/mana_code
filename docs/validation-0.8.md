# 0.8 主题与设置开发批次

日期：2026-10-17，Windows x64 / Go 1.27.2。完整 Mayoi 对齐仍在持续开发，不在此批请求用户验收。固定来源、许可和路径见 [UPSTREAM.md](../UPSTREAM.md)，缺口见 [120 项命令清单](mayoi-parity.md)。

- 复用上游全部七组明暗调色板与按钮/正文对比度测试；复用设置存储/迁移/监视测试，修正 Windows 夹具路径。保持 MIT 原始声明，无品牌或图片素材导入。
- 新增 1280×860 真实控件测试：点击 Settings/Claude/Light/Word wrap/Apply；未保存缓冲保留、字体和换行持久化、Vim 偏好迁移、自动保存、外部冲突保护。无效设置 JSON 不替换活动设置，加载不覆盖损坏文件，显式保存失败不改变活动偏好。
- Matrix 主题强制深色；欢迎页代码雨在失焦、系统/应用减少动画时停止请求帧。真实 headless 截图位于 images/prototype-0.8-light.png 与 prototype-0.8-matrix.png，检查过布局与换行行号。
- Windows 原生联合 smoke 通过：双 Ghostty 终端运行中切换主题/字体/复制偏好不更换终端实例，之后仍完成 bell/OSC、自动 diff、hunk、整组回退/恢复、Markdown/Vim 和编辑保存/撤销链路。报告位于忽略的 build/0.8/native-smoke.json。CLI 只执行 --version，不发起模型请求。
- 回归延续 Remote SSH 回环、会话隔离、过期预览/外部 index 锁/脏缓冲保护。GitHub Actions 对应本批提交在三平台执行完整 test/vet/build，结果以关联运行记录为准；不能据 CI 代替 macOS/Linux GUI、IME 或外部 SSH 主机实机验收。

Windows 完整开发分发约 20.2 MB，比 20 MB 目标略高；迁移期 CI 硬上限显式设为 21 MB，目标仍是约 20 MB。测量包括程序、Ghostty、资源、说明及许可；没有使用压缩包体积或运行时下载掩盖占用。固定主题色改成等值 RGB 后减少约 27 KB。最终完整功能与性能基线需要继续优化，未在此处宣称已达到。

性能对照开始使用固定 Mayoi 的 editor_bench_test.go 与相同 1200×760 窗口、相同 editor.go 文本重复 60 次的夹具。原始 Windows 测试引用 syscall.Mkfifo 导致基准无法编译；仅在忽略的基线副本中对不运行的 FIFO 测试调用加编译兼容 shim，未改应用或基准算法。初次结果含并发构建负载，只作校准，不用于宣布性能对齐；应在空闲设备顺序重复测量，并与原生启动、CPU、内存和交互数据一起判断。

之后停止并发构建/测试，顺序运行 1s × 3 次的初步测量（AMD Ryzen 7 5800H，Windows x64，Go 1.27.2）：

| BenchmarkIdleFrame | 中位帧构建时间 | 中位分配量 | 中位分配次数 |
| --- | --- | --- | --- |
| 固定 Mayoi | 0.810 ms | 74,979 B/op | 1,188 allocs/op |
| MANA 当前实现 | 0.721 ms | 30,275 B/op | 221 allocs/op |

两者窗口和源文档相同，布局、可见行数和已实现功能不同；这仅证明当前大文件 headless 空闲帧没有明显退化，不代表完整性能或原生交互已经对齐。原始输出在忽略的 build/performance/ 下，后续功能补齐后需用相同夹具复测。
