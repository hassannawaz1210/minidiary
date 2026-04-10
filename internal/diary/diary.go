// Package diary handles reading, writing, and managing encrypted diary files.
package diary

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/hassan/mini-diary-tui/internal/constants"
	"github.com/hassan/mini-diary-tui/internal/crypto"
	"github.com/hassan/mini-diary-tui/internal/util"
)

type entry struct {
	ID          string `json:"id"`
	DateUpdated string `json:"dateUpdated"`
	Title       string `json:"title"`
	Text        string `json:"text"`
}

type metadata struct {
	Application string `json:"application"`
	Version     string `json:"version"`
	DateUpdated string `json:"dateUpdated"`
}

type diaryFile struct {
	Metadata metadata           `json:"metadata"`
	Entries  map[string][]entry `json:"entries"`
}

// Diary holds the decrypted diary data and provides methods to manipulate it.
type Diary struct {
	data           diaryFile
	filePath       string
	hashedPassword string
}

// EntryData holds the user-visible fields of a diary entry.
type EntryData struct {
	Title string
	Text  string
}

func formatDateUpdated(t time.Time) string {
	return t.Format(constants.DateUpdatedFormat)
}

// Open reads and decrypts an existing diary file.
func Open(filePath, password string) (*Diary, error) {
	hashedPw, err := crypto.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	ciphertext, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	plaintext, err := crypto.Decrypt(ciphertext, hashedPw)
	if err != nil {
		return nil, err
	}

	var data diaryFile
	if err := json.Unmarshal(plaintext, &data); err != nil {
		return nil, fmt.Errorf("invalid diary format (wrong password?): %w", err)
	}

	if data.Entries == nil {
		data.Entries = make(map[string][]entry)
	}

	return &Diary{
		data:           data,
		filePath:       filePath,
		hashedPassword: hashedPw,
	}, nil
}

// New creates a new empty diary.
func New(filePath, password string) (*Diary, error) {
	hashedPw, err := crypto.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	return &Diary{
		data: diaryFile{
			Metadata: metadata{
				Application: constants.AppName,
				Version:     constants.AppVersion,
				DateUpdated: formatDateUpdated(time.Now()),
			},
			Entries: make(map[string][]entry),
		},
		filePath:       filePath,
		hashedPassword: hashedPw,
	}, nil
}

// Save encrypts and writes the diary to disk.
func (d *Diary) Save() error {
	d.data.Metadata.DateUpdated = formatDateUpdated(time.Now())

	plaintext, err := json.Marshal(d.data)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	ciphertext, err := crypto.Encrypt(plaintext, d.hashedPassword)
	if err != nil {
		return fmt.Errorf("encrypt: %w", err)
	}

	if err := os.WriteFile(d.filePath, ciphertext, constants.FilePermOwnerRW); err != nil {
		return fmt.Errorf("write file: %w", err)
	}

	return nil
}

// GetEntry returns the entry data for a given date, or nil if none exists.
func (d *Diary) GetEntry(date time.Time) *EntryData {
	key := date.Format(constants.DateKeyFormat)
	entries := d.data.Entries[key]
	if len(entries) == 0 {
		return nil
	}
	return &EntryData{Title: entries[0].Title, Text: entries[0].Text}
}

// SetEntry creates or updates the entry for a given date.
func (d *Diary) SetEntry(date time.Time, title, text string) {
	key := date.Format(constants.DateKeyFormat)
	now := formatDateUpdated(time.Now())

	entries := d.data.Entries[key]
	if len(entries) > 0 {
		entries[0].Title = title
		entries[0].Text = text
		entries[0].DateUpdated = now
		d.data.Entries[key] = entries
	} else {
		d.data.Entries[key] = []entry{{
			ID:          uuid.NewString(),
			DateUpdated: now,
			Title:       title,
			Text:        text,
		}}
	}
}

// DeleteEntry removes the entry for a given date.
func (d *Diary) DeleteEntry(date time.Time) {
	key := date.Format(constants.DateKeyFormat)
	delete(d.data.Entries, key)
}

// DatesWithEntries returns sorted date strings that have entries.
func (d *Diary) DatesWithEntries() []string {
	dates := make([]string, 0, len(d.data.Entries))
	for k, v := range d.data.Entries {
		if len(v) > 0 && (v[0].Title != "" || v[0].Text != "") {
			dates = append(dates, k)
		}
	}
	sort.Strings(dates)
	return dates
}

// Search returns date keys whose entries contain the query string.
func (d *Diary) Search(query string) []string {
	if query == "" {
		return nil
	}
	var results []string
	for key, entries := range d.data.Entries {
		for _, e := range entries {
			if util.ContainsInsensitive(e.Title, query) || util.ContainsInsensitive(e.Text, query) {
				results = append(results, key)
				break
			}
		}
	}
	sort.Strings(results)
	return results
}

// Stats returns total entry count and total word count.
func (d *Diary) Stats() (entryCount, wordCount int) {
	for _, entries := range d.data.Entries {
		for _, e := range entries {
			if e.Title != "" || e.Text != "" {
				entryCount++
				wordCount += util.CountWords(e.Title) + util.CountWords(e.Text)
			}
		}
	}
	return
}

// FilePath returns the path to the diary file on disk.
func (d *Diary) FilePath() string {
	return d.filePath
}

// ExportJSON writes the diary as unencrypted, pretty-printed JSON to the given path.
func (d *Diary) ExportJSON(path string) error {
	out, err := json.MarshalIndent(d.data, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	if err := os.WriteFile(path, out, constants.FilePermOwnerRW); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	return nil
}
