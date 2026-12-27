package station

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

const tokenCacheSchemaVersion = 1

type seenTokenUsage struct {
	Input  int64 `json:"i,omitempty"`
	CRead  int64 `json:"r,omitempty"`
	CWrite int64 `json:"w,omitempty"`
	Output int64 `json:"o,omitempty"`
}

type cachedTokenFile struct {
	Agent      string                         `json:"agent"`
	Size       int64                          `json:"size"`
	ModTime    int64                          `json:"mod_time"`
	Offset     int64                          `json:"offset"`
	Buckets    map[string]*proto.TokenBucket  `json:"buckets"`
	RecentSeen map[string]seenTokenUsage      `json:"recent_seen,omitempty"`
	RecentOrder []string                      `json:"recent_order,omitempty"`
}

type tokenCacheDisk struct {
	Version int                         `json:"version"`
	Files   map[string]*cachedTokenFile `json:"files"`
}

type TokenTracker struct {
	nodeName  string
	homeDir   string
	cachePath string
	mu        sync.Mutex
	cache     tokenCacheDisk
	lastScan  time.Time
}

func NewTokenTracker(nodeName, homeDir string) *TokenTracker {
	if homeDir == "" {
		homeDir, _ = os.UserHomeDir()
	}
	cachePath := ""
	if homeDir != "" {
		cachePath = filepath.Join(homeDir, ".topos", "token-cache.json")
	}
	tt := &TokenTracker{
		nodeName:  nodeName,
		homeDir:   homeDir,
		cachePath: cachePath,
		cache: tokenCacheDisk{
			Version: tokenCacheSchemaVersion,
			Files:   make(map[string]*cachedTokenFile),
		},
	}
	tt.loadCache()
	return tt
}

func (tt *TokenTracker) loadCache() {
	if tt.cachePath == "" {
		return
	}
	raw, err := os.ReadFile(tt.cachePath)
	if err != nil {
		return
	}
	var disk tokenCacheDisk
	if err := json.Unmarshal(raw, &disk); err == nil && disk.Version == tokenCacheSchemaVersion && disk.Files != nil {
		tt.cache = disk
	}
}

func (tt *TokenTracker) saveCacheLocked() {
	if tt.cachePath == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(tt.cachePath), 0o755)
	raw, err := json.Marshal(tt.cache)
	if err != nil {
		return
	}
	tmp := tt.cachePath + ".tmp"
	if os.WriteFile(tmp, raw, 0o600) == nil {
		_ = os.Rename(tmp, tt.cachePath)
	}
}

func (tt *TokenTracker) Collect(force bool) proto.TokenUsageReport {
	tt.mu.Lock()
	defer tt.mu.Unlock()

	if force || tt.lastScan.IsZero() || time.Since(tt.lastScan) >= 15*time.Second {
		tt.scanAllLocked()
		tt.lastScan = time.Now()
	}

	merged := make(map[string]*proto.TokenBucket)
	for _, cf := range tt.cache.Files {
		for k, b := range cf.Buckets {
			if b == nil {
				continue
			}
			dst, ok := merged[k]
			if !ok {
				cp := *b
				cp.NodeName = tt.nodeName
				merged[k] = &cp
			} else {
				dst.InputTokens += b.InputTokens
				dst.CacheRead += b.CacheRead
				dst.CacheWrite += b.CacheWrite
				dst.OutputTokens += b.OutputTokens
				dst.Requests += b.Requests
			}
		}
	}

	out := make([]proto.TokenBucket, 0, len(merged))
	for _, b := range merged {
		if b.InputTokens+b.CacheRead+b.CacheWrite+b.OutputTokens <= 0 {
			continue
		}
		out = append(out, *b)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Date != out[j].Date {
			return out[i].Date > out[j].Date
		}
		if out[i].Agent != out[j].Agent {
			return out[i].Agent < out[j].Agent
		}
		return out[i].Model < out[j].Model
	})

	return proto.TokenUsageReport{
		NodeName:  tt.nodeName,
		UpdatedAt: time.Now().Unix(),
		Buckets:   out,
	}
}

