package hub

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

type usageAgg struct {
	Key          string  `json:"key"`
	Sub          string  `json:"sub,omitempty"`
	InputTokens  int64   `json:"input_tokens"`
	CacheRead    int64   `json:"cache_read"`
	CacheWrite   int64   `json:"cache_write"`
	OutputTokens int64   `json:"output_tokens"`
	TotalTokens  int64   `json:"total_tokens"`
	Requests     int64   `json:"requests"`
	CacheHitRate float64 `json:"cache_hit_rate"`
}

func (u *usageAgg) add(b proto.TokenBucket) {
	u.InputTokens += b.InputTokens
	u.CacheRead += b.CacheRead
	u.CacheWrite += b.CacheWrite
	u.OutputTokens += b.OutputTokens
	u.TotalTokens += b.InputTokens + b.CacheRead + b.CacheWrite + b.OutputTokens
	u.Requests += b.Requests
}

func (u *usageAgg) finalize() {
	denom := u.InputTokens + u.CacheRead + u.CacheWrite
	if denom > 0 {
		u.CacheHitRate = float64(u.CacheRead) * 100 / float64(denom)
	}
}

func (s *Server) refreshAllStationTokenUsage(ctx context.Context) {
	s.mu.RLock()
	var online []string
	for name, st := range s.nodes {
		if st.Online {
			online = append(online, name)
		}
	}
	s.mu.RUnlock()

	var wg sync.WaitGroup
	for _, node := range online {
		wg.Add(1)
		go func(n string) {
			defer wg.Done()
			tctx, cancel := context.WithTimeout(ctx, 8*time.Second)
			defer cancel()
			raw, err := s.callStation(tctx, n, "node.token_usage", map[string]any{})
			if err != nil {
				return
			}
			var rep proto.TokenUsageReport
			if json.Unmarshal(raw, &rep) == nil {
				if rep.NodeName == "" {
					rep.NodeName = n
				}
				_ = s.db.ReplaceNodeTokenUsage(rep.NodeName, rep.Buckets)
			}
		}(node)
	}
	wg.Wait()
}

func (s *Server) handleTokenUsage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET required"})
		return
	}
	if r.URL.Query().Get("refresh") == "1" {
		s.refreshAllStationTokenUsage(r.Context())
	}

	days := 7
	if rawDays := r.URL.Query().Get("days"); rawDays != "" {
		if v, err := strconv.Atoi(rawDays); err == nil && v >= 0 {
			days = v
		}
	}
	sinceDate := ""
	if days > 0 {
		sinceDate = time.Now().AddDate(0, 0, -(days - 1)).Format("2006-01-02")
	}

	rows, err := s.db.QueryTokenUsage(sinceDate)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	totals := usageAgg{Key: "total"}
	byNodeMap := make(map[string]*usageAgg)
	byAgentMap := make(map[string]*usageAgg)
	byModelMap := make(map[string]*usageAgg)
	dailyMap := make(map[string]*usageAgg)

	addTo := func(m map[string]*usageAgg, key, sub string, b proto.TokenBucket) {
		a, ok := m[key]
		if !ok {
			a = &usageAgg{Key: key, Sub: sub}
			m[key] = a
		}
		a.add(b)
	}

	for _, b := range rows {
		totals.add(b)
		addTo(byNodeMap, b.NodeName, "", b)
		addTo(byAgentMap, b.Agent, "", b)
		addTo(byModelMap, b.Model, b.Agent, b)
		addTo(dailyMap, b.Date, "", b)
	}
	totals.finalize()

	toSorted := func(m map[string]*usageAgg, sortByKey bool) []usageAgg {
		out := make([]usageAgg, 0, len(m))
		for _, v := range m {
			v.finalize()
			out = append(out, *v)
		}
		if sortByKey {
			sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
		} else {
			sort.Slice(out, func(i, j int) bool {
				if out[i].TotalTokens != out[j].TotalTokens {
					return out[i].TotalTokens > out[j].TotalTokens
				}
				return out[i].Key < out[j].Key
			})
		}
		return out
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"days":     days,
		"since":    sinceDate,
		"totals":   totals,
		"by_node":  toSorted(byNodeMap, false),
		"by_agent": toSorted(byAgentMap, false),
		"by_model": toSorted(byModelMap, false),
		"daily":    toSorted(dailyMap, true),
	})
}
