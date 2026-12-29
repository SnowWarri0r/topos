package station

import (
	"context"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/SnowWarri0r/topos/internal/proto"
	"github.com/SnowWarri0r/topos/internal/tmux"
)

const (
	sessionLogTailBytes = 16 << 20 // 16 MiB tail scan (fast after stripping base64 image blobs)
	agyLogTailBytes     = 8 << 20
	fpFastTailBytes     = 512 << 10 // 512 KiB Pass-1 fast fingerprint scan
	fpDeepTailBytes     = 4 << 20   // 4 MiB Pass-2 deep fingerprint scan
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
		"/mesh-memory/",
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
	if err != nil && strings.Contains(p, "%") {
		if unesc, uerr := url.PathUnescape(p); uerr == nil && unesc != p {
			if fi2, err2 := os.Stat(unesc); err2 == nil {
				p = unesc
				fi, err = fi2, nil
			}
		}
	}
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
		rctx, cancel := context.WithTimeout(tctx, 4*time.Second)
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

var (
	sysReminderRe = regexp.MustCompile(`(?s)<system-reminder>.*?</system-reminder>`)
	userRulesRe   = regexp.MustCompile(`(?s)<user_rules>.*?</user_rules>`)
	skillsTagRe   = regexp.MustCompile(`(?s)<skills>.*?</skills>`)
	envCtxTagRe   = regexp.MustCompile(`(?s)<environment_context>.*?</environment_context>`)
)

// stripDataImageBlobs removes huge inline base64 data URIs ("data:image/...;base64,...")
// from a JSONL line in O(n) without regex backtracking so artifact path extraction stays <10ms
// even on 16 MiB tails full of screenshots.
func stripDataImageBlobs(line string) string {
	if !strings.Contains(line, "data:image/") && !strings.Contains(line, "data:audio/") && !strings.Contains(line, "data:video/") {
		return line
	}
	var out strings.Builder
	out.Grow(4096)
	i := 0
	for i < len(line) {
		idx := strings.Index(line[i:], "data:")
		if idx < 0 {
			out.WriteString(line[i:])
			break
		}
		pos := i + idx
		rest := line[pos:]
		if strings.HasPrefix(rest, "data:image/") || strings.HasPrefix(rest, "data:audio/") || strings.HasPrefix(rest, "data:video/") {
			out.WriteString(line[i:pos])
			// Skip until closing JSON quote or whitespace
			end := strings.IndexAny(rest, "\"'\n\r )")
			if end < 0 {
				break
			}
			i = pos + end
			continue
		}
		out.WriteString(line[i : pos+5])
		i = pos + 5
	}
	return out.String()
}

// scanSessionLogForPaths extracts artifact paths from a session .jsonl tail while
// skipping system-injected instructions/memory/reminder blobs and base64 media payloads.
func (c *artifactCollector) scanSessionLogForPaths(tail, agentKind, source string) {
	if tail == "" {
		return
	}
	var b strings.Builder
	b.Grow(64 << 10)
	for _, line := range strings.Split(tail, "\n") {
		if len(line) == 0 {
			continue
		}
		switch agentKind {
		case "claude", "claude-code":
			// Skip system-injected CLAUDE.md attachments & api-request-blob system reminders
			if strings.Contains(line, `"type":"api-request-blob"`) ||
				strings.Contains(line, `"type":"instructions"`) ||
				strings.Contains(line, `"type":"system"`) {
				continue
			}
			if strings.Contains(line, "<system-reminder>") {
				line = sysReminderRe.ReplaceAllString(line, "")
			}
		case "codex":
			if strings.Contains(line, `"type":"session_meta"`) ||
				strings.Contains(line, `"type":"turn_context"`) ||
				strings.Contains(line, `"base_instructions"`) {
				continue
			}
			if strings.Contains(line, "<environment_context>") {
				line = envCtxTagRe.ReplaceAllString(line, "")
			}
		case "agy", "antigravity":
			if strings.Contains(line, "<user_rules>") {
				line = userRulesRe.ReplaceAllString(line, "")
			}
			if strings.Contains(line, "<skills>") {
				line = skillsTagRe.ReplaceAllString(line, "")
			}
		}
		line = stripDataImageBlobs(line)
		// Skip residual giant binary/encoded lines that cannot hold normal file paths
		if len(line) > 512<<10 {
			continue
		}
		if !strings.ContainsAny(line, "/\\") {
			continue
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	c.scanTextForPaths(b.String(), source)
}

func isMostlyDecoration(s string) bool {
	meaningful := 0
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r >= 0x4E00 {
			meaningful++
		}
	}
	return meaningful < 5
}

func extractTerminalFingerprints(termText string) []string {
	if termText == "" {
		return nil
	}
	lines := strings.Split(termText, "\n")
	seen := make(map[string]bool)
	var out []string
	trimChars := " \t\r│┃─━═╭╮╰╯┌┐└┘├┤┬┴┼•›▸❯◆◇▪-*"
	for i := len(lines) - 1; i >= 0 && len(out) < 18; i-- {
		line := strings.Trim(lines[i], trimChars)
		// Strip trailing sidebar/box-drawing text (e.g. "│ ⌃x s focus sidebar")
		if idx := strings.IndexAny(line, "│┃"); idx >= 0 {
			line = strings.Trim(line[:idx], trimChars)
		}
		line = strings.ReplaceAll(line, "**", "")
		line = strings.ReplaceAll(line, "__", "")
		line = strings.TrimSpace(line)
		rc := utf8.RuneCountInString(line)
		if rc < 8 || rc > 240 || isMostlyDecoration(line) {
			continue
		}
		low := strings.ToLower(line)
		if strings.Contains(low, "ask codex to do anything") ||
			strings.Contains(low, "for shortcuts") ||
			strings.Contains(low, "? shortcuts") ||
			strings.Contains(low, "for agents") ||
			strings.Contains(low, "focus sidebar") ||
			strings.Contains(low, "esc to interrupt") ||
			strings.Contains(low, "shift+tab") ||
			strings.Contains(low, "warning · f2") ||
			strings.Contains(low, "back to bottom") ||
			strings.Contains(low, "earlier messages available") ||
			strings.Contains(low, "enter/esc latest") ||
			strings.Contains(low, "context compacted") ||
			strings.Contains(low, "tool calls ·") ||
			strings.HasPrefix(low, "└ tip:") ||
			strings.HasPrefix(low, "+ show details") ||
			strings.HasPrefix(low, "explored files") ||
			strings.HasPrefix(low, "working (") ||
			strings.HasPrefix(low, "gpt-") ||
			strings.HasPrefix(low, "claude ") ||
			strings.HasPrefix(low, "gemini-") ||
			strings.HasPrefix(low, "worked for ") ||
			strings.HasPrefix(low, "ctrl+") {
			continue
		}
		if seen[line] {
			continue
		}
		seen[line] = true
		out = append(out, line)
	}
	return out
}

func scoreSessionLogTailBytes(path string, fps []string, maxBytes int64) (hits int, score int) {
	if path == "" || len(fps) == 0 {
		return 0, 0
	}
	tail := readFileTailString(path, maxBytes)
	if tail == "" {
		return 0, 0
	}
	// Cap fingerprint checks per file to the top 10 most recent non-chrome lines for speed
	check := fps
	if len(check) > 10 {
		check = check[:10]
	}
	for _, fp := range check {
		if strings.Contains(tail, fp) {
			hits++
			score += utf8.RuneCountInString(fp)
			continue
		}
		// Fallback for long lines wrapped across terminal columns: match leading/trailing 18 runes
		runes := []rune(fp)
		if len(runes) > 20 {
			prefix := string(runes[:18])
			if strings.Contains(tail, prefix) {
				hits++
				score += 18
				continue
			}
			suffix := string(runes[len(runes)-18:])
			if strings.Contains(tail, suffix) {
				hits++
				score += 18
			}
		}
	}
	return hits, score
}

func scoreSessionLogTail(path string, fps []string) (hits int, score int) {
	hits, score = scoreSessionLogTailBytes(path, fps, fpFastTailBytes)
	if hits >= 2 {
		return hits, score
	}
	return scoreSessionLogTailBytes(path, fps, fpDeepTailBytes)
}

func recentSessionLogs(home, agentKind string, maxFiles int) []string {
	if home == "" || maxFiles <= 0 {
		return nil
	}
	type cand struct {
		path  string
		mtime int64
	}
	var list []cand
	deadline := time.Now().Add(1200 * time.Millisecond)

	switch agentKind {
	case "codex":
		root := filepath.Join(home, ".codex", "sessions")
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || time.Now().After(deadline) {
				return nil
			}
			if !d.IsDir() && strings.HasSuffix(d.Name(), ".jsonl") {
				if fi, serr := d.Info(); serr == nil && fi.Size() > 0 {
					list = append(list, cand{path: p, mtime: fi.ModTime().UnixNano()})
				}
			}
			return nil
		})
	case "claude", "claude-code":
		root := filepath.Join(home, ".claude", "projects")
		projDirs, err := os.ReadDir(root)
		if err == nil {
			for _, pd := range projDirs {
				if !pd.IsDir() || time.Now().After(deadline) {
					continue
				}
				entries, err := os.ReadDir(filepath.Join(root, pd.Name()))
				if err != nil {
					continue
				}
				for _, de := range entries {
					if de.IsDir() || !strings.HasSuffix(de.Name(), ".jsonl") {
						continue
					}
					p := filepath.Join(root, pd.Name(), de.Name())
					if fi, serr := de.Info(); serr == nil && fi.Size() > 0 {
						list = append(list, cand{path: p, mtime: fi.ModTime().UnixNano()})
					}
				}
			}
		}
	case "agy", "antigravity":
		for _, sub := range []string{"antigravity-cli", "antigravity"} {
			root := filepath.Join(home, ".gemini", sub, "brain")
			dirs, err := os.ReadDir(root)
			if err != nil {
				continue
			}
			for _, de := range dirs {
				if !de.IsDir() || time.Now().After(deadline) {
					continue
				}
				p := filepath.Join(root, de.Name(), ".system_generated", "logs", "transcript.jsonl")
				if fi, serr := os.Stat(p); serr == nil && fi.Size() > 0 {
					list = append(list, cand{path: p, mtime: fi.ModTime().UnixNano()})
				}
			}
		}
	}

	sort.Slice(list, func(i, j int) bool { return list[i].mtime > list[j].mtime })
	if len(list) > maxFiles {
		list = list[:maxFiles]
	}
	out := make([]string, 0, len(list))
	for _, c := range list {
		out = append(out, c.path)
	}
	return out
}