type discoveredLog struct {
	path  string
	agent string
}

func (tt *TokenTracker) discoverLogFiles() []discoveredLog {
	if tt.homeDir == "" {
		return nil
	}
	var list []discoveredLog

	// 1. Claude Code: ~/.claude/projects/*/*.jsonl
	claudeRoot := filepath.Join(tt.homeDir, ".claude", "projects")
	if projDirs, err := os.ReadDir(claudeRoot); err == nil {
		for _, pd := range projDirs {
			if !pd.IsDir() {
				continue
			}
			dir := filepath.Join(claudeRoot, pd.Name())
			if files, err := os.ReadDir(dir); err == nil {
				for _, f := range files {
					if !f.IsDir() && strings.HasSuffix(f.Name(), ".jsonl") {
						list = append(list, discoveredLog{path: filepath.Join(dir, f.Name()), agent: "claude"})
					}
				}
			}
		}
	}

	// 2. Codex: ~/.codex/sessions/**/*.jsonl
	codexRoot := filepath.Join(tt.homeDir, ".codex", "sessions")
	if _, err := os.Stat(codexRoot); err == nil {
		_ = filepath.WalkDir(codexRoot, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if !d.IsDir() && strings.HasSuffix(d.Name(), ".jsonl") {
				list = append(list, discoveredLog{path: p, agent: "codex"})
			}
			return nil
		})
	}

	// 3. Antigravity CLI (agy): ~/.gemini/antigravity-cli/brain/*/.system_generated/logs/transcript.jsonl
	for _, sub := range []string{"antigravity-cli", "antigravity"} {
		brainRoot := filepath.Join(tt.homeDir, ".gemini", sub, "brain")
		if dirs, err := os.ReadDir(brainRoot); err == nil {
			for _, d := range dirs {
				if !d.IsDir() {
					continue
				}
				tp := filepath.Join(brainRoot, d.Name(), ".system_generated", "logs", "transcript.jsonl")
				if fi, err := os.Stat(tp); err == nil && !fi.IsDir() {
					list = append(list, discoveredLog{path: tp, agent: "agy"})
				}
			}
		}
	}
	return list
}

func (tt *TokenTracker) scanAllLocked() {
	discovered := tt.discoverLogFiles()
	present := make(map[string]bool, len(discovered))
	changed := false

	for _, item := range discovered {
		present[item.path] = true
		fi, err := os.Stat(item.path)
		if err != nil || !fi.Mode().IsRegular() || fi.Size() == 0 {
			continue
		}
		cf := tt.cache.Files[item.path]
		if cf != nil && cf.Size == fi.Size() && cf.ModTime == fi.ModTime().Unix() {
			continue // unchanged — 0 bytes read
		}
		// If file was truncated/replaced, reset offset and buckets
		if cf == nil || fi.Size() < cf.Offset {
			cf = &cachedTokenFile{
				Agent:      item.agent,
				Buckets:    make(map[string]*proto.TokenBucket),
				RecentSeen: make(map[string]seenTokenUsage),
			}
			tt.cache.Files[item.path] = cf
		}
		if cf.Buckets == nil {
			cf.Buckets = make(map[string]*proto.TokenBucket)
		}
		if cf.RecentSeen == nil {
			cf.RecentSeen = make(map[string]seenTokenUsage)
		}
		if err := parseLogFileIncremental(item.path, item.agent, cf, fi.ModTime()); err == nil {
			cf.Size = fi.Size()
			cf.ModTime = fi.ModTime().Unix()
			changed = true
		}
	}

	// Prune deleted files from cache
	for p := range tt.cache.Files {
		if !present[p] {
			delete(tt.cache.Files, p)
			changed = true
		}
	}
	if changed {
		tt.saveCacheLocked()
	}
}

