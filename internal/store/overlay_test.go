package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTitleOverlay(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	s := openClock(t, dir, func() time.Time { return now })
	t.Cleanup(func() { _ = s.Close() })

	raw := "Please rewrite this very long and messy job title that keeps going"
	if !mustApply(t, s, Update{
		Agent:    "bot",
		JobID:    "build 1",
		State:    "running",
		Title:    strPtr(raw),
		Note:     strPtr("looking"),
		Link:     strPtr("https://example.com/job"),
		Progress: intPtr(12),
		Seq:      i64Ptr(1),
	}) {
		t.Fatal("create not applied")
	}
	before, ok := s.Get("bot", "build 1")
	if !ok {
		t.Fatal("missing job")
	}
	lines := countLines(t, dir)
	short := "Rewrite the messy title"
	v, err := s.SetTitleOverlay("bot", "build 1", "  "+short+"  ")
	if err != nil {
		t.Fatal(err)
	}
	if v.Title != short || v.RawTitle != raw {
		t.Fatalf("title=%q raw=%q", v.Title, v.RawTitle)
	}
	if !v.UpdatedAt.Equal(before.UpdatedAt) || !v.StartedAt.Equal(before.StartedAt) {
		t.Fatalf("times moved updated %s started %s", v.UpdatedAt, v.StartedAt)
	}
	if v.Seq == nil || before.Seq == nil || *v.Seq != *before.Seq || v.Progress != before.Progress || v.Note != before.Note || v.Link != before.Link || v.State != before.State {
		t.Fatalf("job fields changed: %+v", v)
	}
	if len(v.History) != len(before.History) {
		t.Fatalf("history %d want %d", len(v.History), len(before.History))
	}
	if countLines(t, dir) != lines {
		t.Fatalf("log lines %d want %d", countLines(t, dir), lines)
	}
	logged, err := os.ReadFile(filepath.Join(dir, logName))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(logged), short) {
		t.Fatal("overlay title written to the log")
	}
	encoded, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), `"raw_title":"`+raw+`"`) {
		t.Fatalf("raw_title missing: %s", encoded)
	}

	now = now.Add(time.Minute)
	if !mustApply(t, s, Update{Agent: "bot", JobID: "build 1", Title: strPtr(raw), Seq: i64Ptr(2)}) {
		t.Fatal("same title not applied")
	}
	got, ok := s.Get("bot", "build 1")
	if !ok || got.Title != short || got.RawTitle != raw || got.Seq == nil || *got.Seq != 2 || !got.UpdatedAt.Equal(now) {
		t.Fatalf("same raw dropped overlay: %+v", got)
	}

	now = now.Add(time.Minute)
	if !mustApply(t, s, Update{Agent: "bot", JobID: "build 1", Progress: intPtr(40), Seq: i64Ptr(3)}) {
		t.Fatal("heartbeat not applied")
	}
	got, ok = s.Get("bot", "build 1")
	if !ok || got.Title != short || got.RawTitle != raw || got.Progress != 40 {
		t.Fatalf("omitted title cleared overlay: %+v", got)
	}
	held := got.UpdatedAt
	if mustApply(t, s, Update{Agent: "bot", JobID: "build 1", Title: strPtr("Other older title text"), Seq: i64Ptr(2)}) {
		t.Fatal("older seq applied")
	}
	got, ok = s.Get("bot", "build 1")
	if !ok || got.Title != short || got.RawTitle != raw || !got.UpdatedAt.Equal(held) || got.Seq == nil || *got.Seq != 3 {
		t.Fatalf("older seq cleared overlay: %+v", got)
	}

	next := "Ship the release notes today"
	now = now.Add(time.Minute)
	if !mustApply(t, s, Update{Agent: "bot", JobID: "build 1", Title: strPtr(next), Seq: i64Ptr(4)}) {
		t.Fatal("new title not applied")
	}
	got, ok = s.Get("bot", "build 1")
	if !ok || got.Title != next || got.RawTitle != "" {
		t.Fatalf("new raw kept overlay: title=%q raw=%q", got.Title, got.RawTitle)
	}
	encoded, err = json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "raw_title") {
		t.Fatalf("raw_title still present: %s", encoded)
	}

	if _, err := s.Delete("bot", "build 1"); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Get("bot", "build 1"); ok {
		t.Fatal("deleted job still present")
	}

	memRaw := "Remember this very long title that should stay after restart because the board must keep the full raw title intact"
	memShort := "Remember the long title"
	if !mustApply(t, s, Update{Agent: "bot", JobID: "mem", State: "running", Title: strPtr(memRaw)}) {
		t.Fatal("mem not applied")
	}
	if _, err := s.SetTitleOverlay("bot", "mem", memShort); err != nil {
		t.Fatal(err)
	}
	before, ok = s.Get("bot", "mem")
	if !ok || before.Title != memShort || before.RawTitle != memRaw {
		t.Fatalf("before restart: %+v", before)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	re, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = re.Close() })
	got, ok = re.Get("bot", "mem")
	if !ok || got.Title != memShort || got.RawTitle != memRaw {
		t.Fatalf("restart dropped overlay: title=%q raw=%q ok=%v", got.Title, got.RawTitle, ok)
	}
	if !got.UpdatedAt.Equal(before.UpdatedAt) || len(got.History) != len(before.History) {
		t.Fatalf("restart moved job: updated %s hist %d", got.UpdatedAt, len(got.History))
	}
	if got.Seq != nil || before.Seq != nil {
		t.Fatalf("seq changed before=%v after=%v", before.Seq, got.Seq)
	}
	logged, err = os.ReadFile(filepath.Join(dir, logName))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(logged), memShort) || strings.Contains(string(logged), short) {
		t.Fatal("overlay title survived in the log")
	}
	rows := readTitleOverlays(t, dir)
	if len(rows) != 1 || rows[0].Agent != "bot" || rows[0].JobID != "mem" || rows[0].Title != memShort || rows[0].For != memRaw {
		t.Fatalf("sidecar after restart %+v", rows)
	}

	_, err = re.SetTitleOverlay("missing", "job", "Hello there now")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing job: %v", err)
	}
	_, err = re.SetTitleOverlay("bot", "mem", "   ")
	var ve *ValidationError
	if !errors.As(err, &ve) || ve.Error() != "title is required" {
		t.Fatalf("blank title: %v", err)
	}
	_, err = re.SetTitleOverlay("bot", "mem", "To the")
	if !errors.As(err, &ve) || ve.Error() != "title is required" {
		t.Fatalf("short cleaned title: %v", err)
	}

	changed := "Ship the notes today"
	if !mustApply(t, re, Update{Agent: "bot", JobID: "mem", Title: strPtr(changed)}) {
		t.Fatal("retitle not applied")
	}
	rows = readTitleOverlays(t, dir)
	if len(rows) != 0 {
		t.Fatalf("cleared overlay still in sidecar: %+v", rows)
	}
	if err := re.Close(); err != nil {
		t.Fatal(err)
	}
	re2, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = re2.Close() })
	got, ok = re2.Get("bot", "mem")
	if !ok || got.Title != changed || got.RawTitle != "" {
		t.Fatalf("stale overlay restored: title=%q raw=%q ok=%v", got.Title, got.RawTitle, ok)
	}
	logged, err = os.ReadFile(filepath.Join(dir, logName))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(logged), memShort) {
		t.Fatal("overlay title survived in the log")
	}
}

