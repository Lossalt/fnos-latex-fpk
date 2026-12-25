# 飞牛 LaTeX（fnos-latex）

把 [TeXlyre](https://github.com/texlyre/texlyre) 静态 PWA 封装为飞牛 fnOS 原生 FPK 的应用（**B1 路线**）。不使用 Docker：前端是运行在浏览器中的 TeXlyre，后端只有一个纯 Go 编写的静态文件服务，经 fnOS 统一网关 `/app/fnos-latex` 提供服务。

> 这是把 TeXlyre 以原生应用形式带到 fnOS 的第一阶段。B1 不提供服务器端文档存储、账号或同步，文档只保存在当前浏览器中。

## 当前验证状态

本 README 对应 0.1.1；最终发布内容与包校验值以 Release 说明和 `SHA256SUMS` 为准。

- 已在本机完成：Go 单元测试与本机 E2E（启动/停止/状态、Unix Socket、静态服务、缓存与跨源隔离头）；用**真实 TeXlyre 构建产物**（`build/texlyre-www`，4875 个文件、表观约 1.12GB，见 `build/texlyre-meta.json`）打包 x86 / arm FPK；检查包条目、`manifest.checksum == md5(app.tgz)`、`SHA256SUMS`。
- 前端构建方在本机用 Playwright Chromium 对同一静态产物做了**拦截所有外网请求**的 E2E：导入中文模板 `ctexart` → XeLaTeX（BusyTeX）编译 → 下载 2 页 PDF（545 个汉字、字体全嵌入、无缺字）；本地构建脚本会把结果记录在 `build/texlyre-meta.json` 的 `chinese.browserTest`（`build/` 不提交）。
- 已在 **fnOS 1.2.1202（x86）真实设备** 上完成 0.1.0 安装：应用状态为 running；通过本机 Unix Socket 入口在 Chromium 中打开 TeXlyre v1.0.0，使用本地模板库导入「中文排版示例（ctexart + XeLaTeX）」，BusyTeX XeLaTeX 编译成功并显示 2 页中文 PDF（545 个汉字，截图见 `docs/screenshots/fnos-app-compile.png`）。模板库页面可正常读取随应用分发的 `examples/templates.json`。
- **未在真实设备验证**：已登录态下的 fnOS 统一网关/桌面 iframe 入口（无登录态访问 `/app/fnos-latex/` 返回 `invalid token`）、桌面图标、开机自启动、升级与卸载、arm 真机；默认产物未签名（`fnpack --nosign`），可选证书签名流程也未实跑。
- 0.1.1 在 0.1.0 基础上新增 **HTTP 访问提示条**：通过纯 HTTP 打开时，页面顶部会显示红色提示并要求改用 HTTPS；不提供 HTTP 下的 Web Crypto 兼容模式。该提示条已在本地 Chromium 中验证（HTTP 显示、localhost 安全上下文不显示，提示脚本通过 `scripts/build-texlyre.sh` 自动注入）；0.1.1 尚未在 fnOS 真机安装验证。
- 安装时若通过应用中心命令行安装，fnOS 对未签名包可能返回 `10900`（需要先确认未验证应用安全提示）；当前 `fnos-cli` 0.6.1 没有 `--signature-confirmation` 参数。推荐在应用中心界面按提示继续，或使用带确认能力的安装 API。

![fnOS 1.2.1202 真机上 TeXlyre 中文模板经 BusyTeX XeLaTeX 编译后的 2 页 PDF](docs/screenshots/fnos-app-compile.png)
- 本次本地最终构建（fnpack 1.3.4，未签名）产物与校验值见文末[本地验证记录](#本地验证记录)。

## 功能与范围（B1）

- 桌面应用入口与 fnOS 统一网关集成，应用名 `fnos-latex`，网关路径 `/app/fnos-latex`。
- 独立 Go 二进制 `fnos-latex-server` 只监听 Unix Socket（默认 `$TRIM_APPDEST/app.sock`），不监听 TCP 端口。
- 静态提供 TeXlyre PWA（`www/index.html` 及资源），支持 SPA 回退、正确的 MIME、HEAD/GET、防路径穿越、不列目录。
- 默认发送 `Cross-Origin-Opener-Policy: same-origin`、`Cross-Origin-Embedder-Policy: require-corp`、`Cross-Origin-Resource-Policy: same-origin`，并为 JS 提供 `Service-Worker-Allowed: /app/fnos-latex/`。
- 应用日志与 PID 位于 `$TRIM_PKGVAR`（默认 `/var/apps/fnos-latex/var`），服务由 `cmd/main start|stop|status` 管理，不依赖 systemd。

不在 B1 范围内：服务端文件/文档存储、用户账号、云同步、共享空间、数据库、Docker、TeX Live 服务器端编译。文档编辑、编译和预览均在浏览器内由 TeXlyre 完成；具体支持的功能、引擎和模板以上游版本和应用内实际界面为准。

## 目录结构

```text
.
├── manifest                 # FPK 元数据（版本/平台/入口）
├── config/
│   ├── privilege            # 运行用户与组（run-as=package）
│   └── resource             # {}：B1 不申请文件访问等资源
├── wizard/                  # 空目录，占位保留（打包时保留）
├── cmd/                     # 生命周期脚本 main + 8 个回调
├── server/                  # Go 静态服务与测试
├── app/
│   └── ui/
│       ├── config           # 桌面入口 / 统一网关
│       └── images/          # 入口图标 64/256
├── ICON.PNG / ICON_256.PNG  # 应用图标
├── VERSION                  # 构建版本来源
├── examples/                # 中文模板示例（ctexart）与模板库 templates.json
├── patches/                 # 对固定版本 TeXlyre 的少量补丁
├── scripts/                 # 前端构建、打包、图标生成、本机验证脚本
├── web/                     # HTTP 非安全上下文提示条脚本（构建时注入前端）
├── .github/workflows/       # tag 触发构建并发布 Release
└── build/                   # 生成物（git 忽略）
    ├── texlyre-www/         # 前端产物
    ├── texlyre-meta.json    # 前端构建元数据
    └── texlyre-test/        # 前端验证证据（PDF、截图、result.json）
```

`vendor/`、`.cache/`、`build/`、`dist/`、`app/www`、`app/bin` 都是生成/下载内容，不提交到 git；`scripts/build-texlyre.sh` 会获取固定版本（v0.15.0，commit `323467e6`）的 TeXlyre 并应用 `patches/`，`scripts/build.sh` 会把 `build/texlyre-www` 复制进打包临时目录的 `app/www`。`examples/` 与 `patches/` 是源码，随仓库提交。

## 安装

从 [GitHub Releases](https://github.com/Lossalt/fnos-latex-fpk/releases) 下载与设备架构对应的包：

| 包 | 适用架构 |
| --- | --- |
| `fnos-latex-<version>-x86.fpk` | x86_64 |
| `fnos-latex-<version>-arm.fpk` | arm64 |

最低系统版本为 `os_min_version = 1.1.3100`（见 `manifest`）；低于此版本请先升级 fnOS。

1. 下载 `.fpk` 与同版本的 `SHA256SUMS`，在校验前不要安装来源不明的包：

   ```bash
   sha256sum -c SHA256SUMS
   ```

2. 在 fnOS 的 **应用中心 → 手动安装** 中选择该 `.fpk`。这是官方文档给出的本地安装入口，不同版本界面可能略有差异。出现「未经验证应用安全提示」时，核对 SHA-256 后再继续安装。
3. 可选命令行安装（可能受未签名确认限制）：

   ```bash
   appcenter-cli install-fpk fnos-latex-0.1.1-x86.fpk
   # arm 设备替换为 arm 包
   ```

   若命令返回 `10900` 或提示需要签名确认，说明 CLI 没有提交应用的 `signatureConfirmation`，请改用应用中心界面手动安装；CLI 0.6.1 没有 `--signature-confirmation` 参数。
4. 打开桌面上的「飞牛 LaTeX」，或者访问 fnOS 网关地址 `http(s)://<fnOS>/app/fnos-latex/`（协议、端口随你的 fnOS 配置而定，登录状态由 fnOS 提供）。网关入口需要登录态；未登录时会返回 `invalid token`。

**签名提示**：默认 Release 为 `--nosign` 构建，fnOS 可能提示「未经验证应用安全提示」。请只从本仓库 Release 下载并核对校验和。启用签名后 Release 说明会注明「已签名」；没有证书的有效签名包不能通过开发者中心上架审核。详见[构建与发布](#构建与发布)。

> 0.1.0 已在 fnOS 1.2.1202 x86 上安装并启动；0.1.1 的 HTTP 提示条仅在本地验证，尚未在真机安装。已登录统一网关、桌面 iframe、升级/卸载仍未验证，见[当前验证状态](#当前验证状态)。若安装失败，请附上 fnOS 版本、架构和错误截图/日志反馈。

## 访问地址与浏览器要求

- **必须使用安全上下文（HTTPS）**：从 fnOS 桌面图标/应用中心进入，或使用 fnOS 的 HTTPS 入口（默认 `https://<fnOS>:5667/`，自签证书需先在浏览器中接受/信任），或使用你配置的 HTTPS 反向代理/域名打开应用。网关登录态由 fnOS 提供，路径仍是 `/app/fnos-latex/`。
- 直接以 `http://<fnOS>:5666/app/fnos-latex/` 等 HTTP 地址打开时，Chrome/Edge 等浏览器会禁用 Web Crypto；此时创建访客、注册/登录和浏览器内编译会报错（典型错误：`crypto.randomUUID is not a function`、`Cannot read properties of undefined (reading 'digest')`）。页面顶部会显示红色提示条。**这是浏览器安全限制，0.1.1 不提供 HTTP 兼容模式。**
- 若提示条出现，请切换到 HTTPS 地址后重新打开应用；切换后仍报错时，可在浏览器控制台确认 `window.isSecureContext === true` 且 `crypto.subtle` 可用，并附上浏览器、访问地址和错误信息反馈。

## 使用

- 从桌面图标或网关地址进入 TeXlyre。首次加载需要从本机应用读取前端文件（BusyTeX WASM 约 32MB、TeX Live 数据最大单文件约 341MB，按需加载），首次编译可能较慢；**必须通过 HTTPS 访问**：HTTP 下浏览器禁用 Web Crypto，访客、注册/登录和编译都会报错，并会看到红色提示条；HTTPS 下同时启用 Service Worker 缓存。
- **中文模板**：进入后选择「作为访客试用」→ 勾选确认 → 开始访客会话 → 「导入项目」→「从模板库」→「中文排版示例（ctexart + XeLaTeX）」→ 导入模板 → 编译。默认引擎为 `busytex-xetex`；已在 fnOS 真机实测通过。示例字体（Noto Serif/Sans CJK SC 子集，SIL OFL 1.1）随模板放在项目根目录。
- **关于 `examples/zh-ctex.zip`**：它是模板库/示例下载用的普通项目压缩包，**不是** TeXlyre 导出归档；「导入项目 → 从归档文件」只接受 TeXlyre 导出归档（含 `manifest.json` 的备份结构），因此不要用该入口上传这个 zip。模板库条目不可用时，可新建项目后上传 zip 中的 `main.tex`、字体与宏包文件，或使用「从模板库」入口。
- 文档、项目与设置保存在**当前浏览器的站点本地存储**（IndexedDB 等），不在 fnOS 服务器上。换浏览器、无痕窗口、清除站点数据或不同设备都不会自动共享同一批文档。
- 请定期使用编辑器提供的导出/下载功能备份项目与 PDF；浏览器站点数据被清除后，本应用无法从服务器恢复。
- 应用进程由应用中心通过 `cmd/main` 启动/停止/查询。`ctl_stop=true` 让应用中心显示启停控制；它**不保证**随 fnOS 开机自动启动（官方文档没有 systemd unit 机制，开机行为未验证）。如果页面无法打开，先在应用中心确认应用正在运行。

## 已知限制与风险

1. **B1 数据只在浏览器本地。** 不提供服务器端账号、云同步、共享目录、数据库或文件读写权限；`config/resource` 为空。多用户或多设备之间不共享文档。
2. **未签名构建。** 默认 `--nosign`，安装时可能出现安全提示；可以自行使用 fnOS 开发者证书重签，见下文。未签名包仅适合本地安装测试，不能替代签名和上架审核。
3. **中文字体与离线资源。** 构建产物自带中文示例模板（`examples/zh-ctex.zip`，含 Noto Serif/Sans CJK SC Regular/Bold，SIL OFL 1.1，已子集化到 GB2312 常用字，约 7722 个汉字；生僻字或扩展区可能缺字）；TeXlyre 界面字体另有 Noto CJK。没有打包 Fandol 与 yinshui 字体，示例中的楷体/仿宋以宋体代替；需要其他字体时，请按 TeXlyre 的导入方式把字体文件放入项目或自行调整模板。具体资源以 `build/texlyre-meta.json` 与实际构建为准；字体许可证随字体文件保留。首次编译大文档可能较慢。
4. **HTTP 不是受支持的访问方式。** TeXlyre 依赖浏览器 Web Crypto（访客身份、密码摘要、项目内容校验和编译缓存等）；Chrome/Edge 在非安全上下文中不提供 `crypto.subtle` 和 `crypto.randomUUID`，因此纯 HTTP 下访客、注册/登录和编译会直接报错（不是可以忽略的离线缓存问题）。0.1.1 在 HTTP 页面顶部显示红色提示条，要求改用 HTTPS；不提供 Web Crypto polyfill。Service Worker 也只在 HTTPS（且不是 localhost）下注册。
5. **启动与开机行为未验证。** 是否存在自动启动、`appcenter-cli start/stop` 与桌面入口的联动细节依赖 fnOS 版本；本仓库只实现了标准的 `cmd/main start|stop|status`。
6. **应用中心可能把入口放进 iframe。** 默认 `app/ui/config` 的 `type` 是 `iframe`（官方网关示例的写法），而跨源隔离需要 `COOP/COEP`，iframed 页面在少数 fnOS 版本/浏览器组合上可能遇到隔离或 Service Worker 问题。见[跨源隔离与 iframe](#跨源隔离与-iframe)。
7. **arm 包在 x86 构建机打包。** 本仓库的 CI 与 `scripts/fetch-fnpack.sh` 固定使用 `fnpack-1.3.4-linux-amd64`，在 Ubuntu x86_64 runner 上交叉编译 arm64 Go 二进制并打成 arm 包。官方 1.3.4 也提供 `linux-arm` 二进制，但本仓库尚未集成或验证该路径；arm 包同样只做了结构校验，尚未在 arm 真机安装验证。
8. **安装结果与实际版本。** 0.1.0 已在 fnOS 1.2.1202 x86 上安装并运行；0.1.1 的 HTTP 提示条仅在本地 Chromium 验证，尚未在真机安装。已登录统一网关/桌面 iframe、开机自启、升级与卸载仍未验证；请以 Release、issue 和实际设备为准。
9. **协作信令依赖外网。** TeXlyre 打开项目时会尝试连接上游协作信令 `wss://ywebrtc.texlyre.org`；离线或受限网络下控制台可能出现握手失败，但不影响打开、编辑和本地编译，离线时不要使用协作功能。
10. **体积与首次编译。** 静态站点约 1.12GB（压缩后的 `.fpk` 约 692MB），主要来自 BusyTeX/TeX Live、draw.io、TikZ 编辑器和字体。首次编译要按需加载大文件（最大 341MB），NAS 网络或网关超时限制可能导致首次编译较慢或失败；文件服务支持 Range/If-Range，建议网关不要限制大文件与长连接。

## 跨源隔离与 iframe

TeXlyre 的 WASM/线程场景可能受益于跨源隔离；默认由 Go 服务发送：

```http
Cross-Origin-Opener-Policy: same-origin
Cross-Origin-Embedder-Policy: require-corp
Cross-Origin-Resource-Policy: same-origin
```

风险在于：桌面入口当前 `app/ui/config` 使用 `"type": "iframe"`，fnOS 可能把网关页面嵌入桌面/应用容器。如果出现空白、控制台报跨源隔离/iframe 错误或 SW 无法注册，可以按以下顺序排查（**均为维护者可调的方案，未在真机逐项验证**）：

1. **优先保留网关，改用新窗口入口。** 在 `app/ui/config` 中把 `"type": "iframe"` 改为 `"type": "url"`，保留 `protocol: ""`、`gatewayPrefix`、`gatewaySocket` 和 `url` 不变；重新打包安装后，入口会以浏览器新窗口/标签页的方式打开网关地址。此写法符合 `type` 支持 `iframe`/`url` 的文档，但 fnOS 对 `type:url` 与统一网关的组合行为需在目标版本确认。
2. **按需调整或关闭隔离头。** 服务端支持环境变量（`cmd/main` 会传递，默认值如下）：

   ```text
   FNOS_LATEX_COOP=same-origin        # off/none/- 则不发送 COOP
   FNOS_LATEX_COEP=require-corp       # 可试 credentialless；off/none/- 则不发送 COEP
   FNOS_LATEX_CORP=same-origin        # off/none/- 则不发送 CORP
   ```

   在开发构建中可修改 `cmd/main` 的默认值，或让启动环境注入这些变量后重新打包。关闭 COEP 可能让依赖 `SharedArrayBuffer` 的线程能力失效；只应在确认 TeXlyre 当前不需要跨源隔离时使用。`FNOS_LATEX_SW_ALLOWED` 可覆盖 `Service-Worker-Allowed`（默认 `<网关前缀>/`）。
3. 不要把 `gatewayPrefix` / `gatewaySocket` 改成绕开网关的 TCP 入口；服务本身不监听 TCP。若确实是网关剥离了响应头，需要在 fnOS 侧的反向代理/网关配置中保留它们，或回到方案 1 并验证。

修改 `app/ui/config` 或 `cmd/main` 后必须重新构建 FPK；直接改已安装目录可能在升级时被覆盖，且不属于受支持的使用方式。

## 配置项

Go 服务（`server/main.go`）读取：

| 环境变量 | 默认值 | 说明 |
| --- | --- | --- |
| `SOCKET_PATH` | `$TRIM_APPDEST/app.sock` | Unix Socket 路径 |
| `WWW_DIR` | `$TRIM_APPDEST/www` | 静态文件根目录 |
| `GATEWAY_PREFIX` | `/app/fnos-latex` | 网关前缀（去尾斜杠） |
| `FNOS_LATEX_COOP` | `same-origin` | COOP；`off`/`none`/`-` 关闭 |
| `FNOS_LATEX_COEP` | `require-corp` | COEP；可设 `credentialless` 或关闭 |
| `FNOS_LATEX_CORP` | `same-origin` | CORP；可关闭 |
| `FNOS_LATEX_SW_ALLOWED` | `<前缀>/` | `Service-Worker-Allowed` 值 |

`cmd/main` 为避免继承宿主的通用 `GATEWAY_PREFIX` 等变量，使用带应用前缀的覆盖项：`FNOS_LATEX_SOCKET_PATH`、`FNOS_LATEX_WWW_DIR`、`FNOS_LATEX_GATEWAY_PREFIX`，默认分别为 `${TRIM_APPDEST}/app.sock`、`${TRIM_APPDEST}/www`、`/app/fnos-latex`；并传递 `FNOS_LATEX_COOP/COEP/CORP`。其他生命周期相关变量来自 fnOS：`TRIM_APPDEST`、`TRIM_PKGVAR`、`TRIM_PKGTMP`、`TRIM_USERNAME`、`TRIM_GROUPNAME`、`TRIM_TEMP_LOGFILE`。

服务缓存策略：

- `index.html`、其他 `.html`、`manifest.json` / `manifest.webmanifest`、`sw.js` / service worker 文件、`examples/templates.json`：`no-cache`；
- `/assets/` 下文件名带 Vite 内容 hash（8 位）的资源：`public, max-age=31536000, immutable`；
- 其余静态资源（包括 `/assets/fonts`、`/assets/grammars`、`core/` 下无 hash 的大型 WASM/数据与字体文件、`examples/zh-ctex.zip`）：`public, max-age=3600`。

静态文件通过 Go `http.ServeContent` 返回，天然支持 `Range` / `If-Range`，可用于 `core/busytex/*.data` 等大文件的分段读取。

`/healthz` 返回 `200` 和 `ok`。服务只允许 GET/HEAD 静态请求，目录不会列出；不存在且不像文件的路径在 GET/HEAD 时回退到 `index.html`。

## 构建与发布

### 前置条件

- Go 1.22 或更新版本（仅用标准库）；
- Node.js 24（TeXlyre 要求 `>=24.13.1`，使用 Node 自带的 npm；`scripts/build-texlyre.sh` 用 `npm ci` 安装上游依赖，不需要 pnpm）；
- `fnpack`：CI 固定下载 1.3.4（linux-amd64；官方同时提供 linux-arm，本仓库未使用）；本机已有的 1.3.3 也可打包，二者均已用于本地验证；
- `bash`、`curl`、`sha256sum`、`tar`、`gzip`、`md5sum`（或对应 `md5` 实现）、`zip`（生成中文模板压缩包）；
- 重新生成图标时才需要 Python 3 + Pillow（`scripts/make-icons.py`）；图标已提交，普通构建不需要。

### 本地构建

```bash
# 1. 获取固定版本 TeXlyre 并构建 PWA；产物在 build/texlyre-www/
#    需要 Node 24（npm 随 Node）；细节以 scripts/build-texlyre.sh 为准
bash scripts/build-texlyre.sh

# 2. 获取 fnpack（下载后校验 SHA-256；也可使用已安装的 fnpack）
FNPACK="$(bash scripts/fetch-fnpack.sh)"

# 3. 打包 x86 + arm
bash scripts/build.sh --arch all --fnpack "$FNPACK"
```

产物：

```text
dist/fnos-latex-<version>-x86.fpk
dist/fnos-latex-<version>-arm.fpk
dist/SHA256SUMS
```

`build.sh` 可用的主要参数：`--arch x86|arm|all`（默认 `x86`）、`--version`（必须与 `VERSION`/`manifest` 配套使用，优先级高于文件）、`--fnpack`、`--go`、`--sign`/`--nosign`、`--dist`、`--allow-placeholder`。它会把 `build/texlyre-www` 复制到打包临时目录的 `app/www`（不会回写 `build/`），并按架构重写 `manifest` 的 `version`/`platform`。**不会**打包 `build/`、`vendor/`、`server/` 源码或临时占位标记。

> `--allow-placeholder` 仅用于没有前端产物时验证 FPK 骨架，会在临时目录生成带明显标记的占位页；该模式拒绝进入正式发布路径。Release 构建不传此参数，且脚本在非占位模式发现占位标记会报错。

`scripts/fetch-fnpack.sh` 固定：

```text
版本:    1.3.4
URL:     https://static2.fnnas.com/fnpack/fnpack-1.3.4-linux-amd64
SHA-256: f1c8579c161b4dea79cbe193343a32a52b238a77312c73ade7672880408a0269
```

该 SHA-256 是本仓库对实际下载文件的校验值，不是从第三方推测的“官方校验和”；脚本会在下载后校验，失败即停止。若官方文件更新或无法访问，请先核实再修改版本与校验值。

### 签名

- 默认无签名：`fnpack build --nosign`。本地 `scripts/build.sh` 默认也是 `--nosign`。
- `scripts/build.sh --sign` 需要 `FNPACK_CERT`（开发者证书 `.crt` 路径）与 `FNPACK_KEY`（私钥 `.key` 路径）环境变量，然后调用 `fnpack build --key ... --cert ...`。
- GitHub Actions 中默认不签名。可选开启：在仓库中设置 Variable `FNPACK_SIGNING_ENABLED=true`，并设置 Secrets `FNPACK_CERT`、`FNPACK_KEY`（PEM 文本）；工作流会写入 `$RUNNER_TEMP` 临时文件并在打包前传给 `build.sh --sign`。缺少任一 Secret 时工作流会失败，不会伪造签名。
- 签名参数、证书格式与 fnOS 开发者证书导入流程请以 fnOS 文档为准；本仓库的可选签名路径尚未实跑。

### GitHub Actions

`.github/workflows/release.yml`：

- 推送匹配 `v*` 的 tag 时运行；版本必须同时等于 `VERSION` 文件和 `manifest` 的 `version`（tag 为 `v<version>`）。
- 手动 `workflow_dispatch` 只构建并上传 workflow artifact，不创建 Release；可选输入版本必须与 `VERSION` 一致。
- 在 `ubuntu-latest`（x86_64）上：安装 Node 24（npm 随 Node；缓存 `.cache/npm`），调用 `scripts/build-texlyre.sh`，下载并校验 fnpack 1.3.4，运行 `go test ./...`，用 `scripts/build.sh --arch all` 生成 x86 与 arm 两个 `.fpk`，上传 artifact。
- tag 触发时，Release job 下载两个包，核对 `SHA256SUMS`，创建（或向已存在 Release 上传）`.fpk` 与 `SHA256SUMS`。Release 说明会写明签名状态（未签名/已签名）。
- 0.1.1 起构建工作流会校验 HTTP 提示脚本已注入（`http-warning.js` 存在、`index.html` 含脚本标记、`node --check` 语法检查）。
- 当前工作流使用标准 `ubuntu-latest`（x86_64）与 linux-amd64 版 fnpack，arm 包由该 runner 交叉编译 Go 并打包。官方 1.3.4 另有 `linux-arm` 二进制，理论上可在 arm 环境原生打包，但本仓库未集成该二进制，也未验证该路径。
- tag `v0.1.0` 已推送并由 GitHub Actions 构建发布；`v0.1.1` 追加 HTTP 访问提示条与文档修正。可选证书签名步骤尚未使用真实凭据实跑。

## 测试

```bash
# Go 单元测试（静态服务、安全、缓存头、SPA、路径穿越等）
go test ./...

# 脚本语法
for f in cmd/*; do bash -n "$f"; done
bash -n scripts/build.sh scripts/fetch-fnpack.sh scripts/build-texlyre.sh
python3 -m py_compile scripts/inject-http-warning.py
node --check web/http-warning.js

# 前端本机浏览器 E2E（可选；需要 python3 + playwright + PyMuPDF，本机已验证）
# 证据输出到 build/texlyre-test/，会启动本地静态服务器并拦截外网请求
python3 scripts/test-texlyre.py

# 无前端产物时的本地骨架验证（会在 dist 生成带占位标记的包；发布前必须删除）
bash scripts/build.sh --arch all --allow-placeholder \
  --fnpack "$(bash scripts/fetch-fnpack.sh)"
```

本地打包脚本会检查：

- 外层必需条目（`manifest`、`app.tgz`、`config/privilege`、`config/resource`、`cmd/main` 及 8 个回调、图标、`wizard/`）；
- 内层必需条目（`bin/fnos-latex-server`、`www/index.html`、`ui/config`、图标等）；
- `manifest.checksum == md5(app.tgz)`；
- 未签名的包不含 `META-INF`；正式构建不含占位标记、`.gitkeep`、`server/`、`vendor/`、`node_modules/`；
- 生成 `dist/SHA256SUMS`。

## 故障排查

- **应用打不开 / 网关 502**：先在应用中心确认应用运行中；查看 `$TRIM_PKGVAR/app.log`（默认 `/var/apps/fnos-latex/var/app.log`）。如果 socket 文件存在但不是 socket，或 PID 文件残留，先停止应用再启动（`cmd/main` 会做清理，但权限/属主异常时需要检查运行用户 `fnos-latex` 对运行目录的写权限）。
- **页面 404**：确认入口路径是 `/app/fnos-latex/`（末尾斜杠）；确认 `app/ui/config` 的 `gatewayPrefix` 与 `gatewaySocket` 未被改动；查看日志中的 `prefix`、`www`、`socket` 启动行。
- **白屏或跨源隔离报错**：按[跨源隔离与 iframe](#跨源隔离与-iframe)尝试新窗口入口或调整 COEP/COOP；检查桌面是否在 iframe 中。`curl -I` 或浏览器 Network 面板可确认响应头是否经 fnOS 网关保留。
- **离线/Service Worker 未生效**：用 HTTPS 访问；控制台检查 `navigator.serviceWorker` 与注册的 scope；确认 `/app/fnos-latex/sw.js` 可访问且响应带 `Service-Worker-Allowed`。纯 HTTP 下这是预期行为。
- **中文编译缺字体**：查看编译日志中的缺字/缺字体名称；确认使用的是构建产物中的字体资源；必要时在 TeXlyre 中添加本地字体，或改用已内置字体的模板。字体许可证随字体一并保留。
- **文档丢失**：本应用不保存服务器端文档。检查是否换了浏览器/无痕模式/清除了站点数据；只能从之前的导出备份恢复。
- **校验失败**：重新下载全部产物，确保 `SHA256SUMS` 与 `.fpk` 同目录且版本一致；不要跳过校验安装来源不明的包。

## 卸载

1. 在 fnOS 应用中心卸载「飞牛 LaTeX」；卸载脚本会停止服务并清理 PID/socket 和应用运行目录（具体清理范围由 fnOS 与 `cmd/uninstall_*` 决定）。
2. 浏览器中的项目**不会**随 FPK 卸载而自动删除；如不再需要，请在浏览器中清除该站点数据（或先导出备份）。
3. 本应用没有服务器端数据库、共享目录或需要保留的用户数据；`config/resource` 为空，也未申请文件访问权限。

## 真机验证记录

2026-12-26，fnOS 1.2.1202 x86 设备上安装 0.1.0 x86 FPK：

- 安装：经应用中心安装接口提交包，并在确认「未验证应用安全提示」后安装成功；`app status fnos-latex` 返回 `running`。安装记录显示应用为手动安装（`manualInstall=true`）、未签名（`signatureTrusted=false`）。
- 服务与页面：`fnos-latex-server` 在 Unix Socket 上启动成功；通过该 Socket 入口在 Chromium 打开 TeXlyre v1.0.0，静态资源、`/healthz`、COOP/COEP/CORP 响应头均正常。
- 模板与编译：从本地模板库导入「中文排版示例（ctexart + XeLaTeX）」（导入后项目含 42 个文件），点击编译后 BusyTeX XeLaTeX 在浏览器内生成中文 PDF，预览显示 2 页（545 个汉字，字体嵌入）；截图见上。
- 未验证：登录态下的 fnOS 统一网关 `/app/fnos-latex/` 与桌面 iframe 入口（无登录态请求返回 `invalid token`）、桌面图标、开机自启、升级/卸载、arm 真机、已签名包。

## 本地验证记录

2026-12-26 用 fnpack 1.3.4（`--nosign`）重新生成的本地验证包；产物在本地 `dist/`（git 忽略），发布包由 GitHub Actions 按 tag 重新构建，**最终 Release 的哈希以 Release 页面的 `SHA256SUMS` 为准**。

### 0.1.1 本地验证包（含 HTTP 提示条）

| 包 | 大小（字节） | SHA-256（整包） | `manifest.checksum`（= md5(app.tgz)） |
| --- | ---: | --- | --- |
| `fnos-latex-0.1.1-x86.fpk` | 691,790,075 | `b3df5924d11dc1b54d560ff810da69c21bc6b7867b9d3207e5d3ac8514b8a060` | `90086ba8493f2540594d362333f4781b` |
| `fnos-latex-0.1.1-arm.fpk` | 691,560,936 | `9e61c498712853f86304345df04bea4f01cd87acbf2c120c238b816377f14851` | `b71b75b68c6012eaa5db74e82f8c6068` |

- 两个包均为 18 个外层条目、5103 个内层条目（`www/http-warning.js` 与 `www/index.html` 均在内层）；`www/index.html:49-50` 含提示脚本标记和 `<script src="./http-warning.js" defer>`。`sha256sum -c dist/SHA256SUMS` 两个包均 OK，`md5sum app.tgz` 与各自 `manifest.checksum` 一致。
- 提示条用本地 Chromium 验证：HTTP（非 localhost）页面出现红色横幅；`http://127.0.0.1` 安全上下文下不出现；浏览器控制台可确认 `window.isSecureContext`、`crypto.subtle` 与 `crypto.randomUUID` 的差异。
- 提示条用的是 `web/http-warning.js`，在 `scripts/build-texlyre.sh` 生成前端后自动注入；`node --check` 与重复注入幂等测试通过。0.1.1 尚未在 fnOS 真机安装验证。

### 0.1.0 本地验证包（历史记录）

| 包 | 大小（字节） | SHA-256（整包） | `manifest.checksum`（= md5(app.tgz)） |
| --- | ---: | --- | --- |
| `fnos-latex-0.1.0-x86.fpk` | 691,785,992 | `f19c90c43d81e9f03be288f93e3c934f6d3991da76fa8ceeaa4f6c4b1760e253` | `b979ac3a834d28bab89f0938d903651a` |
| `fnos-latex-0.1.0-arm.fpk` | 691,574,843 | `fcd5275e0031861cc466d7050990c21cc9213dd423fb98cf3ad8052ba0a17631` | `588d6fa4baf17122f146d030470cd3e1` |

两个包的校验结果：

- 外层 18 个条目：`app.tgz`、`manifest`、`config/{privilege,resource}`、`cmd/main` + 8 个生命周期回调、`ICON.PNG`、`ICON_256.PNG`、`wizard/`；`tar -tzf | sort` 与预期一致。
- 内层 5099 个条目（`www/` 文件/dir 约 5088 条）：包含 `bin/fnos-latex-server`、`www/index.html`、`www/sw.js`、`www/manifest.json`、`www/examples/templates.json`、`www/examples/zh-ctex.zip`、`ui/config`、图标与 `config`；不含 `server/`、`vendor/`、`cmd/`、`.gitkeep`、`node_modules/`。Go 二进制分别为静态链接、stripped 的 x86-64 与 aarch64 ELF；`index.html` 为 `<html lang="zh-CN">`，含 `/app/fnos-latex/` 基路径。
- 解包后实际启动 `cmd/main start`（非 root，Unix Socket）：`status` 返回 0、停止后返回 3；`/app/fnos-latex/` 200 且带 COOP `same-origin`、COEP `require-corp`、CORP `same-origin`；`manifest.json` 与 `examples/templates.json` 为 `no-cache`；`assets/main-*.js` 为 immutable；`core/busytex/texlive-extra.data`（341,568,560 B）的 `Range: bytes=0-99` 返回 `206` 与 `Content-Range: bytes 0-99/341568560`；`sw.js` 返回 `Service-Worker-Allowed: /app/fnos-latex/`；`/healthz` 200；未知静态资源 404、未知无扩展路径回退 200。
- `sha256sum -c dist/SHA256SUMS` 两个包均 OK；`md5sum app.tgz` 与各自 `manifest.checksum` 一致。

**未验证**：已登录态的统一网关转发、桌面 iframe/URL 入口、开机启动、升级/卸载和 arm 真机安装仍需要在目标环境确认。真机上已完成的安装与浏览器内编译验证见[真机验证记录](#真机验证记录)。

## 许可证与致谢

- 上游 [TeXlyre](https://github.com/TeXlyre/texlyre)，作者 Fares Abawi，许可证 **AGPL-3.0-or-later**（固定版本 `v0.15.0`、commit `323467e6`）。本仓库固定上游版本、保留许可证与修改说明，补丁与构建脚本随仓库开源；构建会把 `LICENSE`、`NOTICE.md` 与 `TEXLYRE_VERSION` 放入静态产物 `www/` 根目录。
- 本仓库自有封装代码（Go 服务、构建脚本、生命周期脚本与文档）同样按 **AGPL-3.0-or-later** 授权，许可证全文见 [LICENSE](LICENSE)，第三方说明与修改声明见 [NOTICE.md](NOTICE.md)。
- 随 TeXlyre 分发的 BusyTeX/SwiftLaTeX、Typst、字体与其他第三方组件遵循各自许可证；字体许可证随字体文件保留（中文字体见 `examples/zh-ctex/licenses/`）。
- 感谢 TeXlyre 上游项目与 fnOS 应用开发文档。