func matchSessionLogByFingerprints(candidates, fps []string) (bestPath string, bestHits int, bestScore int) {
	if len(candidates) == 0 || len(fps) == 0 {
		return "", 0, 0
	}
	// Pass 1: check the top 5 most-recently-modified logs with 4 MiB tail first
	// (active sessions writing base64 screenshots are always near the top by mtime).
	topN := 5
	if len(candidates) < topN {
		topN = len(candidates)
	}
	for _, p := range candidates[:topN] {
		hits, score := scoreSessionLogTailBytes(p, fps, fpDeepTailBytes)
		if hits > bestHits || (hits == bestHits && score > bestScore) {
			bestHits = hits
			bestScore = score
			bestPath = p
		}
	}
	if bestHits >= 4 {
		return bestPath, bestHits, bestScore
	}
	// Pass 2: fast 512 KiB scan across remaining candidates (early-exit on >=4 hits)
	for _, p := range candidates[topN:] {
		hits, score := scoreSessionLogTailBytes(p, fps, fpFastTailBytes)
		if hits > bestHits || (hits == bestHits && score > bestScore) {
			bestHits = hits
			bestScore = score
			bestPath = p
		}
		if bestHits >= 4 {
			return bestPath, bestHits, bestScore
		}
	}
	if bestHits >= 2 || bestScore >= 16 {
		return bestPath, bestHits, bestScore
	}
	// Pass 3: deep 4 MiB scan across remaining candidates
	for _, p := range candidates[topN:] {
		hits, score := scoreSessionLogTailBytes(p, fps, fpDeepTailBytes)
		if hits > bestHits || (hits == bestHits && score > bestScore) {
			bestHits = hits
			bestScore = score
			bestPath = p
		}
		if bestHits >= 4 {
			return bestPath, bestHits, bestScore
		}
	}
	if bestHits >= 2 || bestScore >= 16 {
		return bestPath, bestHits, bestScore
	}
	return "", 0, 0
}

