package tests

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hassan/mini-diary-tui/internal/diary"
)

func tempDiaryPath(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	return filepath.Join(dir, "test-diary.txt")
}

func TestNewDiaryAndSave(t *testing.T) {
	path := tempDiaryPath(t)

	d, err := diary.New(path, "password")
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if err := d.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	if _, err := os.Stat(path); err != nil {
		t.Fatalf("file not created: %v", err)
	}
}

func TestOpenDiary(t *testing.T) {
	path := tempDiaryPath(t)

	d, _ := diary.New(path, "password")
	d.SetEntry(time.Date(2026, 1, 15, 0, 0, 0, 0, time.Local), "Title", "Body text")
	if err := d.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	d2, err := diary.Open(path, "password")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	entry := d2.GetEntry(time.Date(2026, 1, 15, 0, 0, 0, 0, time.Local))
	if entry == nil {
		t.Fatal("expected entry, got nil")
	}
	if entry.Title != "Title" {
		t.Errorf("title = %q, want %q", entry.Title, "Title")
	}
	if entry.Text != "Body text" {
		t.Errorf("text = %q, want %q", entry.Text, "Body text")
	}
}

func TestOpenWrongPassword(t *testing.T) {
	path := tempDiaryPath(t)

	d, _ := diary.New(path, "correct")
	if err := d.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	_, err := diary.Open(path, "wrong")
	if err == nil {
		t.Error("expected error opening with wrong password")
	}
}

func TestSetAndDeleteEntry(t *testing.T) {
	path := tempDiaryPath(t)
	d, _ := diary.New(path, "pw")

	date := time.Date(2026, 3, 10, 0, 0, 0, 0, time.Local)

	d.SetEntry(date, "Hello", "World")
	if entry := d.GetEntry(date); entry == nil {
		t.Fatal("entry should exist after SetEntry")
	}

	d.DeleteEntry(date)
	if entry := d.GetEntry(date); entry != nil {
		t.Error("entry should be nil after DeleteEntry")
	}
}

func TestDatesWithEntries(t *testing.T) {
	path := tempDiaryPath(t)
	d, _ := diary.New(path, "pw")

	d.SetEntry(time.Date(2026, 1, 5, 0, 0, 0, 0, time.Local), "A", "")
	d.SetEntry(time.Date(2026, 1, 10, 0, 0, 0, 0, time.Local), "", "B")
	d.SetEntry(time.Date(2026, 1, 15, 0, 0, 0, 0, time.Local), "", "")

	dates := d.DatesWithEntries()
	if len(dates) != 2 {
		t.Errorf("got %d dates, want 2 (empty entry should be excluded)", len(dates))
	}
}

func TestSearch(t *testing.T) {
	path := tempDiaryPath(t)
	d, _ := diary.New(path, "pw")

	d.SetEntry(time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local), "New Year", "Happy new year!")
	d.SetEntry(time.Date(2026, 2, 14, 0, 0, 0, 0, time.Local), "Valentine", "Love day")

	results := d.Search("year")
	if len(results) != 1 {
		t.Errorf("search 'year': got %d results, want 1", len(results))
	}

	results = d.Search("LOVE")
	if len(results) != 1 {
		t.Errorf("search 'LOVE' (case insensitive): got %d results, want 1", len(results))
	}

	results = d.Search("xyz")
	if len(results) != 0 {
		t.Errorf("search 'xyz': got %d results, want 0", len(results))
	}
}

func TestStats(t *testing.T) {
	path := tempDiaryPath(t)
	d, _ := diary.New(path, "pw")

	d.SetEntry(time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local), "Hello", "world foo bar")
	d.SetEntry(time.Date(2026, 1, 2, 0, 0, 0, 0, time.Local), "Test", "one two")

	entries, words := d.Stats()
	if entries != 2 {
		t.Errorf("entries = %d, want 2", entries)
	}
	if words != 7 { // Hello + world foo bar + Test + one two = 7
		t.Errorf("words = %d, want 7", words)
	}
}

func TestExportJSON(t *testing.T) {
	path := tempDiaryPath(t)
	d, _ := diary.New(path, "pw")

	d.SetEntry(time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local), "Test", "Content")

	exportPath := filepath.Join(t.TempDir(), "export.json")
	if err := d.ExportJSON(exportPath); err != nil {
		t.Fatalf("ExportJSON: %v", err)
	}

	data, err := os.ReadFile(exportPath)
	if err != nil {
		t.Fatalf("read export: %v", err)
	}

	if len(data) == 0 {
		t.Error("export file is empty")
	}
}
