# Intel Mac 原生验证

2026-10-22 Mac人工交互补验：用户明确确认两组通过：①正常.app中演示README的中文输入法组合/选词/取消、保存与撤销；②顶部菜单以及⌘P、⌘S、⌘⇧P作用于当前窗口。未安装Claude Code，截图附件粘贴未测；不要求为本次检查安装CLI。仅按这两组确认记录，不扩展为全部系统输入/剪贴板或所有菜单动作验证。

2026-10-22 Intel Mac实际自更新/重启通过：用户返回完整 Native macOS signed update/relaunch PASS。报告目录 `/private/var/folders/v9/djcvb6692pq81ndbdyzfvlt80000gn/T/mana-mac-update-25243540`；PID12270→12429，版本0.42.1，feed与归档下载各1次，passed=true。原生更新窗口、脏缓冲阻止退出、取消保留、保存后重启、状态锁释放均为true；驱动确认文档/会话恢复及源/兄弟快照保持，工具确认完整分发逐文件核对及独立进程组清空。依据用户实机输出，不是交叉编译推断。此前“Mac实际更新待验”由本结果补充；不扩大为Apple签名公证、公开更新服务、物理点击或全部Mayoi性能通过。

2026-10-22 用户 Intel Mac 实机补验：完整包 `MANA-Code-Intel-Mac-20261021-220603-SCM-Startup` 的40项文件校验全部OK，`bash ./test-macos.sh` 返回 Native macOS smoke PASS，报告目录 `/var/folders/v9/djcvb6692pq81ndbdyzfvlt80000gn/T//mana-code-smoke.Sbkf7P`。双Ghostty、真实bell/notify、后台提醒、自动diff、hunk/撤销、源目录/兄弟会话保护、多窗口与恢复等报告项通过；随后 `open "./MANA Code.app"` 启动成功，用户初步检查功能可用。A/B diff单次观察均736ms，不作性能结论。未单独返回本轮environment.txt，未逐项确认菜单、中文IME或截图粘贴；Mac实际自更新/重启、签名公证、Apple Silicon和Linux实机仍未验证。此记录补充此前新bundle待验状态，不改写历史构建/测试日志或已测试ZIP。

本地生成包：`MANA-Code-Intel-Mac-20261021-220603-SCM-Startup.zip`（build/macos-intel-validation-20261021-220603），10,532,052B，ZIP SHA256 `8B5A992077F7A775E79F5C9D0538135B5649C8B06231BC12C1042ED1F7912B99`。40个文件的解压后SHA及Unix权限已在打包后逐项核对；Intel主程序SHA256 `6D3F0D6C096E3A71891F1BF9D07CEB424746A1F46821D1A9E992666A44C7127B`。这些散列为本地打包记录；用户返回同名包全部文件校验OK，未另外提供Mac上的environment.txt，不宣称独立读取了Mac磁盘。

此前`darwin-amd64`裸程序修复包已在用户 Intel Mac（macOS 15.7.9）完成原生自动 smoke，结果 **PASS**。这是用户实机返回的报告，不是由交叉构建推断；系统菜单、输入法和剪贴板仍需手动检查。Apple Silicon 尚未实机验证。

## 测试包

新完整目录包含`MANA Code.app`、来源/验证说明、`test-macos.sh`与`SHA256SUMS`；主程序在Contents/MacOS，终端库和许可证在Contents/Resources。脚本也兼容此前`mana`、`libghostty-vt.dylib`与`licenses/`的平铺目录。保留整个目录，在 Mac 解压后从 Terminal 进入该目录：

```sh
bash ./test-macos.sh .
```

脚本核对当前 CPU、Mach-O 架构和完整目录指纹，自动选择平铺或.app布局，并在environment.txt记录布局及程序/库散列；赋予本包主程序执行权限，然后在新的系统临时目录启动原生 smoke。ZIP另保留POSIX执行位，并在Windows打包后重新读取验证全部文件内容和模式。需要系统 Git，无需安装 Go 或 agent CLI。已有 CLI 只会被探测 `--version`，不会自动发起模型请求。测试构建尚未公证；如启动失败，保留系统提示和脚本输出。

