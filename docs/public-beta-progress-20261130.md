# 公开测试版执行记录

日期：2026-11-30。用户已批准计划并追加 Linux 交付；目标为 `0.43.0-beta.1` 的 Windows amd64、darwin amd64、darwin arm64、Linux amd64。Intel Mac 为当前开发设备；其他目标的构建与设备运行分别登记。所有结果只作用于相应源码指纹和候选，不自动启用生产更新、上传官网或推送 GitHub。

## 当前摘要（候选 03）

- 最新构件索引：本地 `build/public-beta-20261130/CANDIDATES-03.json`，统一源码 `db33a575a5d0ffff2330f243ee894aee003eee6caffa51b7945502246f1b09d3`，交接快照 source-handoff-05。完整应用 Windows 25,215,620 B、Intel 24,942,738 B、M 芯片 23,008,076 B、Linux 24,661,337 B，均低于30 MB。
- Intel 候选 02 全量 763 PASS / 16 SKIP / 0 FAIL、vet/terminal/race 和实际 ZIP 原生检查完成；候选 03 主程序逐字相同，新 ZIP 的原生 smoke、默认状态隔离与四次恢复已通过，全量结果保留02来源，不声称03重新全量。Windows、M 芯片主程序也与02逐字相同，但当前仍待对应设备验收。
- Linux 已在本机独立 Ubuntu 24.04.5 x64 / Xfce X11 虚拟桌面运行；发现并修复菜单绘制期间替换导致的崩溃、默认字体抗锯齿导致的浅色文字。候选03实际包原生 smoke、默认状态与四次恢复通过，最终完整回归 763 PASS / 16 SKIP / 0 FAIL，根 vet、SDK Linux/text七项顶层测试及vet、SDK terminal、review/localization race通过。虚拟机不代替裸机、Wayland或物理输入/GPU验证。
- 当前 Windows Setup 为 installer-inputs-06，编译exit0/零警告、未签名；安装/卸载待 Windows。Mac 无有效 Developer ID，账号步骤见[首次分发](macos-first-distribution.md)；设备快速测试见[接续指南](public-beta-quick-test.md)。
- 官网三语四目标说明、正式候选Linux恢复实拍及15组浏览器检查已完成于本地，新下载保持关闭。未提交、推送、部署或启用生产更新。下面保留旧批次结果与失败，不能拿旧通过覆盖新源码。

## 基线保护

开始修改前，已保存 tracked 工作区与 index 的二进制补丁，以及 37 个未跟踪文件的归档/逐文件散列，位于被忽略的 `build/public-beta-20261130/pre-change/`。HEAD 仍为 `76577d3`；没有重置、暂存、提交或清理旧工作。旧 Intel alpha ZIP/验证与官网文件保留。

## 第一批开发（历史批次，最新结果见下方）

- `release_profile.go` 为显式 beta 渠道增加稳定独立的 `MANA Code/public-beta` 和原生 UI/缓存/日志路径；普通 prototype、macos-alpha 和显式 --state 的既有行为保持，不自动迁移历史数据。实例拥有者仍按选定 state 根获取锁与端点。
- `scripts/build-public-beta.py` 提供四目标入口；复用现有已核对的本地 Mac 构建/许可/指纹/校验逻辑，增加 Windows ZIP 与 Linux tar.gz、固定原生库 PE/ELF 架构验证和 Linux 保留调用者 cwd/参数的启动脚本。
- Mac builder 兼容 alpha/beta 版本，不改变 alpha 默认渠道/状态路径；Mac 验收工具可显式选择 beta，并在临时 HOME 保护旧版和另一预发布渠道的哨兵。
- 新增随包 `docs/public-beta-guide.md`，先覆盖四目标本地候选；不是当前官网可下载声明。源码未导入新的上游实现，沿用既有固定来源/许可。

## 验证与待办

打包工具测试 7 项通过：包括原 Mac 4 项以及 PE/ELF 错架构、现有输出/错渠道拒绝、tar 内容/权限/链接/重复/越界成员拒绝。Go alpha/beta 存储定向测试通过。

四目标候选统一源码指纹为 `2273aa87370cf53226cb138697822f5cb5c661aa9aacdb08329f8dec4cd4a6db`，来源为 HEAD 加当前未提交改动，而非单独 HEAD。完整应用字节数：

| 目标 | 完整应用字节数 | 当前运行证据 |
| --- | ---: | --- |
| Windows amd64 | 25,214,912 | 已生成完整 ZIP，PE/固定 DLL/内容/执行属性读回通过；新源码实机待验 |
| macOS Intel amd64 | 24,942,046 | 当前 Intel / macOS 15.8.3 原生自动验收通过；物理输入/持续使用范围另列 |
| macOS Apple Silicon arm64 | 23,007,384 | 本轮固定 arm64 Ghostty 下载/散列成功，完整 .app ZIP/Mach-O 校验通过；M 芯片实机待验 |
| Linux amd64 | 24,656,533 | 完整 tar.gz、ELF/固定 .so/内容/权限读回通过；图形桌面实机待验 |

