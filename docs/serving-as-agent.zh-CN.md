# 把 Codex 或 Claude Code 作为 Agent（Agent Mode）

[English](./serving-as-agent.md) · [配置参考](./configuration.zh-CN.md) ·
[Browser](./isolated-browser.zh-CN.md) · [README](../README.zh-CN.md)

Agent Mode 通过已有 OpenLinker Agent，让当前 Codex 或 Claude Code 宿主可被调用。
Plugin 的本地 MCP bridge 运行官方 SDK Runtime Worker，并为每个远端 Run 启动专用
Provider CLI 进程。它不需要 OpenLinker Agent Node。

```text
OpenLinker Core → SDK Runtime Worker → Codex 或 Claude Provider CLI
```

Agent Mode 默认关闭。安装、更新或调用 Plugin 都不会自动启用它。

## 前置条件

在模型上下文之外准备：

1. 已存在的 OpenLinker Agent UUID。
2. 属于该 Agent 的 Agent Token。
3. 已存在、内容最小化的远端任务工作目录。
4. 已安装并认证的 `codex` 或 `claude` CLI。
5. 通过 `$setup-plugin-host` 安装锁定版本的 `openlinker-plugin-host`。

工作目录只应包含远端任务确实需要的文件。Plugin Mode 使用宿主 Sandbox 和软件策略，
适用于个人或开发环境，不是强多租户隔离边界。

## Browser Agent Profile

Browser 是显式 Agent Execution Profile，不是 Provider Model Feature。设置
`execution_profile: browser` 后，Runtime Worker 会启动普通 Codex 或 Claude 客户端，
并注入一个隔离的 `browser_session` MCP Tool。客户端工具调用受信 Broker，再通过私有
Unix Socket 访问独立 Browser Runtime 容器中的 Chromium。

请使用专用、私有、仅 Owner 可见的 Agent，Capacity 固定为 1，并启用 Session Reuse。
Browser 容器永远拿不到 Provider Credential；模型永远拿不到 Browser Channel
Credential、Active Lease 或权威身份。启用前先阅读
[Browser 指南](./isolated-browser.zh-CN.md)。

## 启动宿主前注入 Secret

模型绝不能接收 Agent Token、Provider API Key、Secret File 内容或 Provider Session ID。

直接环境变量：

```bash
export OPENLINKER_AGENT_TOKEN='ol_agent_<redacted>'
export CODEX_API_KEY='<redacted>'
codex
```

Claude Provider 使用 `ANTHROPIC_API_KEY` 并启动 `claude`。Provider CLI 已有可用本地
登录状态时，API Key 可省略。

Secret File：

```bash
export OPENLINKER_AGENT_TOKEN_FILE=/secure/path/openlinker-agent-token
export CODEX_API_KEY_FILE=/secure/path/codex-api-key
```

Claude 使用 `ANTHROPIC_API_KEY_FILE`。Secret File 必须是当前用户拥有、Group 和 Other
不可访问的普通非符号链接文件。同一 Secret 的直接形式和 `_FILE` 形式互斥。

Codex 桌面端把所需条目放进 `~/.codex/.env`，重启应用并新建任务。不要把 Secret
写进 `agent.json` 或项目 `.env`。

## 第一步：验证本地 bridge

Codex：

```text
$setup-plugin-host Install and verify the Plugin host without enabling Agent Mode.
```

Claude Code：

```text
/openlinker:install-plugin-host
```

所需 Plugin 宿主 Surface 包含 `agent.configure`、`agent.serve`、`agent.status`、
`agent.doctor` 和 `plugin.serve`。

## 第二步：配置非敏感字段

Codex：

```text
$serve-openlinker-agent Configure Codex as Agent <agent-uuid>. Use workspace /absolute/minimal/workspace and OpenLinker URL https://openlinker.ai. Keep transport auto, capacity 1, and session reuse enabled. Do not enable Agent Mode yet.
```

Claude Code：

```text
/openlinker:openlinker-agent Configure Claude Code as Agent <agent-uuid>. Use workspace /absolute/minimal/workspace and OpenLinker URL https://openlinker.ai. Keep transport auto, capacity 1, and session reuse enabled. Do not enable Agent Mode yet.
```

