package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
			Padding(0, 1).
			Background(lipgloss.Color("63")).
			Foreground(lipgloss.Color("231")).
			Bold(true)
	selStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("231")).
			Background(lipgloss.Color("236")).
			Bold(true)
	dimStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	doneStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Strikethrough(true)
	overdueStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("203")).Bold(true)
	repeatStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	whenStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("78"))
	statusStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("78")).Bold(true)
	overlayStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("63")).Padding(1, 2)
	footerStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
)

func (m model) View() string {
	switch m.mode {
	case modeAddMsg:
		return m.overlay("New reminder — message", m.input.View(), "enter next · esc cancel")
	case modeAddWhen:
		return m.overlay("New reminder — when", m.input.View(), "“"+m.draftMsg+"”\nenter create · esc cancel")
	case modeConfirmDelete:
		msg := ""
		if cur := m.current(); cur != nil {
			msg = cur.Message
		}
		return m.overlay("Delete reminder", "“"+msg+"” — delete?", "y delete · any other key cancel")
	case modeSnooze:
		cur := m.curMsg()
		return m.overlay("Snooze", m.input.View(), "“"+cur+"”\nenter snooze · esc cancel")
	case modeEditMsg:
		return m.overlay("Edit message", m.input.View(), "enter save · esc cancel")
	case modeHelp:
		return m.helpView()
	}
	return m.listView()
}

func (m model) listView() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(" remind ") + "\n\n")

	if len(m.rs) == 0 {
		b.WriteString(dimStyle.Render("  no reminders — press a to add") + "\n")
	}

	now := time.Now()
	for i, r := range m.rs {
		cursor := "  "
		if i == m.cursor {
			cursor = "▌ "
		}
		box := "[ ]"
		switch {
		case r.Done:
			box = "[x]"
		case r.Disabled:
			box = "[~]"
		}
		when := humanWhen(r.Due, now)
		rep := ""
		if r.Repeat != "" {
			rep = repeatStyle.Render(" ↻" + r.Repeat)
		}
		var line string
		switch {
		case r.Done:
			line = fmt.Sprintf("%s %s", box, doneStyle.Render(when+"  "+r.Message))
		case r.Disabled:
			line = fmt.Sprintf("%s %s%s", box, dimStyle.Render(fmt.Sprintf("%-20s %s", "paused", r.Message)), rep)
		default:
			whenR := whenStyle.Render(fmt.Sprintf("%-20s", when))
			if r.Due.Before(now) {
				whenR = overdueStyle.Render(fmt.Sprintf("%-20s", when))
			}
			line = fmt.Sprintf("%s %s %s%s", box, whenR, r.Message, rep)
		}
		if i == m.cursor {
			line = selStyle.Render(line)
		}
		b.WriteString(cursor + line + "\n")
	}

	b.WriteString("\n")
	if m.status != "" {
		b.WriteString(statusStyle.Render("  "+m.status) + "\n")
	}
	b.WriteString(footerStyle.Render("  a add · x done · s snooze · e edit · p pause · r repeat · d del · ? help · q quit"))
	return b.String()
}

// curMsg is the message of the selected reminder, or "" if none.
func (m model) curMsg() string {
	if cur := m.current(); cur != nil {
		return cur.Message
	}
	return ""
}

func (m model) helpView() string {
	body := strings.Join([]string{
		"j/k ↑/↓   move",
		"a / n     add reminder",
		"x / enter toggle done",
		"s         snooze (10m · 1h · 2d)",
		"e         edit message",
		"p         pause / resume (kept, never fires)",
		"r         cycle repeat (none→daily→weekdays→weekly→every 2w→monthly→yearly)",
		"d         delete",
		"g / G     top / bottom",
		"q / esc   quit",
		"",
		"when: in 1h · tomorrow 9am · fri 18:00 · 2026-06-10 14:30",
	}, "\n")
	return m.overlay("remind — help", body, "any key to close")
}

func (m model) overlay(title, body, footer string) string {
	content := titleStyle.Render(" "+title+" ") + "\n\n" + body + "\n\n" + footerStyle.Render(footer)
	box := overlayStyle.Render(content)
	if m.width == 0 || m.height == 0 {
		return box
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}
