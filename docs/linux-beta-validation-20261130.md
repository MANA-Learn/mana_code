# Linux x64 公测候选验证

日期：2026-11-30。用户目前没有 Linux 设备，本轮在现有 Intel Mac 上建立独立 Linux 虚拟桌面。它提供真实 Linux 内核/GTK/终端运行证据，但不代替裸机、Wayland、物理输入法、真实 GPU 或多日使用。当前没有公开上传。

## 环境与保护

Lima 2.3.0 / Apple VZ，Ubuntu 24.04.5 LTS x86_64，2 CPU / 3 GiB RAM / 32 GiB 稀疏磁盘，Xfce 4.18.3、X11、TigerVNC 1.13.1。VM 工具及状态在被忽略的 `.tools/linux-validation-20261130` 和 `.tools/lv1`；基础镜像缓存使用 Lima 正常的用户缓存目录，不宣称全部文件都在仓库。没有挂载主机个人目录、转发个人 SSH agent 或传入模型凭据；VNC 只监听回环，其他自动端口转发关闭。

固定 Ubuntu 官方镜像 `release-20261017/ubuntu-24.04-server-cloudimg-amd64.img`，SHA-256 `04e8f2461a16a44e78a370284471f29616cdd9baf1893df25807b71f985b6c94`；官方 Lima Intel 归档 SHA `d58bc7d6b8158d638720d8c8fdb17eb58527dfead6a29a5b60f48a35ee4a65a6`。Go 1.27.2 Linux amd64 官方 tar SHA `ecbadb99091a3f46e31f5f934b068b1864eafa7995211b39eaddf76996045fe5`，均校验后使用。工具只在隔离目录/guest 内准备，没有安装主机全局包管理器或重分区。

系统 GTK 3.24.41、Pango 1.52.1、Cairo 1.18.0、Mesa EGL 25.2.8；完整 dpkg 版本另存构建证据。设置 LIBGL_ALWAYS_SOFTWARE=1，诊断时观察到原生 UI 的 Cairo 回落路径；不能据此声称硬件 OpenGL 或所有 Mesa 渲染路径通过。

## 失败、修复与来源

1. 候选01实际 tar 的原生 smoke 与默认状态隔离通过，但第二次双窗口恢复 SIGSEGV。GDB 位于 gtk_container_propagate_draw；插桩确认 Cairo 绘制中销毁旧菜单。预先固定十组原版/修复交错：原版5成功/5崩溃，修复10成功/0失败。接入绘制结束后合并替换、排队状态同步和关闭取消，并保留两个相关回归。
2. 候选02的实际包原生与四次恢复通过，根模块763 PASS / 16 SKIP / 0 FAIL、vet/terminal/race通过。但视觉复核和实际 XGetImage 桌面截图确认文字对比度异常。Pango 默认设置从 fontconfig 继承 LCD，普通字形被误判为彩色、绕过前景色。修正首轮 mask，保留显式 none/LCD 和彩色 emoji。旧版在新默认选项回归失败，修复版通过；复用固定上游两项换行测试，实际桌面中英文字与 emoji 对照通过。
3. 初始 VM 状态目录过长导致 socket 路径拒绝；改为短的项目内 LIMA_HOME。首轮源码复制层级不符在应用补丁前停止。候选02 Go 全量命令退出0后，外围汇总器因下载提示混入 JSON 失败；保留原日志，核对所有测试 run/结束与包状态后继续 vet/race。候选03驱动识别下载诊断，仍检查完整事件集合和退出码。上述准备/汇总失败不当作产品通过，也未通过删断言或重跑挑结果消除。

MyGo 固定 `f58e5a0d8ba901996a2a7fc7a0172de3483e9fde`，Ghostty 固定库未更新。原路径、原始文件/上游测试 SHA、改动与 MIT 许可见 UPSTREAM.md、third_party/mygo/MANA_PATCHES.md。候选01/02原包、崩溃与截图均留在本地，不能交付为最终 Linux 候选。

## 候选03验收方法

源码指纹 `db33a575a5d0ffff2330f243ee894aee003eee6caffa51b7945502246f1b09d3`，由 HEAD、二进制补丁和50个未跟踪源码文件独立还原，再核对逐文件散列；没有复制主机配置或状态。实际 tar SHA `d00edf768dc2a18154da8bffff9a4a2097b098b64db91d2637f22332d75fb1b9`，主程序 SHA `89b0d168c64ce16331ba2a1b1a1fb3566bc405d2ab621fd766dce1c5ef78e2ce`，完整应用24,661,337 B。

校验 tar 文件集合/执行位/无链接越界、包内所有散列、ELF架构、target/channel/source；运行实际解压程序的双真实VT、通知/bell、自动diff、hunk/撤销及源/兄弟保护。隔离 HOME/XDG 检查 public-beta/native-ui/cache/logs 和旧 profile 哨兵。双窗口/项目标签各恢复两次，正文含中文/emoji，人工查看最终包截图。

从相同源码运行完整根模块 `go test -mod=readonly -p 1 -count=1 -timeout 40m -tags mana_bundled -json ./...`、root vet、SDK Linux/text测试与vet、SDK terminal、review/localization race。结果绑定包/源码 SHA，详细原始报告在本地构建目录；最终完成状态以[本轮执行记录](public-beta-progress-20261130.md)为准，不拿候选02的全量扩大为候选03已完成。

设备人工流程和运行依赖见[设备验收](public-beta-device-checklist.md)；软件使用无需 Go。Linux 初期仅 glibc/x86_64，不声明 Alpine/musl、ARM、所有发行版兼容或生产自动更新。


最终候选03结果：根模块763 PASS / 16 SKIP / 0 FAIL，完整run/结束集合匹配；SDK Linux/text共7项顶层测试零失败/跳过，根/SDK vet、terminal、review/localization race通过，实际包原生smoke、默认状态与4次恢复通过，源码保持。原始报告已在主机逐项核验并归档；虚拟机正常关闭，保留独立磁盘和所有失败批次。外层报告中的软件Mesa配置描述不等于硬件/OpenGL运行路径验收。
