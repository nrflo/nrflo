package consoleui

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

// quitConfirmWindow is how long an idle Ctrl+C stays armed for the second press.
const quitConfirmWindow = 2 * time.Second

const quitConfirmNotice = "press Ctrl+C again to exit"

type quitDisarmMsg struct{ gen int }

// handleQuitKey arms on the first idle Ctrl+C and quits on a second press
// within quitConfirmWindow; the arm expires via a tick, never a sleep.
func (m *model) handleQuitKey() tea.Cmd {
	if m.quitArmed {
		return tea.Quit
	}
	m.quitArmed = true
	m.quitGen++
	m.notice = quitConfirmNotice
	gen := m.quitGen
	return tea.Tick(quitConfirmWindow, func(time.Time) tea.Msg { return quitDisarmMsg{gen: gen} })
}

func (m *model) applyQuitDisarm(msg quitDisarmMsg) {
	if msg.gen != m.quitGen || !m.quitArmed {
		return
	}
	m.quitArmed = false
	if m.notice == quitConfirmNotice {
		m.notice = ""
	}
}