func TestSetTitleOverlayCleansTitle(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 5, 2, 12, 0, 0, 0, time.UTC)
	s := openClock(t, dir, func() time.Time { return now })
	t.Cleanup(func() { _ = s.Close() })
	raw := "Please rewrite this very long and messy job title that keeps going"
	if !mustApply(t, s, Update{Agent: "bot", JobID: "build 1", State: "running", Title: strPtr(raw)}) {
		t.Fatal("create not applied")
	}
	before, ok := s.Get("bot", "build 1")
	if !ok {
		t.Fatal("missing job")
	}
	in := "Fix the login redirect bug in the postal app when a user signs in from a mobile device and gets sent to the wrong page"
	want := "Fix the login redirect bug in the postal app"
	v, err := s.SetTitleOverlay("bot", "build 1", "  Title: \""+in+".\"  ")
	if err != nil {
		t.Fatal(err)
	}
	if v.Title != want || v.RawTitle != raw {
		t.Fatalf("title=%q raw=%q", v.Title, v.RawTitle)
	}
	if !v.UpdatedAt.Equal(before.UpdatedAt) || len(v.History) != len(before.History) || v.Seq != nil {
		t.Fatalf("overlay moved the job: %+v", v)
	}
	logged, err := os.ReadFile(filepath.Join(dir, logName))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(logged), want) {
		t.Fatal("cleaned overlay title written to the log")
	}
}

