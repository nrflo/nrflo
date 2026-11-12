package spawner

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"be/internal/model"
)

// codexBackgroundGuidance is the codex console thread's developerInstructions: the
// app-server never wakes the model when a backgrounded unified-exec process
// exits, and left alone the model polls write_stdin and pins the turn.
const codexBackgroundGuidance = "For a shell command likely to run longer than ~30 seconds, start it with exec_command and a short yield_time_ms (about 3000), then end your turn instead of polling it with write_stdin. nrflo sends you a <task-notification> turn with the exit code and output tail when it finishes."

const codexBgOutputTail = 2000

// backgroundCompletion returns the notification text for an item/completed
// commandExecution that outlived its turn — it arrives while idle, or during
// a later turn (params.turnId != the current turn). An item finishing inside
// its own turn was already seen by the model and yields ok=false.
func backgroundCompletion(env rpcEnvelope, curTurnID string, active bool) (string, bool) {
	if env.Method != "item/completed" {
		return "", false
	}
	var p struct {
		TurnID string        `json:"turnId"`
		Item   appServerItem `json:"item"`
	}
	if json.Unmarshal(env.Params, &p) != nil || p.Item.Type != "commandExecution" {
		return "", false
	}
	if active && (curTurnID == "" || p.TurnID == curTurnID) {
		return "", false
	}
	status, code := "completed", "unknown"
	if p.Item.ExitCode != nil {
		code = fmt.Sprint(*p.Item.ExitCode)
		if *p.Item.ExitCode != 0 {
			status = "failed"
		}
	}
	out := p.Item.AggregatedOutput
	if len(out) > codexBgOutputTail {
		out = "…" + out[len(out)-codexBgOutputTail:]
	}
	return fmt.Sprintf("<task-notification>\n<task-id>%s</task-id>\n<status>%s</status>\n<summary>Background command %q exited with code %s</summary>\n<output-tail>\n%s\n</output-tail>\n</task-notification>",
		p.Item.ID, status, p.Item.Command, code, strings.TrimRight(out, "\n")), true
}

// queueBackgroundCompletion records a finished background command; caller
// holds e.mu.
func (e *codexEngine) queueBackgroundCompletion(text string) {
	e.bgPending = append(e.bgPending, text)
}

// flushBackgroundLocked starts one notification turn carrying every queued
// completion when the engine is idle. Caller holds e.mu. The turn/start call
// runs off the run loop (its turn/started notification is drained there). A
// user turn winning the race leaves the batch re-queued for the next idle.
func (e *codexEngine) flushBackgroundLocked() {
	if e.turnActive || len(e.bgPending) == 0 {
		return
	}
	text := strings.Join(e.bgPending, "\n\n")
	e.bgPending = nil
	go func() {
		err := e.SendUserTurn(context.Background(), UserTurn{Text: text, Category: model.MsgCategoryTaskNotification})
		if err == nil {
			return
		}
		e.mu.Lock()
		if err == ErrTurnActive {
			e.bgPending = append([]string{text}, e.bgPending...)
		}
		e.mu.Unlock()
	}()
}

// trackExecLocked keeps the set of commandExecution items started but not
// completed; once a turn ends, whatever remains runs in the background.
// Caller holds e.mu.
func (e *codexEngine) trackExecLocked(env rpcEnvelope) {
	if env.Method != "item/started" && env.Method != "item/completed" {
		return
	}
	var p struct {
		Item struct {
			ID   string `json:"id"`
			Type string `json:"type"`
		} `json:"item"`
	}
	if json.Unmarshal(env.Params, &p) != nil || p.Item.Type != "commandExecution" || p.Item.ID == "" {
		return
	}
	if env.Method == "item/completed" {
		delete(e.execRunning, p.Item.ID)
		return
	}
	if e.execRunning == nil {
		e.execRunning = map[string]struct{}{}
	}
	e.execRunning[p.Item.ID] = struct{}{}
}

// BackgroundTasks counts commands still running outside a turn plus
// completions whose notification turn has not been sent yet.
func (e *codexEngine) BackgroundTasks() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.turnActive {
		return len(e.bgPending)
	}
	return len(e.execRunning) + len(e.bgPending)
}
