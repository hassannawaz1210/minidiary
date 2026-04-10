package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/hassan/mini-diary-tui/internal/constants"
	"github.com/hassan/mini-diary-tui/internal/util"
)

func (m Model) View() string {
	if m.mode == modePassword {
		return m.viewPassword()
	}
	return m.viewMain()
}

func (m Model) viewPassword() string {
	var b strings.Builder
	b.WriteString("\n")
	b.WriteString(styleTitle.Render("  " + constants.AppTitle))
	b.WriteString("\n\n")

	if m.isNew {
		b.WriteString(styleMuted.Render("  No diary found. Enter a password to create one:"))
	} else {
		b.WriteString(styleMuted.Render("  Enter your password:"))
	}
	b.WriteString("\n\n")
	b.WriteString("  " + m.passwordInput.View())
	b.WriteString("\n\n")

	if m.status.text != "" {
		if m.status.isErr {
			b.WriteString("  " + styleError.Render(m.status.text))
		} else {
			b.WriteString("  " + styleMuted.Render(m.status.text))
		}
	}

	return b.String()
}

func (m Model) sidebarWidth() int {
	base := constants.SidebarWidth
	if m.width > constants.WideTerminalBreak {
		base = constants.SidebarWidthWide
	}
	return base
}

func (m Model) viewMain() string {
	sw := m.sidebarWidth()
	contentWidth := m.width - sw - 3
	if contentWidth < constants.MinContentWidth {
		contentWidth = constants.MinContentWidth
	}

	sidebar := m.viewSidebar()
	content := m.viewContent()

	sidebarRendered := styleSidebar.Width(sw).Height(m.height - 2).Render(sidebar)
	contentRendered := styleEditor.
		Width(contentWidth).
		Height(m.height - 2).
		Render(content)

	main := lipgloss.JoinHorizontal(lipgloss.Top, sidebarRendered, contentRendered)
	statusBar := m.viewStatusBar()

	return lipgloss.JoinVertical(lipgloss.Left, main, statusBar)
}

func (m Model) viewSidebar() string {
	var b strings.Builder

	b.WriteString(styleTitle.Render(constants.AppTitle))
	b.WriteString("\n\n")
	b.WriteString(m.calendar.View())
	b.WriteString("\n\n")

	if m.diary != nil {
		entries, words := m.diary.Stats()
		b.WriteString(styleMuted.Render(fmt.Sprintf(
			"%d %s | %d %s",
			entries, pluralize(entries, "entry", "entries"),
			words, pluralize(words, "word", "words"),
		)))
	}

	return b.String()
}

func (m Model) viewContent() string {
	var b strings.Builder

	dateStr := m.calendar.Selected.Format(constants.DateDisplayFormat)
	b.WriteString(styleDate.Render(dateStr))
	b.WriteString("\n\n")

	switch m.mode {
	case modeGoToDate:
		b.WriteString("Go to date: ")
		b.WriteString(m.dateInput.View())

	case modeSearch:
		b.WriteString("Search: ")
		b.WriteString(m.searchInput.View())
		b.WriteString("\n")
		if len(m.searchResult) > 0 {
			b.WriteString(styleMuted.Render(fmt.Sprintf("\n%d results found", len(m.searchResult))))
		}

	case modeTitle:
		b.WriteString(m.titleInput.View())
		b.WriteString("\n\n")
		b.WriteString(styleMuted.Render(m.editor.Value()))

	case modeEditor:
		b.WriteString(styleMuted.Render(m.titleInput.Value()))
		b.WriteString("\n\n")
		b.WriteString(m.editor.View())

	default:
		title := m.titleInput.Value()
		text := m.editor.Value()
		if title == "" && text == "" {
			b.WriteString(styleMuted.Render("No entry for this day. Press [e] to write."))
		} else {
			if title != "" {
				b.WriteString(styleTitle.Render(title))
				b.WriteString("\n\n")
			}
			b.WriteString(text)
		}
	}

	return b.String()
}

func (m Model) viewStatusBar() string {
	var parts []string

	if m.status.text != "" {
		if m.status.isErr {
			parts = append(parts, styleError.Render(m.status.text))
		} else {
			parts = append(parts, styleMuted.Render(m.status.text))
		}
	}

	if m.mode == modeTitle || m.mode == modeEditor {
		wc := util.CountWords(m.titleInput.Value()) + util.CountWords(m.editor.Value())
		parts = append(parts, styleMuted.Render(fmt.Sprintf(
			"%d %s", wc, pluralize(wc, "word", "words"),
		)))
	}

	var help string
	switch m.mode {
	case modeCalendar:
		help = "hjkl:navigate  H/L:month  t:today  e:edit  g:goto  /:search  d:delete  x:export  s:save  q:quit"
	case modeTitle:
		help = "enter/tab:body  esc:done"
	case modeEditor:
		help = "esc:done  ctrl+s:save  ctrl+r:clear  shift+tab:title"
	case modeSearch:
		help = "enter:go  esc:cancel"
	case modeGoToDate:
		help = "enter:go  esc:cancel"
	case modeConfirmQuit:
		help = "You have unsaved changes. Save before quitting? (y)es / (n)o / (esc) cancel"
	case modeConfirmClear:
		help = "Clear this entry? (y)es / (n)o"
	}
	parts = append(parts, styleHelp.Render(help))

	if m.dirty {
		parts = append(parts, styleSearchMatch.Render("[unsaved]"))
	}

	return styleStatusBar.Render(strings.Join(parts, "  |  "))
}

func pluralize(n int, singular, plural string) string {
	if n == 1 {
		return singular
	}
	return plural
}

// DefaultFilePath returns the default diary file path.
func DefaultFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("get home dir: %w", err)
	}
	configDir := filepath.Join(home, ".config", constants.ConfigDirName)
	if err := os.MkdirAll(configDir, constants.DirPermOwnerRWX); err != nil {
		return "", fmt.Errorf("create config dir: %w", err)
	}
	return filepath.Join(configDir, constants.DiaryFileName), nil
}
