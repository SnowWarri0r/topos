const I18N = {
  en: {
    langBtn: "中文",
    connecting: "Connecting to mesh...",
    connected: "Private mesh connected",
    reconnecting: "Reconnecting...",
    connFailed: "Connection failed: ",
    navFleet: "Fleet",
    navAgents: "Agents",
    navMemory: "Memory",
    navTalk: "Talk",
    online: "online",
    working: "working",
    blocked: "blocked",
    noNodes: "Waiting for stations... Start <code>toposd</code> on your devices.",
    hideTrend: "Hide",
    showTrend: "Trends",
    procsBtn: "Procs",
    hideProcs: "Hide Procs",
    procsLoading: "Sampling top processes...",
    noHistory: "No history samples yet (recorded every 30s)",
    memory: "Memory",
    diskFree: "Disk Free",
    used: "used",
    netRate: "Network",
    pressure: "pressure:",
    sparkLabel: "CPU (blue) · Memory (green)",
    gpuSparkLabel: "GPU Util (amber) · GPU Temp °C (red)",
    offlineLastSeen: "Offline · last seen ",
    all: "All",
    hideShell: "Hide Shell",
    newSession: "+ New",
    newAgTitle: "New Remote Session",
    newAgLabelPh: "Workspace / Session label (optional)",
    newAgCwdPh: "Working directory (optional, e.g. ~/src/app)",
    newAgSubmit: "Create & Open",
    creatingSession: "Creating...",
    tabsSuffix: "tabs",
    talkFilterAll: "All",
    talkFilterPending: "Pending",
    talkFilterFailed: "Failed",
    openTerm: "Terminal",
    noAgents: "No active agent sessions match this filter.",
    memNotice: "<strong>Isolation boundary:</strong> Topos <strong>never reads or uploads</strong> existing <code>~/.claude/projects/.../memory/</code> directories. Only notes explicitly written to <code>shared</code> or <code>project</code> sync via Hub; <code>local</code> stays strictly on-device in <code>~/mesh-memory/local/</code>.",
    scopeShared: "Shared (All Devices)",
    scopeProject: "Project (Whitelisted)",
    scopeLocal: "Local (Device-Only)",
    nodePrefix: "Node: ",
    searchMem: "Search memory...",
    query: "Search",
    aclTitle: "Project Sync Whitelist (Device Isolation)",
    aclDesc: "Example: set <code>my-project</code> to <code>desktop,server</code> so other devices (e.g. <code>work-laptop</code>) never sync its memories.",
    aclEmpty: "No project ACLs configured yet",
    aclProjPh: "Project name (e.g. my-project)",
    aclNodesPh: "Allowed nodes (comma-separated, e.g. desktop,server)",
    saveAcl: "Save Whitelist",
    memEditorTitle: "Create / Update Memory",
    scopeLabel: "scope: ",
    titlePh: "Title",
    contentPh: "Markdown memory content...",
    saveMem: "Save Memory",
    edit: "Edit",
    cancelEdit: "Cancel Edit",
    editingRev: "Editing",
    conflictAlert: "Revision conflict detected! Another device updated this note first. Your draft was safely preserved as a [conflict] copy.",
    noMemories: "No memories in this scope yet.",
    del: "Delete",
    confirmDel: "Delete ",
    emptyAlert: "Title and content are required",
    projReqAlert: "Project name is required",
    pendingTitle: "Pending Cross-Device Approvals",
    approve: "Approve",
    deny: "Deny",
    talkTitle: "Cross-Device Agent Dispatch",
    talkDesc: "Protected nodes ({nodes}) pause incoming agent messages for manual approval; max hops defaults to 6 to prevent loops.",
    none: "none",
    selectTarget: "Select target device & agent session...",
    talkPh: "Enter task or message for the target agent...",
    talkSend: "Send & Wait Reply",
    noTalks: "No cross-device agent messages yet. Register <code>toposd mcp</code> so agents on any machine can collaborate here.",
    modePty: "Live PTY",
    modeSnap: "Snapshot",
    close: "Close",
    visible: "Visible",
    history: "History",
    refresh: "Refresh",
    promptPh: "Send text + Enter directly to terminal...",
    send: "Send",
    authTitle: "Topos Mesh Token",
    authSub: "Enter the shared Hub access token",
    unlock: "Unlock",
    invalidTok: "Invalid token",
    winSnapNote: "Windows fast ANSI stream (0.7s)",
    xtermFail: "xterm unavailable, switched to ANSI snapshot",
    ptyClosed: "PTY detached, switched to snapshot",
    ptyErr: "PTY connection failed, switched to snapshot",
    ptyReconnecting: "Live PTY disconnected — reconnecting...",
    readErr: "Read failed: ",
    noOutput: "(no output)",
    uploadingImg: "Uploading image to remote machine...",
    uploadOk: "Uploaded → ",
    uploadMultiOk: "Uploaded {n} images",
    uploadErr: "Image upload failed: ",
    uploadTooLarge: "Image exceeds 15 MB limit",
    uploadBtnTitle: "Upload images (multi-select or paste)",
    modeArt: "Artifacts",
    filesBtn: "Files",
    artMedia: "Media",
    artAll: "Artifacts",
    artBrowse: "Browse",
    artUploads: "Uploads",
    artCwd: "Workspace",
    artHome: "Home",
    artGo: "Go",
    artLoading: "Scanning artifacts...",
    artEmpty: "No matching artifacts found in this directory.",
    artCopyPath: "Copy Path",
    artCopied: "Copied",
    artDownload: "Download",
    artOpenNew: "Open Tab",
    artRendered: "Rendered",
    artRaw: "Raw",
    artTooLargeText: "File is too large for inline text preview. Tap Download instead.",
    artUnsupported: "Inline preview is not available for this file type. Tap Download to open locally.",
    artItems: "items",
    watchOnTitle: "Watching (push when done or blocked) — tap to stop",
    watchOffTitle: "Watch session (notify when done or waiting for input)",
    watchDoneToast: "Finished",
    watchBlockedToast: "Needs Input",
  },
  zh: {
    langBtn: "EN",
    connecting: "连接内网中...",
    connected: "私有内网已连接",
    reconnecting: "重连中...",
    connFailed: "连接失败: ",
    navFleet: "硬件",
    navAgents: "Agents",
    navMemory: "记忆",
    navTalk: "互聊",
    online: "在线",
    working: "运行中",
    blocked: "待确认",
    noNodes: "等待节点接入… 请在各台电脑启动 <code>toposd</code>。",
    hideTrend: "收起",
    showTrend: "趋势",
    procsBtn: "进程",
    hideProcs: "收起进程",
    procsLoading: "正在采样 Top 进程...",
    noHistory: "暂无历史趋势点（每 30s 记录一次）",
    memory: "内存",
    diskFree: "磁盘余量",
    used: "已用",
    netRate: "实时网速",
    pressure: "压力:",
    sparkLabel: "CPU (蓝) · 内存 (绿)",
    gpuSparkLabel: "GPU 利用率 (琥珀) · GPU 温度 °C (红)",
    offlineLastSeen: "节点离线 · 上次在线 ",
    all: "全部",
    hideShell: "隐藏 Shell",
    newSession: "+ 新建",
    newAgTitle: "远程新建会话",
    newAgLabelPh: "Workspace / 会话名称（可选）",
    newAgCwdPh: "工作目录（可选，如 ~/src/app）",
    newAgSubmit: "创建并切入",
    creatingSession: "创建中...",
    tabsSuffix: "个标签",
    talkFilterAll: "全部",
    talkFilterPending: "待审批",
    talkFilterFailed: "失败",
    openTerm: "切入终端",
    noAgents: "当前筛选下没有运行中的 Agent 会话。",
    memNotice: "<strong>记忆安全边界：</strong>本系统<strong>绝不读取或上传</strong>各设备的 <code>~/.claude/projects/.../memory/</code>。只有你显式写入 <code>shared</code> / <code>project</code> 的笔记才会跨机同步；<code>local</code> 笔记严格留在单台设备 <code>~/mesh-memory/local/</code>。",
    scopeShared: "Shared（全设备共享）",
    scopeProject: "Project（按设备白名单）",
    scopeLocal: "Local（单机强隔离）",
    nodePrefix: "节点: ",
    searchMem: "搜索记忆...",
    query: "查询",
    aclTitle: "项目同步白名单（隔离受限设备）",
    aclDesc: "例如把 <code>my-project</code> 设为 <code>desktop,server</code>，则其他设备（如 <code>work-laptop</code>）绝不会同步该项目的任何记忆。",
    aclEmpty: "暂无白名单配置",
    aclProjPh: "项目名 (如 my-project)",
    aclNodesPh: "允许设备 (逗号分隔, 如 desktop,server)",
    saveAcl: "保存白名单",
    memEditorTitle: "新建 / 更新记忆",
    scopeLabel: "当前作用域：",
    titlePh: "标题",
    contentPh: "Markdown 记忆内容...",
    saveMem: "保存记忆",
    edit: "编辑",
    cancelEdit: "取消编辑",
    editingRev: "正在编辑",
    conflictAlert: "检测到并发版本冲突！其他设备已先一步修改了此笔记，你的改动已安全保存为 [conflict] 副本，未覆盖原内容。",
    noMemories: "当前作用域下还没有记忆条目。",
    del: "删除",
    confirmDel: "确定删除 ",
    emptyAlert: "标题和内容不能为空",
    projReqAlert: "请填写项目名",
    pendingTitle: "待你审批的跨机 Agent 请求",
    approve: "批准放行",
    deny: "拒绝",
    talkTitle: "跨机派活 / Agent 对话",
    talkDesc: "受保护节点（{nodes}）收到来自其他 Agent 的消息时会自动挂起等待审批；最大轮次默认 6 跳防死循环。",
    none: "无",
    selectTarget: "选择目标机器与 Agent 会话...",
    talkPh: "输入要派发的任务或消息...",
    talkSend: "发送并等待回复",
    noTalks: "还没有跨机 Agent 对话记录。接入 <code>toposd mcp</code> 后，任意机器上的 Agent 都可以互相发消息并在此实时围观。",
    modePty: "实时切入",
    modeSnap: "快照",
    close: "关闭",
    visible: "当前屏幕",
    history: "滚动历史",
    refresh: "刷新",
    promptPh: "直接向终端输入文本并回车...",
    send: "发送",
    authTitle: "Topos 内网访问口令",
    authSub: "请输入 Hub 启动时设置的 Token",
    unlock: "解锁",
    invalidTok: "口令错误",
    winSnapNote: "Windows 高频彩色流 (0.7s)",
    xtermFail: "xterm 加载失败，已切到彩色快照",
    ptyClosed: "PTY 已断开，切回快照",
    ptyErr: "PTY 连接失败，切回快照",
    ptyReconnecting: "实时终端连接中断，正在自动重连...",
    readErr: "读取失败: ",
    noOutput: "(无输出)",
    uploadingImg: "正在上传图片到目标机器...",
    uploadOk: "已上传 → ",
    uploadMultiOk: "已上传 {n} 张图片",
    uploadErr: "图片上传失败: ",
    uploadTooLarge: "图片不能超过 15 MB",
    uploadBtnTitle: "上传图片到目标电脑（支持多选或直接粘贴截图）",
    modeArt: "产物",
    filesBtn: "产物",
    artMedia: "图片/视频",
    artAll: "全部产物",
    artBrowse: "目录",
    artUploads: "上传图",
    artCwd: "工作区",
    artHome: "主目录",
    artGo: "跳转",
    artLoading: "正在扫描产物...",
    artEmpty: "该目录下暂无匹配的产物文件。",
    artCopyPath: "复制路径",
    artCopied: "已复制",
    artDownload: "下载",
    artOpenNew: "新标签打开",
    artRendered: "渲染",
    artRaw: "源码",
    artTooLargeText: "文本文件过大，请直接点击下载查看。",
    artUnsupported: "该文件类型暂不支持在线预览，请点击下载到本地打开。",
    artItems: "项",
    watchOnTitle: "已盯住（任务完成或待确认时推送通知），点击取消",
    watchOffTitle: "盯住此会话（任务完工或卡确认时主动推送通知）",
    watchDoneToast: "任务已完成",
    watchBlockedToast: "等待确认",
  },
};

const state = {
  lang: localStorage.getItem("topos_lang") || "en",
  tab: "fleet",
  fleet: [],
  watches: new Set(),
  approvalNodes: [],
  history: {},
  historyHours: {},
  expandedHistory: {},
  procs: {},
  expandedProcs: {},
  agentFilterNode: "all",
  hideShell: localStorage.getItem("topos_hide_shell") !== "0",
  talkFilter: "all",
  memScope: "shared",
  memLocalNode: "",
  memQuery: "",
  editingMem: null, // { id, base_revision, title, project, content }
  memories: [],
  acls: [],
  talks: [],
  activeAgent: null,
  agentMode: "pty",
  snapSource: "recent-unwrapped",
  snapFirstLoad: true,
  agentPollTimer: null,
  xterm: null,
  fitAddon: null,
  termWS: null,
  termCleanup: null,
  ptyRetryTimer: null,
  ptyRetries: 0,
  resizeObserver: null,
  sseConnected: false,
};

const SVG_IMG = `<svg class="ico-sm" viewBox="0 0 24 24"><rect x="3" y="3" width="18" height="18" rx="2"/><circle cx="8.5" cy="8.5" r="1.5"/><polyline points="21 15 16 10 5 21"/></svg>`;
const SVG_SPIN = `<svg class="ico-sm spin" viewBox="0 0 24 24"><path d="M21 12a9 9 0 1 1-6.219-8.56"/></svg>`;
const SVG_BAT = `<svg class="ico-xs" viewBox="0 0 24 24"><rect x="2" y="7" width="16" height="10" rx="2"/><line x1="22" y1="11" x2="22" y2="13"/></svg>`;
const SVG_BAT_CHG = `<svg class="ico-xs" viewBox="0 0 24 24"><path d="M5 18H3a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h3.19M15 6h2a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2h-3.19"/><line x1="23" y1="13" x2="23" y2="11"/><polyline points="11 6 7 12 13 12 9 18"/></svg>`;
const SVG_BELL = `<svg viewBox="0 0 24 24"><path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"/><path d="M13.73 21a2 2 0 0 1-3.46 0"/></svg>`;
const SVG_BELL_ON = `<svg viewBox="0 0 24 24"><path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"/><path d="M13.73 21a2 2 0 0 1-3.46 0"/><circle cx="18.5" cy="5.5" r="2.8" fill="currentColor" stroke="none"/></svg>`;

function isWatched(node, pane) {
  return state.watches.has(`${node}|${pane}`);
}

function syncWatchesFromList(list) {
  const next = new Set();
  for (const w of list || []) {
    if (w && w.node_name && w.pane_id) next.add(`${w.node_name}|${w.pane_id}`);
  }
  state.watches = next;
  syncModalWatchBtn();
}

function syncModalWatchBtn() {
  const btn = $("#m-watch-btn");
  if (!btn) return;
  if (!state.activeAgent) {
    btn.classList.remove("watching");
    btn.innerHTML = SVG_BELL;
    return;
  }
  const on = isWatched(state.activeAgent.node, state.activeAgent.pane);
  btn.classList.toggle("watching", on);
  btn.innerHTML = on ? SVG_BELL_ON : SVG_BELL;
  btn.title = on ? t("watchOnTitle") : t("watchOffTitle");
}

