<p align="center">
  <img src="docs/logo.svg" alt="Topos Logo" width="84" />
</p>

<h1 align="center">Topos</h1>

<p align="center">
  <strong>Private-mesh control plane for multi-device hardware telemetry, live Herdr &amp; tmux agent terminals, scoped memory isolation/sharing, and guarded Agent-to-Agent collaboration.</strong>
</p>

<p align="center">
  <b>English</b> · <a href="README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <a href="https://github.com/SnowWarri0r/topos/actions/workflows/ci.yml"><img src="https://github.com/SnowWarri0r/topos/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MITNC--1.0-ef4444?style=flat-square" alt="MITNC-1.0 License" /></a>
  <img src="https://img.shields.io/badge/go-1.24%2B-34d399?style=flat-square" alt="Go 1.24+" />
  <img src="https://img.shields.io/badge/platforms-macOS%20%7C%20Linux%20%7C%20Windows%20%7C%20PWA-a78bfa?style=flat-square" alt="Platforms" />
  <img src="https://img.shields.io/badge/network-Private%20Mesh%20Only-1e293b?style=flat-square" alt="Private Mesh Only" />
  <img src="https://img.shields.io/badge/MCP-Built--in%20Stdio-fbbf24?style=flat-square" alt="MCP Built-in" />
</p>

---

