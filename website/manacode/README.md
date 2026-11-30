# MANA Code 产品主页

独立的无构建静态页面。主入口：https://code.manatech.ai/ ，原 https://www.manatech.ai/manacode/ 保留兼容。部署目标由维护者在仓库外配置；不在公开源码记录部署主机地址、登录身份或密钥。网站沿用自托管方式；专用域名使用独立 Nginx 虚拟主机，主站原有配置保持。域名、证书和回滚说明见[专用域名上线记录](../../docs/project-domain-20261130.md)。

## 文件与本地预览

- `index.html`、`assets/`：线上页面；中/日/英三语介绍、工作流、功能、真实截图切换、Beta 下载、FAQ 与 11 章使用指南。
- `assets/manual-i18n.js`：使用指南的日英固定文案；中文正文直接保存在 HTML，禁用 JavaScript 仍可阅读全文。必须在 `i18n.js` 前加载。
- `assets/i18n.js`：全页日语与英语文案；原始 HTML 提供中文及禁用 JavaScript 时的回退内容。只对本文件内的固定文案使用 HTML，不插入 URL 或外部内容。
- `preview.cjs`：仅供本地预览，`node website/manacode/preview.cjs website/manacode`，访问 `http://127.0.0.1:4178/`。
- `mobile-preview.html`：390×844 的 iframe 响应式检查入口，仅供本地验证，不上传。
- `installer.nsi`、`uninstall-files.nsh`：NSIS EXE 打包源；完整携带已验证的 36 个应用文件，另带 NSIS 许可及卸载程序。安装到当前用户目录，不请求管理员权限、不修改 PATH；卸载仅删除清单中文件，保留用户新增文件和独立状态目录。
- `validate-installer.ps1`：使用独立注册表/快捷方式名称的 QA 安装包验证入口；安装路径强制限制在本仓库 `build/`，拒绝覆盖旧目录。

发布时仅上传 `index.html`、`assets/` 与独立准备的 `download/`，不上传本说明、打包源、测试脚本、密钥或状态。部署产物保留于被 Git 忽略的 `build/manacode-site/`。

## 设计与来源

