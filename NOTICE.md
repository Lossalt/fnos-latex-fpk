# NOTICE

**fnos-latex-fpk** — 飞牛 LaTeX（fnOS 原生 FPK 封装）

本仓库及其发布的 FPK 包中分发的自有代码（Go 静态服务、生命周期脚本、构建脚本与文档）和 TeXlyre 静态前端整体按 **GNU Affero General Public License v3.0 or later（AGPL-3.0-or-later）** 授权，许可证全文见 [LICENSE](LICENSE)。如无特别说明，“or later” 指 AGPL 第 3 版或任何更新版本。

## 上游 TeXlyre

- 项目：TeXlyre — <https://github.com/TeXlyre/texlyre>
- 作者：Fares Abawi 与 TeXlyre 贡献者
- 固定版本：`v0.15.0`，commit `323467e66957b99c3c43215f02eb0b55c003bae0`
- 许可证：AGPL-3.0-or-later（上游 `LICENSE`，已原样复制到本仓库根目录与静态产物根目录）
- 修改说明：
  - `patches/0001-fnos-texlyre.patch`：适配 fnOS 统一网关子路径 `/app/fnos-latex/`、默认语言与引擎、本地模板/资源路径等；
  - `patches/0002-html-lang.patch`：将 HTML 语言标记设为 `zh-CN`；
  - 构建脚本 `scripts/build-texlyre.sh` 固定上游源码版本，构建时本地化静态资源与中文字体样例，并把本许可证、本 NOTICE 与版本标记 `www/TEXLYRE_VERSION` 放入产物；
  - 本仓库不修改上游许可证文本；完整对应源码可由本仓库的构建脚本结合固定上游 commit 重现。
- 本仓库对上游的补丁与构建脚本本身也以 AGPL-3.0-or-later 提供。

## 随包分发的其他组件

FPK 的静态前端内含 TeXlyre 整合的第三方组件（例如 BusyTeX / SwiftLaTeX、Typst、draw.io、TikZ 编辑器、字体与语法高亮资源等），各自遵循其原有许可证。相应许可证/说明文件保留在静态产物的子目录中（如 `vendors/`、`assets/`、`core/`、`examples/zh-ctex/licenses/` 等）；中文字体 Noto Sans/Serif CJK SC 采用 SIL Open Font License 1.1，许可证文本见 `examples/zh-ctex/licenses/OFL-NotoSansCJK.txt` 与 `OFL-NotoSerifCJK.txt`。

## 无担保

本程序按 GNU AGPL 第 3 版的规定“按现状”提供，不附带任何明示或暗示的担保，包括但不限于适销性与特定用途适用性的担保。使用或安装前请自行核对来源与校验和，并遵守所在环境的合规要求。