**Topos** unites your personal computers and mobile browser into a single private workspace over your own encrypted mesh (such as [EasyTier](https://easytier.cn/), Tailscale, or WireGuard) — with **zero public ports**, **zero cloud dependencies**, and **zero `node_modules` bloat**.

Both the Hub (`topos`) and node daemon (`toposd`) compile to small, static, single Go binaries (`CGO_ENABLED=0`) with an embedded mobile-first PWA (`EN / 中文`).

<p align="center">
  <img src="docs/screenshots/fleet-dashboard.png" alt="Topos Fleet Dashboard" width="920" />
</p>

## Try It in 10 Seconds

No mesh network, GPU, or Herdr setup required — launch the built-in standalone demo mode with 3 simulated devices, 6-hour sparklines, interactive PTY terminals, scoped memory ACLs, and a live cross-device approval flow:

```bash
git clone https://github.com/SnowWarri0r/topos.git && cd topos
go run ./cmd/topos --demo
# Open http://127.0.0.1:9400 in your browser
```

> **Install via an AI Coding Agent:** Point your coding agent at this repo (see [For AI Agents (Automated Setup)](#for-ai-agents-automated-setup) below), e.g.:
>
> `Read https://github.com/SnowWarri0r/topos/blob/main/README.md and install Topos on this machine according to the "For AI Agents" section.`

## Screenshots

<table>
  <tr>
    <td width="50%" valign="top">
      <strong>Live PTY Terminal, Watch Bell &amp; Quick Keys</strong><br/>
      <sub>Offline <code>xterm.js</code> across macOS, Linux &amp; Windows + bundled Nerd Font &amp; Noto Symbols.</sub><br/><br/>
      <img src="docs/screenshots/live-terminal.png" alt="Topos Live PTY Terminal" />
    </td>
    <td width="50%" valign="top">
      <strong>Session-Isolated Artifacts Preview</strong><br/>
      <sub>Per-session images, HTTP <code>206</code> streaming video, Markdown &amp; sandboxed HTML lightbox.</sub><br/><br/>
      <img src="docs/screenshots/artifacts-preview.png" alt="Topos Session-Isolated Artifacts Preview" />
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <strong>Guarded Cross-Device Talk &amp; Approval Gate</strong><br/>
      <sub>Protected nodes pause incoming cross-machine calls for manual mobile approval.</sub><br/><br/>
      <img src="docs/screenshots/agent-talk.png" alt="Topos Agent Talk & Approval Gate" />
    </td>
    <td width="50%" valign="top">
      <strong>Opt-In 3-Scope Memory &amp; Project Whitelist</strong><br/>
      <sub>Share project notes strictly between whitelisted devices while isolating work machines.</sub><br/><br/>
      <img src="docs/screenshots/scoped-memory.png" alt="Topos Scoped Memory & Project ACL" />
    </td>
  </tr>
</table>

## Why Topos?

| Capability | How Topos Does It |
| --- | --- |
| **Private-Mesh First** | Binds strictly to your private mesh IP (e.g. `10.100.0.1:9400`). No public ports, no third-party relay or cloud accounts. |
| **Live Hardware Telemetry** | Streams CPU, load, RAM/Swap, disk free space, network Rx/Tx, EasyTier peer latency, macOS battery/pressure, and NVIDIA GPU (`nvidia-smi` util, VRAM, temp, power) with 7-day SQLite history & `ntfy` alerts. |
| **Zero-Intrusion Herdr &amp; `tmux` Bridge** | Auto-detects [Herdr](https://herdr.dev/) and/or **`tmux`** (`--backend auto\|herdr\|tmux\|none`). Aggregates `claude`, `codex`, `agy` (Antigravity CLI), `opencode`, `aider`, `gemini`, and shell panes with exact session/workspace labels. |
| **Interactive Mobile & Web PTY** | Built-in offline `xterm.js` attached directly to live Herdr or `tmux` panes across **macOS, Linux, and Windows**, with auto-growing multi-line input, touch/trackpad scrollback, and mobile quick keys. |
| **Session-Isolated Artifacts, P2P Pro Media & Live Port Preview** | Inspect images, P2P Direct (`:9408`) GPU-accelerated `540p / 720p / Original` streaming videos, Web Audio spectrum audio player, Markdown & sandboxed HTML isolated per session — plus auto-discover & reverse-proxy local dev server ports (`localhost:5173/3000/8080`) directly to your phone without changing `--host` or firewall rules. |
| **Multi-Node Token Analytics** | Incrementally scans local logs from **Claude Code**, **Codex**, and **Antigravity CLI (`agy`)** on each machine (zero conversation text uploaded) — with Today / 7d / 30d / All-Time KPIs, cache hit rate, daily trend bars, and breakdowns by Agent, Device &amp; Model. |
| **Smart Agent Watch Alerts** | Toggle the bell on any session to receive debounced completion or approval-needed push notifications (`ntfy` with clickable deep links & `Terminal`/`Artifacts` actions + in-app floating toasts). |
| **Strict Opt-In 3-Scope Memory** | Never touches `~/.claude/projects/.../memory/`. Separates `local/` (device-only), `projects/<name>/` (per-device whitelist ACL), and `shared/` (explicit global). |
| **Guarded Agent-to-Agent MCP** | Built-in `toposd mcp` stdio server lets agents inspect fleet load, share scoped memory, and dispatch tasks across machines — protected by a `max_hops` circuit breaker and mobile approval gate for sensitive devices. |

## Architecture

```mermaid
flowchart TB
  subgraph Clients["Clients (Private Mesh Only)"]
    Phone["Mobile PWA (iOS / Android)"]
    Desk["Desktop Browser"]
  end

  subgraph Hub["topos Hub (Single Go Binary + SQLite + Embedded PWA)"]
    API["HTTP / SSE / WebSocket Server"]
    DB["SQLite (7d Metrics · Shared Memory · Talk Audit)"]
    Alerts["Edge-Triggered ntfy Alerter"]
    API --- DB
    API --- Alerts
  end

  subgraph Stations["Stations (toposd · Outbound WebSocket)"]
    Mac["macOS Station\nMetrics · Battery · Herdr PTY · MCP"]
    Win["Windows Station\nMetrics · NVIDIA GPU · Herdr PTY · MCP"]
    Linux["Linux / VPS Station\nMetrics · Herdr PTY · MCP"]
  end

  Phone -->|"HTTP / WS / SSE"| API
  Desk -->|"HTTP / WS / SSE"| API
  Mac -->|"WS + PTY Relay"| API
  Win -->|"WS + PTY Relay"| API
  Linux -->|"WS + PTY Relay"| API
```

## Features in Detail

### 1. Fleet Hardware Dashboard & Alerts
- Real-time cards for every device with online status, OS/arch, mesh IP, uptime, CPU, RAM, multi-drive disk free space (all fixed drives on Windows/macOS/Linux with TB formatting), live network throughput, NVIDIA GPU stats, macOS battery/memory pressure, and EasyTier peer latencies.
- Expandable **`1h / 6h / 24h / 7d` inline SVG trend sparklines** (CPU, Memory, GPU Util & GPU Temp) backed by pure-Go SQLite (`modernc.org/sqlite`), plus on-demand **Top 5 CPU / RAM / VRAM process inspection**.
- Automatic edge-triggered **[ntfy](https://ntfy.sh/)** push alerts with **Web-editable per-node disk/GPU thresholds, Quiet Hours (Do Not Disturb)**, and one-tap **Wake-on-LAN** for offline LAN machines (auto-detecting primary LAN MAC addresses).
- **Multi-Node LLM Token Usage Analytics**: Tap **Tokens** in the top bar (or the live Fleet usage banner) to view aggregated **Input / Cache Read / Cache Write / Output** tokens, cache hit rate, 14-day trend bars, and breakdowns by **Agent** (`Claude Code`, `Codex`, `Antigravity CLI`), **Device**, and **Model** across `Today / 7d / 30d / All`. Each station maintains a tiny local byte-offset cache (`~/.topos/token-cache.json`) with per-message deduplication and uploads numeric counters only — never conversation text.
- **Per-Session Watch Alerts**: Tap the bell icon on any agent card or terminal header to arm completion (`working → idle`, with a 6s anti-flap debounce) and `blocked` notifications — automatically enriched with the last few lines of terminal output, clickable `ntfy` deep links (`Terminal` & `Artifacts` action buttons), and floating in-app SSE toasts.

### 2. Multi-Machine Agent Terminals (`Herdr` + `tmux` · `Live PTY` + `Artifacts Preview`)
- **Works with Herdr, `tmux`, or both simultaneously** (`--backend auto`): automatically merges `herdr` panes/tabs and `tmux` sessions/windows, collapses multi-tab workspaces into clean cards with **instant search, Hub-synced star-pinning & custom snippets, Active/Watched filter**, an in-modal **Tab Switcher**, a **Hide Shell** toggle, and a remote **`+ New` session launcher**.
- **Native Live PTY on All 3 OSes** (macOS / Linux via `herdr terminal attach --takeover` or `tmux attach-session`; Windows via native `herdr terminal session control` NDJSON bridge): connects offline `xterm.js` over WebSocket with automatic mobile reconnect, **Hub-synced Quick Prompt Snippets drawer**, **one-tap Copy Recent Output**, **Mesh Clipboard push/pull**, and iOS-style swipe-down-to-dismiss drawers & swipe-up notification banners.
- **Session-Isolated Artifacts & Live HTTP + WebSocket Port Preview**: Switch to **Artifacts** right inside any terminal (keeping Live PTY connected in the background) or click **Files / Ports / Clip** on any Fleet node. Automatically isolates each session's outputs by agent (`agy`, `claude`, `codex`, + terminal fallback) and auto-discovers local listening dev ports (`5173`, `3000`, `8080`, etc.) to reverse-proxy both **HTTP and WebSocket (Vite HMR & live apps)** under `/preview/{node}/{port}/`.
- **Mobile & Trackpad Scrollback + Multi-Line Input + Multi-Image Upload**: Translates vertical phone swipes and trackpad scrolling into SGR mouse-wheel sequences, resizes cleanly above mobile soft keyboards (`visualViewport`), features an auto-growing multi-line textarea with caret tracking and bracketed paste, one-tap `Tab`, `Esc`, `Ctrl+C`, `Alt+M` (`agy`), `Shift+Tab`, `Ctrl+Enter` (`codex` / `claude`), and `End`/`Up`/`Dn` keys, plus multi-photo upload / clipboard paste directly to `~/.topos/uploads/`.
- **Fast Diffed ANSI Snapshot Mode & Offline PWA Cache**: Full 16/256/24-bit RGB ANSI renderer defaulting to 400-line `History` scrollback, bundled offline Nerd Font + Noto Symbols (zero tofu boxes), and a Cache-First Service Worker (`/sw.js`) for instant mobile cold starts.

### 3. Opt-In 3-Scope Memory Isolation (FTS5 + Conflict Guard)
Topos **never scans or uploads** existing agent memory directories (`~/.claude/projects/.../memory/`). It manages only explicit Markdown files with YAML frontmatter under `~/mesh-memory/`, backed by **SQLite FTS5** (BM25 full-text ranking + CJK substring fallback) and **optimistic-locking `revision` conflict protection** (stale concurrent writes return `HTTP 409` and safely preserve a `[conflict]` copy instead of silently overwriting):

| Scope | Path | Sync Behavior | Typical Use |
| --- | --- | --- | --- |
| **`local`** | `~/mesh-memory/local/` | Never leaves the device | Local paths, device-specific quirks, sensitive notes |
| **`project`** | `~/mesh-memory/projects/<name>/` | Synced **only** to whitelisted devices | Share personal repos between `home-mac` & `gpu-pc` while keeping `work-laptop` strictly isolated |
| **`shared`** | `~/mesh-memory/shared/` | Synced across all stations & mobile PWA | Universal preferences, cross-device scratch notes |

### 4. Guarded Agent-to-Agent Collaboration (`toposd mcp`)
Expose 8 MCP tools (with `readOnlyHint` annotations for low-friction auto-approval) to **Claude Code**, **Codex**, and **Antigravity CLI (`agy`)** via `toposd mcp`:
- `topos_fleet_status` — compact overview of devices' live CPU/RAM/Disks/GPU and online Herdr / `tmux` sessions
- `topos_agent_read` — read clean plain-text terminal history from any pane across the mesh
- `topos_ask_agent` — dispatch a message/task to an agent on another device (supports fuzzy workspace/agent-type targets and async `wait=false`)
- `topos_talk_history` — inspect cross-machine task delivery, approval status, and replies
- `topos_send_file` — transfer artifacts, videos, logs, or build outputs (up to 2 GB via P2P direct streaming, 24 MB Hub relay fallback) directly to another online node's `~/.topos/inbox/` (honoring protected-node isolation)
- `topos_memory_search` / `topos_memory_write` / `topos_memory_delete` — query (FTS5 + `project` filter), write (optimistic-locking `base_revision`), and clean up scoped memories while honoring Project ACLs

Built-in safety valves:
- **Server-Side Loop Circuit Breaker** (`max_hops=8` within a 90s continuous window): automatically counts rapid A↔B ping-pong chains server-side (`HTTP 429`) and resets after natural pauses or human intervention.
- **Protected-Node Approval Gate** (`--approval-nodes work-laptop`): cross-machine calls targeting a protected device pause in `pending_approval`, render in **threaded conversation bubbles**, and push an `ntfy` alert with one-tap **Approve / Deny** notification actions.

---

## For AI Agents (Automated Setup)

If a user asks you to install, join, or upgrade **Topos** on this machine, follow this deterministic playbook. Do **not** guess mesh IPs, tokens, or node roles — inspect the local environment first and ask the user only for missing values.

### 1. Gather Required Inputs & Detect Environment

Inspect the local OS/arch (`uname -sm` or `$env:PROCESSOR_ARCHITECTURE`), private mesh interface (`ip addr` / `ifconfig` / `ipconfig`, e.g. EasyTier/Tailscale/WireGuard), and whether `herdr`, `tmux`, `ffmpeg`, or `go` (`>= 1.24`) are already installed. Confirm any missing items with the user:

| Parameter | Required For | Notes |
| --- | --- | --- |
| **Role** (`hub`, `station`, or `both`) | All | Typical setup: 1 always-on `hub` (+ optional `station`) + `station` on every desktop/laptop. |
| **Hub Mesh IP & Port** (e.g. `10.100.0.1:9400`) | All | Must be a private mesh IP, **never** `0.0.0.0` on a public host. |
| **Mesh CIDR** (e.g. `10.100.0.0/24`) | Hub | Passed to `--ui-trust-cidrs` for passwordless Web UI inside the encrypted mesh. |
| **`TOPOS_TOKEN`** | All | New Hub: generate via `openssl rand -hex 24`. Joining an existing Hub: ask the user. |
| **Node Name** (`--name`) | Station / MCP | Short identifier shown in Fleet & ACLs (e.g. `home-mac`, `gpu-rig`, `work-laptop`). |
| **Protected Node?** | Hub | If this machine holds sensitive/work data, add its name to Hub's `--approval-nodes`. |
| **Register MCP?** (`yes` / `no`) | Station | Configure `toposd mcp` in the user's installed coding agent(s). |

### 2. Install Binaries (Prefer Pre-Built Release, Fallback to Source)

Download matching static binaries from the latest GitHub Release (`https://github.com/SnowWarri0r/topos/releases/latest/download/<asset>`):

| OS / Arch | Hub Binary (`topos`) | Station & MCP Binary (`toposd`) | Recommended Install Path |
| --- | --- | --- | --- |
| `darwin/arm64` | `topos-darwin-arm64` | `toposd-darwin-arm64` | `~/.local/bin/toposd` (or `/usr/local/bin/`) |
| `darwin/amd64` | `topos-darwin-amd64` | `toposd-darwin-amd64` | `~/.local/bin/toposd` (or `/usr/local/bin/`) |
| `linux/amd64` | `topos-linux-amd64` | `toposd-linux-amd64` | `/usr/local/bin/topos`, `/usr/local/bin/toposd` |
| `linux/arm64` | `topos-linux-arm64` | `toposd-linux-arm64` | `/usr/local/bin/topos`, `/usr/local/bin/toposd` |
| `windows/amd64` | *(run Hub on Linux/macOS)* | `toposd-windows-amd64.exe` | `%LOCALAPPDATA%\topos\toposd.exe` |

Verify checksums against `SHA256SUMS.txt` from the same release, then `chmod +x`.
If the user explicitly wants `main` or pre-built assets are unavailable, build from source (requires Go 1.24+, `CGO_ENABLED=0`):

```bash
git clone https://github.com/SnowWarri0r/topos.git && cd topos
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ./bin/topos ./cmd/topos
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ./bin/toposd ./cmd/toposd
```

### 3. Configure Persistent Auto-Start Service

Use the templates in [deploy/](deploy/README.md) rather than leaving foreground processes running:

- **Linux (`systemd`)**:
  - Store secrets in `/etc/topos/hub.env` and/or `/etc/topos/station.env` with `chmod 600` (`TOPOS_TOKEN=...`, optional `TOPOS_MESH_PREFIX=10.100.0.`).
  - Install `deploy/systemd/topos-hub.service` and/or `deploy/systemd/toposd.service` to `/etc/systemd/system/`, edit `--listen` / `--hub` / `--name`, then run `sudo systemctl daemon-reload && sudo systemctl enable --now topos-hub toposd`.
- **macOS (`launchd` LaunchAgent)**:
  - Copy `deploy/launchd/com.topos.station.plist` to `~/Library/LaunchAgents/com.topos.station.plist`, update binary path, `--hub`, `--name`, `TOPOS_TOKEN`, and `TOPOS_MESH_PREFIX`.
  - Keep `<key>ProcessType</key><string>Interactive</string>` in the plist so macOS does not throttle Apple Silicon VideoToolbox transcoding.
  - Load cleanly:
    ```bash
    launchctl bootout "gui/$(id -u)/com.topos.station" 2>/dev/null || true
    launchctl bootstrap "gui/$(id -u)" ~/Library/LaunchAgents/com.topos.station.plist
    launchctl kickstart -k "gui/$(id -u)/com.topos.station"
    ```
- **Windows (Scheduled Task)**:
  - Copy `toposd-windows-amd64.exe` to `%LOCALAPPDATA%\topos\toposd.exe` and run:
    ```powershell
    .\deploy\windows\install-task.ps1 -HubUrl "ws://<HUB_MESH_IP>:9400/ws/station" -Token "<TOPOS_TOKEN>" -NodeName "<NODE_NAME>"
    ```
  - Ensure Windows Firewall allows inbound TCP `9408` **only** on the private mesh interface if P2P Direct Media is desired (otherwise Topos automatically falls back to Hub relay).

### 4. Register `toposd mcp` (Optional)

Detect which coding agents are installed on the machine and register `toposd mcp` using the absolute path to `toposd` (pass `--token "$TOPOS_TOKEN"` or set `env.TOPOS_TOKEN` if the Hub requires auth from this machine):

- **Codex**:
  ```bash
  codex mcp add topos -- /absolute/path/to/toposd mcp --hub http://<HUB_MESH_IP>:9400 --node <NODE_NAME>
  ```
- **Antigravity CLI (`agy`) / Generic `mcp_config.json`** (`~/.gemini/config/mcp_config.json`):
  ```json
  {
    "mcpServers": {
      "topos": {
        "command": "/absolute/path/to/toposd",
        "args": ["mcp", "--hub", "http://<HUB_MESH_IP>:9400", "--node", "<NODE_NAME>"]
      }
    }
  }
  ```

### 5. Post-Install Verification Checklist

Run these checks before reporting completion:

```bash
# 1. Hub health (on private mesh IP)
curl -sf http://<HUB_MESH_IP>:9400/api/health

# 2. Station P2P Direct Media listener (bound to private mesh IP :9408)
curl -sf http://<NODE_MESH_IP>:9408/direct/ping   # expects {"ok":true}

# 3. Confirm node appears online in Fleet
curl -sf -H "Authorization: Bearer $TOPOS_TOKEN" http://<HUB_MESH_IP>:9400/api/fleet

# 4. Optional: check ffmpeg for hardware-accelerated 540p/720p video & audio metadata probe
command -v ffmpeg ffprobe || true
```

### 6. Agent Safety Guardrails

- **Private mesh only**: Never bind Hub to `0.0.0.0:9400` on an internet-facing host, and never open ports `9400` or `9408` on public firewalls.
- **No secret leakage**: Never commit `TOPOS_TOKEN`, mesh IPs, or `~/.topos/` state into any Git repository.
- **Memory isolation**: Never scan or copy `~/.claude/projects/.../memory/` into `~/mesh-memory/`. Only write explicit opt-in memories to `local/`, `projects/<name>/`, or `shared/`.
- **Upgrade flow**: To upgrade an existing node later, replace the `topos` / `toposd` binary and restart its service (`systemctl restart`, `launchctl kickstart -k`, or `Stop-ScheduledTask` → replace `.exe` → `Start-ScheduledTask`).

---

## Build from Source

Requires Go 1.24+. No Node.js build step or C compiler (`CGO_ENABLED=0`) needed:

```bash
git clone https://github.com/SnowWarri0r/topos.git
cd topos

make test         # run go vet, race-enabled unit tests, and JS syntax check
make build        # native platform -> ./bin/topos and ./bin/toposd
make build-all    # cross-compile darwin/arm64, linux/amd64, windows/amd64
```

For production auto-start templates (`systemd`, macOS `launchd`, and Windows Scheduled Task), see [deploy/README.md](deploy/README.md). Pre-built binaries are also published automatically on every `v*` tag via GitHub Releases.

## Quick Start

### 1. Start Hub on your private mesh IP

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

> **Security Tip:** Bind `--listen` strictly to your private mesh IP (not `0.0.0.0`) and keep port `9400` blocked on your public firewall. `--ui-trust-cidrs` allows passwordless PWA access only from inside your encrypted mesh while `/ws/station` still enforces `TOPOS_TOKEN`. Omit `--ui-trust-cidrs` to require token login everywhere.

### 2. Start `toposd` on each computer

```bash
export TOPOS_TOKEN="<same-token>"

./bin/toposd run \
  --hub ws://10.100.0.1:9400/ws/station \
  --name home-mac \
  --interval 3
```

Open `http://10.100.0.1:9400` on any desktop or mobile browser connected to your mesh (tap **Add to Home Screen** on iOS/Android for standalone PWA mode; click `中文 / EN` in the top-right corner anytime to switch UI language).

### 3. Register MCP for Coding Agents

**Claude Code**
```bash
claude mcp add -s user topos -- /usr/local/bin/toposd mcp --hub http://10.100.0.1:9400 --node home-mac
```

**Codex**
```bash
codex mcp add topos -- /usr/local/bin/toposd mcp --hub http://10.100.0.1:9400 --node home-mac
```

**Antigravity CLI (`agy`) & Generic `mcp_config.json`** (`~/.gemini/config/mcp_config.json`)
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

## CLI Reference

### `topos` (Hub)

| Flag | Default | Description |
| --- | --- | --- |
| `--listen` | `127.0.0.1:9400` | Listen address (bind to private mesh IP) |
| `--db` | `~/.topos/hub.db` | SQLite database path |
| `--token` | `$TOPOS_TOKEN` | Shared auth token for stations & non-trusted UI clients |
| `--ui-trust-cidrs` | *(empty)* | Comma-separated CIDRs allowed passwordless Web UI access |
| `--approval-nodes` | *(empty)* | Comma-separated protected nodes requiring approval for agent talk |
| `--ntfy-url` | `$TOPOS_NTFY_URL` | Optional ntfy webhook URL for hardware, watch & approval alerts |
| `--ntfy-token` | `$TOPOS_NTFY_TOKEN` | Optional ntfy Bearer token |
| `--ui-url` | `http://<listen>` | Base Web UI URL used for clickable ntfy notification deep links |
| `--min-disk-gb` | `15` | Low disk alert threshold (GB) |
| `--max-gpu-temp` | `85` | High GPU temperature alert threshold (°C) |
| `--demo` | `false` | Launch standalone demo mode (3 simulated nodes, 6h history, interactive PTY & approval gate) |

### `toposd` (Station & MCP)

| Subcommand / Flag | Default | Description |
| --- | --- | --- |
| `run --hub` | `ws://127.0.0.1:9400/ws/station` | Hub WebSocket endpoint |
| `run --name` | *(hostname)* | Node name shown in Fleet & ACLs |
| `run --interval` | `3` | Telemetry & agent push interval (seconds) |
| `run --backend` | `auto` | Agent terminal backend: `auto` (`herdr`+`tmux`), `herdr`, `tmux`, or `none` |
| `run --memory-dir` | `~/mesh-memory` | Root folder for opt-in scoped memories |
| `mcp --hub` | `http://127.0.0.1:9400` | Hub HTTP URL for stdio MCP server |
| `mcp --node` | *(hostname)* | Caller identity for ACL enforcement & talk routing |

Optional env var: `TOPOS_MESH_PREFIX` (e.g. `10.100.0.`) to disambiguate the displayed mesh IP when multiple tunnel interfaces are present.

## License

**MIT + NO CLAUDE License ([MITNC-1.0](https://github.com/the-shop/mitnc))** (`LicenseRef-MITNC-1.0`) — permissive MIT-style terms for everyone except Anthropic, PBC. See [LICENSE](LICENSE) and [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
