# 首次准备 macOS 公开分发

更新：2026-11-30。用户确认尚无 Apple Developer ID；当前 Intel/M 芯片包均只作为未签名本地候选。开发、设备测试与账号开通可并行，不自动付费、创建生产身份或上传公证。

## 需要本人完成的账号步骤

1. 准备启用双重认证的 Apple Account，选择个人或组织加入普通 **Apple Developer Program**。若以已有合法公司主体维护 MANA，可考虑组织账户；组织需法人实体、D-U-N-S 等资料，不能把品牌名当作个人法定姓名。普通计划当前为每年99美元，地区价格/税费以 Apple 实际结算为准；本项目不需要企业内部发行计划。[Apple 入会说明](https://developer.apple.com/help/account/membership/program-enrollment/)
2. 本人完成协议、身份核验及付款。不要在聊天或仓库提交密码、验证码、身份证明、支付资料或私钥。
3. 入会可用后，由 Account Holder 创建 **Developer ID Application** 证书，在选定签名 Mac 的钥匙串中保管相应私钥。当前发 `.app` ZIP，不额外申请仅用于 `.pkg` 的 Developer ID Installer。证书创建与安装按 [Apple 证书步骤](https://developer.apple.com/help/account/certificates/create-developer-id-certificates/) 操作。

## 项目侧接续工作

当前开发机可用性先用只读命令核对，不因尚未入会而反复生成 CSR/证书：

```text
security find-identity -v -p codesigning
xcode-select -p
xcrun --find notarytool
xcrun --find stapler
```

需要的开发工具缺失时，按 Apple 当前分发文档准备相应 Xcode 工具；账号登录/双重认证由本人在 Apple 官方界面进行。签名材料不用复制到 Windows，也不要求每个 Mac 架构分别购买会员。

证书就绪后，我方工作为：冻结构件 → 使用同一团队身份签署包内原生库及应用、按需要启用 Hardened Runtime → 验签与实际启动 → 通过 notarytool 提交 → 查看结果/日志并取得 Accepted → 给应用 stapler 票据 → 重新封装 ZIP → 核对最终散列和下载件。公证是 Apple 的软件安全检查流程；这轮仍是官网分发，不以其代替 App Store 上架流程。[Apple Developer ID 与公证说明](https://developer.apple.com/developer-id/)

本项目还须注意：

- Go 主程序与 Ghostty .dylib 都在验证范围内。先测试最小所需权限，不预先添加关闭库验证等宽泛 entitlement 来掩盖问题。
- 不在应用封口签名后直接修改 .app 内的说明、元数据或库。构建原始程序哈希与签名后最终程序/ZIP哈希分开记；现有 BUILD-INFO 的构建阶段哈希不能冒充签名后字节。
- 签名/公证会产生新的分发字节，原始未签名候选保留；最终包重新检查许可、体积、SHA、Gatekeeper 正常路径和两架构原生运行，不拿当前 unsigned smoke 直接扩大成签名版通过。
- 公证凭据保存在本机受保护的凭据存储，执行日志不含密钥/密码。本地构件、源码和会话状态均不因账号开通而自动上传；提交 Apple 的范围只限明确选择的发行构件。

开发测试暂时不需要购买会员。官网公开下载是否等待证书/公证，或先提供明确标注的未签名测试包，在冻结构件及正常系统打开体验可审阅时集中决定；不指导关闭全局 Gatekeeper。
