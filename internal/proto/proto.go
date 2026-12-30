package proto

import (
	"encoding/json"
	"time"
)

type StationHello struct {
	NodeName     string   `json:"node_name"`
	OS           string   `json:"os"`
	Arch         string   `json:"arch"`
	EasyTierIP   string   `json:"easytier_ip,omitempty"`
	DirectURL    string   `json:"direct_url,omitempty"`
	LANMAC       string   `json:"lan_mac,omitempty"`
	Hostname     string   `json:"hostname"`
	HasHerdr     bool     `json:"has_herdr"`
	HasTmux      bool     `json:"has_tmux,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
	Version      string   `json:"version"`
}

type DiskInfo struct {
	Mount       string  `json:"mount"`
	TotalGB     float64 `json:"total_gb"`
	FreeGB      float64 `json:"free_gb"`
	UsedPercent float64 `json:"used_percent"`
}

type GPUInfo struct {
	Name        string  `json:"name"`
	UtilPercent float64 `json:"util_percent"`
	MemUsedMB   float64 `json:"mem_used_mb"`
	MemTotalMB  float64 `json:"mem_total_mb"`
	TempC       float64 `json:"temp_c"`
	PowerW      float64 `json:"power_w"`
}

type BatteryInfo struct {
	Percent  float64 `json:"percent"`
	Charging bool    `json:"charging"`
	Plugged  bool    `json:"plugged"`
}

type EasyTierPeer struct {
	Hostname string  `json:"hostname"`
	IPv4     string  `json:"ipv4"`
	Cost     string  `json:"cost"`
	LatMS    float64 `json:"lat_ms"`
	LossRate string  `json:"loss_rate"`
	Tunnel   string  `json:"tunnel"`
}

type HardwareMetrics struct {
	Timestamp     int64          `json:"ts"`
	CPUPercent    float64        `json:"cpu_percent"`
	CPUCores      int            `json:"cpu_cores"`
	Load1         float64        `json:"load1,omitempty"`
	MemUsedGB     float64        `json:"mem_used_gb"`
	MemTotalGB    float64        `json:"mem_total_gb"`
	MemPercent    float64        `json:"mem_percent"`
	SwapPercent   float64        `json:"swap_percent,omitempty"`
	Disk          DiskInfo       `json:"disk"`
	Disks         []DiskInfo     `json:"disks,omitempty"`
	NetRxKBps     float64        `json:"net_rx_kbps"`
	NetTxKBps     float64        `json:"net_tx_kbps"`
	UptimeSec     uint64         `json:"uptime_sec"`
	ThermalState  string         `json:"thermal_state,omitempty"`
	Battery       *BatteryInfo   `json:"battery,omitempty"`
	GPUs          []GPUInfo      `json:"gpus,omitempty"`
	EasyTierPeers []EasyTierPeer `json:"easytier_peers,omitempty"`
}

type AgentInfo struct {
	NodeName       string `json:"node_name"`
	Agent          string `json:"agent"`
	Status         string `json:"status"`
	PaneID         string `json:"pane_id"`
	WorkspaceID    string `json:"workspace_id,omitempty"`
	WorkspaceLabel string `json:"workspace_label,omitempty"`
	WorkspaceNum   int    `json:"workspace_num,omitempty"`
	TabID          string `json:"tab_id,omitempty"`
	TabLabel       string `json:"tab_label,omitempty"`
	Cwd            string `json:"cwd,omitempty"`
	Title          string `json:"title,omitempty"`
	SessionID      string `json:"session_id,omitempty"`
	Focused        bool   `json:"focused,omitempty"`
	StateChangeSeq int64  `json:"state_change_seq,omitempty"`
	AlertKind      string `json:"alert_kind,omitempty"`    // auth_required | quota | error
	AlertMessage   string `json:"alert_message,omitempty"`
}

type StationSnapshot struct {
	NodeName string          `json:"node_name"`
	Metrics  HardwareMetrics `json:"metrics"`
	Agents   []AgentInfo     `json:"agents"`
}

// WSMessage is the wire envelope between Hub and Station daemons.
type WSMessage struct {
	Type    string          `json:"type"` // hello, snapshot, rpc_req, rpc_resp, mem_push, ping, pong
	ID      string          `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
	Error   string          `json:"error,omitempty"`
}

