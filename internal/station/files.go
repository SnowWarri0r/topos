package station

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

const (
	maxFileChunkBytes = 2 << 20   // 2 MiB per RPC chunk
	maxFileStreamSize = 512 << 20 // 512 MiB hard safety cap
)

var skipWalkDirs = map[string]bool{
	".git":                      true,
	"node_modules":              true,
	".next":                     true,
	".nuxt":                     true,
	".svelte-kit":               true,
	"vendor":                    true,
	"__pycache__":               true,
	".venv":                     true,
	"venv":                      true,
	"target":                    true,
	".cache":                    true,
	".cargo":                    true,
	".npm":                      true,
	".pnpm-store":               true,
	".yarn":                     true,
	"Library":                   true,
	"AppData":                   true,
	"$RECYCLE.BIN":              true,
	"System Volume Information": true,
	".Trash":                    true,
	".Spotlight-V100":           true,
	".fseventsd":                true,
	"go":                        false,
}

func expandUserPath(raw string) (string, string) {
	home, _ := os.UserHomeDir()
	p := strings.TrimSpace(raw)
	if p == "" {
		if home != "" {
			return filepath.Clean(home), home
		}
		wd, _ := os.Getwd()
		return filepath.Clean(wd), home
	}
	if p == "~" && home != "" {
		return filepath.Clean(home), home
	}
	if (strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`)) && home != "" {
		return filepath.Clean(filepath.Join(home, p[2:])), home
	}
	return filepath.Clean(p), home
}

func classifyFile(name string) (kind string, mimeType string) {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".png":
		return "image", "image/png"
	case ".jpg", ".jpeg":
		return "image", "image/jpeg"
	case ".webp":
		return "image", "image/webp"
	case ".gif":
		return "image", "image/gif"
	case ".svg":
		return "image", "image/svg+xml"
	case ".avif":
		return "image", "image/avif"
	case ".bmp":
		return "image", "image/bmp"
	case ".ico":
		return "image", "image/x-icon"
	case ".mp4", ".m4v":
		return "video", "video/mp4"
	case ".webm":
		return "video", "video/webm"
	case ".mov":
		return "video", "video/quicktime"
	case ".mkv":
		return "video", "video/x-matroska"
	case ".ogv":
		return "video", "video/ogg"
	case ".mp3":
		return "audio", "audio/mpeg"
	case ".wav":
		return "audio", "audio/wav"
	case ".m4a":
		return "audio", "audio/mp4"
	case ".ogg", ".opus":
		return "audio", "audio/ogg"
	case ".flac":
		return "audio", "audio/flac"
	case ".aac":
		return "audio", "audio/aac"
	case ".pdf":
		return "pdf", "application/pdf"
	case ".md", ".markdown", ".mdx":
		return "markdown", "text/markdown; charset=utf-8"
	case ".html", ".htm":
		return "html", "text/html; charset=utf-8"
	case ".json", ".jsonl":
		return "text", "application/json; charset=utf-8"
	case ".txt", ".log", ".csv", ".tsv", ".yaml", ".yml", ".toml", ".xml", ".ini", ".conf", ".env",
		".go", ".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs", ".py", ".rs", ".sh", ".zsh", ".bash", ".css", ".sql":
		return "text", "text/plain; charset=utf-8"
	default:
		mt := mime.TypeByExtension(ext)
		if mt == "" {
			mt = "application/octet-stream"
		}
		return "other", mt
	}
}

func matchesArtifactFilter(kind, filter string) bool {
	switch filter {
	case "media":
		return kind == "image" || kind == "video" || kind == "audio"
	case "artifacts":
		return kind == "image" || kind == "video" || kind == "audio" || kind == "pdf" || kind == "markdown" || kind == "html"
	default:
		return true
	}
}

func listNodeFiles(ctx context.Context, req proto.FileListReq) (proto.FileListResp, error) {
	dir, home := expandUserPath(req.Dir)
	info, err := os.Stat(dir)
	if err != nil {
		return proto.FileListResp{}, fmt.Errorf("cannot access %s: %w", dir, err)
	}
	if !info.IsDir() {
		dir = filepath.Dir(dir)
	}

	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode != "browse" {
		mode = "recent"
	}
	filter := strings.ToLower(strings.TrimSpace(req.Filter))
	if filter == "" {
		if mode == "recent" {
			filter = "artifacts"
		} else {
			filter = "all"
		}
	}
	limit := req.Limit
	if limit <= 0 || limit > 200 {
		limit = 80
	}

	parent := filepath.Dir(dir)
	if parent == dir {
		parent = ""
	}
	uploadsDir := ""
	if home != "" {
		uploadsDir = filepath.Join(home, ".topos", "uploads")
	}

	resp := proto.FileListResp{
		Dir:        dir,
		HomeDir:    home,
		UploadsDir: uploadsDir,
		ParentDir:  parent,
		Mode:       mode,
		Entries:    []proto.FileEntry{},
	}

	if mode == "browse" {
		items, err := os.ReadDir(dir)
		if err != nil {
			return proto.FileListResp{}, err
		}
		var dirs []proto.FileEntry
		var files []proto.FileEntry
		for _, de := range items {
			name := de.Name()
			full := filepath.Join(dir, name)
			fi, err := de.Info()
			if err != nil {
				continue
			}
			// Follow symlinks lightly for directories
			isDir := fi.IsDir()
			if fi.Mode()&os.ModeSymlink != 0 {
				if targetInfo, err := os.Stat(full); err == nil {
					fi = targetInfo
					isDir = targetInfo.IsDir()
				}
			}
			if isDir {
				dirs = append(dirs, proto.FileEntry{
					Name:    name,
					Path:    full,
					RelPath: name,
					IsDir:   true,
					ModTime: fi.ModTime().Unix(),
					Kind:    "dir",
				})
				continue
			}
			if !fi.Mode().IsRegular() {
				continue
			}
			kind, mt := classifyFile(name)
			if !matchesArtifactFilter(kind, filter) {
				continue
			}
			files = append(files, proto.FileEntry{
				Name:    name,
				Path:    full,
				RelPath: name,
				Size:    fi.Size(),
				ModTime: fi.ModTime().Unix(),
				Kind:    kind,
				Mime:    mt,
			})
		}
		sort.Slice(dirs, func(i, j int) bool {
			return strings.ToLower(dirs[i].Name) < strings.ToLower(dirs[j].Name)
		})
		sort.Slice(files, func(i, j int) bool {
			if files[i].ModTime != files[j].ModTime {
				return files[i].ModTime > files[j].ModTime
			}
			return strings.ToLower(files[i].Name) < strings.ToLower(files[j].Name)
		})
		combined := append(dirs, files...)
		if len(combined) > limit {
			resp.Truncated = true
			combined = combined[:limit]
		}
		resp.Entries = combined
		return resp, nil
	}

	// Recent recursive artifact scan
	maxDepth := 5
	if home != "" && filepath.Clean(dir) == filepath.Clean(home) {
		maxDepth = 3
	}
	deadline := time.Now().Add(2500 * time.Millisecond)
	visited := 0
	const maxVisited = 6000
	var collected []proto.FileEntry

	walkErr := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if ctx.Err() != nil || time.Now().After(deadline) || visited >= maxVisited {
			resp.Truncated = true
			return filepath.SkipAll
		}
		if p == dir {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return nil
		}
		depth := strings.Count(rel, string(filepath.Separator)) + 1
		name := d.Name()

		if d.IsDir() {
			if depth > maxDepth {
				return filepath.SkipDir
			}
			if skipWalkDirs[name] {
				return filepath.SkipDir
			}
			// Skip hidden subdirectories except .topos so user uploads/artifacts remain visible
			if strings.HasPrefix(name, ".") && name != ".topos" {
				return filepath.SkipDir
			}
			return nil
		}

		visited++
		if !d.Type().IsRegular() {
			return nil
		}
		kind, mt := classifyFile(name)
		if !matchesArtifactFilter(kind, filter) {
			return nil
		}
		fi, err := d.Info()
		if err != nil || fi.Size() == 0 {
			return nil
		}
		collected = append(collected, proto.FileEntry{
			Name:    name,
			Path:    p,
			RelPath: filepath.ToSlash(rel),
			Size:    fi.Size(),
			ModTime: fi.ModTime().Unix(),
			Kind:    kind,
			Mime:    mt,
		})
		return nil
	})
	_ = walkErr

	sort.Slice(collected, func(i, j int) bool {
		if collected[i].ModTime != collected[j].ModTime {
			return collected[i].ModTime > collected[j].ModTime
		}
		return collected[i].RelPath < collected[j].RelPath
	})
	if len(collected) > limit {
		resp.Truncated = true
		collected = collected[:limit]
	}
	resp.Entries = collected
	return resp, nil
}

func readNodeFileChunk(req proto.FileReadReq) (proto.FileReadResp, error) {
	fullPath, _ := expandUserPath(req.Path)
	if strings.TrimSpace(req.Path) == "" {
		return proto.FileReadResp{}, fmt.Errorf("path is required")
	}
	fi, err := os.Stat(fullPath)
	if err != nil {
		return proto.FileReadResp{}, err
	}
	if !fi.Mode().IsRegular() {
		return proto.FileReadResp{}, fmt.Errorf("not a regular file")
	}
	if fi.Size() > maxFileStreamSize {
		return proto.FileReadResp{}, fmt.Errorf("file exceeds 512 MB streaming limit")
	}

	name := filepath.Base(fullPath)
	kind, mt := classifyFile(name)
	resp := proto.FileReadResp{
		Path:    fullPath,
		Name:    name,
		Size:    fi.Size(),
		ModTime: fi.ModTime().Unix(),
		Mime:    mt,
		Kind:    kind,
		Offset:  req.Offset,
	}
	if req.MetaOnly || fi.Size() == 0 {
		return resp, nil
	}

	offset := req.Offset
	if offset < 0 {
		offset = 0
	}
	if offset >= fi.Size() {
		resp.Offset = offset
		return resp, nil
	}
	length := req.Length
	if length <= 0 || length > maxFileChunkBytes {
		length = maxFileChunkBytes
	}
	remaining := fi.Size() - offset
	if length > remaining {
		length = remaining
	}

	f, err := os.Open(fullPath)
	if err != nil {
		return proto.FileReadResp{}, err
	}
	defer f.Close()

	buf := make([]byte, length)
	n, err := f.ReadAt(buf, offset)
	if err != nil && err != io.EOF {
		return proto.FileReadResp{}, err
	}
	resp.Offset = offset
	resp.DataB64 = base64.StdEncoding.EncodeToString(buf[:n])
	return resp, nil
}