func TestTitleOverlaySidecar(t *testing.T) {
	t.Run("delete removes one row", func(t *testing.T) {
		dir := t.TempDir()
		s := openClock(t, dir, time.Now)
		t.Cleanup(func() { _ = s.Close() })
		rawA := "Remember this very long title that should stay after restart"
		rawB := "Please rewrite this very long and messy job title that keeps going"
		shortA := "Remember the long title"
		shortB := "Rewrite the messy title"
		if !mustApply(t, s, Update{Agent: "bot", JobID: "a", State: "running", Title: strPtr(rawA)}) ||
			!mustApply(t, s, Update{Agent: "bot", JobID: "b", State: "running", Title: strPtr(rawB)}) {
			t.Fatal("create not applied")
		}
		if _, err := s.SetTitleOverlay("bot", "a", shortA); err != nil {
			t.Fatal(err)
		}
		if _, err := s.SetTitleOverlay("bot", "b", shortB); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Delete("bot", "a"); err != nil {
			t.Fatal(err)
		}
		rows := readTitleOverlays(t, dir)
		if len(rows) != 1 || rows[0].JobID != "b" || rows[0].Title != shortB || rows[0].For != rawB {
			t.Fatalf("sidecar after delete %+v", rows)
		}
		logged, err := os.ReadFile(filepath.Join(dir, logName))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(logged), shortA) || strings.Contains(string(logged), shortB) {
			t.Fatal("overlay title written to the log")
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		re, err := Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = re.Close() })
		if _, ok := re.Get("bot", "a"); ok {
			t.Fatal("deleted job returned")
		}
		got, ok := re.Get("bot", "b")
		if !ok || got.Title != shortB || got.RawTitle != rawB {
			t.Fatalf("kept overlay: title=%q raw=%q ok=%v", got.Title, got.RawTitle, ok)
		}
	})

	t.Run("clear section and clear all", func(t *testing.T) {
		dir := t.TempDir()
		s := openClock(t, dir, time.Now)
		t.Cleanup(func() { _ = s.Close() })
		runRaw := "Remember this very long title that should stay after restart"
		doneRaw := "Please rewrite this very long and messy job title that keeps going"
		if !mustApply(t, s, Update{Agent: "bot", JobID: "run", State: "running", Title: strPtr(runRaw)}) ||
			!mustApply(t, s, Update{Agent: "bot", JobID: "done", State: "done", Title: strPtr(doneRaw)}) {
			t.Fatal("create not applied")
		}
		if _, err := s.SetTitleOverlay("bot", "run", "Remember the long title"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.SetTitleOverlay("bot", "done", "Rewrite the messy title"); err != nil {
			t.Fatal(err)
		}
		n, err := s.ClearSection("done")
		if err != nil || n != 1 {
			t.Fatalf("clear section n=%d err=%v", n, err)
		}
		rows := readTitleOverlays(t, dir)
		if len(rows) != 1 || rows[0].JobID != "run" {
			t.Fatalf("sidecar after section clear %+v", rows)
		}
		if _, _, err := s.Clear(); err != nil {
			t.Fatal(err)
		}
		rows = readTitleOverlays(t, dir)
		if len(rows) != 0 {
			t.Fatalf("sidecar after clear %+v", rows)
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		re, err := Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer re.Close()
		if _, jobs := re.List(); len(jobs) != 0 {
			t.Fatalf("jobs after clear %d", len(jobs))
		}
	})

	t.Run("corrupt sidecar", func(t *testing.T) {
		dir := t.TempDir()
		s := openClock(t, dir, time.Now)
		raw := "Remember this very long title that should stay after restart"
		if !mustApply(t, s, Update{Agent: "bot", JobID: "mem", State: "running", Title: strPtr(raw)}) {
			t.Fatal("create not applied")
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, titleOverlayFile), []byte("{not json"), 0o644); err != nil {
			t.Fatal(err)
		}
		re, err := Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer re.Close()
		got, ok := re.Get("bot", "mem")
		if !ok || got.Title != raw || got.RawTitle != "" {
			t.Fatalf("corrupt sidecar changed the job: title=%q raw=%q ok=%v", got.Title, got.RawTitle, ok)
		}
	})

	t.Run("stale for", func(t *testing.T) {
		dir := t.TempDir()
		s := openClock(t, dir, time.Now)
		raw := "Remember this very long title that should stay after restart"
		if !mustApply(t, s, Update{Agent: "bot", JobID: "mem", State: "running", Title: strPtr(raw)}) {
			t.Fatal("create not applied")
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		body := []byte(`[{"agent":"bot","job_id":"mem","title":"Remember the long title","for":"some other raw title"}]` + "\n")
		if err := os.WriteFile(filepath.Join(dir, titleOverlayFile), body, 0o644); err != nil {
			t.Fatal(err)
		}
		re, err := Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer re.Close()
		got, ok := re.Get("bot", "mem")
		if !ok || got.Title != raw || got.RawTitle != "" {
			t.Fatalf("stale overlay restored: title=%q raw=%q ok=%v", got.Title, got.RawTitle, ok)
		}
	})
}

func readTitleOverlays(t *testing.T, dir string) []titleOverlayRecord {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, titleOverlayFile))
	if err != nil {
		t.Fatal(err)
	}
	var rows []titleOverlayRecord
	if err := json.Unmarshal(b, &rows); err != nil {
		t.Fatal(err)
	}
	return rows
}
