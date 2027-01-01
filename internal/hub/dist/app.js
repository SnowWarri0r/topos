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
    talkDesc: "Protected nodes ({nodes}) pause incoming agent messages for manual approval; Hub tracks rapid ping-pong loops server-side (max 8 hops within 90s).",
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
    uploadingImg: "Uploading file to remote machine...",
    uploadOk: "Uploaded → ",
    uploadMultiOk: "Uploaded {n} files",
    uploadErr: "File upload failed: ",
    uploadTooLarge: "File exceeds limit (2 GB P2P / 50 MB relay)",
    uploadBtnTitle: "Upload files or images (multi-select, paste, or drag & drop)",
    modeArt: "Artifacts",
    filesBtn: "Files",
    artMedia: "Media",
    artAll: "Artifacts",
    artSession: "This Session",
    artBrain: "Session Dir",
    artBrowse: "Browse",
    artUploads: "Uploads",
    artCwd: "Workspace",
    artHome: "Home",
    artGo: "Go",
    artLoading: "Scanning artifacts...",
    artEmpty: "No matching artifacts found in this directory.",
    artEmptySession: "No artifacts generated by this session yet. Tap a detected project folder or Browse to explore manually.",
    artScopeIsolated: "Session isolated",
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
    agentSearchPh: "Search sessions (name, agent, pane, cwd)...",
    activeOnlyChip: "Active / Watched",
    pinTitle: "Pin session to top",
    unpinTitle: "Unpin session",
    talkViewThreads: "Threads",
    talkViewTimeline: "Timeline",
    msgsCount: "msgs",
    portsBtn: "Ports",
    portsTitle: "Live Port Preview",
    portsSub: "Proxy local dev servers over private mesh",
    portsScanning: "Scanning listening ports...",
    portsEmpty: "No local dev server ports detected. Enter a port number above to preview directly.",
    portsOpen: "Open Tab",
    portsInline: "Preview",
    portsManualPh: "Port (e.g. 5173)",
    copyOutOk: "Copied recent terminal output",
    copyOutErr: "Copy failed: ",
    snipBtnTitle: "Quick prompt snippets",
    snipAdd: "+ Custom",
    snipPrompt: "Enter a new quick prompt snippet:",
    clipBtn: "Clip",
    wakeBtn: "Wake",
    wakeSent: "Wake-on-LAN magic packet sent via ",
    wakePromptMac: "Enter LAN MAC address (e.g. AA:BB:CC:DD:EE:FF) for ",
    clipTitle: "Mesh Clipboard",
    clipSub: "Push text to remote clipboard or pull from device",
    clipPh: "Paste text or code to send to remote clipboard...",
    clipSend: "Send to Device",
    clipPull: "Pull from Device",
    clipCopy: "Copy Locally",
    clipSentOk: "Copied into remote clipboard",
    clipPulledOk: "Pulled from remote clipboard",
    settingsTitle: "Alert Rules & Quiet Hours",
    settingsSub: "Per-node thresholds & WoL synced in Hub SQLite",
    globalThresholds: "Global Alert Thresholds",
    minDiskLabel: "Low Disk Alert (GB)",
    maxGpuLabel: "High GPU Temp (°C)",
    quietTitle: "Quiet Hours (Do Not Disturb)",
    quietEnable: "Pause routine hardware alerts during quiet hours",
    quietStart: "Start (HH:MM)",
    quietEnd: "End (HH:MM)",
    perNodeTitle: "Per-Node Overrides (0 = use global)",
    saveSettings: "Save Policy",
    savedOk: "Saved",
    usageBtn: "Tokens",
    usageTitle: "LLM Token Usage",
    usageSub: "Claude Code · Codex · Antigravity CLI across all devices (local incremental scan)",
    usageToday: "Today",
    usage7d: "7 Days",
    usage30d: "30 Days",
    usageAll: "All Time",
    usageTotal: "Total Tokens",
    usageOutput: "Output Tokens",
    usageInput: "Uncached Input",
    usageCacheHit: "Cache Hit Rate",
    usageDaily: "Daily Trend",
    usageByAgent: "By Agent",
    usageByNode: "By Device",
    usageByModel: "By Model",
    usageEmpty: "No token usage records collected yet. Stations sync incrementally every 60s.",
    usageReqs: "reqs",
    usageDetails: "Details →",
    usageOutLbl: "out",
    usageInLbl: "in",
    usageCacheReadLbl: "cache read",
    usageCacheWriteLbl: "cache write",
    usageCacheLbl: "cache",
    usageOfTotal: "of total",
    alertAuthToast: "Login Required",
    alertQuotaToast: "Quota / Rate Limit",
    alertErrToast: "Agent Error",
    alertTalkFailToast: "Delivery Failed",
    alertAuthBadge: "auth",
    alertQuotaBadge: "quota",
    alertErrBadge: "error",
    alertsTopLbl: "alerts",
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
    talkDesc: "受保护节点（{nodes}）收到来自其他 Agent 的跨机消息时会自动挂起等待审批；Hub 服务端自动追踪 90 秒内连续乒乓链（最多 8 跳防死循环，超时或人工介入自动重置）。",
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
    uploadingImg: "正在上传文件到目标机器...",
    uploadOk: "已上传 → ",
    uploadMultiOk: "已上传 {n} 个文件",
    uploadErr: "文件上传失败: ",
    uploadTooLarge: "单个文件超过上限（P2P 直传 2 GB / 中转 50 MB）",
    uploadBtnTitle: "上传文件或图片到目标电脑（支持多选、粘贴或拖拽）",
    modeArt: "产物",
    filesBtn: "产物",
    artMedia: "图片/视频",
    artAll: "全部产物",
    artSession: "本会话",
    artBrain: "会话目录",
    artBrowse: "目录",
    artUploads: "上传图",
    artCwd: "工作区",
    artHome: "主目录",
    artGo: "跳转",
    artLoading: "正在扫描产物...",
    artEmpty: "该目录下暂无匹配的产物文件。",
    artEmptySession: "当前会话暂未识别到专属产物，可点击上方项目目录或切换到「目录」手动浏览。",
    artScopeIsolated: "会话隔离",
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
    agentSearchPh: "搜索会话（名称 / Agent / 路径 / pane）...",
    activeOnlyChip: "仅看活跃/盯住",
    pinTitle: "星标置顶",
    unpinTitle: "取消置顶",
    talkViewThreads: "对话线程",
    talkViewTimeline: "时间线",
    msgsCount: "条",
    portsBtn: "端口",
    portsTitle: "本地开发端口预览",
    portsSub: "经由私有内网直连目标机 localhost 开发服务",
    portsScanning: "正在扫描本地监听端口...",
    portsEmpty: "暂未探测到开发端口，可直接在上方输入端口号预览。",
    portsOpen: "新标签打开",
    portsInline: "页内预览",
    portsManualPh: "端口号（如 5173）",
    copyOutOk: "已复制终端最近输出",
    copyOutErr: "复制失败: ",
    snipBtnTitle: "常用快捷短语",
    snipAdd: "+ 自定义",
    snipPrompt: "输入要保存的快捷指令短语：",
    clipBtn: "剪贴板",
    wakeBtn: "唤醒",
    wakeSent: "已通过以下节点发送局域网唤醒包：",
    wakePromptMac: "请输入目标设备的网卡 MAC 地址（如 AA:BB:CC:DD:EE:FF）：",
    clipTitle: "跨设备剪贴板",
    clipSub: "一键写入远程电脑剪贴板，或拉取远程剪贴板到手机",
    clipPh: "粘贴文字或代码，点击即可写入目标电脑剪贴板...",
    clipSend: "写入对方剪贴板",
    clipPull: "拉取对方剪贴板",
    clipCopy: "复制到本机",
    clipSentOk: "已写入目标电脑剪贴板",
    clipPulledOk: "已拉取目标电脑剪贴板",
    settingsTitle: "告警阈值与免打扰设置",
    settingsSub: "按节点自定义阈值与夜间静默，持久化保存于 Hub SQLite",
    globalThresholds: "全局默认告警线",
    minDiskLabel: "磁盘余量告警线 (GB)",
    maxGpuLabel: "GPU 温度告警线 (°C)",
    quietTitle: "夜间免打扰（静默时段）",
    quietEnable: "静默时段暂停常规硬件告警推送",
    quietStart: "开始时间",
    quietEnd: "结束时间",
    perNodeTitle: "单节点覆盖阈值（填 0 表示沿用全局）",
    saveSettings: "保存策略",
    savedOk: "已保存",
    usageBtn: "用量",
    usageTitle: "Token 总用量统计",
    usageSub: "汇总各台电脑的 Claude Code · Codex · Antigravity CLI 本地日志（增量统计，不传正文）",
    usageToday: "今日",
    usage7d: "近 7 天",
    usage30d: "近 30 天",
    usageAll: "全部",
    usageTotal: "总 Token",
    usageOutput: "输出 Output",
    usageInput: "未命中输入",
    usageCacheHit: "缓存命中率",
    usageDaily: "每日消耗趋势",
    usageByAgent: "按 Agent 分布",
    usageByNode: "按设备分布",
    usageByModel: "按模型明细",
    usageEmpty: "暂未采集到 Token 记录，各节点每 60 秒自动增量上报，可点击右上角刷新立即同步。",
    usageReqs: "次调用",
    usageDetails: "明细 →",
    usageOutLbl: "输出",
    usageInLbl: "输入",
    usageCacheReadLbl: "缓存读",
    usageCacheWriteLbl: "缓存写",
    usageCacheLbl: "缓存命中",
    usageOfTotal: "占比",
    alertAuthToast: "需要重新登录",
    alertQuotaToast: "额度 / 限流",
    alertErrToast: "会话异常报错",
    alertTalkFailToast: "跨机投递失败",
    alertAuthBadge: "需登录",
    alertQuotaBadge: "限额",
    alertErrBadge: "报错",
    alertsTopLbl: "异常",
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
  agentSearch: "",
  activeOnly: false,
  pinnedAgents: (() => {
    try { return new Set(JSON.parse(localStorage.getItem("topos_pinned_agents") || "[]")); }
    catch { return new Set(); }
  })(),
  hideShell: localStorage.getItem("topos_hide_shell") !== "0",
  talkFilter: "all",
  talkView: localStorage.getItem("topos_talk_view") || "threads",
  expandedThreads: {},
  snippetsOpen: false,
  usageDays: 7,
  usageSummary: null,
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
  ptyTarget: null,
  ptySeq: 0,
  termCleanup: null,
  ptyRetryTimer: null,
  ptyRetries: 0,
  resizeObserver: null,
  lastPTYCols: 0,
  lastPTYRows: 0,
  sseConnected: false,
};

const SVG_IMG = `<svg class="ico-sm" viewBox="0 0 24 24"><path d="M21.44 11.05l-9.19 9.19a6 6 0 0 1-8.49-8.49l9.19-9.19a4 4 0 0 1 5.66 5.66l-9.2 9.19a2 2 0 0 1-2.83-2.83l8.49-8.48"/></svg>`;
const SVG_SPIN = `<svg class="ico-sm spin" viewBox="0 0 24 24"><path d="M21 12a9 9 0 1 1-6.219-8.56"/></svg>`;
const SVG_BAT = `<svg class="ico-xs" viewBox="0 0 24 24"><rect x="2" y="7" width="16" height="10" rx="2"/><line x1="22" y1="11" x2="22" y2="13"/></svg>`;
const SVG_BAT_CHG = `<svg class="ico-xs" viewBox="0 0 24 24"><path d="M5 18H3a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h3.19M15 6h2a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2h-3.19"/><line x1="23" y1="13" x2="23" y2="11"/><polyline points="11 6 7 12 13 12 9 18"/></svg>`;
const SVG_BELL = `<svg viewBox="0 0 24 24"><path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"/><path d="M13.73 21a2 2 0 0 1-3.46 0"/></svg>`;
const SVG_BELL_ON = `<svg viewBox="0 0 24 24"><path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"/><path d="M13.73 21a2 2 0 0 1-3.46 0"/><circle cx="18.5" cy="5.5" r="2.8" fill="currentColor" stroke="none"/></svg>`;
const SVG_STAR = `<svg viewBox="0 0 24 24"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg>`;

function groupPinKey(g) {
  const a = g.primary;
  return a.workspace_id ? `${a.node_name}|${a.workspace_id}` : `${a.node_name}|${a.pane_id}`;
}
function isGroupPinned(g) {
  return state.pinnedAgents.has(groupPinKey(g));
}
function togglePinAgent(key) {
  if (state.pinnedAgents.has(key)) state.pinnedAgents.delete(key);
  else state.pinnedAgents.add(key);
  try { localStorage.setItem("topos_pinned_agents", JSON.stringify(Array.from(state.pinnedAgents))); } catch {}
  pushUIPrefs();
  if (state.tab === "agents") render();
}

async function loadUIPrefs() {
  try {
    const res = await api("/api/prefs");
    if (Array.isArray(res.pinned_agents)) {
      state.pinnedAgents = new Set(res.pinned_agents);
      localStorage.setItem("topos_pinned_agents", JSON.stringify(res.pinned_agents));
    }
    if (Array.isArray(res.custom_snippets)) {
      localStorage.setItem("topos_custom_snippets", JSON.stringify(res.custom_snippets));
      if (state.snippetsOpen) renderSnippetsBar();
    }
    if (state.tab === "agents") render();
  } catch {}
}

