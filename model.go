package main

import (
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type uiMode int

const (
	modeList uiMode = iota
	modeAddMsg
	modeAddWhen
	modeConfirmDelete
	modeHelp
)

type tickMsg time.Time

const statusTTL = 3 * time.Second

type model struct {
	rs     []Reminder
	cursor int

	mode  uiMode
	input textinput.Model

	draftMsg    string // carried from modeAddMsg into modeAddWhen
	draftRepeat string

	status   string
	statusAt time.Time

	width, height int
}

func newModel() model {
	in := textinput.New()
	in.Prompt = "› "
	m := model{input: in, mode: modeList, draftRepeat: repeatNone}
	m.reload()
	return m
}

func (m *model) reload() {
	rs, _ := loadReminders()
	sortReminders(rs)
	m.rs = rs
	if m.cursor >= len(m.rs) {
		m.cursor = len(m.rs) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

func (m *model) setStatus(s string) {
	m.status = s
	m.statusAt = time.Now()
}

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m model) Init() tea.Cmd {
	return tick()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case tickMsg:
		if m.status != "" && time.Since(m.statusAt) > statusTTL {
			m.status = ""
		}
		return m, tick()
	case tea.KeyMsg:
		switch m.mode {
		case modeList:
			return m.updateList(msg)
		case modeAddMsg, modeAddWhen:
			return m.updateAdd(msg)
		case modeConfirmDelete:
			return m.updateConfirm(msg)
		case modeHelp:
			m.mode = modeList
			return m, nil
		}
	}
	return m, nil
}

func (m model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c", "esc":
		return m, tea.Quit
	case "j", "down":
		if m.cursor < len(m.rs)-1 {
			m.cursor++
		}
	case "k", "up":
		if m.cursor > 0 {
			m.cursor--
		}
	case "g", "home":
		m.cursor = 0
	case "G", "end":
		m.cursor = len(m.rs) - 1
	case "a", "n":
		m.mode = modeAddMsg
		m.draftMsg = ""
		m.draftRepeat = repeatNone
		m.input.SetValue("")
		m.input.Placeholder = "what to remind you of…"
		m.input.Focus()
	case "x", "enter", " ":
		if cur := m.current(); cur != nil {
			markDone(cur.ID)
			m.reload()
			m.setStatus("toggled done")
		}
	case "r":
		if cur := m.current(); cur != nil {
			cur.Repeat = nextRepeat(cur.Repeat)
			m.persist()
			m.setStatus("repeat: " + repeatLabel(cur.Repeat))
		}
	case "d", "delete", "backspace":
		if m.current() != nil {
			m.mode = modeConfirmDelete
		}
	case "?":
		m.mode = modeHelp
	}
	return m, nil
}

func (m model) updateAdd(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = modeList
		m.input.Blur()
		return m, nil
	case "enter":
		val := m.input.Value()
		if m.mode == modeAddMsg {
			if val == "" {
				m.setStatus("message can't be empty")
				return m, nil
			}
			m.draftMsg = val
			m.mode = modeAddWhen
			m.input.SetValue("")
			m.input.Placeholder = "when? (in 1h · tomorrow 9am · fri 18:00)"
			return m, nil
		}
		// modeAddWhen
		due, err := parseWhen(val, time.Now())
		if err != nil {
			m.setStatus("can't parse time: " + val)
			return m, nil
		}
		addReminder(Reminder{Message: m.draftMsg, Due: due, CreatedAt: time.Now()})
		m.mode = modeList
		m.input.Blur()
		m.reload()
		m.setStatus("added")
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m model) updateConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "d", "enter":
		if cur := m.current(); cur != nil {
			removeReminder(cur.ID)
			m.reload()
			m.setStatus("deleted")
		}
	}
	m.mode = modeList
	return m, nil
}

func (m *model) current() *Reminder {
	if m.cursor < 0 || m.cursor >= len(m.rs) {
		return nil
	}
	return &m.rs[m.cursor]
}

// persist writes the in-memory slice back (used after editing repeat in place).
func (m *model) persist() {
	saveReminders(m.rs)
	m.reload()
}

func repeatLabel(r string) string {
	if r == repeatNone {
		return "once"
	}
	return r
}
