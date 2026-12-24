package station

import (
	"context"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
	"github.com/SnowWarri0r/topos/internal/tmux"
)

const (
	sessionLogTailBytes = 16 << 20 // 16 MiB tail scan (fast even on 1 GB Claude logs with base64 images)
	agyLogTailBytes     = 8 << 20
)

const artifactExtPattern = `(?:png|jpe?g|webp|gif|svg|avif|bmp|ico|mp4|webm|mov|m4v|mkv|ogv|mp3|wav|m4a|ogg|opus|flac|aac|pdf|html?|md|markdown)`

var (
	unixArtifactPathRe = regexp.MustCompile(`(?i)(?:file://)?(/(?:Users|home|tmp|var|opt|mnt|Volumes|workspace|data|srv|root)/[^\s"'<>|` + "`" + `,;\)\]\}\\]+\.` + artifactExtPattern + `)`)
	homeArtifactPathRe = regexp.MustCompile(`(?i)(~/[^\s"'<>|` + "`" + `,;\)\]\}\\]+\.` + artifactExtPattern + `)`)
	winArtifactPathRe  = regexp.MustCompile(`(?i)(?:file:///)?([A-Za-z]:[/\\][^\s"'<>|` + "`" + `,;\)\]\}]+\.` + artifactExtPattern + `)`)

	unixHomeProjectRe = regexp.MustCompile(`(/(?:Users|home)/[^/\s"'<>|\\]+/[A-Za-z0-9._-]+)`)
	winHomeProjectRe  = regexp.MustCompile(`([A-Za-z]:[/\\]Users[/\\][^/\\\s"'<>|]+[/\\][A-Za-z0-9._-]+)`)
)

var noiseFileBasenames = map[string]bool{
	"SKILL.MD":        true,
	"CLAUDE.MD":       true,
	"AGENTS.MD":       true,
	"GEMINI.MD":       true,
	"INSTRUCTIONS.MD": true,
	"MEMORY.MD":       true,
}

func isNoiseArtifactPath(p string) bool {
	sl := filepath.ToSlash(p)
	low := strings.ToLower(sl)
	badSubstrs := []string{
		"/.claude/",
		"/.codex/",
		"/.agents/",
		"/.gemini/antigravity-cli/builtin/",
		"/.gemini/antigravity-cli/skills/",
		"/.tempmediastorage/",
		"/.system_generated/",
		"/node_modules/",
		"/.git/",
		"/.cache/",
		"/.venv/",
		"/__pycache__/",
	}
	for _, b := range badSubstrs {
		if strings.Contains(low, b) {
			return true
		}
	}
	base := strings.ToUpper(filepath.Base(p))
	if noiseFileBasenames[base] || strings.HasSuffix(low, ".metadata.json") {
		return true
	}
	return false
}

func isHomeOrRootDir(dir, home string) bool {
	if dir == "" {
		return true
	}
	c := filepath.Clean(dir)
	if home != "" && samePath(c, filepath.Clean(home)) {
		return true
	}
	if filepath.Dir(c) == c { // "/" or "C:\"
		return true
	}
	return false
}

