# 0.38 Commit & Push 验证

固定 Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff，来源路径和修改见 UPSTREAM.md。复用 commit(push) 的组合动作与 stage-all 选择，以及既有 MANA 提交预览、索引事务、恢复记录和 Push。没有更换会话存储格式或放宽原文件/Git/进程保护。

定向回归通过：实际 Commit & Push 按钮及命令、首次 tracking、自定义 fetch destination、切换项目前的仓库绑定、新草稿保持、stage-all 确认/取消、目录外暂存确认/取消、commit hook 失败不继续、receive hook 拒绝后保留本地提交、detached 在 stage 前拒绝且保持 index、公开 amend 非 fast-forward 拒绝、不做 force。pre-push hook 人为移动本地分支，远端仍只收到固定的原提交；早于推送的 HEAD 变化明确拒绝。

CommitOutcome 的 HEAD/branch 与完成的持久恢复记录一致，返回时 index.lock 已释放；既有 Commit API 保持。完整 Git 包测试 PASS（61.397 秒），sourcecontrol 包 PASS（169.286 秒）；新增 outcome/禁止 force 等定向回归再次通过。之后测试 fixture 固定自己的签名和 hooks 路径，最终完整 Git 包重跑 PASS（55.819 秒）。产品 Git hooks/签名逻辑保持。

960×800 窄窗口的组合动作及既有 Commit/Amend/Undo/stage-all UI 回归 PASS（32.413 秒）。冻结完整应用测试二进制 SHA-256 30d4165f31ad33c783d161ee32af97699347070e45f4a83595f8108c6ec93463 完整回归 PASS（build/0.38/app-tests.log），tagged go vet ./... PASS。

完整分发含原生库、资源、说明和许可：Windows x64 19,741,049 字节（19.741 MB）、macOS arm64 18,211,675（18.212 MB）、Linux x64 19,411,240（19.411 MB），均低于 21,000,000 字节迁移上限。Mac/Linux 为交叉构建；主机 CI 和物理 GUI/IME 验证继续分别记录，不因本批单项工作完成而声明完整 Mayoi 功能或性能已对齐。

Windows 原生 smoke 全项 PASS（build/0.38/native-smoke.json），新增 commit_push_bound_repository 为 true。在独立临时工作区初始化 main 和本地 bare remote，通过实际 SCM 读取、命令、提交恢复及固定 OID 推送链完成首次提交，检查远端 main 与本地 HEAD 一致、草稿/操作状态结束。原终端、通知、关闭项目、全局替换/自动 diff、hunk、回滚/undo 等闭环继续通过。源和 bare fixture 使用自有 hooks，关闭测试签名；CLI 仅 codex --version，无付费模型。

本次本机执行通道一度延迟，连只读探针也没有输出；保留原测试句柄，未重复启动。通道恢复后，同一调用返回成功。该通道等待不作为程序启动或运行性能样本。
