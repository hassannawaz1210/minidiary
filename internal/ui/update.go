package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/hassan/mini-diary-tui/internal/constants"
	"github.com/hassan/mini-diary-tui/internal/diary"
)

type clearStatusMsg struct{}

func clearStatusAfter(seconds int) tea.Cmd {
	return tea.Tick(time.Duration(seconds)*time.Second, func(time.Time) tea.Msg {
		return clearStatusMsg{}
	})
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case clearStatusMsg:
		m.status = statusMsg{}
		return m, nil
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		editorWidth := m.width - m.sidebarWidth() - 7
		if editorWidth < constants.MinContentWidth {
			editorWidth = constants.MinContentWidth
		}
		m.editor.SetWidth(editorWidth)
		m.editor.SetHeight(m.height - 10)
		return m, nil

	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			if m.mode == modeTitle || m.mode == modeEditor {
				m.commitEntry()
			}
			m.saveIfDirty()
			return m, tea.Quit
		}

		switch m.mode {
		case modePassword:
			return m.updatePassword(msg)
		case modeCalendar:
			return m.updateCalendar(msg)
		case modeTitle:
			return m.updateTitle(msg)
		case modeEditor:
			return m.updateEditor(msg)
		case modeSearch:
			return m.updateSearch(msg)
		case modeConfirmQuit:
			return m.updateConfirmQuit(msg)
		case modeConfirmClear:
			return m.updateConfirmClear(msg)
		case modeGoToDate:
			return m.updateGoToDate(msg)
		}
	}

	var cmd tea.Cmd
	switch m.mode {
	case modePassword:
		m.passwordInput, cmd = m.passwordInput.Update(msg)
	case modeTitle:
		m.titleInput, cmd = m.titleInput.Update(msg)
	case modeEditor:
		m.editor, cmd = m.editor.Update(msg)
	case modeSearch:
		m.searchInput, cmd = m.searchInput.Update(msg)
	case modeGoToDate:
		m.dateInput, cmd = m.dateInput.Update(msg)
	}
	return m, cmd
}

func (m Model) updatePassword(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEnter:
		pw := m.passwordInput.Value()
		if pw == "" {
			m.status = statusMsg{"password cannot be empty", true}
			return m, nil
		}

		if m.isNew {
			d, err := diary.New(m.filePath, pw)
			if err != nil {
				m.status = statusMsg{err.Error(), true}
				return m, nil
			}
			m.diary = d
			m.status = statusMsg{"new diary created", false}
		} else {
			d, err := diary.Open(m.filePath, pw)
			if err != nil {
				m.status = statusMsg{"wrong password or corrupted file", true}
				m.passwordInput.SetValue("")
				return m, nil
			}
			m.diary = d
			m.status = statusMsg{"diary unlocked", false}
		}

		m.calendar.SetEntryDays(m.diary.DatesWithEntries())
		m.loadEntry()
		m.mode = modeCalendar
		return m, nil

	case tea.KeyCtrlC, tea.KeyEsc:
		return m, tea.Quit
	}

	var cmd tea.Cmd
	m.passwordInput, cmd = m.passwordInput.Update(msg)
	return m, cmd
}

func (m Model) updateCalendar(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.diary == nil {
		return m, nil
	}

	switch msg.String() {
	case "q":
		if m.dirty {
			m.mode = modeConfirmQuit
			return m, nil
		}
		return m, tea.Quit
	case "h", "left":
		m.navigateTo(func() { m.calendar.PrevDay() })
	case "l", "right":
		m.navigateTo(func() { m.calendar.NextDay() })
	case "k", "up":
		m.navigateTo(func() { m.calendar.PrevWeek() })
	case "j", "down":
		m.navigateTo(func() { m.calendar.NextWeek() })
	case "H":
		m.navigateTo(func() { m.calendar.PrevMonth() })
	case "L":
		m.navigateTo(func() { m.calendar.NextMonth() })
	case "t":
		m.navigateTo(func() { m.calendar.GoToToday() })
	case "enter", "e":
		m.mode = modeTitle
		m.titleInput.Focus()
		return m, textinput.Blink
	case "g":
		m.mode = modeGoToDate
		m.dateInput.SetValue("")
		m.dateInput.Focus()
		return m, textinput.Blink
	case "/":
		m.mode = modeSearch
		m.searchInput.SetValue("")
		m.searchInput.Focus()
		return m, textinput.Blink
	case "d":
		m.diary.DeleteEntry(m.calendar.Selected)
		m.calendar.SetEntryDays(m.diary.DatesWithEntries())
		m.loadEntry()
		m.status = statusMsg{"entry deleted", false}
		m.dirty = true
	case "s", "ctrl+s":
		return m, m.forceSave()
	case "x":
		return m, m.exportJSON()
	}
	return m, nil
}

func (m Model) updateTitle(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEnter, tea.KeyDown, tea.KeyTab:
		m.mode = modeEditor
		m.editor.Focus()
		return m, textarea.Blink
	case tea.KeyEsc:
		m.commitEntry()
		m.mode = modeCalendar
		return m, nil
	}

	var cmd tea.Cmd
	m.titleInput, cmd = m.titleInput.Update(msg)
	return m, cmd
}