2026-10-24 实际读取 [MANA 官网](https://www.manatech.ai/) 及其 `mana-assets/7437da50becf/site/site.css`，参考黑白配色、浅灰网格、大留白及圆角导航。参考 [Zed](https://zed.dev/) 与 [Warp](https://www.warp.dev/) 的产品展示和下载信息组织；未复制其源码、图片或文案。页面 HTML/CSS/JS 与标志 SVG 为本项目编写，无外部字体、脚本或分析服务。

产品能力以仓库 README、product-overview 与 windows-local-candidate 为依据。首屏为明确标注的工作流示意；真实截图复制自本仓库 `docs/images/prototype-0.35-project-rail.png`、`prototype-0.41-combined-stage.png` 与 `prototype-0.6-markdown-vim.png`，注明早期开发版本，不冒充 0.42 当前二进制截图。

打包工具为 [NSIS 3.13 官方下载](https://nsis.sourceforge.io/Download)，2026-10-24 从官方 SourceForge 分发地址 `https://downloads.sourceforge.net/project/nsis/NSIS%203/3.13/nsis-3.13.zip` 获取，ZIP SHA-256 `ba63dffc4410ee89193e1cb5a41989991bd77c61068da17e3156d136b7b0b3d8`，原工具仅在 `.tools/nsis/`。采用 zlib 压缩，保留原引擎许可 `NSIS-LICENSE.txt`。未导入新的 Mayoi/MyGo 产品源码，现有产品二进制、来源与许可证逐字保持。

编译命令（PowerShell，NSIS 放在 `.tools/nsis/nsis-3.13/`）：

```powershell
$payload = (Resolve-Path 'build/windows-local-main-20261024-150503/MANA Code').Path
$output = Join-Path $PWD 'build/manacode-site/download/MANA-Code-0.42.0-beta.1-Windows-x64-Setup.exe'
& .tools/nsis/nsis-3.13/makensis.exe /INPUTCHARSET UTF8 "/DPAYLOAD=$payload" "/DOUTPUT=$output" website/manacode/installer.nsi
```

换入其他 payload 时必须重新核对完整文件清单、生成对应 `uninstall-files.nsh`、复验散列和安装/卸载/native smoke；不能仅替换 MANA.exe。下载的 ZIP 保持原包，不重写包内历史文档；网页及本记录补充后续公开 Beta 状态。

## 首次发布与验证

2026-10-24 23:49 JST 发布。用户在本聊天明确授权公开主页和 Windows 下载；此前其他批次“仅本地交付”的决定保留为历史，不再限制本次公开 Beta。系统签名、生产自动更新、Mac/Linux 下载均未开启。

| 项目 | 结果 |
| --- | --- |
| 产品基线 | main `76577d350a2d3c240e6bbd359e8e597fcd5bd1e2`，版本 `0.42.0-beta.1`；原 MANA.exe SHA-256 `e6af8ab5bd68119f3b7878d49072457dcf77bbdbe4cd5f8a81444f32ed6132ea` |
| EXE | 10,467,322 字节；SHA-256 `98854a3ee2ed0bbebd8500fb9098e43f9bbdd5a7a91d0aa359441dd041abe01a`；Authenticode `NotSigned` |
| ZIP | 原候选 10,995,018 字节；SHA-256 `366742df4ff0d1e831f062eb8145940d3dbfe575e42f9babdb05f69aa7f1b5cc` |
| 安装文件 | 36 个原应用文件逐个散列一致；加安装器许可/卸载程序，完整安装 25,299,431 字节，小于 30 MB |
| 安装验证范围 | 独立 QA 注册表与快捷方式名称；除这两组名称外与公开安装器源码一致。不是对已有用户安装的覆盖测试 |
| 原生运行 | 从 QA 实际安装目录运行现有 `--smoke-report`，PASS；双 Ghostty、真实通知、自动 diff、hunk、源/兄弟保护等原生场景通过；未发送付费模型请求 |
| 卸载 | QA 登记/快捷方式/应用删除通过，新增用户文件保留，独立状态目录保留；未覆盖或删除原用户安装 |
| 网页 | 浏览器桌面、390px iframe 手机布局、截图切换、FAQ；JS 与预览脚本语法检查 |
| 线上 | 页面、EXE 返回 HTTPS 200；服务端 ZIP/EXE SHA-256 一致；公网实际下载 EXE 后再次核对散列一致 |

本地证据：`build/manacode-installer-validation-20261024-smoke/installer-validation.json`、`native-smoke.json`、`build/manacode-site/download/SHA256SUMS.txt`、`build/manacode-public-download-check.exe`。首次部署目标为空；不涉及其他站点、应用数据、生产 feed/key、Git 提交或推送。Go 源码未变，此批未重复 Go 全量或 vet；既有产品测试证据不扩展范围。

后续部署先备份目标中已有文件，上传到临时 staging 并校验，先放 `download/` 和 `assets/`，最后原子替换 `index.html`。不得递归删除现有 download 或用户数据。SSH 密钥通过已有独立部署位置使用，不复制进本项目。

## 三语与浏览器语言更新

已在现有服务器发布日语、英语及中文切换。导航提供「日本語 / English / 中文」，手机布局将语言按钮放在导航第二行；手动切换不刷新页面，同时更新 `html.lang`、标题、description/Open Graph 文案、可访问名称与当前截图说明。

语言优先级：有效的 `?lang=zh|ja|en` → 本站保存的手动选择 `mana-code-site-language` → `navigator.languages` 中首个支持的语言 → 英语。`navigator.language` 用于浏览器偏好列表不可用的情况。`zh-CN`、`zh-TW`、`zh-Hant` 等归为中文，`ja-JP` 归为日语；此中文版本为简体。存储被禁用时仍可切换，当前选择保留在 URL，长期记忆依赖浏览器允许本地存储。

分享链接：[中文](https://www.manatech.ai/manacode/?lang=zh) · [日本語](https://www.manatech.ai/manacode/?lang=ja) · [English](https://www.manatech.ai/manacode/?lang=en)。无语言参数的主页按上述偏好规则选择。真实应用截图与代码/CLI示例保留原始内容，不把翻译后的网页视为已切换应用语言。

验证：生产语言选择函数在 Node VM 中通过 13 组输入（地区/脚本标签、偏好顺序、缺失偏好列表、不支持语言、手动记忆、链接覆盖、无效值和存储拒绝）；浏览器完成三语切换、切回中文及不带语言参数重新打开后的手动偏好恢复，日英桌面/390px iframe 手机布局通过。部署后日英标题/主文案、语言按钮与资源可访问；线上原 EXE/ZIP 服务端校验保持。此轮只修改网页，不改 Go、安装包或会话数据，不重复产品原生/Go 全量测试。

部署归档 `build/manacode-i18n.tar.gz` SHA-256 `9fae7b29e7eca610aa3bdb145f4c74c88c7ce6c57402e38fd3f2fa3f347701ad`；原页面及 assets 备份位于服务器 `/www/backup/manacode-i18n-9fae7b29/`。新 CSS/脚本使用版本查询参数避免旧浏览器缓存。只更新 index.html、style.css 并新增 i18n.js，下载目录保持。

## 官网使用指南补充（2026-11-08 编写，2026-11-09 已发布）

主页新增 `#guide`，桌面导航和首屏均有「使用指南」入口，手机可从首屏进入。11 章涵盖产品用途、安装与演示、项目/隔离会话、Agent/终端、提醒、审阅/暂存/提交、回退、编辑/快捷键、SSH、设置/状态/升级、故障反馈。前两章默认展开，其余使用原生 details/summary，键盘与禁用 JavaScript 时仍能阅读。沿用中/日/英语言偏好和切换，切换保留章节展开状态。

内容依据本仓库 README、`docs/user-manual.md`、`docs/product-overview.md` 与既有公开下载信息编写，保留英文操作名称。公开范围明确为 Windows x64 `0.42.0-beta.1`；不把本地 beta.2 / macOS Alpha 当作官网可下载构件，不修改原下载链接。无新上游代码、外部字体、服务或追踪脚本。

本轮发布清单仅为 `index.html`、`assets/style.css`、`assets/i18n.js`、新增 `assets/manual-i18n.js`；`site.js`、截图和下载文件无需替换。新资源查询参数为 `20261108-guide`。先备份服务器同名文件，再在 staging 校验，先部署脚本/样式，最后原子替换 index；不得递归删除 assets 或 download。

此前部署因当前 Mac 未保存主机公钥而停在主机校验阶段。2026-11-09 用户添加本机公钥，并从服务器控制台提供 ED25519 主机指纹 `SHA256:fBO0mkZM/K+Khb/QQLzOiRr96aO/kmrgtbVWnNvnJC4`；实际获取值一致，使用指定 known_hosts 与 `StrictHostKeyChecking=yes` 登录成功，未关闭主机校验。

本地验证（2026-11-09）：系统已安装 Chrome 的无头浏览器完成 1440 / 1024 / 768 / 390 / 320px × 中 / 日 / 英共 15 组，逐章打开、页面及指南横向溢出、JS 错误、语言切换与展开状态保留、刷新后偏好恢复、既有截图标签通过。另以关闭 JavaScript 的浏览器验证首屏入口、原生章节展开和锚点；HTML ID 唯一性、资源路径及三个脚本语法通过。人工查看英文桌面及日文手机截图。修正原首屏背景伪元素在手机多出的 12px 横向溢出。浏览器是本机 Chrome，不将它视为所有浏览器或真实手机实机验证。

证据位于被忽略的 `build/manacode-guide-validation/`：`results.json`、桌面/手机三语截图、`check.cjs`、`nojs.cjs`。完整矩阵运行已到最后无脚本阶段；该阶段自动点击曾因平滑滚动超时，改用减少动态效果的浏览器配置后单独通过，不把失败运行本身记为全量成功。四文件部署包 `manacode-guide.tar.gz` 与 `SHA256SUMS.txt` 已准备，只含页面、两份语言脚本、样式及清单，不含下载、用户数据或密钥。

线上发布验证（2026-11-09）：先上传至 `/www/backup/manacode-guide-20261109-24c19952/staging/`，逐文件 SHA-256 校验，通过后将原同名文件备份至 `/www/backup/manacode-guide-20261109-24c19952/original/`；保留原属主与 0644 权限，先部署三份资源，再原子替换首页。`before.json` 与 `published.json` 保留前后记录。既有下载目录的所有普通文件散列前后一致。仅发布四份网页文件，不上传构件、不改 Nginx、不提交或推送 Git。

公网 HTTPS 下载四份网页文件后逐一核对 SHA-256，与本地清单一致；原 EXE / ZIP / SHA256SUMS 均 HEAD 200。公开站点 Chrome 桌面 1440px 与手机视口 390px × 三语共 6 组通过：11 章节存在、章节可展开、语言切换有效、无页面脚本错误与横向溢出。证据：`build/manacode-guide-validation/online-results.json` 及线上截图；该验证为浏览器视口检查，不代替真实手机设备验证。

线上入口：[中文使用指南](https://www.manatech.ai/manacode/?lang=zh#guide) · [日本語](https://www.manatech.ai/manacode/?lang=ja#guide) · [English](https://www.manatech.ai/manacode/?lang=en#guide)。
## 0.43 四目标本地准备（2026-11-30，未部署）

用户已批准 Windows x64、macOS Intel/Apple Silicon、Linux x64 的统一公测开发。新增 `#beta-download` 四目标卡片、分平台安装/状态/升级/限制说明和 `assets/beta-i18n.js`，沿用中日英切换、旧 11 章指南与历史 Windows 下载。所有新按钮为明确的禁用“准备中”；尚无新包公开可下载声明。旧下载路径及原 `installer.nsi` 保留。

本地 Chrome 无头浏览器完成三语×1440/1024/768/390/320px 共15组，四卡片/禁用状态、Linux 范围、语言切换与记忆、锚点、旧11章、无脚本回退及无横向溢出/脚本错误通过。已查看中文桌面/日文手机视口截图；这是浏览器视口验证，不代替手机设备。证据位于 `build/public-beta-20261130/SITE-VALIDATION.json` 与 site-*.png。未部署，最终实际包截图/下载散列/反馈渠道/签名状态仍待冻结后补齐。

新增 `beta-installer.nsi` 与 `prepare-beta-installer.py`：从已校验 Windows beta payload 生成精确卸载清单和 NSIS 参数，版本化安装目录/快捷方式/注册表，拒绝非空目标，保留用户新增文件及状态。它们是开发工具，不上传网站。已在 Mac 使用 .tools 内按官方 INSTALL 文档构建的 NSIS3.13 本机编译器生成实际 Setup.exe，当前 installer-inputs-04 编译exit0/零警告，10,470,204字节，SHA `afe87d0f41e14b84d4e31d108ead3425e811e831effde230ad41d68f3248fc38`；未做 Windows 安装/卸载或已公开下载声明。旧 QA 安装验证脚本写死历史名称，不能直接用于新包。

该本机编译器源码来自官方 `nsis-3.13-src.tar.bz2`，SHA `a8ffe024602d46b6d766f9e1ce30c324ad2a24daeacd3efc2642d436a0c157ac`；Windows stub/插件复用前述官方3.13 ZIP及其固定散列。SCons4.10.0只装在项目 .tools。按 INSTALL 使用 SKIPSTUBS/PLUGINS/UTILS/MISC=all 与 install-compiler，显式 VERSION/VER_MAJOR/VER_MINOR/VER_REVISION；编译时 NSISDIR 指向该官方资料目录。Windows准备工具记录的 `/D`/`/INPUTCHARSET` 选项在 POSIX 需转为 `-D`/`-INPUTCHARSET`，实际命令与编译器SHA见本地 COMPILED.json。NSIS许可随安装器携带，不把它描述为系统签名。

2026-11-30 本地公测页面补充：`assets/beta-linux-x11-editor.png` 来自候选03实际 Linux tar 的恢复截图（1280×795，未重绘/拼接），只含隔离 Alpha 演示正文与中文/emoji，无个人终端提示符。页面三语图注明确 Ubuntu 24.04.5 / Xfce X11 虚拟桌面及未覆盖 Wayland/物理GPU/输入法；不将截图说成新公开下载或所有Linux环境通过。新版准备卡片仍关闭，旧下载与11章使用指南保留。新增素材的浏览器复核另记 SITE-VALIDATION-02.json；没有线上部署。


## 源码优先首发（2026-11-30）

用户授权README补充项目初衷、推送并公开GitHub源码、更新现有官网；本轮不新增安装包下载。首页以GitHub源码为主入口，补充中日英开发初衷、23–26MB完整应用体积口径及源码运行命令。低内存与大文件响应作为优化方向，不把历史帧处理指标误称十万行文件打开耗时，也不声称其他编辑器必然需要1GB。已有Windows下载明确标为历史，0.43四目标按钮保持关闭。

发布采用现有自托管站点：使用用户既有ED25519指纹验证部署主机，静态文件先独立staging/散列校验、备份旧文件、资源先行、首页最后原子替换；保留原属主/权限和整个download目录。只上传index.html及所需assets，不上传源码文档、安装器脚本、密钥或状态。完整执行与在线核验记录保留在忽略的build/source-launch-20261130目录，成功与否以实际报告为准。


源码首发上线结果：仓库已Public，首发源码3690cf3已匿名HTTPS克隆／编译验证。本地15组与线上6组浏览器检查通过，公网11个静态文件SHA一致，服务器3个旧下载散列保持且HEAD可达。只替换index、beta-i18n、i18n、style及Linux演示截图5个变化文件，备份批次manacode-source-20261130-ef446485f7。具体失败观察、证据口径和范围见[源码首发记录](../../docs/source-release-20261130.md)。
