# AI 协作

遵循[通用 AI 协作约定](https://github.com/Annouimo/knowledge/blob/main/AGENTS.md)。Arbor 是独立原生桌面应用，已正式发布，现按需维护，不预设下一版本的功能目标。

- 人决定产品体验、核心行为和重要工程边界；AI 自主完成具体实现、测试与必要优化。普通维护不必单独设计提交；涉及重要设计时先讨论，必要时将共识写在相关源码注释中，实施时保留仍有效的设计理由，不重复维护平行接口草案。
- 工程文件按职责组织。语义树只补充真实路径及必要说明，不强制覆盖、不设 AI 专用目录或一屏门禁。
- 按通用协作约定组织普通提交与语义阶段。语义节点在收尾提交中更新根目录 `commits.toml`，用 `title` 写成果、`summary` 写关键变化与边界，不填写自身 SHA。
- 保持只读远程已提交成果、系统 Git、原生 UI 的产品边界，不建设 WebView、平行 Git 实现或 IDE。以宽桌面窗口为主，窄窗口基本可用即可。保留原生阅读和资源效率，按实际问题修复，不机械追求性能数字。
- 依赖以 go.mod、go.sum 为准；使用匹配版本的 MyGo CLI、文档与 Skills，升级须有实际收益并验证。数学排版、字体、文件图标等来源和许可见 `licenses/`；Huncrow（AGPL-3.0）仅作参考，不未经许可兼容性评估直接移植代码。
- 日常维护提交至 `dev`，重要成果经人工批准后合入 `main`。按改动范围运行 Go 测试、MyGo vet 及必要的真实操作、截图和回归验证；macOS 是主要实际体验平台，Linux 是开发与自动验证平台，不以 Linux 测量替代 macOS 实机体验。只在有需求时适配其他平台。
- 发布须获人工明确授权。更新 mygo.json 版本，使用 [Arbor packages](.github/workflows/release.yml) 在候选提交构建并验证 Apple Silicon DMG、Linux amd64 DEB 与 TAR.GZ、Windows x64 ZIP（实验性）和统一 SHA256SUMS；核对源码提交、版本、应用标识、图标、签名、许可、启动与正式包无调试控制入口。通过后合入 main，从已验证的同一提交创建版本标签，上传至 Release 草稿并确认完整后公开。工作流在 dev 的发布配置或版本变化时触发，也可手动运行；不自动公开 Release。保留已有版本和历史。
- macOS 当前采用 ad hoc 签名，未经 Apple 公证；Windows 便携包未签名。发布说明准确陈述安装限制、运行依赖与安全的启动方式。不擅自添加自更新、分发设施、选择项目自身许可证或修改其他仓库、生产配置。

历史设计与调研以 [原生化调研](https://github.com/Annouimo/Arbor/tree/b4e0bf8bc49f23f20d550c283284d45f96d13c22)、[开发前设计基线](https://github.com/Annouimo/Arbor/tree/b8275b75f66146ba55674fcfe777d4f075f82ec8) 和 [v0.2.0](https://github.com/Annouimo/Arbor/releases/tag/v0.2.0) 为入口；它们记录建设过程，不替代当前源码及协作约定。