func (m Model) updateEditor(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc:
		m.commitEntry()
		m.mode = modeCalendar
		m.editor.Blur()
		return m, nil
	case tea.KeyCtrlS:
		m.commitEntry()
		return m, m.forceSave()
	case tea.KeyCtrlR:
		if m.titleInput.Value() != "" || m.editor.Value() != "" {
			m.mode = modeConfirmClear
			return m, nil
		}
	case tea.KeyTab:
		m.editor.InsertString("\t")
		return m, nil
	}

	if msg.String() == "shift+tab" {
		m.mode = modeTitle
		m.titleInput.Focus()
		m.editor.Blur()
		return m, textinput.Blink
	}

	var cmd tea.Cmd
	m.editor, cmd = m.editor.Update(msg)
	return m, cmd
}

func (m Model) updateSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc:
		m.mode = modeCalendar
		m.searchResult = nil
		return m, nil
	case tea.KeyEnter:
		query := m.searchInput.Value()
		m.searchResult = m.diary.Search(query)
		if len(m.searchResult) > 0 {
			t, _ := time.Parse(constants.DateKeyFormat, m.searchResult[0])
			m.calendar.Selected = t
			m.loadEntry()
			m.mode = modeCalendar
			m.status = statusMsg{fmt.Sprintf("found %d matches", len(m.searchResult)), false}
		} else {
			m.status = statusMsg{"no matches found", true}
		}
		return m, nil
	}

	var cmd tea.Cmd
	m.searchInput, cmd = m.searchInput.Update(msg)
	return m, cmd
}

func (m Model) updateConfirmQuit(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y":
		m.saveIfDirty()
		return m, tea.Quit
	case "n":
		return m, tea.Quit
	case "esc", "q":
		m.mode = modeCalendar
		return m, nil
	}
	return m, nil
}

func (m Model) updateGoToDate(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc:
		m.mode = modeCalendar
		return m, nil
	case tea.KeyEnter:
		t, err := parseDate(m.dateInput.Value())
		if err != nil {
			m.status = statusMsg{"invalid date format, use YYYY-MM-DD", true}
			return m, clearStatusAfter(constants.StatusErrorDuration)
		}
		if t.Year() < constants.MinYear || t.Year() > constants.MaxYear {
			m.status = statusMsg{fmt.Sprintf("year must be between %d and %d", constants.MinYear, constants.MaxYear), true}
			return m, clearStatusAfter(constants.StatusErrorDuration)
		}
		m.saveIfDirty()
		m.calendar.Selected = t
		m.loadEntry()
		m.mode = modeCalendar
		m.status = statusMsg{fmt.Sprintf("jumped to %s", t.Format("Jan 2, 2006")), false}
		return m, clearStatusAfter(constants.StatusDuration)
	}

	var cmd tea.Cmd
	m.dateInput, cmd = m.dateInput.Update(msg)
	return m, cmd
}

func (m Model) updateConfirmClear(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y":
		m.editor.SetValue("")
		m.titleInput.SetValue("")
		m.status = statusMsg{"entry cleared", false}
		m.mode = modeEditor
		m.editor.Focus()
		return m, textarea.Blink
	case "n", "esc":
		m.mode = modeEditor
		m.editor.Focus()
		return m, textarea.Blink
	}
	return m, nil
}

// navigateTo saves any dirty state, moves the calendar, and loads the new entry.
func (m *Model) navigateTo(move func()) {
	m.saveIfDirty()
	move()
	m.loadEntry()
}

func (m *Model) loadEntry() {
	if m.diary == nil {
		return
	}
	entry := m.diary.GetEntry(m.calendar.Selected)
	if entry != nil {
		m.titleInput.SetValue(entry.Title)
		m.editor.SetValue(entry.Text)
	} else {
		m.titleInput.SetValue("")
		m.editor.SetValue("")
	}
}

func (m *Model) commitEntry() {
	if m.diary == nil {
		return
	}
	title := m.titleInput.Value()
	text := m.editor.Value()
	if title == "" && text == "" {
		return
	}

	existing := m.diary.GetEntry(m.calendar.Selected)
	if existing != nil && existing.Title == title && existing.Text == text {
		return
	}

	m.diary.SetEntry(m.calendar.Selected, title, text)
	m.calendar.SetEntryDays(m.diary.DatesWithEntries())
	m.dirty = true
}

func (m *Model) saveIfDirty() {
	if m.dirty && m.diary != nil {
		if err := m.diary.Save(); err != nil {
			m.status = statusMsg{fmt.Sprintf("save error: %v", err), true}
			return
		}
		m.dirty = false
	}
}

func (m *Model) forceSave() tea.Cmd {
	if m.diary == nil {
		return nil
	}
	if err := m.diary.Save(); err != nil {
		m.status = statusMsg{fmt.Sprintf("save error: %v", err), true}
		return clearStatusAfter(constants.StatusErrorDuration)
	}
	m.dirty = false
	m.status = statusMsg{"saved", false}
	return clearStatusAfter(constants.StatusDuration)
}

func (m *Model) exportJSON() tea.Cmd {
	home, err := os.UserHomeDir()
	if err != nil {
		m.status = statusMsg{fmt.Sprintf("export error: %v", err), true}
		return clearStatusAfter(constants.StatusErrorDuration)
	}
	path := filepath.Join(home, constants.ExportFileName)
	if err := m.diary.ExportJSON(path); err != nil {
		m.status = statusMsg{fmt.Sprintf("export error: %v", err), true}
		return clearStatusAfter(constants.StatusErrorDuration)
	}
	m.status = statusMsg{fmt.Sprintf("exported to %s", path), false}
	return clearStatusAfter(constants.StatusErrorDuration)
}

var dateFormats = []string{
	constants.DateKeyFormat,
	"2006/01/02",
	"02-01-2006",
}

func parseDate(val string) (time.Time, error) {
	for _, format := range dateFormats {
		if t, err := time.Parse(format, val); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognized date format")
}
