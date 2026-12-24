<p align="center">
  <img src="docs/logo.svg" alt="Topos Logo" width="84" />
</p>

<h1 align="center">Topos</h1>

<p align="center">
  <strong>纯私有内网的多设备硬件监控、Herdr / tmux 实时交互终端、三层隔离/共享记忆与受控跨机 Agent 协作面板。</strong>
</p>

<p align="center">
  <a href="README.md">English</a> · <b>简体中文</b>
</p>

<p align="center">
  <a href="https://github.com/SnowWarri0r/topos/actions/workflows/ci.yml"><img src="https://github.com/SnowWarri0r/topos/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-60a5fa?style=flat-square" alt="MIT License" /></a>
  <img src="https://img.shields.io/badge/go-1.24%2B-34d399?style=flat-square" alt="Go 1.24+" />
  <img src="https://img.shields.io/badge/platforms-macOS%20%7C%20Linux%20%7C%20Windows%20%7C%20PWA-a78bfa?style=flat-square" alt="Platforms" />
  <img src="https://img.shields.io/badge/network-纯私有内网-1e293b?style=flat-square" alt="Private Mesh Only" />
  <img src="https://img.shields.io/badge/MCP-内置%20Stdio-fbbf24?style=flat-square" alt="MCP Built-in" />
</p>

---

