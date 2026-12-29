package herdr

import (
	"regexp"
	"strings"
)

var (
	errANSIRe      = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)`)
	promptLineRe   = regexp.MustCompile(`^[>❯›]\s+\S`)
	barePromptRe   = regexp.MustCompile(`^[>❯›]\s*$`)
	ruleOnlyRe     = regexp.MustCompile(`^[─━═\-_=|~·•\s]+$`)
	bulletProseRe  = regexp.MustCompile(`^(?:[•◦▪▫\-*]|\d+[.)])\s+`)
	httpFailRe     = regexp.MustCompile(`(?i)\b(status(?:\s+code)?\s*(?:401|403|429|500|502|503)|http\s*(?:401|403|429|500|502|503))\b`)
	authPrefixes   = []string{
		"authentication expired",
		"authentication failed",
		"authentication required",
		"please log back in",
		"please log in",
		"please sign in",
		"sign in to continue",
		"login required",
		"not logged in",
		"session expired",
		"your session has expired",
		"re-authenticate",
		"reauthenticate",
		"verify your account",
		"invalid api key",
		"401 unauthorized",
		"token has expired",
		"token expired",
		"credentials expired",
		"please authenticate",
		"open this url to sign in",
		"run `claude login`",
		"run 'claude login'",
		"run `codex login`",
		"run 'codex login'",
		"需要重新登录",
		"登录已过期",
		"认证已过期",
	}
	quotaPrefixes = []string{
		"rate limit exceeded",
		"rate limit reached",
		"usage limit reached",
		"quota exceeded",
		"weekly limit reached",
		"out of credits",
		"429 too many requests",
		"insufficient_quota",
		"you've hit your limit",
		"you have hit your limit",
	}
	fatalPrefixes = []string{
		"error id:",
		"fatal error:",
		"apierror:",
		"api error:",
		"unauthorized:",
		"forbidden:",
	}
)

func stripLeadingErrGlyphs(s string) string {
	cur := strings.TrimSpace(s)
	for {
		before := cur
		for _, pfx := range []string{"⚠", "⚠️", "✕", "✖", "✗", "×", "✘", "❗", "!", "error:", "warning:", "fatal:", "failed:"} {
			if len(cur) >= len(pfx) && strings.EqualFold(cur[:len(pfx)], pfx) {
				cur = strings.TrimSpace(cur[len(pfx):])
			}
		}
		if cur == before {
			break
		}
	}
	return cur
}

func isFooterChromeLine(line string) bool {
	if barePromptRe.MatchString(line) || ruleOnlyRe.MatchString(line) {
		return true
	}
	low := strings.ToLower(line)
	if strings.HasPrefix(low, "context ") && strings.Contains(low, "usage ") {
		return true
	}
	if strings.Contains(low, "│ idle") || strings.Contains(low, "│ working") || strings.Contains(low, "| idle") || strings.Contains(low, "| working") {
		return true
	}
	if strings.Contains(low, "ask codex to do anything") ||
		strings.Contains(low, "? for shortcuts") ||
		strings.Contains(low, "? shortcuts") ||
		strings.Contains(low, "focus sidebar") ||
		strings.Contains(low, "press ctrl+b to send") ||
		strings.Contains(low, "back to bottom") ||
		strings.HasPrefix(low, "gpt-") ||
		strings.HasPrefix(low, "└ tip:") {
		return true
	}
	return false
}

// DetectTerminalError inspects the final output lines at the bottom of a pane's
// visible screen to catch real CLI auth-expired, quota, or fatal error banners
// without false-triggering on markdown bullet lists or prose discussing errors.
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
		if t == "" || isFooterChromeLine(t) {
			continue
		}
		lines = append(lines, t)
	}
	if len(lines) == 0 {
		return "", ""
	}

	// Narrow to lines after the last non-empty user prompt line (e.g. "> test")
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
	// Real CLI error banners sit right at the end of the turn (last <= 5 lines)
	if len(tail) > 5 {
		tail = tail[len(tail)-5:]
	}

	// Inspect each trailing line strictly by prefix after stripping CLI error glyphs,
	// skipping markdown bullet items or prose/log quotations.
	for i, line := range tail {
		if bulletProseRe.MatchString(line) || strings.Contains(line, "→") || strings.Contains(line, "alert_kind") {
			continue
		}
		norm := strings.ToLower(stripLeadingErrGlyphs(line))
		if norm == "" {
			continue
		}
		for _, pfx := range authPrefixes {
			if strings.HasPrefix(norm, pfx) {
				return "auth_required", compactErrorFromIndex(tail, i)
			}
		}
		if strings.HasPrefix(norm, "oauth") && (strings.Contains(norm, "expired") || strings.Contains(norm, "login") || strings.Contains(norm, "sign in") || strings.Contains(norm, "verify")) {
			return "auth_required", compactErrorFromIndex(tail, i)
		}
	}

	for i, line := range tail {
		if bulletProseRe.MatchString(line) || strings.Contains(line, "→") || strings.Contains(line, "alert_kind") {
			continue
		}
		norm := strings.ToLower(stripLeadingErrGlyphs(line))
		if norm == "" {
			continue
		}
		for _, pfx := range quotaPrefixes {
			if strings.HasPrefix(norm, pfx) {
				return "quota", compactErrorFromIndex(tail, i)
			}
		}
	}

	for i, line := range tail {
		if bulletProseRe.MatchString(line) || strings.Contains(line, "→") || strings.Contains(line, "alert_kind") {
			continue
		}
		norm := strings.ToLower(stripLeadingErrGlyphs(line))
		if norm == "" {
			continue
		}
		for _, pfx := range fatalPrefixes {
			if strings.HasPrefix(norm, pfx) {
				return "error", compactErrorFromIndex(tail, i)
			}
		}
		if strings.HasPrefix(line, "⚠") && httpFailRe.MatchString(line) {
			return "error", compactErrorFromIndex(tail, i)
		}
	}

	return "", ""
}

func compactErrorFromIndex(tail []string, idx int) string {
	end := idx + 2
	if end > len(tail) {
		end = len(tail)
	}
	out := strings.Join(tail[idx:end], " · ")
	if len(out) > 180 {
		out = out[:177] + "..."
	}
	return out
}
