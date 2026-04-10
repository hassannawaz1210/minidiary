package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/hassan/mini-diary-tui/internal/constants"
)

// Calendar manages date selection and tracks which dates have entries.
type Calendar struct {
	Selected  time.Time
	entryDays map[string]bool
}

func NewCalendar() Calendar {
	return Calendar{
		Selected:  time.Now(),
		entryDays: make(map[string]bool),
	}
}

func (c *Calendar) SetEntryDays(dates []string) {
	c.entryDays = make(map[string]bool, len(dates))
	for _, d := range dates {
		c.entryDays[d] = true
	}
}

func (c *Calendar) NextDay()   { c.Selected = c.Selected.AddDate(0, 0, 1) }
func (c *Calendar) PrevDay()   { c.Selected = c.Selected.AddDate(0, 0, -1) }
func (c *Calendar) NextWeek()  { c.Selected = c.Selected.AddDate(0, 0, 7) }
func (c *Calendar) PrevWeek()  { c.Selected = c.Selected.AddDate(0, 0, -7) }
func (c *Calendar) NextMonth() { c.Selected = c.Selected.AddDate(0, 1, 0) }
func (c *Calendar) PrevMonth() { c.Selected = c.Selected.AddDate(0, -1, 0) }
func (c *Calendar) GoToToday() { c.Selected = time.Now() }

func (c *Calendar) View() string {
	var b strings.Builder

	year, month, _ := c.Selected.Date()
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)

	header := fmt.Sprintf("%s %d", month.String(), year)
	b.WriteString(styleDate.Render(header))
	b.WriteString("\n\n")

	days := []string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"}
	for _, d := range days {
		b.WriteString(styleMuted.Width(5).Align(lipgloss.Center).Render(d))
	}
	b.WriteString("\n")

	first := time.Date(year, month, 1, 0, 0, 0, 0, time.Local)
	weekday := int(first.Weekday())
	if weekday == 0 {
		weekday = 6
	} else {
		weekday--
	}

	for i := 0; i < weekday; i++ {
		b.WriteString(styleCalDay.Render(" "))
	}

	daysInMonth := time.Date(year, month+1, 0, 0, 0, 0, 0, time.Local).Day()
	sel := time.Date(c.Selected.Year(), c.Selected.Month(), c.Selected.Day(), 0, 0, 0, 0, time.Local)

	for day := 1; day <= daysInMonth; day++ {
		date := time.Date(year, month, day, 0, 0, 0, 0, time.Local)
		label := fmt.Sprintf("%2d", day)
		b.WriteString(c.dayStyle(date, sel, today).Render(label))

		if (weekday+day)%7 == 0 {
			b.WriteString("\n")
		}
	}

	return b.String()
}

func (c *Calendar) dayStyle(date, selected, today time.Time) lipgloss.Style {
	switch {
	case date.Equal(selected):
		return styleCalSelected
	case date.Equal(today):
		return styleCalToday
	case c.entryDays[date.Format(constants.DateKeyFormat)]:
		return styleCalHasEntry
	default:
		return styleCalDay
	}
}
