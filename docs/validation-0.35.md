# 0.35 紧凑项目栏与界面收敛

日期：2026-10-18。固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`。来源 projects.go / projects_test.go、view.go iconButton 和 icons.go，原 MIT 与图标 ISC/Feather MIT 通知见 UPSTREAM.md、THIRD_PARTY_NOTICES.md 和 licenses。

Compact Project Tabs 将原 290px 导航收敛为 48px 项目/会话栏，＋ 可展开创建会话；项目与会话保持一窗口，数字表示后台提醒，白点表示脏缓冲。新配置默认紧凑，旧偏好保持，可在设置/命令切换。实际拖放测试验证重排后活动项目和脏正文不变。

manaProjectOrder 只保存目录顺序，恢复保存项限 64 个，并保留原 Sessions/Review/Columns/TerminalPanel。新恢复目录先作为元数据，首次选择或本地自动恢复经既有异步 resolveFolder 验证；相对路径、重复、NUL 和 Git 元数据拒绝，符号链接仍由目录校验处理。远程标签不自动连接，显式 --repo 和既有会话选择优先。损坏 state.json 拒绝覆盖并撤回排序。跨窗口合并、自定义项目图标仍继续迁移。

文件工具栏显示项目短名，完整目录在提示里；七个小图标复用上游代码，保留可访问标签和原操作/快捷键。运行中 agent 隐藏已经禁用的启动控件，Configure/Expand 仍可用。补原普通仓库最大化未释放编辑区、关闭最后一个最大化 shell 后空白/焦点丢失、栏内 agent Expand 隐藏 VT，以及键设置中可关闭背景终端的问题。移动/展开仍保留同一 VT/generation、会话隔离和脏缓冲。

实际 Ghostty VT/内存连接测试覆盖 Expand/Dock 和逐字输入，真实 shell 测试覆盖关闭后的兄弟进程/焦点；项目测试覆盖 Unicode 首字母、切换、后台提醒、排序/坏状态、状态兼容。截图使用真实隔离 Git worktree 与原生 UI/Ghostty VT、内存连接，不代表调用了模型。完整应用回归、原生 smoke、分发和帧成本最终结果待补。

图标许可证来自官方 Lucide `e715245d62667c800e7f54c94b1b023692e900a3:LICENSE`，完整 ISC 与 Feather MIT 文本和 SHA-256 已记录并接入每平台打包；未导入 Mayoi 品牌或应用插画。

首个 b2479cf193e22961013369f34df2c0847bd7152dbd191383cc317039b1824ccd 快照完整应用回归 PASS。随后 0.34 CI run 39103196317 显示 Linux 成功、macOS 终端 Ctrl 反引号超时、Windows shell 布局测试临时目录仍被占用。Mac 缺少 view.terminal 的 Ctrl 例外已补；Windows 追到原 MyGo deferred PTY 在 Close/启动竞争中提前 Done，已改为清空输出、沿用两秒 hangup/kill、等待真实退出再 Done。新增确定性后台自启动测试，无模型请求，重复三轮 PASS（7.127 秒）。MANA 关闭中终端继续占用目录写保护，真实退出后才解除；含源索引和父目录。扩大终端/布局/关闭测试各三轮 PASS（33.335 秒）。最终快照、构建与 smoke 仍待完成。

最终冻结测试二进制 SHA-256：839a58d9333ddf961370e4deac8e982ec74ef7c6d672601bf5758c44d47d3a38。补丁后的 MyGo terminal 整包测试 PASS（2.921 秒），跨平台键策略/关闭保护/布局/面板各三轮 PASS（19.327 秒），应用与 terminal 的 tagged vet PASS；最终冻结完整应用回归全部 PASS（build/0.35/app-tests-final.log）。原生 smoke 将验证实际后台项目 shell 响铃与定位，并保留全部旧闭环。最终完整分发：Windows x64 19,626,147 字节、macOS arm64 18,108,869、Linux x64 19,298,898，均含新许可证；后两项为交叉构建。

最终 Windows 原生 smoke 全项 PASS（build/0.35/native-smoke-console.json），新增 project_rail_background_attention 为 true。另一个项目的真实控制台进程在前台仍为原项目时发出 BEL/OSC，Next attention 定位同一终端并清除其提醒；原全部闭环继续通过。此前三次通知试验报告保留：交互 Console BEL 未到达，以及 GUI-subsystem 辅助程序无控制台 stdout；最终复用 demo.go 已有 Windows 控制台脚本，notify-only 分支不写文件。macOS/Linux 使用同一受限演示程序分支；没有模型请求。

通过完整应用回归的 839a58d9 之后仅增加/调整演示程序 notify-only 与 smoke 激励，正常产品控制器保持一致；相关测试/应用 vet 再次通过。最终同源冻结测试二进制 9aecc34c86e3ee7eb4979c497eff82451ef0ffca06e5fed3b8e024c8c026af8c，原生截图测试 PASS 并已查看。最终分发含完整许可：Windows x64 19,629,731 字节（19.630 MB）、macOS arm64 18,108,981（18.109 MB）、Linux x64 19,302,994（19.303 MB），后两项仍是交叉构建。帧基准正在顺序测量。

平衡顺序为 0.34 展开 / 0.35 展开 / 0.35 紧凑 / 0.35 紧凑 / 0.35 展开 / 0.34 展开，同机同 Go 1.27.2、1200×760、固定 Mayoi editor.go×60、每项一秒，无并行重负载。Idle：0.34 0.569/0.595 ms，0.35 展开 0.561/0.558，紧凑 0.557/0.542；Scroll：0.34 2.435/2.274 ms，0.35 展开 2.261/2.299，紧凑 2.231/2.150。均值紧凑约低 5.5% / 7.0%，展开约低 3.9% / 3.2%。紧凑模式改变可见文本宽度/内容，Scroll 分配 2600/2856 次高于原展开的 2404/2391 次，不能当作等视口编辑内核或完整 Mayoi 性能对齐证明。完整原始样本在 build/0.35/frames-*.log。
