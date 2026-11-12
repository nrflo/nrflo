package spawner

import (
	"encoding/json"
	"regexp"
)

// Claude CLI transcript markers for background Bash tasks (verified against
// 2.1.322): start via run_in_background or auto-background, end via the
// <task-notification> callback or a TaskStop result (which sends no
// notification).
var (
	claudeBgStartRe  = regexp.MustCompile(`(?:running in background with ID|moved to the background \(ID): ([A-Za-z0-9_-]+)`)
	claudeBgNotifyRe = regexp.MustCompile(`<task-id>([^<\s]+)</task-id>`)
	claudeBgStopRe   = regexp.MustCompile(`Successfully stopped task: ([A-Za-z0-9_-]+)`)
)

// trackBackgroundUserLine updates the outstanding background-task set from
// one transcript "user" row (tool results or a task-notification prompt).
func (e *claudeEngine) trackBackgroundUserLine(content json.RawMessage) {
	var texts []string
	var s string
	if json.Unmarshal(content, &s) == nil {
		texts = append(texts, s)
	} else {
		var blocks []struct {
			Type    string          `json:"type"`
			Content json.RawMessage `json:"content"`
		}
		if json.Unmarshal(content, &blocks) != nil {
			return
		}
		for _, b := range blocks {
			if b.Type != "tool_result" {
				continue
			}
			var t string
			if json.Unmarshal(b.Content, &t) == nil {
				texts = append(texts, t)
			}
		}
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, t := range texts {
		for _, m := range claudeBgStartRe.FindAllStringSubmatch(t, -1) {
			if e.bgTasks == nil {
				e.bgTasks = map[string]struct{}{}
			}
			e.bgTasks[m[1]] = struct{}{}
		}
		for _, re := range []*regexp.Regexp{claudeBgNotifyRe, claudeBgStopRe} {
			for _, m := range re.FindAllStringSubmatch(t, -1) {
				delete(e.bgTasks, m[1])
			}
		}
	}
}

// BackgroundTasks counts background Bash tasks seen starting in the
// transcript that have not yet notified or been stopped.
func (e *claudeEngine) BackgroundTasks() int {
	e.flushTranscript()
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.bgTasks)
}
