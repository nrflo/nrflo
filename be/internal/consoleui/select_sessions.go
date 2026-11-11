package consoleui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/list"

	"be/internal/types"
)

const lastSessionsTitle = "Last sessions"

// lastSessionsItem groups the project's recent chats (live first-class,
// closed ones revive on resume) under one root branch; nil when none.
func lastSessionsItem(sessions []types.ConsoleSessionOption, now time.Time) []list.Item {
	if len(sessions) == 0 {
		return nil
	}
	rows := make([]list.Item, 0, len(sessions))
	live := 0
	for _, s := range sessions {
		if s.Live {
			live++
		}
		rows = append(rows, sessionRow(s, now))
	}
	detail := fmt.Sprintf("%d recent", len(sessions))
	if live > 0 {
		detail += fmt.Sprintf(" · %d live", live)
	}
	return []list.Item{selectionItem{title: lastSessionsTitle, detail: detail, children: rows, crumb: lastSessionsTitle}}
}

// sessionRow renders one chat: live marker, short id, engine/model, then
// project, start branch, active span, last-active age, context, profile.
func sessionRow(s types.ConsoleSessionOption, now time.Time) selectionItem {
	marker := "○"
	if s.Live {
		marker = "●"
	}
	model := s.Model
	if model == "" {
		model = "default"
	}
	if s.Effort != "" {
		model += " · " + s.Effort
	}
	parts := []string{}
	if s.ProjectID != "" {
		parts = append(parts, s.ProjectID)
	}
	if s.Branch != "" {
		parts = append(parts, "⎇ "+s.Branch)
	}
	start, startErr := time.Parse(time.RFC3339Nano, s.StartedAt)
	last := start
	if t, err := time.Parse(time.RFC3339Nano, s.LastActivityAt); err == nil {
		last = t
	}
	if startErr == nil {
		parts = append(parts, compactDuration(last.Sub(start)), relativeAge(now.Sub(last)))
	}
	if s.ContextLeft != nil {
		parts = append(parts, fmt.Sprintf("context %d%%", *s.ContextLeft))
	}
	if s.Profile != "" {
		parts = append(parts, s.Profile)
	}
	if !s.Live {
		parts = append(parts, "closed · resume revives")
	}
	session := s
	return selectionItem{
		selection: Selection{ResumeID: s.SessionID},
		title:     fmt.Sprintf("%s %s  %s / %s", marker, shortSessionID(s.SessionID), s.Engine, model),
		detail:    strings.Join(parts, " · "),
		session:   &session,
	}
}

// relativeAge renders how long ago: "just now", "5m ago", "3h ago", "4d ago".
func relativeAge(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
}

// markSessionClosed swaps sid's row for its closed rendering in items and
// recursively in branch children; returns whether a row matched.
func markSessionClosed(items []list.Item, sid string, now time.Time) bool {
	found := false
	for i, it := range items {
		row, ok := it.(selectionItem)
		if !ok {
			continue
		}
		if row.session != nil && row.session.SessionID == sid {
			closed := *row.session
			closed.Live = false
			items[i] = sessionRow(closed, now)
			found = true
			continue
		}
		if len(row.children) > 0 && markSessionClosed(row.children, sid, now) {
			found = true
		}
	}
	return found
}