// RPC payloads
type AgentReadReq struct {
	Target string `json:"target"`
	Lines  int    `json:"lines"`
	Source string `json:"source,omitempty"` // visible | recent | recent-unwrapped
	Format string `json:"format,omitempty"` // ansi | text
}

type AgentReadResp struct {
	Output string `json:"output"`
}

type AgentPromptReq struct {
	Target     string `json:"target"`
	Text       string `json:"text"`
	Wait       bool   `json:"wait,omitempty"`
	TimeoutSec int    `json:"timeout_sec,omitempty"`
	Raw        bool   `json:"raw,omitempty"` // use pane send-text + enter so even working panes accept input
}

type AgentPromptResp struct {
	OK     bool   `json:"ok"`
	Output string `json:"output,omitempty"`
}

type AgentSendKeysReq struct {
	Target string   `json:"target"`
	Keys   []string `json:"keys"`
}

type AgentUploadReq struct {
	Filename string `json:"filename"`
	DataB64  string `json:"data_b64"`
}

type AgentUploadResp struct {
	Path     string `json:"path"`
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
}

type FileEntry struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	RelPath string `json:"rel_path,omitempty"`
	IsDir   bool   `json:"is_dir,omitempty"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"mod_time"` // unix seconds
	Kind    string `json:"kind"`     // dir | image | video | audio | pdf | markdown | html | text | other
	Mime    string `json:"mime,omitempty"`
	Source  string `json:"source,omitempty"` // brain | scratch | upload | session | terminal | workspace
}

type AgentArtifactsReq struct {
	PaneID    string `json:"pane_id"`
	Agent     string `json:"agent,omitempty"`
	SessionID string `json:"session_id,omitempty"`
	Cwd       string `json:"cwd,omitempty"`
	Filter    string `json:"filter,omitempty"` // artifacts | media | all
	Limit     int    `json:"limit,omitempty"`
}

type AgentArtifactsResp struct {
	Agent        string      `json:"agent,omitempty"`
	SessionID    string      `json:"session_id,omitempty"`
	SessionDir   string      `json:"session_dir,omitempty"`
	HomeDir      string      `json:"home_dir,omitempty"`
	UploadsDir   string      `json:"uploads_dir,omitempty"`
	DetectedDirs []string    `json:"detected_dirs,omitempty"`
	Entries      []FileEntry `json:"entries"`
}

type FileListReq struct {
	Dir    string `json:"dir,omitempty"`
	Mode   string `json:"mode,omitempty"`   // recent | browse
	Filter string `json:"filter,omitempty"` // media | artifacts | all
	Limit  int    `json:"limit,omitempty"`
}

type FileListResp struct {
	Dir        string      `json:"dir"`
	HomeDir    string      `json:"home_dir,omitempty"`
	UploadsDir string      `json:"uploads_dir,omitempty"`
	ParentDir  string      `json:"parent_dir,omitempty"`
	Mode       string      `json:"mode"`
	Truncated  bool        `json:"truncated,omitempty"`
	Entries    []FileEntry `json:"entries"`
}

type FileReadReq struct {
	Path     string `json:"path"`
	Offset   int64  `json:"offset,omitempty"`
	Length   int64  `json:"length,omitempty"`
	MetaOnly bool   `json:"meta_only,omitempty"`
}