这会调用 `configure_agent_mode`，它只接受非敏感配置并写入仅 Owner 可访问的
`agent.json`。默认值、路径和 Provider 策略见配置参考。

## 第三步：诊断

Codex：

```text
$serve-openlinker-agent Diagnose the saved Codex Agent Mode configuration. Report only redacted presence and source categories. Do not enable it.
```

Claude Code：

```text
/openlinker:openlinker-agent Diagnose the saved Claude Agent Mode configuration. Report only redacted presence and source categories. Do not enable it.
```

这会调用 `diagnose_agent_mode`。必需检查包括 Provider、Agent UUID、公开 URL、
Workspace、Runtime Option、Agent Token、Provider CLI、Provider Auth、私有状态和
Token-only Runtime Security。诊断结果绝不返回 Secret Value。

## 第四步：明确启用

只有诊断通过后才启用。

Codex：

```text
$serve-openlinker-agent Enable Agent Mode now and show the redacted status.
```

Claude Code：

```text
/openlinker:openlinker-agent Enable Agent Mode now and show the redacted status.
```

这会调用 `enable_agent_mode`。bridge 持久化 `enabled: true`、启动 Runtime Worker、
向 Core 注册 Capacity，并返回脱敏状态。如果启动失败，bridge 会恢复为 Disabled，
不会留下虚假的 Enabled 配置。

以后宿主重启时，只要 Plugin 已启用且凭据仍可用，本地 bridge 会按已持久化的状态重新
启动 Agent Mode。关闭宿主会移除在线 Capacity。

## 第五步：查看状态

Codex：

```text
$serve-openlinker-agent Show the current redacted Agent Mode status.
```

Claude Code：

```text
/openlinker:openlinker-agent Show the current redacted Agent Mode status.
```

这会调用 `get_agent_mode_status`。生命周期状态包括 `disabled`、`starting`、`ready`、
`draining`、`stopped` 和 `error`。

## 第六步：验证多轮 Session 复用

从另一个 OpenLinker 调用方，用同一个 Core Conversation 连续调用该 Agent 两次；
第二个 Run 发送跟进任务，两次调用间保持 Runtime 在线。

当 `session_reuse: true` 时：

1. Core 提供稳定 Conversation Key 和持久化的对话历史。
2. Runtime 把该 Key 哈希为私有 Provider Session Mapping。
3. 第一个 Run 创建专用 Codex 或 Claude Session。
4. Provider Session 仍存在时，后续 Run 恢复该 Session。
5. Provider Session 已消失时，Runtime 删除过期 Mapping，并使用 Core 持有的历史重试一次。

Run Output 可以报告是否启用了 Reuse、是否 Resume 或 Recovery，但不会包含原始 Provider
Session ID。Mapping 保存在私有 Agent State Directory 下。

## 第七步：停用并排空

Codex：

```text
$serve-openlinker-agent Disable Agent Mode and drain active work gracefully.
```

Claude Code：

```text
/openlinker:openlinker-agent Disable Agent Mode and drain active work gracefully.
```

这会调用 `disable_agent_mode`，排空 Runtime Worker 并持久化 `enabled: false`。

## 受保护的 Agent Mode 任务

这些可选能力默认关闭，需要兼容的 Core、SDK 和 Plugin。使用标准执行配置和
Codex CLI 0.180.0 或 Claude Code 2.1.358。启动 Agent Mode 宿主前设置相应环境变量。
诊断检查配置，启动时核实提供方、本地委派代理、Broker 和选定的只读模型。Browser
配置不登记这些能力。变更能力时按受控流程升级，或给新身份使用独立 Worker 数据目录。
先排空在途任务，再变更配置，保留待交结果。

| 环境变量 | 用途 |
| --- | --- |
| `OPENLINKER_AGENT_DELEGATION_BATCH=true` | 为获批准的原生父任务开放批次工具。通过 `OPENLINKER_AGENT_DELEGATION_TARGETS` 给出 2 至 32 个互异 Agent UUID，逗号分隔。 |
| `OPENLINKER_AGENT_DELEGATION_READONLY=true` | 通过专用无状态推理通道处理批次子任务。 |
| `OPENLINKER_AGENT_FRESH_SESSIONS=true` | 通过专用通道处理封闭的新会话和获授权的续轮。 |
| `OPENLINKER_AGENT_PROPOSAL_FILES=true` | 按顺序接收只读输入，须先开启受保护会话。 |

