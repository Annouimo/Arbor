# AI 协作

遵循[通用 AI 协作约定](https://github.com/Annouimo/knowledge/blob/main/AGENTS.md)。本工程已更名为 Arbor，仓库为 [Annouimo/Arbor](https://github.com/Annouimo/Arbor)，是独立原生桌面应用，不再属于 annouimo-web 组织或受其 Web 工程协作约定约束。旧版 Website 及历史记录仅作参考。

- 语义树和源码注释表达已确认的设计，不是要求机械保持文件数量或预先规定全部实现。将设计逐步落实为可运行代码，保留必要的设计理由；不重复维护平行接口草案。临时研究材料不必纳入正式仓库。
- 形成有独立阅读价值的阶段成果时，在同一提交中更新根目录 commits.toml，表达真实成果及其意义；只保留当前节点，不逐提交标注，不追加历史列表或填写自身 SHA。普通提交不必修改该文件。
- 原生版是后继实现，不以 Web 兼容为目标。旧版只作产品与研究参考；不建设平行 Git 设施或 WebView。保持精简，优先使用成熟工具已有能力。
- 使用 MyGo 1.0，初始锁定 v1.0.0-beta.11，采用 1.0 原生响应式架构及对应版本的 CLI、文档和 Skills；仅因实际缺陷或明确收益考虑后续 1.0 版本升级，固定依赖，不跟踪浮动 main。旧版 Huncrow API 不作为实现接口契约。
- 自主完成普通技术选型、实现、测试与视觉优化。实际使用 MyGo Skills、自动化操作、截图和必要的 UI 测试验证成果，而非仅检查编译。只有改变核心产品设计、数据契约或重要工程边界才提交人工讨论；不要求人工逐项审批界面细节。
- macOS 为主要使用与最终体验验收平台，Linux 为自主开发和自动化验证平台；Windows 暂不投入专门适配。不能以 Linux 实测代替 macOS 实机验收。
- 正式开发采用一次性自主实现与迭代，不要求逐阶段审批。以 Arbor 自身、Website、电推进研究仓库及必要的最小 Git 测试夹具验证实际体验。交付可运行源码、可取得的桌面构建产物、真实操作与性能证据、简短的未解决问题说明；区分已验证与未验证的平台。产品打磨以宽桌面窗口为主要场景，窄窗口保证基本可操作及横向滚动即可，不专门投入布局适配。验证明暗主题，实际连续操作分支、阶段、目录、正文及复杂多分支历史图。保留现有启动、内存与空闲 CPU 优势，优先检查阶段过渡、目录动画与正文滚动的实际卡顿；区分像素变化采样和真实帧时间，不机械追求性能数字。提供新版截图、可取得的构建产物与实测数据；不以静态截图代替动态体验验证。
- 视觉参考 [ArcMD](https://github.com/Ciao1019/ArcMD)，性能参考 [Huncrow](https://github.com/Licoy/huncrow)（[官网指标源码](https://github.com/Licoy/huncrow/blob/d7b28c41f6e60ec36fb6871ed22ae585ea0fdcb8/website/i18n/zh-Hans.json)、[启动行为测试](https://github.com/Licoy/huncrow/blob/d7b28c41f6e60ec36fb6871ed22ae585ea0fdcb8/internal/app/startup_perf_test.go)）。第一阶段实测与建议目标作为参考而非门禁，核对真实环境及测量口径，尽力向同类轻量应用靠近。Huncrow 为 AGPL-3.0，仅作为研究参考，未经许可兼容性评估不直接移植其代码。
- Huncrow 技术参考固定在 [d7b28c4](https://github.com/Licoy/huncrow/tree/d7b28c41f6e60ec36fb6871ed22ae585ea0fdcb8)，重点查看 internal/app/{languages,editor,diff,diff_overview,gitgraph}.go、internal/gitx/graph.go 与 internal/theme/，优先复用 MyGo 已有组件而非移植应用代码。该版本依赖 MyGo v0.10.0，与本分支确定的 1.0 不同，实际接口、版本兼容与视觉性能均需验证。
- 设计意见在对应源码注释中维护。阶段成果经人工批准后合入 main；不擅自修改其他仓库、发布或修改生产配置。

## 发布与维护

- 当前原生版已获人工体验认可，以 `1a1cc66` 为产品验收基线。首个 Arbor 正式版本沿用 `mygo.json` 的 0.2.0，发布标签 v0.2.0；保留旧 Claristruct Alpha 版本与 Git 历史。发布前核实标签未被占用，版本、标签、构建提交与产物一致。
- 使用 GitHub Actions 建立简单、可重复的原生发布流程。macOS Runner 通过已锁定的 MyGo CLI 生成 Apple Silicon DMG，Linux Runner 生成 amd64 DEB 与 TAR.GZ；不专门适配 Intel Mac 或 Windows，不引入自动更新、独立下载服务或额外打包框架。参考 [MyGo beta.11 发布说明](https://github.com/egoist/mygo/blob/v1.0.0-beta.11/docs-zh/distribution.md) 与 [GitHub Actions 示例](https://github.com/egoist/mygo/blob/v1.0.0-beta.11/docs/github-actions.md)，仅采用所需能力；未配置更新系统时直接用 Actions/gh 汇集并上传产物。
- 在候选提交完成 Go 测试、MyGo vet、正式构建及必要启动/安装包验证，检查应用标识、图标、版本、旧数据迁移、第三方授权随包分发，确认正式包未开启调试或自动化控制入口。不得将无法执行的实机验证宣称为通过。发现真实发布阻塞才修复，不再扩大产品范围。
- macOS 暂用 ad hoc 签名，不配置 Developer ID 或 Apple 公证；README 与 Release 说明准确标明平台及 Git/GTK 运行条件、未公证与 Gatekeeper 可能拦截的限制，并提供安全的首次启动说明。保留上游许可和来源，不擅自选择本项目自身的开源许可证。
- 发布须获人工明确授权。收到正式发布任务后，先在 dev-native 完成必要的发布配置及验证，确认 main 无独立变更后以快进方式接管主线，保留完整历史；由同一提交生成版本标签。先创建 Release 草稿，核对完整的 DMG、DEB、TAR.GZ 和统一 SHA256SUMS，所有必要构建成功才公开发布；失败则保留草稿或候选状态并说明阻塞，不发布不完整版本。通过后将 v0.2.0 标为最新正式版本，不覆盖既有发布。README 保持简洁，增加正式下载入口。
- Arbor 发布后转入日常使用与按需维护。本次不修改 Website、不退役旧 Web Reader、不删除历史分支；旧版清理由独立任务完成，避免连带触发网站生产部署。

## 历史参考

- [旧版 Core 与第一阶段调研](https://github.com/Annouimo/Arbor/tree/b4e0bf8bc49f23f20d550c283284d45f96d13c22)：[research.md](https://github.com/Annouimo/Arbor/blob/b4e0bf8bc49f23f20d550c283284d45f96d13c22/docs/agents/research.md)、[decisions.md](https://github.com/Annouimo/Arbor/blob/b4e0bf8bc49f23f20d550c283284d45f96d13c22/docs/agents/decisions.md)。历史调研中的产品规则、技术版本及迁移建议只作参考；与本分支当前源码注释、语义格式及协作约定不一致时，以当前设计为准。实测结果仍可作为对照。
- [旧版真实界面](https://github.com/annouimo-web/website/tree/8fc8686/src/public/sections/software/reader)：用于理解已形成的阅读体验与产品取舍，不作为逐项复刻要求。自然排序、单子目录压缩（不跨语义或关注列边界）、分层变化统计、固定版本链接、标题锚点、图片按需加载及异步异常处理均值得参考；不恢复虚拟规划节点、agents/ 特殊分类或其他已取消功能。
- [MyGo 1.0 beta.11](https://github.com/egoist/mygo/releases/tag/v1.0.0-beta.11)：核对 1.0 架构、DiffView、Markdown、纯原生构建及自动化设施。
