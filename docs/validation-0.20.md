# 0.20 随包原生库与体积

日期：2026-10-17。Mayoi 固定 `119343b4458453c0a52f9bce8238fc5903cd9eff`，MyGo 固定 f58e5a0d8ba9，MIT 原文随包保留。全部基线迁移继续，不发起逐版本验收。

正式构建启用 `mana_bundled`，只替换 terminal library 缺库后的开发下载函数，查找顺序及库加载保留。构建脚本始终附带并核对原生库 SHA-256；运行时缺失时提示恢复 MANA 分发。默认未标记的 Go 开发构建继续上游下载路径。依赖包 tagged 回归通过：缺库不发 HTTP 请求，显式 MYGO_GHOSTTY_VT 路径保留。原有源码与 MIT 保留，提取的默认下载函数未改逻辑。

相同 Go 1.27.2、Windows amd64、strip/trimpath 参数下，仅切换该配置，可执行文件从 18,711,040 降为 16,840,192 字节，减少 1,870,848 字节。UI 与主包内联保持默认；不以关闭编译优化换体积。帧基准在完整测试并行时采集，受负载影响，仅作检查，不用于宣称帧性能提升。

三平台完整分发构建通过，含原生库、运行说明、来源摘要与完整许可证：Windows x64 19,108,808 字节（19.109 MB）、macOS arm64 17,643,210 字节（17.643 MB）、Linux x64 18,797,431 字节（18.797 MB），低于 21 MB 检查值。后两项为交叉构建。

Windows 原生 smoke 全项通过（build/0.20/native-smoke.json）：双 Ghostty 终端、真实 bell/notify、前后台自动 diff、编辑保存/撤销、hunk、组回退与恢复、Markdown/Vim、主题设置保留运行终端。只探测 `codex --version`，未请求模型。

`go test -tags mana_bundled ./... -count=1 -timeout=10m` 全部通过，含 opt-in 实际 Ghostty 内存连接回归：cmd/mana 184.433 秒、sourcecontrol 208.427 秒、workspace 359.795 秒。根模块 tagged vet 和 terminal 包 tagged vet 通过。未标记 editor/keymap 测试通过；依赖包 tagged 缺库回归与 vet 通过。外部 SSH 主机、macOS/Linux GUI/IME 仍无实机验收记录。
