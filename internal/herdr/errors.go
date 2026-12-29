package herdr

import (
	"regexp"
	"strings"
)

var (
	errANSIRe       = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)`)
	promptLineRe    = regexp.MustCompile(`^[>❯›]\s+\S`)
	ruleOnlyRe      = regexp.MustCompile(`^[─━═\-_=|~·•\s]+$`)
	httpFailRe      = regexp.MustCompile(`(?i)\b(status(?:\s+code)?\s*(?:401|403|429|500|502|503)|http\s*(?:401|403|429|500|502|503))\b`)
	authPatterns    = []string{
		"authentication expired",
		"please log back in",
		"please log in",
		"please sign in",
		"sign in to continue",
		"login required",
		"not logged in",
		"session expired",
		"re-authenticate",
		"reauthenticate",
		"verify your account",
		"invalid api key",
		"401 unauthorized",
		"token has expired",
		"token expired",
		"credentials expired",
		"run `claude login`",
		"run 'claude login'",
		"run `codex login`",
		"run 'codex login'",
		"open this url to sign in",
		"please authenticate",
		"需要重新登录",
		"登录已过期",
		"认证已过期",
	}
	quotaPatterns = []string{
		"rate limit exceeded",
		"usage limit reached",
		"quota exceeded",
		"weekly limit reached",
		"out of credits",
		"429 too many requests",
		"insufficient_quota",
		"hit your limit",
	}
	fatalPatterns = []string{
		"error id:",
		"fatal error:",
		"apierror:",
		"agent_prompt_stalled",
		"unauthorized:",
		"forbidden:",
	}
)

// DetectTerminalError inspects the active bottom region of a pane's visible screen
// (strictly after the last user prompt line when present) to surface blocking
// auth-expired, quota, or fatal CLI errors that Herdr reports as idle/done.
func DetectTerminalError(raw string) (kind string, summary string) {
	if strings.TrimSpace(raw) == "" {
		return "", ""
	}
	clean := errANSIRe.ReplaceAllString(raw, "")
	clean = strings.ReplaceAll(clean, "\r\n", "\n")
	clean = strings.ReplaceAll(clean, "\r", "\n")

	var lines []string
	for _, l := range strings.Split(clean, "\n") {
		t := strings.TrimSpace(l)
		if t == "" || ruleOnlyRe.MatchString(t) {
			continue
		}
		// Ignore status bar footer lines so they never pollute error detection
		low := strings.ToLower(t)
		if strings.HasPrefix(low, "context ") && strings.Contains(low, "usage ") {
			continue
		}
		if strings.Contains(low, "ask codex to do anything") ||
			strings.Contains(low, "? for shortcuts") ||
			strings.Contains(low, "? shortcuts") ||
			strings.Contains(low, "focus sidebar") {
			continue
		}
		lines = append(lines, t)
	}
	if len(lines) == 0 {
		return "", ""
	}

	// Narrow to lines after the last prompt (e.g. "> test") so historical mentions
	// earlier in the conversation never false-trigger.
	startIdx := 0
	for i := len(lines) - 1; i >= 0; i-- {
		if promptLineRe.MatchString(lines[i]) {
			startIdx = i + 1
			break
		}
	}
	tail := lines[startIdx:]
	if len(tail) == 0 {
		return "", ""
	}
	if len(tail) > 12 {
		tail = tail[len(tail)-12:]
	}

	joined := strings.Join(tail, "\n")
	lowJoined := strings.ToLower(joined)

	// 1. Auth / Login required
	for _, pat := range authPatterns {
		if strings.Contains(lowJoined, pat) {
			return "auth_required", compactErrorSnippet(tail, pat)
		}
	}
	if strings.Contains(lowJoined, "oauth") && (strings.Contains(lowJoined, "expired") || strings.Contains(lowJoined, "login") || strings.Contains(lowJoined, "sign in") || strings.Contains(lowJoined, "verify")) {
		return "auth_required", compactErrorSnippet(tail, "oauth")
	}

	// 2. Quota / Rate limit
	for _, pat := range quotaPatterns {
		if strings.Contains(lowJoined, pat) {
			return "quota", compactErrorSnippet(tail, pat)
		}
	}

	// 3. Explicit fatal / warning+Error ID banner
	for _, pat := range fatalPatterns {
		if strings.Contains(lowJoined, pat) {
			return "error", compactErrorSnippet(tail, pat)
		}
	}
	if strings.Contains(joined, "⚠") && httpFailRe.MatchString(joined) {
		return "error", compactErrorSnippet(tail, "⚠")
	}

	return "", ""
}

func compactErrorSnippet(tail []string, matchPat string) string {
	hitIdx := -1
	for i, l := range tail {
		if strings.Contains(strings.ToLower(l), matchPat) {
			hitIdx = i
			break
		}
	}
	var picked []string
	if hitIdx >= 0 {
		end := hitIdx + 2
		if end > len(tail) {
			end = len(tail)
		}
		picked = tail[hitIdx:end]
	} else {
		if len(tail) > 2 {
			picked = tail[len(tail)-2:]
		} else {
			picked = tail
		}
	}
	out := strings.Join(picked, " · ")
	if len(out) > 180 {
		out = out[:177] + "..."
	}
	return out
}
