package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/SnowWarri0r/topos/internal/mcp"
	"github.com/SnowWarri0r/topos/internal/station"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "mcp" {
		runMCP(os.Args[2:])
		return
	}
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "run" {
		args = args[1:]
	}
	runDaemon(args)
}

func runDaemon(args []string) {
	fs := flag.NewFlagSet("toposd", flag.ExitOnError)
	hubURL := fs.String("hub", "ws://127.0.0.1:9400/ws/station", "Topos Hub WebSocket URL")
	nodeName := fs.String("name", "", "Node name (defaults to hostname)")
	token := fs.String("token", os.Getenv("TOPOS_TOKEN"), "Shared auth token")
	herdrPath := fs.String("herdr", "", "Explicit path to herdr binary (auto-detected if empty)")
	tmuxPath := fs.String("tmux", "", "Explicit path to tmux binary (auto-detected if empty)")
	backend := fs.String("backend", "auto", "Agent terminal backend: auto (herdr+tmux), herdr, tmux, or none")
	memRoot := fs.String("memory-dir", "", "Root directory for explicit opt-in memories (default ~/mesh-memory)")
	intervalSec := fs.Int("interval", 3, "Telemetry push interval in seconds")
	_ = fs.Parse(args)

	d, err := station.NewDaemon(station.Config{
		HubWSURL:   *hubURL,
		NodeName:   *nodeName,
		Token:      *token,
		HerdrPath:  *herdrPath,
		TmuxPath:   *tmuxPath,
		Backend:    *backend,
		MemoryRoot: *memRoot,
		Interval:   time.Duration(*intervalSec) * time.Second,
		Version:    "0.3.0",
	})
	if err != nil {
		log.Fatalf("[toposd] init failed: %v", err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	if err := d.Run(ctx); err != nil && err != context.Canceled {
		log.Fatalf("[toposd] exited: %v", err)
	}
}

func runMCP(args []string) {
	fs := flag.NewFlagSet("toposd mcp", flag.ExitOnError)
	hubURL := fs.String("hub", "http://127.0.0.1:9400", "Topos Hub HTTP URL")
	nodeName := fs.String("node", "", "Current node name")
	token := fs.String("token", os.Getenv("TOPOS_TOKEN"), "Shared auth token")
	memRoot := fs.String("memory-dir", "", "Root directory for explicit opt-in memories")
	_ = fs.Parse(args)

	if *nodeName == "" {
		hn, _ := os.Hostname()
		*nodeName = strings.Split(hn, ".")[0]
	}

	srv, err := mcp.NewServer(*hubURL, *nodeName, *token, *memRoot)
	if err != nil {
		fmt.Fprintf(os.Stderr, "toposd mcp init error: %v\n", err)
		os.Exit(1)
	}
	if err := srv.ServeStdio(); err != nil {
		fmt.Fprintf(os.Stderr, "toposd mcp error: %v\n", err)
		os.Exit(1)
	}
}