**Topos** 运行在你自己的加密虚拟局域网（如 [EasyTier](https://easytier.cn/)、Tailscale 或 WireGuard）内，把多台电脑与手机浏览器整合成一套轻量自托管控制台：**公网零端口暴露**、**零第三方云控**、**单二进制免依赖**（内嵌移动端优先 PWA，支持右上角一键切换 `EN / 中文`）。

<p align="center">
  <img src="docs/screenshots/fleet-dashboard.png" alt="Topos Fleet 硬件监控面板" width="920" />
</p>

## 10 秒本地体验（`--demo`）

无需配置内网、显卡或 Herdr，一条命令即可启动内置模拟集群（3 台虚拟节点、6 小时趋势曲线、实时交互 PTY 终端、项目白名单隔离与跨机审批流）：

```bash
git clone https://github.com/SnowWarri0r/topos.git && cd topos
go run ./cmd/topos --demo
# 浏览器打开 http://127.0.0.1:9400
```

## 界面预览

<table>
  <tr>
    <td width="50%" valign="top">
      <strong>实时 PTY 终端 + 手机快捷按键栏</strong><br/>
      <sub>离线内嵌 <code>xterm.js</code> 与 Nerd Font / Noto 符号字体，零方块乱码。</sub><br/><br/>
      <img src="docs/screenshots/live-terminal.png" alt="Topos 实时 PTY 终端" />
    </td>
    <td width="50%" valign="top">
      <strong>跨机 Agent 协作 + 受保护节点审批闸门</strong><br/>
      <sub>发往受保护节点（如工作电脑）的跨机请求自动挂起，人工批准才放行。</sub><br/><br/>
      <img src="docs/screenshots/agent-talk.png" alt="Topos 跨机审批流" />
    </td>
  </tr>
  <tr>
    <td colspan="2" align="center">
      <strong>显式三层记忆隔离 + 项目设备白名单（ACL）</strong><br/>
      <sub>仅在白名单设备之间同步项目笔记，彻底隔离其他设备。</sub><br/><br/>
      <img src="docs/screenshots/scoped-memory.png" alt="Topos 三层记忆隔离" width="820" />
    </td>
  </tr>
</table>

## 核心特性

- **Fleet 硬件监控与告警**
  - 实时采集 CPU、负载、内存/Swap、磁盘余量、实时网速、EasyTier peer 延迟、macOS 电池与内存压力、Windows/Linux NVIDIA GPU（`nvidia-smi` 利用率 / 显存 / 温度 / 功耗）。
  - 内置纯 Go SQLite（`modernc.org/sqlite`）保留 7 天历史趋势曲线，支持磁盘告急 / GPU 高温 / Agent 等待确认 / 跨机审批推送到 [ntfy](https://ntfy.sh/)。
- **零侵入桥接 Herdr 与 `tmux` + 手机端实时切入终端**
  - 自动探测并同时兼容 [Herdr](https://herdr.dev/) 与 **`tmux`**（`--backend auto|herdr|tmux|none`），自动识别 `claude` / `codex` / `agy`（Antigravity CLI）/ `opencode` / `aider` / `gemini` 等编程 Agent 与普通 shell，完整保留 Workspace / Session 名称。
  - **实时 PTY 切入（macOS / Linux）**：离线内嵌 `xterm.js`，经 WebSocket 直连 `herdr agent attach --takeover` 或 `tmux attach-session`，支持手机划屏 / 触控板翻历史、一键 `Esc` / `Ctrl+C` 打断、`Alt+M`（`agy`）、`Ctrl+↵`（Codex / Claude Code）、`⇧Tab`、`⇞/⇟` 快捷键，以及 **`🖼` 手机选图/桌面粘贴直传目标电脑**（自动存到远端 `~/.topos/uploads/` 并回填路径到输入框），关闭弹窗安全 detach 绝不影响后台 Agent。
  - **真彩色 ANSI 快照模式（全平台，Windows 自动启用）**：默认 400 行 `History` 历史回溯，完整支持 16/256/24-bit RGB 颜色、手机快捷按键栏与 `send-text` 直发输入。
  - **离线内嵌全套终端符号字体**：内置 `Symbols Nerd Font Mono` + `Noto Sans Symbols 1 & 2` 并在初始化前强制预加载，手机与桌面浏览器零方块乱码。
- **显式 Opt-In 三层记忆隔离与共享（FTS5 全文检索 + 冲突保护）**
  - **绝不扫描或上传**设备原有的 `~/.claude/projects/.../memory/`。
  - 内置 **SQLite FTS5**（BM25 相关性排序 + 中文子串混合召回）与**乐观锁 `revision` 冲突保护**（多机并发修改触发 `409` 并自动保留 `[conflict]` 副本，绝不静默丢数据）。
  - 仅管理 `~/mesh-memory/` 下显式写入的 Markdown 笔记：
    - `local/`：严格单机隔离，永不上传 Hub；
    - `projects/<名>/`：按设备白名单（Project ACL）同步，例如只在家用双机之间共享，彻底隔离工作电脑；
    - `shared/`：显式全设备与手机端共享。
- **带安全阀的跨机 Agent 互聊（`toposd mcp`）**
  - 内置 stdio MCP Server，提供 7 个带标准 `readOnlyHint` 注解的工具（`topos_fleet_status`、`topos_agent_read`、`topos_ask_agent`、`topos_talk_history`、`topos_memory_search`、`topos_memory_write`、`topos_memory_delete`），支持纯文本历史读取、紧凑设备摘要、项目级记忆过滤与异步派单回查。
  - 自带 **`max_hops` 轮次熔断**（默认 6 跳防死循环）与**受保护节点人工审批闸门**（`--approval-nodes work-laptop`，跨机请求会先挂起并推手机，点击「批准」才放行）。

## 编译与部署

需要 Go 1.24+（`CGO_ENABLED=0`，无需 Node.js 构建步骤）：

```bash
git clone https://github.com/SnowWarri0r/topos.git
cd topos

make test         # 运行 go vet、带竞态检测的单元测试与前端语法检查
make build        # 编译本机版本 -> ./bin/topos 与 ./bin/toposd
make build-all    # 交叉编译 darwin/arm64, linux/amd64, windows/amd64
```

开机自启服务模板（Linux `systemd`、macOS `launchd`、Windows 计划任务脚本）见 [deploy/README.md](deploy/README.md)。推送 `v*` tag 时会自动通过 GitHub Actions 发布三端静态二进制与 `SHA256SUMS.txt`。

### 1. 在私有内网节点启动 Hub

```bash
export TOPOS_TOKEN="$(openssl rand -hex 24)"

./bin/topos \
  --listen 10.100.0.1:9400 \
  --db ~/.topos/hub.db \
  --ui-trust-cidrs 10.100.0.0/24 \
  --approval-nodes work-laptop \
  --ntfy-url "https://ntfy.example.com/alerts" \
  --ntfy-token "$NTFY_TOKEN"
```

### 2. 在各台电脑启动 `toposd`

```bash
export TOPOS_TOKEN="<同上口令>"

./bin/toposd run \
  --hub ws://10.100.0.1:9400/ws/station \
  --name home-mac \
  --interval 3
```

手机或电脑连上私有内网后，浏览器访问 `http://10.100.0.1:9400` 即可使用（iOS Safari / Android Chrome 可「添加到主屏幕」作为独立 PWA）。

### 3. 接入 Claude Code / Codex / Antigravity CLI (`agy`) MCP

```bash
# Claude Code
claude mcp add -s user topos -- /usr/local/bin/toposd mcp --hub http://10.100.0.1:9400 --node home-mac

# Codex
codex mcp add topos -- /usr/local/bin/toposd mcp --hub http://10.100.0.1:9400 --node home-mac
```

**Antigravity CLI (`agy`)** — 写入 `~/.gemini/config/mcp_config.json`：

```json
{
  "mcpServers": {
    "topos": {
      "command": "/usr/local/bin/toposd",
      "args": ["mcp", "--hub", "http://10.100.0.1:9400", "--node", "home-mac"]
    }
  }
}
```

完整 CLI 参数说明请参阅英文版 [README.md](README.md#cli-reference)。

## 开源协议

MIT — 详见 [LICENSE](LICENSE) 与 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
