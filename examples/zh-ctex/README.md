# 飞牛 fnOS · TeXlyre 中文示例（XeLaTeX + ctexart）

这是一个可以直接在 TeXlyre 里打开、离线编译的中文 LaTeX 示例项目。

## 怎么用

**方式一：从模板库导入（推荐）**

1. 打开应用，进入「模板 / Templates」。
2. 选择「中文排版示例（ctexart + XeLaTeX）」，按提示创建项目。
3. 打开项目，主文件为 `main.tex`，编译器选 **XeLaTeX**，点击编译。
4. 编译成功后可在编译面板预览或下载 `main.pdf`。

> 说明：本压缩包是模板库/示例下载用的普通项目压缩包，**不是** TeXlyre 导出归档。
> TeXlyre 的「项目 → 导入项目 → 从归档文件」只接受带 `manifest.json` 的 TeXlyre 导出归档，
> 不能直接上传本 zip；请通过模板库导入，或下载 zip 后新建项目并上传其中文件。

## 最少手工步骤

模板已预置全部依赖，正常情况 **0 步**。只有两种例外：

- 若模板库条目打不开：直接下载 `zh-ctex.zip`，新建项目后上传其中的 `main.tex`、字体和宏包文件（不要用「导入项目 → 从归档文件」上传该 zip）。
- 若要换字体：把字体文件（`.otf`/`.ttf`）放进项目根目录，在 `main.tex` 导言区用
  `\setCJKmainfont{你的字体文件名.otf}` 指定；字体许可证文件请放到 `licenses/`。

## 中文字体与机制

- **预置字体**：Noto Serif CJK SC（常规 / 粗体）与 Noto Sans CJK SC（常规 / 粗体），
  是 GB2312 常用字（7722 字）子集，每个文件约 3.3–4.7 MB。
- **许可证**：SIL Open Font License 1.1，原文见 `licenses/OFL-NotoSerifCJK.txt`
  与 `licenses/OFL-NotoSansCJK.txt`。Noto 字体未声明 Reserved Font Name，子集化后仍可
  按 OFL 再分发。
- **TeXlyre 的字体管理机制**：这个版本的 TeXlyre **没有独立的字体上传/管理界面**；
  LaTeX 编译时由 XeTeX/`fontspec`/`xeCJK` 按**文件名**从项目工作目录（也就是项目里的
  文件）解析字体。因此把字体文件直接放进项目、在 `.tex` 里写文件名即可，无需安装到系统。
  应用界面自身的字体（`assets/fonts/`）与 LaTeX 字体是两套东西，互不影响。
- **为什么可以直接 `\documentclass{ctexart}`**：TeX Live 2026 的 ctex 在 Linux 上默认
  选用 `fontset=yinshui`，而 yinshui 字体（约 100 MB）未随包附带。本项目用一个本地
  `ctex-fontset-yinshui.def` 把该默认字体集指向随附的 Noto CJK SC，所以裸写
  `\documentclass{ctexart}` 也能离线出中文。若你自行安装真正的 yinshui 字体，删掉这个
  文件即可。其它 fontset（windows / mac / ubuntu / fandol）未预置，指定时会警告并回退到
  本字体集。
- 本模板 `main.tex` 显式使用 `fontset=none` 并自行声明字体，便于阅读和替换。

## 随项目附带的宏包

ctex 2.6.8（含 ctexart/ctexbook/ctexrep、scheme、heading、engine 文件）、
xeCJK 与 zhnumber，均取自 CTAN（LPPL 许可，原始版权声明保留在各文件头部）。
TeXlyre 的 TeX Live 预编译包（busytex）不包含这些宏包，因此它们随项目提供。
其余用到的宏包（fontspec、amsmath、booktabs、geometry、hyperref、xcolor 等）
已在 busytex 的 TeX Live 包内。

## 离线说明

- 本项目不需要外网：字体、ctex/xeCJK/zhnumber 都在项目里，busytex 的 TeX Live 引擎
  在应用自己的 `core/busytex/` 下。
- 应用已把 LaTeX 远程拉包端点置空，缺少的宏包会直接报错而不是联网下载。

## 已知问题

- 本示例的楷体、仿宋以 Noto Serif CJK SC 代替（未预置楷体/仿宋字体）。
- 仅支持 XeLaTeX（`fontset=none` 或默认别名到 Noto）；其它引擎（pdfLaTeX/LuaLaTeX）
  需要自行准备对应字体配置。
- Noto 子集只覆盖 GB2312 常用字与标点；生僻字、粤语字等会缺字，需要换完整字体。
