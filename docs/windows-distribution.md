# Windows完整便携分发

这是本地交付入口，不上传、不写用户PATH、不生成生产签名，不等于已经公开发布。采用标准ZIP，不增加编辑器运行依赖。自更新仍复用既有MyGo签名归档协议，见[原生更新](native-updates.md)。

当前main五语言测试包的唯一候选索引见[本地候选](windows-local-candidate.md)：完整解压25.224MB、实际ZIP解压smoke通过。下方按批次保留旧构件数字和测试范围，不把标题中的历史“最新”当作当前下载指针。

## 制作

在新输出目录制作普通生产构建，再打包：

```powershell
./scripts/build.ps1 -TargetOS windows -Arch amd64 -Version 0.42.0-beta.1 -Production -OutputRoot build/windows-candidate
go run ./cmd/mana-package -source build/windows-candidate/windows-amd64 -output build/windows-candidate/MANA-Code-0.42.0-beta.1-windows-amd64.zip
```

ZIP必须位于源分发目录之外，父目录必须存在，不能覆盖已有ZIP。工具不修改源分发。标准输出JSON记录版本/目标、解压后总字节数、文件数与整个ZIP的SHA-256，可重定向到单独记录文件。失败输出保留诊断，不把失败文件当成交付包。

工具接受版本化Windows x64 production元数据、普通`mana_bundled`编辑器和固定Ghostty散列。检查Go构建信息中的程序路径/目标/标签，拒绝诊断标签；BUILD-INFO中的程序SHA-256绑定当前字节。trimpath构建不保留链接器参数，因此不能据静态信息独立证明注入版本/production开关；这些来自构建入口元数据，最终运行验证仍必须完成。SHA-256证明内容一致，不提供发布者身份认证。

顶层只接受程序、原生库、BUILD-INFO和四份说明/许可，以及平铺licenses目录中固定允许的非空许可文本；检查基础上游许可及实际链接的每个Go模块许可。拒绝额外子目录、链接、日志或文件（包括licenses内未知txt），不静默过滤用户数据。增加正式资源或依赖应显式更新允许范围和验证。包内`MANA Code/SHA256SUMS`覆盖其他所有文件，体积预算包括校验清单。

## 使用与验证

解压整个ZIP，在`MANA Code`目录打开`MANA.exe`，不要单独移动程序。系统Git/OpenSSH和agent CLI按功能需要自行安装；包不包含这些外部工具。可选独立`--state`目录回归，避免影响日常会话。

实际构件测试：

```powershell
$env:MANA_PACKAGE_TEST_SOURCE = (Resolve-Path build/windows-candidate/windows-amd64).Path
go test ./cmd/mana-package -count=1 -v
```

测试读回ZIP全部成员/散列/体积，并验证既有输出保留、私有状态和日志拒绝、缺失上游/链接依赖许可、错误原生库及过期程序校验信息拒绝。缺真实分发路径时构件测试明确SKIP，不把假程序当作实际构件通过。解压启动、原生smoke、系统集成、升级与多日使用分别记录，不由打包测试推断。

本批还在隔离注册表中执行真实解压后的`MANA.exe`经cmd PATH查找启动`--help`，确认安装/卸载保留原PATH、类型及程序文件；未修改真实用户PATH，没有调用模型。它不证明系统设置刷新、菜单物理点击或真实用户PATH修改已通过。

Windows正式签名/安装体验及公开托管仍属发布准备。当前便携ZIP不自动提供快捷方式、文件关联或卸载器，也不删除应用状态或会话工作树。

## 首批本地结果（2026-10-23）

候选ZIP约10.774 MB，36文件完整解压24.756141 MB。实际构件校验3项顶层/8子用例、真实CLI模块10项和解压普通原生smoke通过。根内部模块323通过/13跳过/零失败，根vet通过；新CLI用例在内部队列后独立验证。完整应用432项未在本批重跑。Mac两个架构与Linux构建保持，不外推为新包实机通过。

首轮smoke因继承Codex缓存PSReadLine的发布者询问在stage46超时；只为测试进程选择Windows系统模块目录后通过，未改执行策略或系统信任。程序与此前配置恢复普通构建散列相同；原失败、沙箱Git权限失败、工具首轮校验错误和最终结果均保留在[本地记录](validation-local-stage.md)。

## 配置恢复修复后（同日后续批次）

agent保存已改为独立临时文件，保留已有agents.json.tmp。新完整Windows目录24,754,090字节；本地便携ZIP10,775,017字节，36文件完整解压24,757,677字节，SHA256 `454BFDEB4E16AFBC1447326361CBBF8011B5FB10C67B5A66950AF69737BDEE6F`。新构件测试及实际CLI模块13项通过；新普通分发原生smoke、当前源码真实签名更新/重启通过。上一批ZIP解压smoke保留其原快照，不称新ZIP已重复启动；新包内容读回与普通程序散列绑定。

agent/instance相关15项、应用相关10项通过（VT初次缺测试变量跳过，随后补验），根vet和四目标构建通过。未重跑应用432项或根内部336项全量，旧全量保持原源码范围；没有公开托管、正式发布身份或Mac新包运行声明。

## 设置/布局恢复修复后（历史批次）

最新候选保留无法加载的原设置和布局。冻结源码完整应用434项431通过/3跳过/零失败，19项settings通过；两截图后来补验通过并查看，真实symlink权限仍缺。构件/CLI13项、根vet、四目标构建、Windows普通原生smoke及当前源码真实签名更新重启通过。没有重跑完整内部模块336项，不外推Mac新包运行。

Windows目录24,754,090B；新ZIP10,782,362B，36文件完整解压24,757,677B，SHA256 `BBFE01F4E4AD730165AFB3C3985FBBBB479F3CEC425879AD33D3FB423992F4E7`。本轮native运行来自普通目录；ZIP内容/程序散列与同输入重建校验通过，不把上一包解压启动结果冒充新包实机。生产发布仍按[发布门槛](release-readiness.md)落实。

后续同日已用新增PowerShell 7包验证脚本从上述固定ZIP完整解压并运行原生smoke，结果通过；历史批次原范围保持，见[重复使用与包验证](windows-use-validation.md)。脚本接受独立期望散列，默认只提取/校验，显式`-Smoke`运行；不会覆盖已有验证目录，不替代正式发布身份或多日使用。

## 2026-10-24 本地候选

用户选择先交付明确标注的未签名本地便携包，公开渠道后定。最终ZIP约10.791MB、完整解压24.762MB；本轮解压smoke、CLI、构件和同源码本机签名更新/重启均通过。完整路径、SHA与11分钟/528源码副本持续使用范围见[候选记录](windows-local-candidate.md)。未更改产品功能；多日实际使用仍未结项。