type FileReadResp struct {
	Path    string `json:"path"`
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"mod_time"`
	Mime    string `json:"mime"`
	Kind    string `json:"kind"`
	Offset  int64  `json:"offset"`
	DataB64 string `json:"data_b64,omitempty"`
}

type AgentCreateReq struct {
	Label string `json:"label,omitempty"`
	Cwd   string `json:"cwd,omitempty"`
	Agent string `json:"agent,omitempty"` // claude | codex | agy | gemini | opencode | shell
}

type AgentCreateResp struct {
	PaneID      string `json:"pane_id"`
	WorkspaceID string `json:"workspace_id,omitempty"`
	Backend     string `json:"backend"`
}

type ProcessInfo struct {
	PID        int32   `json:"pid"`
	Name       string  `json:"name"`
	CPUPercent float64 `json:"cpu_percent,omitempty"`
	MemMB      float64 `json:"mem_mb,omitempty"`
	GPUMemMB   float64 `json:"gpu_mem_mb,omitempty"`
}

type TopProcsResp struct {
	TopCPU []ProcessInfo `json:"top_cpu,omitempty"`
	TopMem []ProcessInfo `json:"top_mem,omitempty"`
	TopGPU []ProcessInfo `json:"top_gpu,omitempty"`
}

// Interactive PTY relay messages multiplexed over Hub <-> Station WS
type TermOpen struct {
	SessionID string `json:"session_id"`
	Target    string `json:"target"`
	Cols      uint16 `json:"cols"`
	Rows      uint16 `json:"rows"`
}

type TermData struct {
	SessionID string `json:"session_id"`
	DataB64   string `json:"data_b64"`
}

type TermResize struct {
	SessionID string `json:"session_id"`
	Cols      uint16 `json:"cols"`
	Rows      uint16 `json:"rows"`
}

type TermClose struct {
	SessionID string `json:"session_id"`
	Reason    string `json:"reason,omitempty"`
}

// MemoryDoc represents a memory note in one of 3 explicit scopes:
// - local: strictly device-only, NEVER leaves the station unless explicitly viewed via RPC
// - project: synced ONLY to whitelisted stations for this project
// - shared: synced across all stations and mobile UI
type MemoryDoc struct {
	ID         string    `json:"id"`
	Scope      string    `json:"scope"` // local | project | shared
	Project    string    `json:"project,omitempty"`
	NodeName   string    `json:"node_name,omitempty"` // populated for local scope
	Title        string    `json:"title"`
	Content      string    `json:"content"`
	Revision     int64     `json:"revision,omitempty"`
	BaseRevision int64     `json:"base_revision,omitempty"`
	UpdatedAt    time.Time `json:"updated_at"`
	OriginNode   string    `json:"origin_node,omitempty"`
}

type ProjectACL struct {
	Project      string   `json:"project"`
	AllowedNodes []string `json:"allowed_nodes"`
}

// TalkMessage records cross-device Agent-to-Agent collaboration.
type TalkMessage struct {
	ID        string    `json:"id"`
	Room      string    `json:"room"`
	FromNode  string    `json:"from_node"`
	FromAgent string    `json:"from_agent"`
	ToNode    string    `json:"to_node"`
	ToAgent   string    `json:"to_agent"` // pane_id or "auto"
	Content   string    `json:"content"`
	Reply     string    `json:"reply,omitempty"`
	Status    string    `json:"status"` // pending_approval | running | done | denied | failed
	Hops      int       `json:"hops"`
	MaxHops   int       `json:"max_hops"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type NodeStatusView struct {
	Hello      StationHello     `json:"hello"`
	Online     bool             `json:"online"`
	LastSeen   time.Time        `json:"last_seen"`
	Metrics    *HardwareMetrics `json:"metrics,omitempty"`
	AgentCount int              `json:"agent_count"`
	Agents     []AgentInfo      `json:"agents,omitempty"`
}

type MetricPoint struct {
	TS         int64   `json:"ts"`
	CPUPercent float64 `json:"cpu_percent"`
	MemPercent float64 `json:"mem_percent"`
	DiskFreeGB float64 `json:"disk_free_gb"`
	GPUUtil    float64 `json:"gpu_util"`
	GPUTempC   float64 `json:"gpu_temp_c"`
	NetRxKBps  float64 `json:"net_rx_kbps"`
	NetTxKBps  float64 `json:"net_tx_kbps"`
}

type AgentWatch struct {
	NodeName  string    `json:"node_name"`
	PaneID    string    `json:"pane_id"`
	CreatedAt time.Time `json:"created_at"`
}

type ListeningPort struct {
	Port    int    `json:"port"`
	PID     int32  `json:"pid,omitempty"`
	Process string `json:"process,omitempty"`
	Addr    string `json:"addr,omitempty"`
}

type PortListResp struct {
	Ports []ListeningPort `json:"ports"`
}

type HTTPProxyReq struct {
	Port    int               `json:"port"`
	Method  string            `json:"method"`
	Path    string            `json:"path"`
	Query   string            `json:"query,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	BodyB64 string            `json:"body_b64,omitempty"`
}

type HTTPProxyResp struct {
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers,omitempty"`
	BodyB64 string            `json:"body_b64,omitempty"`
}

// Local WebSocket proxy messages multiplexed over Hub <-> Station WS
type WSProxyOpen struct {
	SessionID string            `json:"session_id"`
	Port      int               `json:"port"`
	Path      string            `json:"path"`
	Query     string            `json:"query,omitempty"`
	Headers   map[string]string `json:"headers,omitempty"`
}

type WSProxyFrame struct {
	SessionID   string `json:"session_id"`
	MessageType int    `json:"message_type"` // 1=text, 2=binary
	DataB64     string `json:"data_b64"`
}

type WSProxyClose struct {
	SessionID string `json:"session_id"`
	Reason    string `json:"reason,omitempty"`
}

type WoLReq struct {
	MAC       string `json:"mac"`
	Broadcast string `json:"broadcast,omitempty"`
}

type ClipboardReq struct {
	Text string `json:"text"`
}

type ClipboardResp struct {
	Text string `json:"text"`
}

type FileSaveReq struct {
	Filename string `json:"filename"`
	DestDir  string `json:"dest_dir,omitempty"`
	DataB64  string `json:"data_b64"`
}

type FileSaveResp struct {
	Path     string `json:"path"`
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
}

type FilePullReq struct {
	URL      string `json:"url"`
	Filename string `json:"filename"`
	DestDir  string `json:"dest_dir,omitempty"`
	MaxBytes int64  `json:"max_bytes,omitempty"`
}

type UIPrefs struct {
	PinnedAgents   []string `json:"pinned_agents"`
	CustomSnippets []string `json:"custom_snippets"`
}

type NodeAlertOverride struct {
	MinDiskFreeGB float64 `json:"min_disk_gb,omitempty"`
	MaxGPUTempC   float64 `json:"max_gpu_temp,omitempty"`
}

type WoLTarget struct {
	MAC        string `json:"mac"`
	SenderNode string `json:"sender_node,omitempty"`
	Broadcast  string `json:"broadcast,omitempty"`
}

type AlertPolicy struct {
	MinDiskFreeGB float64                      `json:"min_disk_gb"`
	MaxGPUTempC   float64                      `json:"max_gpu_temp"`
	QuietEnabled  bool                         `json:"quiet_enabled"`
	QuietStart    string                       `json:"quiet_start,omitempty"` // "HH:MM"
	QuietEnd      string                       `json:"quiet_end,omitempty"`   // "HH:MM"
	NodeOverrides map[string]NodeAlertOverride `json:"node_overrides,omitempty"`
	WoLTargets    map[string]WoLTarget         `json:"wol_targets,omitempty"`
}

type TokenBucket struct {
	NodeName     string `json:"node_name,omitempty"`
	Date         string `json:"date"`  // YYYY-MM-DD (local date)
	Agent        string `json:"agent"` // claude | codex | agy
	Model        string `json:"model"`
	InputTokens  int64  `json:"input_tokens"`
	CacheRead    int64  `json:"cache_read"`
	CacheWrite   int64  `json:"cache_write"`
	OutputTokens int64  `json:"output_tokens"`
	Requests     int64  `json:"requests"`
}

type TokenUsageReport struct {
	NodeName  string        `json:"node_name"`
	UpdatedAt int64         `json:"updated_at"`
	Buckets   []TokenBucket `json:"buckets"`
}
