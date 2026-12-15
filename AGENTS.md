# AI 协作

主动读取并遵循 [通用 AI 协作方法](https://github.com/Annouimo-Atlas/methodology/blob/main/AGENTS.md) 与[软件开发协作方法](https://github.com/Annouimo-Atlas/methodology/blob/main/软件开发/AGENTS.md)。Arbor 是独立原生桌面应用，已正式发布，现按需维护，不预设下一版本的功能目标。

- 保持只读远程已提交成果、系统 Git、原生 UI 的产品边界，不建设 WebView、平行 Git 实现或 IDE。以宽桌面窗口为主，窄窗口基本可用即可。保留原生阅读和资源效率，按实际问题修复，不机械追求性能数字。
- 依赖以 go.mod、go.sum 为准；使用匹配版本的 MyGo CLI、文档与 Skills，升级须有实际收益并验证。数学排版、字体、文件图标等来源和许可见 `licenses/`；Huncrow（AGPL-3.0）仅作参考，不未经许可兼容性评估直接移植代码。
- 日常维护提交至 `dev`，重要成果经人工批准后合入 `main`。按改动范围运行 Go 测试、MyGo vet 及必要的真实操作、截图和回归验证；macOS 是主要实际体验平台，Linux 是开发与自动验证平台，不以 Linux 测量替代 macOS 实机体验。只在有需求时适配其他平台。
- 发布由 `mygo.json` 的版本号驱动。人工授权新版本合入 `main` 即授权正式发布；[Arbor packages](.github/workflows/release.yml) 在 dev 上生成候选包，在 main 上对未发行版本重新构建并验证 Apple Silicon DMG、Linux amd64 DEB 与 TAR.GZ、Windows x64 ZIP（实验性）及统一 SHA256SUMS。所有验证通过后才由独立发布任务创建版本标签、上传草稿附件、核对完整性并公开 Release。版本或发布配置变化触发工作流，也可手动运行。已发行版本不覆盖；失败或已有未完成草稿时停止并报告，不绕过验证。保留已有版本和历史。
- macOS 当前采用 ad hoc 签名，未经 Apple 公证；Windows 便携包未签名。发布说明准确陈述安装限制、运行依赖与安全的启动方式。不擅自添加自更新、分发设施、选择项目自身许可证或修改其他仓库、生产配置。

历史设计与调研以 [原生化调研](https://github.com/Annouimo/Arbor/tree/b4e0bf8bc49f23f20d550c283284d45f96d13c22)、[开发前设计基线](https://github.com/Annouimo/Arbor/tree/b8275b75f66146ba55674fcfe777d4f075f82ec8) 和 [v0.2.0](https://github.com/Annouimo/Arbor/releases/tag/v0.2.0) 为入口；它们记录建设过程，不替代当前源码及协作约定。