function pushUIPrefs() {
  const payload = {
    pinned_agents: Array.from(state.pinnedAgents),
    custom_snippets: loadCustomSnippets(),
  };
  api("/api/prefs", { method: "PUT", body: JSON.stringify(payload) }).catch(() => {});
}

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
  // Don't pop an in-app toast if the user is already actively viewing this exact terminal
  if (
    document.visibilityState === "visible" &&
    state.activeAgent &&
    state.activeAgent.node === ev.node &&
    state.activeAgent.pane === ev.pane &&
    state.agentMode !== "art" &&
    !$("#agent-modal")?.classList.contains("hidden")
  ) {
    return;
  }
  const isBlocked = ev.kind === "blocked";
  const isErr = ev.kind === "auth_required" || ev.kind === "quota" || ev.kind === "error" || ev.kind === "talk_failed";
  const card = document.createElement("div");
  card.className = "toast-card";
  const kindTitle =
    ev.kind === "auth_required" ? t("alertAuthToast")
      : ev.kind === "quota" ? t("alertQuotaToast")
        : ev.kind === "talk_failed" ? t("alertTalkFailToast")
          : ev.kind === "error" ? t("alertErrToast")
            : isBlocked ? t("watchBlockedToast") : t("watchDoneToast");
  const heading = `${kindTitle} · ${ev.label || ev.pane}`;
  const dotCls = isErr ? "error" : isBlocked ? "blocked" : "";
  card.innerHTML = `
    <div class="toast-head">
      <div class="toast-title"><span class="toast-dot ${dotCls}"></span><span>${esc(heading)}</span></div>
      <span class="pill">${esc(ev.node)}/${esc(ev.agent || "agent")}</span>
    </div>
    ${ev.snippet ? `<div class="toast-body">${esc(ev.snippet)}</div>` : ""}
    <div class="toast-actions">
      <button type="button" class="btn btn-sm btn-primary" data-toast-open="pty">${t("openTerm")}</button>
      <button type="button" class="btn btn-sm" data-toast-open="art">${t("modeArt")}</button>
      <button type="button" class="btn btn-sm" data-toast-dismiss="1" style="margin-left:auto">${t("close")}</button>
    </div>
    <div class="toast-grabber" aria-hidden="true"></div>
  `;
  let dismissed = false;
  let timer = null;
  const dismiss = (flingUp = false) => {
    if (dismissed) return;
    dismissed = true;
    clearTimeout(timer);
    card.style.transition = "";
    card.style.transform = "";
    card.style.opacity = "";
    card.classList.remove("show");
    if (flingUp) card.classList.add("dismiss-up");
    setTimeout(() => card.remove(), flingUp ? 260 : 350);
  };
  const armTimer = (ms = isErr ? 14000 : 10000) => {
    clearTimeout(timer);
    timer = setTimeout(() => dismiss(true), ms);
  };
  armTimer();

  // iOS-style swipe-up-to-dismiss with rubber-band resistance when pulling down
  let startY = null;
  let lastY = 0;
  let startT = 0;
  let dragging = false;
  card.addEventListener("touchstart", (e) => {
    if (e.touches.length !== 1 || dismissed) return;
    startY = e.touches[0].clientY;
    lastY = startY;
    startT = performance.now();
    dragging = false;
    clearTimeout(timer);
  }, { passive: true });
  card.addEventListener("touchmove", (e) => {
    if (startY === null || e.touches.length !== 1 || dismissed) return;
    const y = e.touches[0].clientY;
    const dy = y - startY;
    lastY = y;
    if (!dragging && Math.abs(dy) < 6) return;
    dragging = true;
    e.preventDefault();
    card.style.transition = "none";
    if (dy < 0) {
      card.style.transform = `translate3d(0, ${dy}px, 0)`;
      card.style.opacity = String(Math.max(0.2, 1 + dy / 140));
    } else {
      const resist = Math.pow(dy, 0.72) * 0.65;
      card.style.transform = `translate3d(0, ${resist}px, 0)`;
      card.style.opacity = "1";
    }
  }, { passive: false });
  const finishTouch = () => {
    if (startY === null || dismissed) return;
    const dy = lastY - startY;
    const dt = Math.max(1, performance.now() - startT);
    const velocity = dy / dt; // px/ms (negative = upward flick)
    startY = null;
    if (!dragging) {
      armTimer(8000);
      return;
    }
    dragging = false;
    if (dy < -36 || (dy < -14 && velocity < -0.35)) {
      dismiss(true);
    } else {
      card.style.transition = "transform 0.36s cubic-bezier(0.34, 1.4, 0.64, 1), opacity 0.24s ease";
      card.style.transform = "";
      card.style.opacity = "";
      armTimer(8000);
    }
  };
  card.addEventListener("touchend", finishTouch, { passive: true });
  card.addEventListener("touchcancel", finishTouch, { passive: true });

  card.querySelectorAll("[data-toast-open]").forEach((b) => {
    b.onclick = () => {
      dismiss(true);
      openAgentModal(ev.node, ev.pane, { initialMode: b.dataset.toastOpen });
    };
  });
  const closeBtn = card.querySelector("[data-toast-dismiss]");
  if (closeBtn) closeBtn.onclick = () => dismiss(true);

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
  if ($("#m-snip-btn")) $("#m-snip-btn").title = t("snipBtnTitle");
  if ($("#p-modal-close")) $("#p-modal-close").textContent = t("close");
  if ($("#p-modal-refresh")) $("#p-modal-refresh").textContent = t("refresh");
  if ($("#c-modal-close")) $("#c-modal-close").textContent = t("close");
  if ($("#c-clip-send")) $("#c-clip-send").textContent = t("clipSend");
  if ($("#c-clip-pull")) $("#c-clip-pull").textContent = t("clipPull");
  if ($("#c-clip-copy")) $("#c-clip-copy").textContent = t("clipCopy");
  if ($("#c-clip-text")) $("#c-clip-text").placeholder = t("clipPh");
  if ($("#s-modal-title")) $("#s-modal-title").textContent = t("settingsTitle");
  if ($("#s-modal-sub")) $("#s-modal-sub").textContent = t("settingsSub");
  if ($("#s-modal-close")) $("#s-modal-close").textContent = t("close");
  if ($("#usage-btn-lbl")) $("#usage-btn-lbl").textContent = t("usageBtn");
  if ($("#u-modal-title")) $("#u-modal-title").textContent = t("usageTitle");
  if ($("#u-modal-sub")) $("#u-modal-sub").textContent = t("usageSub");
  if ($("#u-modal-refresh")) $("#u-modal-refresh").textContent = t("refresh");
  if ($("#u-modal-close")) $("#u-modal-close").textContent = t("close");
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
  const alerts = allAgents.filter((a) => !!a.alert_kind).length;
  const blocked = allAgents.filter((a) => a.status === "blocked" && !a.alert_kind).length;
  const pendingTalks = state.talks.filter((x) => x.status === "pending_approval").length;

  $("#top-stats").innerHTML = `
    <span class="pill pill-green">${online}/${state.fleet.length} ${t("online")}</span>
    <span class="pill pill-blue">${working} ${t("working")}</span>
    ${alerts > 0 ? `<span class="pill pill-red" id="top-alerts-pill" style="cursor:pointer">${alerts} ${t("alertsTopLbl")}</span>` : ""}
    ${blocked > 0 ? `<span class="pill pill-amber">${blocked} ${t("blocked")}</span>` : ""}
  `;
  const ap = $("#top-alerts-pill");
  if (ap) ap.onclick = () => { state.activeOnly = true; navigateTab("agents"); };

  const ba = $("#badge-agents");
  const needAttn = alerts + blocked;
  if (needAttn > 0) {
    ba.textContent = needAttn;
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

function fmtTokens(n) {
  const v = Number(n || 0);
  if (v >= 1e9) return `${(v / 1e9).toFixed(2)}B`;
  if (v >= 1e6) return `${(v / 1e6).toFixed(2)}M`;
  if (v >= 1e3) return `${(v / 1e3).toFixed(1)}K`;
  return String(Math.round(v));
}

function renderFleet() {
  if (!state.fleet.length) {
    return `<div class="card"><div class="muted">${t("noNodes")}</div></div>`;
  }
  const u = state.usageSummary?.totals;
  const usageBanner = u && u.total_tokens > 0 ? `
    <div class="usage-strip" id="fleet-usage-strip">
      <div style="display:flex;align-items:center;gap:10px;flex-wrap:wrap;min-width:0">
        <strong style="font-size:13px">${t("usageTitle")} (${t("usage7d")})</strong>
        <span class="pill pill-blue">${fmtTokens(u.total_tokens)}</span>
        <span class="muted" style="font-family:var(--mono);font-size:11.5px">${t("usageOutLbl")} ${fmtTokens(u.output_tokens)} · ${t("usageCacheLbl")} ${(u.cache_hit_rate || 0).toFixed(1)}% · ${u.requests || 0} ${t("usageReqs")}</span>
      </div>
      <span style="color:var(--blue);font-size:12px;font-weight:600;flex-shrink:0">${t("usageDetails")}</span>
    </div>` : "";
  return `${usageBanner}<div class="fleet-grid">${state.fleet.map((n) => {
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
      <div class="fleet-card-head">
        <div class="fleet-card-top">
          <div class="node-title">
            <span class="dot ${n.online ? "on" : ""}"></span>
            <span class="node-name">${esc(name)}</span>
            ${(n.hello.has_herdr || n.hello.has_tmux) ? `<span class="pill pill-purple">${n.hello.has_herdr && n.hello.has_tmux ? "Herdr+tmux" : n.hello.has_herdr ? "Herdr" : "tmux"} ${n.agent_count || 0}</span>` : ""}
          </div>
          <div class="meta-line">${esc(n.hello.os)}/${esc(n.hello.arch)} · ${esc(n.hello.easytier_ip || "-")} · up ${fmtUptime(m.uptime_sec)}</div>
        </div>
        <div class="card-actions">
          ${n.online ? `<button class="btn btn-sm" data-clip="${esc(name)}">${t("clipBtn")}</button>` : `<button class="btn btn-sm btn-primary" data-wake="${esc(name)}">${t("wakeBtn")}</button>`}
          ${n.online ? `<button class="btn btn-sm" data-ports="${esc(name)}">${t("portsBtn")}</button>` : ""}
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

function renderAgentsGridHTML(groups) {
  if (!groups.length) return `<div class="card muted">${t("noAgents")}</div>`;
  return `<div class="grid">
    ${groups.map((g) => {
      const alertTab = g.tabs.find((tb) => !!tb.alert_kind);
      const a = alertTab || g.primary;
      const alertKind = alertTab?.alert_kind || "";
      const alertMsg = alertTab?.alert_message || "";
      const cls = alertKind ? "pill-red" : g.aggStatus === "working" ? "pill-green" : g.aggStatus === "blocked" ? "pill-amber" : "";
      const statusText = alertKind === "auth_required" ? t("alertAuthBadge")
        : alertKind === "quota" ? t("alertQuotaBadge")
          : alertKind === "error" ? t("alertErrBadge")
            : g.aggStatus;
      const name = agentDisplayName(a);
      const sub = agentSubtitle(a);
      const tabCount = g.tabs.length;
      const watched = g.tabs.some((tb) => isWatched(tb.node_name, tb.pane_id));
      const pKey = groupPinKey(g);
      const pinned = state.pinnedAgents.has(pKey);
      return `<div class="card agent-card ${pinned ? "pinned" : ""} ${alertKind ? "agent-card-alert" : ""}" data-open-agent="${esc(a.node_name)}|${esc(a.pane_id)}">
        <div style="display:flex;justify-content:space-between;align-items:center;gap:6px">
          <div style="display:flex;gap:6px;align-items:center;flex-wrap:wrap">
            <span class="pill pill-blue">${esc(a.node_name)}</span>
            <span class="pill pill-purple">${esc(a.agent)}</span>
            ${tabCount > 1 ? `<span class="pill">${tabCount} ${t("tabsSuffix")}</span>` : ""}
          </div>
          <div style="display:flex;align-items:center;gap:5px;flex-shrink:0">
            <button type="button" class="btn btn-sm pin-btn ${pinned ? "pinned" : ""}" data-pin-agent="${esc(pKey)}" title="${esc(pinned ? t("unpinTitle") : t("pinTitle"))}">${SVG_STAR}</button>
            <button type="button" class="btn btn-sm watch-btn ${watched ? "watching" : ""}" data-watch-agent="${esc(a.node_name)}|${esc(a.pane_id)}" title="${esc(watched ? t("watchOnTitle") : t("watchOffTitle"))}">${watched ? SVG_BELL_ON : SVG_BELL}</button>
            <span class="pill ${cls}">${esc(statusText)}</span>
          </div>
        </div>
        <div class="agent-title">${a.workspace_num ? `<span class="muted">#${a.workspace_num}</span> ` : ""}${esc(name)}</div>
        ${alertMsg ? `<div class="agent-alert-strip">${esc(alertMsg)}</div>` : ""}
        ${sub ? `<div class="muted" style="font-size:11.5px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">${esc(sub)}</div>` : ""}
        <div class="meta-line">${esc(a.pane_id)} · ${esc(a.cwd || "")}</div>
      </div>`;
    }).join("")}
  </div>`;
}

function getFilteredAgentGroups() {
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
  if (state.activeOnly) {
    groups = groups.filter((g) =>
      g.aggStatus === "working" || g.aggStatus === "blocked" || g.tabs.some((tb) => isWatched(tb.node_name, tb.pane_id))
    );
  }
  const q = state.agentSearch.trim().toLowerCase();
  if (q) {
    groups = groups.filter((g) => {
      const hay = g.tabs.map((a) => `${a.node_name} ${a.workspace_label || ""} ${a.tab_label || ""} ${a.title || ""} ${a.agent || ""} ${a.pane_id || ""} ${a.cwd || ""}`).join(" ").toLowerCase();
      return hay.includes(q);
    });
  }
  // Pinned sessions stay on top, followed immediately by alerted sessions needing login/fix
  groups.sort((x, y) => {
    const px = isGroupPinned(x) ? 0 : 1;
    const py = isGroupPinned(y) ? 0 : 1;
    if (px !== py) return px - py;
    const ax = x.tabs.some((tb) => !!tb.alert_kind) ? 0 : 1;
    const ay = y.tabs.some((tb) => !!tb.alert_kind) ? 0 : 1;
    if (ax !== ay) return ax - ay;
    return 0;
  });
  return { allGroups, groups };
}

function renderAgents() {
  const nodes = state.fleet.filter((n) => n.online && (n.hello.has_herdr || n.hello.has_tmux)).map((n) => n.hello.node_name);
  const { allGroups, groups } = getFilteredAgentGroups();

  return `
    <div class="agent-search-row">
      <input type="search" id="agent-search" value="${esc(state.agentSearch)}" placeholder="${esc(t("agentSearchPh"))}" autocomplete="off" spellcheck="false" />
      ${nodes.length ? `<button class="btn btn-sm btn-primary" id="open-new-agent">${t("newSession")}</button>` : ""}
    </div>
    <div class="toolbar">
      <button class="chip ${state.agentFilterNode === "all" ? "active" : ""}" data-af="all">${t("all")} (${allGroups.length})</button>
      ${nodes.map((nd) => `<button class="chip ${state.agentFilterNode === nd ? "active" : ""}" data-af="${esc(nd)}">${esc(nd)}</button>`).join("")}
      <button class="chip ${state.activeOnly ? "active" : ""}" id="toggle-active-only">${t("activeOnlyChip")}</button>
      <button class="chip ${state.hideShell ? "active" : ""}" id="toggle-hide-shell">${t("hideShell")}</button>
    </div>
    <div id="agents-grid-wrap">${renderAgentsGridHTML(groups)}</div>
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

function renderTalkReplyHTML(m) {
  if (!m.reply) return "";
  const txt = formatTalkReply(m.reply, m.to_agent);
  if (/^Delivered to /i.test(txt) && !txt.includes("\n")) {
    return `<div class="talk-ack">✓ ${esc(txt)}</div>`;
  }
  return `<div class="talk-reply">${esc(txt)}</div>`;
}

function buildTalkThreads(list) {
  const byPair = new Map();
  for (const m of list) {
    const a = `${m.from_node}/${m.from_agent}`;
    const b = `${m.to_node}/${m.to_agent}`;
    const key = a.toLowerCase() < b.toLowerCase() ? `${a}↔${b}` : `${b}↔${a}`;
    if (!byPair.has(key)) {
      byPair.set(key, { key, left: a, right: b, msgs: [], latestAt: 0 });
    }
    const th = byPair.get(key);
    th.msgs.push(m);
    const ts = new Date(m.created_at).getTime() || 0;
    if (ts > th.latestAt) th.latestAt = ts;
  }
  const threads = Array.from(byPair.values()).sort((x, y) => y.latestAt - x.latestAt);
  for (const th of threads) {
    th.msgs.sort((x, y) => (new Date(x.created_at).getTime() || 0) - (new Date(y.created_at).getTime() || 0));
  }
  return threads;
}

function renderTalkFeedHTML() {
  const pending = state.talks.filter((x) => x.status === "pending_approval");
  let list = state.talks;
  if (state.talkFilter === "pending") list = state.talks.filter((x) => x.status === "pending_approval");
  else if (state.talkFilter === "failed") list = state.talks.filter((x) => x.status === "failed" || x.status === "denied");

  let bodyHTML = "";
  if (list.length === 0) {
    bodyHTML = `<div class="card muted">${t("noTalks")}</div>`;
  } else if (state.talkView === "threads") {
    const threads = buildTalkThreads(list);
    bodyHTML = threads.map((th, idx) => {
      const latest = th.msgs[th.msgs.length - 1];
      const expanded = state.expandedThreads[th.key] !== undefined ? !!state.expandedThreads[th.key] : idx === 0;
      const sc = latest.status === "done" ? "pill-green" : latest.status === "pending_approval" ? "pill-amber" : latest.status === "failed" || latest.status === "denied" ? "pill-red" : "pill-blue";
      return `<div class="card thread-card">
        <div class="thread-head" data-toggle-thread="${esc(th.key)}">
          <div style="min-width:0;flex:1">
            <div style="display:flex;align-items:center;gap:6px;flex-wrap:wrap">
              <strong>${esc(th.left)}</strong>
              <span class="muted">↔</span>
              <strong>${esc(th.right)}</strong>
              <span class="pill">${th.msgs.length} ${t("msgsCount")}</span>
            </div>
            <div class="thread-preview">${esc((latest.content || "").replace(/\s+/g, " ").slice(0, 100))}</div>
          </div>
          <div style="display:flex;align-items:center;gap:6px;flex-shrink:0">
            <span class="pill ${sc}">${esc(latest.status)}</span>
            <span class="muted" style="font-size:11px">${expanded ? "▾" : "▸"}</span>
          </div>
        </div>
        ${expanded ? `
          <div class="thread-body">
            ${th.msgs.map((m) => {
              const sender = `${m.from_node}/${m.from_agent}`;
              const side = sender === th.left ? "left" : "right";
              const msc = m.status === "done" ? "pill-green" : m.status === "pending_approval" ? "pill-amber" : m.status === "failed" || m.status === "denied" ? "pill-red" : "pill-blue";
              return `<div class="bubble-row ${side}">
                <div class="bubble-meta">
                  <strong>${esc(sender)}</strong>
                  <span>→ ${esc(m.to_node)}/${esc(m.to_agent)}</span>
                  <span>· ${new Date(m.created_at).toLocaleTimeString()}</span>
                  <span class="pill ${msc}" style="padding:1px 6px;font-size:10px">${esc(m.status)}</span>
                </div>
                <div class="bubble-box"><div class="bubble-text">${esc((m.content || "").trim())}</div>${renderTalkReplyHTML(m)}</div>
              </div>`;
            }).join("")}
            <div style="display:flex;gap:6px;flex-wrap:wrap;margin-top:2px">
              <button class="btn btn-sm" data-open-agent="${esc(latest.to_node)}|${esc(latest.to_agent)}">${t("openTerm")} (${esc(latest.to_node)}/${esc(latest.to_agent)})</button>
              ${latest.from_node !== "user" ? `<button class="btn btn-sm" data-open-agent="${esc(latest.from_node)}|${esc(latest.from_agent)}">${t("openTerm")} (${esc(latest.from_node)}/${esc(latest.from_agent)})</button>` : ""}
            </div>
          </div>` : ""}
      </div>`;
    }).join("");
  } else {
    bodyHTML = list.map((m) => {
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
        ${renderTalkReplyHTML(m)}
      </div>`;
    }).join("");
  }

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
      <button class="chip ${state.talkView === "threads" ? "active" : ""}" data-tv="threads">${t("talkViewThreads")}</button>
      <button class="chip ${state.talkView === "timeline" ? "active" : ""}" data-tv="timeline">${t("talkViewTimeline")}</button>
      <button class="chip ${state.talkFilter === "all" ? "active" : ""}" data-tf="all">${t("talkFilterAll")} (${state.talks.length})</button>
      <button class="chip ${state.talkFilter === "pending" ? "active" : ""}" data-tf="pending">${t("talkFilterPending")} (${pending.length})</button>
      <button class="chip ${state.talkFilter === "failed" ? "active" : ""}" data-tf="failed">${t("talkFilterFailed")} (${state.talks.filter((x) => x.status === "failed" || x.status === "denied").length})</button>
    </div>
    ${bodyHTML}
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
  document.querySelectorAll("[data-tv]").forEach((btn) => {
    btn.onclick = () => {
      state.talkView = btn.dataset.tv;
      localStorage.setItem("topos_talk_view", state.talkView);
      const feed = $("#talk-feed");
      if (feed) {
        feed.innerHTML = renderTalkFeedHTML();
        bindTalkFeedActions();
      }
    };
  });
  document.querySelectorAll("[data-toggle-thread]").forEach((el) => {
    el.onclick = () => {
      const k = el.dataset.toggleThread;
      const cur = state.expandedThreads[k];
      state.expandedThreads[k] = cur === undefined ? false : !cur;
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

  const fStrip = $("#fleet-usage-strip");
  if (fStrip) fStrip.onclick = () => openUsageModal();

  document.querySelectorAll("[data-clip]").forEach((btn) => {
    btn.onclick = () => openClipboardModal(btn.dataset.clip);
  });

  document.querySelectorAll("[data-wake]").forEach((btn) => {
    btn.onclick = () => wakeOfflineNode(btn.dataset.wake);
  });

  document.querySelectorAll("[data-ports]").forEach((btn) => {
    btn.onclick = () => openNodePortsModal(btn.dataset.ports);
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

  const bindAgentCardButtons = () => {
    document.querySelectorAll("[data-pin-agent]").forEach((btn) => {
      btn.onclick = (e) => {
        e.stopPropagation();
        togglePinAgent(btn.dataset.pinAgent);
      };
    });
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
  };

  const agSearch = $("#agent-search");
  if (agSearch) {
    agSearch.oninput = () => {
      state.agentSearch = agSearch.value;
      const wrap = $("#agents-grid-wrap");
      if (wrap) {
        const { groups } = getFilteredAgentGroups();
        wrap.innerHTML = renderAgentsGridHTML(groups);
        bindAgentCardButtons();
      }
    };
  }

  const activeOnlyBtn = $("#toggle-active-only");
  if (activeOnlyBtn) activeOnlyBtn.onclick = () => {
    state.activeOnly = !state.activeOnly;
    render();
  };

  bindAgentCardButtons();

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
      body: JSON.stringify({ from_node: "user", from_agent: "web", to_node, to_agent, content, wait: false, async_wait: true, skip_gate: true }),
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
  state.ptySeq = (state.ptySeq || 0) + 1;
  clearTimeout(state.ptyRetryTimer);
  state.ptyRetryTimer = null;
  if (state.termCleanup) { try { state.termCleanup(); } catch {} state.termCleanup = null; }
  if (state.resizeObserver) { state.resizeObserver.disconnect(); state.resizeObserver = null; }
  if (state.termWS) {
    state.termWS._intentional = true;
    try { state.termWS.close(); } catch {}
    state.termWS = null;
  }
  state.ptyTarget = null;
  state.lastPTYCols = 0;
  state.lastPTYRows = 0;
  if (state.xterm) { try { state.xterm.dispose(); } catch {} state.xterm = null; }
  state.fitAddon = null;
  const host = $("#m-xterm");
  if (host) host.innerHTML = "";
}

function isPTYViewportSafe() {
  if (!state.activeAgent || state.agentMode !== "pty") return false;
  const pv = $("#preview-modal");
  if (pv && !pv.classList.contains("hidden")) return false;
  if (document.fullscreenElement || document.webkitFullscreenElement) return false;
  const wrap = $("#m-pty-wrap");
  const host = $("#m-xterm");
  if (!wrap || wrap.classList.contains("hidden") || !host) return false;
  return host.clientWidth >= 160 && host.clientHeight >= 160;
}

function fitAndSendPTYResize({ forceSend = false } = {}) {
  if (!state.fitAddon || !state.xterm || !isPTYViewportSafe()) return;
  try {
    const dims = state.fitAddon.proposeDimensions?.();
    if (!dims || !Number.isFinite(dims.cols) || !Number.isFinite(dims.rows)) return;
    // Never collapse xterm/herdr PTY to a tiny sliver (e.g. landscape/fullscreen/keyboard glitch)
    if (dims.cols < 24 || dims.rows < 12) return;
    state.fitAddon.fit();
    const cols = state.xterm.cols;
    const rows = state.xterm.rows;
    if (cols < 24 || rows < 12) return;
    if (state.termWS && state.termWS.readyState === WebSocket.OPEN) {
      if (forceSend || cols !== state.lastPTYCols || rows !== state.lastPTYRows) {
        state.lastPTYCols = cols;
        state.lastPTYRows = rows;
        state.termWS.send(JSON.stringify({ type: "resize", cols, rows }));
      }
    }
  } catch {}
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
  if (mode === "art" && $("#m-snip-bar")) $("#m-snip-bar").classList.add("hidden");
  if (mode === "art" && $("#m-upload-status")) $("#m-upload-status").classList.add("hidden");
  $("#m-snap-note").textContent = note;

  if (!state.activeAgent) return;
  if (mode === "pty") {
    stopSnapPoll();
    const wantTarget = `${state.activeAgent.node}|${state.activeAgent.pane}`;
    // Reuse live PTY ONLY if it belongs to the exact same (node, pane)
    if (state.termWS && state.termWS.readyState === WebSocket.OPEN && state.xterm && state.ptyTarget === wantTarget) {
      requestAnimationFrame(() => fitAndSendPTYResize());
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
      pane: state.activeAgent.pane,
      agent: ag?.agent || "",
      sessionId: ag?.session_id || "",
      dir: ag?.cwd || "",
      workspaceDir: ag?.cwd || "",
      mode: "session",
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
  const mySeq = state.ptySeq;
  state.ptyTarget = `${node}|${pane}`;
  if (!isRetry) state.ptyRetries = 0;
  if (!window.Terminal || !window.FitAddon) {
    setAgentMode("snap", t("xtermFail"));
    return;
  }
  await Promise.race([
    ensureTerminalFonts(),
    new Promise((r) => setTimeout(r, 3500)),
  ]);
  if (mySeq !== state.ptySeq || !state.activeAgent || state.activeAgent.node !== node || state.activeAgent.pane !== pane) {
    return;
  }
  const isMobile = window.innerWidth < 640;
  const term = new window.Terminal({
    fontSize: isMobile ? 11.5 : 13,
    fontFamily: '"SF Mono", Menlo, Monaco, Consolas, "Symbols Nerd Font Mono", "Topos Symbols 1", "Topos Symbols 2", "Apple Symbols", "Segoe UI Symbol", "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", "Apple Color Emoji", monospace',
    customGlyphs: true,
    cursorBlink: true,
    scrollback: 2000,
    smoothScrollDuration: 90,
    fastScrollSensitivity: 4,
    linkHandler: {
      allowNonHttpProtocols: true,
      activate(_ev, uri) {
        if (!uri) return;
        if (/^file:\/\//i.test(uri)) {
          // RFC 8089 file:// URIs may include a hostname (e.g. file://mac.lan/Users/... or file://localhost/...)
          let p = "";
          try {
            p = new URL(uri).pathname || "";
          } catch {
            p = uri.replace(/^file:\/\/[^/]*/i, "");
          }
          if (/^\/[A-Za-z]:\//.test(p)) p = p.slice(1);
          try { p = decodeURIComponent(p); } catch {}
          p = p.replace(/#L?\d+(?:-L?\d+)?$/i, "");
          if (p) openRemotePathPreview(node, p);
          return;
        }
        // Bare local paths emitted in OSC 8 hyperlinks by Codex/Claude (e.g. /Users/... or C:\...)
        if (/^\/(?:Users|home|tmp|var|opt|mnt|Volumes|workspace|data|srv|root)\//i.test(uri) || /^[A-Za-z]:[\\/]/.test(uri)) {
          let p = uri;
          try { p = decodeURIComponent(p); } catch {}
          p = p.replace(/#L?\d+(?:-L?\d+)?$/i, "");
          if (p) openRemotePathPreview(node, p);
          return;
        }
        if (/^https?:\/\//i.test(uri)) {
          window.open(uri, "_blank", "noopener,noreferrer");
        }
      },
    },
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
  if (term.textarea) {
    term.textarea.setAttribute("autocomplete", "off");
    term.textarea.setAttribute("autocorrect", "off");
    term.textarea.setAttribute("autocapitalize", "off");
    term.textarea.setAttribute("spellcheck", "false");
  }
  state.xterm = term;
  state.fitAddon = fit;

  requestAnimationFrame(() => {
    if (mySeq !== state.ptySeq || !state.activeAgent || state.activeAgent.node !== node || state.activeAgent.pane !== pane) {
      try { term.dispose(); } catch {}
      return;
    }
    if (isPTYViewportSafe()) {
      const dims = fit.proposeDimensions?.();
      if (dims && dims.cols >= 24 && dims.rows >= 12) {
        try { fit.fit(); } catch {}
      }
    }
    const cols = Math.max(40, term.cols || 100);
    const rows = Math.max(12, term.rows || 28);
    state.lastPTYCols = cols;
    state.lastPTYRows = rows;
    const proto = location.protocol === "https:" ? "wss:" : "ws:";
    const wsUrl = `${proto}//${location.host}/ws/term?node=${encodeURIComponent(node)}&target=${encodeURIComponent(pane)}&cols=${cols}&rows=${rows}`;
    const ws = new WebSocket(wsUrl);
    state.termWS = ws;

    term.onData((data) => {
      if (mySeq !== state.ptySeq) return;
      if (ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({ type: "in", data }));
      }
    });

    // Forward Ctrl+Enter (CSI-u) and Alt+M cleanly from physical keyboards in browser
    term.attachCustomKeyEventHandler((ev) => {
      if (mySeq !== state.ptySeq) return true;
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
      if (mySeq !== state.ptySeq) {
        ws._intentional = true;
        try { ws.close(); } catch {}
        return;
      }
      state.ptyRetries = 0;
      if ($("#m-upload-status")?.textContent === t("ptyReconnecting")) setUploadStatus("");
      const isTouch = window.matchMedia && window.matchMedia("(pointer: coarse)").matches;
      if (!isTouch) term.focus();
      fitAndSendPTYResize({ forceSend: true });
    };

    ws.onmessage = (ev) => {
      if (mySeq !== state.ptySeq) return;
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
      if (ws._intentional || mySeq !== state.ptySeq) return;
      if (state.activeAgent && state.agentMode === "pty") {
        schedulePTYReconnect(node, pane);
      }
    };

    state.resizeObserver = new ResizeObserver(() => {
      fitAndSendPTYResize();
    });
    state.resizeObserver.observe(host);

    // Silky rAF-coalesced wheel & iOS-momentum touch scrolling for both normal & alternate-screen TUIs
    let wheelAcc = 0;
    let pendingAltDir = 0;
    let pendingAltTicks = 0;
    let altFlushTimer = null;
    let lastAltFlushAt = 0;

    const flushAltWheel = () => {
      altFlushTimer = null;
      if (!pendingAltTicks || !pendingAltDir || !state.xterm) return;
      const dir = pendingAltDir;
      const ticks = Math.min(10, pendingAltTicks);
      pendingAltTicks = 0;
      lastAltFlushAt = performance.now();
      const midC = Math.max(2, Math.floor((state.xterm.cols || 80) / 2));
      const midR = Math.max(2, Math.floor((state.xterm.rows || 24) / 2));
      sendPTYWheel(dir, ticks, midC, midR);
    };

    const queueAltWheel = (dir, ticks) => {
      if (!ticks || !dir) return;
      if (pendingAltDir && pendingAltDir !== dir) {
        pendingAltTicks = 0;
      }
      pendingAltDir = dir;
      pendingAltTicks = Math.min(16, pendingAltTicks + ticks);
      const elapsed = performance.now() - lastAltFlushAt;
      if (elapsed >= 28 && !altFlushTimer) {
        flushAltWheel();
      } else if (!altFlushTimer) {
        altFlushTimer = setTimeout(flushAltWheel, Math.max(8, 28 - elapsed));
      }
    };

    const isAltBuffer = () => state.xterm?.buffer?.active?.type === "alternate";
    const scrollNormalPx = (deltaPx) => {
      const vp = host.querySelector(".xterm-viewport");
      if (!vp) return false;
      const prev = vp.scrollTop;
      vp.scrollTop = prev + deltaPx;
      return Math.abs(vp.scrollTop - prev) > 0.2;
    };

    const onWheel = (e) => {
      if (!state.xterm || !isAltBuffer()) return; // normal buffer uses native 120Hz trackpad inertia
      e.preventDefault();
      e.stopPropagation();
      const px = e.deltaMode === 1 ? e.deltaY * 24 : e.deltaMode === 2 ? e.deltaY * 240 : e.deltaY;
      if (wheelAcc !== 0 && Math.sign(px) !== Math.sign(wheelAcc)) wheelAcc = 0;
      wheelAcc += px;
      const step = 18;
      if (Math.abs(wheelAcc) >= step) {
        const ticks = Math.min(8, Math.trunc(Math.abs(wheelAcc) / step));
        const dir = wheelAcc < 0 ? -1 : 1;
        wheelAcc -= Math.sign(wheelAcc) * ticks * step;
        queueAltWheel(dir, ticks);
      }
    };

    let touchY = null;
    let touchX = null;
    let touchAxis = ""; // "v" | "h" | ""
    let touchAcc = 0;
    let touchSamples = []; // { y, t }
    let momentumRaf = 0;
    const cancelMomentum = () => {
      if (momentumRaf) { cancelAnimationFrame(momentumRaf); momentumRaf = 0; }
    };

    const onTouchStart = (e) => {
      cancelMomentum();
      if (e.touches.length === 1) {
        touchY = e.touches[0].clientY;
        touchX = e.touches[0].clientX;
        touchAxis = "";
        touchAcc = 0;
        touchSamples = [{ y: touchY, t: performance.now() }];
      } else {
        touchY = null;
        touchSamples = [];
      }
    };

    const applyTouchDelta = (dy) => {
      if (!state.xterm) return false;
      if (!isAltBuffer()) {
        // Finger down (dy > 0) = scroll up into history (scrollTop decreases)
        return scrollNormalPx(-dy);
      }
      if (touchAcc !== 0 && Math.sign(dy) !== Math.sign(touchAcc)) touchAcc = 0;
      touchAcc += dy;
      const step = 16;
      if (Math.abs(touchAcc) >= step) {
        const ticks = Math.min(6, Math.trunc(Math.abs(touchAcc) / step));
        const dir = touchAcc > 0 ? -1 : 1;
        touchAcc -= Math.sign(touchAcc) * ticks * step;
        queueAltWheel(dir, ticks);
      }
      return true;
    };

    const onTouchMove = (e) => {
      if (touchY === null || e.touches.length !== 1) return;
      const y = e.touches[0].clientY;
      const x = e.touches[0].clientX;
      if (!touchAxis) {
        const adx = Math.abs(x - (touchX ?? x));
        const ady = Math.abs(y - touchY);
        if (adx > 8 || ady > 8) touchAxis = ady >= adx * 0.7 ? "v" : "h";
      }
      if (touchAxis === "h") return;
      e.preventDefault();
      const dy = y - touchY;
      touchY = y;
      const now = performance.now();
      touchSamples.push({ y, t: now });
      while (touchSamples.length > 2 && now - touchSamples[0].t > 95) touchSamples.shift();
      applyTouchDelta(dy);
    };

    const onTouchEnd = () => {
      const now = performance.now();
      while (touchSamples.length > 2 && now - touchSamples[0].t > 95) touchSamples.shift();
      let vel = 0; // px / ms
      if (touchAxis !== "h" && touchSamples.length >= 2) {
        const first = touchSamples[0];
        const last = touchSamples[touchSamples.length - 1];
        const dt = last.t - first.t;
        if (dt >= 8 && now - last.t < 75) {
          vel = Math.max(-4.5, Math.min(4.5, (last.y - first.y) / dt));
        }
      }
      touchY = null;
      touchX = null;
      touchAxis = "";
      touchSamples = [];
      if (Math.abs(vel) > 0.25) {
        let prevT = performance.now();
        const stepMomentum = (ts) => {
          const dt = Math.max(4, Math.min(34, ts - prevT));
          prevT = ts;
          const moved = applyTouchDelta(vel * dt);
          const friction = isAltBuffer() ? 0.925 : 0.945;
          vel *= Math.pow(friction, dt / 16.67);
          if (moved && Math.abs(vel) > 0.06 && state.xterm) {
            momentumRaf = requestAnimationFrame(stepMomentum);
          } else {
            momentumRaf = 0;
            touchAcc = 0;
          }
        };
        momentumRaf = requestAnimationFrame(stepMomentum);
      } else {
        touchAcc = 0;
      }
    };

    host.addEventListener("wheel", onWheel, { capture: true, passive: false });
    host.addEventListener("touchstart", onTouchStart, { passive: true });
    host.addEventListener("touchmove", onTouchMove, { passive: false });
    host.addEventListener("touchend", onTouchEnd, { passive: true });
    host.addEventListener("touchcancel", onTouchEnd, { passive: true });
    state.termCleanup = () => {
      cancelMomentum();
      clearTimeout(altFlushTimer);
      altFlushTimer = null;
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
  // Dismiss any overlapping preview/files drawers so the target terminal is always visible
  if ($("#preview-modal") && !$("#preview-modal").classList.contains("hidden")) closeArtifactPreview();
  if ($("#files-modal") && !$("#files-modal").classList.contains("hidden")) hideModal($("#files-modal"));

  const prev = state.activeAgent;
  if (prev && (prev.node !== node || prev.pane !== pane)) {
    stopSnapPoll();
    teardownPTY();
  }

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

async function tryDirectUploadFile(node, file, onProgress) {
  if (location.protocol !== "http:") return null;
  const fname = file.name || "upload.bin";
  let info = null;
  try {
    info = await api(`/api/nodes/${encodeURIComponent(node)}/direct-upload-url?${new URLSearchParams({ filename: fname }).toString()}`);
  } catch {
    return null;
  }
  const directUrl = info?.direct_upload_url || "";
  if (!directUrl) return null;
  let baseDirect = "";
  try { baseDirect = new URL(directUrl).origin; } catch {}
  if (!baseDirect) return null;
  const reachable = await checkDirectReachable(node, baseDirect);
  if (!reachable) return null;

  return await new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest();
    const t0 = performance.now();
    xhr.open("POST", directUrl, true);
    xhr.setRequestHeader("Content-Type", file.type || "application/octet-stream");
    xhr.upload.onprogress = (ev) => {
      if (!onProgress || !ev.lengthComputable || ev.total <= 0) return;
      const pct = Math.min(99, Math.round((ev.loaded / ev.total) * 100));
      const sec = Math.max(0.05, (performance.now() - t0) / 1000);
      const bps = ev.loaded / sec;
      onProgress(pct, bps);
    };
    xhr.onload = () => {
      if (xhr.status >= 200 && xhr.status < 300) {
        try {
          const data = JSON.parse(xhr.responseText || "{}");
          const sec = Math.max(0.001, (performance.now() - t0) / 1000);
          resolve({ ...data, _mode: "p2p", _bps: (data.size || file.size || 0) / sec });
        } catch {
          reject(new Error("invalid direct upload response"));
        }
      } else {
        reject(new Error(xhr.responseText?.trim() || `HTTP ${xhr.status}`));
      }
    };
    xhr.onerror = () => {
      directReachCache.delete(node);
      resolve(null); // allow seamless fallback to Hub relay
    };
    xhr.onabort = () => resolve(null);
    xhr.send(file);
  });
}

function fmtSpeedBps(bps) {
  if (!bps || bps <= 0) return "";
  if (bps >= 1024 * 1024) return `${(bps / (1024 * 1024)).toFixed(1)} MB/s`;
  return `${Math.max(1, Math.round(bps / 1024))} KB/s`;
}

async function uploadImageFiles(files) {
  const list = Array.from(files || []).filter(Boolean);
  if (!state.activeAgent || list.length === 0) return;

  const btn = $("#m-img-btn");
  if (btn) { btn.disabled = true; btn.innerHTML = SVG_SPIN; }

  const node = state.activeAgent.node;
  let uploadedCount = 0;
  let totalBytes = 0;
  let lastPath = "";
  let lastErr = "";
  let lastMode = "";
  let lastBps = 0;

  try {
    for (let i = 0; i < list.length; i++) {
      const file = list[i];
      if (file.size > 2 * 1024 * 1024 * 1024) {
        lastErr = `${file.name || "file"}: ${t("uploadTooLarge")}`;
        continue;
      }
      const prefix = list.length > 1 ? `(${i + 1}/${list.length}) ` : "";
      setUploadStatus(`${prefix}${t("uploadingImg")} ${file.name || ""}`.trim(), false);

      let res = null;
      try {
        res = await tryDirectUploadFile(node, file, (pct, bps) => {
          const spd = fmtSpeedBps(bps);
          setUploadStatus(`${prefix}P2P ${pct}%${spd ? " · " + spd : ""} · ${file.name || ""}`.trim(), false);
        });
      } catch (directErr) {
        // Explicit server rejection (e.g. 413 / 403) shouldn't silently fall back unless small enough
        if (file.size > 50 * 1024 * 1024) {
          lastErr = `${file.name || "file"}: ${directErr.message}`;
          continue;
        }
      }

      if (!res) {
        if (file.size > 50 * 1024 * 1024) {
          lastErr = `${file.name || "file"}: ${t("uploadTooLarge")}`;
          continue;
        }
        const t0 = performance.now();
        const dataUrl = await new Promise((resolve, reject) => {
          const reader = new FileReader();
          reader.onload = () => resolve(String(reader.result || ""));
          reader.onerror = () => reject(new Error("file read failed"));
          reader.readAsDataURL(file);
        });
        res = await api(`/api/agents/${encodeURIComponent(node)}/upload`, {
          method: "POST",
          body: JSON.stringify({
            filename: file.name || `file-${i + 1}.bin`,
            data_b64: dataUrl,
          }),
        });
        const sec = Math.max(0.001, (performance.now() - t0) / 1000);
        res._mode = "relay";
        res._bps = (res.size || file.size || 0) / sec;
      }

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
        lastMode = res._mode || "";
        lastBps = res._bps || 0;
      }
    }

    const inp = $("#m-prompt-input");
    if (inp && uploadedCount > 0) {
      autoGrowPrompt();
      inp.focus();
      keepCaretVisible(inp);
    }

    const sizeTxt = fmtBytes(totalBytes);
    const modeTxt = lastMode === "p2p" ? "P2P" : (lastMode === "relay" ? (state.lang === "zh" ? "中转" : "Relay") : "");
    const spdTxt = lastBps > 0 ? fmtSpeedBps(lastBps) : "";
    const meta = [sizeTxt, modeTxt, spdTxt].filter(Boolean).join(" · ");
    if (uploadedCount > 1) {
      setUploadStatus(`${t("uploadMultiOk").replace("{n}", String(uploadedCount))} (${meta})${lastErr ? " · " + lastErr : ""}`, !!lastErr);
    } else if (uploadedCount === 1) {
      setUploadStatus(`${t("uploadOk")}${lastPath} (${meta})`, false);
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
  const files = [];
  for (const item of items) {
    if (item.kind === "file") {
      const f = item.getAsFile();
      if (f) files.push(f);
    }
  }
  if (files.length) {
    e.preventDefault();
    await uploadImageFiles(files);
  }
});

// Support dragging & dropping any file directly onto the terminal drawer
const agentModalSheet = $("#agent-modal .modal-sheet");
if (agentModalSheet) {
  agentModalSheet.addEventListener("dragover", (e) => {
    if (e.dataTransfer?.types && Array.from(e.dataTransfer.types).includes("Files")) {
      e.preventDefault();
      e.dataTransfer.dropEffect = "copy";
    }
  });
  agentModalSheet.addEventListener("drop", async (e) => {
    const files = Array.from(e.dataTransfer?.files || []);
    if (!files.length || !state.activeAgent) return;
    e.preventDefault();
    await uploadImageFiles(files);
  });
}

// Keep Agent modal pinned cleanly above the mobile virtual keyboard and re-fit xterm.js
let vvBaselineHeight = window.innerHeight;
let vvLastWidth = window.innerWidth;
function syncVisualViewport() {
  const vv = window.visualViewport;
  const h = vv ? vv.height : window.innerHeight;
  const w = vv ? vv.width : window.innerWidth;
  const top = vv ? vv.offsetTop : 0;
  if (Math.abs(w - vvLastWidth) > 80) {
    vvLastWidth = w;
    vvBaselineHeight = h;
  } else if (h > vvBaselineHeight) {
    vvBaselineHeight = h;
  }
  const pvOpen = $("#preview-modal") && !$("#preview-modal").classList.contains("hidden");
  const kbOpen = !pvOpen && w < 720 && (vvBaselineHeight - h > 120);

  document.documentElement.style.setProperty("--vvh", `${Math.round(h)}px`);
  document.documentElement.style.setProperty("--vv-top", `${Math.round(top)}px`);
  const modal = $("#agent-modal");
  if (modal) modal.classList.toggle("kb-open", kbOpen);

  if (state.activeAgent && state.agentMode === "pty" && state.fitAddon && state.xterm) {
    requestAnimationFrame(() => fitAndSendPTYResize());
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

document.querySelectorAll("#m-quick-keys button[data-key], #m-quick-keys button[data-scroll]").forEach((btn) => {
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
          if (state.xterm && !(window.matchMedia && window.matchMedia("(pointer: coarse)").matches)) state.xterm.focus();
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
    const activeKey = `${state.activeAgent.node}|${state.activeAgent.pane}`;
    if (state.agentMode === "pty" && state.termWS && state.termWS.readyState === WebSocket.OPEN && state.ptyTarget === activeKey) {
      const seq = btn.dataset.seq
        .replace(/\\r/g, "\r")
        .replace(/\\t/g, "\t")
        .replace(/\\u001b/g, "\x1b")
        .replace(/\\u0003/g, "\x03");
      state.termWS.send(JSON.stringify({ type: "in", data: seq }));
      if (state.xterm && !(window.matchMedia && window.matchMedia("(pointer: coarse)").matches)) state.xterm.focus();
      return;
    }
    await api(`/api/agents/${encodeURIComponent(state.activeAgent.node)}/keys`, {
      method: "POST",
      body: JSON.stringify({ target: state.activeAgent.pane, keys: [btn.dataset.key] }),
    });
  };
});

const promptInputEl = $("#m-prompt-input");
let promptMirrorEl = null;
let promptLastHeight = 38;

function ensurePromptMirror() {
  if (promptMirrorEl || !promptInputEl) return promptMirrorEl;
  const m = document.createElement("div");
  m.setAttribute("aria-hidden", "true");
  m.style.cssText = "position:fixed;top:-9999px;left:-9999px;visibility:hidden;pointer-events:none;white-space:pre-wrap;word-wrap:break-word;overflow-wrap:break-word;box-sizing:border-box;";
  document.body.appendChild(m);
  promptMirrorEl = m;
  return m;
}

function syncMirrorStyles(el, m) {
  const cs = getComputedStyle(el);
  m.style.width = `${el.clientWidth}px`;
  m.style.font = cs.font;
  m.style.fontSize = cs.fontSize;
  m.style.lineHeight = cs.lineHeight;
  m.style.letterSpacing = cs.letterSpacing;
  m.style.padding = cs.padding;
  m.style.borderWidth = cs.borderWidth;
  m.style.borderStyle = cs.borderStyle;
}

// Measure height using an off-screen mirror so the live <textarea> is NEVER collapsed or reflowed mid-typing,
// preserving Android/iOS English & CJK IME composition and native tap-to-position cursor.
function autoGrowPrompt() {
  if (!promptInputEl) return;
  const maxH = 132;
  const minH = 38;
  const m = ensurePromptMirror();
  if (!m || promptInputEl.clientWidth <= 0) return;

  syncMirrorStyles(promptInputEl, m);
  const val = promptInputEl.value;
  m.textContent = val ? (val.endsWith("\n") ? val + "\u200b" : val) : "\u200b";
  const measured = Math.ceil(m.scrollHeight);
  const nextH = Math.max(minH, Math.min(maxH, measured));
  const wantOverflow = measured > maxH ? "auto" : "hidden";

  if (promptInputEl.style.overflowY !== wantOverflow) {
    promptInputEl.style.overflowY = wantOverflow;
  }
  if (Math.abs(nextH - promptLastHeight) >= 2) {
    promptLastHeight = nextH;
    promptInputEl.style.height = `${nextH}px`;
    if (state.activeAgent && state.agentMode === "pty" && state.fitAddon && state.xterm) {
      requestAnimationFrame(() => fitAndSendPTYResize());
    }
  }
}

// Track caret accurately across soft-wrapped lines without ever fighting native tap cursor placement
function keepCaretVisible(el) {
  if (!el || el.scrollHeight <= el.clientHeight + 2) return;
  const m = ensurePromptMirror();
  if (!m || el.clientWidth <= 0) return;
  const pos = el.selectionStart ?? el.value.length;
  syncMirrorStyles(el, m);
  m.textContent = el.value.slice(0, pos);
  const marker = document.createElement("span");
  marker.textContent = "\u200b";
  m.appendChild(marker);
  const lh = parseFloat(getComputedStyle(el).lineHeight) || 21;
  const caretY = marker.offsetTop;
  if (caretY < el.scrollTop + 4) {
    el.scrollTop = Math.max(0, caretY - 6);
  } else if (caretY + lh > el.scrollTop + el.clientHeight - 4) {
    el.scrollTop = caretY + lh - el.clientHeight + 8;
  }
}

if (promptInputEl) {
  promptInputEl.addEventListener("input", (e) => {
    autoGrowPrompt();
    if (!e.isComposing) keepCaretVisible(promptInputEl);
  });
  promptInputEl.addEventListener("compositionend", () => {
    autoGrowPrompt();
    keepCaretVisible(promptInputEl);
  });
  promptInputEl.addEventListener("focus", () => {
    setTimeout(() => syncVisualViewport(), 120);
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

  const activeKey = `${state.activeAgent.node}|${state.activeAgent.pane}`;
  // If the input box is empty (user typed directly inside xterm.js), tapping Send submits Enter!
  if (!text.trim()) {
    if (state.agentMode === "pty") {
      if (state.termWS && state.termWS.readyState === WebSocket.OPEN && state.ptyTarget === activeKey) {
        state.termWS.send(JSON.stringify({ type: "in", data: "\r" }));
        if (state.xterm && !(window.matchMedia && window.matchMedia("(pointer: coarse)").matches)) state.xterm.focus();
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
    if (state.termWS && state.termWS.readyState === WebSocket.OPEN && state.ptyTarget === activeKey) {
      const ws = state.termWS;
      const cleanText = text.replace(/\r\n/g, "\n").replace(/[\r\n]+$/, "");
      const hasImgPath = /\.topos[\\/]uploads[\\/]|\.(png|jpe?g|webp|gif|heic|bmp)\b/i.test(cleanText);
      const activeAg = state.fleet
        .flatMap((n) => n.agents || [])
        .find((a) => a.node_name === state.activeAgent.node && a.pane_id === state.activeAgent.pane);
      const isTUI = !!(activeAg && activeAg.agent && activeAg.agent !== "shell");
      // Coding-agent TUIs (Codex / Claude Code / agy) enable DECSET 2004 bracketed paste;
      // wrapping multi-char text in bracketed paste bypasses Codex's PasteBurst detector,
      // which otherwise swallows a fast follow-up Enter (\r) as a newline.
      const useBracketed = cleanText.length > 1 && (state.xterm?.modes?.bracketedPasteMode === true || isTUI);
      const payload = useBracketed ? `\x1b[200~${cleanText}\x1b[201~` : cleanText;
      const enterDelay = hasImgPath
        ? 380
        : (isTUI ? (cleanText.includes("\n") || cleanText.length > 40 ? 320 : 260) : 100);
      ws.send(JSON.stringify({ type: "in", data: payload }));
      setTimeout(() => {
        if (ws.readyState === WebSocket.OPEN && state.ptyTarget === activeKey) {
          ws.send(JSON.stringify({ type: "in", data: "\r" }));
        }
      }, enterDelay);
      if (state.xterm && !(window.matchMedia && window.matchMedia("(pointer: coarse)").matches)) state.xterm.focus();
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
    else if (ev.data === "prefs") loadUIPrefs().catch(() => {});
    else if (ev.data === "usage") loadUsageSummary().catch(() => {});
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

const directReachCache = new Map(); // node -> { url, ok, at }
document.addEventListener("visibilitychange", () => {
  if (!document.hidden) directReachCache.clear();
});
window.addEventListener("online", () => {
  directReachCache.clear();
});

async function checkDirectReachable(node, baseDirectURL, { force = false } = {}) {
  if (!baseDirectURL || location.protocol !== "http:") return false;
  if (!force) {
    const cached = directReachCache.get(node);
    const ttl = cached && cached.ok ? 60000 : 4000;
    if (cached && cached.url === baseDirectURL && Date.now() - cached.at < ttl) {
      return cached.ok;
    }
  }
  const pingURL = `${baseDirectURL.replace(/\/+$/, "")}/direct/ping`;
  let ok = false;
  // Two quick attempts so freshly toggled mobile EasyTier route convergence doesn't prematurely drop to relay
  for (let attempt = 0; attempt < 2 && !ok; attempt++) {
    if (attempt > 0) await new Promise((r) => setTimeout(r, 550));
    try {
      const ctrl = new AbortController();
      const timer = setTimeout(() => ctrl.abort(), 2200);
      const resp = await fetch(pingURL, {
        method: "GET",
        mode: "cors",
        cache: "no-store",
        signal: ctrl.signal,
      });
      clearTimeout(timer);
      ok = resp.ok;
    } catch {
      ok = false;
    }
  }
  directReachCache.set(node, { url: baseDirectURL, ok, at: Date.now() });
  return ok;
}

async function resolveBestMediaURLs(node, filePath, { force = false } = {}) {
  const fallbackUrl = nodeFileURL(node, filePath, false);
  const fallbackDl = nodeFileURL(node, filePath, true);
  if (location.protocol !== "http:") {
    return { url: fallbackUrl, streamUrl: "", probeUrl: "", dlUrl: fallbackDl, direct: false, fallbackUrl, fallbackDl };
  }
  // Always ask Hub first for the freshest signed direct_url (avoids stale ports in state.fleet)
  try {
    const res = await api(`/api/nodes/${encodeURIComponent(node)}/direct-url?${new URLSearchParams({ path: filePath }).toString()}`);
    if (res && res.direct_url) {
      let baseDirect = "";
      try { baseDirect = new URL(res.direct_url).origin; } catch {}
      const reachable = baseDirect ? await checkDirectReachable(node, baseDirect, { force }) : false;
      if (reachable) {
        return {
          url: res.direct_url,
          streamUrl: res.stream_url || "",
          probeUrl: res.probe_url || "",
          dlUrl: res.download_url || res.direct_url,
          direct: true,
          fallbackUrl,
          fallbackDl,
        };
      }
    }
  } catch {}
  return { url: fallbackUrl, streamUrl: "", probeUrl: "", dlUrl: fallbackDl, direct: false, fallbackUrl, fallbackDl };
}

function nodeFileURL(node, filePath, download = false) {
  const qs = new URLSearchParams({ path: filePath });
  if (download) qs.set("download", "1");
  return `/api/nodes/${encodeURIComponent(node)}/file?${qs.toString()}`;
}

// Path-hierarchical file URL so HTML artifacts resolve relative <img>/<link>/<script> assets natively
function nodeFSURL(node, filePath) {
  const norm = String(filePath || "").replace(/\\/g, "/");
  const trimmed = norm.startsWith("/") ? norm.slice(1) : norm;
  const encoded = trimmed.split("/").map((seg) => encodeURIComponent(seg)).join("/");
  return `/api/fs/${encodeURIComponent(node)}/${encoded}`;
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

let activeVideoCleanup = null;

function stopPreviewMedia() {
  if (typeof activeVideoCleanup === "function") {
    try { activeVideoCleanup(); } catch {}
    activeVideoCleanup = null;
  }
  const stage = $("#pv-stage");
  if (!stage) return;
  stage.querySelectorAll("video, audio").forEach((m) => {
    try { m.pause(); m.removeAttribute("src"); m.load(); } catch {}
  });
}

function fmtMediaTime(sec) {
  const s = Math.max(0, Math.floor(Number(sec) || 0));
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  const r = s % 60;
  const mm = String(m).padStart(2, "0");
  const ss = String(r).padStart(2, "0");
  return h > 0 ? `${h}:${mm}:${ss}` : `${mm}:${ss}`;
}

function fmtBitrateMbps(bps) {
  const b = Number(bps || 0);
  if (!b) return "";
  if (b >= 1_000_000) return `${(b / 1_000_000).toFixed(1)} Mbps`;
  return `${Math.round(b / 1000)} kbps`;
}

function closeArtifactPreview() {
  stopPreviewMedia();
  hideModal($("#preview-modal"));
  const stage = $("#pv-stage");
  if (stage) setTimeout(() => { if ($("#preview-modal")?.classList.contains("hidden")) stage.innerHTML = ""; }, 420);
  if (state.activeAgent && state.agentMode === "pty") {
    setTimeout(() => fitAndSendPTYResize(), 120);
  }
}

async function renderPreviewStage() {
  const stage = $("#pv-stage");
  const entry = previewState.entries[previewState.idx];
  if (!stage || !entry) return;
  stopPreviewMedia();

  const url = nodeFileURL(previewState.node, entry.path, false);
  const dlUrl = nodeFileURL(previewState.node, entry.path, true);
  const fmtSub = (modeTag = "") => {
    const parts = [previewState.node];
    if (modeTag) parts.push(modeTag);
    if (entry.size > 0) parts.push(fmtBytes(entry.size));
    parts.push(entry.rel_path || entry.path);
    return parts.join(" · ");
  };
  $("#pv-title").textContent = entry.name;
  $("#pv-sub").textContent = fmtSub();
  const dlBtn = $("#pv-download");
  if (dlBtn) {
    dlBtn.href = dlUrl;
    dlBtn.download = entry.name;
    dlBtn.textContent = t("artDownload");
  }
  const cpBtn = $("#pv-copy-path");
  if (cpBtn) {
    cpBtn.textContent = t("artCopyPath");
    cpBtn.onclick = async () => {
      const cur = previewState.entries[previewState.idx];
      if (!cur) return;
      try {
        await navigator.clipboard.writeText(cur.path);
        cpBtn.textContent = t("artCopied");
        setTimeout(() => { if ($("#pv-copy-path")) $("#pv-copy-path").textContent = t("artCopyPath"); }, 1400);
      } catch {}
    };
  }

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
    const wantDirect = !entry.size || entry.size > 512 * 1024 || /\.gif$/i.test(entry.name);
    let imgUrl = url;
    if (wantDirect) {
      const best = await resolveBestMediaURLs(previewState.node, entry.path);
      if (previewState.entries[previewState.idx] !== entry) return;
      imgUrl = best.url;
      if (best.direct) {
        $("#pv-sub").textContent = fmtSub("P2P");
        if (dlBtn) dlBtn.href = best.dlUrl;
      }
      if (!entry.size) {
        fetch(best.url, { method: "HEAD", mode: best.direct ? "cors" : "same-origin" }).then((r) => {
          const cl = Number(r.headers.get("Content-Length") || 0);
          if (cl > 0 && previewState.entries[previewState.idx] === entry) {
            entry.size = cl;
            $("#pv-sub").textContent = fmtSub(best.direct ? "P2P" : "");
          }
        }).catch(() => {});
      }
    }
    stage.innerHTML = `<img class="pv-img" src="${esc(imgUrl)}" alt="${esc(entry.name)}" />`;
    const img = stage.querySelector(".pv-img");
    if (img) {
      img.onclick = () => img.classList.toggle("zoomed");
      if (imgUrl !== url) {
        img.onerror = () => { img.onerror = null; img.src = url; };
      }
    }
    return;
  }

  if (entry.kind === "video") {
    stage.innerHTML = `<div class="muted">${t("artLoading")}</div>`;
    let best = await resolveBestMediaURLs(previewState.node, entry.path);
    if (previewState.entries[previewState.idx] !== entry) return;

    let probe = null;
    if (best.direct && best.probeUrl) {
      try {
        const pr = await fetch(best.probeUrl, { mode: "cors", cache: "no-store" });
        if (pr.ok) probe = await pr.json();
      } catch {}
      if (previewState.entries[previewState.idx] !== entry) return;
    }
    if (probe && probe.size > 0) {
      entry.size = probe.size;
    } else if (!entry.size) {
      try {
        const hr = await fetch(best.url, { method: "HEAD", mode: best.direct ? "cors" : "same-origin" });
        const cl = Number(hr.headers.get("Content-Length") || 0);
        if (cl > 0) entry.size = cl;
      } catch {}
      if (previewState.entries[previewState.idx] !== entry) return;
    }

    if (dlBtn && best.direct) dlBtn.href = best.dlUrl;

    let canTranscode = !!(best.direct && best.streamUrl && (probe ? probe.has_ffmpeg !== false : true));
    let origBitrate = Number(probe?.bitrate || 0);
    let origHeight = Number(probe?.height || 0);
    let totalDur = Number(probe?.duration || 0);

    // Pick smart initial quality: high-bitrate (>3.5 Mbps) or large (>30 MB) defaults to GPU 720p (~1.4 Mbps)
    const pickInitialQuality = () => {
      const savedPref = localStorage.getItem("topos_video_quality") || "";
      if (!canTranscode) return "orig";
      if (savedPref === "540p" || savedPref === "720p" || savedPref === "orig") return savedPref;
      if (origBitrate > 3_500_000 || entry.size > 30 * 1024 * 1024) return "720p";
      return "orig";
    };
    let quality = pickInitialQuality();

    const isZh = state.lang === "zh";
    const qualityLabel = (q) => {
      if (q === "540p") return isZh ? "540p 省流" : "540p";
      if (q === "720p") return isZh ? "720p 高清" : "720p";
      return isZh ? "原画" : "Original";
    };
    const qualityShort = (q) => {
      if (q === "540p" || q === "720p") return q;
      return isZh ? "原画" : "Orig";
    };

    stage.innerHTML = `
      <div class="vp-wrap" id="vp-wrap">
        <div class="vp-rot-box" id="vp-rot-box">
          <video class="vp-video" id="vp-video" playsinline webkit-playsinline preload="auto"></video>
          <div class="vp-top-hud">
            <div class="vp-badge" id="vp-mode-badge"><span class="vp-dot ${best.direct ? "" : "relay"}" id="vp-dot"></span><span id="vp-hud-mode"></span></div>
            <div class="vp-badge" id="vp-hud-meta"></div>
          </div>
          <div class="vp-center">
            <button type="button" class="vp-big-play hidden" id="vp-big-play" aria-label="Play"><svg viewBox="0 0 24 24"><polygon points="6 4 20 12 6 20 6 4"/></svg></button>
            <div class="vp-spinner hidden" id="vp-spinner">${SVG_SPIN}<span>${isZh ? "缓冲中..." : "Buffering..."}</span></div>
          </div>
          <div class="vp-seek-flash left" id="vp-flash-l">-10s</div>
          <div class="vp-seek-flash right" id="vp-flash-r">+10s</div>
          <div class="vp-controls" id="vp-controls">
            <div class="vp-scrub-hit" id="vp-scrub">
              <div class="vp-scrub-tip hidden" id="vp-scrub-tip">00:00</div>
              <div class="vp-scrub-track">
                <div class="vp-scrub-buf" id="vp-buf" style="width:0%"></div>
                <div class="vp-scrub-fill" id="vp-fill" style="width:0%"></div>
                <div class="vp-scrub-thumb" id="vp-thumb" style="left:0%"></div>
              </div>
            </div>
            <div class="vp-bar">
              <div class="vp-grp vp-grp-left">
                <button type="button" class="vp-btn" id="vp-play-btn" title="Play / Pause"></button>
                <button type="button" class="vp-btn" id="vp-back10" title="-10s">-10s</button>
                <button type="button" class="vp-btn" id="vp-fwd10" title="+10s">+10s</button>
              </div>
              <span class="vp-time" id="vp-time">00:00 / 00:00</span>
              <div class="vp-grp vp-grp-right">
                <button type="button" class="vp-btn" id="vp-speed">1x</button>
                <div class="vp-qual-menu ${canTranscode ? "" : "hidden"}" id="vp-qual-menu">
                  <button type="button" class="vp-btn active" id="vp-qual-btn"></button>
                  <div class="vp-qual-pop hidden" id="vp-qual-pop">
                    <button type="button" class="vp-qual-opt" data-vq="540p"><span>${isZh ? "540p 省流" : "540p Smooth"}</span><small>~0.9 Mbps</small></button>
                    <button type="button" class="vp-qual-opt" data-vq="720p"><span>${isZh ? "720p 高清" : "720p HD"}</span><small>~1.5 Mbps</small></button>
                    <button type="button" class="vp-qual-opt" data-vq="orig"><span>${isZh ? "原画直出" : "Original"}</span><small id="vp-orig-spec">${esc(fmtBitrateMbps(origBitrate) || (origHeight ? origHeight + "p" : "Raw"))}</small></button>
                  </div>
                </div>
                <button type="button" class="vp-btn" id="vp-mute" title="Mute"></button>
                <button type="button" class="vp-btn" id="vp-pip" title="Picture in Picture"><svg viewBox="0 0 24 24"><rect x="2" y="4" width="20" height="16" rx="2"/><rect x="12" y="11" width="8" height="6" rx="1" fill="currentColor" stroke="none"/></svg></button>
                <button type="button" class="vp-btn" id="vp-fs" title="Fullscreen"><svg viewBox="0 0 24 24"><polyline points="15 3 21 3 21 9"/><polyline points="9 21 3 21 3 15"/><line x1="21" y1="3" x2="14" y2="10"/><line x1="3" y1="21" x2="10" y2="14"/></svg></button>
              </div>
            </div>
          </div>
        </div>
      </div>`;

    const wrap = $("#vp-wrap");
    const vid = $("#vp-video");
    const controls = $("#vp-controls");
    const playBtn = $("#vp-play-btn");
    const bigPlay = $("#vp-big-play");
    const spinner = $("#vp-spinner");
    const scrub = $("#vp-scrub");
    const scrubTip = $("#vp-scrub-tip");
    const fillEl = $("#vp-fill");
    const bufEl = $("#vp-buf");
    const thumbEl = $("#vp-thumb");
    const timeEl = $("#vp-time");
    const speedBtn = $("#vp-speed");
    const muteBtn = $("#vp-mute");
    const pipBtn = $("#vp-pip");
    const fsBtn = $("#vp-fs");
    const qualMenu = $("#vp-qual-menu");
    const qualBtn = $("#vp-qual-btn");
    const qualPop = $("#vp-qual-pop");
    const modeBadge = $("#vp-mode-badge");
    const hudMode = $("#vp-hud-mode");
    const hudMeta = $("#vp-hud-meta");
    const dotEl = $("#vp-dot");

    const ICO_PLAY = `<svg viewBox="0 0 24 24"><polygon points="6 4 20 12 6 20 6 4" fill="currentColor" stroke="none"/></svg>`;
    const ICO_PAUSE = `<svg viewBox="0 0 24 24"><rect x="6" y="4" width="4" height="16" fill="currentColor" stroke="none"/><rect x="14" y="4" width="4" height="16" fill="currentColor" stroke="none"/></svg>`;
    const ICO_VOL = `<svg viewBox="0 0 24 24"><polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/><path d="M15.54 8.46a5 5 0 0 1 0 7.07"/><path d="M19.07 4.93a10 10 0 0 1 0 14.14"/></svg>`;
    const ICO_MUTE = `<svg viewBox="0 0 24 24"><polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/><line x1="23" y1="9" x2="17" y2="15"/><line x1="17" y1="9" x2="23" y2="15"/></svg>`;

    const speeds = [0.75, 1, 1.25, 1.5, 2];
    let speedIdx = 1;
    let seekBase = 0; // non-zero when live-transcoding with &ss=<sec>
    let isTranscoded = false;
    let dragging = false;
    let dragSec = 0;
    let idleTimer = null;
    let relayMode = !best.direct;
    let loadSeq = 0;
    let closed = false;

    const getCurTime = () => isTranscoded ? (seekBase + (vid.currentTime || 0)) : (vid.currentTime || 0);
    const getDuration = () => {
      if (totalDur > 0) return totalDur;
      if (Number.isFinite(vid.duration) && vid.duration > 0) return isTranscoded ? (seekBase + vid.duration) : vid.duration;
      return 0;
    };

    let retryingP2P = false;
    const syncHUD = () => {
      const modeTag = relayMode
        ? (isZh ? "流式中转" : "Stream Relay")
        : `P2P · ${qualityLabel(quality)}`;
      const hudTag = relayMode
        ? (isZh ? "流式中转 · 点此切 P2P" : "Relay · Retry P2P")
        : `P2P · ${qualityShort(quality)}`;
      $("#pv-sub").textContent = fmtSub(modeTag);
      if (hudMode && !retryingP2P) hudMode.textContent = hudTag;
      if (modeBadge) {
        modeBadge.classList.toggle("clickable", relayMode && location.protocol === "http:");
        modeBadge.title = relayMode ? (isZh ? "点击重新探测并热切换为 P2P 直连" : "Tap to retry P2P direct streaming") : "";
      }
      if (dotEl) dotEl.classList.toggle("relay", relayMode);
      if (qualMenu) qualMenu.classList.toggle("hidden", relayMode || !canTranscode);
      if (hudMeta) {
        const metaParts = [];
        if (origHeight) metaParts.push(`${origHeight}p`);
        if (origBitrate) metaParts.push(fmtBitrateMbps(origBitrate));
        if (entry.size > 0) metaParts.push(fmtBytes(entry.size));
        hudMeta.textContent = metaParts.join(" · ");
        hudMeta.classList.toggle("hidden", metaParts.length === 0);
      }
      if (qualBtn) qualBtn.textContent = qualityShort(quality);
      if (qualPop) {
        qualPop.querySelectorAll("[data-vq]").forEach((b) => {
          b.classList.toggle("active", b.dataset.vq === quality);
        });
      }
    };

    if (modeBadge) {
      modeBadge.onclick = async (e) => {
        if (!relayMode || retryingP2P || location.protocol !== "http:") return;
        e.stopPropagation();
        retryingP2P = true;
        if (hudMode) hudMode.textContent = isZh ? "正在探测 P2P..." : "Probing P2P...";
        bumpActivity();
        try {
          directReachCache.delete(previewState.node);
          const fresh = await resolveBestMediaURLs(previewState.node, entry.path, { force: true });
          if (closed || previewState.entries[previewState.idx] !== entry) return;
          if (fresh.direct) {
            best = fresh;
            if (!probe && best.probeUrl) {
              try {
                const pr = await fetch(best.probeUrl, { mode: "cors", cache: "no-store" });
                if (pr.ok) probe = await pr.json();
              } catch {}
            }
            if (closed || previewState.entries[previewState.idx] !== entry) return;
            if (probe) {
              if (probe.size > 0) entry.size = probe.size;
              origBitrate = Number(probe.bitrate || origBitrate);
              origHeight = Number(probe.height || origHeight);
              if (Number(probe.duration || 0) > 0) totalDur = Number(probe.duration);
              const origSpec = $("#vp-orig-spec");
              if (origSpec) origSpec.textContent = fmtBitrateMbps(origBitrate) || (origHeight ? origHeight + "p" : "Raw");
            }
            canTranscode = !!(best.direct && best.streamUrl && (probe ? probe.has_ffmpeg !== false : true));
            relayMode = false;
            if (dlBtn) dlBtn.href = best.dlUrl;
            const resumeSec = getCurTime();
            const targetQ = pickInitialQuality();
            retryingP2P = false;
            loadSource(targetQ, resumeSec);
            return;
          }
          if (hudMode) hudMode.textContent = isZh ? "P2P 暂不可达" : "P2P unreachable";
          setTimeout(() => {
            retryingP2P = false;
            if (!closed) syncHUD();
          }, 1600);
        } catch {
          retryingP2P = false;
          if (!closed) syncHUD();
        }
      };
    }

    const syncTimeline = () => {
      const dur = getDuration();
      const cur = dragging ? dragSec : Math.min(dur || 1e9, getCurTime());
      const pct = dur > 0 ? Math.max(0, Math.min(100, (cur / dur) * 100)) : 0;
      if (fillEl) fillEl.style.width = `${pct}%`;
      if (thumbEl) thumbEl.style.left = `${pct}%`;
      if (timeEl) timeEl.textContent = `${fmtMediaTime(cur)} / ${dur > 0 ? fmtMediaTime(dur) : "--:--"}`;
      if (bufEl && dur > 0 && vid.buffered && vid.buffered.length > 0) {
        const bEnd = (isTranscoded ? seekBase : 0) + vid.buffered.end(vid.buffered.length - 1);
        bufEl.style.width = `${Math.max(0, Math.min(100, (bEnd / dur) * 100))}%`;
      }
    };

    const syncPlayIcons = () => {
      const paused = vid.paused;
      if (playBtn) playBtn.innerHTML = paused ? ICO_PLAY : ICO_PAUSE;
      if (bigPlay) bigPlay.classList.toggle("hidden", !paused || !spinner.classList.contains("hidden"));
      if (paused) {
        clearTimeout(idleTimer);
        wrap?.classList.remove("idle");
      }
    };

    const syncMuteIcon = () => {
      if (muteBtn) muteBtn.innerHTML = (vid.muted || vid.volume === 0) ? ICO_MUTE : ICO_VOL;
    };

    const bumpActivity = () => {
      wrap?.classList.remove("idle");
      clearTimeout(idleTimer);
      if (!vid.paused && !dragging && (!qualPop || qualPop.classList.contains("hidden"))) {
        idleTimer = setTimeout(() => wrap?.classList.add("idle"), 4000);
      }
    };

    const setBuffering = (on) => {
      spinner?.classList.toggle("hidden", !on);
      if (on) bigPlay?.classList.add("hidden");
      else syncPlayIcons();
    };

    const loadSource = (nextQuality, startSec = 0) => {
      loadSeq++;
      quality = nextQuality;
      const useStream = !relayMode && canTranscode && (nextQuality === "540p" || nextQuality === "720p");
      isTranscoded = useStream;
      seekBase = useStream ? Math.max(0, startSec) : 0;
      let src = relayMode ? best.fallbackUrl : best.url;
      if (useStream) {
        src = `${best.streamUrl}&q=${encodeURIComponent(nextQuality)}`;
        if (seekBase > 0.25) src += `&ss=${seekBase.toFixed(2)}`;
      }
      setBuffering(true);
      syncHUD();
      vid.src = src;
      vid.playbackRate = speeds[speedIdx];
      if (!useStream && startSec > 0.25) {
        const onMeta = () => {
          try { vid.currentTime = startSec; } catch {}
          vid.play().catch(() => {});
        };
        vid.addEventListener("loadedmetadata", onMeta, { once: true });
      } else {
        vid.play().catch(() => {});
      }
      syncTimeline();
    };

    const seekTo = (targetSec) => {
      const dur = getDuration();
      const clamped = dur > 0 ? Math.max(0, Math.min(dur - 0.5, targetSec)) : Math.max(0, targetSec);
      if (isTranscoded) {
        loadSource(quality, clamped);
      } else {
        try { vid.currentTime = clamped; } catch {}
        syncTimeline();
      }
      bumpActivity();
    };

    const flashSkip = (delta) => {
      const el = delta < 0 ? $("#vp-flash-l") : $("#vp-flash-r");
      if (!el) return;
      el.textContent = delta < 0 ? `${delta}s` : `+${delta}s`;
      el.classList.add("show");
      setTimeout(() => el.classList.remove("show"), 550);
    };

    const togglePlay = () => {
      if (vid.paused) vid.play().catch(() => {});
      else vid.pause();
      bumpActivity();
    };

    // Prevent scrubber/controls from triggering lightbox swipe gestures & keep controls awake on interaction
    controls.addEventListener("touchstart", (e) => { e.stopPropagation(); bumpActivity(); }, { passive: true });
    controls.addEventListener("touchmove", (e) => e.stopPropagation(), { passive: true });
    controls.addEventListener("pointerdown", (e) => { e.stopPropagation(); bumpActivity(); });

    const posToSec = (clientX, clientY) => {
      const rect = scrub.getBoundingClientRect();
      const ratio = wrap.classList.contains("vp-rot-land")
        ? Math.max(0, Math.min(1, (clientY - rect.top) / Math.max(1, rect.height)))
        : Math.max(0, Math.min(1, (clientX - rect.left) / Math.max(1, rect.width)));
      const dur = getDuration();
      return { ratio, sec: dur * ratio };
    };
    const startDrag = (clientX, clientY) => {
      if (getDuration() <= 0) return;
      dragging = true;
      scrub.classList.add("dragging");
      const { ratio, sec } = posToSec(clientX, clientY);
      dragSec = sec;
      if (scrubTip) {
        scrubTip.textContent = fmtMediaTime(sec);
        scrubTip.style.left = `${ratio * 100}%`;
        scrubTip.classList.remove("hidden");
      }
      syncTimeline();
      bumpActivity();
    };
    const moveDrag = (clientX, clientY) => {
      if (!dragging) return;
      const { ratio, sec } = posToSec(clientX, clientY);
      dragSec = sec;
      if (scrubTip) {
        scrubTip.textContent = fmtMediaTime(sec);
        scrubTip.style.left = `${ratio * 100}%`;
      }
      syncTimeline();
    };
    const endDrag = () => {
      if (!dragging) return;
      dragging = false;
      scrub.classList.remove("dragging");
      scrubTip?.classList.add("hidden");
      seekTo(dragSec);
    };

    scrub.addEventListener("pointerdown", (e) => {
      e.stopPropagation();
      try { scrub.setPointerCapture(e.pointerId); } catch {}
      startDrag(e.clientX, e.clientY);
    });
    scrub.addEventListener("pointermove", (e) => { if (dragging) moveDrag(e.clientX, e.clientY); });
    scrub.addEventListener("pointerup", () => endDrag());
    scrub.addEventListener("pointercancel", () => endDrag());

    playBtn.onclick = togglePlay;
    bigPlay.onclick = togglePlay;
    $("#vp-back10").onclick = () => { flashSkip(-10); seekTo(getCurTime() - 10); };
    $("#vp-fwd10").onclick = () => { flashSkip(10); seekTo(getCurTime() + 10); };
    speedBtn.onclick = () => {
      speedIdx = (speedIdx + 1) % speeds.length;
      vid.playbackRate = speeds[speedIdx];
      speedBtn.textContent = `${speeds[speedIdx]}x`;
      bumpActivity();
    };
    muteBtn.onclick = () => { vid.muted = !vid.muted; syncMuteIcon(); bumpActivity(); };
    if (!document.pictureInPictureEnabled || typeof vid.requestPictureInPicture !== "function") {
      pipBtn.classList.add("hidden");
    } else {
      pipBtn.onclick = async () => {
        try {
          if (document.pictureInPictureElement) await document.exitPictureInPicture();
          else await vid.requestPictureInPicture();
        } catch {}
      };
    }
    const ICO_FS_ENTER = `<svg viewBox="0 0 24 24"><polyline points="15 3 21 3 21 9"/><polyline points="9 21 3 21 3 15"/><line x1="21" y1="3" x2="14" y2="10"/><line x1="3" y1="21" x2="10" y2="14"/></svg>`;
    const ICO_FS_EXIT = `<svg viewBox="0 0 24 24"><polyline points="4 14 10 14 10 20"/><polyline points="20 10 14 10 14 4"/><line x1="14" y1="10" x2="21" y2="3"/><line x1="3" y1="21" x2="10" y2="14"/></svg>`;

    const isVideoLandscape = () => {
      if (vid.videoWidth > 0 && vid.videoHeight > 0) return vid.videoWidth >= vid.videoHeight;
      if (probe?.width > 0 && probe?.height > 0) return Number(probe.width) >= Number(probe.height);
      return true;
    };
    const isFSActive = () => !!(document.fullscreenElement || document.webkitFullscreenElement || wrap.classList.contains("vp-pseudo-fs"));
    const syncFSIcon = () => { if (fsBtn) fsBtn.innerHTML = isFSActive() ? ICO_FS_EXIT : ICO_FS_ENTER; };
    const exitLandscapeFS = () => {
      wrap.classList.remove("vp-rot-land", "vp-pseudo-fs");
      try { screen.orientation?.unlock?.(); } catch {}
      syncFSIcon();
    };
    const onFSChange = () => {
      if (!document.fullscreenElement && !document.webkitFullscreenElement) {
        exitLandscapeFS();
      } else {
        syncFSIcon();
      }
    };
    const onRotResize = () => {
      // If device physically rotates into real landscape while CSS fallback rotation is active, drop CSS rotation
      if (wrap.classList.contains("vp-rot-land") && window.innerWidth > window.innerHeight) {
        wrap.classList.remove("vp-rot-land");
      }
    };
    document.addEventListener("fullscreenchange", onFSChange);
    document.addEventListener("webkitfullscreenchange", onFSChange);
    window.addEventListener("resize", onRotResize);

    fsBtn.onclick = async () => {
      if (isFSActive()) {
        exitLandscapeFS();
        if (document.fullscreenElement) {
          document.exitFullscreen().catch(() => {});
        } else if (document.webkitFullscreenElement && document.webkitExitFullscreen) {
          try { document.webkitExitFullscreen(); } catch {}
        }
        bumpActivity();
        return;
      }

      const wantLand = isVideoLandscape();
      const isPortraitNow = window.innerHeight > window.innerWidth;
      let nativeFS = false;
      try {
        if (wrap.requestFullscreen) {
          await wrap.requestFullscreen();
          nativeFS = true;
        } else if (wrap.webkitRequestFullscreen) {
          wrap.webkitRequestFullscreen();
          nativeFS = true;
        }
      } catch {}

      if (!nativeFS) {
        wrap.classList.add("vp-pseudo-fs");
      }

      if (wantLand && isPortraitNow) {
        let locked = false;
        if (nativeFS && screen.orientation && typeof screen.orientation.lock === "function") {
          try {
            await screen.orientation.lock("landscape");
            locked = true;
          } catch {}
        }
        // Fallback: if OS/browser refused orientation lock (e.g. HTTP or rotation lock), rotate 90deg via CSS
        if (!locked && window.innerHeight > window.innerWidth) {
          wrap.classList.add("vp-rot-land");
        }
      }
      syncFSIcon();
      bumpActivity();
    };

    if (qualBtn && qualPop) {
      qualBtn.onclick = (e) => {
        e.stopPropagation();
        qualPop.classList.toggle("hidden");
        bumpActivity();
      };
      qualPop.querySelectorAll("[data-vq]").forEach((opt) => {
        opt.onclick = (e) => {
          e.stopPropagation();
          const nextQ = opt.dataset.vq;
          qualPop.classList.add("hidden");
          localStorage.setItem("topos_video_quality", nextQ);
          if (nextQ !== quality) loadSource(nextQ, getCurTime());
        };
      });
    }

    // Tap video to toggle controls (desktop click toggles play, mobile double-tap left/right skips 10s)
    let lastTapAt = 0;
    let tapTimer = null;
    let lastPointerType = "";
    vid.addEventListener("pointerdown", (e) => { lastPointerType = e.pointerType || ""; });
    vid.addEventListener("click", (e) => {
      if (qualPop && !qualPop.classList.contains("hidden")) {
        qualPop.classList.add("hidden");
        bumpActivity();
        return;
      }
      const now = Date.now();
      const rect = vid.getBoundingClientRect();
      const relX = wrap.classList.contains("vp-rot-land")
        ? (e.clientY - rect.top) / Math.max(1, rect.height)
        : (e.clientX - rect.left) / Math.max(1, rect.width);
      if (now - lastTapAt < 280) {
        clearTimeout(tapTimer);
        lastTapAt = 0;
        if (relX < 0.35) { flashSkip(-10); seekTo(getCurTime() - 10); }
        else if (relX > 0.65) { flashSkip(10); seekTo(getCurTime() + 10); }
        else togglePlay();
        return;
      }
      lastTapAt = now;
      const isTouch = lastPointerType === "touch" || (lastPointerType !== "mouse" && window.matchMedia && window.matchMedia("(pointer: coarse)").matches);
      if (!isTouch) {
        togglePlay();
        return;
      }
      // On touch: if controls are hidden, reveal immediately; if visible, hide after double-tap window
      if (wrap.classList.contains("idle")) {
        bumpActivity();
      } else {
        clearTimeout(tapTimer);
        tapTimer = setTimeout(() => {
          clearTimeout(idleTimer);
          wrap.classList.add("idle");
        }, 240);
      }
    });
    // Only reveal on real mouse hover, never on synthetic mobile mousemove events triggered by touch taps
    wrap.addEventListener("pointermove", (e) => {
      if (e.pointerType === "mouse") bumpActivity();
    });

    vid.addEventListener("play", () => { syncPlayIcons(); bumpActivity(); });
    vid.addEventListener("pause", syncPlayIcons);
    vid.addEventListener("playing", () => { setBuffering(false); syncPlayIcons(); bumpActivity(); });
    vid.addEventListener("waiting", () => setBuffering(true));
    vid.addEventListener("canplay", () => setBuffering(false));
    vid.addEventListener("timeupdate", syncTimeline);
    vid.addEventListener("progress", syncTimeline);
    vid.addEventListener("loadedmetadata", () => {
      if (!isTranscoded && Number.isFinite(vid.duration) && vid.duration > 0) totalDur = vid.duration;
      syncTimeline();
    });
    vid.addEventListener("error", () => {
      if (closed || !vid.getAttribute("src")) return;
      // Ignore intentional aborts (code 1 = MEDIA_ERR_ABORTED) when scrubbing or switching quality
      if (vid.error && vid.error.code === 1) return;
      if (isTranscoded) {
        // Fallback from live transcode to P2P Original
        loadSource("orig", getCurTime());
        return;
      }
      if (!relayMode) {
        relayMode = true;
        directReachCache.delete(previewState.node);
        if (dlBtn) dlBtn.href = best.fallbackDl;
        loadSource("orig", getCurTime());
      }
    });

    const onKey = (e) => {
      if ($("#preview-modal")?.classList.contains("hidden")) return;
      if (e.target && ["INPUT", "TEXTAREA", "SELECT"].includes(e.target.tagName)) return;
      if (e.code === "Space") { e.preventDefault(); togglePlay(); }
      else if (e.key === "ArrowLeft") { e.preventDefault(); flashSkip(-5); seekTo(getCurTime() - 5); }
      else if (e.key === "ArrowRight") { e.preventDefault(); flashSkip(5); seekTo(getCurTime() + 5); }
      else if (e.key === "m" || e.key === "M") { vid.muted = !vid.muted; syncMuteIcon(); }
      else if (e.key === "f" || e.key === "F") { fsBtn.click(); }
    };
    window.addEventListener("keydown", onKey);
    activeVideoCleanup = () => {
      closed = true;
      clearTimeout(idleTimer);
      clearTimeout(tapTimer);
      document.removeEventListener("fullscreenchange", onFSChange);
      document.removeEventListener("webkitfullscreenchange", onFSChange);
      window.removeEventListener("resize", onRotResize);
      exitLandscapeFS();
      window.removeEventListener("keydown", onKey);
    };

    syncMuteIcon();
    syncPlayIcons();
    loadSource(quality, 0);
    return;
  }

  if (entry.kind === "audio") {
    stage.innerHTML = `<div class="muted">${t("artLoading")}</div>`;
    let best = await resolveBestMediaURLs(previewState.node, entry.path);
    if (previewState.entries[previewState.idx] !== entry) return;

    let probe = null;
    if (best.direct && best.probeUrl) {
      try {
        const pr = await fetch(best.probeUrl, { mode: "cors", cache: "no-store" });
        if (pr.ok) probe = await pr.json();
      } catch {}
      if (previewState.entries[previewState.idx] !== entry) return;
    }
    if (probe && probe.size > 0) {
      entry.size = probe.size;
    } else if (!entry.size) {
      try {
        const hr = await fetch(best.url, { method: "HEAD", mode: best.direct ? "cors" : "same-origin" });
        const cl = Number(hr.headers.get("Content-Length") || 0);
        if (cl > 0) entry.size = cl;
      } catch {}
      if (previewState.entries[previewState.idx] !== entry) return;
    }
    if (dlBtn && best.direct) dlBtn.href = best.dlUrl;

    const isZh = state.lang === "zh";
    let relayMode = !best.direct;
    let totalDur = Number(probe?.duration || 0);
    const ext = (entry.name.split(".").pop() || "audio").toUpperCase();
    const specParts = [ext];
    if (probe?.audio_codec && probe.audio_codec.toUpperCase() !== ext) specParts.push(probe.audio_codec.toUpperCase());
    if (probe?.sample_rate) specParts.push(`${(probe.sample_rate / 1000).toFixed(probe.sample_rate % 1000 === 0 ? 0 : 1)} kHz`);
    if (probe?.channels) specParts.push(probe.channels === 1 ? "Mono" : probe.channels === 2 ? "Stereo" : `${probe.channels}ch`);
    if (probe?.bitrate) specParts.push(fmtBitrateMbps(probe.bitrate));
    if (entry.size > 0) specParts.push(fmtBytes(entry.size));

    const modeTag = relayMode ? (isZh ? "流式中转" : "Relay") : "P2P";
    const badgeTag = relayMode ? (isZh ? "流式中转 · 点此切 P2P" : "Relay · Retry P2P") : "P2P";
    $("#pv-sub").textContent = fmtSub(modeTag);

    stage.innerHTML = `
      <div class="pv-audio-card" id="ap-card">
        <div class="ap-head">
          <span class="vp-badge ${relayMode && location.protocol === "http:" ? "clickable" : ""}" id="ap-mode-badge"><span class="vp-dot ${relayMode ? "relay" : ""}" id="ap-dot"></span><span id="ap-mode">${esc(badgeTag)}</span></span>
          <span class="vp-badge">${esc(specParts.slice(0, 3).join(" · "))}</span>
        </div>
        <div class="ap-viz-box">
          <canvas class="ap-viz" id="ap-viz"></canvas>
        </div>
        <div class="ap-title">${esc(entry.name)}</div>
        <div class="ap-sub">${esc(specParts.join(" · "))}</div>
        <div>
          <div class="vp-scrub-hit" id="ap-scrub">
            <div class="vp-scrub-tip hidden" id="ap-scrub-tip">00:00</div>
            <div class="vp-scrub-track">
              <div class="vp-scrub-buf" id="ap-buf" style="width:0%"></div>
              <div class="vp-scrub-fill" id="ap-fill" style="width:0%"></div>
              <div class="vp-scrub-thumb" id="ap-thumb" style="left:0%"></div>
            </div>
          </div>
          <div class="ap-time-row">
            <span id="ap-cur">00:00</span>
            <span id="ap-dur">${totalDur > 0 ? fmtMediaTime(totalDur) : "--:--"}</span>
          </div>
        </div>
        <div class="ap-transport">
          <button type="button" class="vp-btn" id="ap-back5" title="-5s">-5s</button>
          <button type="button" class="ap-play-main" id="ap-play" aria-label="Play / Pause"></button>
          <button type="button" class="vp-btn" id="ap-fwd5" title="+5s">+5s</button>
        </div>
        <div class="ap-foot">
          <div class="vp-grp">
            <button type="button" class="vp-btn" id="ap-loop" title="${isZh ? "循环播放" : "Loop"}"><svg viewBox="0 0 24 24"><polyline points="17 1 21 5 17 9"/><path d="M3 11V9a4 4 0 0 1 4-4h14"/><polyline points="7 23 3 19 7 15"/><path d="M21 13v2a4 4 0 0 1-4 4H3"/></svg><span>${isZh ? "循环" : "Loop"}</span></button>
            <button type="button" class="vp-btn" id="ap-speed">1x</button>
          </div>
          <div class="ap-vol-wrap">
            <button type="button" class="vp-btn" id="ap-mute" title="Mute"></button>
            <input type="range" class="ap-vol-slider" id="ap-vol" min="0" max="1" step="0.02" value="1" />
          </div>
        </div>
        <audio id="ap-audio" preload="auto" crossorigin="anonymous"></audio>
      </div>`;

    const card = $("#ap-card");
    const aud = $("#ap-audio");
    const canvas = $("#ap-viz");
    const playBtn = $("#ap-play");
    const loopBtn = $("#ap-loop");
    const speedBtn = $("#ap-speed");
    const muteBtn = $("#ap-mute");
    const volSlider = $("#ap-vol");
    const scrub = $("#ap-scrub");
    const scrubTip = $("#ap-scrub-tip");
    const fillEl = $("#ap-fill");
    const bufEl = $("#ap-buf");
    const thumbEl = $("#ap-thumb");
    const curEl = $("#ap-cur");
    const durEl = $("#ap-dur");

    const ICO_PLAY = `<svg viewBox="0 0 24 24" style="margin-left:2px"><polygon points="6 4 20 12 6 20 6 4" fill="currentColor" stroke="none"/></svg>`;
    const ICO_PAUSE = `<svg viewBox="0 0 24 24"><rect x="6" y="4" width="4" height="16" fill="currentColor" stroke="none"/><rect x="14" y="4" width="4" height="16" fill="currentColor" stroke="none"/></svg>`;
    const ICO_VOL = `<svg viewBox="0 0 24 24"><polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/><path d="M15.54 8.46a5 5 0 0 1 0 7.07"/></svg>`;
    const ICO_MUTE = `<svg viewBox="0 0 24 24"><polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/><line x1="23" y1="9" x2="17" y2="15"/><line x1="17" y1="9" x2="23" y2="15"/></svg>`;

    const speeds = [0.75, 1, 1.25, 1.5, 2];
    let speedIdx = 1;
    let dragging = false;
    let dragSec = 0;
    let closed = false;
    let rafId = 0;
    let audioCtx = null;
    let analyser = null;
    let freqData = null;

    card.addEventListener("touchstart", (e) => e.stopPropagation(), { passive: true });
    card.addEventListener("touchmove", (e) => e.stopPropagation(), { passive: true });

    const ensureAnalyser = () => {
      if (analyser) {
        if (audioCtx && audioCtx.state === "suspended") audioCtx.resume().catch(() => {});
        return;
      }
      const AC = window.AudioContext || window.webkitAudioContext;
      if (!AC) return;
      try {
        audioCtx = new AC();
        const srcNode = audioCtx.createMediaElementSource(aud);
        analyser = audioCtx.createAnalyser();
        analyser.fftSize = 128;
        analyser.smoothingTimeConstant = 0.8;
        srcNode.connect(analyser);
        analyser.connect(audioCtx.destination);
        freqData = new Uint8Array(analyser.frequencyBinCount);
      } catch {
        analyser = null;
      }
    };

    const drawViz = (ts) => {
      if (closed || !canvas) return;
      const dpr = Math.min(2, window.devicePixelRatio || 1);
      const w = canvas.clientWidth || 440;
      const h = canvas.clientHeight || 112;
      if (canvas.width !== Math.round(w * dpr) || canvas.height !== Math.round(h * dpr)) {
        canvas.width = Math.round(w * dpr);
        canvas.height = Math.round(h * dpr);
      }
      const ctx = canvas.getContext("2d");
      if (ctx) {
        ctx.save();
        ctx.scale(dpr, dpr);
        ctx.clearRect(0, 0, w, h);
        const bars = 36;
        const gap = 4;
        const bw = Math.max(3, (w - 24 - gap * (bars - 1)) / bars);
        const startX = (w - (bars * bw + (bars - 1) * gap)) / 2;
        const grad = ctx.createLinearGradient(0, h, 0, 10);
        grad.addColorStop(0, "#60a5fa");
        grad.addColorStop(0.55, "#a78bfa");
        grad.addColorStop(1, "#34d399");
        ctx.fillStyle = grad;

        let hasLive = false;
        if (analyser && freqData && !aud.paused) {
          analyser.getByteFrequencyData(freqData);
          for (let i = 0; i < freqData.length; i++) if (freqData[i] > 2) { hasLive = true; break; }
        }
        const tSec = (ts || 0) / 1000;
        for (let i = 0; i < bars; i++) {
          let norm = 0.08;
          if (hasLive) {
            const idx = Math.min(freqData.length - 1, Math.floor((i / bars) * (freqData.length * 0.72)));
            norm = Math.max(0.08, freqData[idx] / 255);
          } else if (!aud.paused) {
            norm = 0.16 + 0.32 * Math.abs(Math.sin(tSec * 4.2 + i * 0.42)) * Math.abs(Math.cos(tSec * 2.1 + i * 0.2));
          } else {
            norm = 0.08 + 0.05 * Math.sin(i * 0.55);
          }
          const bh = Math.max(5, norm * (h - 24));
          const x = startX + i * (bw + gap);
          const y = (h - bh) / 2;
          ctx.beginPath();
          ctx.roundRect(x, y, bw, bh, 3);
          ctx.fill();
        }
        ctx.restore();
      }
      rafId = requestAnimationFrame(drawViz);
    };

    const getDur = () => (Number.isFinite(aud.duration) && aud.duration > 0) ? aud.duration : totalDur;
    const syncTime = () => {
      const dur = getDur();
      const cur = dragging ? dragSec : (aud.currentTime || 0);
      const pct = dur > 0 ? Math.max(0, Math.min(100, (cur / dur) * 100)) : 0;
      fillEl.style.width = `${pct}%`;
      thumbEl.style.left = `${pct}%`;
      curEl.textContent = fmtMediaTime(cur);
      durEl.textContent = dur > 0 ? fmtMediaTime(dur) : "--:--";
      if (dur > 0 && aud.buffered && aud.buffered.length > 0) {
        bufEl.style.width = `${Math.max(0, Math.min(100, (aud.buffered.end(aud.buffered.length - 1) / dur) * 100))}%`;
      }
    };
    const syncIcons = () => {
      playBtn.innerHTML = aud.paused ? ICO_PLAY : ICO_PAUSE;
      muteBtn.innerHTML = (aud.muted || aud.volume === 0) ? ICO_MUTE : ICO_VOL;
    };
    const togglePlay = () => {
      ensureAnalyser();
      if (aud.paused) aud.play().catch(() => {});
      else aud.pause();
    };

    const posToSec = (clientX) => {
      const rect = scrub.getBoundingClientRect();
      const ratio = Math.max(0, Math.min(1, (clientX - rect.left) / Math.max(1, rect.width)));
      return { ratio, sec: getDur() * ratio };
    };
    scrub.addEventListener("pointerdown", (e) => {
      if (getDur() <= 0) return;
      e.stopPropagation();
      try { scrub.setPointerCapture(e.pointerId); } catch {}
      dragging = true;
      scrub.classList.add("dragging");
      const { ratio, sec } = posToSec(e.clientX);
      dragSec = sec;
      scrubTip.textContent = fmtMediaTime(sec);
      scrubTip.style.left = `${ratio * 100}%`;
      scrubTip.classList.remove("hidden");
      syncTime();
    });
    scrub.addEventListener("pointermove", (e) => {
      if (!dragging) return;
      const { ratio, sec } = posToSec(e.clientX);
      dragSec = sec;
      scrubTip.textContent = fmtMediaTime(sec);
      scrubTip.style.left = `${ratio * 100}%`;
      syncTime();
    });
    const finishDrag = () => {
      if (!dragging) return;
      dragging = false;
      scrub.classList.remove("dragging");
      scrubTip.classList.add("hidden");
      try { aud.currentTime = dragSec; } catch {}
      syncTime();
    };
    scrub.addEventListener("pointerup", finishDrag);
    scrub.addEventListener("pointercancel", finishDrag);

    playBtn.onclick = togglePlay;
    $("#ap-back5").onclick = () => { try { aud.currentTime = Math.max(0, (aud.currentTime || 0) - 5); } catch {} syncTime(); };
    $("#ap-fwd5").onclick = () => { const d = getDur(); try { aud.currentTime = d > 0 ? Math.min(d, (aud.currentTime || 0) + 5) : (aud.currentTime || 0) + 5; } catch {} syncTime(); };
    loopBtn.onclick = () => { aud.loop = !aud.loop; loopBtn.classList.toggle("active", aud.loop); };
    speedBtn.onclick = () => {
      speedIdx = (speedIdx + 1) % speeds.length;
      aud.playbackRate = speeds[speedIdx];
      speedBtn.textContent = `${speeds[speedIdx]}x`;
    };
    muteBtn.onclick = () => { aud.muted = !aud.muted; syncIcons(); };
    volSlider.oninput = () => { aud.volume = Number(volSlider.value); if (aud.volume > 0 && aud.muted) aud.muted = false; syncIcons(); };

    aud.addEventListener("play", () => { ensureAnalyser(); syncIcons(); });
    aud.addEventListener("pause", syncIcons);
    aud.addEventListener("timeupdate", syncTime);
    aud.addEventListener("progress", syncTime);
    aud.addEventListener("loadedmetadata", () => {
      if (Number.isFinite(aud.duration) && aud.duration > 0) totalDur = aud.duration;
      syncTime();
    });
    const apModeBadge = $("#ap-mode-badge");
    let apRetrying = false;
    const syncAudioBadge = () => {
      if ($("#ap-dot")) $("#ap-dot").classList.toggle("relay", relayMode);
      if ($("#ap-mode") && !apRetrying) {
        $("#ap-mode").textContent = relayMode ? (isZh ? "流式中转 · 点此切 P2P" : "Relay · Retry P2P") : "P2P";
      }
      if (apModeBadge) apModeBadge.classList.toggle("clickable", relayMode && location.protocol === "http:");
      $("#pv-sub").textContent = fmtSub(relayMode ? (isZh ? "流式中转" : "Relay") : "P2P");
    };
    if (apModeBadge) {
      apModeBadge.onclick = async () => {
        if (!relayMode || apRetrying || location.protocol !== "http:") return;
        apRetrying = true;
        if ($("#ap-mode")) $("#ap-mode").textContent = isZh ? "正在探测 P2P..." : "Probing P2P...";
        try {
          directReachCache.delete(previewState.node);
          const fresh = await resolveBestMediaURLs(previewState.node, entry.path, { force: true });
          if (closed || previewState.entries[previewState.idx] !== entry) return;
          if (fresh.direct) {
            best = fresh;
            relayMode = false;
            const resumeSec = aud.currentTime || 0;
            const wasPlaying = !aud.paused;
            if (dlBtn) dlBtn.href = best.dlUrl;
            apRetrying = false;
            syncAudioBadge();
            aud.src = best.url;
            aud.addEventListener("loadedmetadata", () => {
              if (resumeSec > 0.2) { try { aud.currentTime = resumeSec; } catch {} }
              if (wasPlaying) aud.play().catch(() => {});
            }, { once: true });
            return;
          }
          if ($("#ap-mode")) $("#ap-mode").textContent = isZh ? "P2P 暂不可达" : "P2P unreachable";
          setTimeout(() => { apRetrying = false; if (!closed) syncAudioBadge(); }, 1600);
        } catch {
          apRetrying = false;
          if (!closed) syncAudioBadge();
        }
      };
    }

    aud.addEventListener("error", () => {
      if (closed || (aud.error && aud.error.code === 1)) return;
      if (!relayMode) {
        relayMode = true;
        directReachCache.delete(previewState.node);
        syncAudioBadge();
        if (dlBtn) dlBtn.href = best.fallbackDl;
        aud.src = best.fallbackUrl;
        aud.play().catch(() => {});
      }
    });

    const onKey = (e) => {
      if ($("#preview-modal")?.classList.contains("hidden")) return;
      if (e.target && ["INPUT", "TEXTAREA", "SELECT"].includes(e.target.tagName)) return;
      if (e.code === "Space") { e.preventDefault(); togglePlay(); }
      else if (e.key === "ArrowLeft") { e.preventDefault(); $("#ap-back5").click(); }
      else if (e.key === "ArrowRight") { e.preventDefault(); $("#ap-fwd5").click(); }
      else if (e.key === "l" || e.key === "L") { loopBtn.click(); }
      else if (e.key === "m" || e.key === "M") { muteBtn.click(); }
    };
    window.addEventListener("keydown", onKey);
    activeVideoCleanup = () => {
      closed = true;
      cancelAnimationFrame(rafId);
      window.removeEventListener("keydown", onKey);
      try { aud.pause(); aud.removeAttribute("src"); aud.load(); } catch {}
      if (audioCtx) { try { audioCtx.close(); } catch {} audioCtx = null; }
    };

    syncIcons();
    aud.src = best.url;
    aud.play().catch(() => {});
    rafId = requestAnimationFrame(drawViz);
    return;
  }

  if (entry.kind === "html") {
    const htmlUrl = nodeFSURL(previewState.node, entry.path);
    stage.innerHTML = `<iframe class="pv-iframe" sandbox="allow-scripts" src="${esc(htmlUrl)}"></iframe>`;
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

function inferRemotePreviewKind(path) {
  const m = String(path || "").toLowerCase().match(/\.([a-z0-9]+)$/);
  const ext = m ? m[1] : "";
  if (["png", "jpg", "jpeg", "webp", "gif", "svg", "avif", "bmp", "ico"].includes(ext)) return "image";
  if (["mp4", "webm", "mov", "m4v", "mkv", "ogv"].includes(ext)) return "video";
  if (["mp3", "wav", "m4a", "ogg", "opus", "flac", "aac"].includes(ext)) return "audio";
  if (ext === "pdf") return "pdf";
  if (ext === "html" || ext === "htm") return "html";
  if (ext === "md" || ext === "markdown") return "markdown";
  return "text";
}

function openRemotePathPreview(node, remotePath) {
  const clean = String(remotePath || "").trim();
  if (!node || !clean) return;
  const parts = clean.split(/[\\/]/);
  const name = parts[parts.length - 1] || clean;
  openArtifactPreview(node, [{
    name,
    path: clean,
    rel_path: clean,
    kind: inferRemotePreviewKind(clean),
    size: 0,
  }], 0);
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

// Swipe left/right on preview stage to flip media, or swipe down to dismiss like iOS Photos
const pvStageEl = $("#pv-stage");
if (pvStageEl) {
  let pvStartY = null;
  let pvLastY = 0;
  let pvStartT = 0;
  let pvDraggingDown = false;
  const pvShell = $("#preview-modal .pv-shell");
  pvStageEl.addEventListener("touchstart", (e) => {
    if (e.touches.length === 1) {
      previewState.touchStartX = e.touches[0].clientX;
      pvStartY = e.touches[0].clientY;
      pvLastY = pvStartY;
      pvStartT = performance.now();
      pvDraggingDown = false;
    }
  }, { passive: true });
  pvStageEl.addEventListener("touchmove", (e) => {
    if (pvStartY === null || e.touches.length !== 1) return;
    if (document.fullscreenElement || pvStageEl.querySelector(".pv-img.zoomed, .pv-doc-wrap, .vp-pseudo-fs, .vp-rot-land")) return;
    const dx = e.touches[0].clientX - (previewState.touchStartX ?? 0);
    const dy = e.touches[0].clientY - pvStartY;
    pvLastY = e.touches[0].clientY;
    if (!pvDraggingDown && dy > 14 && dy > Math.abs(dx) * 1.35) {
      pvDraggingDown = true;
    }
    if (pvDraggingDown && pvShell) {
      e.preventDefault();
      pvShell.style.transition = "none";
      const scale = Math.max(0.86, 1 - dy / 900);
      pvShell.style.transform = `translate3d(0, ${Math.max(0, dy)}px, 0) scale(${scale})`;
    }
  }, { passive: false });
  pvStageEl.addEventListener("touchend", (e) => {
    const startX = previewState.touchStartX;
    previewState.touchStartX = null;
    const sy = pvStartY;
    pvStartY = null;
    if (pvDraggingDown && pvShell) {
      pvDraggingDown = false;
      const dy = pvLastY - (sy ?? 0);
      const velocity = dy / Math.max(1, performance.now() - pvStartT);
      pvShell.style.transition = "";
      pvShell.style.transform = "";
      if (dy > 80 || (dy > 30 && velocity > 0.45)) {
        closeArtifactPreview();
      }
      return;
    }
    if (startX === null || e.changedTouches.length !== 1) return;
    const dx = e.changedTouches[0].clientX - startX;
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
  const hasSession = Boolean(opts.pane);
  const ctx = {
    node: opts.node,
    pane: opts.pane || "",
    agent: opts.agent || "",
    sessionId: opts.sessionId || "",
    sessionDir: "",
    detectedDirs: [],
    dir: opts.dir || "",
    workspaceDir: opts.workspaceDir || "",
    homeDir: "",
    uploadsDir: "",
    parentDir: "",
    mode: opts.mode || (hasSession ? "session" : "recent"), // session | recent | browse
    filter: opts.filter || "artifacts",
    entries: [],
    loading: false,
    error: "",
  };

  const baseNameOf = (p) => {
    const s = String(p || "").replace(/[\\/]+$/, "");
    const parts = s.split(/[\\/]/);
    return parts[parts.length - 1] || s;
  };

  const renderBrowser = () => {
    const previewable = ctx.entries.filter((e) => !e.is_dir);
    const inSession = ctx.mode === "session";
    const shortSid = ctx.sessionId ? ctx.sessionId.slice(0, 8) : ctx.pane;
    const scopeText = `${t("artScopeIsolated")} · ${ctx.agent || "agent"}${shortSid ? " · " + shortSid : ""}`;

    container.innerHTML = `
      <div class="art-toolbar">
        ${hasSession ? `<button type="button" class="btn btn-sm ${inSession && ctx.filter !== "media" ? "active" : ""}" data-art-mode="session">${t("artSession")}</button>` : ""}
        <button type="button" class="btn btn-sm ${ctx.filter === "media" && ctx.mode !== "browse" ? "active" : ""}" data-art-mode="media">${t("artMedia")}</button>
        ${!hasSession ? `<button type="button" class="btn btn-sm ${ctx.mode === "recent" && ctx.filter === "artifacts" ? "active" : ""}" data-art-mode="artifacts">${t("artAll")}</button>` : ""}
        <button type="button" class="btn btn-sm ${ctx.mode === "browse" ? "active" : ""}" data-art-mode="browse">${t("artBrowse")}</button>
        ${ctx.sessionDir ? `<button type="button" class="btn btn-sm" data-art-jump="session_dir">${t("artBrain")}</button>` : ""}
        ${(ctx.detectedDirs || []).map((d, idx) => `<button type="button" class="btn btn-sm" data-art-dir-idx="${idx}" title="${esc(d)}">${esc(baseNameOf(d))}</button>`).join("")}
        ${ctx.uploadsDir ? `<button type="button" class="btn btn-sm" data-art-jump="uploads">${t("artUploads")}</button>` : ""}
        ${ctx.homeDir ? `<button type="button" class="btn btn-sm" data-art-jump="home">${t("artHome")}</button>` : ""}
        ${ctx.mode === "browse" && ctx.parentDir ? `<button type="button" class="btn btn-sm" data-art-jump="parent">↑ ..</button>` : ""}
        <button type="button" class="btn btn-sm" data-art-ports="1">${t("portsBtn")}</button>
        <button type="button" class="btn btn-sm" data-art-refresh="1" style="margin-left:auto">${t("refresh")}</button>
      </div>
      ${inSession ? `
        <div class="art-scope-bar">
          <span class="art-scope-label">${esc(scopeText)}</span>
          <span>${ctx.entries.length} ${t("artItems")}</span>
        </div>
      ` : `
        <form class="art-path-form" data-art-path-form="1">
          <input type="text" class="art-path-input" value="${esc(ctx.dir)}" placeholder="~/..." autocomplete="off" spellcheck="false" />
          <button type="submit" class="btn btn-sm">${t("artGo")}</button>
        </form>
      `}
      <div class="art-scroll">
        ${ctx.loading ? `<div class="art-empty">${t("artLoading")}</div>` : ""}
        ${!ctx.loading && ctx.error ? `<div class="art-empty" style="color:var(--red)">${esc(ctx.error)}</div>` : ""}
        ${!ctx.loading && !ctx.error && !ctx.entries.length ? `<div class="art-empty">${inSession ? t("artEmptySession") : t("artEmpty")}</div>` : ""}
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
                thumb = `<div class="art-video-tile"><span class="art-play-badge">${ART_ICONS.video}</span></div><span class="art-kind-tag video">${esc(ext || "VID")}</span>${item.size ? `<span class="art-size-pill">${esc(fmtBytes(item.size))}</span>` : ""}`;
              } else {
                const ico = ART_ICONS[item.kind] || ART_ICONS.other;
                thumb = `<div class="art-ico-tile ${esc(item.kind)}">${ico}</div><span class="art-kind-tag ${esc(item.kind)}">${esc(ext || item.kind)}</span>`;
              }
              const srcBadge = item.source ? `<span class="art-src-pill">${esc(item.source)}</span>` : "";
              const sub = item.is_dir
                ? (fmtRelTime(item.mod_time) || "dir")
                : `${fmtBytes(item.size)} · ${fmtRelTime(item.mod_time)}${item.rel_path && item.rel_path !== item.name ? " · " + item.rel_path : ""}`;
              return `<button type="button" class="art-card" data-art-idx="${i}">
                <div class="art-thumb">${thumb}</div>
                <div class="art-meta">
                  <div class="art-name" title="${esc(item.name)}">${esc(item.name)}</div>
                  <div class="art-sub" title="${esc(item.rel_path || item.path)}">${srcBadge}${esc(sub)}</div>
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
        if (m === "session") { ctx.mode = "session"; ctx.filter = "artifacts"; }
        else if (m === "media") {
          ctx.mode = hasSession && ctx.mode === "session" ? "session" : "recent";
          ctx.filter = "media";
        }
        else if (m === "artifacts") { ctx.mode = "recent"; ctx.filter = "artifacts"; }
        else { ctx.mode = "browse"; ctx.filter = "all"; }
        fetchFiles();
      };
    });
    container.querySelectorAll("[data-art-dir-idx]").forEach((btn) => {
      btn.onclick = () => {
        const target = ctx.detectedDirs[Number(btn.dataset.artDirIdx)];
        if (target) {
          ctx.dir = target;
          ctx.mode = "recent";
          ctx.filter = "artifacts";
          fetchFiles();
        }
      };
    });
    container.querySelectorAll("[data-art-jump]").forEach((btn) => {
      btn.onclick = () => {
        const j = btn.dataset.artJump;
        if (j === "session_dir" && ctx.sessionDir) { ctx.dir = ctx.sessionDir; ctx.mode = "browse"; ctx.filter = "all"; }
        else if (j === "uploads" && ctx.uploadsDir) { ctx.dir = ctx.uploadsDir; ctx.mode = "recent"; ctx.filter = "media"; }
        else if (j === "home" && ctx.homeDir) { ctx.dir = ctx.homeDir; ctx.mode = "browse"; ctx.filter = "all"; }
        else if (j === "parent" && ctx.parentDir) { ctx.dir = ctx.parentDir; ctx.mode = "browse"; ctx.filter = "all"; }
        fetchFiles();
      };
    });
    const portsBtn = container.querySelector("[data-art-ports]");
    if (portsBtn) portsBtn.onclick = () => openNodePortsModal(ctx.node);
    const refBtn = container.querySelector("[data-art-refresh]");
    if (refBtn) refBtn.onclick = () => fetchFiles();
    const pForm = container.querySelector("[data-art-path-form]");
    if (pForm) pForm.onsubmit = (e) => {
      e.preventDefault();
      const val = pForm.querySelector(".art-path-input")?.value.trim();
      if (val) {
        ctx.dir = val;
        if (ctx.mode === "session") ctx.mode = "browse";
        fetchFiles();
      }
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
      if (ctx.mode === "session" && ctx.pane) {
        const qs = new URLSearchParams({ pane: ctx.pane, filter: ctx.filter, limit: "90" });
        const res = await api(`/api/agents/${encodeURIComponent(ctx.node)}/artifacts?${qs.toString()}`);
        ctx.agent = res.agent || ctx.agent;
        ctx.sessionId = res.session_id || ctx.sessionId;
        ctx.sessionDir = res.session_dir || "";
        ctx.homeDir = res.home_dir || ctx.homeDir;
        ctx.uploadsDir = res.uploads_dir || ctx.uploadsDir;
        ctx.detectedDirs = Array.isArray(res.detected_dirs) ? res.detected_dirs : [];
        ctx.entries = res.entries || [];
      } else {
        const qs = new URLSearchParams({ mode: ctx.mode, filter: ctx.filter, limit: "90" });
        if (ctx.dir) qs.set("dir", ctx.dir);
        const res = await api(`/api/nodes/${encodeURIComponent(ctx.node)}/files?${qs.toString()}`);
        ctx.dir = res.dir || ctx.dir;
        ctx.homeDir = res.home_dir || ctx.homeDir;
        ctx.uploadsDir = res.uploads_dir || ctx.uploadsDir;
        ctx.parentDir = res.parent_dir || "";
        ctx.entries = res.entries || [];
      }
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

// --- Copy Recent Output + Quick Prompt Snippets ---
const DEFAULT_SNIPPETS = {
  en: ["Continue", "Run tests and fix any failures", "Summarize what changed", "git status", "Commit and push"],
  zh: ["继续", "跑一遍测试，有报错直接修", "总结一下刚才改了什么", "看看 git status", "检查没问题就提交推送"],
};
function loadCustomSnippets() {
  try {
    const arr = JSON.parse(localStorage.getItem("topos_custom_snippets") || "[]");
    return Array.isArray(arr) ? arr.filter((x) => typeof x === "string" && x.trim()) : [];
  } catch { return []; }
}
function saveCustomSnippets(arr) {
  try { localStorage.setItem("topos_custom_snippets", JSON.stringify(arr)); } catch {}
  pushUIPrefs();
}
function renderSnippetsBar() {
  const bar = $("#m-snip-bar");
  if (!bar) return;
  const defs = DEFAULT_SNIPPETS[state.lang] || DEFAULT_SNIPPETS.en;
  const custom = loadCustomSnippets();
  bar.innerHTML = [
    ...defs.map((s) => `<button type="button" class="snip-chip" data-snip-val="${esc(s)}">${esc(s)}</button>`),
    ...custom.map((s, idx) => `<span class="snip-chip" data-snip-val="${esc(s)}"><span>${esc(s)}</span><span class="snip-del" data-snip-del="${idx}" title="Remove">×</span></span>`),
    `<button type="button" class="snip-chip add" id="m-snip-add">${t("snipAdd")}</button>`,
  ].join("");

  bar.querySelectorAll("[data-snip-val]").forEach((el) => {
    el.onclick = (e) => {
      if (e.target?.dataset?.snipDel !== undefined) return;
      const val = el.dataset.snipVal || "";
      const inp = $("#m-prompt-input");
      if (!inp || !val) return;
      const cur = inp.value;
      inp.value = cur && !cur.endsWith("\n") && !cur.endsWith(" ") ? `${cur} ${val}` : `${cur}${val}`;
      autoGrowPrompt();
      inp.focus();
      keepCaretVisible(inp);
    };
  });
  bar.querySelectorAll("[data-snip-del]").forEach((del) => {
    del.onclick = (e) => {
      e.stopPropagation();
      const idx = Number(del.dataset.snipDel);
      const list = loadCustomSnippets();
      list.splice(idx, 1);
      saveCustomSnippets(list);
      renderSnippetsBar();
    };
  });
  const addBtn = $("#m-snip-add");
  if (addBtn) addBtn.onclick = () => {
    const text = window.prompt(t("snipPrompt"));
    if (text && text.trim()) {
      const list = loadCustomSnippets();
      list.push(text.trim());
      saveCustomSnippets(list);
      renderSnippetsBar();
    }
  };
}

const snipBtn = $("#m-snip-btn");
if (snipBtn) snipBtn.onclick = () => {
  state.snippetsOpen = !state.snippetsOpen;
  const bar = $("#m-snip-bar");
  if (!bar) return;
  if (state.snippetsOpen) {
    renderSnippetsBar();
    bar.classList.remove("hidden");
  } else {
    bar.classList.add("hidden");
  }
  if (state.activeAgent && state.agentMode === "pty" && state.fitAddon && state.xterm) {
    requestAnimationFrame(() => fitAndSendPTYResize());
  }
};

const copyOutBtn = $("#m-copy-out");
if (copyOutBtn) copyOutBtn.onclick = async () => {
  if (!state.activeAgent) return;
  const { node, pane } = state.activeAgent;
  try {
    const res = await api(`/api/agents/${encodeURIComponent(node)}/read`, {
      method: "POST",
      body: JSON.stringify({ target: pane, lines: 140, source: "visible", format: "text" }),
    });
    const clean = String(res.output || "")
      .replace(/\x1b\[[0-9;?]*[A-Za-z]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)/g, "")
      .trim();
    if (!clean) throw new Error("empty");
    await navigator.clipboard.writeText(clean);
    setUploadStatus(t("copyOutOk"), false);
    setTimeout(() => { if ($("#m-upload-status")?.textContent === t("copyOutOk")) setUploadStatus(""); }, 2000);
  } catch (e) {
    setUploadStatus(t("copyOutErr") + (e.message || ""), true);
    setTimeout(() => setUploadStatus(""), 2500);
  }
};

// --- Live Local Dev Server Port Preview ---
let activePortsNode = "";

function openPortInlinePreview(node, port) {
  const url = `/preview/${encodeURIComponent(node)}/${encodeURIComponent(port)}/`;
  previewState.node = node;
  previewState.entries = [];
  previewState.idx = 0;
  stopPreviewMedia();
  $("#pv-title").textContent = `${node} · localhost:${port}`;
  $("#pv-sub").textContent = url;
  const dlBtn = $("#pv-download");
  if (dlBtn) {
    dlBtn.href = url;
    dlBtn.removeAttribute("download");
    dlBtn.textContent = t("portsOpen");
  }
  const cpBtn = $("#pv-copy-path");
  if (cpBtn) {
    cpBtn.textContent = t("artCopyPath");
    cpBtn.onclick = async () => {
      try {
        await navigator.clipboard.writeText(location.origin + url);
        cpBtn.textContent = t("artCopied");
        setTimeout(() => { cpBtn.textContent = t("artCopyPath"); }, 1400);
      } catch {}
    };
  }
  $("#pv-nav")?.classList.add("hidden");
  $("#pv-stage").innerHTML = `<iframe class="pv-iframe" src="${esc(url)}"></iframe>`;
  showModal($("#preview-modal"));
}

async function loadNodePorts(node) {
  const wrap = $("#p-ports-wrap");
  if (!wrap || !node) return;
  wrap.innerHTML = `
    <form class="art-path-form" id="p-manual-form">
      <input type="number" min="1" max="65535" class="art-path-input" id="p-manual-port" placeholder="${esc(t("portsManualPh"))}" />
      <button type="submit" class="btn btn-sm btn-primary">${t("portsOpen")}</button>
    </form>
    <div class="art-scroll"><div class="art-empty">${t("portsScanning")}</div></div>
  `;
  const bindManual = () => {
    const f = $("#p-manual-form");
    if (f) f.onsubmit = (e) => {
      e.preventDefault();
      const port = Number($("#p-manual-port")?.value);
      if (port >= 1 && port <= 65535) {
        window.open(`/preview/${encodeURIComponent(node)}/${port}/`, "_blank", "noopener");
      }
    };
  };
  bindManual();

  try {
    const res = await api(`/api/nodes/${encodeURIComponent(node)}/ports`);
    const ports = res.ports || [];
    const scroll = wrap.querySelector(".art-scroll");
    if (!scroll) return;
    if (!ports.length) {
      scroll.innerHTML = `<div class="art-empty">${t("portsEmpty")}</div>`;
      return;
    }
    scroll.innerHTML = `<div class="port-list">
      ${ports.map((p) => {
        const url = `/preview/${encodeURIComponent(node)}/${p.port}/`;
        return `<div class="port-row">
          <div style="min-width:0">
            <div class="port-badge">:${p.port}</div>
            <div class="port-meta">${esc(p.process || "tcp")}${p.pid ? ` · pid ${p.pid}` : ""}${p.addr ? ` · ${esc(p.addr)}` : ""}</div>
          </div>
          <div style="display:flex;gap:6px;flex-shrink:0">
            <button type="button" class="btn btn-sm" data-port-inline="${p.port}">${t("portsInline")}</button>
            <a class="btn btn-sm btn-primary" href="${esc(url)}" target="_blank" rel="noopener">${t("portsOpen")}</a>
          </div>
        </div>`;
      }).join("")}
    </div>`;
    scroll.querySelectorAll("[data-port-inline]").forEach((btn) => {
      btn.onclick = () => openPortInlinePreview(node, Number(btn.dataset.portInline));
    });
  } catch (e) {
    const scroll = wrap.querySelector(".art-scroll");
    if (scroll) scroll.innerHTML = `<div class="art-empty" style="color:var(--red)">${esc(e.message)}</div>`;
  }
}

function openNodePortsModal(node) {
  activePortsNode = node;
  $("#p-modal-title").textContent = `${node} · ${t("portsTitle")}`;
  $("#p-modal-sub").textContent = t("portsSub");
  showModal($("#ports-modal"));
  loadNodePorts(node);
}

$("#p-modal-close").onclick = () => hideModal($("#ports-modal"));
$("#p-modal-refresh").onclick = () => activePortsNode && loadNodePorts(activePortsNode);

// --- iOS Swipe-Down-to-Dismiss for All Modal Sheets ---
function attachSheetSwipeDismiss(modalSel, onClose) {
  const modal = $(modalSel);
  const sheet = modal?.querySelector(".modal-sheet");
  if (!modal || !sheet) return;
  const handles = [sheet.querySelector(".sheet-grabber"), sheet.querySelector(".modal-head")].filter(Boolean);
  for (const handle of handles) {
    let startY = null;
    let lastY = 0;
    let startT = 0;
    let dragging = false;
    handle.addEventListener("touchstart", (e) => {
      if (e.touches.length !== 1) return;
      if (e.target.closest("button, a, input, select")) return;
      startY = e.touches[0].clientY;
      lastY = startY;
      startT = performance.now();
      dragging = false;
    }, { passive: true });
    handle.addEventListener("touchmove", (e) => {
      if (startY === null || e.touches.length !== 1) return;
      const y = e.touches[0].clientY;
      const dy = y - startY;
      lastY = y;
      if (!dragging && dy > 8) dragging = true;
      if (!dragging) return;
      e.preventDefault();
      sheet.style.transition = "none";
      const offset = dy > 0 ? dy : -Math.pow(-dy, 0.65) * 0.5;
      sheet.style.transform = `translate3d(0, ${offset}px, 0)`;
    }, { passive: false });
    const done = () => {
      if (startY === null) return;
      const dy = lastY - startY;
      const vel = dy / Math.max(1, performance.now() - startT);
      startY = null;
      if (!dragging) return;
      dragging = false;
      sheet.style.transition = "";
      sheet.style.transform = "";
      if (dy > 78 || (dy > 26 && vel > 0.45)) {
        onClose();
      }
    };
    handle.addEventListener("touchend", done, { passive: true });
    handle.addEventListener("touchcancel", done, { passive: true });
  }
}

attachSheetSwipeDismiss("#agent-modal", () => closeAgentModal());
attachSheetSwipeDismiss("#files-modal", () => hideModal($("#files-modal")));
attachSheetSwipeDismiss("#ports-modal", () => hideModal($("#ports-modal")));
attachSheetSwipeDismiss("#clip-modal", () => hideModal($("#clip-modal")));
attachSheetSwipeDismiss("#settings-modal", () => hideModal($("#settings-modal")));
attachSheetSwipeDismiss("#usage-modal", () => hideModal($("#usage-modal")));

// --- LLM Token Usage Analytics ---
async function loadUsageSummary() {
  try {
    state.usageSummary = await api("/api/usage?days=7");
    if (state.tab === "fleet" && !isFormFocused()) render();
  } catch {}
}

async function renderUsageModal(days = state.usageDays, forceRefresh = false) {
  state.usageDays = days;
  const body = $("#u-modal-body");
  if (!body) return;
  body.innerHTML = `<div class="art-empty">${t("artLoading")}</div>`;
  try {
    const data = await api(`/api/usage?days=${days}${forceRefresh ? "&refresh=1" : ""}`);
    if (days === 7) state.usageSummary = data;
    const tot = data.totals || {};
    const daily = (data.daily || []).slice(-14);
    const maxDay = Math.max(1, ...daily.map((d) => d.total_tokens || 0));
    const byAgent = data.by_agent || [];
    const byNode = data.by_node || [];
    const byModel = data.by_model || [];
    const maxAgent = Math.max(1, ...byAgent.map((x) => x.total_tokens || 0));
    const maxNode = Math.max(1, ...byNode.map((x) => x.total_tokens || 0));
    const maxModel = Math.max(1, ...byModel.map((x) => x.total_tokens || 0));

    const renderRank = (items, maxV, showSub = false) =>
      items.map((x) => {
        const pct = Math.max(2, Math.round(((x.total_tokens || 0) / maxV) * 100));
        return `<div class="usage-rank-row">
          <div class="usage-rank-top">
            <div><strong>${esc(x.key)}</strong>${showSub && x.sub ? ` <span class="pill" style="font-size:10px;padding:1px 6px">${esc(x.sub)}</span>` : ""}</div>
            <div style="font-family:var(--mono);font-weight:700">${fmtTokens(x.total_tokens)}</div>
          </div>
          <div class="bar"><i style="width:${pct}%"></i></div>
          <div class="usage-rank-meta">${t("usageOutLbl")} ${fmtTokens(x.output_tokens)} · ${t("usageInLbl")} ${fmtTokens(x.input_tokens)} · ${t("usageCacheReadLbl")} ${fmtTokens(x.cache_read)}${x.cache_write ? ` · ${t("usageCacheWriteLbl")} ${fmtTokens(x.cache_write)}` : ""} · ${(x.cache_hit_rate || 0).toFixed(1)}% · ${x.requests || 0} ${t("usageReqs")}</div>
        </div>`;
      }).join("");

    body.innerHTML = `
      <div class="toolbar" style="margin-bottom:10px">
        <button class="chip ${days === 1 ? "active" : ""}" data-udays="1">${t("usageToday")}</button>
        <button class="chip ${days === 7 ? "active" : ""}" data-udays="7">${t("usage7d")}</button>
        <button class="chip ${days === 30 ? "active" : ""}" data-udays="30">${t("usage30d")}</button>
        <button class="chip ${days === 0 ? "active" : ""}" data-udays="0">${t("usageAll")}</button>
      </div>
      ${!tot.total_tokens ? `<div class="art-empty">${t("usageEmpty")}</div>` : `
        <div class="usage-kpi-grid">
          <div class="usage-kpi">
            <div class="usage-kpi-lbl">${t("usageTotal")}</div>
            <div class="usage-kpi-val" style="color:var(--blue)">${fmtTokens(tot.total_tokens)}</div>
            <div class="usage-kpi-sub">${(tot.requests || 0).toLocaleString()} ${t("usageReqs")}</div>
          </div>
          <div class="usage-kpi">
            <div class="usage-kpi-lbl">${t("usageOutput")}</div>
            <div class="usage-kpi-val" style="color:var(--green)">${fmtTokens(tot.output_tokens)}</div>
            <div class="usage-kpi-sub">${((tot.output_tokens || 0) * 100 / Math.max(1, tot.total_tokens)).toFixed(2)}% ${t("usageOfTotal")}</div>
          </div>
          <div class="usage-kpi">
            <div class="usage-kpi-lbl">${t("usageInput")}</div>
            <div class="usage-kpi-val">${fmtTokens(tot.input_tokens)}</div>
            <div class="usage-kpi-sub">${t("usageCacheWriteLbl")} ${fmtTokens(tot.cache_write)}</div>
          </div>
          <div class="usage-kpi">
            <div class="usage-kpi-lbl">${t("usageCacheHit")}</div>
            <div class="usage-kpi-val" style="color:var(--purple)">${(tot.cache_hit_rate || 0).toFixed(1)}%</div>
            <div class="usage-kpi-sub">${t("usageCacheReadLbl")} ${fmtTokens(tot.cache_read)}</div>
          </div>
        </div>

        ${daily.length ? `
          <div class="settings-section">
            <div class="settings-title">${t("usageDaily")}</div>
            <div class="usage-bars">
              ${daily.map((d) => {
                const h = Math.max(6, Math.round(((d.total_tokens || 0) / maxDay) * 76));
                const shortD = String(d.date || d.key || "").slice(5);
                return `<div class="usage-bar-col" title="${esc(d.key)}: ${fmtTokens(d.total_tokens)} (out ${fmtTokens(d.output_tokens)})">
                  <div class="usage-bar-val">${fmtTokens(d.total_tokens)}</div>
                  <div class="usage-bar-fill" style="height:${h}px"></div>
                  <div class="usage-bar-lbl">${esc(shortD)}</div>
                </div>`;
              }).join("")}
            </div>
          </div>` : ""}

        <div class="settings-section">
          <div class="settings-title">${t("usageByAgent")}</div>
          ${renderRank(byAgent, maxAgent, false)}
        </div>
        <div class="settings-section">
          <div class="settings-title">${t("usageByNode")}</div>
          ${renderRank(byNode, maxNode, false)}
        </div>
        <div class="settings-section">
          <div class="settings-title">${t("usageByModel")}</div>
          ${renderRank(byModel, maxModel, true)}
        </div>
      `}
    `;

    body.querySelectorAll("[data-udays]").forEach((btn) => {
      btn.onclick = () => renderUsageModal(Number(btn.dataset.udays), false);
    });
  } catch (e) {
    body.innerHTML = `<div class="art-empty" style="color:var(--red)">${esc(e.message)}</div>`;
  }
}

function openUsageModal() {
  showModal($("#usage-modal"));
  renderUsageModal(state.usageDays, false);
}
if ($("#usage-btn")) $("#usage-btn").onclick = openUsageModal;
if ($("#u-modal-close")) $("#u-modal-close").onclick = () => hideModal($("#usage-modal"));
if ($("#u-modal-refresh")) $("#u-modal-refresh").onclick = () => renderUsageModal(state.usageDays, true);

// --- Mesh Clipboard Drop ---
let activeClipNode = "";
function openClipboardModal(node) {
  activeClipNode = node;
  $("#c-modal-title").textContent = `${node} · ${t("clipTitle")}`;
  $("#c-modal-sub").textContent = t("clipSub");
  $("#c-clip-status").textContent = "";
  showModal($("#clip-modal"));
}
$("#c-modal-close").onclick = () => hideModal($("#clip-modal"));
$("#c-clip-send").onclick = async () => {
  if (!activeClipNode) return;
  const text = $("#c-clip-text")?.value ?? "";
  try {
    await api(`/api/nodes/${encodeURIComponent(activeClipNode)}/clipboard`, {
      method: "POST",
      body: JSON.stringify({ text }),
    });
    $("#c-clip-status").textContent = `${t("clipSentOk")} (${text.length} chars)`;
  } catch (e) {
    $("#c-clip-status").textContent = e.message;
  }
};
$("#c-clip-pull").onclick = async () => {
  if (!activeClipNode) return;
  try {
    const res = await api(`/api/nodes/${encodeURIComponent(activeClipNode)}/clipboard`);
    if ($("#c-clip-text")) $("#c-clip-text").value = res.text || "";
    $("#c-clip-status").textContent = `${t("clipPulledOk")} (${(res.text || "").length} chars)`;
  } catch (e) {
    $("#c-clip-status").textContent = e.message;
  }
};
$("#c-clip-copy").onclick = async () => {
  const text = $("#c-clip-text")?.value ?? "";
  try {
    await navigator.clipboard.writeText(text);
    $("#c-clip-status").textContent = t("artCopied");
  } catch (e) {
    $("#c-clip-status").textContent = e.message;
  }
};

// --- Wake-on-LAN ---
async function wakeOfflineNode(node) {
  const nObj = state.fleet.find((x) => x.hello.node_name === node);
  let mac = nObj?.hello?.lan_mac || "";
  if (!mac) {
    const input = window.prompt(t("wakePromptMac") + node);
    if (!input || !input.trim()) return;
    mac = input.trim();
  }
  try {
    const res = await api(`/api/nodes/${encodeURIComponent(node)}/wol`, {
      method: "POST",
      body: JSON.stringify({ mac }),
    });
    alert(`${t("wakeSent")}${res.sender_node} (${res.mac})`);
  } catch (e) {
    alert(e.message);
  }
}

// --- Alert Policy & Quiet Hours Settings ---
async function openSettingsModal() {
  const body = $("#s-modal-body");
  if (!body) return;
  body.innerHTML = `<div class="art-empty">${t("artLoading")}</div>`;
  showModal($("#settings-modal"));
  try {
    const pol = await api("/api/settings/alerts");
    const nodes = state.fleet.map((n) => n.hello.node_name);
    const ov = pol.node_overrides || {};
    body.innerHTML = `
      <form id="settings-form">
        <div class="settings-section">
          <div class="settings-title">${t("globalThresholds")}</div>
          <div class="settings-row">
            <label for="set-disk">${t("minDiskLabel")}</label>
            <input type="number" step="1" min="1" id="set-disk" value="${Number(pol.min_disk_gb || 15)}" />
          </div>
          <div class="settings-row">
            <label for="set-gpu">${t("maxGpuLabel")}</label>
            <input type="number" step="1" min="40" max="110" id="set-gpu" value="${Number(pol.max_gpu_temp || 85)}" />
          </div>
        </div>
        <div class="settings-section">
          <div class="settings-title">${t("quietTitle")}</div>
          <div class="settings-row">
            <label for="set-quiet-on">${t("quietEnable")}</label>
            <input type="checkbox" id="set-quiet-on" ${pol.quiet_enabled ? "checked" : ""} style="width:18px;height:18px" />
          </div>
          <div class="settings-row">
            <label for="set-quiet-start">${t("quietStart")}</label>
            <input type="time" id="set-quiet-start" value="${esc(pol.quiet_start || "23:00")}" />
          </div>
          <div class="settings-row">
            <label for="set-quiet-end">${t("quietEnd")}</label>
            <input type="time" id="set-quiet-end" value="${esc(pol.quiet_end || "08:00")}" />
          </div>
        </div>
        ${nodes.length ? `
        <div class="settings-section">
          <div class="settings-title">${t("perNodeTitle")}</div>
          ${nodes.map((nd) => {
            const cur = ov[nd] || {};
            return `<div class="settings-row">
              <strong>${esc(nd)}</strong>
              <div style="display:flex;gap:6px;align-items:center">
                <input type="number" step="1" min="0" data-ov-disk="${esc(nd)}" value="${Number(cur.min_disk_gb || 0)}" placeholder="GB" title="Disk GB" style="width:74px" />
                <span class="muted">GB</span>
                <input type="number" step="1" min="0" data-ov-gpu="${esc(nd)}" value="${Number(cur.max_gpu_temp || 0)}" placeholder="°C" title="GPU °C" style="width:68px" />
                <span class="muted">°C</span>
              </div>
            </div>`;
          }).join("")}
        </div>` : ""}
        <div style="display:flex;align-items:center;gap:10px">
          <button type="submit" class="btn btn-primary" id="settings-save-btn">${t("saveSettings")}</button>
          <span class="muted" id="settings-status" style="font-size:12px"></span>
        </div>
      </form>
    `;
    $("#settings-form").onsubmit = async (e) => {
      e.preventDefault();
      const overrides = {};
      body.querySelectorAll("[data-ov-disk]").forEach((inp) => {
        const nd = inp.dataset.ovDisk;
        const dVal = Number(inp.value) || 0;
        const gVal = Number(body.querySelector(`[data-ov-gpu="${CSS.escape(nd)}"]`)?.value) || 0;
        if (dVal > 0 || gVal > 0) overrides[nd] = { min_disk_gb: dVal, max_gpu_temp: gVal };
      });
      await api("/api/settings/alerts", {
        method: "PUT",
        body: JSON.stringify({
          min_disk_gb: Number($("#set-disk").value) || 15,
          max_gpu_temp: Number($("#set-gpu").value) || 85,
          quiet_enabled: !!$("#set-quiet-on").checked,
          quiet_start: $("#set-quiet-start").value || "23:00",
          quiet_end: $("#set-quiet-end").value || "08:00",
          node_overrides: overrides,
        }),
      });
      $("#settings-status").textContent = t("savedOk");
      setTimeout(() => { if ($("#settings-status")) $("#settings-status").textContent = ""; }, 1800);
    };
  } catch (e) {
    body.innerHTML = `<div class="art-empty" style="color:var(--red)">${esc(e.message)}</div>`;
  }
}
if ($("#settings-btn")) $("#settings-btn").onclick = openSettingsModal;
if ($("#s-modal-close")) $("#s-modal-close").onclick = () => hideModal($("#settings-modal"));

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
      loadUIPrefs(),
      loadUsageSummary(),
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
