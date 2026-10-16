# Mayoi 实现分析

分析日期为 2026 年 10 月 16 日，源码基线为 [119343b4458453c0a52f9bce8238fc5903cd9eff](https://github.com/sorrycc/Mayoi/tree/119343b4458453c0a52f9bce8238fc5903cd9eff)。结论来自文档和选定模块的静态阅读，运行体验与性能仍需实机验证。

## 与需求的匹配程度

| 需求 | Mayoi 的实现 | 对 MANA Code 的启示 |
| --- | --- | --- |
| 所有改动集中审阅 | 一个 diff tab 聚合文件，支持行内与左右对照、折叠上下文和词级着色 | 默认工作区可直接围绕 Changes 组织 |
| 行旁 stage 和 revert | gutter 与 diff hunk 操作，区分暂存区与工作区 | 必须明确操作基线和范围；hunk 操作不等于任意单行操作 |
| Ghostty 终端 | MyGo terminal 插件封装 libghostty-vt，终端可在面板与列 tab 间移动 | 模拟器、PTY、渲染、剪贴板是不同层次 |
| 截图粘贴 | 底层插件支持图片剪贴板协商和 bracketed paste；远程粘贴另有上传流程 | 必须针对实际 agent 版本、操作系统和远程路径验收 |
| 单窗口多仓库 | project rail，每个项目保存自己的布局和终端 | 项目切换不能打断后台会话 |
| 后台提醒 | OnBell 和 OnNotify 更新项目提醒，支持 OSC 通知 | Bell 表示需要注意，不能直接等同于任务完成 |
| 快速打开与搜索 | fuzzy 文件索引、后台搜索、取消旧结果、文件监听 | 可复用设计思路，避免旧项目结果污染当前项目 |
| Markdown 与 Vim | Goldmark 预览，自行实现 Vim 常用模式与命令 | 必须给出支持边界，不能宣传为完整 Vim |
| Remote SSH | 系统 ssh、ControlMaster、远程命令与 VFS | 文档明确 Windows 尚不支持，不能照搬为双平台方案 |
| 主题 | Claude、Qoder、Matrix 等主题 | Matrix 代码雨位于欢迎页背景；MANA 应建立自己的默认主题 |

依据：[README](https://github.com/sorrycc/Mayoi/blob/119343b4458453c0a52f9bce8238fc5903cd9eff/README.md)、[功能文档](https://github.com/sorrycc/Mayoi/blob/119343b4458453c0a52f9bce8238fc5903cd9eff/docs/FEATURES.md)、[终端集成](https://github.com/sorrycc/Mayoi/blob/119343b4458453c0a52f9bce8238fc5903cd9eff/cmd/mayoi/panel.go)。

## 技术结构

Mayoi 采用 Go，MyGo 绘制原生 GPU 界面，Chroma 做语法高亮，Goldmark 解析 Markdown，fsnotify 监听文件。Git 通过命令行执行。项目自己的 UI 与交互大多位于 cmd/mayoi 的 main 包，Git、远程访问、索引、快捷键和设置等能力拆入 internal 包。架构文档开头提到的三个 internal 包已经落后于当前源码树。

文档模型和视图分离：同一文件共享文本与撤销记录，不同视图各自保留滚动位置和选区。Diff 只绘制可见行，文件按需读取，异步工作避免阻塞 UI。这些设计值得借鉴。

Git 的关键是 HEAD、index、working tree 三种状态。Mayoi 暂存 hunk 时重新读取 index 和工作文本，计算匹配的变更，使用 hash-object 和 update-index 更新暂存内容。MANA 还应围绕持续写文件的 agent 建立明确的版本检查、操作串行化与恢复记录。

Mayoi 已经实现 review 评论、引用代码、评论位置跟随及发送到最近使用的终端。MANA 的差异应进一步落实到任务归属、明确的发送目标、审阅快照与变更后的重新审阅，而不是只添加评论按钮。

依据：[依赖清单](https://github.com/sorrycc/Mayoi/blob/119343b4458453c0a52f9bce8238fc5903cd9eff/go.mod)、[架构文档](https://github.com/sorrycc/Mayoi/blob/119343b4458453c0a52f9bce8238fc5903cd9eff/docs/ARCHITECTURE.md)、[hunk 操作](https://github.com/sorrycc/Mayoi/blob/119343b4458453c0a52f9bce8238fc5903cd9eff/cmd/mayoi/diffhunks.go)、[review 实现](https://github.com/sorrycc/Mayoi/blob/119343b4458453c0a52f9bce8238fc5903cd9eff/cmd/mayoi/review.go)。

## 双平台风险

Mayoi 的 go.mod 将 MyGo 替换为作者自己的 fork。选择相同路线意味着需要跟踪该 fork 与上游的兼容性、修复归属和发布资源。

MyGo 的 Windows PTY 使用 ConPTY，证明源码中已有 Windows 接入路径；这不能替代兼容性验证。Mayoi 有尚未关闭的 [Windows 终端弹窗报告](https://github.com/sorrycc/Mayoi/issues/19)，以及 [Git 视图分栏崩溃报告](https://github.com/sorrycc/Mayoi/issues/20)。这些是用户报告，未在本次分析中复现，不能当作所有设备必现的问题。

Ghostty 的 libghostty-vt 提供终端解析与状态管理，官方头文件仍标注 API 未稳定。使用它仍需处理平台 PTY、文字绘制、输入法、DPI、剪贴板和资源打包。MyGo 插件通过动态库加载实现，开发态可能下载原生库，打包态要求携带原生库，因此评估体积必须统计完整分发包。

README 声称打包应用约 18 MB，架构文档给出 M 系列 Mac 上的性能数据。这些数据是参考项目自述，不是 MANA 的体积和性能承诺，也不能直接推及 Windows。

依据：[MyGo Windows PTY](https://github.com/sorrycc/mygo/blob/f58e5a0d8ba9/plugins/terminal/internal/pty/pty_windows.go)、[原生库加载](https://github.com/sorrycc/mygo/blob/f58e5a0d8ba9/plugins/terminal/internal/library/library.go)、[剪贴板实现](https://github.com/sorrycc/mygo/blob/f58e5a0d8ba9/plugins/terminal/paste.go)、[Ghostty API](https://github.com/ghostty-org/ghostty/blob/main/include/ghostty/vt.h)。

## 参考方式

第一期已确定以 Mayoi 为功能与实现基线，优先复用其应用代码和已有测试，避免从零实现相同能力。每次导入记录来源、准确版本、原始路径与修改，保留上游版权和 MIT 许可。MANA 原创部分同样采用 MIT；具体记录见 [UPSTREAM.md](../UPSTREAM.md)。

可见区域渲染、异步结果作废、共享文档、多项目生命周期和 Git 三态语义均优先沿用已验证实现。MANA 的额外投入集中在跨平台补齐、会话归属、注意力提醒和可恢复的整组回退。