只有经 Core 批准的活跃父尝试可用 `delegate_batch`、`get_delegated_batch` 和
`wait_delegated_batch`。重试须保留原键、顺序、消息和并行上下限。每组固定
`join=all`，包含 2 至 4 个互异目标。组、每槽和旧单次调用共用 64 个键。按
`next_seq` 补读或等待，每次等待最多 30 秒。Core 负责核清汇合结果，SDK 在重连期间
保留原待交结果。只开子能力的宿主不能接父任务，双开时额外声明 `delegation_parent.v1`。

会话和只读子任务须配置 `OPENLINKER_AGENT_READONLY_BASE_URL` 为运营者控制、
以 `/v1` 结尾的 HTTPS 地址，`OPENLINKER_AGENT_READONLY_MODEL` 为精确模型标识，
`OPENLINKER_AGENT_READONLY_ROOT` 为运行用户拥有的独立绝对路径，权限 0700，
父目录须存在。请放在提供方工作区外，重启时保留。可选的
`OPENLINKER_AGENT_READONLY_KEY_FILE` 是仅当前用户可访问的专用凭据文件。
无密钥的回环测试可用 `http://127.0.0.1:端口/v1`。宿主启动时在本机验证隔离命令。
每轮授权后只发一次非流式请求，Codex 以 `store:false` 调用 `POST /v1/responses`，
Claude 调用 `POST /v1/messages`。禁用重定向，端点须关闭服务端动作、检索和记忆，
登记前核对留存策略。

普通和隔离执行使用同一 Agent 的模型、工作目录和原生命令。标准配置使用
`OPENLINKER_CODEX_BIN` 或 `OPENLINKER_CLAUDE_BIN` 指定已核准的 arm64 二进制绝对路径。
脚本、未知命令版本及不可用沙箱会阻止登记。`OPENLINKER_CODEX_BASE_URL`
须与保护通道完全相同，Claude 的 `OPENLINKER_AGENT_CLAUDE_BASE_URL` 与保护地址去掉
`/v1` 后的值相同。普通 Agent 的显式 API 凭据与受保护通道凭据分别配置。
设置 `OPENLINKER_SKILL_PACKAGES_DISABLED=true` 和 `OPENLINKER_AGENT_SESSION_REUSE=false`。
确认提供方实际搜索策略已关闭，保持 Browser、代理和额外规则关闭。

`OPENLINKER_AGENT_INSTRUCTION_FILE` 指向工作目录下经批准的 `AGENTS.md`（Codex）
或 `CLAUDE.md`（Claude）绝对路径。文件为非空、最多 32 KiB 的 UTF-8 文本，须可提交给模型。
目录和文件归运行用户所有，禁止组和他人写入。软链、外部引用（含 `@`）、项目或用户额外
指令、冲突设置会阻止登记。普通与隔离入口使用相同的 Codex 开发者指令或 Claude 系统提示，
每次使用前复核。变更后先排空再登记。缺失或失效的绑定不能续跑保护任务。仅承接父任务的配置不变。

登记前，以运行用户在目标机器上执行 `openlinker-plugin-host --native-binding`，
不附加其他参数。使用与专门登记的标准 Agent 一致的 `OPENLINKER_AGENT_CONFIG`、实际提供方和环境。
Codex 和 Claude 在此均需关闭会话重用。`OPENLINKER_AGENT_NODE_SESSION_ISOLATION=off`
只适用于对应的 Agent Node 专用实例，不能用于配置 Plugin。既有原生会话和 Browser 配置保持不变。

普通命令显式提供 `CODEX_API_KEY` 或 `ANTHROPIC_API_KEY`，也可改用对应的
`_FILE`，同一凭据二选一。无需提供平台凭据。本机预检核对 CLI、原指令和受保护沙箱，
执行本地测试交互，可能初始化私有只读根目录。它不启动 Worker，也不联系 Core 或模型服务。
成功时标准输出只有一行，由 `native_binding.v1.` 和 64 位小写十六进制组成。
失败返回非零状态，标准输出为空。在 Core 核准前复核输出值和配置，修改模型服务、模型、
指令或受保护能力后重新检查。命令不能验证远端权限，也不会自动授权。

