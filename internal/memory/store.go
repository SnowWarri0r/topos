package memory

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

// Store manages explicit opt-in memory files under ~/mesh-memory/ (NEVER touches ~/.claude).
// Layout:
//   <root>/local/<id>.md            -> strictly local, never synced out
//   <root>/shared/<id>.md           -> synced across all stations
//   <root>/projects/<proj>/<id>.md  -> synced only to whitelisted stations
type Store struct {
	root     string
	nodeName string
}

var slugBadRe = regexp.MustCompile(`[^a-zA-Z0-9_\-]+`)

func NewStore(root, nodeName string) (*Store, error) {
	if root == "" {
		home, _ := os.UserHomeDir()
		root = filepath.Join(home, "mesh-memory")
	}
	for _, sub := range []string{"local", "shared", "projects"} {
		if err := os.MkdirAll(filepath.Join(root, sub), 0o755); err != nil {
			return nil, err
		}
	}
	return &Store{root: root, nodeName: nodeName}, nil
}

func SanitizeID(raw string) string {
	s := strings.TrimSpace(strings.ToLower(raw))
	s = slugBadRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		s = fmt.Sprintf("note-%d", time.Now().Unix())
	}
	return s
}

func (s *Store) docPath(scope, project, id string) (string, error) {
	id = SanitizeID(id)
	switch scope {
	case "local":
		return filepath.Join(s.root, "local", id+".md"), nil
	case "shared":
		return filepath.Join(s.root, "shared", id+".md"), nil
	case "project":
		if strings.TrimSpace(project) == "" {
			return "", fmt.Errorf("project name required for project scope")
		}
		proj := SanitizeID(project)
		dir := filepath.Join(s.root, "projects", proj)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
		return filepath.Join(dir, id+".md"), nil
	default:
		return "", fmt.Errorf("invalid scope %q (must be local|project|shared)", scope)
	}
}

func (s *Store) Write(doc proto.MemoryDoc) (proto.MemoryDoc, error) {
	if doc.ID == "" {
		doc.ID = SanitizeID(doc.Title)
	} else {
		doc.ID = SanitizeID(doc.ID)
	}
	if doc.UpdatedAt.IsZero() {
		doc.UpdatedAt = time.Now().UTC()
	}
	if doc.OriginNode == "" {
		doc.OriginNode = s.nodeName
	}
	if doc.Scope == "local" {
		doc.NodeName = s.nodeName
	}
	path, err := s.docPath(doc.Scope, doc.Project, doc.ID)
	if err != nil {
		return doc, err
	}
	if doc.Revision <= 0 {
		if existing, perr := parseDoc(path, doc.Scope, doc.Project, s.nodeName); perr == nil && existing.Revision > 0 {
			doc.Revision = existing.Revision + 1
		} else {
			doc.Revision = 1
		}
	}
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString("id: " + doc.ID + "\n")
	b.WriteString("title: " + strings.ReplaceAll(doc.Title, "\n", " ") + "\n")
	b.WriteString("scope: " + doc.Scope + "\n")
	if doc.Project != "" {
		b.WriteString("project: " + SanitizeID(doc.Project) + "\n")
	}
	b.WriteString("origin_node: " + doc.OriginNode + "\n")
	b.WriteString("revision: " + strconv.FormatInt(doc.Revision, 10) + "\n")
	b.WriteString("updated_at: " + doc.UpdatedAt.UTC().Format(time.RFC3339) + "\n")
	b.WriteString("---\n\n")
	b.WriteString(doc.Content)
	if !strings.HasSuffix(doc.Content, "\n") {
		b.WriteString("\n")
	}
	return doc, os.WriteFile(path, []byte(b.String()), 0o644)
}

func (s *Store) Delete(scope, project, id string) error {
	path, err := s.docPath(scope, project, id)
	if err != nil {
		return err
	}
	err = os.Remove(path)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func parseDoc(path, fallbackScope, fallbackProject, nodeName string) (proto.MemoryDoc, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return proto.MemoryDoc{}, err
	}
	text := string(raw)
	doc := proto.MemoryDoc{
		ID:      strings.TrimSuffix(filepath.Base(path), ".md"),
		Scope:   fallbackScope,
		Project: fallbackProject,
	}
	if fallbackScope == "local" {
		doc.NodeName = nodeName
	}
	if st, err := os.Stat(path); err == nil {
		doc.UpdatedAt = st.ModTime().UTC()
	}
	if strings.HasPrefix(text, "---\n") {
		if end := strings.Index(text[4:], "\n---"); end >= 0 {
			header := text[4 : 4+end]
			body := strings.TrimLeft(text[4+end+4:], "\r\n")
			doc.Content = body
			for _, line := range strings.Split(header, "\n") {
				k, v, ok := strings.Cut(line, ":")
				if !ok {
					continue
				}
				k = strings.TrimSpace(k)
				v = strings.TrimSpace(v)
				switch k {
				case "id":
					if v != "" {
						doc.ID = v
					}
				case "title":
					doc.Title = v
				case "scope":
					if v != "" {
						doc.Scope = v
					}
				case "project":
					doc.Project = v
				case "origin_node":
					doc.OriginNode = v
				case "revision":
					if rev, err := strconv.ParseInt(v, 10, 64); err == nil && rev > 0 {
						doc.Revision = rev
					}
				case "updated_at":
					if ts, err := time.Parse(time.RFC3339, v); err == nil {
						doc.UpdatedAt = ts
					}
				}
			}
		} else {
			doc.Content = text
		}
	} else {
		doc.Content = text
	}
	if doc.Title == "" {
		doc.Title = doc.ID
	}
	return doc, nil
}

func (s *Store) List(scopeFilter, query string) ([]proto.MemoryDoc, error) {
	q := strings.ToLower(strings.TrimSpace(query))
	var docs []proto.MemoryDoc

	scanDir := func(dir, scope, project string) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
				continue
			}
			d, err := parseDoc(filepath.Join(dir, e.Name()), scope, project, s.nodeName)
			if err != nil {
				continue
			}
			if q != "" {
				hay := strings.ToLower(d.Title + "\n" + d.Content + "\n" + d.Project + "\n" + d.ID)
				if !strings.Contains(hay, q) {
					continue
				}
			}
			docs = append(docs, d)
		}
	}

	if scopeFilter == "" || scopeFilter == "all" || scopeFilter == "local" {
		scanDir(filepath.Join(s.root, "local"), "local", "")
	}
	if scopeFilter == "" || scopeFilter == "all" || scopeFilter == "shared" {
		scanDir(filepath.Join(s.root, "shared"), "shared", "")
	}
	if scopeFilter == "" || scopeFilter == "all" || scopeFilter == "project" {
		projs, err := os.ReadDir(filepath.Join(s.root, "projects"))
		if err == nil {
			for _, p := range projs {
				if p.IsDir() {
					scanDir(filepath.Join(s.root, "projects", p.Name()), "project", p.Name())
				}
			}
		}
	}

	sort.Slice(docs, func(i, j int) bool {
		return docs[i].UpdatedAt.After(docs[j].UpdatedAt)
	})
	return docs, nil
}
