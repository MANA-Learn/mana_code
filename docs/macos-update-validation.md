# Intel Mac 实际自更新验证

2026-10-22 Intel Mac实际自更新/重启通过：用户返回完整 Native macOS signed update/relaunch PASS。报告目录 `/private/var/folders/v9/djcvb6692pq81ndbdyzfvlt80000gn/T/mana-mac-update-25243540`；PID12270→12429，版本0.42.1，feed与归档下载各1次，passed=true。原生更新窗口、脏缓冲阻止退出、取消保留、保存后重启、状态锁释放均为true；驱动确认文档/会话恢复及源/兄弟快照保持，工具确认完整分发逐文件核对及独立进程组清空。依据用户实机输出，不是交叉编译推断。此前“Mac实际更新待验”由本结果补充；不扩大为Apple签名公证、公开更新服务、物理点击或全部Mayoi性能通过。

2026-10-22：普通完整 `.app` 的用户实机 smoke 和 `open` 启动已通过，记录在 [Intel Mac 验证](macos-intel-validation.md)。本项单独验证运行中的 `.app` 被签名更新包替换并重启；现已收到用户实机完整 PASS。

## 实现与本地证据

继续复用固定 MyGo `f58e5a0d8ba9` 的签名归档、下载、安装、原生更新窗口和重启实现，不导入或替换新的上游更新引擎。既有 `cmd/mana/update_smoke.go` 仅在 `mana_update_smoke` 标签下允许独立 `install/MANA Code.app/Contents/MacOS/mana` 布局，Windows 独立安装目录检查保持。普通产品不包含该驱动，也不配置本测试渠道。

新增 MANA 自有 `internal/updatetest/macprobe` 独立工具。在 Mac 绑定包中固定的 `127.0.0.1` 地址，端口不可用时在启动应用前退出。验证包只含临时测试公钥与签名包，私钥不写入包或仓库，没有公网发布或模型请求。

工具把自带旧 bundle 复制到新的系统临时目录，调用既有诊断驱动，经原更新窗口同一处理器安装 0.42.1。验证未保存内容阻止重启、取消保留、保存后新 PID、新版本及保存文档/两会话恢复；源与兄弟会话快照保持。最后核对完整目标文件集合和每项 SHA，包括终端库、元数据及许可，确认新进程正常退出回调和本次独立进程组清空。超时/失败只清理自己创建的进程组，报告和测试状态保留。

本地工具三项签名防篡改、完整安装集合、保护证据缺失测试通过；诊断目录布局一项测试（七子场景）通过，根应用带诊断标签的 `go vet ./...` 及 Darwin 工具 vet 通过。Windows 原有实际更新 E2E 再次通过：`build/self-update-real-577011148`，PID 5292→37280，0.42.0→0.42.1，feed/download 各一次，21.676秒。测试通过的是 Windows 实际路径及可本地运行的协议检查，Darwin 编译不代替 Mac 运行。现有普通 Windows 程序另跑原生 smoke 通过（build/mac-update-followup-native/native-smoke.json）；程序 SHA 与此前 3F996B74…C6FF2AB 完全相同，未重新替换普通产品。包装脚本 Bash 语法检查通过。

## 测试包与操作

本地包：`build/mac-update-validation-20261022-001400/MANA-Code-Intel-Mac-20261022-001400-Update.zip`，23,671,244字节，SHA256 `C8565A10D95B224D33109D5DB3DE461BB0BBC59A004D20DA49DEDF39E1F42D5B`。43个 ZIP 文件逐项读回核对内容与 Unix 执行权限。包包含旧应用、完整更新归档和独立工具，大小不是单份产品安装体积。

将整个 ZIP 复制到 Intel Mac 并解压，在该目录运行：

```sh
bash ./test-update-macos.sh
```

无需 Go 或额外安装模型工具。本包已在用户Intel Mac通过，无需重复测试。后续若排查失败，提供目录内 `process.log`、`report.json` 或 `report.json.progress.json` 中存在的文件。系统阻止运行时保留提示原文，无需修改系统安全设置。

该包使用测试签名，尚未完成 Apple 签名/公证；通过也不等于公开更新服务或物理鼠标点击验收。普通产品、此前已测 ZIP 和用户项目不被替换。此前完整应用431项回归保持其源码快照范围，本轮没有将局部新增测试冒充重新全量回归。