func addUsageToCache(cf *cachedTokenFile, dedupID, date, agent, model string, inTok, cRead, cWrite, outTok int64) {
	if inTok < 0 {
		inTok = 0
	}
	if cRead < 0 {
		cRead = 0
	}
	if cWrite < 0 {
		cWrite = 0
	}
	if outTok < 0 {
		outTok = 0
	}
	if inTok+cRead+cWrite+outTok == 0 {
		return
	}
	if model == "" {
		model = agent
	}
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	var reqDelta int64 = 1
	dIn, dRead, dWrite, dOut := inTok, cRead, cWrite, outTok

	if dedupID != "" {
		if prev, ok := cf.RecentSeen[dedupID]; ok {
			reqDelta = 0
			dIn = max64(0, inTok-prev.Input)
			dRead = max64(0, cRead-prev.CRead)
			dWrite = max64(0, cWrite-prev.CWrite)
			dOut = max64(0, outTok-prev.Output)
			if dIn == 0 && dRead == 0 && dWrite == 0 && dOut == 0 {
				return
			}
			cf.RecentSeen[dedupID] = seenTokenUsage{
				Input:  max64(prev.Input, inTok),
				CRead:  max64(prev.CRead, cRead),
				CWrite: max64(prev.CWrite, cWrite),
				Output: max64(prev.Output, outTok),
			}
		} else {
			cf.RecentSeen[dedupID] = seenTokenUsage{Input: inTok, CRead: cRead, CWrite: cWrite, Output: outTok}
			cf.RecentOrder = append(cf.RecentOrder, dedupID)
			// Keep ring bounded to last 96 IDs per file so cache stays tiny
			for len(cf.RecentOrder) > 96 {
				old := cf.RecentOrder[0]
				cf.RecentOrder = cf.RecentOrder[1:]
				delete(cf.RecentSeen, old)
			}
		}
	}

	key := date + "|" + agent + "|" + model
	b, ok := cf.Buckets[key]
	if !ok {
		b = &proto.TokenBucket{Date: date, Agent: agent, Model: model}
		cf.Buckets[key] = b
	}
	b.InputTokens += dIn
	b.CacheRead += dRead
	b.CacheWrite += dWrite
	b.OutputTokens += dOut
	b.Requests += reqDelta
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func parseDateLocal(ts string, fallback time.Time) string {
	ts = strings.TrimSpace(ts)
	if ts != "" {
		if t, err := time.Parse(time.RFC3339Nano, ts); err == nil {
			return t.Local().Format("2006-01-02")
		}
		if t, err := time.Parse(time.RFC3339, ts); err == nil {
			return t.Local().Format("2006-01-02")
		}
		if len(ts) >= 10 && ts[4] == '-' && ts[7] == '-' {
			return ts[:10]
		}
	}
	return fallback.Local().Format("2006-01-02")
}

func parseLogFileIncremental(path, agent string, cf *cachedTokenFile, modTime time.Time) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	if cf.Offset > 0 {
		if _, err := f.Seek(cf.Offset, io.SeekStart); err != nil {
			return err
		}
	}

	br := bufio.NewReaderSize(f, 256*1024)
	pos := cf.Offset

	for {
		line, err := br.ReadBytes('\n')
		if len(line) > 0 {
			// Only advance offset past complete newline-terminated lines so half-written lines are re-read cleanly
			if line[len(line)-1] != '\n' && err == io.EOF {
				break
			}
			pos += int64(len(line))
			trimmed := bytes.TrimSpace(line)
			if len(trimmed) > 0 && trimmed[0] == '{' {
				switch agent {
				case "claude":
					parseClaudeLine(trimmed, cf, modTime)
				case "codex":
					parseCodexLine(trimmed, cf, modTime)
				case "agy":
					parseAgyLine(trimmed, cf, modTime)
				}
			}
		}
		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}
	}
	cf.Offset = pos
	return nil
}

