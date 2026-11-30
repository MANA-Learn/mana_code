# 开发与维护指南

2026-11-30开源整理：当前进度与四目标验收见[项目进展](project-status.md)，贡献流程见[CONTRIBUTING](../CONTRIBUTING.md)。本次集中提交收录Windows→Intel Mac交接后的源码、测试和发布准备；远端在明确推送前仍是旧版本，请核对实际检出的提交。主开发为Intel Mac，Windows和M芯片Mac分别承担真实设备验证；旧[交接说明](macos-handoff-20261026.md)保留为历史。

本机环境、首次恢复核对、Go1.27.2配置及本轮原生验证见[Mac开发记录](macos-development-20261026.md)。这台Mac使用仓库忽略目录下的工具链，命令前可设置`PATH="$PWD/.tools/go/bin:$PATH"`、`GOPATH="$PWD/.tools/gopath"`和`GOCACHE="$PWD/.tools/gocache"`；未修改系统Go或用户shell配置。

本指南面向从GitHub检出主分支后继续开发。先读[2026-10-24开发基线](development-baseline-20261024.md)了解产品与架构，再读[当前清单](remaining-work.md)选择任务。来源以[UPSTREAM](../UPSTREAM.md)为准，历史测试数据不能自动升级为当前源码的设备证据。

## 环境与首次检出

已验证基线为Go 1.27.2，另需Git；SSH和agent CLI按使用功能自行配置。Windows验证脚本需要PowerShell 7，默认Windows PowerShell 5.1不等于PowerShell 7；若`pwsh`不在PATH，用实际安装位置的完整路径调用。仓库不包含Go工具链、模块缓存或原生动态库。

```sh
git clone https://github.com/MANA-Learn/mana_code.git
cd mana_code
git switch main
go mod download
```

仓库已公开，可匿名通过 HTTPS 检出。首次固定源码发布为 `v1.0.0-alpha.1`；日常开发仍跟随 main。`go.mod`中的两个本地replace目录已经随Git保存，不能删掉后自动换成上游最新版。首次下载Go依赖及构建时的固定原生库/许可需要网络；已准备缓存的本机可以离线复用，但不能以未入库的本机源码作为依赖。

从源码运行：

```sh
go run ./cmd/mana --state ./build/dev-state
```

使用独立`--state`避免把开发试验混入日常会话。该目录包含会话工作树和恢复记录，不是可随意清空的编译缓存。日常测试优先使用Create demo或专用隔离仓库，不在用户原项目执行自动回滚测试。

## 普通构建与Windows便携包

在仓库根目录的PowerShell终端：

```powershell
./scripts/build.ps1 -TargetOS windows -Arch amd64 -Version 0.42.0-beta.1 -Production -OutputRoot build/dev-candidate
go run ./cmd/mana-package -source build/dev-candidate/windows-amd64 -output build/dev-candidate/MANA-Code-0.42.0-beta.1-windows-amd64.zip | Tee-Object -FilePath build/dev-candidate/package-result.json
```

为每次正式验证使用新的输出目录；打包器拒绝覆盖已有ZIP。`-Production`启用SDK生产构建行为，不代表已公开发行或系统签名。未提供成对`UpdateFeed`/`UpdatePublicKey`时没有公开自动更新；公开更新只把公钥编入应用，私钥不进入源码或构建说明。

build入口会复制原生库、资源及许可证，校验固定库散列并测完整目录。普通Windows目录为`windows-amd64`，程序`MANA.exe`；Linux目录为`linux-amd64`，程序`mana`。这些是不同操作系统的完整分发，不能混用动态库。`amd64`为x64架构，适用于对应系统的Intel/AMD机器。

Mac构建使用`-TargetOS darwin -Arch amd64`（Intel）或`arm64`（Apple Silicon），需要`.app`时加`-MacBundle`与版本参数。Windows上的Mac/Linux构建只证明编译与资源准备，不是设备运行或Apple签名/公证。完整体积预算为30MB，包含库、资源、说明与许可；用户仓库/状态和系统Git/SSH/模型CLI另列。

## Go回归与原生验证

普通根模块回归：

```powershell
$env:MANA_TEST_GHOSTTY = (Resolve-Path build/dev-candidate/windows-amd64/ghostty-vt.dll).Path
go test -timeout 40m -tags mana_bundled ./...
go vet -tags mana_bundled ./...
```

测试临时目录必须位于仓库外（通常使用系统默认 TEMP/TMP）。将 TEMP 指向仓库内部会让“非Git文件夹”等夹具被父仓库识别，污染保护测试语义。整套应用用例可能超过 Go 默认十分钟；40分钟是整套容纳时限，不用于放宽单项行为断言。并发 junction 创建失败需保留原始失败并单包串行定位，不能关闭路径/回滚保护来让测试通过。

