package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/SnowWarri0r/topos/internal/hub"
)

func main() {
	home, _ := os.UserHomeDir()
	defaultDB := filepath.Join(home, ".topos", "hub.db")

	listen := flag.String("listen", "127.0.0.1:9400", "Listen address (recommended: bind strictly to your private mesh IP)")
	dbPath := flag.String("db", defaultDB, "SQLite database path")
	token := flag.String("token", os.Getenv("TOPOS_TOKEN"), "Shared auth token (for stations & non-trusted UI clients)")
	uiTrustCIDRs := flag.String("ui-trust-cidrs", "", "Comma-separated CIDRs trusted for passwordless Web UI access (e.g. 10.100.0.0/24)")
	approvalNodes := flag.String("approval-nodes", "", "Comma-separated protected nodes requiring manual approval for incoming agent talk (e.g. work-laptop)")
	ntfyURL := flag.String("ntfy-url", os.Getenv("TOPOS_NTFY_URL"), "ntfy alert webhook URL (e.g. https://ntfy.example.com/alerts)")
	ntfyToken := flag.String("ntfy-token", os.Getenv("TOPOS_NTFY_TOKEN"), "ntfy Bearer token")
	uiURL := flag.String("ui-url", os.Getenv("TOPOS_UI_URL"), "Base Web UI URL for clickable ntfy notification deep links (default: http://<listen>)")
	minDiskGB := flag.Float64("min-disk-gb", 15, "Low disk alert threshold in GB")
	maxGPUTemp := flag.Float64("max-gpu-temp", 85, "GPU temperature alert threshold in C")
	demo := flag.Bool("demo", false, "Run standalone demo mode with simulated fleet, metrics, terminal, and approval flow")
	flag.Parse()

	var appList []string
	for _, n := range strings.Split(*approvalNodes, ",") {
		if n = strings.TrimSpace(n); n != "" {
			appList = append(appList, n)
		}
	}
	var trustList []string
	for _, c := range strings.Split(*uiTrustCIDRs, ",") {
		if c = strings.TrimSpace(c); c != "" {
			trustList = append(trustList, c)
		}
	}

	effectiveDB := *dbPath
	effectiveToken := *token
	if *demo {
		effectiveDB = filepath.Join(os.TempDir(), fmt.Sprintf("topos-demo-%d.db", os.Getpid()))
		effectiveToken = ""
		if len(trustList) == 0 {
			trustList = []string{"127.0.0.0/8", "::1/128"}
		}
		if len(appList) == 0 {
			appList = []string{"work-laptop"}
		}
	}

	effectiveUIURL := strings.TrimRight(strings.TrimSpace(*uiURL), "/")
	if effectiveUIURL == "" {
		addr := strings.TrimSpace(*listen)
		if addr != "" && !strings.HasPrefix(addr, ":") && !strings.HasPrefix(addr, "0.0.0.0:") && !strings.HasPrefix(addr, "[::]:") {
			effectiveUIURL = "http://" + addr
		}
	}

	srv, err := hub.NewServer(hub.Config{
		ListenAddr:    *listen,
		Token:         effectiveToken,
		UITrustCIDRs:  trustList,
		DBPath:        effectiveDB,
		ApprovalNodes: appList,
		Demo:          *demo,
		Alert: hub.AlertConfig{
			NtfyURL:       *ntfyURL,
			NtfyToken:     *ntfyToken,
			UIURL:         effectiveUIURL,
			MinDiskFreeGB: *minDiskGB,
			MaxGPUTempC:   *maxGPUTemp,
		},
	})
	if err != nil {
		log.Fatalf("[topos] init hub failed: %v", err)
	}
	defer srv.Close()

	httpSrv := &http.Server{
		Addr:              *listen,
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	if *demo {
		log.Printf("[topos] DEMO MODE — open http://%s (simulated 3-node mesh, 6h history, live PTY, approval gate)", *listen)
	} else {
		log.Printf("[topos] Hub listening on http://%s (db=%s, approval_nodes=%v)", *listen, effectiveDB, appList)
	}
	if err := httpSrv.ListenAndServe(); err != nil {
		log.Fatalf("[topos] server exited: %v", err)
	}
}
