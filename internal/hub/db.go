package hub

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/SnowWarri0r/topos/internal/memory"
	"github.com/SnowWarri0r/topos/internal/proto"
	_ "modernc.org/sqlite"
)

// MemoryConflictError is returned when an optimistic-locking write specifies a stale BaseRevision.
// The incoming content is preserved safely under ConflictCopy so neither edit is silently lost.
type MemoryConflictError struct {
	Current      proto.MemoryDoc
	ConflictCopy proto.MemoryDoc
}

func (e *MemoryConflictError) Error() string {
	return fmt.Sprintf("revision conflict on %s/%s: current rev=%d (preserved incoming draft as %s)", e.Current.Scope, e.Current.ID, e.Current.Revision, e.ConflictCopy.ID)
}

type DB struct {
	sql *sql.DB
}

func OpenDB(path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`
PRAGMA journal_mode=WAL;
PRAGMA synchronous=NORMAL;
PRAGMA busy_timeout=5000;

CREATE TABLE IF NOT EXISTS nodes (
  node_name TEXT PRIMARY KEY,
  hello_json TEXT NOT NULL,
  last_seen INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS metrics_history (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  node_name TEXT NOT NULL,
  ts INTEGER NOT NULL,
  cpu_percent REAL,
  mem_percent REAL,
  disk_free_gb REAL,
  gpu_util REAL,
  gpu_temp_c REAL,
  net_rx_kbps REAL,
  net_tx_kbps REAL
);
CREATE INDEX IF NOT EXISTS idx_metrics_node_ts ON metrics_history(node_name, ts);

CREATE TABLE IF NOT EXISTS memories (
  scope TEXT NOT NULL,
  project TEXT NOT NULL DEFAULT '',
  id TEXT NOT NULL,
  title TEXT NOT NULL,
  content TEXT NOT NULL,
  origin_node TEXT NOT NULL DEFAULT '',
  revision INTEGER NOT NULL DEFAULT 1,
  updated_at INTEGER NOT NULL,
  PRIMARY KEY (scope, project, id)
);

CREATE VIRTUAL TABLE IF NOT EXISTS memories_fts USING fts5(
  scope UNINDEXED,
  project,
  id,
  title,
  content,
  tokenize = 'unicode61'
);

CREATE TABLE IF NOT EXISTS project_acls (
  project TEXT PRIMARY KEY,
  allowed_nodes_json TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS talk_messages (
  id TEXT PRIMARY KEY,
  room TEXT NOT NULL,
  from_node TEXT NOT NULL,
  from_agent TEXT NOT NULL,
  to_node TEXT NOT NULL,
  to_agent TEXT NOT NULL,
  content TEXT NOT NULL,
  reply TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  hops INTEGER NOT NULL DEFAULT 1,
  max_hops INTEGER NOT NULL DEFAULT 6,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_talk_created ON talk_messages(created_at DESC);

CREATE TABLE IF NOT EXISTS agent_watches (
  node_name TEXT NOT NULL,
  pane_id TEXT NOT NULL,
  created_at INTEGER NOT NULL,
  PRIMARY KEY (node_name, pane_id)
);

CREATE TABLE IF NOT EXISTS kv_settings (
  key TEXT PRIMARY KEY,
  value_json TEXT NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS token_usage_daily (
  node_name TEXT NOT NULL,
  date TEXT NOT NULL,
  agent TEXT NOT NULL,
  model TEXT NOT NULL,
  input_tokens INTEGER NOT NULL DEFAULT 0,
  cache_read INTEGER NOT NULL DEFAULT 0,
  cache_write INTEGER NOT NULL DEFAULT 0,
  output_tokens INTEGER NOT NULL DEFAULT 0,
  requests INTEGER NOT NULL DEFAULT 0,
  updated_at INTEGER NOT NULL,
  PRIMARY KEY (node_name, date, agent, model)
);
CREATE INDEX IF NOT EXISTS idx_token_usage_date ON token_usage_daily(date DESC);
`); err != nil {
		db.Close()
		return nil, err
	}
	d := &DB{sql: db}
	// Idempotent migration for existing databases created before revision column existed
	_, _ = db.Exec(`ALTER TABLE memories ADD COLUMN revision INTEGER NOT NULL DEFAULT 1`)
	d.ensureMemoriesFTSSync()
	return d, nil
}

