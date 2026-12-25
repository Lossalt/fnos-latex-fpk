# 中文示例与模板

- `zh-ctex.zip`：中文排版示例项目（XeLaTeX + ctexart），供 TeXlyre 的「模板」库一键创建项目。
  它是普通项目压缩包，不是 TeXlyre 导出归档；`导入项目 → 从归档文件` 只接受带 `manifest.json` 的导出归档，不能直接上传本 zip。
- `templates.json`：模板库数据（站点 `/app/fnos-latex/examples/templates.json`），TeXlyre 已
  改为读取此本地文件，不再访问上游 GitHub。

## 最少手工步骤

1. 打开应用 → 模板 → 选择「中文排版示例（ctexart + XeLaTeX）」→ 创建项目。
2. 若模板列表为空或条目打不开：访问 `/app/fnos-latex/examples/zh-ctex.zip` 下载压缩包，
   新建项目后上传其中的 `main.tex`、字体和宏包文件。不要用「导入项目 → 从归档文件」上传本 zip（该入口只接受 TeXlyre 导出归档）。
3. 打开项目后确认引擎为 **XeLaTeX**（默认就是），点击编译即可得到中文 PDF。

不需要安装字体、不需要联网；字体与 ctex/xeCJK 宏包都在压缩包内。