var (
	kwUsage          = []byte(`"usage"`)
	kwOutputTokens   = []byte(`"output_tokens"`)
	kwTokenUsageRec  = []byte(`"token_usage_record"`)
	kwInputTokens    = []byte(`"input_tokens"`)
	kwCacheReadToken = []byte(`"cache_read_tokens"`)
)

func parseClaudeLine(line []byte, cf *cachedTokenFile, modTime time.Time) {
	if !bytes.Contains(line, kwUsage) || !bytes.Contains(line, kwOutputTokens) {
		return
	}
	var env struct {
		Timestamp string `json:"timestamp"`
		RequestID string `json:"requestId"`
		Message   *struct {
			ID    string `json:"id"`
			Model string `json:"model"`
			Usage *struct {
				InputTokens              int64 `json:"input_tokens"`
				CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
				CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
				OutputTokens             int64 `json:"output_tokens"`
			} `json:"usage"`
		} `json:"message"`
	}
	if err := json.Unmarshal(line, &env); err != nil || env.Message == nil || env.Message.Usage == nil {
		return
	}
	u := env.Message.Usage
	dedupID := env.Message.ID
	if dedupID == "" {
		dedupID = env.RequestID
	}
	date := parseDateLocal(env.Timestamp, modTime)
	addUsageToCache(cf, dedupID, date, "claude", env.Message.Model, u.InputTokens, u.CacheReadInputTokens, u.CacheCreationInputTokens, u.OutputTokens)
}

func parseCodexLine(line []byte, cf *cachedTokenFile, modTime time.Time) {
	if !bytes.Contains(line, kwTokenUsageRec) {
		return
	}
	var env struct {
		Timestamp string `json:"timestamp"`
		Type      string `json:"type"`
		Payload   *struct {
			ResponseID string `json:"response_id"`
			Model      string `json:"model"`
			Usage      *struct {
				InputTokens           int64 `json:"input_tokens"`
				CachedInputTokens     int64 `json:"cached_input_tokens"`
				CacheWriteInputTokens int64 `json:"cache_write_input_tokens"`
				OutputTokens          int64 `json:"output_tokens"`
			} `json:"usage"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(line, &env); err != nil || env.Type != "token_usage_record" || env.Payload == nil || env.Payload.Usage == nil {
		return
	}
	u := env.Payload.Usage
	// In OpenAI/Codex usage, input_tokens includes cached_input_tokens
	uncached := u.InputTokens - u.CachedInputTokens
	if uncached < 0 {
		uncached = 0
	}
	date := parseDateLocal(env.Timestamp, modTime)
	addUsageToCache(cf, env.Payload.ResponseID, date, "codex", env.Payload.Model, uncached, u.CachedInputTokens, u.CacheWriteInputTokens, u.OutputTokens)
}

func parseAgyLine(line []byte, cf *cachedTokenFile, modTime time.Time) {
	if !bytes.Contains(line, kwOutputTokens) && !bytes.Contains(line, kwInputTokens) && !bytes.Contains(line, kwCacheReadToken) {
		return
	}
	var env struct {
		StepIndex       int64  `json:"step_index"`
		CreatedAt       string `json:"created_at"`
		Model           string `json:"model"`
		InputTokens     int64  `json:"input_tokens"`
		CacheReadTokens int64  `json:"cache_read_tokens"`
		OutputTokens    int64  `json:"output_tokens"`
	}
	if err := json.Unmarshal(line, &env); err != nil {
		return
	}
	if env.InputTokens+env.CacheReadTokens+env.OutputTokens <= 0 {
		return
	}
	dedupID := ""
	if env.StepIndex > 0 {
		dedupID = "step-" + strconv.FormatInt(env.StepIndex, 10)
	}
	date := parseDateLocal(env.CreatedAt, modTime)
	addUsageToCache(cf, dedupID, date, "agy", env.Model, env.InputTokens, env.CacheReadTokens, 0, env.OutputTokens)
}
