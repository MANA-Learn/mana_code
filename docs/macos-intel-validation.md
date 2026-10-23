# Intel Mac 原生验证

更新：2026-10-23。当前待验项见[未完成清单](remaining-work.md)。旧裸程序失败、目录身份修复和逐批包散列完整归档到[历史快照](history/before-current-audit-20261023/docs__macos-intel-validation.md)，不继续显示为当前Mac启动/菜单待办。

## 已收到的实际结果

- 完整.app包MANA-Code-Intel-Mac-20261021-220603-SCM-Startup：40项校验OK，原生smoke PASS，随后open正常启动，初步功能可用；报告mana-code-smoke.Sbkf7P。单次diff736/736ms仅功能观测。
- 独立实际签名更新/重启：mana-mac-update-25243540，PID12270→12429，版本0.42.1；保存/取消/脏退出保护、文档/会话恢复、源与兄弟快照、完整分发核对和进程退出通过。
- 用户确认正常.app中的中文组合/选词/取消、保存撤销，以及顶部菜单和⌘P/⌘S/⌘⇧P通过。
- 完整性能包16入口/21场景/252样本覆盖PASS。SCM状态帧有明确差距，见[Mac性能结果](macos-performance-results.md)。只有新的[SCM调用栈诊断](macos-scm-profile.md)计时已返回，四个CPU表及最终诊断PASS已收到，原始profile尚未取得，其他本地任务继续。

依据用户终端输出和明确人工确认。未取得本轮完整environment.txt/原始性能样本，不声称独立读取Mac磁盘或确认新的系统版本；之前环境为Intel/macOS15.7.9。

## 尚未确认

截图附件粘贴因未安装Claude Code而未测，无需为此安装；其他系统手势、完整视觉交互和外部SSH未逐项验收。Apple Silicon/Linux设备、Apple签名/公证和公开更新渠道仍待完成。自动smoke不扩大为所有人工场景通过。

## 后续包的复现

需要新一批Mac验证时，保留完整目录（.app、终端库与全部许可），在包目录运行：

```sh
bash ./test-macos.sh
open "./MANA Code.app"
```

脚本兼容完整.app/旧平铺布局，在独立系统临时目录建立演示仓库/状态，仅本地演示和已有CLI版本探测，不发起模型请求。返回实际PASS/失败与报告目录；旧包无需因为文档整理重跑。人工检查仍按实际执行范围记录。