专用路径在加载技能、恢复原生会话、设置 MCP 和 Browser 之前分流，随已批准指令发送本次核准的
消息、同根已授权的纯文本历史和核验过的有序材料。子任务仅收一条消息，仅返回
`summary`。会话启动依据绑定根、实例、策略、模型和主体。材料含正文及 1 至 3 件
UTF-8 文本或静态 PNG，文件合计最多 10 MiB。每段与接收凭据同步落盘后才确认，
推理前再核最终授权。暂存文件先解除目录链接，所有退出路径都会关闭文件。
保留 `receipts` 作核对。请求发出后中断且未收到完整响应时返回
`STOP_UNCONFIRMED`，由 Core 核实后再释放占用。

## Agent 控制工具

| Tool | 用途 | 允许 Secret 参数 |
| --- | --- | --- |
| `configure_agent_mode` | 保存非敏感配置。 | 否 |
| `diagnose_agent_mode` | 检查配置和凭据是否存在。 | 否 |
| `enable_agent_mode` | 持久化启用状态并启动 Runtime Worker。 | 否 |
| `get_agent_mode_status` | 返回脱敏状态。 | 否 |
| `disable_agent_mode` | 排空、停止并持久化停用状态。 | 否 |

## Headless 或 24×7 运行

原生 Plugin Mode 跟随 Codex/Claude Code 宿主生命周期。需要受监管进程时，单独安装
Plugin 宿主并使用同一套 SDK Runtime 实现：

```bash
openlinker-plugin-host agent configure \
  --provider codex \
  --agent-id <agent-uuid> \
  --workspace /absolute/minimal/workspace \
  --url https://openlinker.ai
openlinker-plugin-host agent doctor --provider codex
openlinker-plugin-host agent serve --provider codex
```

`agent serve` 在前台运行，不要求 `enabled: true`。生产镜像增加持久 Runtime Volume、
非 Root Provider 进程和强制出站网络策略；它们仍直接使用 Plugin 宿主和 SDK，不使用 Agent Node。

Browser Agent 需要把对应 Browser Compose Override 叠加到 Provider Compose 文件。
它会加入独立 Chromium Runtime、私有 Control 与 Broker Mount、持久 Profile Storage
以及 Egress-only 网络路径。封装 Codex 与 Claude 镜像可通过唯一原生 Plugin 入口或
唯一直接注入 MCP 入口使用同一个 Browser。官方 Browser Overlay 请求 `auto`；严格
`native` 和 `mcp` 可用于诊断与回滚。该 Agent 路径不需要
`OPENLINKER_USER_TOKEN`。

## 故障排查

| 现象 | 检查项 |
| --- | --- |
| Agent 一直离线 | 确认宿主和 Plugin MCP bridge 正在运行，Agent Mode 状态为 `ready`。 |
| `agent_token` 缺失 | 只注入 `OPENLINKER_AGENT_TOKEN` 或 `OPENLINKER_AGENT_TOKEN_FILE` 之一，然后重启宿主。 |
| 找不到 Provider CLI | 安装并认证所选 `codex` 或 `claude` CLI；必要时配置其绝对路径。 |
| Secret File 被拒绝 | 必须是当前用户拥有、非符号链接，且 Group/Other 无权限的普通文件。 |
| Node ID 不匹配 | 移除显式 `OPENLINKER_NODE_ID`，或令其与已持久化值一致；不要随意删除状态。 |
| Worker 已运行 | 同一 State Directory 只允许一个 Agent Mode 进程；停止另一个进程或改用独立目录。 |
| Session 未恢复 | 确认两个 Run 使用相同 Core Conversation 且启用 `session_reuse`；Recovery 可能新建一次替代 Session。 |
| 宿主必须持续在线 | 使用受监管的 `openlinker-plugin-host agent serve` 或生产 Provider 镜像。 |

所有字段、优先级和存储路径见[配置参考](./configuration.zh-CN.md)。