包与散列索引为 `build/public-beta-20261130/CANDIDATES.json`、`SHA256SUMS.txt`，构件位于 candidate-01/，无公开发布。Mac alpha.1 与旧官网 Windows 下载保持原样。构建记录的 runtimeVerified=false 保持其含义，实际运行结果在独立验证报告中绑定 archive/source SHA。

### 候选 01 Intel beta 本机自动结果

`validation-intel-01/VALIDATION.json`：同一冻结源码根模块 779 项，763 PASS / 16 SKIP / 0 FAIL，exit 0，串行包队列 `-p 1`；不是将不同批次拼接。根 vet、SDK terminal、review/localization 定向 race 均通过。16 项跳过的准确名称及原因保留于 go-test.jsonl（含 Windows/外部条件等），不能宣称这些条件已满足。

实际 ZIP 解压后原生 smoke、临时 HOME 不传 --state 的 public-beta 与 native-ui 验证通过，旧 prototype、macos-alpha 和旧原生 UI 哨兵保持；双原生窗口/项目标签各连续恢复两次，共四次，其中两次经 LaunchServices 启动。截图已查看：恢复正文含中文/emoji；部分捕获仍是恢复提示帧，不当作首帧/输入就绪计时。默认 smoke 终端截图含本机提示符，留在本地验证目录，不复制为官网素材。

完整队列中的 CLI 参数/工作目录原用例通过，另独立原断言重复 50 次全部通过（cli-repetition.jsonl）；仍未确定旧并发超时根因，没有修改产品 CLI、放宽5秒断言或将重跑当作修复。

### 官网与安装器准备

本地四目标下载准备卡片与中日英安装/数据/升级/功能/限制说明完成，旧11章与旧公开下载保留；所有新下载按钮关闭。Chrome 三语×1440/1024/768/390/320px 共15组、语言记忆、四卡片状态、Linux范围、锚点、无脚本回退、无溢出/脚本错误通过，见 SITE-VALIDATION.json。页面尚未部署，当前版本正式产品截图、下载散列/签名及公开反馈入口在发布前补齐。