原生库路径必须来自已核验的目标分发，不把缺库SKIP改成通过。具备完整构件时补充：

```powershell
$env:MANA_PACKAGE_TEST_SOURCE = (Resolve-Path build/dev-candidate/windows-amd64).Path
go test ./cmd/mana-package ./internal/mayoi/cli -count=1 -v
go test -tags mana_bundled github.com/egoist/mygo/plugins/terminal
go vet -tags mana_bundled github.com/egoist/mygo/plugins/terminal
```

根`go test ./...`不递归运行独立third_party模块的全部测试。修改SDK终端、UI或更新模块时，显式测试实际涉及的SDK包；需要固定完整上游测试时按UPSTREAM的来源及overlay方法验证，不把未导入测试声称为已集成。

终端/通知/启动/自动diff的修改还必须做真实桌面smoke。普通程序支持独立状态与报告：

```powershell
./build/dev-candidate/windows-amd64/MANA.exe --state ./build/dev-smoke-state --smoke-report ./build/dev-smoke.json
```

实际路径应使用新目录；检查报告`passed`及有关保护字段、程序退出码与拥有进程退出，不只检查有JSON文件。原生smoke只探测已有CLI版本等，不提交付费模型请求。自动测试不能覆盖的IME、菜单、截图粘贴或实际睡眠应明确列人工项，集中安排。

ZIP独立验证可用：

```powershell
$packageRecord = Get-Content build/dev-candidate/package-result.json -Raw | ConvertFrom-Json
./scripts/test-windows-package.ps1 -Archive build/dev-candidate/MANA-Code-0.42.0-beta.1-windows-amd64.zip -ExpectedSHA256 $packageRecord.archiveSHA256 -OutputRoot build/dev-extracted -Smoke
```

期望散列取自独立打包记录，不能临时从待验证文件算出来后当作可信来源；它验证一致性，不提供发布者身份。该脚本操作全新解压目录，不安装或修改用户PATH。

## 可选诊断工具

| 入口 | 用途与限制 |
| --- | --- |
| `mana_resource_profile`构建标签 | Go采样及资源场景；需驱动显式设置采样目录，不进入普通包，不强制GC |
| `scripts/test-windows-resources.ps1` | 普通/诊断应用的保存/转发或终端循环，OS/GPU采样和实际job退出；需独立fixture和只读UIA探针 |
| `scripts/native/resourcefixture` | 创建/校验私有Git测试仓库；可读入本项目cmd/internal Go文件副本，原项目只读，保留散列 |
| `scripts/report-windows-resources.ps1`、`report-windows-gpu.ps1`、`report-go-memory.ps1` | 只在完整、受保护且退出通过的队列上汇总；缺GPU数据不能当0，Go/OS/GPU计量不相加 |
| `scripts/test-resource-reporters.ps1` | 汇总与真实睡眠事件判定的合成正反控制，不算设备休眠测试 |
| `scripts/test-windows-sleep.ps1` | 手动睡眠/唤醒，要求实际System事件对；不改系统电源策略，不能用模拟消息代替 |
| `mana_update_e2e`、`mana_update_smoke` | 显式选择的真实更新测试/测试hook；本机服务及临时测试密钥，不是正式生产更新配置 |
| `scripts/test-macos.sh` | Mac实际smoke，需完整目标分发和登录桌面；不把交叉编译当通过 |

详细命令、输入和已知边界见各专项文档。更新E2E可用`MANA_PACKAGE_TEST_SOURCE`显式指定与构件/CLI验证相同的完整普通Windows分发目录；指定目录无效时立即失败，不回退旧构件。未设置时保留原`build/update-release-stage/windows-amd64`默认目录以兼容既有操作。诊断产物留在`build`/`.tools`，Go测试日志、profile、截图和真实系统XML不入Git。

在Windows登录桌面运行既有更新E2E的直接复现方式如下（使用新的工作区或保留旧输出，不覆盖已有测试证据）：

```powershell
./scripts/build.ps1 -TargetOS windows -Arch amd64 -Version 0.42.0-beta.1 -Production -OutputRoot build/update-release-stage
$env:MANA_PACKAGE_TEST_SOURCE = (Resolve-Path build/update-release-stage/windows-amd64).Path
go test -tags 'mana_bundled,mana_update_e2e' ./internal/updatetest -run '^TestActualMANASignedUpdateAndRelaunch$' -count=1 -v
```

测试自行构建带测试hook/本机feed的两个版本，使用临时签名密钥和loopback服务，不为普通包启用公网更新；保留`build/self-update-real-*`用于诊断。不要把临时测试密钥拿去发布。