async function toggleAgentWatch(node, pane) {
  try {
    const res = await api("/api/watches", {
      method: "POST",
      body: JSON.stringify({ node, pane }),
    });
    if (Array.isArray(res.watches)) {
      syncWatchesFromList(res.watches);
    } else {
      const k = `${node}|${pane}`;
      if (res.watched) state.watches.add(k);
      else state.watches.delete(k);
      syncModalWatchBtn();
    }
    if (state.tab === "agents") render();
  } catch {}
}

function showWatchToast(ev) {
  const stack = $("#toast-stack");
  if (!stack || !ev) return;
  const isBlocked = ev.kind === "blocked";
  const card = document.createElement("div");
  card.className = "toast-card";
  const heading = `${isBlocked ? t("watchBlockedToast") : t("watchDoneToast")} · ${ev.label || ev.pane}`;
  card.innerHTML = `
    <div class="toast-head">
      <div class="toast-title"><span class="toast-dot ${isBlocked ? "blocked" : ""}"></span><span>${esc(heading)}</span></div>
      <span class="pill">${esc(ev.node)}/${esc(ev.agent || "agent")}</span>
    </div>
    ${ev.snippet ? `<div class="toast-body">${esc(ev.snippet)}</div>` : ""}
    <div class="toast-actions">
      <button type="button" class="btn btn-sm btn-primary" data-toast-open="pty">${t("openTerm")}</button>
      <button type="button" class="btn btn-sm" data-toast-open="art">${t("modeArt")}</button>
      <button type="button" class="btn btn-sm" data-toast-dismiss="1" style="margin-left:auto">${t("close")}</button>
    </div>
  `;
  const dismiss = () => {
    card.classList.remove("show");
    setTimeout(() => card.remove(), 350);
  };
  const timer = setTimeout(dismiss, 10000);
  card.querySelectorAll("[data-toast-open]").forEach((b) => {
    b.onclick = () => {
      clearTimeout(timer);
      dismiss();
      openAgentModal(ev.node, ev.pane, { initialMode: b.dataset.toastOpen });
    };
  });
  const closeBtn = card.querySelector("[data-toast-dismiss]");
  if (closeBtn) closeBtn.onclick = () => { clearTimeout(timer); dismiss(); };

  stack.prepend(card);
  void card.offsetHeight;
  requestAnimationFrame(() => card.classList.add("show"));
}

const t = (k) => (I18N[state.lang] || I18N.en)[k] || I18N.en[k] || k;
const $ = (s) => document.querySelector(s);
const esc = (s) => String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));

function showModal(el) {
  if (!el) return;
  clearTimeout(el._hideTimer);
  el.classList.remove("hidden");
  // Force layout + double rAF so Chromium/Safari never batch display:flex and .open into 1 frame
  void el.offsetHeight;
  requestAnimationFrame(() => {
    requestAnimationFrame(() => el.classList.add("open"));
  });
}
function hideModal(el) {
  if (!el) return;
  el.classList.remove("open");
  clearTimeout(el._hideTimer);
  el._hideTimer = setTimeout(() => el.classList.add("hidden"), 440);
}

function formatTalkReply(raw, fallbackTarget) {
  const s = String(raw || "").trim();
  if (s.startsWith("{") && s.includes("cli:agent:prompt")) {
    try {
      const obj = JSON.parse(s);
      const ag = obj?.result?.agent;
      if (ag) {
        return `Delivered to ${ag.pane_id || fallbackTarget} (${ag.agent || "agent"} · ${ag.agent_status || "ok"})`;
      }
    } catch {}
  }
  return s;
}
const isFormFocused = () => {
  const tag = document.activeElement?.tagName;
  return tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT";
};

function applyStaticLang() {
  document.documentElement.lang = state.lang === "zh" ? "zh-CN" : "en";
  $("#lang-toggle").textContent = t("langBtn");
  $("#nav-lbl-fleet").textContent = t("navFleet");
  $("#nav-lbl-agents").textContent = t("navAgents");
  $("#nav-lbl-memory").textContent = t("navMemory");
  $("#nav-lbl-talk").textContent = t("navTalk");
  $("#m-mode-pty").textContent = t("modePty");
  $("#m-mode-snap").textContent = t("modeSnap");
  if ($("#m-mode-art")) $("#m-mode-art").textContent = t("modeArt");
  $("#m-close").textContent = t("close");
  if ($("#f-modal-close")) $("#f-modal-close").textContent = t("close");
  if ($("#pv-copy-path")) $("#pv-copy-path").textContent = t("artCopyPath");
  if ($("#pv-download")) $("#pv-download").textContent = t("artDownload");
  if ($("#pv-close")) $("#pv-close").textContent = t("close");
  $("#m-src-visible").textContent = t("visible");
  $("#m-src-recent").textContent = t("history");
  $("#m-refresh").textContent = t("refresh");
  $("#m-prompt-input").placeholder = t("promptPh");
  $("#m-prompt-send").textContent = t("send");
  if ($("#m-img-btn")) $("#m-img-btn").title = t("uploadBtnTitle");
  if ($("#new-ag-title")) $("#new-ag-title").textContent = t("newAgTitle");
  if ($("#new-ag-close")) $("#new-ag-close").textContent = t("close");
  if ($("#new-ag-label")) $("#new-ag-label").placeholder = t("newAgLabelPh");
  if ($("#new-ag-cwd")) $("#new-ag-cwd").placeholder = t("newAgCwdPh");
  if ($("#new-ag-submit")) $("#new-ag-submit").textContent = t("newAgSubmit");
  $("#auth-title").textContent = t("authTitle");
  $("#auth-sub").textContent = t("authSub");
  $("#auth-btn").textContent = t("unlock");
  if (state.sseConnected) $("#conn-state").textContent = t("connected");
}

function agentDisplayName(a) {
  const ws = (a.workspace_label || "").trim();
  const tab = (a.tab_label || "").trim();
  if (ws) {
    if (tab && tab !== "1" && tab !== ws) return `${ws} / ${tab}`;
    return ws;
  }
  return a.title || a.pane_id;
}

function agentSubtitle(a) {
  const title = (a.title || "").trim();
  const name = agentDisplayName(a);
  if (!title || title === name || title === "Claude Code") return "";
  return title;
}

function sortAgents(list) {
  const order = { blocked: 0, working: 1, idle: 2 };
  return [...list].sort((a, b) => {
    if (state.agentFilterNode === "all") {
      const sdiff = (order[a.status] ?? 9) - (order[b.status] ?? 9);
      if (sdiff !== 0) return sdiff;
    }
    const ndiff = a.node_name.localeCompare(b.node_name);
    if (ndiff !== 0) return ndiff;
    if ((a.workspace_num || 0) !== (b.workspace_num || 0)) {
      return (a.workspace_num || 999) - (b.workspace_num || 999);
    }
    return a.pane_id.localeCompare(b.pane_id);
  });
}

async function api(path, opts = {}) {
  const res = await fetch(path, {
    credentials: "same-origin",
    headers: { "Content-Type": "application/json", ...(opts.headers || {}) },
    ...opts,
  });
  if (res.status === 401) {
    showModal($("#auth-modal"));
    throw new Error("unauthorized");
  }
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
  return data;
}

function fmtUptime(sec) {
  if (!sec) return "-";
  const d = Math.floor(sec / 86400);
  const h = Math.floor((sec % 86400) / 3600);
  const m = Math.floor((sec % 3600) / 60);
  if (d > 0) return `${d}d ${h}h`;
  if (h > 0) return `${h}h ${m}m`;
  return `${m}m`;
}

function fmtRate(kbps) {
  if (!kbps || kbps < 0.1) return "0 KB/s";
  if (kbps >= 1024) return `${(kbps / 1024).toFixed(1)} MB/s`;
  return `${kbps.toFixed(0)} KB/s`;
}

function fmtSizeGB(gb) {
  const v = Number(gb || 0);
  if (v >= 1024) return `${(v / 1024).toFixed(1)} TB`;
  return `${v.toFixed(1)} GB`;
}

function barClass(pct, freeGB) {
  if (freeGB !== undefined && freeGB < 15) return "crit";
  if (freeGB !== undefined && freeGB < 25) return "warn";
  if (pct >= 90) return "crit";
  if (pct >= 75) return "warn";
  return "";
}

function renderSparkline(pts, key, color, maxVal = 100) {
  if (!pts || pts.length < 2) return `<div class="muted">${t("noHistory")}</div>`;
  const w = 300, h = 60, pad = 4;
  const vals = pts.map((p) => Number(p[key] || 0));
  const hi = Math.max(maxVal, ...vals, 1);
  const lo = 0;
  const coords = vals.map((v, i) => {
    const x = pad + (i / (vals.length - 1)) * (w - pad * 2);
    const y = h - pad - ((v - lo) / (hi - lo)) * (h - pad * 2);
    return `${x.toFixed(1)},${y.toFixed(1)}`;
  });
  return `<svg class="spark-svg" viewBox="0 0 ${w} ${h}" preserveAspectRatio="none">
    <polyline fill="none" stroke="${color}" stroke-width="2" points="${coords.join(" ")}" />
  </svg>`;
}

function updateBadges() {
  const online = state.fleet.filter((n) => n.online).length;
  const allAgents = state.fleet.flatMap((n) => (n.online && n.agents ? n.agents : []));
  const working = allAgents.filter((a) => a.status === "working").length;
  const blocked = allAgents.filter((a) => a.status === "blocked").length;
  const pendingTalks = state.talks.filter((x) => x.status === "pending_approval").length;

  $("#top-stats").innerHTML = `
    <span class="pill pill-green">${online}/${state.fleet.length} ${t("online")}</span>
    <span class="pill pill-blue">${working} ${t("working")}</span>
    ${blocked > 0 ? `<span class="pill pill-amber">${blocked} ${t("blocked")}</span>` : ""}
  `;

  const ba = $("#badge-agents");
  if (blocked > 0) {
    ba.textContent = blocked;
    ba.classList.remove("hidden");
    ba.classList.add("badge-warn");
  } else if (working > 0) {
    ba.textContent = working;
    ba.classList.remove("hidden", "badge-warn");
  } else {
    ba.classList.add("hidden");
  }

  const bt = $("#badge-talk");
  if (pendingTalks > 0) {
    bt.textContent = pendingTalks;
    bt.classList.remove("hidden");
  } else {
    bt.classList.add("hidden");
  }
}

function renderFleet() {
  if (!state.fleet.length) {
    return `<div class="card"><div class="muted">${t("noNodes")}</div></div>`;
  }
  return `<div class="grid">${state.fleet.map((n) => {
    const m = n.metrics || {};
    const disk = m.disk || {};
    const disks = Array.isArray(m.disks) ? m.disks : [];
    const gpus = m.gpus || [];
    const peers = m.easytier_peers || [];
    const name = n.hello.node_name;
    const hist = state.history[name];
    const hours = state.historyHours[name] || 6;
    const exp = !!state.expandedHistory[name];
    const expProcs = !!state.expandedProcs[name];
    const procData = state.procs[name];
    const hasGPUHist = Array.isArray(hist) && hist.some((p) => (p.gpu_util || 0) > 0 || (p.gpu_temp_c || 0) > 0);

    return `<div class="card">
      <div class="card-head">
        <div>
          <div class="node-title">
            <span class="dot ${n.online ? "on" : ""}"></span>
            <span>${esc(name)}</span>
            ${(n.hello.has_herdr || n.hello.has_tmux) ? `<span class="pill pill-purple">${n.hello.has_herdr && n.hello.has_tmux ? "Herdr+tmux" : n.hello.has_herdr ? "Herdr" : "tmux"} ${n.agent_count || 0}</span>` : ""}
          </div>
          <div class="meta-line">${esc(n.hello.os)}/${esc(n.hello.arch)} · ${esc(n.hello.easytier_ip || "-")} · up ${fmtUptime(m.uptime_sec)}</div>
        </div>
        <div style="display:flex;gap:6px;flex-shrink:0">
          ${n.online ? `<button class="btn btn-sm" data-files="${esc(name)}">${t("filesBtn")}</button>` : ""}
          ${n.online ? `<button class="btn btn-sm" data-procs="${esc(name)}">${expProcs ? t("hideProcs") : t("procsBtn")}</button>` : ""}
          <button class="btn btn-sm" data-hist="${esc(name)}">${exp ? t("hideTrend") : t("showTrend")}</button>
        </div>
      </div>

      ${n.online && n.metrics ? `
      <div class="metrics-grid">
        <div class="mbox">
          <div class="mlabel"><span>CPU (${m.cpu_cores || "?"}c)</span><span>load ${m.load1 ?? "-"}</span></div>
          <div class="mval">${(m.cpu_percent || 0).toFixed(1)}%</div>
          <div class="bar ${barClass(m.cpu_percent)}"><i style="width:${Math.min(100, m.cpu_percent || 0)}%"></i></div>
        </div>
        <div class="mbox">
          <div class="mlabel"><span>${t("memory")}</span><span>${(m.mem_used_gb || 0).toFixed(1)}/${(m.mem_total_gb || 0).toFixed(0)}G</span></div>
          <div class="mval">${(m.mem_percent || 0).toFixed(1)}%</div>
          <div class="bar ${barClass(m.mem_percent)}"><i style="width:${Math.min(100, m.mem_percent || 0)}%"></i></div>
        </div>
        <div class="mbox">
          <div class="mlabel"><span>${t("diskFree")}${disk.mount && disks.length > 1 ? ` (${esc(disk.mount)})` : ""}</span><span>${(disk.used_percent || 0).toFixed(0)}% ${t("used")}</span></div>
          <div class="mval">${fmtSizeGB(disk.free_gb)}</div>
          <div class="bar ${barClass(disk.used_percent, disk.free_gb)}"><i style="width:${Math.min(100, disk.used_percent || 0)}%"></i></div>
        </div>
        <div class="mbox">
          <div class="mlabel"><span>${t("netRate")}</span><span>${m.thermal_state ? t("pressure") + esc(m.thermal_state) : ""}</span></div>
          <div class="mval" style="font-size:12px">↓${fmtRate(m.net_rx_kbps)}<br/>↑${fmtRate(m.net_tx_kbps)}</div>
        </div>
      </div>

      ${disks.length > 1 ? `
      <div class="sub-strip" style="margin-top:8px">
        ${disks.map((dk) => {
          const cls = dk.free_gb < 15 || dk.used_percent >= 92 ? "pill-red" : dk.free_gb < 25 || dk.used_percent >= 80 ? "pill-amber" : "";
          return `<span class="pill ${cls}">${esc(dk.mount)} ${fmtSizeGB(dk.free_gb)} / ${fmtSizeGB(dk.total_gb)}</span>`;
        }).join("")}
      </div>` : ""}

      ${gpus.map((g) => `
        <div class="mbox" style="margin-top:8px">
          <div class="mlabel"><span>GPU · ${esc(g.name)}</span><span>${g.temp_c}°C · ${g.power_w}W</span></div>
          <div class="mval">${g.util_percent}% <span class="muted">VRAM ${(g.mem_used_mb/1024).toFixed(1)}/${(g.mem_total_mb/1024).toFixed(1)} GB</span></div>
          <div class="bar ${barClass(g.util_percent)}"><i style="width:${Math.min(100, g.util_percent)}%"></i></div>
        </div>
      `).join("")}

      <div class="sub-strip">
        ${m.battery ? `<span class="pill pill-ico ${m.battery.percent < 20 ? "pill-amber" : "pill-green"}">${m.battery.charging ? SVG_BAT_CHG : SVG_BAT} ${m.battery.percent}%</span>` : ""}
        ${peers.map((p) => `<span class="pill">${esc(p.hostname)} ${p.lat_ms ? p.lat_ms + "ms" : p.cost}</span>`).join("")}
      </div>

      ${expProcs ? `<div class="procs-box">
        ${!procData ? `<div class="muted">${t("procsLoading")}</div>` : `
          <div class="procs-grid">
            <div>
              <div class="procs-col-title">Top CPU</div>
              ${(procData.top_cpu || []).map((p) => `<div class="proc-row"><span class="proc-name">${esc(p.name)}</span><span class="proc-val">${(p.cpu_percent || 0).toFixed(1)}%</span></div>`).join("") || `<div class="muted">-</div>`}
            </div>
            <div>
              <div class="procs-col-title">Top RAM</div>
              ${(procData.top_mem || []).map((p) => `<div class="proc-row"><span class="proc-name">${esc(p.name)}</span><span class="proc-val">${(p.mem_mb || 0) >= 1024 ? ((p.mem_mb / 1024).toFixed(1) + "G") : (Math.round(p.mem_mb || 0) + "M")}</span></div>`).join("") || `<div class="muted">-</div>`}
            </div>
            ${(procData.top_gpu && procData.top_gpu.length) ? `
            <div>
              <div class="procs-col-title">Top VRAM</div>
              ${procData.top_gpu.map((p) => `<div class="proc-row"><span class="proc-name">${esc(p.name)}</span><span class="proc-val">${(p.gpu_mem_mb || 0) >= 1024 ? ((p.gpu_mem_mb / 1024).toFixed(1) + "G") : (Math.round(p.gpu_mem_mb || 0) + "M")}</span></div>`).join("")}
            </div>` : ""}
          </div>
        `}
      </div>` : ""}

      ${exp ? `<div class="spark-wrap">
        <div class="range-bar">
          ${[1, 6, 24, 168].map((h) => `<button class="btn ${hours === h ? "active" : ""}" data-hist-range="${esc(name)}|${h}">${h === 168 ? "7d" : h + "h"}</button>`).join("")}
          <span class="meta-line" style="margin-left:auto">${t("sparkLabel")}</span>
        </div>
        ${renderSparkline(hist, "cpu_percent", "#60a5fa", 100)}
        ${renderSparkline(hist, "mem_percent", "#34d399", 100)}
        ${hasGPUHist ? `
          <div class="meta-line" style="margin:6px 0 4px">${t("gpuSparkLabel")}</div>
          ${renderSparkline(hist, "gpu_util", "#fbbf24", 100)}
          ${renderSparkline(hist, "gpu_temp_c", "#f87171", 100)}
        ` : ""}
      </div>` : ""}
      ` : `<div class="muted">${t("offlineLastSeen")}${new Date(n.last_seen).toLocaleString()}</div>`}
    </div>`;
  }).join("")}</div>`;
}

