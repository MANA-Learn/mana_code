# 原生更新与本地发布准备

公开下载、生产密钥、平台身份与上传后校验按[发布门槛](release-readiness.md)分别落实。当前本地实际更新通过不代表生产渠道已上线。

Intel Mac隔离实际更新包已准备，复用现有真实流程；本地Windows更新回归再次通过。用户Intel Mac已返回完整更新/重启PASS，操作及边界见[Mac自更新验证](macos-update-validation.md)。

MANA 复用固定 MyGo 的原生 updater、Ed25519/SHA-256 签名、tar.gz 归档、增量回退及安装替换协议。菜单按 Mayoi 固定基线：Mac 在 About 后，其他平台在 Help 中；只有更新运行条件满足时出现。开发构建不检查更新，未配置 feed/key 的生产构建也不检查。

## 当前完成范围

- 原生插件注册、平台菜单与开发构建禁用行为已接入。
- `scripts/build.ps1` 可设置版本/生产模式/公开更新 feed 与公钥；不读取签名私钥，不发布。版本写入应用且保持原运行名称及已有状态目录兼容。
- `-MacBundle` 生成未签名的 `MANA Code.app`，主程序在 Contents/MacOS，Ghostty、许可证和资源在 Contents/Resources。CFBundleName 保持旧 `mana`，避免更换 MyGo 默认用户目录。
- 本地签名工具使用上游归档和签名协议，输出独立 tar.gz 与 update-target.json；校验完整分发和构建元数据，拒绝错配公钥/版本/目标、覆盖已有输出或将输出放进源包。跨 Windows 构建的 Mac/Linux 主程序在归档中显式保留 POSIX 执行权限。
- 固定上游测试覆盖 loopback 下载、更新替换、错误签名/公钥/长度拒绝、增量回退和 Windows 文件占用；MANA 补充四架构归档、许可证/原生库及执行权限与错配拒绝测试。

Windows 真实 MANA 进程更新/重启已验证：原生更新窗口经同一按钮响应处理器安装签名包，脏缓冲阻止重启、取消保留内容，保存后重启至新PID/0.42.1；通过既有 Files 操作恢复保存标签，源仓库/兄弟会话快照不变，完整VT/许可及安装程序散列匹配，新进程完成正常退出。此为带诊断驱动的真实原生进程，不是物理鼠标点击或公开发行版验收。普通分发不编译测试驱动/响应桥，且实际拒绝诊断参数。

Windows与Intel Mac实际安装/重启已通过。公开更新服务、生产密钥管理、公网feed、Apple签名和公证仍需建设/验证。2026-10-22 用户完整.app原生smoke及正常open启动已通过；其后独立更新包亦已返回完整PASS，详细记录见macos-update-validation.md。

## 本地真实进程回归（Windows）

先准备完整Windows依赖分发，再运行显式选择的原生用例：

```powershell
./scripts/build.ps1 -TargetOS windows -Arch amd64 -OutputRoot build/update-release-stage
go test -tags mana_update_e2e ./internal/updatetest -run '^TestActualMANASignedUpdateAndRelaunch$' -count=1 -v -timeout 4m
```

用例在build/self-update-real-*保留报告与构件，自动构建0.42.0/0.42.1真实应用，临时生成签名密钥，通过loopback提供归档；没有公开发布或模型请求。Windows Job只收容本次启动的进程及后代，失败也清理自有进程。诊断构建只在专用install/state/report目录工作，将MyGo UI状态隔离，并关闭后台自动检查；不替换签名、下载、安装、原生窗口或重启实现。测试驱动模拟原生按钮处理器和Files操作，不代替OS鼠标/键盘实机测试。

首轮失败报告保留：测试未切换Files导致延迟恢复超时，退出阶段还记录到旧实现尚未释放MANA状态锁。随后修正驱动使用既有Files操作，并将独立状态锁在OnQuit保存状态之后释放，保留defer Close兜底，避免MyGo在App.Run返回前重启的竞争。修复后完整真实进程用例、24项相关回归/vet、普通四架构构建和Windows完整原生smoke通过。

## 构建入口

普通本地构建保持原命令。带版本但没有更新渠道的构建示例：

```powershell
./scripts/build.ps1 -TargetOS windows -Arch amd64 -Version 0.42.0-beta.1 -Production -OutputRoot build/release-local
./scripts/build.ps1 -TargetOS darwin -Arch amd64 -Version 0.42.0-beta.1 -Production -MacBundle -OutputRoot build/release-mac-local
```

输出目录应是干净的新目录；已有 Mac bundle 会被保留并使构建停止。`BUILD-INFO.json` 记录版本、目标、生产模式及公开 feed/key，不含私钥。完整分发含原生库/资源/许可，30,000,000 字节是当前上限；约20 MB 为后续优化目标。

准备正式渠道后，额外传入 `-UpdateFeed` 和 `-UpdatePublicKey`，两者必须一起提供，且必须使用 `-Version` 和 `-Production`；Mac 还必须使用 `-MacBundle`。feed 是对应平台 manifest 的 HTTPS URL，可以是 MANA 自有公开下载地址；不继承 Mayoi 渠道。私有 GitHub 仓库不能假定其 release 下载地址可被未登录客户端读取，正式 URL 必须另验证可用性。

## 签名归档入口

在项目根使用本地替换的 MyGo 模块内工具，复用其 internal/update 协议。公钥必须与构建时一致；私钥通过 `MANA_UPDATE_PRIVATE_KEY` 环境变量由受控发布环境提供。工具不生成生产密钥、不联网、不上传。

```powershell
go run github.com/egoist/mygo/cmd/mana-update-release `
  -source build/release/windows-amd64 `
  -output build/signed-windows-new `
  -target windows-amd64 -version 0.42.0-beta.1 `
  -public-key $publicKey `
  -archive-url $archiveURL -notes 'Release notes'
```

这里的 source 必须是已配置匹配更新元数据的完整生产分发，不是上面无渠道示例直接签名。`archiveURL` 是未来实际提供该 tar.gz 的 HTTPS URL；工具只将它写入 manifest，不验证该地址已经发布。Mac source 选择完整 `.app`；在 Mac 完成签名/公证等必要步骤后再签署更新归档，不能在签名后修改主程序或资源。

当前工具只制作完整更新包；运行时保留原上游增量更新支持及失败后完整下载回退，不据此宣称已经生成并发布 MANA 的增量包。
