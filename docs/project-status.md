# MANA Code 项目进展

截至 2026-12-03，官网已开放 **1.0.0 Beta 1** 的 Windows x64 EXE、Intel Mac ZIP 和 Apple Silicon ZIP。两个 Mac 包已签名并通过 Apple 公证；Windows 安装、启动、卸载及 Apple Silicon 最终包均已获实机确认。Linux x64 提供[自行构建说明](https://code.manatech.ai/?lang=zh#linux-build)。[Beta 1 发布说明](releases/1.0.0-beta.1.md) · [Beta 2 路线图](../ROADMAP.md)

## 2026-11-30 历史快照

更新：2026-11-30。当前固定源码版本：**1.0.0 Alpha 1**（`v1.0.0-alpha.1`，Pre-release）；[发布说明](releases/1.0.0-alpha.1.md) · [路线图](../ROADMAP.md)。本页面向首次接触项目的用户与贡献者；精确来源见 [UPSTREAM](../UPSTREAM.md)，历史运行证据见各专项记录。本轮已完成源码优先的开发者预览：[GitHub仓库](https://github.com/MANA-Learn/mana_code)现为Public，英文／中文README与构建说明已推送，官网三语源码入口已上线。预编译安装包仍在平台验收后提供，不将源码公开称为四目标桌面公测完成。准确发布与在线验证见[源码首发记录](source-release-20261130.md)。

## 已有产品能力

- 受管 Agent 会话使用独立 Git worktree，具备自动 diff、提醒归属、多项目／多窗口及布局恢复。
- 编辑、搜索替换、基础 Vim、Markdown／图片／SVG 预览、原生 Ghostty VT、SCM／hunk 和 POSIX SSH 工作流已有实现。
- 回退前检查缓冲、文件身份、HEAD/index，保留源目录、兄弟会话及有界撤销保护；旧会话格式不因平台打包而替换。
- 五语主要界面、明暗／系统外观；模型 CLI 独立安装和登录，演示无需模型账号或付费请求。

## 本次收敛的开发进展

| 阶段 | 结果 | 边界／证据 |
| --- | --- | --- |
| Windows 开发基线与历史 Beta | 已有真实设备、更新往返、恢复和有界资源观察；官网保留历史0.42下载 | 不作为当前0.43新源码的Windows验收；[历史Beta](beta/README.md) |
| Intel Mac 主开发交接 | 还原源码和保护快照，完成原生验证 | [交接](macos-handoff-20261026.md)、[开发记录](macos-development-20261026.md) |
| SCM／启动工作 | 精确分配合成数组、减少固定词典初始化开销；相关语义／保护回归通过 | 局部测量不代表整体启动达标或全面超越Mayoi；无收益候选未采用 |
| Mac alpha | Intel完整.app、独立macos-alpha状态、完整回归与恢复验证 | [alpha验证](macos-alpha-validation-20261108.md)；不代替M芯片验收 |
| 四目标beta构建 | Windows x64、Mac Intel、Mac arm64、Linux x64；独立public-beta profile，完整包、库与许可校验 | 当前0.43.0-beta.1候选03，尚未公开；[使用说明](public-beta-guide.md) |
| Linux运行修复 | GTK菜单替换延后至绘制结束；Pango默认字体保持前景色，保留LCD与彩色emoji | 保留原版崩溃／显示失败与对照；[Linux验证](linux-beta-validation-20261130.md) |
| 官网 | 三语源码入口、使用流程和Linux实拍已上线，专用域名HTTPS生效 | 新下载入口保持关闭；[网站源码](../website/manacode/) |

## 最新候选和验证

四套完整候选来自相同产品输入指纹 `db33a575a5d0ffff2330f243ee894aee003eee6caffa51b7945502246f1b09d3`。这标识已打包的代码／测试／打包输入，不是Git提交号；后续文档整理不把旧构件改称新提交构建。

| 目标 | 完整应用字节数 | 已有证据 | 尚待 |
| --- | ---: | --- | --- |
| Windows x64 | 25,215,620 | ZIP／PE／固定DLL／许可与归档校验；NSIS安装器编译成功、零警告 | 最新实机、安装／卸载与系统集成 |
| Mac Intel x64 | 24,942,738 | macOS15.8.3原生smoke、默认状态隔离、4次恢复（2次LaunchServices） | 当前包物理输入、持续使用、签名／公证 |
| Mac arm64 | 23,008,076 | 完整.app ZIP、主程序／原生库架构及散列校验 | M芯片原生运行、物理交互、签名／公证 |
| Linux x64 | 24,661,337 | Ubuntu24.04.5／Xfce X11虚拟桌面，实际tar原生smoke、状态隔离、4次恢复和画面复核 | 裸机／Wayland／物理输入与硬件GPU范围、持续使用 |

Intel候选02全量763 PASS／16 SKIP／0 FAIL，vet、SDK terminal及review/localization race通过。候选03主程序与02逐字相同，重新验收实际03 ZIP的原生场景；记录明确未把该次写成重新全量。

Linux最终候选03全量763 PASS／16 SKIP／0 FAIL，root／SDK vet、SDK Linux/text七项顶层测试、SDK terminal及定向race通过，完整事件集合和输入保持均核对。条件SKIP不计为平台通过。源码曾独立还原、逐文件核对；原始包／状态／日志保留在忽略目录，未作为公开源码提交。

全部完整应用低于30MB，约20MB仍是优化目标。上述不是生产发布者签名、所有平台验收、多日稳定性或全场景性能达标。详细失败与结论见[公测执行记录](public-beta-progress-20261130.md)。

## 开源整理与下一步

本次整理英文README与中文入口、贡献／安全报告说明、当前进度和开发入口，集中收录交接后源码、测试、许可与网站源码。49个现有可达提交的2777个blob及当前文本做已知凭据模式检查，未命中私钥、GitHub／服务商token、AWS访问键或带密码HTTP地址；部署主机信息从新入库的网站说明移除。该检查不等于完整安全审计或已核对远端Actions历史。

工具链、缓存、构件、.mana状态、凭据、原始日志和本地诊断材料不进入提交；旧包与会话／恢复证据保留，未运行git clean或重写历史。Git工作区整洁不要求删除这些受忽略保护的本地目录。

后续按以下顺序推进：

1. 源码公开、固定 Alpha 1 发布资料、README／构建说明与官网专用域名已完成；后续继续维护公开问题和贡献入口。Actions继续仅手动，不因发布自动运行。
2. 用现有Windows和M芯片Mac按[快速测试](public-beta-quick-test.md)完成设备验收，特别是Windows安装／卸载与Mac原生arm64。
3. 落实Mac发布身份／公证及最终分发策略，按签名后的真实字节重新验收；[首次分发步骤](macos-first-distribution.md)。
4. 继续物理输入、持续使用、CLI并发观察、启动／SCM与资源问题；保留现有失败及范围，不通过删保护或强制GC改善数字。
5. 完成最终公开包、三语官网资料／反馈入口、公开下载校验后发布统一Beta。源码开放不需要等待所有未来功能完成。

[当前待办](remaining-work.md) · [开发指南](development.md) · [发布门槛](release-readiness.md)
