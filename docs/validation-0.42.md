# 0.42 Open Changes 验证

固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff，改编 diffview.go 导航与 git_test.go 的 30 文件定位场景。来源/本地修改见 UPSTREAM.md，保留 MIT；会话、缓冲和恢复格式不变。

定向 PASS：原生控件左右/行内选行返回，保留脏缓冲、磁盘和原 index；文件无已保存改动提示；旧侧删除行/文件边界/已删除文件；异步版本等待、跨工作区/路径保护。30 文件上游场景首次复现周期 SCM 刷新使长读过期（20 秒用例等待失败），修复后全部导航用例 PASS（23.937 秒），vet PASS。重复同选择不再废弃在途读，新选择及发布时 HEAD 变化仍使结果失效；保留后续周期刷新。

连续 Open Changes 宏实际 UI PASS（7.175 秒），等待 Git 读取、模型构建和目标 reveal。真实系统 OpenSSH 文件/搜索/缓冲暂存/保存/恢复/重连测试加入文件→diff→原文件往返，PASS（63.084 秒），vet PASS。初次测试有未使用导入编译失败，修正后才记录通过；筛选遗漏的宏用例已独立执行。

0.41 CI run 39124540248 三平台两次均在零步骤执行前失败，日志不存在；未视为代码验证通过。用户截图确认 GitHub 因近期付款失败或 spending limit 拒绝启动，需账户持有人在 Billing & plans 处理后补跑；开发和本地验证继续。0.40 及以前已记录的成功 CI 保留，不替代当前版本。

首批相关回归冻结测试程序 SHA-256 4BB91CB7AEE46098AA128CC64667370DEF3DD4E6C20C1B47D68CAA56C754FB76，navigation-regression.log 全部 PASS；包含本批定位/宏、既有 SCM 控件/提交/撤销/index/hunk/Continue/Abort/脏缓冲/目录保护、旧 diff 过期与会话实时 diff，以及实际 OpenSSH（58.64 秒）。tagged go vet ./... PASS。该次是相关应用回归，0.41 的完整应用和 sourcecontrol 包全量记录单独保留。

最终复核修正 Open All Changes 直接改 choice 绕过在途选择失效的边界，新增 TestSCMOpenAllSupersedesInflightFileSelection；导航和 SCM 相关测试再次 PASS（34.190 秒），vet PASS。随后最终冻结测试程序 SHA-256 0BE4958927F44EB275CF809D2CB11D5DA7F949471B488A9F7611F05012354858，navigation-final.log 全部 PASS：全部新导航/宏/选择保护、SCM 只读/脏缓冲、会话实时 diff，以及实际 OpenSSH（56.86 秒）。

最终三平台完整分发（程序、Ghostty、资源、说明及许可证）：Windows x64 19,892,556 字节（19.893 MB），macOS arm64 18,350,638（18.351 MB），Linux x64 19,558,139（19.558 MB）。Windows release SHA-256 ED1CB6D95D012A180011D882946EDF586582A3B1B1E617E6C7ACE1C2AE9F0E43。Mac/Linux 是交叉构建，当前 CI 受上述计费问题阻塞。

最终 Windows release 原生 smoke 全项 PASS（build/0.42/native-smoke-final.json，21:03:29–21:04:27 JST），独占运行，包含双 Ghostty、真实 bell/OSC/后台注意力、编辑/替换自动 diff、hunk/回滚/恢复、源目录隔离、Commit & Push 绑定仓库及既有预览/Vim/主题设置。CLI 仅 codex --version，无付费模型。首版构建的 smoke（20:59:39–21:00:38）也通过，但最终以重新构建后的 final 记录为准。

全量未保存缓冲 diff、近视口懒读、独立 diff 标签、完整 Git 元数据监听、性能对照及各平台物理 GUI/IME 仍未达到完整基线，继续推进。

清单复核纠正 Zoom 三项的陈旧“待迁移”标记：commands.go 已有命令/默认键和 zoomFont，文本经 PersistPrefs 限制 9–28 并重置 13；图片/SVG 调用既有 View.Zoom。对应 images_test.go/svg_test.go 的真实命令、自定义键及宏回归已包含于 0.41 最终完整应用 PASS，本批无重复实现或新导入。