func samePath(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

func canonicalKey(p string) string {
	c := filepath.Clean(p)
	if runtime.GOOS == "windows" {
		return strings.ToLower(c)
	}
	return c
}

type artifactCollector struct {
	home       string
	filter     string
	byPath     map[string]proto.FileEntry
	dirCounts  map[string]int
	dirDisplay map[string]string
}

func newArtifactCollector(home, filter string) *artifactCollector {
	if filter == "" {
		filter = "artifacts"
	}
	return &artifactCollector{
		home:       home,
		filter:     filter,
		byPath:     make(map[string]proto.FileEntry),
		dirCounts:  make(map[string]int),
		dirDisplay: make(map[string]string),
	}
}

func (c *artifactCollector) addFile(rawPath, relPath, source string) {
	p, _ := expandUserPath(rawPath)
	if p == "" {
		return
	}
	if runtime.GOOS == "windows" {
		if abs, err := filepath.Abs(p); err == nil {
			p = abs
		}
	}
	// Allow brain/scratch/upload files under ~/.gemini/antigravity-cli/brain/<id>,
	// while filtering out system/skill/memory noise for session/terminal log paths.
	if source == "session" || source == "terminal" {
		if isNoiseArtifactPath(p) {
			return
		}
	}
	fi, err := os.Stat(p)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() == 0 {
		return
	}
	name := filepath.Base(p)
	kind, mt := classifyFile(name)
	if !matchesArtifactFilter(kind, c.filter) {
		return
	}
	key := canonicalKey(p)
	if existing, ok := c.byPath[key]; ok {
		// Prefer more specific session-owned sources over generic ones
		if sourceRank(source) < sourceRank(existing.Source) {
			existing.Source = source
			if relPath != "" {
				existing.RelPath = relPath
			}
			c.byPath[key] = existing
		}
		return
	}
	if relPath == "" {
		if c.home != "" {
			if r, err := filepath.Rel(c.home, p); err == nil && !strings.HasPrefix(r, "..") {
				relPath = filepath.ToSlash(r)
			}
		}
		if relPath == "" {
			relPath = filepath.ToSlash(p)
		}
	}
	c.byPath[key] = proto.FileEntry{
		Name:    name,
		Path:    p,
		RelPath: relPath,
		Size:    fi.Size(),
		ModTime: fi.ModTime().Unix(),
		Kind:    kind,
		Mime:    mt,
		Source:  source,
	}
}

func sourceRank(src string) int {
	switch src {
	case "brain":
		return 1
	case "scratch":
		return 2
	case "upload":
		return 3
	case "session":
		return 4
	case "terminal":
		return 5
	default:
		return 6
	}
}

func (c *artifactCollector) noteProjectDir(dir string) {
	if dir == "" {
		return
	}
	clean := filepath.Clean(dir)
	if runtime.GOOS == "windows" {
		if abs, err := filepath.Abs(clean); err == nil {
			clean = abs
		}
	}
	if isHomeOrRootDir(clean, c.home) {
		return
	}
	base := filepath.Base(clean)
	if strings.HasPrefix(base, ".") || skipWalkDirs[base] {
		return
	}
	fi, err := os.Stat(clean)
	if err != nil || !fi.IsDir() {
		return
	}
	k := canonicalKey(clean)
	c.dirCounts[k]++
	c.dirDisplay[k] = clean
}

func (c *artifactCollector) scanTextForPaths(rawText, source string) {
	if rawText == "" {
		return
	}
	// Normalize JSON-escaped slashes & backslashes so paths inside .jsonl match cleanly
	norm := strings.ReplaceAll(rawText, `\/`, `/`)
	norm = strings.ReplaceAll(norm, `\\`, `\`)

	for _, m := range unixArtifactPathRe.FindAllStringSubmatch(norm, -1) {
		if len(m) > 1 {
			c.addFile(strings.TrimRight(m[1], ".,:;!?"), "", source)
		}
	}
	for _, m := range homeArtifactPathRe.FindAllStringSubmatch(norm, -1) {
		if len(m) > 1 {
			c.addFile(strings.TrimRight(m[1], ".,:;!?"), "", source)
		}
	}
	for _, m := range winArtifactPathRe.FindAllStringSubmatch(norm, -1) {
		if len(m) > 1 {
			c.addFile(strings.TrimRight(m[1], ".,:;!?"), "", source)
		}
	}

	// Track frequently referenced project directories under home for quick-jump chips
	for _, m := range unixHomeProjectRe.FindAllStringSubmatch(norm, -1) {
		if len(m) > 1 {
			c.noteProjectDir(m[1])
		}
	}
	for _, m := range winHomeProjectRe.FindAllStringSubmatch(norm, -1) {
		if len(m) > 1 {
			c.noteProjectDir(m[1])
		}
	}
}

func (c *artifactCollector) topDetectedDirs(cwd string, max int) []string {
	type pair struct {
		dir   string
		count int
	}
	var list []pair
	seen := make(map[string]bool)
	if cwd != "" {
		cleanCwd, _ := expandUserPath(cwd)
		if !isHomeOrRootDir(cleanCwd, c.home) {
			if fi, err := os.Stat(cleanCwd); err == nil && fi.IsDir() {
				seen[canonicalKey(cleanCwd)] = true
				list = append(list, pair{dir: cleanCwd, count: 1 << 30})
			}
		}
	}
	for k, cnt := range c.dirCounts {
		if seen[k] {
			continue
		}
		list = append(list, pair{dir: c.dirDisplay[k], count: cnt})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].count != list[j].count {
			return list[i].count > list[j].count
		}
		return list[i].dir < list[j].dir
	})
	if len(list) > max {
		list = list[:max]
	}
	out := make([]string, 0, len(list))
	for _, item := range list {
		out = append(out, item.dir)
	}
	return out
}

func (c *artifactCollector) sortedEntries(limit int) []proto.FileEntry {
	out := make([]proto.FileEntry, 0, len(c.byPath))
	for _, e := range c.byPath {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ModTime != out[j].ModTime {
			return out[i].ModTime > out[j].ModTime
		}
		return out[i].Path < out[j].Path
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

func readFileTailString(path string, maxBytes int64) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || fi.Size() <= 0 {
		return ""
	}
	size := fi.Size()
	start := int64(0)
	if size > maxBytes {
		start = size - maxBytes
	}
	buf := make([]byte, size-start)
	n, err := f.ReadAt(buf, start)
	if err != nil && err != io.EOF {
		return ""
	}
	return string(buf[:n])
}

func findAgyBrainDir(home, sessionID string) string {
	if home == "" || sessionID == "" {
		return ""
	}
	candidates := []string{
		filepath.Join(home, ".gemini", "antigravity-cli", "brain", sessionID),
		filepath.Join(home, ".gemini", "antigravity", "brain", sessionID),
	}
	for _, p := range candidates {
		if fi, err := os.Stat(p); err == nil && fi.IsDir() {
			return p
		}
	}
	return ""
}

func findClaudeSessionLog(home, cwd, sessionID string) string {
	if home == "" || sessionID == "" {
		return ""
	}
	projRoot := filepath.Join(home, ".claude", "projects")
	// Fast direct lookup using Claude's path encoding (/ and \ and : -> -)
	if cwd != "" {
		enc := strings.NewReplacer("/", "-", "\\", "-", ":", "-").Replace(filepath.Clean(cwd))
		direct := filepath.Join(projRoot, enc, sessionID+".jsonl")
		if fi, err := os.Stat(direct); err == nil && !fi.IsDir() {
			return direct
		}
	}
	// Fallback: check all project subdirectories
	entries, err := os.ReadDir(projRoot)
	if err != nil {
		return ""
	}
	targetName := sessionID + ".jsonl"
	for _, de := range entries {
		if !de.IsDir() {
			continue
		}
		cand := filepath.Join(projRoot, de.Name(), targetName)
		if fi, err := os.Stat(cand); err == nil && !fi.IsDir() {
			return cand
		}
	}
	return ""
}

func findCodexSessionLog(home, sessionID string) string {
	if home == "" || sessionID == "" {
		return ""
	}
	root := filepath.Join(home, ".codex", "sessions")
	if _, err := os.Stat(root); err != nil {
		return ""
	}
	var match string
	deadline := time.Now().Add(1500 * time.Millisecond)
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || time.Now().After(deadline) {
			return nil
		}
		if !d.IsDir() && strings.Contains(d.Name(), sessionID) && strings.HasSuffix(d.Name(), ".jsonl") {
			match = p
			return filepath.SkipAll
		}
		return nil
	})
	return match
}

func (c *artifactCollector) walkAgyBrainDir(brainDir string) {
	deadline := time.Now().Add(1500 * time.Millisecond)
	_ = filepath.WalkDir(brainDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || time.Now().After(deadline) {
			return nil
		}
		if p == brainDir {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if name == ".system_generated" || name == ".tempmediaStorage" || name == "node_modules" || name == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(strings.ToLower(name), ".metadata.json") || name == ".DS_Store" {
			return nil
		}
		rel, err := filepath.Rel(brainDir, p)
		if err != nil {
			rel = name
		}
		relSlash := filepath.ToSlash(rel)
		src := "brain"
		if strings.HasPrefix(relSlash, "scratch/") {
			src = "scratch"
		} else if strings.HasPrefix(relSlash, ".user_uploaded/") {
			src = "upload"
		}
		c.addFile(p, relSlash, src)
		return nil
	})
}

func (d *Daemon) collectAgentArtifacts(ctx context.Context, req proto.AgentArtifactsReq) (proto.AgentArtifactsResp, error) {
	home, _ := os.UserHomeDir()
	return collectAgentArtifactsWithHome(ctx, home, req, func(tctx context.Context, paneID string) string {
		if paneID == "" {
			return ""
		}
		rctx, cancel := context.WithTimeout(tctx, 2*time.Second)
		defer cancel()
		if tmux.IsTarget(paneID) && d.tmux != nil {
			out, _ := d.tmux.ReadAgent(rctx, paneID, 400, "recent-unwrapped", "text")
			return out
		}
		if d.herdr != nil {
			out, _ := d.herdr.ReadAgent(rctx, paneID, 400, "recent-unwrapped", "text")
			return out
		}
		return ""
	})
}

func collectAgentArtifactsWithHome(ctx context.Context, home string, req proto.AgentArtifactsReq, readTerm func(context.Context, string) string) (proto.AgentArtifactsResp, error) {
	limit := req.Limit
	if limit <= 0 || limit > 200 {
		limit = 90
	}
	filter := strings.ToLower(strings.TrimSpace(req.Filter))
	if filter == "" {
		filter = "artifacts"
	}
	agentKind := strings.ToLower(strings.TrimSpace(req.Agent))
	sessionID := strings.TrimSpace(req.SessionID)

	col := newArtifactCollector(home, filter)
	sessionDir := ""

	// 1. Agent-specific isolated artifact locations & session logs
	switch agentKind {
	case "agy", "antigravity":
		if brainDir := findAgyBrainDir(home, sessionID); brainDir != "" {
			sessionDir = brainDir
			col.walkAgyBrainDir(brainDir)
			// Also scan tail of this session's transcript for files written outside brain/
			tPath := filepath.Join(brainDir, ".system_generated", "logs", "transcript.jsonl")
			if tail := readFileTailString(tPath, agyLogTailBytes); tail != "" {
				col.scanTextForPaths(tail, "session")
			}
		}
	case "claude", "claude-code":
		if logPath := findClaudeSessionLog(home, req.Cwd, sessionID); logPath != "" {
			if tail := readFileTailString(logPath, sessionLogTailBytes); tail != "" {
				col.scanTextForPaths(tail, "session")
			}
			// Check optional sibling session directory (skipping raw subagent jsonl logs)
			sibDir := strings.TrimSuffix(logPath, ".jsonl")
			if fi, err := os.Stat(sibDir); err == nil && fi.IsDir() {
				sessionDir = sibDir
				_ = filepath.WalkDir(sibDir, func(p string, de fs.DirEntry, err error) error {
					if err != nil || de.IsDir() {
						return nil
					}
					if strings.HasSuffix(strings.ToLower(de.Name()), ".jsonl") {
						return nil
					}
					col.addFile(p, "", "session")
					return nil
				})
			}
		}
	case "codex":
		if logPath := findCodexSessionLog(home, sessionID); logPath != "" {
			if tail := readFileTailString(logPath, sessionLogTailBytes); tail != "" {
				col.scanTextForPaths(tail, "session")
			}
		}
	default:
		// If sessionID matches an agy brain dir even when agent label wasn't normalized
		if brainDir := findAgyBrainDir(home, sessionID); brainDir != "" {
			sessionDir = brainDir
			col.walkAgyBrainDir(brainDir)
		}
	}

	// 2. Live terminal buffer path extraction (works for ALL agents & sessions without session_id)
	if readTerm != nil && req.PaneID != "" {
		if termText := readTerm(ctx, req.PaneID); termText != "" {
			col.scanTextForPaths(termText, "terminal")
		}
	}

	detectedDirs := col.topDetectedDirs(req.Cwd, 4)

	// 3. If no direct session-specific artifacts were found yet, scan the top detected
	// non-home project directory (either dedicated cwd or top project dir from this session's log).
	// Never blindly scan $HOME!
	if len(col.byPath) == 0 && len(detectedDirs) > 0 {
		if listed, err := listNodeFiles(ctx, proto.FileListReq{
			Dir:    detectedDirs[0],
			Mode:   "recent",
			Filter: filter,
			Limit:  limit,
		}); err == nil {
			for _, e := range listed.Entries {
				col.addFile(e.Path, e.RelPath, "workspace")
			}
		}
	}

	uploadsDir := ""
	if home != "" {
		uploadsDir = filepath.Join(home, ".topos", "uploads")
	}
	return proto.AgentArtifactsResp{
		Agent:        agentKind,
		SessionID:    sessionID,
		SessionDir:   sessionDir,
		HomeDir:      home,
		UploadsDir:   uploadsDir,
		DetectedDirs: detectedDirs,
		Entries:      col.sortedEntries(limit),
	}, nil
}