function groupWorkspaces(agents) {
  const rankStatus = (st) => (st === "blocked" ? 0 : st === "working" ? 1 : 2);
  const byKey = new Map();
  for (const a of agents) {
    const key = a.workspace_id ? `${a.node_name}|${a.workspace_id}` : `${a.node_name}|${a.pane_id}`;
    if (!byKey.has(key)) byKey.set(key, []);
    byKey.get(key).push(a);
  }
  const groups = [];
  for (const list of byKey.values()) {
    list.sort((x, y) => {
      const xs = x.agent === "shell" ? 1 : 0;
      const ys = y.agent === "shell" ? 1 : 0;
      if (xs !== ys) return xs - ys;
      const rx = rankStatus(x.status), ry = rankStatus(y.status);
      if (rx !== ry) return rx - ry;
      return String(x.pane_id).localeCompare(String(y.pane_id));
    });
    const primary = list[0];
    let aggStatus = primary.status;
    for (const item of list) {
      if (rankStatus(item.status) < rankStatus(aggStatus)) aggStatus = item.status;
    }
    const nonShellCount = list.filter((x) => x.agent !== "shell").length;
    groups.push({ primary, tabs: list, aggStatus, nonShellCount });
  }
  groups.sort((a, b) => {
    const ra = rankStatus(a.aggStatus), rb = rankStatus(b.aggStatus);
    if (ra !== rb) return ra - rb;
    if (a.primary.node_name !== b.primary.node_name) return a.primary.node_name.localeCompare(b.primary.node_name);
    if ((a.primary.workspace_num || 999) !== (b.primary.workspace_num || 999)) return (a.primary.workspace_num || 999) - (b.primary.workspace_num || 999);
    return agentDisplayName(a.primary).localeCompare(agentDisplayName(b.primary));
  });
  return groups;
}

