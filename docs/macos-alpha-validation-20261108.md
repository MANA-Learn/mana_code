# macOS 0.43.0-alpha.1 本地候选验证

日期：2026-11-08。目标为Intel Mac本机可测试alpha。基线main 76577d3与已有未提交进度保持；不提交/推送/部署，不启用生产feed或签名身份，不发起付费模型请求。设备为Intel i5-8259U / x86_64 / macOS15.7.9；固定Go1.27.2。

本轮加入正式Mac构建与验收入口，分开Intel amd64和Apple Silicon arm64；alpha默认使用MANA Code/macos-alpha并隔离原生UI数据，普通版本路径及会话格式保持。构建/校验和最终实际结果在此记录，缺失或失败不改写为通过。

## 验证方法

- scripts/build-macos.py：固定manifest库散列、Mach-O CPU、源码指纹、链接模块许可、完整.app体积、ZIP逐成员和Unix执行位读回；不依赖旧包、拒绝覆盖。
- scripts/test-macos-alpha.py：核对独立期望ZIP SHA后安全解压，匹配实机架构、代码指纹，运行完整根模块Go回归/40分钟时限、vet、SDK terminal、review/localization race、原生smoke、默认状态隔离和连续布局重启。
- 现有--state、--smoke-report、--smoke-window-restore-report入口保持，不新增模型请求；用户原项目和兄弟会话不用于破坏性测试。
- 四项Python工具测试覆盖错架构/无效Mach-O、旧输出保留、ZIP内容/执行位、目录穿越/链接/重复成员拒绝；alpha默认路径与普通版本兼容有独立Go回归。
- 公开发布者签名/公证、M系列实机、最新Windows实机和多日使用不在本轮自动结项。用户可按macos-alpha-guide.md进行物理输入及真实使用检查。


## 首轮失败与修正

首个Intel候选的完整根模块777项：755PASS / 16SKIP / 6FAIL；应用队列416.112秒。该包与build/macos-alpha-20261108/validation原JSON日志保留，未作为可交付PASS。失败包括真实BSD readlink尾随换行丢失，以及5项物理临时根断言不一致。

Mac实测readlink普通目标追加换行，但目标已以换行结尾时不再追加；原统一剥离一个换行会丢失真实目标数据。改为readlink -n直接读取不附加分隔符的目标字节，GNU/BSD兼容，保留非空/取消/父路径拒绝/连接生命周期保护，增加4类目标的loopback回归。其余5项仅修正测试夹具的物理根，原应用行为与所有隔离/权限断言保持；不把环境调整或跳过代替修复。


## 第二轮原生检查发现

修正SSH后的解压包实际smoke通过（mana-code-smoke.OZeDEr），临时HOME中无--state启动的完整smoke也passed=true，旧prototype/native UI哨兵文件保持；验收驱动随后因native-ui目录未创建而明确拒绝。查明MyGo SetPath覆盖与默认Path行为不同：覆盖路径本身不自动建目录，会影响后续原生偏好的写入。已在alpha配置中创建独立UI/缓存/日志子目录，遇到阻挡文件保留并报错；普通版本不创建这些目录。新增目录创建、阻挡文件保留、普通版本不触碰alpha目录回归。

arm64首次下载同时发现本机Python.org运行时未配置CA，TLS验证失败；没有关闭TLS校验。正式下载改用macOS系统curl及HTTPS/重定向限制，再核对固定SHA-256和Mach-O架构。失败日志与中间包保留，最终候选重新构建与验收。


## 并发队列的CLI观察与最终验收选择

第三个Intel候选（原始包f6db3ccb87f8796bed12da58d3d1d03e027c9e334172971b9ef7883f5a7af00a）解压smoke、默认HOME/alpha目录与旧状态哨兵、双窗口/项目标签四次恢复均通过，其中两次通过LaunchServices open。完整并发根模块778项761PASS/16SKIP/1FAIL：TestScriptPreservesArgumentsAndWorkingDirectory在5秒内未观察到异步nohup夹具输出。此前同项通过；随后相同测试独立count30全部通过（14.140秒）。不把独立复验拼成完整PASS，也不据此声明根因已修复。

正式验收入口改用-p1串行包队列，适合本机重型文件/SSH/进程测试，保留同一测试集合与原5秒断言；不跳过CLI用例或改变产品CLI实现。并发异步启动边界继续保留为已知观察，本轮alpha推荐.app入口。最终单独冻结构件和完整串行结果另记。

