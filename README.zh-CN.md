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
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MITNC--1.0-ef4444?style=flat-square" alt="MITNC-1.0 License" /></a>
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
      <strong>三端实时 PTY 终端 + 盯住铃铛 + 快捷按键</strong><br/>
      <sub>macOS / Linux / Windows 原生实时 PTY，离线内嵌 Nerd Font / Noto 符号字体。</sub><br/><br/>
      <img src="docs/screenshots/live-terminal.png" alt="Topos 实时 PTY 终端" />
    </td>
    <td width="50%" valign="top">
      <strong>会话级隔离产物预览（图片 / 视频 / HTML / MD）</strong><br/>
      <sub>按 Agent 会话严格隔离产物，支持 HTTP <code>206</code> 分片流式视频与全屏 Lightbox。</sub><br/><br/>
      <img src="docs/screenshots/artifacts-preview.png" alt="Topos 会话级产物预览" />
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <strong>跨机 Agent 协作 + 受保护节点审批闸门</strong><br/>
      <sub>发往受保护节点（如工作电脑）的跨机请求自动挂起，人工批准才放行。</sub><br/><br/>
      <img src="docs/screenshots/agent-talk.png" alt="Topos 跨机审批流" />
    </td>
    <td width="50%" valign="top">
      <strong>显式三层记忆隔离 + 项目设备白名单（ACL）</strong><br/>
      <sub>仅在白名单设备之间同步项目笔记，彻底隔离其他设备。</sub><br/><br/>
      <img src="docs/screenshots/scoped-memory.png" alt="Topos 三层记忆隔离" />
    </td>
  </tr>
</table>

## 核心特性

- **Fleet 硬件监控与告警**
  - 实时采集 CPU、负载、内存/Swap、全盘余量（Windows/macOS/Linux 多分区自动识别与 TB 换算）、实时网速、EasyTier peer 延迟、macOS 电池与内存压力、Windows/Linux NVIDIA GPU（`nvidia-smi` 利用率 / 显存 / 温度 / 功耗）。
  - **多设备 LLM Token 用量统计**：各节点通过本地偏移缓存（`~/.topos/token-cache.json`）增量扫描 **Claude Code**、**Codex** 与 **Antigravity CLI (`agy`)** 本地日志并做流式消息去重，仅上报纯数字聚合（绝不上传任何对话原文）；顶栏「用量」与 Fleet 概览条支持 `今日 / 7天 / 30天 / 全部` 切换，展示输入/输出/缓存命中率、14 天柱状趋势，以及按 Agent / 设备 / 模型分布。
  - 内置纯 Go SQLite（`modernc.org/sqlite`）保留 7 天历史趋势曲线（支持 `1h / 6h / 24h / 7d` 切换 + GPU 利用率/温度曲线）、按需查看 **Top 5 CPU / 内存 / 显存占用进程**，支持**网页端按节点自定义磁盘/GPU 告警阈值与夜间免打扰静默时段**、**局域网 Wake-on-LAN 一键远程唤醒离线电脑**（自动采集网卡 MAC），以及推送到 [ntfy](https://ntfy.sh/)。
- **零侵入桥接 Herdr 与 `tmux` + 全平台实时 PTY + 会话级产物预览**
  - 自动探测并同时兼容 [Herdr](https://herdr.dev/) 与 **`tmux`**（`--backend auto|herdr|tmux|none`），同 Workspace 多 Tab 自动合并卡片，内置 **会话搜索、跨设备同步的星标置顶与自定义快捷短语、仅看活跃/盯住筛选**、弹窗内 **Tab 切换栏**、**隐藏纯 Shell** 开关与**手机端 `+ 新建` 远程拉起会话**。
  - **macOS / Linux / Windows 三端原生实时 PTY + iOS 物理手势**：Windows 通过原生 `herdr terminal session control` NDJSON 桥接实现真·实时交互与滚屏；移动端内置离屏镜像测高的多行输入框、**跨设备同步的常用快捷短语**、**一键复制最近输出**、**跨设备剪贴板推拉（Mesh Clipboard）**、**抽屉/图库下滑跟手关闭 + 通知条上滑划掉**，以及多图直传 `~/.topos/uploads/`。
  - **会话级隔离产物预览 + 本地端口 HTTP/WebSocket 双穿透预览**：终端顶栏一键切到「产物」（后台 Live PTY 不断连），按 `agy` / `claude` / `codex` 会话严格隔离并支持 HTTP `206` 分片流式视频拖拽播放；自动扫描目标机 `localhost:5173/3000/8080` 等本地开发端口，经 `/preview/{node}/{port}/` 同时反代 **HTTP 与 WebSocket（支持 Vite HMR 热更新及联机页面）**。
  - **Agent 完工 / 卡确认主动推送（Watch）**：点亮任意会话卡片或终端顶栏铃铛即可盯住任务；内置 6 秒防抖避免工具调用闪烁误报，完工或卡确认时自动抓取终端尾部摘要推送到 [ntfy](https://ntfy.sh/)（附带直达终端与直达产物的深链按钮），同时向已打开的网页推送顶部毛玻璃悬浮通知条。
- **显式 Opt-In 三层记忆隔离与共享（FTS5 全文检索 + 冲突保护）**
  - **绝不扫描或上传**设备原有的 `~/.claude/projects/.../memory/`。
  - 内置 **SQLite FTS5**（BM25 相关性排序 + 中文子串混合召回）与**乐观锁 `revision` 冲突保护**（多机并发修改触发 `409` 并自动保留 `[conflict]` 副本，绝不静默丢数据）。
  - 仅管理 `~/mesh-memory/` 下显式写入的 Markdown 笔记：
    - `local/`：严格单机隔离，永不上传 Hub；
    - `projects/<名>/`：按设备白名单（Project ACL）同步，例如只在家用双机之间共享，彻底隔离工作电脑；
    - `shared/`：显式全设备与手机端共享。
- **带安全阀的跨机 Agent 互聊（`toposd mcp`）**
  - 内置 stdio MCP Server，提供 8 个带标准 `readOnlyHint` 注解的工具（`topos_fleet_status`、`topos_agent_read`、`topos_ask_agent`、`topos_talk_history`、`topos_send_file`、`topos_memory_search`、`topos_memory_write`、`topos_memory_delete`），支持跨机直传文件/构建产物（自动尊重受保护节点隔离）、纯文本历史读取与项目级记忆过滤。
  - 自带 **服务端自动防死循环熔断**（90 秒内连续乒乓默认最多 8 跳触发 `429`，正常间隔干活或人工介入自动重置）、**互聊页对话线程气泡视图** 与 **受保护节点人工审批闸门**（`--approval-nodes work-laptop`，跨机请求会先挂起并推手机，支持 ntfy 通知栏一键 **Approve / Deny**）。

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

## 许可协议

**MIT + NO CLAUDE License（[MITNC-1.0](https://github.com/the-shop/mitnc)）**（`LicenseRef-MITNC-1.0`）— 对除 Anthropic, PBC 以外的所有人采用宽松 MIT 条款，明确排除 Anthropic 及其相关爬虫、训练/评测管线与产品。详见 [LICENSE](LICENSE) 与 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