func sessionIDFromLogPath(agentKind, matched string) string {
	switch agentKind {
	case "agy", "antigravity":
		// .../.gemini/antigravity-cli/brain/<id>/.system_generated/logs/transcript.jsonl
		return filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(matched))))
	case "claude", "claude-code":
		return strings.TrimSuffix(filepath.Base(matched), ".jsonl")
	case "codex":
		base := strings.TrimSuffix(filepath.Base(matched), ".jsonl")
		if parts := strings.Split(base, "-"); len(parts) >= 5 {
			return strings.Join(parts[len(parts)-5:], "-")
		}
		return base
	default:
		return ""
	}
}

func resolveSessionLog(home, agentKind, cwd, sessionID string, fps []string) (logPath string, resolvedID string) {
	resolvedID = sessionID
	switch agentKind {
	case "agy", "antigravity":
		if brainDir := findAgyBrainDir(home, sessionID); brainDir != "" {
			logPath = filepath.Join(brainDir, ".system_generated", "logs", "transcript.jsonl")
		}
	case "claude", "claude-code":
		logPath = findClaudeSessionLog(home, cwd, sessionID)
	case "codex":
		logPath = findCodexSessionLog(home, sessionID)
	}

	if len(fps) == 0 {
		return logPath, resolvedID
	}

	// Verify sessionID log against visible terminal output; if missing or weak/mismatched
	// (e.g. multiple Codex/Claude sessions sharing $HOME), compare against recent logs.
	idHits, idScore := scoreSessionLogTail(logPath, fps)
	if logPath == "" || idHits < 2 {
		matched, bestHits, bestScore := matchSessionLogByFingerprints(recentSessionLogs(home, agentKind, 30), fps)
		if matched != "" && (logPath == "" || bestHits > idHits || (bestHits == idHits && bestScore > idScore)) {
			return matched, sessionIDFromLogPath(agentKind, matched)
		}
		// Isolation guard: if Herdr attached a session_id on shared $HOME that matches
		// ZERO visible terminal lines despite rich terminal content, refuse to leak it.
		if logPath != "" && idHits == 0 && len(fps) >= 3 && isHomeOrRootDir(cwd, home) {
			return "", ""
		}
	}
	return logPath, resolvedID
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

	// Read live terminal buffer first so we can both extract literal paths AND
	// fingerprint-match the true session log when Herdr omits or mismatches session_id
	// (e.g. multiple Codex/Claude panes sharing $HOME or OSC 8 hyperlinks stripped from plain text).
	termText := ""
	if readTerm != nil && req.PaneID != "" {
		termText = readTerm(ctx, req.PaneID)
	}
	fps := extractTerminalFingerprints(termText)

	// 1. Agent-specific isolated artifact locations & session logs
	switch agentKind {
	case "agy", "antigravity":
		logPath, resolvedID := resolveSessionLog(home, agentKind, req.Cwd, sessionID, fps)
		sessionID = resolvedID
		if brainDir := findAgyBrainDir(home, sessionID); brainDir != "" {
			sessionDir = brainDir
			col.walkAgyBrainDir(brainDir)
			if logPath == "" {
				logPath = filepath.Join(brainDir, ".system_generated", "logs", "transcript.jsonl")
			}
		}
		if logPath != "" {
			if tail := readFileTailString(logPath, agyLogTailBytes); tail != "" {
				col.scanSessionLogForPaths(tail, agentKind, "session")
			}
		}
	case "claude", "claude-code":
		logPath, resolvedID := resolveSessionLog(home, agentKind, req.Cwd, sessionID, fps)
		sessionID = resolvedID
		if logPath != "" {
			if tail := readFileTailString(logPath, sessionLogTailBytes); tail != "" {
				col.scanSessionLogForPaths(tail, agentKind, "session")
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
		logPath, resolvedID := resolveSessionLog(home, agentKind, req.Cwd, sessionID, fps)
		sessionID = resolvedID
		if logPath != "" {
			if tail := readFileTailString(logPath, sessionLogTailBytes); tail != "" {
				col.scanSessionLogForPaths(tail, agentKind, "session")
			}
		}
	default:
		// If sessionID matches an agy brain dir even when agent label wasn't normalized
		if brainDir := findAgyBrainDir(home, sessionID); brainDir != "" {
			sessionDir = brainDir
			col.walkAgyBrainDir(brainDir)
		}
	}

	// 2. Live terminal buffer literal path extraction
	if termText != "" {
		col.scanTextForPaths(termText, "terminal")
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
