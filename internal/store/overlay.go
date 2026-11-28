package store

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const titleOverlayFile = "title-overlays.json"

// titleOverlayRecord is one sidecar record. For is the raw title the overlay
// was computed from. Rows are not log events.
type titleOverlayRecord struct {
	Agent string `json:"agent"`
	JobID string `json:"job_id"`
	Title string `json:"title"`
	For   string `json:"for"`
}

func (s *Store) overlayPath() string {
	return filepath.Join(filepath.Dir(s.path), titleOverlayFile)
}

// loadTitleOverlays restores display titles after replay. A missing or corrupt
// sidecar is ignored so Open still succeeds. A row applies only when that
// job is still present and its raw title is unchanged.
func (s *Store) loadTitleOverlays() {
	b, err := os.ReadFile(s.overlayPath())
	if err != nil || len(bytes.TrimSpace(b)) == 0 {
		return
	}
	var rows []titleOverlayRecord
	if err := json.Unmarshal(b, &rows); err != nil {
		return
	}
	for _, row := range rows {
		if strings.TrimSpace(row.Title) == "" {
			continue
		}
		job, ok := s.jobs[jobKey(row.Agent, row.JobID)]
		if !ok || job.title != row.For {
			continue
		}
		job.titleOverlay = row.Title
		job.overlayFor = row.For
	}
}

// saveTitleOverlays writes the current overlays. The caller has already updated
// memory and holds s.mu. A write error is ignored so a sidecar problem cannot
// fail Apply, Delete, Clear, or SetTitleOverlay.
func (s *Store) saveTitleOverlays() {
	if s == nil || s.path == "" {
		return
	}
	_ = s.writeOverlays()
}

func (s *Store) writeOverlays() error {
	rows := make([]titleOverlayRecord, 0)
	for _, job := range s.jobs {
		if job.titleOverlay == "" {
			continue
		}
		rows = append(rows, titleOverlayRecord{
			Agent: job.agent,
			JobID: job.jobID,
			Title: job.titleOverlay,
			For:   job.overlayFor,
		})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Agent != rows[j].Agent {
			return rows[i].Agent < rows[j].Agent
		}
		return rows[i].JobID < rows[j].JobID
	})
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(rows); err != nil {
		return err
	}
	return writeOverlayFile(s.overlayPath(), buf.Bytes())
}

func writeOverlayFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".title-overlays-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmp)
		}
	}()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Chmod(0o644); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	ok = true
	return syncDir(dir)
}