func (d *DB) Close() error {
	return d.sql.Close()
}

func (d *DB) UpsertNode(hello proto.StationHello, seen time.Time) error {
	b, _ := json.Marshal(hello)
	_, err := d.sql.Exec(`
		INSERT INTO nodes(node_name, hello_json, last_seen)
		VALUES(?, ?, ?)
		ON CONFLICT(node_name) DO UPDATE SET hello_json=excluded.hello_json, last_seen=excluded.last_seen
	`, hello.NodeName, string(b), seen.Unix())
	return err
}

func (d *DB) LoadNodes() (map[string]struct {
	Hello    proto.StationHello
	LastSeen time.Time
}, error) {
	rows, err := d.sql.Query(`SELECT node_name, hello_json, last_seen FROM nodes`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	res := make(map[string]struct {
		Hello    proto.StationHello
		LastSeen time.Time
	})
	for rows.Next() {
		var name, hjson string
		var ts int64
		if err := rows.Scan(&name, &hjson, &ts); err != nil {
			continue
		}
		var h proto.StationHello
		_ = json.Unmarshal([]byte(hjson), &h)
		res[name] = struct {
			Hello    proto.StationHello
			LastSeen time.Time
		}{Hello: h, LastSeen: time.Unix(ts, 0)}
	}
	return res, nil
}

func (d *DB) InsertMetric(nodeName string, m proto.HardwareMetrics) error {
	var gpuUtil, gpuTemp float64
	if len(m.GPUs) > 0 {
		gpuUtil = m.GPUs[0].UtilPercent
		gpuTemp = m.GPUs[0].TempC
	}
	_, err := d.sql.Exec(`
		INSERT INTO metrics_history(node_name, ts, cpu_percent, mem_percent, disk_free_gb, gpu_util, gpu_temp_c, net_rx_kbps, net_tx_kbps)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, nodeName, m.Timestamp, m.CPUPercent, m.MemPercent, m.Disk.FreeGB, gpuUtil, gpuTemp, m.NetRxKBps, m.NetTxKBps)
	return err
}

func (d *DB) PruneOldMetrics(keepDays int) {
	cutoff := time.Now().Add(-time.Duration(keepDays) * 24 * time.Hour).Unix()
	_, _ = d.sql.Exec(`DELETE FROM metrics_history WHERE ts < ?`, cutoff)
}

func (d *DB) QueryHistory(nodeName string, hours int, maxPoints int) ([]proto.MetricPoint, error) {
	if hours <= 0 || hours > 168 {
		hours = 6
	}
	if maxPoints <= 0 || maxPoints > 400 {
		maxPoints = 120
	}
	since := time.Now().Add(-time.Duration(hours) * time.Hour).Unix()
	rows, err := d.sql.Query(`
		SELECT ts, cpu_percent, mem_percent, disk_free_gb, gpu_util, gpu_temp_c, net_rx_kbps, net_tx_kbps
		FROM metrics_history
		WHERE node_name = ? AND ts >= ?
		ORDER BY ts ASC
	`, nodeName, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var all []proto.MetricPoint
	for rows.Next() {
		var p proto.MetricPoint
		if err := rows.Scan(&p.TS, &p.CPUPercent, &p.MemPercent, &p.DiskFreeGB, &p.GPUUtil, &p.GPUTempC, &p.NetRxKBps, &p.NetTxKBps); err == nil {
			all = append(all, p)
		}
	}
	if len(all) <= maxPoints {
		return all, nil
	}
	// Uniform stride downsampling
	step := float64(len(all)) / float64(maxPoints)
	sampled := make([]proto.MetricPoint, 0, maxPoints)
	for i := 0; i < maxPoints; i++ {
		idx := int(float64(i) * step)
		if idx >= len(all) {
			idx = len(all) - 1
		}
		sampled = append(sampled, all[idx])
	}
	return sampled, nil
}

// Memory methods (Hub ONLY stores shared & project scopes — NEVER local!)
func (d *DB) ensureMemoriesFTSSync() {
	var mainCnt, ftsCnt int
	_ = d.sql.QueryRow(`SELECT COUNT(*) FROM memories`).Scan(&mainCnt)
	_ = d.sql.QueryRow(`SELECT COUNT(*) FROM memories_fts`).Scan(&ftsCnt)
	if mainCnt == ftsCnt {
		return
	}
	_, _ = d.sql.Exec(`DELETE FROM memories_fts`)
	_, _ = d.sql.Exec(`INSERT INTO memories_fts(scope, project, id, title, content) SELECT scope, project, id, title, content FROM memories`)
}

func (d *DB) indexMemoryFTS(doc proto.MemoryDoc) {
	_, _ = d.sql.Exec(`DELETE FROM memories_fts WHERE scope=? AND project=? AND id=?`, doc.Scope, doc.Project, doc.ID)
	_, _ = d.sql.Exec(`INSERT INTO memories_fts(scope, project, id, title, content) VALUES(?, ?, ?, ?, ?)`, doc.Scope, doc.Project, doc.ID, doc.Title, doc.Content)
}

func (d *DB) getMemory(scope, project, id string) (proto.MemoryDoc, bool, error) {
	row := d.sql.QueryRow(`
		SELECT scope, project, id, title, content, origin_node, revision, updated_at
		FROM memories WHERE scope=? AND project=? AND id=?
	`, scope, project, id)
	var doc proto.MemoryDoc
	var ts int64
	err := row.Scan(&doc.Scope, &doc.Project, &doc.ID, &doc.Title, &doc.Content, &doc.OriginNode, &doc.Revision, &ts)
	if errors.Is(err, sql.ErrNoRows) {
		return proto.MemoryDoc{}, false, nil
	}
	if err != nil {
		return proto.MemoryDoc{}, false, err
	}
	doc.UpdatedAt = time.Unix(ts, 0).UTC()
	return doc, true, nil
}

func (d *DB) UpsertMemory(doc proto.MemoryDoc) (proto.MemoryDoc, error) {
	if doc.Scope != "shared" && doc.Scope != "project" {
		return doc, fmt.Errorf("hub refuses to store non-shared scope %q", doc.Scope)
	}
	if doc.UpdatedAt.IsZero() {
		doc.UpdatedAt = time.Now().UTC()
	}

	cur, exists, err := d.getMemory(doc.Scope, doc.Project, doc.ID)
	if err != nil {
		return doc, err
	}

	if exists {
		if doc.BaseRevision > 0 && doc.BaseRevision != cur.Revision {
			origin := memory.SanitizeID(doc.OriginNode)
			if origin == "" {
				origin = "node"
			}
			conflictDoc := doc
			conflictDoc.ID = fmt.Sprintf("%s-conflict-%s-%d", doc.ID, origin, time.Now().Unix())
			conflictDoc.Title = doc.Title + " [conflict]"
			conflictDoc.Revision = 1
			conflictDoc.BaseRevision = 0
			_, _ = d.sql.Exec(`
				INSERT INTO memories(scope, project, id, title, content, origin_node, revision, updated_at)
				VALUES(?, ?, ?, ?, ?, ?, ?, ?)
			`, conflictDoc.Scope, conflictDoc.Project, conflictDoc.ID, conflictDoc.Title, conflictDoc.Content, conflictDoc.OriginNode, conflictDoc.Revision, conflictDoc.UpdatedAt.Unix())
			d.indexMemoryFTS(conflictDoc)
			return cur, &MemoryConflictError{Current: cur, ConflictCopy: conflictDoc}
		}
		doc.Revision = cur.Revision + 1
	} else {
		doc.Revision = 1
	}
	doc.BaseRevision = 0

	_, err = d.sql.Exec(`
		INSERT INTO memories(scope, project, id, title, content, origin_node, revision, updated_at)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(scope, project, id) DO UPDATE SET
			title=excluded.title,
			content=excluded.content,
			origin_node=excluded.origin_node,
			revision=excluded.revision,
			updated_at=excluded.updated_at
	`, doc.Scope, doc.Project, doc.ID, doc.Title, doc.Content, doc.OriginNode, doc.Revision, doc.UpdatedAt.Unix())
	if err != nil {
		return doc, err
	}
	d.indexMemoryFTS(doc)
	return doc, nil
}

func (d *DB) DeleteMemory(scope, project, id string) error {
	_, err := d.sql.Exec(`DELETE FROM memories WHERE scope=? AND project=? AND id=?`, scope, project, id)
	if err == nil {
		_, _ = d.sql.Exec(`DELETE FROM memories_fts WHERE scope=? AND project=? AND id=?`, scope, project, id)
	}
	return err
}

func buildFTSQuery(raw string) string {
	fields := strings.Fields(raw)
	var terms []string
	for _, f := range fields {
		clean := strings.Map(func(r rune) rune {
			switch r {
			case '"', '\'', '*', '^', '(', ')', ':', ';':
				return -1
			default:
				return r
			}
		}, f)
		if clean != "" {
			terms = append(terms, `"`+clean+`"*`)
		}
	}
	return strings.Join(terms, " AND ")
}

func (d *DB) ListMemories(scopeFilter, projectFilter, query, requesterNode string) ([]proto.MemoryDoc, error) {
	acls, _ := d.ListProjectACLs()
	aclMap := make(map[string][]string, len(acls))
	for _, a := range acls {
		aclMap[a.Project] = a.AllowedNodes
	}

	q := strings.ToLower(strings.TrimSpace(query))
	ftsRanks := make(map[string]float64)
	if q != "" {
		if ftsQ := buildFTSQuery(q); ftsQ != "" {
			if frows, err := d.sql.Query(`
				SELECT scope, project, id, bm25(memories_fts)
				FROM memories_fts
				WHERE memories_fts MATCH ?
				ORDER BY bm25(memories_fts) ASC
			`, ftsQ); err == nil {
				for frows.Next() {
					var sc, pr, id string
					var score float64
					if frows.Scan(&sc, &pr, &id, &score) == nil {
						ftsRanks[sc+"|"+pr+"|"+id] = score
					}
				}
				frows.Close()
			}
		}
	}

	rows, err := d.sql.Query(`
		SELECT scope, project, id, title, content, origin_node, revision, updated_at
		FROM memories
		ORDER BY updated_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type scoredDoc struct {
		doc    proto.MemoryDoc
		hasFTS bool
		score  float64
	}
	var matched []scoredDoc
	for rows.Next() {
		var doc proto.MemoryDoc
		var ts int64
		if err := rows.Scan(&doc.Scope, &doc.Project, &doc.ID, &doc.Title, &doc.Content, &doc.OriginNode, &doc.Revision, &ts); err != nil {
			continue
		}
		doc.UpdatedAt = time.Unix(ts, 0).UTC()
		if scopeFilter != "" && scopeFilter != "all" && doc.Scope != scopeFilter {
			continue
		}
		if projectFilter != "" && doc.Project != projectFilter {
			continue
		}
		// Enforce project device whitelist when queried by a station
		if requesterNode != "" && doc.Scope == "project" {
			allowed := aclMap[doc.Project]
			if len(allowed) > 0 && !containsStr(allowed, requesterNode) {
				continue
			}
		}
		key := doc.Scope + "|" + doc.Project + "|" + doc.ID
		score, hasFTS := ftsRanks[key]
		if q != "" && !hasFTS {
			hay := strings.ToLower(doc.Title + "\n" + doc.Content + "\n" + doc.Project + "\n" + doc.ID)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		matched = append(matched, scoredDoc{doc: doc, hasFTS: hasFTS, score: score})
	}

	if q != "" {
		sort.SliceStable(matched, func(i, j int) bool {
			if matched[i].hasFTS != matched[j].hasFTS {
				return matched[i].hasFTS
			}
			if matched[i].hasFTS && matched[i].score != matched[j].score {
				return matched[i].score < matched[j].score
			}
			return matched[i].doc.UpdatedAt.After(matched[j].doc.UpdatedAt)
		})
	}

	out := make([]proto.MemoryDoc, 0, len(matched))
	for _, item := range matched {
		out = append(out, item.doc)
	}
	return out, nil
}

func (d *DB) SetProjectACL(acl proto.ProjectACL) error {
	b, _ := json.Marshal(acl.AllowedNodes)
	_, err := d.sql.Exec(`
		INSERT INTO project_acls(project, allowed_nodes_json)
		VALUES(?, ?)
		ON CONFLICT(project) DO UPDATE SET allowed_nodes_json=excluded.allowed_nodes_json
	`, acl.Project, string(b))
	return err
}

func (d *DB) ListProjectACLs() ([]proto.ProjectACL, error) {
	rows, err := d.sql.Query(`SELECT project, allowed_nodes_json FROM project_acls ORDER BY project ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var res []proto.ProjectACL
	for rows.Next() {
		var proj, raw string
		if err := rows.Scan(&proj, &raw); err != nil {
			continue
		}
		var nodes []string
		_ = json.Unmarshal([]byte(raw), &nodes)
		res = append(res, proto.ProjectACL{Project: proj, AllowedNodes: nodes})
	}
	return res, nil
}

func (d *DB) UpsertTalkMessage(msg proto.TalkMessage) error {
	_, err := d.sql.Exec(`
		INSERT INTO talk_messages(id, room, from_node, from_agent, to_node, to_agent, content, reply, status, hops, max_hops, created_at, updated_at)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			reply=excluded.reply,
			status=excluded.status,
			updated_at=excluded.updated_at
	`, msg.ID, msg.Room, msg.FromNode, msg.FromAgent, msg.ToNode, msg.ToAgent, msg.Content, msg.Reply, msg.Status, msg.Hops, msg.MaxHops, msg.CreatedAt.Unix(), msg.UpdatedAt.Unix())
	return err
}

func (d *DB) GetTalkMessage(id string) (*proto.TalkMessage, error) {
	row := d.sql.QueryRow(`
		SELECT id, room, from_node, from_agent, to_node, to_agent, content, reply, status, hops, max_hops, created_at, updated_at
		FROM talk_messages WHERE id = ?
	`, id)
	var m proto.TalkMessage
	var cts, uts int64
	if err := row.Scan(&m.ID, &m.Room, &m.FromNode, &m.FromAgent, &m.ToNode, &m.ToAgent, &m.Content, &m.Reply, &m.Status, &m.Hops, &m.MaxHops, &cts, &uts); err != nil {
		return nil, err
	}
	m.CreatedAt = time.Unix(cts, 0).UTC()
	m.UpdatedAt = time.Unix(uts, 0).UTC()
	return &m, nil
}

func (d *DB) ListTalkMessages(limit int) ([]proto.TalkMessage, error) {
	if limit <= 0 || limit > 200 {
		limit = 60
	}
	rows, err := d.sql.Query(`
		SELECT id, room, from_node, from_agent, to_node, to_agent, content, reply, status, hops, max_hops, created_at, updated_at
		FROM talk_messages ORDER BY created_at DESC LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var res []proto.TalkMessage
	for rows.Next() {
		var m proto.TalkMessage
		var cts, uts int64
		if err := rows.Scan(&m.ID, &m.Room, &m.FromNode, &m.FromAgent, &m.ToNode, &m.ToAgent, &m.Content, &m.Reply, &m.Status, &m.Hops, &m.MaxHops, &cts, &uts); err != nil {
			continue
		}
		m.CreatedAt = time.Unix(cts, 0).UTC()
		m.UpdatedAt = time.Unix(uts, 0).UTC()
		res = append(res, m)
	}
	return res, nil
}

func (d *DB) SetAgentWatch(node, pane string, createdAt time.Time) error {
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	_, err := d.sql.Exec(`
		INSERT INTO agent_watches(node_name, pane_id, created_at)
		VALUES(?, ?, ?)
		ON CONFLICT(node_name, pane_id) DO UPDATE SET created_at=excluded.created_at
	`, node, pane, createdAt.Unix())
	return err
}

func (d *DB) DeleteAgentWatch(node, pane string) error {
	_, err := d.sql.Exec(`DELETE FROM agent_watches WHERE node_name=? AND pane_id=?`, node, pane)
	return err
}

func (d *DB) ListAgentWatches() ([]proto.AgentWatch, error) {
	rows, err := d.sql.Query(`SELECT node_name, pane_id, created_at FROM agent_watches ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]proto.AgentWatch, 0)
	for rows.Next() {
		var w proto.AgentWatch
		var ts int64
		if err := rows.Scan(&w.NodeName, &w.PaneID, &ts); err != nil {
			continue
		}
		w.CreatedAt = time.Unix(ts, 0).UTC()
		out = append(out, w)
	}
	return out, nil
}

func (d *DB) GetSetting(key string) (string, error) {
	var val string
	err := d.sql.QueryRow(`SELECT value_json FROM kv_settings WHERE key = ?`, key).Scan(&val)
	if err != nil {
		return "", err
	}
	return val, nil
}

func (d *DB) SetSetting(key, valJSON string) error {
	_, err := d.sql.Exec(`
		INSERT INTO kv_settings(key, value_json, updated_at)
		VALUES(?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value_json=excluded.value_json, updated_at=excluded.updated_at
	`, key, valJSON, time.Now().UTC().Unix())
	return err
}

func (d *DB) ReplaceNodeTokenUsage(nodeName string, buckets []proto.TokenBucket) error {
	if nodeName == "" {
		return nil
	}
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM token_usage_daily WHERE node_name = ?`, nodeName); err != nil {
		return err
	}
	now := time.Now().UTC().Unix()
	stmt, err := tx.Prepare(`
		INSERT INTO token_usage_daily(node_name, date, agent, model, input_tokens, cache_read, cache_write, output_tokens, requests, updated_at)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(node_name, date, agent, model) DO UPDATE SET
			input_tokens=excluded.input_tokens,
			cache_read=excluded.cache_read,
			cache_write=excluded.cache_write,
			output_tokens=excluded.output_tokens,
			requests=excluded.requests,
			updated_at=excluded.updated_at
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, b := range buckets {
		if b.Date == "" || b.Agent == "" {
			continue
		}
		if _, err := stmt.Exec(nodeName, b.Date, b.Agent, b.Model, b.InputTokens, b.CacheRead, b.CacheWrite, b.OutputTokens, b.Requests, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (d *DB) QueryTokenUsage(sinceDate string) ([]proto.TokenBucket, error) {
	var rows *sql.Rows
	var err error
	if sinceDate != "" {
		rows, err = d.sql.Query(`
			SELECT node_name, date, agent, model, input_tokens, cache_read, cache_write, output_tokens, requests
			FROM token_usage_daily WHERE date >= ? ORDER BY date ASC
		`, sinceDate)
	} else {
		rows, err = d.sql.Query(`
			SELECT node_name, date, agent, model, input_tokens, cache_read, cache_write, output_tokens, requests
			FROM token_usage_daily ORDER BY date ASC
		`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]proto.TokenBucket, 0)
	for rows.Next() {
		var b proto.TokenBucket
		if err := rows.Scan(&b.NodeName, &b.Date, &b.Agent, &b.Model, &b.InputTokens, &b.CacheRead, &b.CacheWrite, &b.OutputTokens, &b.Requests); err != nil {
			continue
		}
		out = append(out, b)
	}
	return out, nil
}

func containsStr(list []string, target string) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}
