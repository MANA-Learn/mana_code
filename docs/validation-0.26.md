# 0.26 SVG 实时预览

日期：2026-10-17。固定 Mayoi `119343b4458453c0a52f9bce8238fc5903cd9eff`，MIT 来源见 UPSTREAM.md。

SVG 以普通文本打开，可选择源代码/原生矢量分栏。解析跟随未保存缓冲，250 ms 去抖、单 worker、generation/版本及关闭文档检查。坏文本保留上一张成功图片；2 MiB 文本限额，尺寸须为有限正数且不超过 1,000,000 DIPs，保留小数。沿用 MyGo 的 SVG 子集，不声称浏览器完整 SVG 能力。文档内容、保存/回滚保护保持原逻辑。

针对性测试通过：初次打开、未保存尺寸修改、解析失败/修复、缩放命令、旧快照和关闭任务丢弃、大小/尺寸及小数验证、宏等待后台解析后缩放。截图检查发现最初画布为 0×0，修正分栏 stretch/basis 与画布 grow 后新增实际画布尺寸断言，图片可见。源与预览增加裁剪和分隔。

原生 smoke 增加 SVG 打开、未保存更新、Undo 与会话隔离；静态检查、完整应用、三平台构建及原生 smoke 结果完成后补记。0.24 三平台 CI 的独立监视目录夹具问题已由 e360d1b 修复：显式初始化 Git 并断言首次读取，重复三次通过，不修改生产超时或保护。

全模块 tagged vet 通过；三平台完整分发构建通过：Windows x64 19,362,562 字节（19.363 MB）、macOS arm64 17,866,756 字节（17.867 MB）、Linux x64 19,041,969 字节（19.042 MB），含原生库与许可证，低于 21 MB 上限。后两项为交叉构建。Windows 原生 smoke（build/0.26/native-smoke.json）全部 PASS，含新增 svg_native_live_preview 及原有终端/通知/自动 diff/hunk/恢复/Markdown/Vim 项。

冻结的完整应用测试为 build/0.26/mana-tests.exe，SHA-256 `5a4a539bfcf6406209dbc8d42ea2ce2c7341d35c74726c5d1a4077ee061fee30`，结果完成后补记。

该冻结快照在包目录及实际 Ghostty DLL 环境下完整应用测试全部 PASS（build/0.26/app-tests.log），包括修复后的主动刷新夹具。未包含下一批共享文档/编辑器分栏改动。