程序会暂时打开窗口，建立独立演示仓库、会话和两条真实 VT，验证通知、自动 diff、hunk/撤销、源目录保护和多窗口等共同路径；最长等待四分钟。报告和测试状态保留在脚本打印的目录中，原有 MANA 状态与真实项目不参与测试。

## 报告

修复包复测通过：用户返回完整报告，临时目录 `/var/folders/v9/djcvb6692pq81ndbdyzfvlt80000gn/T//mana-code-smoke.b4b4nw`，`passed=true`、`ghostty_terminals=2`，脚本最终输出 `Native macOS smoke PASS`。bell/notify、提醒显式处理、运行中/后台自动 diff、hunk stage/unstage/revert/undo、源目录保护、共享编辑历史、Markdown/SVG、Vim、多窗口及跨拥有者提醒均为 true。diff A/B 观察延迟 689/791 ms，仅此次观测，不是跨产品性能结论；`codex --version` 仅版本探测。用户未另附本次 environment.txt 或独立程序散列，按其“新包复测”上下文关联发出的目录修复包，不声称另外核验了 Mac 磁盘上的程序 SHA。保留首次失败记录，不将平台专项人工检查或真实 Remote SSH 外部主机验收记为通过。

2026-10-21 Intel Mac 实测：macOS 15.7.9、Git 2.50.1，程序 SHA256 `2288d5ce6a740e9b026ed0e7fc589c8a29d4263e10bb8232d0037bf14feebbd3`。完整分发校验通过，但 stage 2 报告 `missing real bell/notify events`，两演示进程均退出 1、无 diff；这不是通过结果。IMK 日志不能单独解释子进程退出。已定位演示 cwd 文字比较对 `/var` 与 `/private/var` 等目录别名的误拒绝，改为实际目录身份比较；原托管 worktree / Demo baseline 防护保持。新增失败终端正文供复测定位。该缺陷的本地回归通过不等于已证明此次 Mac 失败根因，须用新包实机验证。

- `native-smoke.json`：程序实际执行的检查；`passed` 和关键字段须为 true。
- `environment.txt`：系统版本、CPU、二进制架构及程序/库 SHA256。
- `stdout.log`、`stderr.log`：启动或运行失败时的诊断。

脚本 exit 0 只表示自动原生检查通过。macOS 专属菜单、真实输入与剪贴板不从 Windows 字段推断；测试目录保留便于复现，完成后可自行清理。

## 手动平台检查

1. 新包正常运行`open "./MANA Code.app"`（旧平铺包为`./mana`）；在标题栏拖动窗口，使用红黄绿按钮，调整大小、分窗/共窗并重启，确认布局恢复。
2. 检查顶部 File/Edit/Selection/View/Go/Git/Window 菜单、Recent、勾选项和快捷键；切换项目后菜单操作应作用于当前项目。
3. 打开演示 `README.md`，用中文输入法组合、选词和取消，再保存/撤销；确认 Vim 开关、⌘P、⌘S 与 ⌘⇧P，编辑区不被输入法或菜单抢走焦点。
4. 在终端粘贴文字与截图。若已配置 Claude Code，可在其输入框使用 ⌘V 确认截图作为附件识别，无需提交模型请求。检查底部面板与编辑区终端移动后进程保持。
5. 运行两个演示 agent 和独立 shell，切换项目观察后台提醒。Next attention 应循环访问待处理目标，查看和切换不清除标记；编辑区终端保持原列。用终端勾选按钮或命令面板的 Mark Terminal Handled 明确处理，其他目标仍亮起。在 Changes 阅读行内/左右 diff，使用 hunk stage/unstage、受保护回退及撤销，检查其他会话保留。
6. 切换 Mayoi、Claude、Qoder 与 Matrix，调整字号、明暗、窗口宽度；检查代码雨、预览、评论卡片、底栏与项目栏的显示和交互。

把自动报告、环境信息与上述项目的实际结果放在一起记录；未执行或无法判断的项目保留为未验证。整个第一期完成与否仍结合 Windows 完整回归、固定 Mayoi 功能清单及性能证据判断。
