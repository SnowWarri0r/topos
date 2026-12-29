package herdr

import "testing"

func TestDetectTerminalError(t *testing.T) {
	// Real agy auth-expired screen
	agyAuth := `
  工作区同步也顺手更新好了。
────────────────────────────────────────────
> test

⚠ Authentication expired. Please log back in.
Error ID: 67cb2060-c340-4bdc-832c-1877bb26f6d3-15721
`
	kind, msg := DetectTerminalError(agyAuth)
	if kind != "auth_required" {
		t.Fatalf("expected auth_required, got %q (%q)", kind, msg)
	}
	if msg == "" {
		t.Fatal("expected non-empty error summary")
	}

	// Regression: assistant markdown summary mentioning another node's auth_required must NOT false-trigger!
	assistantSummary := `
  实测结果（刚才已立刻抓到 2 个现行，零误报）

  • mbp/w16:p1（agy）→ status='blocked', alert_kind='auth_required'：⚠ Authentication expired. Please log back in.
  • mbp/w1B:p1（newtake monitor）→ status='blocked', alert_kind='auth_required'：⚠ Authentication expired. Please log back in.

  刷新页面即可在顶栏和 Agents 列表置顶位置直接看到红色登录告警。
────────────────────────────────────────────────────────────
>
────────────────────────────────────────────────────────────
Neon High | Pro | Auto │ snow │ Idle
Context ████░░░░░░ 35% │ Usage ███████░░░ 73% (↻ 1m)
`
	if k, m := DetectTerminalError(assistantSummary); k != "" {
		t.Fatalf("assistant prose summary false-triggered: %q (%q)", k, m)
	}

	// Historical mention BEFORE the last prompt must NOT false-trigger
	historicalOnly := `
> fix auth bug
We fixed the "Authentication expired. Please log back in." banner in login.go.
────────────────────────────────────────────
> run tests
All 42 tests passed!
`
	if k, m := DetectTerminalError(historicalOnly); k != "" {
		t.Fatalf("historical error before last prompt false-triggered: %q (%q)", k, m)
	}

	// Quota exceeded
	quota := `
> implement feature
⚠ Usage limit reached. Please wait until reset.
`
	if k, _ := DetectTerminalError(quota); k != "quota" {
		t.Fatalf("expected quota, got %q", k)
	}

	// Healthy idle output
	healthy := `
> check status
All services are active and healthy.
Context ████░░░░░░ 40% │ Usage ████████░░ 81%
`
	if k, m := DetectTerminalError(healthy); k != "" {
		t.Fatalf("healthy output false-triggered: %q (%q)", k, m)
	}
}