Apple Silicon主程序已在Intel上交叉编译为Mach-O arm64；完整包因release-assets.githubusercontent.com连接失败尚未取得固定arm64 Ghostty库，不标记完整M系列包或实机PASS。Linux amd64构建通过（仅构建）。


## 独立源码快照重建

在系统临时目录从本地Git基线建立独立检出，再覆盖冻结的当前源码/测试/构建输入；只复用固定Go工具链、模块/编译缓存及已验证原生库缓存，没有从旧分发复制资源。正式build-macos.py在该快照重新生成完整.app与ZIP并通过校验。原生库缓存仍检查固定SHA-256，Go为1.27.2。

重建程序SHA-256与最终Intel候选一致：039e36b0b8ba16bff4edf6b7f8a6b37ab86c3836709ae48a2c6a296da6c5f7cb；完整.app每个文件内容逐项相同。源码输入指纹ea9d4de5fdacfd8875004aadb7f21d704202518139d910965fb662639da3a530。ZIP成员内容/Unix权限均核对；不把不同时间生成ZIP的时间戳差异描述为ZIP逐字节一致。证据.tools/macos-alpha-20261108/fresh-rebuild.json与fresh-rebuild.log保留。


## 最终可交付Intel Alpha

最终包：build/macos-alpha-20261108/alpha/MANA-Code-0.43.0-alpha.1-macOS-Intel-x64.zip；已解压版本位于同目录Intel/。只该目录的候选为本轮本地alpha交付，前序release/final/deliverable候选保留为失败/未验收证据，CANDIDATES.json分别标明。

- 版本0.43.0-alpha.1，darwin-amd64 / Intel x64；实际设备macOS15.7.9、x86_64。
- ZIP SHA-256：eeaf2ddf3886338d8feb68d157a1e65394953502af25cc0204c6302ba6a7d6a6。
- 程序SHA-256：039e36b0b8ba16bff4edf6b7f8a6b37ab86c3836709ae48a2c6a296da6c5f7cb；源码输入指纹ea9d4de5fdacfd8875004aadb7f21d704202518139d910965fb662639da3a530。
- 完整.app 24,941,565字节；整个解压测试资料包25,141,875字节（含启动/自检脚本和源码指纹），均低于30MB。ZIP 35成员的内容、Unix权限、固定库CPU/散列和链接依赖许可证均核对；没有源码、用户状态、密钥或日志进入.app。
- 最终同一冻结源码完整串行根模块778项：762PASS / 16SKIP / 0FAIL，exit0；不是由旧批次拼接，也不是并发失败已修复声明。16项为Windows专用/构件、按需截图或未配置外部SSH，完整名字与包耗时见validation-alpha/SUMMARY.json。
- 根vet exit0；SDK terminal 2.463秒通过；review/localization定向race分别1.431/2.111秒通过。Python分发工具4项通过，alpha路径2项及SSH目标4子场景均纳入本轮验证。
- 从实际ZIP解压应用执行已有原生smoke PASS（mana-code-smoke.nqhzRT）；临时HOME、不传--state的实际alpha完整smoke也passed=true，并确认默认macos-alpha和native-ui目录存在、原prototype/native UI哨兵字节保持。
- 普通双原生窗口与Project Tabs各连续恢复两次，共4次通过，其中2次通过LaunchServices open启动；目标正文和原文件保持。截图保留，已查看终端和恢复后的中文/emoji正文；个别捕获点仍显示上一帧的恢复提示，不将其扩大为精确首帧/正文就绪计时。
- 构建时runtimeVerified=false字段保持原意，实际成功证据位于validation-alpha/VALIDATION.json及包外alpha/VALIDATION-Intel.json，以archiveSHA256关联不可变ZIP。源码在整轮前后保持，独立快照重建完整.app内容一致。
- arm64与Linux amd64主程序交叉构建成功；arm64完整包仍因外部固定库下载连接失败未完成，M系列及Linux未实机验证。当前只推荐Intel测试包。

本轮不提交/推送/部署，不触发云Actions，没有Apple Developer发布者签名/公证、生产feed/key或模型付费请求。会话盘格式与旧prototype路径保持，alpha不自动导入旧状态；真实使用、多日、物理IME/菜单、并发CLI观察和其他设备回归继续按已知边界推进。操作与异常反馈见macos-alpha-guide.md。