## 文档、来源与提交规则

| 文档 | 用途 |
| --- | --- |
| [开发基线](development-baseline-20261024.md) | 本阶段产品、结构、取舍、证据与遗留问题的固定快照 |
| [当前清单](remaining-work.md) | 迭代中唯一当前待办汇总，已完成项及时结项 |
| [验收说明](prototype-acceptance.md) | 用户工作流与数据/平台边界 |
| [本地候选](windows-local-candidate.md) | 本阶段Windows构件、散列与设备证据，原构件不入Git |
| [发布门槛](release-readiness.md) | 本地测试和正式公开发行分别需要的条件 |
| [UPSTREAM](../UPSTREAM.md)与[第三方声明](../THIRD_PARTY_NOTICES.md) | 固定来源、路径、改编、许可和验证；复用前先读 |
| [验证历史](validation-local-stage.md)与[HISTORY](../HISTORY.md) | 过往批次和失败，不能当作当前未完成清单 |

每次变更先定位实际模块和已有上游实现，保持会话JSON兼容、异步拥有者/代次校验和保护。相关回归通过后，达到有意义里程碑再集中全量与提交。`.tools`、`build`、`.mana`、凭据、日志和用户原始报告始终排除。

当前主分支名为`main`。开发与测试不要求每个小功能push；用户批准的里程碑才集中推送。GitHub Actions只保留`workflow_dispatch`，需要时手动选择批次，默认不上传产物；计费问题未解决时不自动重试。

后续若新建功能分支，默认使用`codex/`前缀，保留可审阅的变更与验证说明。合并前记录实际运行平台和源码范围，不强推覆盖共享主分支历史。


## macOS alpha 正式本地入口

不再依赖临时.tools组包驱动或旧分发目录。Go1.27.2和Python3准备后：

```sh
python3 -m unittest discover -s scripts -p 'test_macos_distribution.py' -v
python3 scripts/build-macos.py --arch amd64 --output build/macos-alpha-20261108/release/Intel
# 按构建生成的独立结果JSON取得archiveSHA256，不从待验ZIP重新计算充当期望。
python3 scripts/test-macos-alpha.py --archive build/macos-alpha-20261108/release/MANA-Code-0.43.0-alpha.1-macOS-Intel-x64.zip --expected-sha256 <构建记录中的SHA256> --output build/macos-alpha-20261108/validation
```

arm64使用单独输出目录和--arch arm64；在Intel上只能记录交叉构建。验收脚本只接受匹配当前原生CPU的包，实际解压后跑40分钟上限、-p1串行包队列的完整根模块回归、vet、SDK终端、定向race、真实smoke、默认alpha目录隔离，以及两窗口/项目标签连续重启（含LaunchServices打开）。日志、报告、状态与源码指纹保留，失败不会清理旧会话。源码/包不一致、架构/库/散列错配或已有输出会拒绝，不自动部署或发起模型请求。

普通版本仍保留prototype目录；alpha默认macos-alpha。会话格式、16MiB/64MiB检查点范围不变。构建PACKAGE-INFO中的runtimeVerified固定false，实机成功结果写在独立VALIDATION.json，通过archiveSHA256关联，不能把构建直接当验收。
## 0.43 公测统一入口（2026-11-30）

`scripts/build-public-beta.py` 默认版本为 `0.43.0-beta.1`，仅生成本地候选。依次使用独立新输出目录：

```text
python3 scripts/build-public-beta.py --target windows-amd64 --output build/beta/windows
python3 scripts/build-public-beta.py --target darwin-amd64 --output build/beta/mac-intel
python3 scripts/build-public-beta.py --target darwin-arm64 --output build/beta/mac-apple-silicon
python3 scripts/build-public-beta.py --target linux-amd64 --output build/beta/linux
```

需 Python 3 与固定 Go 1.27.2；Go 可通过 `--go` 显式提供。脚本复用仓库缓存，HTTPS 获取固定 Ghostty 库后检查散列/文件架构，清除外部 GOFLAGS/GOWORK，生成包内许可/校验及包外源码指纹，拒绝覆盖旧输出。Windows 使用 ZIP，Mac 为含完整 .app 的 ZIP，Linux 为带执行位的 tar.gz；每套完整应用≤30 MB。编译产物的 runtimeVerified=false 保持为构建记录，真实设备验收另记。

beta 默认 public-beta 与旧 profile 分离；不自动启用更新、安装、修改 PATH、签名或上传。Mac 原生验收可复用 `test-macos-alpha.py --expected-channel beta`；Windows/Linux 和安装器步骤见 [设备验收](public-beta-device-checklist.md)。打包负面测试使用 `python3 -m unittest discover -s scripts -p 'test_*distribution.py' -v`。
