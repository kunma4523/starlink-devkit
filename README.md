# Starlink DevKit

**v1.4 · OpenCode 中文 AI 编码脚手架**

在 OpenCode 里接任务、改代码、补测试、看结果。开发机已有可用的 OpenCode 即可使用。无需安装 Python、Node.js、Go，无需设置 PATH、配置 MCP 或填写令牌。

在 GitHub 点击 **Code → Download ZIP**，解压后双击「一键体验」。也可以克隆整个仓库。

```text
/starlink 给订单列表加状态筛选，未传状态时保持原行为，补回归测试
```

公开版包含可执行文件和构建源码。个人工作台为模拟数据，网关清单是虚构示例。已支持读取 [ai-harness-kit](https://github.com/HAOFUYANG/ai-harness-kit) 的项目任务，详见[兼容性说明](整合评审.md)。

## 第一次用

完整解压。按操作系统选一个文件双击，**安装和体验二选一即可**。安装完成后重启 OpenCode。

| 你的目标 | macOS | Windows |
|---|---|---|
| 直接在自己的仓库使用 | 一键安装.command | 一键安装.cmd |
| 先和同事试一遍模拟任务 | 一键体验.command | 一键体验.cmd |

Linux 在解压目录运行 `sh 一键安装.command` 或 `sh 一键体验.command`。macOS 使用系统 Shell，Windows 使用系统自带的 Windows PowerShell 5.1。双击前确认来源可信。软件分发或脚本签名受管控时使用公司批准的版本。安装包无需管理员权限。

**体验版会自动安装**，在解压目录旁新建 `order-practice`。找到 `opencode` 命令时会尝试自动打开，否则请用现有客户端打开该练习目录。重复体验会保留先前改动。普通安装不创建练习、不修改业务仓库。

### 看任务，或者直接开发

在练习项目和普通仓库里，支持首页插件的终端版会显示模拟版本、最多 5 条开发任务和上次进度。无需先发消息。未看到首页时直接输入第一条。

```text
/starlink 我的任务
/starlink 查看本版本需求
/starlink 开始第一个任务
/starlink 继续上次的开发
```

第一条练习要求给订单查询加状态筛选。选中后才取这一条的详细要求。选择允许本地编辑的模式，观察实现、回归测试和自审结果。想先看需求，可输入 `/starlink 只分析第一条`。

**个人工作台是模拟数据。** 演示账号、版本、任务和预置进度均为虚构。普通业务仓库中，工具对模拟任务只返回预览。工作台不会自动启动编码、提交、创建 MR、改平台状态或触发流水线。

真实开发只要一句话，不必先用工作台，也不必初始化每个项目。

```text
/starlink 给订单列表增加按状态筛选，不传时保持原行为，补回归测试
```

修缺陷可以直接给失败现象。只想评审就加“只评审”。真实需求号、SAT 与无敏感参数的链接仍可交给入口。当前只查本地登记的工单副本，内网查询要等公司接入。项目测试沿用已有 JDK、Maven 与仓库约定。

### 用一句话决定这次怎么做

| 直接在 OpenCode 输入 | 预期行为 |
|---|---|
| `/starlink 修正列表为空时的提示，补个测试` | 找邻近实现与用例，直接改、测、自审 |
| `/starlink 修复非法状态返回全部订单的问题` | 先复现，再定位根因，修复后重跑回归 |
| `/starlink 增加跨模块批量查询，保留旧接口兼容` | 明确边界、风险和回滚，分步编码验证。缺少独立复核时明确标为待复核 |
| `/starlink 只调研这个 SDK 升级对 JDK 8 的影响` | 列来源和比较依据，保持只读 |

### 项目已使用 ai-harness-kit

直接打开仓库根目录。发现 `.harness/manifest.json` 和 `.harness/tasks/index.json` 后，首页只提示有项目任务。以下编号按实际列表替换。

```text
/starlink 项目任务
/starlink 查看项目任务 order-fix
/starlink 继续项目任务 order-fix
```

前两条只读。最后一条由模型核对项目约定、验收项、前置依赖和当前差异后开展编码。项目任务可能属于其他人。适配器不会改写项目的任务记录、替人领单、登记复核或关闭任务。原有的正式门禁和验收继续用项目自己的流程。普通仓库可直接开发，无需安装完整的项目任务引擎。

想先看整合效果，单独用 OpenCode 打开[项目任务样例](测试/项目任务样例/)，试前两条。该目录仅供查看，完整编码练习仍用「一键体验」。

## 使用中遇到问题

| 现象 | 处理方法 |
|---|---|
| 找不到 `/starlink` | 完全退出再打开。确认安装器显示完成，检查用户配置目录的 `opencode/commands/starlink.md`。项目同名命令可能优先 |
| 首页没有任务 | 直接用 `/starlink 我的任务`。支持首页的客户端会自动调用本机命令。已经有 `tui.json` 或 `tui.jsonc` 时安装器保留原文件，1.x 如需挂载，维护者见下文 |
| 选任务后只预览 | 模拟任务限独立练习。业务仓库直接用一句话开发。跨仓样例保持预览 |
| 列表过旧 | 输入 `/starlink 刷新任务`。要继续同一个任务，可按已显示的准确编号选择 |
| 在 Windows 或 macOS 上提示软件或脚本受限 | 保持公司安全设置，使用内部签名和分发流程。包内未附公司签名 |
| 想切回原版 | 在解压目录运行 `sh 一键安装.command rollback`。Windows 在命令提示符中执行 `一键安装.cmd rollback`。有手改会停止，练习与进度保留 |

## 维护与扩展

日常会话无需加载本节、资料库、整份网关清单或全部任务。保留一个 `/starlink` 入口和一个 `corp-change` 技能。个人任务查询服务于编码，后面的提交、MR、加入版本提测、流水线、日志、测试部署按实际需要逐项接入。生产继续移交。

| 要做的事 | 从哪里开始 | 怎么验收 |
|---|---|---|
| 同步上游工作流 | [来源版本](扩展/工作流/来源.json)、[导入命令](维护/import-kit.mjs)、[项目适配](kit/payload/opencode/skills/corp-change/references/项目任务.md) | 重建后只保留一个 Starlink 命令和一个技能，项目原始数据不变 |
| 调整编码行为 | [入口命令](kit/payload/opencode/commands/starlink.md)、[主技能](kit/payload/opencode/skills/corp-change/SKILL.md) | 简单需求直接改，缺陷先复现，复杂任务分步验证，只读不写 |
| 改工作台 | [工作台用法](kit/payload/opencode/skills/corp-change/references/工作台.md)、[模拟摘要](kit/payload/aih/starlink/tasks/index.tsv)、[详情](kit/payload/aih/starlink/tasks/details/) | 只展示本人未完成的条目，每次最多 5 条。选中才读正文 |
| 替换查询后端 | [Shell 命令](kit/payload/aih/starlink/starlink)、[Windows 命令](kit/payload/aih/starlink/starlink.ps1)、[网关核对](扩展/MCP网关/内网核对.md) | 同一命令语义，真实模式失败不显示模拟数据 |
| 加规范、组件与 SDK | [扩展说明](扩展/README.md) 和 [接入模板](扩展/接入模板/) | 经评审的内容编入发布包，开发者再次双击即可更新 |
| 试点及验收 | [测试说明](测试/README.md) 和 [维护说明](维护/README.md) | 安装可逆，业务项目独立，两个系统的输出与真实客户端逐一核对 |

### 用户级安装与兼容

- 安装目录默认在 `~/.config`，已设置 `XDG_CONFIG_HOME` 时跟随现有值。`opencode/` 只接入命令、技能和终端插件，`aih/starlink/` 保存本机命令及已发布资料。未修改模型、凭证、环境变量、登录项、全局 AGENTS.md 或 opencode.json。
- 终端首页有两种适配。1.x 使用本地 `home_bottom` 插槽，首次安装且没有现成 TUI 配置时写入仅含插件引用的 `tui.json`。已有配置可按公司版实际能力在其 `plugin` 数组追加 `"./starlink-workbench/tui.tsx"`。2.x 使用 `plugins/starlink-workbench` 包的 `home.footer`。两套文件由客户端按支持的接口加载。定制版可能不开放插槽，仍可用命令。
- 首页挂载后只异步调用本机 `home`，超时 3.5 秒，失败不阻塞输入。首页代码不请求模型，不把摘要写进消息。显式发出的 `/starlink` 命令会进入正常模型会话。字符数不能直接当作 Token。上下文用量以客户端实际计量为准。
- 列表按账号、项目绝对路径及普通仓库的本地 HEAD 区分，缓存 10 分钟。遇到 Git 工作树的外部指针时按工作目录隔离，不追读其他目录。相同任务保留最新记录，排除已完成和非本人。当前仓库优先，其次当前版本、优先级、更新时间。续办只保存编号与一行进度。`done` 仅清除本地续办，模拟任务仍以样例数据为准。
- 只有明确说 `/starlink 初始化项目` 才在仓库准备简短指引和开发约定，已有文件保留。AppID 从 Maven 主资源 `app.properties` 的 `app.id` 静态识别。多模块、前端应用标识、SDK ID 可由经确认的构建配置或用户指定目录补充。不自动修改其他仓库。
- 1.2 默认入口和 1.3 受管安装可升级。自定义过的同名文件会被保护。旧资料、历史快照和版本锁保留在原处。已随包提供 macOS、Windows 和 Linux 的 x64、ARM64 程序，安装器只复制匹配当前平台的一份。程序只读取工作流、项目元数据、规则索引和必要的测试报告。范围、兼容性及回退方法见[维护说明](维护/README.md)。

### 接入私有平台

- 使用私有仓库或受控配置管理业务文档、服务映射和项目资料。公开仓库只存放示例和模板。勿将含有私有资料的生成目录或清单推送到公共仓库。
- 优先接入身份、本人待办、当前版本和单条工单详情。只读取当前任务所需字段。未授权、超时和真实空列表分开处理，不回退到模拟数据。
- 在独立工作区验证安装、回退、简单需求、缺陷修复、复杂需求和只读评审。测试不使用真实账号或生产凭证。

### 第三方声明

工作流和角色索引派生自 [ai-harness-kit](https://github.com/HAOFUYANG/ai-harness-kit)，保留其 [MIT 许可](kit/payload/aih/starlink/ai-harness-kit.LICENSE)。原生辅助程序附带 [Go 许可](kit/payload/aih/starlink/Go.LICENSE)。

接口参考见 [OpenCode 命令](https://opencode.ai/docs/commands/)、[技能](https://opencode.ai/docs/skills/)、[插件加载](https://opencode.ai/docs/plugins/) 与 [TUI 插件](https://opencode.ai/docs/build/plugins/cli/)。以公司客户端实际版本验证为准。
