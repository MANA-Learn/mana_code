# MANA Code

面向 agent 编程的轻量原生代码编辑器。将代码审阅、文件查阅、终端和多项目提醒组织在一个窗口里。当前为 Windows 邀请制 Beta 候选，准确版本见 BUILD-INFO.json。

## 启动

本包为未签名便携候选，生产自动更新关闭；本轮候选只在本地准备，分发方式与签名身份另行确定。主页已有历史版本下载不代表本候选已上线。校验散列不等于发布者身份认证。

手动更换测试包时，先保存文件并正常退出所有MANA窗口，将新完整包解压到新目录后启动。不要删除原状态目录、隔离会话工作树或恢复记录；这些数据与程序分发目录分别保存。故障时保留旧程序目录和原状态，以便检查和回退。

请保留整个分发目录。Windows 打开 `MANA.exe`；macOS/Linux 的程序名为 `mana`。Ghostty 原生库、资源和许可目录应与程序一起保留。

可从命令行打开仓库或定位文件：

```powershell
# Windows PowerShell
.\MANA.exe --repo "D:\Projects\my-project"
.\MANA.exe --goto "D:\Projects\my-project\main.go:12:3"
```

```sh
# macOS / Linux
./mana --repo /path/to/my-project
./mana --goto /path/to/my-project/main.go:12:3
```

Windows与Intel Mac此前构建已有实机原生验证；新包的验证范围以该次发布记录为准。Apple Silicon/Linux目前缺实机证据，不把交叉构建当作运行验证。

## 第一次使用

1. 从菜单打开文件夹，或在欢迎页选择 **Create demo**，建立两个隔离会话的演示仓库。
2. 在 **Files** 打开文件。演示仓库包含 `README.md`，可用于体验 Markdown 预览。
3. 在 **Sessions** 选择会话并配置 agent 命令，再选择 **Launch agent**。Claude Code、Codex 等 CLI 需要先自行安装、配置。
4. 在 Changes 中查看改动；后台会话持续更新 diff，终端响铃或发送通知时，对应项目/会话会亮起。

查看或切换终端不会清除提醒。**Next attention** 循环访问待处理的 agent 和 shell；编辑区终端在原列显示。确认后，点击终端工具栏的勾选图标（提示为 **Mark terminal handled**），或从命令面板运行 **Mark Terminal Handled**。会话卡片的 **Mark handled** 清除该会话及其所属 shell 的提醒。

## 常用操作

| 操作 | 快捷键或入口 |
| --- | --- |
| 快速打开 | Ctrl/⌘ P |
| 命令面板 | Ctrl/⌘ Shift P |
| 全局搜索 / 替换 | Ctrl/⌘ Shift F / H |
| 保存 | Ctrl/⌘ S |
| 设置 | Ctrl/⌘ , |
| 打开远程目录 | 命令面板的 Connect to Host / Open Remote Folder |

diff 支持行内、左右对照和 hunk 操作。源目录 SCM 的恢复记录、会话的整组回退及其撤销分别保留；写入前按界面提示保存缓冲、停止相关 agent，并检查操作范围。出现外部修改、Git 锁、连接中断或版本变化时，先刷新并处理提示。

界面支持英语、日语、简体/繁体中文及西班牙语，在 View → Language 或设置中切换。设置可切换多款主题（含 Matrix 代码雨），调整字体、换行、Vim 和自动保存；修改会保留已运行终端。终端可放在底部或编辑区标签中。Remote SSH 使用系统 OpenSSH 及已配置的主机。

## 数据与当前边界

默认会话和偏好位于系统用户配置目录下的 `MANA Code/prototype`。`--state <目录>` 可选择独立状态目录。这里包含会话、工作树和恢复数据，请在清理前备份。

当前仍有平台验证、性能差距和正式发布准备。约20 MB是完整安装目录的优化目标，当前上限30 MB，包含原生库、资源与许可；具体体积以该次完整分发清单为准，不能用主程序大小代替。真实符号链接的部分测试受当前Windows权限限制。整组会话检查点仅支持普通文件，16MiB/文件、64MiB合计；子模块、链接及冲突index不支持完整整组恢复，会明确拒绝，不承诺下一版本扩展。

## 开源致谢与许可

MANA Code 独立维护，并参考、复用开源组件的部分实现与测试。感谢 Mayoi（部分编辑、搜索、审阅、预览与 Vim 实现及测试，MIT，chencheng/sorrycc 及贡献者）、MyGo（原生 UI）和 Ghostty（终端 VT）等项目。具体固定提交与适配见随包来源记录，不将复用部分表述为全部原创。

完整许可随包位于 `LICENSE.txt`、`THIRD_PARTY_NOTICES.md` 和 `licenses/`；复用说明见随包 `UPSTREAM.md`。本地开发阶段的完整功能对照、验收历史和测试边界保留在源码仓库的 `docs/` 中。

源码仓库：[MANA-Learn/mana_code](https://github.com/MANA-Learn/mana_code)。本地未发布的改动与远端版本可能不同。