Windows 安装器新增参数化模板与准备工具，该历史批次有效候选为 **installer-inputs-04/**：28个 payload 文件逐项核对，生成精确卸载清单和版本化目录/菜单/注册表；非空安装目标拒绝，卸载先检查可执行文件删除是否失败。独立校验错误程序散列、篡改库、额外私有文件拒绝及旧输出保留均通过。旧历史安装器与 QA 脚本保留。

随后按 NSIS 源码 INSTALL 的 POSIX 无交叉工具链流程，在 .tools 内编译3.13本机 makensis，复用同版本官方 Windows stub/插件；未安装系统 MinGW 或修改系统 Python。源码 tar SHA `a8ffe024602d46b6d766f9e1ce30c324ad2a24daeacd3efc2642d436a0c157ac`，Windows工具资料 ZIP SHA `ba63dffc4410ee89193e1cb5a41989991bd77c61068da17e3156d136b7b0b3d8`；SCons固定4.10.0，仅 .tools 使用。首次编译缺 FileDescription 的1条警告保留在03；补标准版本字段后04编译exit0、零警告，完整命令/编译器散列/模板来源见 COMPILED.json。

04 Setup.exe 为10,470,204字节，SHA `afe87d0f41e14b84d4e31d108ead3425e811e831effde230ad41d68f3248fc38`，未签名。它是可交 Windows 验收的实际 EXE，不是已经过安装/卸载验证或已公开下载的包；真实安装体积仍须 Windows 测量。

另从四套主程序实际 Go build info 核对：mana_bundled、CGO_ENABLED=0 与目标OS/CPU正确，x64为GOAMD64=v1，M芯片为GOARM64=v8.0，见 BINARY-BUILD-SETTINGS.json。主程序架构设置不代替设备或所有系统依赖验证。本机代码签名身份查询返回0个有效身份，未尝试使用私钥或请求生产公证。

尚待：Windows 实际安装/卸载及最新共享代码实机，M 芯片实机，Linux 桌面依赖/运行，Mac 物理输入与多日持续使用，CLI 根因，最终分发签名策略、官网正式构件资料/截图和发布前后验证。当前不声明四目标已公开交付。

已集中询问 Windows/M 芯片/Linux 桌面可用性及 Mac 发布身份条件；等待回复期间继续可独立完成的本机开发和验证，不因缺设备停下构建工作。

用户随后确认：有 Windows、Intel Mac 与 M 芯片 Mac，无 Linux 环境、无 Apple Developer ID。已继续评估在当前 Intel Mac 建立独立 Linux x64 虚拟机：当前硬件虚拟化可用、8GiB内存、约118GiB空闲盘，计划2CPU/约3GiB内存/独立稀疏磁盘，不共享个人目录。采用真实 Linux guest 图形桌面时明确标记虚拟机/X11/软件渲染范围，不冒充物理GPU或Wayland验证；此处为回复后的初始计划；后续虚拟机和运行结果见下方。Apple首次开通/签名接续见 [分发步骤](macos-first-distribution.md)，账号核验和付费由本人办理。Windows/M设备接续方式另待用户选择。


### Linux VM 首轮失败与修复落地

用户有 Windows、Intel/M Mac，无 Linux；本机隔离 Lima VZ Ubuntu 24.04.5 x64 / Xfce X11 VM 已运行。首轮实际 Linux tar 原生终端/通知/自动 diff 和默认状态隔离通过，但第二次双窗口恢复 SIGSEGV，候选 01 Linux 不予验收。GDB 与插桩指向绘制过程中替换 GTK 菜单。预先固定的十组交错对照：原版 5 成功/5 崩溃，隔离修复 10 成功/0 失败。排队状态和关闭取消两项新回归及 SDK vet 通过，现落地修复并重新冻结四平台候选 02。VM 不替代 Linux 裸机、Wayland、物理输入法或真实 GPU。

同时修正版本化包仍显示 Prototype 0.42 窗口标题的问题；普通未版本化开发入口保持原行为。旧包/失败日志不覆盖，新包须重新验证。Apple Developer ID 尚未开通，本机 Xcode 公证工具可用但有效签名身份为零，首次申请指南见 macos-first-distribution.md。无推送、部署或付费模型调用。


### 候选 02：源码回归通过，视觉复核另发现字体缺陷

Linux 实际 tar 的终端/通知/自动 diff、独立默认状态与四次恢复通过；完整根测试 763 PASS / 16 SKIP / 0 FAIL，根及 Linux SDK vet、SDK terminal、review/localization race 通过。首轮汇总器将 Go 下载提示当 JSON，因解析失败退出，原日志保留；完整 Go 命令已退出0，后续核对所有 run/结束事件与包完成集合，再执行剩余检查，未重跑挑结果。

人工截图复核及 XGetImage 实际桌面对照发现浅色文字异常，故不将 native passed 扩大为 Linux 可公开使用。隔离诊断确认 Pango 桌面默认选项可从 fontconfig 继承 LCD；普通字形首轮被识别为彩色后绕过前景色。候选固定首轮 mask 的抗锯齿方式，保留显式 none、后续子像素及真正彩色 emoji。新增回归在旧版仅默认选项失败，修复版通过；固定上游 Pango 两项换行测试也通过。实际 X11 恢复画面已确认普通中英文字正常、emoji 保持。修复待当前 Intel 冻结验证结束后接入候选 03，诊断程序不当作正式包。


### 候选03收尾与交接

Linux实际包完整队列通过、退出0；763 PASS / 16 SKIP / 0 FAIL，所有run/结束事件集合匹配，新增SDK菜单2项、字体3项及原上游换行2项共7项顶层测试零失败/跳过，root/SDK vet、terminal与定向race通过。独立还原源码与包sourceSHA匹配，验证期间保持。三批276个原始报告/日志/截图/驱动复制回本机，归档逐项SHA核对通过，位于 build/public-beta-20261130/linux-evidence-20261130/。环境配置中设置Mesa软件GL，但实际Cairo回落在诊断中观察到；不由配置字样声称GPU/OpenGL路径通过。完整方法见[Linux验证](linux-beta-validation-20261130.md)。

Intel候选03新ZIP实际原生smoke、默认public-beta/旧渠道保护与四次恢复通过，含两次LaunchServices。主程序与已完整验证候选02 SHA c06b1d80124a125ad5d8df7279f6504857152b421bfea44646765a0f07a15f43逐字相同；报告明确goTestsReexecuted=false并引用02的763/16/0、vet/terminal/race，不把Linux独有字体补丁后的宽指纹变化冒充Intel再跑一遍全量。

Windows/M芯片主程序也与02逐字相同，仍待目标设备运行，不能由此创建设备PASS。最新安装器06为10,470,815字节，SHA f05def6f40dfbf9f3f25ab692820add1e036a87055344619d7a2ae1db2532b32，编译exit0/零警告，未签名、未在Windows安装/卸载验证。CANDIDATES-03.json、SHA256SUMS-03.txt与BINARY-BUILD-SETTINGS-03.json记录各目标，旧CANDIDATES.json/02与失败构件保留。

官网使用Sites技能的本地流程维护现有自托管源码，未登记/发布新站。最终Linux恢复图已复核，无私人终端提示符；图注三语区分虚拟桌面与物理输入/GPU。新图加载、三语×五种宽度、语言记忆、四目标下载关闭、旧11章/锚点/无脚本与无溢出检查通过，报告SITE-VALIDATION-02.json；桌面中文与手机日文图注截图已查看。新版本不对外开放下载。

最后保留完整main.bundle、累计补丁/未跟踪文件及独立还原验证；不自动提交或推送。测试VM正常关闭、预览服务停止，磁盘/失败/旧会话资料保留。后续由现有Windows/M Mac按快速指南回传设备结果，Apple本人入会后再接签名/公证；物理输入、多日使用和CLI并发旧观察未扩大为已解决。公开上线前仍需完成这些门槛、最终公开构件/反馈资料和集中确认。
