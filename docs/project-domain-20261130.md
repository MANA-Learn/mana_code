# MANA Code 专用域名上线记录

2026-11-30，用户授权为已指向现有官网服务器的 `code.manatech.ai` 配置项目主页并申请证书。主入口为 <https://code.manatech.ai/>；原 <https://www.manatech.ai/manacode/> 与历史 Windows 下载保留兼容。源码运行、四目标下载准备状态及 11 章指南均保持。

## 配置

- 沿用现有自托管静态目录，新域名根路径直接映射项目主页。只新增 `code.manatech.ai.conf` 虚拟主机，不修改原有主站或其他虚拟主机。
- HTTPS 源站证书由 Let's Encrypt 签发，仅含 `code.manatech.ai`，ECDSA P-256，当前有效期至 2027-02-28 11:22:44 UTC。私钥只保存在服务器，不复制到本机或仓库。
- 源站仅启用 TLS 1.2/1.3；HTTP 请求跳转 HTTPS，ACME HTTP-01 路径单独保留供续期。隐藏文件和非公开脚本/配置等路径禁止访问。
- Cloudflare 新增唯一匹配 `(http.host eq "code.manatech.ai")` 的 Configuration Rule，名称 `MANA Code HTTPS origin`，SSL 设置为 `Strict`，状态 Active。其他子域名的加密设置保持。
- 原默认 HTTP 回源造成新站 HTTPS 重定向到自身。独立规则改为严格 HTTPS 回源后，公网 HTTPS 根路径直接返回 200，无循环；未关闭代理或降低证书验证。
- 页面 canonical、Open Graph URL 与图片地址改为新域名；中英文 README 的项目主页入口同步更新。

## 续期和验证

沿用服务器已启用并运行的 `certbot.timer`。新增 deploy hook `/etc/letsencrypt/renewal-hooks/deploy/60-mana-code-nginx`，只在 `RENEWED_LINEAGE` 等于本域名证书目录时，检查并重载当前实际提供服务的 Nginx。`certbot renew --cert-name code.manatech.ai --dry-run --run-deploy-hooks --non-interactive` 已 exit 0，模拟续期与重载通过。测试证书未替换生产证书。

直接源站 HTTPS 使用正常 CA 验证返回 200。公网 HTTPS 根路径返回 200，HTTP 跳转后返回 200；10 个静态资源逐字节与本地一致；HTML 仅存在 Cloudflare 既有邮箱混淆与解码脚本注入，准确解码这两处邮箱并去除该脚本后与本地逐字节一致，源站原始 HTML 散列一致。首次严格字节检查因此失败，识别该边缘转换后限定验证范围，未修改邮箱保护设置。原主站、项目旧地址和新旧域名下的三个历史下载链接均可访问。服务器既有其他虚拟主机及下载文件散列保持。

Chrome 在新域名完成中文、日文、英文切换：每种语言均存在 11 章指南、四个未开放下载按钮，无横向溢出或已加载图片失败。这是当前桌面浏览器检查；既有响应式验证见源码首发记录，本轮不扩展为真实手机测试。Go、应用构件、会话状态及上游源码未修改，不重复应用测试或 Go vet。

本机操作证据保留于被忽略的 `build/domain-code-20261130/`，包括证书签发、模拟续期、资源散列、浏览器检查及页面截图。不上传日志、SSH 配置或证书材料。

## 回滚保护

服务器备份位于 `/www/backup/manacode-domain-20261130/`，保留原首页、原有配置及下载散列基线、独立域名配置和变更记录。若需撤回新域名，应先停用本域名 Cloudflare 专用规则，再移除本次新增虚拟主机并对正确 Nginx 实例执行检查/重载；需要撤回 canonical 时从 `original-index.html` 恢复首页。证书与续期 hook 的移除单独处理，不删除其他域名的证书、续期任务或项目下载。仅撤回域名映射时无需删除共享静态目录。
