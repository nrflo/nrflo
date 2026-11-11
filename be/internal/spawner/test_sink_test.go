package spawner

import (
	"strings"
	"sync"
)

// testSink records Sink method invocations for assertions. Shared fixture
// used by codex JSONL tail tests and any future sink-driven adapter tests.
type testSink struct {
	mu             sync.Mutex
	recordedMsgs   []recordedMsg
	bumpCount      int
	turnCompletes  int
	contextUpdates []int
	errors         []string
	lastMessages   []string
	endedIDs       []string
}

type recordedMsg struct {
	content  string
	category string
	payload  string
	ended    bool
}

func (s *testSink) RecordHookMessage(sessionID, content, category, payload string) (string, string, string, error) {
	s.mu.Lock()
	s.recordedMsgs = append(s.recordedMsgs, recordedMsg{content: content, category: category, payload: payload})
	s.mu.Unlock()
	return "proj", "t1", "feature", nil
}

func (s *testSink) UpdateContextLeft(sessionID string, pct int) (string, string, string, error) {
	s.mu.Lock()
	s.contextUpdates = append(s.contextUpdates, pct)
	s.mu.Unlock()
	return "proj", "t1", "feature", nil
}

func (s *testSink) BumpLastMessage(sessionID string) {
	s.mu.Lock()
	s.bumpCount++
	s.mu.Unlock()
}

func (s *testSink) SetLastMessage(sessionID, content string) {
	s.mu.Lock()
	s.lastMessages = append(s.lastMessages, content)
	s.mu.Unlock()
}

func (s *testSink) OnTurnComplete(sessionID string) {
	s.mu.Lock()
	s.turnCompletes++
	s.mu.Unlock()
}

// MarkToolEnded matches an earlier recorded invoke row by tool_use_id
// (first unclosed wins), mirroring AgentMessageRepo.SetToolEnded.
func (s *testSink) MarkToolEnded(sessionID, toolUseID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.recordedMsgs {
		m := &s.recordedMsgs[i]
		if !m.ended && toolUseID != "" && strings.Contains(m.payload, `"tool_use_id":"`+toolUseID+`"`) {
			m.ended = true
			s.endedIDs = append(s.endedIDs, toolUseID)
			return true
		}
	}
	return false
}

func (s *testSink) BroadcastMessagesUpdated(projectID, ticketID, workflow, sessionID string) {
}

func (s *testSink) RecordError(projectID, errType, sessionID, msg string) {
	s.mu.Lock()
	s.errors = append(s.errors, msg)
	s.mu.Unlock()
}
