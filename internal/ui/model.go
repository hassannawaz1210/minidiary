// Package ui implements the terminal user interface using Bubbletea.
package ui

import (
	"os"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/hassan/mini-diary-tui/internal/diary"
)

type mode int

const (
	modePassword mode = iota
	modeCalendar
	modeTitle
	modeEditor
	modeSearch
	modeConfirmQuit
	modeConfirmClear
	modeGoToDate
)

type statusMsg struct {
	text  string
	isErr bool
}

type Model struct {
	mode          mode
	diary         *diary.Diary
	calendar      Calendar
	titleInput    textinput.Model
	editor        textarea.Model
	searchInput   textinput.Model
	searchResult  []string
	passwordInput textinput.Model
	dateInput     textinput.Model
	filePath      string
	status        statusMsg
	width         int
	height        int
	dirty         bool
	isNew         bool
}

func NewModel(filePath string) Model {
	pw := textinput.New()
	pw.Placeholder = "Enter password..."
	pw.EchoMode = textinput.EchoPassword
	pw.EchoCharacter = '*'
	pw.Focus()

	ti := textinput.New()
	ti.Placeholder = "Title"
	ti.CharLimit = 200

	ed := textarea.New()
	ed.Placeholder = "Write your thoughts..."
	ed.ShowLineNumbers = false

	si := textinput.New()
	si.Placeholder = "Search entries..."

	di := textinput.New()
	di.Placeholder = "YYYY-MM-DD"
	di.CharLimit = 10

	_, err := os.Stat(filePath)
	isNew := os.IsNotExist(err)

	return Model{
		mode:          modePassword,
		calendar:      NewCalendar(),
		titleInput:    ti,
		editor:        ed,
		searchInput:   si,
		dateInput:     di,
		passwordInput: pw,
		filePath:      filePath,
		isNew:         isNew,
	}
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}