function renderAgents() {
  const nodes = state.fleet.filter((n) => n.online && (n.hello.has_herdr || n.hello.has_tmux)).map((n) => n.hello.node_name);
  let rawAgents = state.fleet.flatMap((n) => (n.online && n.agents ? n.agents : []));
  const allGroups = groupWorkspaces(rawAgents);
  let groups = state.agentFilterNode === "all"
    ? allGroups
    : allGroups.filter((g) => g.primary.node_name === state.agentFilterNode);
  if (state.hideShell) {
    const filtered = groups.filter((g) => g.nonShellCount > 0);
    if (filtered.length > 0 || groups.some((g) => g.nonShellCount > 0)) {
      groups = filtered;
    }
  }

  return `
    <div class="toolbar">
      <button class="chip ${state.agentFilterNode === "all" ? "active" : ""}" data-af="all">${t("all")} (${allGroups.length})</button>
      ${nodes.map((nd) => `<button class="chip ${state.agentFilterNode === nd ? "active" : ""}" data-af="${esc(nd)}">${esc(nd)}</button>`).join("")}
      <button class="chip ${state.hideShell ? "active" : ""}" id="toggle-hide-shell">${t("hideShell")}</button>
      ${nodes.length ? `<button class="btn btn-sm btn-primary" id="open-new-agent" style="margin-left:auto">${t("newSession")}</button>` : ""}
    </div>
    ${groups.length === 0 ? `<div class="card muted">${t("noAgents")}</div>` : `
    <div class="grid">
      ${groups.map((g) => {
        const a = g.primary;
        const cls = g.aggStatus === "working" ? "pill-green" : g.aggStatus === "blocked" ? "pill-amber" : "";
        const name = agentDisplayName(a);
        const sub = agentSubtitle(a);
        const tabCount = g.tabs.length;
        const watched = g.tabs.some((tb) => isWatched(tb.node_name, tb.pane_id));
        return `<div class="card agent-card" data-open-agent="${esc(a.node_name)}|${esc(a.pane_id)}">
          <div style="display:flex;justify-content:space-between;align-items:center;gap:6px">
            <div style="display:flex;gap:6px;align-items:center;flex-wrap:wrap">
              <span class="pill pill-blue">${esc(a.node_name)}</span>
              <span class="pill pill-purple">${esc(a.agent)}</span>
              ${tabCount > 1 ? `<span class="pill">${tabCount} ${t("tabsSuffix")}</span>` : ""}
            </div>
            <div style="display:flex;align-items:center;gap:6px;flex-shrink:0">
              <button type="button" class="btn btn-sm watch-btn ${watched ? "watching" : ""}" data-watch-agent="${esc(a.node_name)}|${esc(a.pane_id)}" title="${esc(watched ? t("watchOnTitle") : t("watchOffTitle"))}">${watched ? SVG_BELL_ON : SVG_BELL}</button>
              <span class="pill ${cls}">${esc(g.aggStatus)}</span>
            </div>
          </div>
          <div class="agent-title">${a.workspace_num ? `<span class="muted">#${a.workspace_num}</span> ` : ""}${esc(name)}</div>
          ${sub ? `<div class="muted" style="font-size:11.5px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">${esc(sub)}</div>` : ""}
          <div class="meta-line">${esc(a.pane_id)} · ${esc(a.cwd || "")}</div>
        </div>`;
      }).join("")}
    </div>`}
  `;
}

function renderMemory() {
  const onlineNodes = state.fleet.filter((n) => n.online).map((n) => n.hello.node_name);
  if (state.memScope === "local" && !state.memLocalNode && onlineNodes.length) {
    state.memLocalNode = onlineNodes[0];
  }
  return `
    <div class="notice">${t("memNotice")}</div>
    <div class="toolbar">
      <button class="chip ${state.memScope === "shared" ? "active" : ""}" data-ms="shared">${t("scopeShared")}</button>
      <button class="chip ${state.memScope === "project" ? "active" : ""}" data-ms="project">${t("scopeProject")}</button>
      <button class="chip ${state.memScope === "local" ? "active" : ""}" data-ms="local">${t("scopeLocal")}</button>
      ${state.memScope === "local" ? `
        <select id="mem-local-node">
          ${onlineNodes.map((n) => `<option value="${esc(n)}" ${n === state.memLocalNode ? "selected" : ""}>${t("nodePrefix")}${esc(n)}</option>`).join("")}
        </select>` : ""}
      <input id="mem-search" placeholder="${esc(t("searchMem"))}" value="${esc(state.memQuery)}" style="flex:1;min-width:140px" />
      <button class="btn" id="mem-reload">${t("query")}</button>
    </div>

    ${state.memScope === "project" ? `
      <div class="card" style="margin-bottom:12px">
        <div style="font-weight:700;margin-bottom:6px">${t("aclTitle")}</div>
        <div class="muted" style="margin-bottom:8px">${t("aclDesc")}</div>
        <div style="display:flex;gap:6px;flex-wrap:wrap;margin-bottom:8px">
          ${state.acls.map((a) => `<span class="pill pill-purple">${esc(a.project)} → ${esc((a.allowed_nodes || []).join(", "))}</span>`).join("") || `<span class="muted">${t("aclEmpty")}</span>`}
        </div>
        <form id="acl-form" style="display:flex;gap:8px;flex-wrap:wrap">
          <input id="acl-proj" placeholder="${esc(t("aclProjPh"))}" required />
          <input id="acl-nodes" placeholder="${esc(t("aclNodesPh"))}" style="flex:1;min-width:180px" required />
          <button type="submit" class="btn btn-primary">${t("saveAcl")}</button>
        </form>
      </div>` : ""}

    <div class="card mem-editor">
      <div style="display:flex;justify-content:space-between;align-items:center;gap:8px">
        <div style="font-weight:700">${state.editingMem ? `${t("editingRev")} ${esc(state.editingMem.id)} (rev #${state.editingMem.base_revision || 1})` : `${t("memEditorTitle")} (${t("scopeLabel")}${esc(state.memScope)}${state.memScope === "local" ? " · " + esc(state.memLocalNode) : ""})`}</div>
        ${state.editingMem ? `<button class="btn btn-sm" id="mem-cancel-edit">${t("cancelEdit")}</button>` : ""}
      </div>
      <div style="display:flex;gap:8px;flex-wrap:wrap">
        <input id="mem-title" placeholder="${esc(t("titlePh"))}" value="${esc(state.editingMem?.title || "")}" style="flex:1;min-width:160px" />
        ${state.memScope === "project" ? `<input id="mem-project" placeholder="${esc(t("aclProjPh"))}" value="${esc(state.editingMem?.project || "")}" />` : ""}
      </div>
      <textarea id="mem-content" rows="3" placeholder="${esc(t("contentPh"))}">${esc(state.editingMem?.content || "")}</textarea>
      <div><button class="btn btn-primary" id="mem-save">${t("saveMem")}</button></div>
    </div>

    <div class="grid">
      ${state.memories.length === 0 ? `<div class="card muted">${t("noMemories")}</div>` : state.memories.map((d) => `
        <div class="card">
          <div class="card-head">
            <div>
              <div style="font-weight:700">${esc(d.title)}</div>
              <div class="meta-line">${esc(d.scope)}${d.project ? "/" + esc(d.project) : ""} · ${esc(d.id)}${d.revision ? ` · rev #${d.revision}` : ""} · ${new Date(d.updated_at).toLocaleString()}</div>
            </div>
            <div style="display:flex;gap:6px;flex-shrink:0">
              <button class="btn btn-sm" data-edit-mem="${esc(d.scope)}|${esc(d.project || "")}|${esc(d.id)}">${t("edit")}</button>
              <button class="btn btn-sm btn-red" data-del-mem="${esc(d.scope)}|${esc(d.project || "")}|${esc(d.id)}|${esc(d.node_name || state.memLocalNode)}">${t("del")}</button>
            </div>
          </div>
          <div class="mem-body">${esc(d.content)}</div>
        </div>
      `).join("")}
    </div>
  `;
}

function buildTalkOptionsHTML() {
  const agents = sortAgents(state.fleet.flatMap((n) => (n.online && n.agents ? n.agents : [])));
  return `<option value="">${esc(t("selectTarget"))}</option>` + agents.map((a) => {
    const label = agentDisplayName(a);
    return `<option value="${esc(a.node_name)}|${esc(a.pane_id)}">[${esc(a.node_name)}] ${esc(label)} · ${esc(a.agent)} (${esc(a.status)})</option>`;
  }).join("");
}

function renderTalkFeedHTML() {
  const pending = state.talks.filter((x) => x.status === "pending_approval");
  let list = state.talks;
  if (state.talkFilter === "pending") list = state.talks.filter((x) => x.status === "pending_approval");
  else if (state.talkFilter === "failed") list = state.talks.filter((x) => x.status === "failed" || x.status === "denied");

  return `
    ${pending.length ? `
      <div class="card" style="border-color:rgba(251,191,36,0.5);margin-bottom:12px">
        <div style="font-weight:700;color:var(--amber);margin-bottom:8px">${t("pendingTitle")} (${pending.length})</div>
        ${pending.map((m) => `
          <div style="padding:8px 0;border-top:1px solid var(--border)">
            <div class="meta-line">${esc(m.from_node)}/${esc(m.from_agent)} → <strong>${esc(m.to_node)}/${esc(m.to_agent)}</strong> (hop ${m.hops}/${m.max_hops})</div>
            <div style="margin:6px 0">${esc(m.content)}</div>
            <div style="display:flex;gap:8px">
              <button class="btn btn-green" data-talk-act="approve|${esc(m.id)}">${t("approve")}</button>
              <button class="btn btn-red" data-talk-act="deny|${esc(m.id)}">${t("deny")}</button>
            </div>
          </div>
        `).join("")}
      </div>` : ""}
    <div class="toolbar" style="margin-bottom:10px">
      <button class="chip ${state.talkFilter === "all" ? "active" : ""}" data-tf="all">${t("talkFilterAll")} (${state.talks.length})</button>
      <button class="chip ${state.talkFilter === "pending" ? "active" : ""}" data-tf="pending">${t("talkFilterPending")} (${pending.length})</button>
      <button class="chip ${state.talkFilter === "failed" ? "active" : ""}" data-tf="failed">${t("talkFilterFailed")} (${state.talks.filter((x) => x.status === "failed" || x.status === "denied").length})</button>
    </div>
    ${list.length === 0 ? `<div class="card muted">${t("noTalks")}</div>` :
      list.map((m) => {
        const sc = m.status === "done" ? "pill-green" : m.status === "pending_approval" ? "pill-amber" : m.status === "failed" || m.status === "denied" ? "pill-red" : "pill-blue";
        return `<div class="card talk-card">
          <div class="card-head">
            <div>
              <strong>${esc(m.from_node)}/${esc(m.from_agent)}</strong> → <strong>${esc(m.to_node)}/${esc(m.to_agent)}</strong>
              <div class="meta-line">room:${esc(m.room)} · hop ${m.hops}/${m.max_hops} · ${new Date(m.created_at).toLocaleString()}</div>
            </div>
            <div style="display:flex;align-items:center;gap:6px;flex-shrink:0">
              <button class="btn btn-sm" data-open-agent="${esc(m.to_node)}|${esc(m.to_agent)}">${t("openTerm")}</button>
              <span class="pill ${sc}">${esc(m.status)}</span>
            </div>
          </div>
          <div>${esc(m.content)}</div>
          ${m.reply ? `<div class="talk-reply">${esc(formatTalkReply(m.reply, m.to_agent))}</div>` : ""}
        </div>`;
      }).join("")}
  `;
}

function renderTalk() {
  const nodesText = state.approvalNodes.join(", ") || t("none");
  return `
    <div class="card" style="margin-bottom:12px">
      <div style="font-weight:700;margin-bottom:8px">${t("talkTitle")}</div>
      <div class="muted" style="margin-bottom:8px">${esc(t("talkDesc").replace("{nodes}", nodesText))}</div>
      <form id="talk-form" style="display:flex;flex-direction:column;gap:8px">
        <select id="talk-target" required>${buildTalkOptionsHTML()}</select>
        <textarea id="talk-content" rows="2" placeholder="${esc(t("talkPh"))}" required></textarea>
        <div><button type="submit" class="btn btn-primary">${t("talkSend")}</button></div>
      </form>
    </div>
    <div id="talk-feed">${renderTalkFeedHTML()}</div>
  `;
}

function render() {
  updateBadges();
  const el = $("#main-view");
  if (state.tab === "fleet") el.innerHTML = renderFleet();
  else if (state.tab === "agents") el.innerHTML = renderAgents();
  else if (state.tab === "memory") el.innerHTML = renderMemory();
  else if (state.tab === "talk") el.innerHTML = renderTalk();
  bindEvents();
}

function bindTalkFeedActions() {
  document.querySelectorAll("[data-talk-act]").forEach((btn) => {
    btn.onclick = async () => {
      const [act, id] = btn.dataset.talkAct.split("|");
      await api(`/api/talk/${encodeURIComponent(id)}/${act}`, { method: "POST" });
      await loadTalks();
    };
  });
  document.querySelectorAll("[data-tf]").forEach((btn) => {
    btn.onclick = () => {
      state.talkFilter = btn.dataset.tf;
      const feed = $("#talk-feed");
      if (feed) {
        feed.innerHTML = renderTalkFeedHTML();
        bindTalkFeedActions();
      }
    };
  });
  document.querySelectorAll("#talk-feed [data-open-agent]").forEach((btn) => {
    btn.onclick = () => {
      const [node, pane] = btn.dataset.openAgent.split("|");
      openAgentModal(node, pane);
    };
  });
}

function bindEvents() {
  document.querySelectorAll("[data-hist]").forEach((btn) => {
    btn.onclick = async () => {
      const name = btn.dataset.hist;
      state.expandedHistory[name] = !state.expandedHistory[name];
      if (state.expandedHistory[name]) {
        const h = state.historyHours[name] || 6;
        const res = await api(`/api/nodes/${encodeURIComponent(name)}/history?hours=${h}`);
        state.history[name] = res.points || [];
      }
      render();
    };
  });

  document.querySelectorAll("[data-hist-range]").forEach((btn) => {
    btn.onclick = async () => {
      const [name, hStr] = btn.dataset.histRange.split("|");
      const h = Number(hStr) || 6;
      state.historyHours[name] = h;
      const res = await api(`/api/nodes/${encodeURIComponent(name)}/history?hours=${h}`);
      state.history[name] = res.points || [];
      render();
    };
  });

  document.querySelectorAll("[data-files]").forEach((btn) => {
    btn.onclick = () => openNodeFilesModal(btn.dataset.files);
  });

  document.querySelectorAll("[data-procs]").forEach((btn) => {
    btn.onclick = async () => {
      const name = btn.dataset.procs;
      state.expandedProcs[name] = !state.expandedProcs[name];
      render();
      if (state.expandedProcs[name]) {
        try {
          state.procs[name] = await api(`/api/nodes/${encodeURIComponent(name)}/procs`);
        } catch {
          state.procs[name] = { top_cpu: [], top_mem: [] };
        }
        render();
      }
    };
  });

  document.querySelectorAll("[data-af]").forEach((btn) => {
    btn.onclick = () => {
      state.agentFilterNode = btn.dataset.af;
      syncURL(true);
      render();
    };
  });

  const hideShellBtn = $("#toggle-hide-shell");
  if (hideShellBtn) hideShellBtn.onclick = () => {
    state.hideShell = !state.hideShell;
    localStorage.setItem("topos_hide_shell", state.hideShell ? "1" : "0");
    render();
  };

  const openNewBtn = $("#open-new-agent");
  if (openNewBtn) openNewBtn.onclick = () => {
    const sel = $("#new-ag-node");
    const onlineNodes = state.fleet.filter((n) => n.online && (n.hello.has_herdr || n.hello.has_tmux));
    if (sel) {
      sel.innerHTML = onlineNodes.map((n) => `<option value="${esc(n.hello.node_name)}">${esc(n.hello.node_name)} (${esc(n.hello.os)})</option>`).join("");
      if (state.agentFilterNode !== "all") sel.value = state.agentFilterNode;
    }
    showModal($("#new-agent-modal"));
  };

  document.querySelectorAll("[data-watch-agent]").forEach((btn) => {
    btn.onclick = (e) => {
      e.stopPropagation();
      const [node, pane] = btn.dataset.watchAgent.split("|");
      toggleAgentWatch(node, pane);
    };
  });

  document.querySelectorAll("[data-open-agent]").forEach((card) => {
    card.onclick = () => {
      const [node, pane] = card.dataset.openAgent.split("|");
      openAgentModal(node, pane);
    };
  });

  document.querySelectorAll("[data-ms]").forEach((btn) => {
    btn.onclick = () => {
      state.memScope = btn.dataset.ms;
      state.editingMem = null;
      syncURL(true);
      loadMemories();
    };
  });

  const locSel = $("#mem-local-node");
  if (locSel) locSel.onchange = () => { state.memLocalNode = locSel.value; state.editingMem = null; loadMemories(); };

  const mSearch = $("#mem-search");
  if (mSearch) mSearch.onkeydown = (e) => {
    if (e.key === "Enter") { e.preventDefault(); state.memQuery = mSearch.value; loadMemories(); }
  };

  const mReload = $("#mem-reload");
  if (mReload) mReload.onclick = () => { state.memQuery = $("#mem-search").value; loadMemories(); };

  const mCancelEdit = $("#mem-cancel-edit");
  if (mCancelEdit) mCancelEdit.onclick = () => { state.editingMem = null; render(); };

  document.querySelectorAll("[data-edit-mem]").forEach((btn) => {
    btn.onclick = () => {
      const [scope, project, id] = btn.dataset.editMem.split("|");
      const doc = state.memories.find((x) => x.scope === scope && (x.project || "") === project && x.id === id);
      if (!doc) return;
      state.editingMem = { id: doc.id, base_revision: doc.revision || 1, title: doc.title, project: doc.project || "", content: doc.content };
      render();
      $("#mem-content")?.focus();
    };
  });

  const mSave = $("#mem-save");
  if (mSave) mSave.onclick = async () => {
    const title = $("#mem-title").value.trim();
    const content = $("#mem-content").value.trim();
    if (!title || !content) return alert(t("emptyAlert"));
    const doc = { scope: state.memScope, title, content };
    if (state.editingMem) {
      doc.id = state.editingMem.id;
      doc.base_revision = state.editingMem.base_revision;
    }
    if (state.memScope === "project") {
      doc.project = ($("#mem-project")?.value || "").trim();
      if (!doc.project) return alert(t("projReqAlert"));
    }
    if (state.memScope === "local") doc.node_name = state.memLocalNode;
    try {
      await api("/api/memories", { method: "PUT", body: JSON.stringify(doc) });
      state.editingMem = null;
      await loadMemories();
    } catch (e) {
      if (String(e.message || "").includes("revision conflict")) {
        alert(t("conflictAlert"));
        state.editingMem = null;
        await loadMemories();
      } else {
        alert(e.message);
      }
    }
  };

  document.querySelectorAll("[data-del-mem]").forEach((btn) => {
    btn.onclick = async () => {
      const [scope, project, id, node] = btn.dataset.delMem.split("|");
      if (!confirm(`${t("confirmDel")}${scope}/${id}?`)) return;
      const q = new URLSearchParams({ scope, project, id, node });
      await api(`/api/memories?${q.toString()}`, { method: "DELETE" });
      await loadMemories();
    };
  });

  const aclForm = $("#acl-form");
  if (aclForm) aclForm.onsubmit = async (e) => {
    e.preventDefault();
    const project = $("#acl-proj").value.trim();
    const allowed_nodes = $("#acl-nodes").value.split(",").map((s) => s.trim()).filter(Boolean);
    await api("/api/project-acls", { method: "PUT", body: JSON.stringify({ project, allowed_nodes }) });
    await loadMemories();
  };

  const talkForm = $("#talk-form");
  if (talkForm) talkForm.onsubmit = async (e) => {
    e.preventDefault();
    const val = $("#talk-target").value;
    if (!val) return;
    const [to_node, to_agent] = val.split("|");
    const content = $("#talk-content").value.trim();
    await api("/api/talk/send", {
      method: "POST",
      body: JSON.stringify({ from_node: "user", from_agent: "web", to_node, to_agent, content, wait: false, skip_gate: true }),
    });
    $("#talk-content").value = "";
    await loadTalks();
  };

  bindTalkFeedActions();
}

// Full ANSI (16-color, 256-color, 24-bit RGB, bold/dim) -> safe HTML renderer for snapshot mode
const ANSI_16 = [
  "#1e2433", "#f87171", "#34d399", "#fbbf24", "#60a5fa", "#c084fc", "#22d3ee", "#d6deeb",
  "#64748b", "#fca5a5", "#6ee7b7", "#fde68a", "#93c5fd", "#d8b4fe", "#67e8f9", "#f8fafc",
];
function ansi256Color(n) {
  if (n < 16) return ANSI_16[n] || "#d6deeb";
  if (n >= 232) {
    const v = 8 + (n - 232) * 10;
    return `rgb(${v},${v},${v})`;
  }
  const c = n - 16;
  const r = Math.floor(c / 36), g = Math.floor((c % 36) / 6), b = c % 6;
  const map = [0, 95, 135, 175, 215, 255];
  return `rgb(${map[r]},${map[g]},${map[b]})`;
}
function ansiToHtml(raw) {
  const cleaned = String(raw || "")
    .replace(/\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)/g, "")
    .replace(/\x1b\[[0-9;?]*[A-Za-ln-z]/g, "")
    .replace(/\r\n/g, "\n")
    .replace(/\r/g, "");
  const parts = cleaned.split(/(\x1b\[[0-9;:]*m)/g);
  let fg = null, bg = null, bold = false, dim = false, italic = false, underline = false;
  let out = "";
  for (const part of parts) {
    if (part.startsWith("\x1b[") && part.endsWith("m")) {
      const codes = part.slice(2, -1).replace(/:/g, ";").split(";").map((x) => (x === "" ? 0 : Number(x)));
      for (let i = 0; i < codes.length; i++) {
        const c = codes[i];
        if (c === 0) { fg = null; bg = null; bold = false; dim = false; italic = false; underline = false; }
        else if (c === 1) bold = true;
        else if (c === 2) dim = true;
        else if (c === 3) italic = true;
        else if (c === 4) underline = true;
        else if (c === 22) { bold = false; dim = false; }
        else if (c === 23) italic = false;
        else if (c === 24) underline = false;
        else if (c >= 30 && c <= 37) fg = ANSI_16[c - 30];
        else if (c >= 90 && c <= 97) fg = ANSI_16[c - 90 + 8];
        else if (c === 39) fg = null;
        else if (c >= 40 && c <= 47) bg = ANSI_16[c - 40];
        else if (c >= 100 && c <= 107) bg = ANSI_16[c - 100 + 8];
        else if (c === 49) bg = null;
        else if (c === 38 && codes[i + 1] === 5 && codes[i + 2] !== undefined) { fg = ansi256Color(codes[i + 2]); i += 2; }
        else if (c === 48 && codes[i + 1] === 5 && codes[i + 2] !== undefined) { bg = ansi256Color(codes[i + 2]); i += 2; }
        else if (c === 38 && codes[i + 1] === 2 && codes[i + 4] !== undefined) { fg = `rgb(${codes[i + 2]},${codes[i + 3]},${codes[i + 4]})`; i += 4; }
        else if (c === 48 && codes[i + 1] === 2 && codes[i + 4] !== undefined) { bg = `rgb(${codes[i + 2]},${codes[i + 3]},${codes[i + 4]})`; i += 4; }
      }
      continue;
    }
    if (!part) continue;
    const styles = [];
    if (fg) styles.push(`color:${fg}`);
    if (bg) styles.push(`background:${bg}`);
    if (bold) styles.push("font-weight:700");
    if (dim) styles.push("opacity:0.65");
    if (italic) styles.push("font-style:italic");
    if (underline) styles.push("text-decoration:underline");
    out += styles.length ? `<span style="${styles.join(";")}">${esc(part)}</span>` : esc(part);
  }
  return out;
}

function teardownPTY() {
  clearTimeout(state.ptyRetryTimer);
  state.ptyRetryTimer = null;
  if (state.termCleanup) { try { state.termCleanup(); } catch {} state.termCleanup = null; }
  if (state.resizeObserver) { state.resizeObserver.disconnect(); state.resizeObserver = null; }
  if (state.termWS) {
    state.termWS._intentional = true;
    try { state.termWS.close(); } catch {}
    state.termWS = null;
  }
  if (state.xterm) { try { state.xterm.dispose(); } catch {} state.xterm = null; }
  state.fitAddon = null;
  const host = $("#m-xterm");
  if (host) host.innerHTML = "";
}

function schedulePTYReconnect(node, pane) {
  if (!state.activeAgent || state.agentMode !== "pty") return;
  if (state.activeAgent.node !== node || state.activeAgent.pane !== pane) return;
  if (state.ptyRetries >= 5) {
    setUploadStatus("");
    setAgentMode("snap", t("ptyErr"));
    return;
  }
  state.ptyRetries += 1;
  const delay = Math.min(4000, 800 * state.ptyRetries);
  setUploadStatus(t("ptyReconnecting"), false);
  clearTimeout(state.ptyRetryTimer);
  state.ptyRetryTimer = setTimeout(() => {
    if (state.activeAgent && state.agentMode === "pty" && state.activeAgent.node === node && state.activeAgent.pane === pane) {
      startPTY(node, pane, true);
    }
  }, delay);
}

function sendPTYWheel(dir, ticks = 1, col = 10, row = 10) {
  const term = state.xterm;
  const ws = state.termWS;
  if (!term) return;
  const count = Math.max(1, Math.min(80, Math.round(ticks)));
  const isAlt = term.buffer?.active?.type === "alternate";
  if (isAlt && ws && ws.readyState === WebSocket.OPEN) {
    const code = dir < 0 ? 64 : 65; // SGR 64=wheel up, 65=wheel down
    const c = Math.max(1, Math.min(term.cols || 80, col));
    const r = Math.max(1, Math.min(term.rows || 24, row));
    const seq = `\x1b[<${code};${c};${r}M`.repeat(count);
    ws.send(JSON.stringify({ type: "in", data: seq }));
  } else {
    term.scrollLines(dir < 0 ? -count * 3 : count * 3);
  }
}

function stopSnapPoll() {
  clearInterval(state.agentPollTimer);
  state.agentPollTimer = null;
}

function setAgentMode(mode, note = "") {
  state.agentMode = mode;
  $("#m-mode-pty").classList.toggle("btn-primary", mode === "pty");
  $("#m-mode-snap").classList.toggle("btn-primary", mode === "snap");
  if ($("#m-mode-art")) $("#m-mode-art").classList.toggle("btn-primary", mode === "art");
  $("#m-pty-wrap").classList.toggle("hidden", mode !== "pty");
  $("#m-snap-wrap").classList.toggle("hidden", mode !== "snap");
  if ($("#m-art-wrap")) $("#m-art-wrap").classList.toggle("hidden", mode !== "art");
  if ($("#m-quick-keys")) $("#m-quick-keys").classList.toggle("hidden", mode === "art");
  if ($("#m-prompt-form")) $("#m-prompt-form").classList.toggle("hidden", mode === "art");
  if (mode === "art" && $("#m-upload-status")) $("#m-upload-status").classList.add("hidden");
  $("#m-snap-note").textContent = note;

  if (!state.activeAgent) return;
  if (mode === "pty") {
    stopSnapPoll();
    // Reuse live PTY if still open in background (e.g. returning from Artifacts tab)
    if (state.termWS && state.termWS.readyState === WebSocket.OPEN && state.xterm) {
      requestAnimationFrame(() => {
        try {
          state.fitAddon?.fit();
          state.termWS.send(JSON.stringify({ type: "resize", cols: state.xterm.cols, rows: state.xterm.rows }));
        } catch {}
      });
    } else {
      startPTY(state.activeAgent.node, state.activeAgent.pane);
    }
  } else if (mode === "snap") {
    teardownPTY();
    startSnapPoll(state.activeAgent.node, state.activeAgent.pane);
  } else if (mode === "art") {
    stopSnapPoll();
    const ag = state.fleet.flatMap((n) => n.agents || []).find((a) => a.node_name === state.activeAgent.node && a.pane_id === state.activeAgent.pane);
    openArtifactsInto($("#m-art-wrap"), {
      node: state.activeAgent.node,
      dir: ag?.cwd || "",
      workspaceDir: ag?.cwd || "",
      mode: "recent",
      filter: "artifacts",
    });
  }
}

let fontsLoadedPromise = null;
function ensureTerminalFonts() {
  if (fontsLoadedPromise) return fontsLoadedPromise;
  if (!window.FontFace || !document.fonts) {
    fontsLoadedPromise = Promise.resolve();
    return fontsLoadedPromise;
  }
  const defs = [
    ["Symbols Nerd Font Mono", 'url("/vendor/SymbolsNerdFontMono-Regular.ttf")'],
    ["Topos Symbols 1", 'url("/vendor/NotoSansSymbols-Regular.ttf")'],
    ["Topos Symbols 2", 'url("/vendor/NotoSansSymbols2-Regular.ttf")'],
  ];
  fontsLoadedPromise = Promise.allSettled(
    defs.map(async ([name, src]) => {
      const f = new FontFace(name, src);
      const loaded = await f.load();
      document.fonts.add(loaded);
    })
  );
  return fontsLoadedPromise;
}

async function startPTY(node, pane, isRetry = false) {
  teardownPTY();
  if (!isRetry) state.ptyRetries = 0;
  if (!window.Terminal || !window.FitAddon) {
    setAgentMode("snap", t("xtermFail"));
    return;
  }
  await Promise.race([
    ensureTerminalFonts(),
    new Promise((r) => setTimeout(r, 3500)),
  ]);
  const isMobile = window.innerWidth < 640;
  const term = new window.Terminal({
    fontSize: isMobile ? 11.5 : 13,
    fontFamily: '"SF Mono", Menlo, Monaco, Consolas, "Symbols Nerd Font Mono", "Topos Symbols 1", "Topos Symbols 2", "Apple Symbols", "Segoe UI Symbol", "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", "Apple Color Emoji", monospace',
    customGlyphs: true,
    cursorBlink: true,
    scrollback: 2000,
    theme: {
      background: "#07090e",
      foreground: "#d6deeb",
      cursor: "#60a5fa",
      selectionBackground: "rgba(96,165,250,0.3)",
    },
  });
  const fit = new window.FitAddon.FitAddon();
  term.loadAddon(fit);
  const host = $("#m-xterm");
  term.open(host);
  state.xterm = term;
  state.fitAddon = fit;

  requestAnimationFrame(() => {
    try { fit.fit(); } catch {}
    const cols = Math.max(40, term.cols || 100);
    const rows = Math.max(12, term.rows || 28);
    const proto = location.protocol === "https:" ? "wss:" : "ws:";
    const wsUrl = `${proto}//${location.host}/ws/term?node=${encodeURIComponent(node)}&target=${encodeURIComponent(pane)}&cols=${cols}&rows=${rows}`;
    const ws = new WebSocket(wsUrl);
    state.termWS = ws;

    term.onData((data) => {
      if (ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({ type: "in", data }));
      }
    });

    // Forward Ctrl+Enter (CSI-u) and Alt+M cleanly from physical keyboards in browser
    term.attachCustomKeyEventHandler((ev) => {
      if (ev.type !== "keydown") return true;
      if (ws.readyState !== WebSocket.OPEN) return true;
      if (ev.ctrlKey && !ev.altKey && !ev.metaKey && ev.key === "Enter") {
        ev.preventDefault();
        ws.send(JSON.stringify({ type: "in", data: "\x1b[13;5u" }));
        return false;
      }
      if (ev.altKey && !ev.ctrlKey && !ev.metaKey && (ev.key === "m" || ev.key === "M")) {
        ev.preventDefault();
        ws.send(JSON.stringify({ type: "in", data: "\x1bm" }));
        return false;
      }
      return true;
    });

    ws.onopen = () => {
      state.ptyRetries = 0;
      if ($("#m-upload-status")?.textContent === t("ptyReconnecting")) setUploadStatus("");
      term.focus();
      ws.send(JSON.stringify({ type: "resize", cols: term.cols, rows: term.rows }));
    };

    ws.onmessage = (ev) => {
      try {
        const msg = JSON.parse(ev.data);
        if (msg.type === "out" && msg.data) {
          const bin = atob(msg.data);
          const bytes = new Uint8Array(bin.length);
          for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
          term.write(bytes);
        } else if (msg.type === "closed") {
          ws._intentional = true;
          if (state.activeAgent && state.agentMode === "pty") {
            const reason = String(msg.reason || "");
            // Reconnect automatically on transient detach; fall back to snapshot only if unsupported (e.g. Windows)
            if (/windows|conpty|not available|unsupported/i.test(reason)) {
              setAgentMode("snap", reason || t("ptyClosed"));
            } else {
              schedulePTYReconnect(node, pane);
            }
          }
        }
      } catch {}
    };

    ws.onerror = () => {
      // Let onclose drive auto-reconnect cleanly
    };

    ws.onclose = () => {
      if (ws._intentional) return;
      if (state.activeAgent && state.agentMode === "pty") {
        schedulePTYReconnect(node, pane);
      }
    };

    state.resizeObserver = new ResizeObserver(() => {
      if (!state.fitAddon || !state.xterm) return;
      try {
        state.fitAddon.fit();
        if (ws.readyState === WebSocket.OPEN) {
          ws.send(JSON.stringify({ type: "resize", cols: state.xterm.cols, rows: state.xterm.rows }));
        }
      } catch {}
    });
    state.resizeObserver.observe(host);

    // Smooth wheel & mobile touch-swipe scrolling for alternate-screen TUI apps (e.g. herdr agent attach)
    let wheelAcc = 0;
    const onWheel = (e) => {
      if (!state.xterm || state.xterm.buffer?.active?.type !== "alternate") return;
      e.preventDefault();
      e.stopPropagation();
      const px = e.deltaMode === 1 ? e.deltaY * 24 : e.deltaMode === 2 ? e.deltaY * 240 : e.deltaY;
      wheelAcc += px;
      const step = 28;
      if (Math.abs(wheelAcc) >= step) {
        const ticks = Math.min(6, Math.trunc(Math.abs(wheelAcc) / step));
        const dir = wheelAcc < 0 ? -1 : 1;
        wheelAcc -= Math.sign(wheelAcc) * ticks * step;
        const midC = Math.max(2, Math.floor((state.xterm.cols || 80) / 2));
        const midR = Math.max(2, Math.floor((state.xterm.rows || 24) / 2));
        sendPTYWheel(dir, ticks, midC, midR);
      }
    };

    let touchY = null;
    let touchAcc = 0;
    const onTouchStart = (e) => {
      if (e.touches.length === 1) {
        touchY = e.touches[0].clientY;
        touchAcc = 0;
      } else {
        touchY = null;
      }
    };
    const onTouchMove = (e) => {
      if (touchY === null || e.touches.length !== 1) return;
      e.preventDefault();
      const y = e.touches[0].clientY;
      const dy = y - touchY; // finger down (dy > 0) = natural scroll UP into history
      touchY = y;
      touchAcc += dy;
      const step = 22;
      if (Math.abs(touchAcc) >= step) {
        const ticks = Math.min(5, Math.trunc(Math.abs(touchAcc) / step));
        const dir = touchAcc > 0 ? -1 : 1;
        touchAcc -= Math.sign(touchAcc) * ticks * step;
        const midC = Math.max(2, Math.floor((state.xterm?.cols || 80) / 2));
        const midR = Math.max(2, Math.floor((state.xterm?.rows || 24) / 2));
        sendPTYWheel(dir, ticks, midC, midR);
      }
    };
    const onTouchEnd = () => { touchY = null; touchAcc = 0; };

    host.addEventListener("wheel", onWheel, { capture: true, passive: false });
    host.addEventListener("touchstart", onTouchStart, { passive: true });
    host.addEventListener("touchmove", onTouchMove, { passive: false });
    host.addEventListener("touchend", onTouchEnd, { passive: true });
    host.addEventListener("touchcancel", onTouchEnd, { passive: true });
    state.termCleanup = () => {
      host.removeEventListener("wheel", onWheel, { capture: true });
      host.removeEventListener("touchstart", onTouchStart);
      host.removeEventListener("touchmove", onTouchMove);
      host.removeEventListener("touchend", onTouchEnd);
      host.removeEventListener("touchcancel", onTouchEnd);
    };
  });
}

function startSnapPoll(node, pane) {
  stopSnapPoll();
  state.snapFirstLoad = true;
  let lastRaw = null;
  let inFlight = false;
  const nodeObj = state.fleet.find((n) => n.hello.node_name === node);
  const pollMs = nodeObj?.hello?.os === "windows" ? 700 : 1800;

  const poll = async () => {
    if (!state.activeAgent || state.agentMode !== "snap" || inFlight) return;
    inFlight = true;
    try {
      const lines = state.snapSource === "visible" ? 120 : 400;
      const res = await api(`/api/agents/${encodeURIComponent(node)}/read`, {
        method: "POST",
        body: JSON.stringify({ target: pane, lines, source: state.snapSource, format: "ansi" }),
      });
      const raw = res.output || t("noOutput");
      if (raw !== lastRaw) {
        lastRaw = raw;
        const el = $("#m-term-out");
        const atBottom = state.snapFirstLoad || (el.scrollHeight - el.scrollTop - el.clientHeight < 60);
        const prevTop = el.scrollTop;
        el.innerHTML = ansiToHtml(raw);
        if (atBottom) el.scrollTop = el.scrollHeight;
        else el.scrollTop = prevTop;
      }
      state.snapFirstLoad = false;
    } catch (e) {
      $("#m-term-out").textContent = t("readErr") + e.message;
    } finally {
      inFlight = false;
    }
  };
  poll();
  state.agentPollTimer = setInterval(poll, pollMs);
}

function renderModalTabBar() {
  const bar = $("#m-tab-bar");
  if (!bar || !state.activeAgent) return;
  const { node, pane } = state.activeAgent;
  const nodeObj = state.fleet.find((n) => n.hello.node_name === node);
  const all = nodeObj?.agents || [];
  const cur = all.find((a) => a.pane_id === pane);
  if (!cur || !cur.workspace_id) {
    bar.classList.add("hidden");
    bar.innerHTML = "";
    return;
  }
  const siblings = all
    .filter((a) => a.workspace_id === cur.workspace_id)
    .sort((a, b) => {
      const ta = Number(a.tab_label) || 999;
      const tb = Number(b.tab_label) || 999;
      if (ta !== tb) return ta - tb;
      return String(a.pane_id).localeCompare(String(b.pane_id));
    });
  if (siblings.length < 2) {
    bar.classList.add("hidden");
    bar.innerHTML = "";
    return;
  }
  bar.innerHTML = siblings.map((s, idx) => {
    const lbl = s.tab_label ? `Tab ${s.tab_label}` : `Tab ${idx + 1}`;
    const dotCls = s.status === "working" ? "working" : s.status === "blocked" ? "blocked" : "";
    const active = s.pane_id === pane ? "active" : "";
    return `<button type="button" class="modal-tab-btn ${active}" data-switch-pane="${esc(s.pane_id)}"><span class="tab-dot ${dotCls}"></span><span>${esc(lbl)} · ${esc(s.agent)}</span></button>`;
  }).join("");
  bar.classList.remove("hidden");
  bar.querySelectorAll("[data-switch-pane]").forEach((btn) => {
    btn.onclick = () => {
      const targetPane = btn.dataset.switchPane;
      if (!targetPane || targetPane === state.activeAgent?.pane) return;
      openAgentModal(node, targetPane, { skipHistory: true });
      syncURL(true);
    };
  });
}

async function openAgentModal(node, pane, opts = {}) {
  const ag = state.fleet.flatMap((n) => n.agents || []).find((a) => a.node_name === node && a.pane_id === pane);
  state.activeAgent = { node, pane };
  $("#m-agent-title").textContent = ag ? `${agentDisplayName(ag)} · ${ag.agent}` : `${node}/${pane}`;
  $("#m-agent-sub").textContent = `${node} · ${pane} · ${ag?.status || ""} · ${ag?.cwd || ""}`;
  showModal($("#agent-modal"));
  renderModalTabBar();
  syncModalWatchBtn();
  syncVisualViewport();
  if (!opts.skipHistory) syncURL(false);

  // Live PTY works across macOS, Linux, and Windows (via herdr terminal session control), with Snapshot fallback
  setAgentMode(opts.initialMode || "pty", "");
}

function closeAgentModal(opts = {}) {
  state.activeAgent = null;
  stopSnapPoll();
  teardownPTY();
  const bar = $("#m-tab-bar");
  if (bar) { bar.classList.add("hidden"); bar.innerHTML = ""; }
  const art = $("#m-art-wrap");
  if (art) { art.classList.add("hidden"); art.innerHTML = ""; }
  if ($("#m-quick-keys")) $("#m-quick-keys").classList.remove("hidden");
  if ($("#m-prompt-form")) $("#m-prompt-form").classList.remove("hidden");
  const up = $("#m-upload-status");
  if (up) { up.classList.add("hidden"); up.textContent = ""; }
  hideModal($("#agent-modal"));
  if (!opts.skipHistory) syncURL(true);
}

function setUploadStatus(text, isErr = false) {
  const el = $("#m-upload-status");
  if (!el) return;
  if (!text) {
    el.classList.add("hidden");
    el.textContent = "";
    return;
  }
  el.textContent = text;
  el.classList.toggle("err", isErr);
  el.classList.remove("hidden");
}

async function uploadImageFiles(files) {
  const list = Array.from(files || []).filter(Boolean);
  if (!state.activeAgent || list.length === 0) return;

  const btn = $("#m-img-btn");
  if (btn) { btn.disabled = true; btn.innerHTML = SVG_SPIN; }

  let uploadedCount = 0;
  let totalBytes = 0;
  let lastPath = "";
  let lastErr = "";

  try {
    for (let i = 0; i < list.length; i++) {
      const file = list[i];
      if (file.size > 15 * 1024 * 1024) {
        lastErr = `${file.name || "image"}: ${t("uploadTooLarge")}`;
        continue;
      }
      const prefix = list.length > 1 ? `(${i + 1}/${list.length}) ` : "";
      setUploadStatus(prefix + t("uploadingImg"), false);

      const dataUrl = await new Promise((resolve, reject) => {
        const reader = new FileReader();
        reader.onload = () => resolve(String(reader.result || ""));
        reader.onerror = () => reject(new Error("file read failed"));
        reader.readAsDataURL(file);
      });
      const res = await api(`/api/agents/${encodeURIComponent(state.activeAgent.node)}/upload`, {
        method: "POST",
        body: JSON.stringify({
          filename: file.name || `image-${i + 1}.png`,
          data_b64: dataUrl,
        }),
      });
      const remotePath = res.path || "";
      if (remotePath) {
        const formatted = /\s/.test(remotePath) ? `"${remotePath}"` : remotePath;
        const inp = $("#m-prompt-input");
        if (inp) {
          const cur = inp.value.trim();
          inp.value = cur ? `${cur} ${formatted} ` : `${formatted} `;
        }
        uploadedCount++;
        totalBytes += (res.size || file.size || 0);
        lastPath = remotePath;
      }
    }

    const inp = $("#m-prompt-input");
    if (inp && uploadedCount > 0) {
      autoGrowPrompt();
      inp.focus();
      keepCaretVisible(inp);
    }

    const kb = Math.max(1, Math.round(totalBytes / 1024));
    if (uploadedCount > 1) {
      setUploadStatus(`${t("uploadMultiOk").replace("{n}", String(uploadedCount))} (${kb} KB)${lastErr ? " · " + lastErr : ""}`, !!lastErr);
    } else if (uploadedCount === 1) {
      setUploadStatus(`${t("uploadOk")}${lastPath} (${kb} KB)`, false);
    } else if (lastErr) {
      setUploadStatus(t("uploadErr") + lastErr, true);
    }
  } catch (e) {
    setUploadStatus(t("uploadErr") + e.message, true);
  } finally {
    if (btn) { btn.disabled = false; btn.innerHTML = SVG_IMG; }
  }
}

$("#m-img-btn").onclick = () => $("#m-img-file")?.click();
$("#m-img-file").onchange = async (e) => {
  const files = Array.from(e.target.files || []);
  e.target.value = "";
  if (files.length) await uploadImageFiles(files);
};
$("#m-prompt-input").addEventListener("paste", async (e) => {
  const items = e.clipboardData?.items;
  if (!items) return;
  const imgFiles = [];
  for (const item of items) {
    if (item.type && item.type.startsWith("image/")) {
      const f = item.getAsFile();
      if (f) imgFiles.push(f);
    }
  }
  if (imgFiles.length) {
    e.preventDefault();
    await uploadImageFiles(imgFiles);
  }
});

// Keep Agent modal pinned cleanly above the mobile virtual keyboard and re-fit xterm.js
let vvBaselineHeight = window.innerHeight;
function syncVisualViewport() {
  const vv = window.visualViewport;
  const h = vv ? vv.height : window.innerHeight;
  const top = vv ? vv.offsetTop : 0;
  if (h > vvBaselineHeight) vvBaselineHeight = h;
  const kbOpen = window.innerWidth < 720 && (vvBaselineHeight - h > 120);

  document.documentElement.style.setProperty("--vvh", `${Math.round(h)}px`);
  document.documentElement.style.setProperty("--vv-top", `${Math.round(top)}px`);
  const modal = $("#agent-modal");
  if (modal) modal.classList.toggle("kb-open", kbOpen);

  if (state.activeAgent && state.agentMode === "pty" && state.fitAddon && state.xterm) {
    requestAnimationFrame(() => {
      try {
        state.fitAddon.fit();
        if (state.termWS && state.termWS.readyState === WebSocket.OPEN) {
          state.termWS.send(JSON.stringify({ type: "resize", cols: state.xterm.cols, rows: state.xterm.rows }));
        }
      } catch {}
    });
  } else if (state.activeAgent && state.agentMode === "snap") {
    const out = $("#m-term-out");
    if (out) out.scrollTop = out.scrollHeight;
  }
}
if (window.visualViewport) {
  window.visualViewport.addEventListener("resize", syncVisualViewport);
  window.visualViewport.addEventListener("scroll", syncVisualViewport);
}
window.addEventListener("resize", syncVisualViewport);
syncVisualViewport();

$("#m-close").onclick = closeAgentModal;
$("#m-mode-pty").onclick = () => setAgentMode("pty");
$("#m-mode-snap").onclick = () => setAgentMode("snap");
if ($("#m-mode-art")) $("#m-mode-art").onclick = () => setAgentMode("art");
if ($("#m-watch-btn")) $("#m-watch-btn").onclick = () => {
  if (state.activeAgent) toggleAgentWatch(state.activeAgent.node, state.activeAgent.pane);
};
$("#m-refresh").onclick = () => state.activeAgent && startSnapPoll(state.activeAgent.node, state.activeAgent.pane);
$("#m-src-visible").onclick = () => {
  state.snapSource = "visible";
  $("#m-src-visible").classList.add("active");
  $("#m-src-recent").classList.remove("active");
  if (state.activeAgent && state.agentMode === "snap") startSnapPoll(state.activeAgent.node, state.activeAgent.pane);
};
$("#m-src-recent").onclick = () => {
  state.snapSource = "recent-unwrapped";
  $("#m-src-recent").classList.add("active");
  $("#m-src-visible").classList.remove("active");
  if (state.activeAgent && state.agentMode === "snap") startSnapPoll(state.activeAgent.node, state.activeAgent.pane);
};

document.querySelectorAll("#m-quick-keys button").forEach((btn) => {
  btn.onclick = async () => {
    if (!state.activeAgent) return;
    if (btn.dataset.scroll) {
      const mode = btn.dataset.scroll;
      if (mode === "bottom") {
        if (state.agentMode === "pty") {
          const midC = Math.max(2, Math.floor((state.xterm?.cols || 80) / 2));
          const midR = Math.max(2, Math.floor((state.xterm?.rows || 24) / 2));
          if (state.xterm?.buffer?.active?.type === "alternate") {
            sendPTYWheel(1, 60, midC, midR);
          } else if (state.xterm) {
            state.xterm.scrollToBottom();
          }
          if (state.xterm) state.xterm.focus();
        } else {
          const el = $("#m-term-out");
          if (el) el.scrollTop = el.scrollHeight;
        }
        return;
      }
      const dir = mode === "up" ? -1 : 1;
      if (state.agentMode === "pty") {
        const midC = Math.max(2, Math.floor((state.xterm?.cols || 80) / 2));
        const midR = Math.max(2, Math.floor((state.xterm?.rows || 24) / 2));
        sendPTYWheel(dir, 8, midC, midR);
      } else {
        const el = $("#m-term-out");
        if (el) el.scrollTop += dir * Math.max(160, Math.floor(el.clientHeight * 0.75));
      }
      return;
    }
    if (state.agentMode === "pty" && state.termWS && state.termWS.readyState === WebSocket.OPEN) {
      const seq = btn.dataset.seq
        .replace(/\\r/g, "\r")
        .replace(/\\t/g, "\t")
        .replace(/\\u001b/g, "\x1b")
        .replace(/\\u0003/g, "\x03");
      state.termWS.send(JSON.stringify({ type: "in", data: seq }));
      if (state.xterm) state.xterm.focus();
      return;
    }
    await api(`/api/agents/${encodeURIComponent(state.activeAgent.node)}/keys`, {
      method: "POST",
      body: JSON.stringify({ target: state.activeAgent.pane, keys: [btn.dataset.key] }),
    });
  };
});

const promptInputEl = $("#m-prompt-input");
function autoGrowPrompt() {
  if (!promptInputEl) return;
  const maxH = 132;
  const prevH = promptInputEl.getBoundingClientRect().height || 38;
  promptInputEl.style.transition = "none";
  promptInputEl.style.height = "38px";
  const measured = promptInputEl.scrollHeight;
  const nextH = Math.max(38, Math.min(maxH, measured));
  promptInputEl.style.overflowY = measured > maxH ? "auto" : "hidden";
  if (Math.abs(nextH - prevH) < 1) {
    promptInputEl.style.height = `${nextH}px`;
    promptInputEl.style.transition = "";
    return;
  }
  promptInputEl.style.height = `${prevH}px`;
  void promptInputEl.offsetHeight;
  promptInputEl.style.transition = "";
  promptInputEl.style.height = `${nextH}px`;
}

function keepCaretVisible(el) {
  if (!el) return;
  const pos = el.selectionStart ?? el.value.length;
  const before = el.value.slice(0, pos);
  const lineIndex = (before.match(/\n/g) || []).length;
  const lh = parseFloat(getComputedStyle(el).lineHeight) || 20;
  const caretY = lineIndex * lh + 8;
  if (caretY < el.scrollTop) {
    el.scrollTop = Math.max(0, caretY - lh);
  } else if (caretY + lh > el.scrollTop + el.clientHeight) {
    el.scrollTop = caretY + lh - el.clientHeight + 8;
  }
  // Ensure xterm.js re-fits smoothly if textarea height changed while keyboard is open
  if (state.activeAgent && state.agentMode === "pty" && state.fitAddon && state.xterm) {
    requestAnimationFrame(() => {
      try { state.fitAddon.fit(); } catch {}
    });
  }
}

if (promptInputEl) {
  promptInputEl.addEventListener("input", () => {
    autoGrowPrompt();
    keepCaretVisible(promptInputEl);
  });
  promptInputEl.addEventListener("keyup", () => keepCaretVisible(promptInputEl));
  promptInputEl.addEventListener("click", () => keepCaretVisible(promptInputEl));
  promptInputEl.addEventListener("focus", () => {
    autoGrowPrompt();
    setTimeout(() => {
      syncVisualViewport();
      keepCaretVisible(promptInputEl);
    }, 120);
  });
  promptInputEl.addEventListener("keydown", (e) => {
    // On desktop pointer devices: Enter submits, Shift+Enter inserts newline.
    // On touch/mobile devices: Enter inserts newline naturally; tap Send to submit.
    const isDesktop = window.matchMedia && window.matchMedia("(pointer: fine)").matches;
    if (isDesktop && e.key === "Enter" && !e.shiftKey && !e.isComposing) {
      e.preventDefault();
      $("#m-prompt-form")?.requestSubmit();
    }
  });
}

$("#m-prompt-form").onsubmit = async (e) => {
  e.preventDefault();
  if (!state.activeAgent) return;
  const inp = $("#m-prompt-input");
  const text = inp.value;
  inp.value = "";
  autoGrowPrompt();
  setUploadStatus("");

  // If the input box is empty (user typed directly inside xterm.js), tapping Send submits Enter!
  if (!text.trim()) {
    if (state.agentMode === "pty") {
      if (state.termWS && state.termWS.readyState === WebSocket.OPEN) {
        state.termWS.send(JSON.stringify({ type: "in", data: "\r" }));
        if (state.xterm) state.xterm.focus();
        return;
      }
      const { node, pane } = state.activeAgent;
      await api(`/api/agents/${encodeURIComponent(node)}/keys`, {
        method: "POST",
        body: JSON.stringify({ target: pane, keys: ["enter"] }),
      });
      startPTY(node, pane);
      return;
    }
    await api(`/api/agents/${encodeURIComponent(state.activeAgent.node)}/keys`, {
      method: "POST",
      body: JSON.stringify({ target: state.activeAgent.pane, keys: ["enter"] }),
    });
    return;
  }

  if (state.agentMode === "pty") {
    if (state.termWS && state.termWS.readyState === WebSocket.OPEN) {
      // Use Bracketed Paste for multi-line prompts so agents receive the entire block as one prompt
      if (text.includes("\n")) {
        const ws = state.termWS;
        ws.send(JSON.stringify({ type: "in", data: `\x1b[200~${text}\x1b[201~` }));
        setTimeout(() => {
          if (ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify({ type: "in", data: "\r" }));
        }, 45);
      } else {
        state.termWS.send(JSON.stringify({ type: "in", data: text + "\r" }));
      }
      if (state.xterm) state.xterm.focus();
      return;
    }
    // WS dropped (e.g. after mobile photo picker): deliver via HTTP immediately AND restore Live PTY
    const { node, pane } = state.activeAgent;
    await api(`/api/agents/${encodeURIComponent(node)}/prompt`, {
      method: "POST",
      body: JSON.stringify({ target: pane, text, raw: true }),
    });
    startPTY(node, pane);
    return;
  }
  await api(`/api/agents/${encodeURIComponent(state.activeAgent.node)}/prompt`, {
    method: "POST",
    body: JSON.stringify({ target: state.activeAgent.pane, text, raw: true }),
  });
};

// Automatically restore Live PTY when returning from mobile photo picker or background tab
document.addEventListener("visibilitychange", () => {
  if (document.visibilityState !== "visible") return;
  if (!state.activeAgent || state.agentMode !== "pty") return;
  if (!state.termWS || state.termWS.readyState === WebSocket.CLOSED || state.termWS.readyState === WebSocket.CLOSING) {
    startPTY(state.activeAgent.node, state.activeAgent.pane);
  }
});

$("#auth-form").onsubmit = async (e) => {
  e.preventDefault();
  try {
    await api("/api/auth/login", { method: "POST", body: JSON.stringify({ token: $("#auth-token").value }) });
    hideModal($("#auth-modal"));
    bootstrap();
  } catch {
    alert(t("invalidTok"));
  }
};

$("#lang-toggle").onclick = () => {
  state.lang = state.lang === "en" ? "zh" : "en";
  localStorage.setItem("topos_lang", state.lang);
  applyStaticLang();
  render();
};

const VALID_TABS = new Set(["fleet", "agents", "memory", "talk"]);

function buildRouteURL() {
  const path = `/${VALID_TABS.has(state.tab) ? state.tab : "fleet"}`;
  const params = new URLSearchParams();
  if (state.tab === "agents" && state.agentFilterNode && state.agentFilterNode !== "all") {
    params.set("filter", state.agentFilterNode);
  }
  if (state.tab === "memory" && state.memScope && state.memScope !== "shared") {
    params.set("scope", state.memScope);
  }
  if (state.activeAgent) {
    params.set("open", `${state.activeAgent.node}|${state.activeAgent.pane}`);
  }
  const qs = params.toString();
  return qs ? `${path}?${qs}` : path;
}

function syncURL(replace = false) {
  if (!window.history) return;
  const next = buildRouteURL();
  const cur = location.pathname + location.search;
  if (next === cur) return;
  try {
    if (replace) history.replaceState({ tab: state.tab }, "", next);
    else history.pushState({ tab: state.tab }, "", next);
  } catch {}
}

function parseURLRoute() {
  const rawPath = (location.pathname || "/").replace(/^\/+|\/+$/g, "").split("/")[0].toLowerCase();
  const hashPath = (location.hash || "").replace(/^#\/?/, "").split("?")[0].toLowerCase();
  const tab = VALID_TABS.has(rawPath) ? rawPath : VALID_TABS.has(hashPath) ? hashPath : "fleet";
  const params = new URLSearchParams(location.search);
  const filter = params.get("filter") || "all";
  const scopeRaw = params.get("scope") || "";
  const scope = ["shared", "project", "local"].includes(scopeRaw) ? scopeRaw : "shared";
  const openRaw = params.get("open") || "";
  const viewRaw = params.get("view") || "";
  let openAgent = null;
  if (openRaw.includes("|")) {
    const idx = openRaw.indexOf("|");
    const node = openRaw.slice(0, idx);
    const pane = openRaw.slice(idx + 1);
    if (node && pane) openAgent = { node, pane, view: viewRaw };
  } else if (openRaw.includes("/")) {
    const idx = openRaw.indexOf("/");
    const node = openRaw.slice(0, idx);
    const pane = openRaw.slice(idx + 1);
    if (node && pane) openAgent = { node, pane, view: viewRaw };
  }
  return { tab, filter, scope, openAgent };
}

const TAB_ORDER = ["fleet", "agents", "memory", "talk"];
function setActiveNavTab(tab) {
  document.querySelectorAll(".nav-btn").forEach((b) => {
    b.classList.toggle("active", b.dataset.tab === tab);
  });
  const pill = $("#nav-pill-bg");
  const idx = TAB_ORDER.indexOf(tab);
  if (pill && idx >= 0) {
    pill.style.transform = `translate3d(${idx * 100}%, 0, 0)`;
  }
}

function navigateTab(tab, opts = {}) {
  if (!VALID_TABS.has(tab)) tab = "fleet";
  const changed = state.tab !== tab;
  state.tab = tab;
  setActiveNavTab(tab);
  if (!opts.skipHistory) syncURL(!!opts.replace);
  if (changed) {
    const mv = $("#main-view");
    if (mv) {
      mv.classList.remove("view-anim");
      void mv.offsetWidth;
      mv.classList.add("view-anim");
    }
  }
  if (tab === "memory") loadMemories();
  else if (tab === "talk") loadTalks();
  else render();
}

document.querySelectorAll(".nav-btn").forEach((btn) => {
  btn.onclick = () => navigateTab(btn.dataset.tab);
});

window.addEventListener("popstate", () => {
  const r = parseURLRoute();
  state.agentFilterNode = r.filter;
  state.memScope = r.scope;
  state.editingMem = null;
  navigateTab(r.tab, { skipHistory: true });
  if (r.openAgent) {
    if (!state.activeAgent || state.activeAgent.node !== r.openAgent.node || state.activeAgent.pane !== r.openAgent.pane) {
      openAgentModal(r.openAgent.node, r.openAgent.pane, { skipHistory: true });
    }
  } else if (state.activeAgent) {
    closeAgentModal({ skipHistory: true });
  }
});

async function loadFleet() {
  const res = await api("/api/fleet");
  state.fleet = res.nodes || [];
  state.approvalNodes = res.approval_nodes || [];
  if (Array.isArray(res.watches)) syncWatchesFromList(res.watches);
  updateBadges();
  if (state.activeAgent) renderModalTabBar();
  if (state.tab === "fleet" || state.tab === "agents") {
    if (!isFormFocused()) render();
  } else if (state.tab === "talk") {
    const sel = $("#talk-target");
    if (sel && !isFormFocused()) {
      const cur = sel.value;
      sel.innerHTML = buildTalkOptionsHTML();
      if (cur) sel.value = cur;
    }
  }
}

async function loadMemories() {
  const q = new URLSearchParams({ scope: state.memScope, q: state.memQuery });
  if (state.memScope === "local" && state.memLocalNode) q.set("node", state.memLocalNode);
  try {
    const [mRes, aRes] = await Promise.all([
      api(`/api/memories?${q.toString()}`),
      state.memScope === "project" ? api("/api/project-acls") : Promise.resolve({ acls: state.acls }),
    ]);
    state.memories = mRes.docs || [];
    state.acls = aRes.acls || [];
  } catch {
    state.memories = [];
  }
  if (state.tab === "memory") render();
}

async function loadTalks() {
  const res = await api("/api/talk");
  state.talks = res.messages || [];
  updateBadges();
  if (state.tab === "talk") {
    const feed = $("#talk-feed");
    if (feed) {
      feed.innerHTML = renderTalkFeedHTML();
      bindTalkFeedActions();
    } else {
      render();
    }
  }
}

function connectSSE() {
  const es = new EventSource("/api/events");
  es.onopen = () => { state.sseConnected = true; $("#conn-state").textContent = t("connected"); };
  es.onerror = () => { state.sseConnected = false; $("#conn-state").textContent = t("reconnecting"); };
  es.addEventListener("update", (ev) => {
    if (ev.data === "fleet") loadFleet().catch(() => {});
    else if (ev.data === "talk") loadTalks().catch(() => {});
    else if (ev.data === "memory" && state.tab === "memory") loadMemories().catch(() => {});
  });
  es.addEventListener("notify", (ev) => {
    try { showWatchToast(JSON.parse(ev.data)); } catch {}
  });
}

$("#new-ag-close").onclick = () => hideModal($("#new-agent-modal"));
$("#new-ag-form").onsubmit = async (e) => {
  e.preventDefault();
  const node = $("#new-ag-node").value;
  if (!node) return;
  const btn = $("#new-ag-submit");
  if (btn) { btn.disabled = true; btn.textContent = t("creatingSession"); }
  try {
    const res = await api(`/api/agents/${encodeURIComponent(node)}/create`, {
      method: "POST",
      body: JSON.stringify({
        agent: $("#new-ag-kind").value,
        label: $("#new-ag-label").value.trim(),
        cwd: $("#new-ag-cwd").value.trim(),
      }),
    });
    $("#new-ag-label").value = "";
    $("#new-ag-cwd").value = "";
    hideModal($("#new-agent-modal"));
    await loadFleet();
    if (res.pane_id) {
      openAgentModal(node, res.pane_id);
    }
  } catch (err) {
    alert(err.message);
  } finally {
    if (btn) { btn.disabled = false; btn.textContent = t("newAgSubmit"); }
  }
};

// --- Artifacts Browser & Full-Screen Preview Lightbox ---
const ART_ICONS = {
  dir: `<svg viewBox="0 0 24 24"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/></svg>`,
  video: `<svg viewBox="0 0 24 24"><polygon points="6 4 20 12 6 20 6 4" fill="currentColor" stroke="none"/></svg>`,
  audio: `<svg viewBox="0 0 24 24"><path d="M9 18V5l12-2v13"/><circle cx="6" cy="18" r="3"/><circle cx="18" cy="16" r="3"/></svg>`,
  markdown: `<svg viewBox="0 0 24 24"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="8" y1="13" x2="16" y2="13"/><line x1="8" y1="17" x2="13" y2="17"/></svg>`,
  html: `<svg viewBox="0 0 24 24"><polyline points="16 18 22 12 16 6"/><polyline points="8 6 2 12 8 18"/></svg>`,
  pdf: `<svg viewBox="0 0 24 24"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="9" y1="15" x2="15" y2="15"/></svg>`,
  text: `<svg viewBox="0 0 24 24"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="16" y1="13" x2="8" y2="13"/><line x1="16" y1="17" x2="8" y2="17"/></svg>`,
  other: `<svg viewBox="0 0 24 24"><path d="M13 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V9z"/><polyline points="13 2 13 9 20 9"/></svg>`,
};

function fmtBytes(n) {
  const b = Number(n || 0);
  if (b < 1024) return `${b} B`;
  if (b < 1024 * 1024) return `${(b / 1024).toFixed(1)} KB`;
  if (b < 1024 * 1024 * 1024) return `${(b / (1024 * 1024)).toFixed(1)} MB`;
  return `${(b / (1024 * 1024 * 1024)).toFixed(2)} GB`;
}

function fmtRelTime(unixSec) {
  if (!unixSec) return "";
  const diff = Math.max(0, Math.floor(Date.now() / 1000 - unixSec));
  if (diff < 60) return state.lang === "zh" ? "刚刚" : "now";
  if (diff < 3600) return `${Math.floor(diff / 60)}m`;
  if (diff < 86400) return `${Math.floor(diff / 3600)}h`;
  return `${Math.floor(diff / 86400)}d`;
}

function nodeFileURL(node, filePath, download = false) {
  const qs = new URLSearchParams({ path: filePath });
  if (download) qs.set("download", "1");
  return `/api/nodes/${encodeURIComponent(node)}/file?${qs.toString()}`;
}

function renderMarkdownSafe(md) {
  const blocks = [];
  const placeholder = (html) => {
    blocks.push(html);
    return `\u0000BLOCK${blocks.length - 1}\u0000`;
  };
  let src = String(md || "").replace(/\r\n/g, "\n");
  src = src.replace(/```([a-zA-Z0-9_-]*)\n([\s\S]*?)```/g, (_, lang, code) =>
    placeholder(`<pre><code>${esc(code)}</code></pre>`)
  );
  const inlineFmt = (line) =>
    esc(line)
      .replace(/`([^`]+)`/g, "<code>$1</code>")
      .replace(/\*\*([^*]+)\*\*/g, "<strong>$1</strong>")
      .replace(/\*([^*]+)\*/g, "<em>$1</em>")
      .replace(/\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/g, '<a href="$2" target="_blank" rel="noopener">$1</a>');

  const lines = src.split("\n");
  let out = "";
  let inList = false;
  const closeList = () => { if (inList) { out += "</ul>"; inList = false; } };
  for (const rawLine of lines) {
    const line = rawLine.trimEnd();
    const bm = line.match(/^\u0000BLOCK(\d+)\u0000$/);
    if (bm) { closeList(); out += blocks[Number(bm[1])]; continue; }
    if (!line.trim()) { closeList(); continue; }
    const hm = line.match(/^(#{1,3})\s+(.*)$/);
    if (hm) { closeList(); const lv = hm[1].length; out += `<h${lv}>${inlineFmt(hm[2])}</h${lv}>`; continue; }
    const bq = line.match(/^>\s?(.*)$/);
    if (bq) { closeList(); out += `<blockquote>${inlineFmt(bq[1])}</blockquote>`; continue; }
    const lm = line.match(/^\s*(?:[-*+]|\d+\.)\s+(.*)$/);
    if (lm) {
      if (!inList) { out += "<ul>"; inList = true; }
      out += `<li>${inlineFmt(lm[1])}</li>`;
      continue;
    }
    closeList();
    out += `<p>${inlineFmt(line)}</p>`;
  }
  closeList();
  return out;
}

const previewState = {
  node: "",
  entries: [],
  idx: 0,
  mdRaw: false,
  touchStartX: null,
};

function stopPreviewMedia() {
  const stage = $("#pv-stage");
  if (!stage) return;
  stage.querySelectorAll("video, audio").forEach((m) => {
    try { m.pause(); m.removeAttribute("src"); m.load(); } catch {}
  });
}

function closeArtifactPreview() {
  stopPreviewMedia();
  hideModal($("#preview-modal"));
  const stage = $("#pv-stage");
  if (stage) setTimeout(() => { if ($("#preview-modal")?.classList.contains("hidden")) stage.innerHTML = ""; }, 420);
}

async function renderPreviewStage() {
  const stage = $("#pv-stage");
  const entry = previewState.entries[previewState.idx];
  if (!stage || !entry) return;
  stopPreviewMedia();

  const url = nodeFileURL(previewState.node, entry.path, false);
  const dlUrl = nodeFileURL(previewState.node, entry.path, true);
  $("#pv-title").textContent = entry.name;
  $("#pv-sub").textContent = `${previewState.node} · ${fmtBytes(entry.size)} · ${entry.rel_path || entry.path}`;
  const dlBtn = $("#pv-download");
  if (dlBtn) {
    dlBtn.href = dlUrl;
    dlBtn.download = entry.name;
    dlBtn.textContent = t("artDownload");
  }
  const cpBtn = $("#pv-copy-path");
  if (cpBtn) cpBtn.textContent = t("artCopyPath");

  const nav = $("#pv-nav");
  if (previewState.entries.length > 1) {
    nav.classList.remove("hidden");
    $("#pv-counter").textContent = `${previewState.idx + 1} / ${previewState.entries.length}`;
    $("#pv-prev").disabled = previewState.idx <= 0;
    $("#pv-next").disabled = previewState.idx >= previewState.entries.length - 1;
  } else {
    nav.classList.add("hidden");
  }

  if (entry.kind === "image") {
    stage.innerHTML = `<img class="pv-img" src="${esc(url)}" alt="${esc(entry.name)}" />`;
    const img = stage.querySelector(".pv-img");
    if (img) img.onclick = () => img.classList.toggle("zoomed");
    return;
  }

  if (entry.kind === "video") {
    stage.innerHTML = `<video class="pv-video" controls playsinline autoplay preload="metadata" src="${esc(url)}"></video>`;
    return;
  }

  if (entry.kind === "audio") {
    stage.innerHTML = `
      <div class="pv-audio-card">
        <div class="art-ico-tile audio">${ART_ICONS.audio}</div>
        <div style="font-weight:700;text-align:center;overflow-wrap:anywhere">${esc(entry.name)}</div>
        <div class="muted" style="font-family:var(--mono);font-size:11.5px">${fmtBytes(entry.size)}</div>
        <audio controls autoplay src="${esc(url)}"></audio>
      </div>`;
    return;
  }

  if (entry.kind === "html") {
    stage.innerHTML = `<iframe class="pv-iframe" sandbox="allow-scripts" src="${esc(url)}"></iframe>`;
    return;
  }

  if (entry.kind === "pdf") {
    stage.innerHTML = `
      <div class="pv-doc-wrap">
        <div class="pv-doc-bar">
          <span class="muted" style="font-family:var(--mono);font-size:11.5px">PDF · ${fmtBytes(entry.size)}</span>
          <a class="btn btn-sm btn-primary" href="${esc(url)}" target="_blank" rel="noopener">${t("artOpenNew")}</a>
        </div>
        <iframe class="pv-iframe" src="${esc(url)}"></iframe>
      </div>`;
    return;
  }

  if (entry.kind === "markdown" || entry.kind === "text") {
    if (entry.size > 1536 * 1024) {
      stage.innerHTML = `<div class="pv-audio-card"><div class="art-ico-tile">${ART_ICONS.text}</div><div class="muted" style="text-align:center">${t("artTooLargeText")}</div><a class="btn btn-primary" href="${esc(dlUrl)}" download="${esc(entry.name)}">${t("artDownload")}</a></div>`;
      return;
    }
    stage.innerHTML = `<div class="muted">${t("artLoading")}</div>`;
    try {
      const resp = await fetch(url, { credentials: "same-origin" });
      if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
      let text = await resp.text();
      if (entry.kind === "markdown") {
        const drawMd = () => {
          stage.innerHTML = `
            <div class="pv-doc-wrap">
              <div class="pv-doc-bar">
                <span class="muted" style="font-family:var(--mono);font-size:11.5px">Markdown · ${fmtBytes(entry.size)}</span>
                <div style="display:flex;gap:6px">
                  <button type="button" class="btn btn-sm ${!previewState.mdRaw ? "btn-primary" : ""}" id="pv-md-rend">${t("artRendered")}</button>
                  <button type="button" class="btn btn-sm ${previewState.mdRaw ? "btn-primary" : ""}" id="pv-md-raw">${t("artRaw")}</button>
                </div>
              </div>
              ${previewState.mdRaw ? `<pre class="pv-code">${esc(text)}</pre>` : `<div class="pv-md">${renderMarkdownSafe(text)}</div>`}
            </div>`;
          const rBtn = $("#pv-md-rend");
          const rawBtn = $("#pv-md-raw");
          if (rBtn) rBtn.onclick = () => { previewState.mdRaw = false; drawMd(); };
          if (rawBtn) rawBtn.onclick = () => { previewState.mdRaw = true; drawMd(); };
        };
        drawMd();
      } else {
        if (/\.json$/i.test(entry.name)) {
          try { text = JSON.stringify(JSON.parse(text), null, 2); } catch {}
        }
        stage.innerHTML = `
          <div class="pv-doc-wrap">
            <div class="pv-doc-bar">
              <span class="muted" style="font-family:var(--mono);font-size:11.5px">${esc(entry.name)} · ${fmtBytes(entry.size)}</span>
            </div>
            <pre class="pv-code">${esc(text)}</pre>
          </div>`;
      }
    } catch (e) {
      stage.innerHTML = `<div class="muted">${esc(e.message)}</div>`;
    }
    return;
  }

  stage.innerHTML = `
    <div class="pv-audio-card">
      <div class="art-ico-tile">${ART_ICONS.other}</div>
      <div style="font-weight:700;text-align:center;overflow-wrap:anywhere">${esc(entry.name)}</div>
      <div class="muted" style="font-size:12px;text-align:center">${t("artUnsupported")}</div>
      <a class="btn btn-primary" href="${esc(dlUrl)}" download="${esc(entry.name)}">${t("artDownload")} (${fmtBytes(entry.size)})</a>
    </div>`;
}

function openArtifactPreview(node, entries, idx) {
  previewState.node = node;
  previewState.entries = entries;
  previewState.idx = Math.max(0, Math.min(entries.length - 1, idx));
  previewState.mdRaw = false;
  showModal($("#preview-modal"));
  renderPreviewStage();
}

$("#pv-close").onclick = closeArtifactPreview;
$("#pv-prev").onclick = () => {
  if (previewState.idx > 0) { previewState.idx--; renderPreviewStage(); }
};
$("#pv-next").onclick = () => {
  if (previewState.idx < previewState.entries.length - 1) { previewState.idx++; renderPreviewStage(); }
};
$("#pv-copy-path").onclick = async () => {
  const entry = previewState.entries[previewState.idx];
  if (!entry) return;
  try {
    await navigator.clipboard.writeText(entry.path);
    $("#pv-copy-path").textContent = t("artCopied");
    setTimeout(() => { if ($("#pv-copy-path")) $("#pv-copy-path").textContent = t("artCopyPath"); }, 1400);
  } catch {}
};

// Swipe left/right on preview stage to flip media like iOS Photos
const pvStageEl = $("#pv-stage");
if (pvStageEl) {
  pvStageEl.addEventListener("touchstart", (e) => {
    if (e.touches.length === 1) previewState.touchStartX = e.touches[0].clientX;
  }, { passive: true });
  pvStageEl.addEventListener("touchend", (e) => {
    if (previewState.touchStartX === null || e.changedTouches.length !== 1) return;
    const dx = e.changedTouches[0].clientX - previewState.touchStartX;
    previewState.touchStartX = null;
    const curImg = pvStageEl.querySelector(".pv-img.zoomed");
    if (curImg) return;
    if (dx < -60 && previewState.idx < previewState.entries.length - 1) {
      previewState.idx++;
      renderPreviewStage();
    } else if (dx > 60 && previewState.idx > 0) {
      previewState.idx--;
      renderPreviewStage();
    }
  }, { passive: true });
}

document.addEventListener("keydown", (e) => {
  const pv = $("#preview-modal");
  if (!pv || pv.classList.contains("hidden")) return;
  if (e.key === "Escape") { e.preventDefault(); closeArtifactPreview(); }
  else if (e.key === "ArrowLeft" && previewState.idx > 0) { previewState.idx--; renderPreviewStage(); }
  else if (e.key === "ArrowRight" && previewState.idx < previewState.entries.length - 1) { previewState.idx++; renderPreviewStage(); }
});

function openArtifactsInto(container, opts) {
  if (!container) return;
  const ctx = {
    node: opts.node,
    dir: opts.dir || "",
    workspaceDir: opts.workspaceDir || "",
    homeDir: "",
    uploadsDir: "",
    parentDir: "",
    mode: opts.mode || "recent",
    filter: opts.filter || "artifacts",
    entries: [],
    loading: false,
    error: "",
  };

  const renderBrowser = () => {
    const previewable = ctx.entries.filter((e) => !e.is_dir);
    container.innerHTML = `
      <div class="art-toolbar">
        <button type="button" class="btn btn-sm ${ctx.mode === "recent" && ctx.filter === "media" ? "active" : ""}" data-art-mode="media">${t("artMedia")}</button>
        <button type="button" class="btn btn-sm ${ctx.mode === "recent" && ctx.filter === "artifacts" ? "active" : ""}" data-art-mode="artifacts">${t("artAll")}</button>
        <button type="button" class="btn btn-sm ${ctx.mode === "browse" ? "active" : ""}" data-art-mode="browse">${t("artBrowse")}</button>
        ${ctx.workspaceDir ? `<button type="button" class="btn btn-sm" data-art-jump="cwd">${t("artCwd")}</button>` : ""}
        ${ctx.uploadsDir ? `<button type="button" class="btn btn-sm" data-art-jump="uploads">${t("artUploads")}</button>` : ""}
        ${ctx.homeDir ? `<button type="button" class="btn btn-sm" data-art-jump="home">${t("artHome")}</button>` : ""}
        ${ctx.mode === "browse" && ctx.parentDir ? `<button type="button" class="btn btn-sm" data-art-jump="parent">↑ ..</button>` : ""}
        <button type="button" class="btn btn-sm" data-art-refresh="1" style="margin-left:auto">${t("refresh")}</button>
      </div>
      <form class="art-path-form" data-art-path-form="1">
        <input type="text" class="art-path-input" value="${esc(ctx.dir)}" placeholder="~/..." autocomplete="off" spellcheck="false" />
        <button type="submit" class="btn btn-sm">${t("artGo")}</button>
      </form>
      <div class="art-scroll">
        ${ctx.loading ? `<div class="art-empty">${t("artLoading")}</div>` : ""}
        ${!ctx.loading && ctx.error ? `<div class="art-empty" style="color:var(--red)">${esc(ctx.error)}</div>` : ""}
        ${!ctx.loading && !ctx.error && !ctx.entries.length ? `<div class="art-empty">${t("artEmpty")}</div>` : ""}
        ${!ctx.loading && !ctx.error && ctx.entries.length ? `
          <div class="art-grid">
            ${ctx.entries.map((item, i) => {
              const ext = (item.name.split(".").pop() || "").slice(0, 5);
              let thumb = "";
              if (item.is_dir) {
                thumb = `<div class="art-ico-tile dir">${ART_ICONS.dir}</div>`;
              } else if (item.kind === "image") {
                const u = nodeFileURL(ctx.node, item.path);
                thumb = `<img loading="lazy" src="${esc(u)}" alt="${esc(item.name)}" /><span class="art-kind-tag image">${esc(ext || "IMG")}</span>`;
              } else if (item.kind === "video") {
                const u = nodeFileURL(ctx.node, item.path) + "#t=0.5";
                thumb = `<video preload="metadata" muted playsinline src="${esc(u)}"></video><span class="art-play-badge">${ART_ICONS.video}</span><span class="art-kind-tag video">${esc(ext || "VID")}</span>`;
              } else {
                const ico = ART_ICONS[item.kind] || ART_ICONS.other;
                thumb = `<div class="art-ico-tile ${esc(item.kind)}">${ico}</div><span class="art-kind-tag ${esc(item.kind)}">${esc(ext || item.kind)}</span>`;
              }
              const sub = item.is_dir
                ? (fmtRelTime(item.mod_time) || "dir")
                : `${fmtBytes(item.size)} · ${fmtRelTime(item.mod_time)}${item.rel_path && item.rel_path !== item.name ? " · " + item.rel_path : ""}`;
              return `<button type="button" class="art-card" data-art-idx="${i}">
                <div class="art-thumb">${thumb}</div>
                <div class="art-meta">
                  <div class="art-name" title="${esc(item.name)}">${esc(item.name)}</div>
                  <div class="art-sub" title="${esc(item.rel_path || item.path)}">${esc(sub)}</div>
                </div>
              </button>`;
            }).join("")}
          </div>
          <div class="muted" style="text-align:center;font-size:11px;margin-top:12px">${ctx.entries.length} ${t("artItems")}</div>
        ` : ""}
      </div>
    `;

    container.querySelectorAll("[data-art-mode]").forEach((btn) => {
      btn.onclick = () => {
        const m = btn.dataset.artMode;
        if (m === "media") { ctx.mode = "recent"; ctx.filter = "media"; }
        else if (m === "artifacts") { ctx.mode = "recent"; ctx.filter = "artifacts"; }
        else { ctx.mode = "browse"; ctx.filter = "all"; }
        fetchFiles();
      };
    });
    container.querySelectorAll("[data-art-jump]").forEach((btn) => {
      btn.onclick = () => {
        const j = btn.dataset.artJump;
        if (j === "cwd" && ctx.workspaceDir) ctx.dir = ctx.workspaceDir;
        else if (j === "uploads" && ctx.uploadsDir) { ctx.dir = ctx.uploadsDir; ctx.mode = "recent"; ctx.filter = "media"; }
        else if (j === "home" && ctx.homeDir) ctx.dir = ctx.homeDir;
        else if (j === "parent" && ctx.parentDir) { ctx.dir = ctx.parentDir; ctx.mode = "browse"; ctx.filter = "all"; }
        fetchFiles();
      };
    });
    const refBtn = container.querySelector("[data-art-refresh]");
    if (refBtn) refBtn.onclick = () => fetchFiles();
    const pForm = container.querySelector("[data-art-path-form]");
    if (pForm) pForm.onsubmit = (e) => {
      e.preventDefault();
      const val = pForm.querySelector(".art-path-input")?.value.trim();
      if (val) { ctx.dir = val; fetchFiles(); }
    };
    container.querySelectorAll("[data-art-idx]").forEach((card) => {
      card.onclick = () => {
        const item = ctx.entries[Number(card.dataset.artIdx)];
        if (!item) return;
        if (item.is_dir) {
          ctx.dir = item.path;
          ctx.mode = "browse";
          ctx.filter = "all";
          fetchFiles();
          return;
        }
        const pIdx = previewable.findIndex((x) => x.path === item.path);
        openArtifactPreview(ctx.node, previewable, pIdx >= 0 ? pIdx : 0);
      };
    });
  };

  const fetchFiles = async () => {
    ctx.loading = true;
    ctx.error = "";
    renderBrowser();
    try {
      const qs = new URLSearchParams({ mode: ctx.mode, filter: ctx.filter, limit: "90" });
      if (ctx.dir) qs.set("dir", ctx.dir);
      const res = await api(`/api/nodes/${encodeURIComponent(ctx.node)}/files?${qs.toString()}`);
      ctx.dir = res.dir || ctx.dir;
      ctx.homeDir = res.home_dir || ctx.homeDir;
      ctx.uploadsDir = res.uploads_dir || ctx.uploadsDir;
      ctx.parentDir = res.parent_dir || "";
      ctx.entries = res.entries || [];
    } catch (e) {
      ctx.error = e.message || "load failed";
      ctx.entries = [];
    } finally {
      ctx.loading = false;
      renderBrowser();
    }
  };

  fetchFiles();
}

function openNodeFilesModal(node) {
  $("#f-modal-title").textContent = `${node} · ${t("modeArt")}`;
  $("#f-modal-sub").textContent = `${node} · ${t("artMedia")} & ${t("artBrowse")}`;
  showModal($("#files-modal"));
  openArtifactsInto($("#f-art-wrap"), {
    node,
    dir: "",
    mode: "recent",
    filter: "artifacts",
  });
}

$("#f-modal-close").onclick = () => hideModal($("#files-modal"));

async function bootstrap() {
  if ("serviceWorker" in navigator) {
    navigator.serviceWorker.register("/sw.js").catch(() => {});
  }
  const initial = parseURLRoute();
  state.tab = initial.tab;
  state.agentFilterNode = initial.filter;
  state.memScope = initial.scope;
  setActiveNavTab(state.tab);
  if (location.pathname === "/") syncURL(true);

  applyStaticLang();
  ensureTerminalFonts().catch(() => {});
  try {
    await Promise.all([
      loadFleet(),
      loadTalks(),
      state.tab === "memory" ? loadMemories() : Promise.resolve(),
    ]);
    if (initial.openAgent) {
      openAgentModal(initial.openAgent.node, initial.openAgent.pane, {
        skipHistory: true,
        initialMode: initial.openAgent.view === "art" ? "art" : "pty",
      });
    }
    connectSSE();
  } catch (e) {
    if (e.message !== "unauthorized") {
      $("#conn-state").textContent = t("connFailed") + e.message;
    }
  }
}

bootstrap();
