package consoleui

import (
	"context"
	"net/http"
	"time"

	tea "charm.land/bubbletea/v2"
)

// rotateDirectiveName is the built-in "/rotate" command: restart the chat's
// engine from its conversation digest to free context on demand.
const rotateDirectiveName = "rotate"

var rotateDirective = suggestionItem{
	Name:        rotateDirectiveName,
	Description: "Restart the engine from the conversation digest (frees context)",
}

// RotateResult mirrors the POST .../rotate response body.
type RotateResult struct {
	TokensBefore int `json:"tokens_before"`
	TokensAfter  int `json:"tokens_after"`
}

type rotateResultMsg struct {
	result RotateResult
	err    error
}

// Rotate asks the server to rotate this chat's engine now.
func (c *Client) Rotate(ctx context.Context) (RotateResult, error) {
	var res RotateResult
	err := c.do(ctx, http.MethodPost, c.chatPath("rotate"), nil, &res)
	return res, err
}

// startRotate clears the composer and dispatches the rotation; the
// scrollback line arrives with the console.context_rotated push (shared
// with automatic rotations), the context % with agent.context_updated.
func (m *model) startRotate() tea.Cmd {
	m.input.Reset()
	m.skillIndex = 0
	m.skillsDismissed = false
	m.history = m.history.record("/" + rotateDirectiveName)
	m.lastErr = ""
	m.notice = "rotating… (folding digest, restarting engine)"
	return func() tea.Msg {
		res, err := m.client.Rotate(m.ctx)
		return rotateResultMsg{result: res, err: err}
	}
}

func (m *model) applyRotateResult(msg rotateResultMsg) {
	m.notice = ""
	if msg.err != nil {
		m.lastErr = "rotate: " + msg.err.Error()
	}
}

// rotatedSummary is the muted scrollback line marking a rotation.
func rotatedSummary(before, after int, now time.Time) string {
	return "↻ context rotated · " + compactCount(int64(before)) + " → " + compactCount(int64(after)) +
		" tokens · " + now.Local().Format("15:04")
}
