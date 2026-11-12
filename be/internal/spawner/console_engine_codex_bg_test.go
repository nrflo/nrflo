package spawner

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"be/internal/model"
)

func bgCompletedLine(turnID string) string {
	return `{"method":"item/completed","params":{"threadId":"T","turnId":"` + turnID + `","item":{"type":"commandExecution","id":"exec-1","command":"/bin/zsh -lc ./long.sh","status":"completed","exitCode":0,"aggregatedOutput":"BGDONE\n"}}}`
}

func TestBackgroundCompletion_Classifies(t *testing.T) {
	env := func(line string) rpcEnvelope {
		var e rpcEnvelope
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatal(err)
		}
		return e
	}
	cases := []struct {
		name   string
		line   string
		cur    string
		active bool
		want   bool
	}{
		{"idle", bgCompletedLine("t1"), "", false, true},
		{"later turn", bgCompletedLine("t1"), "t2", true, true},
		{"own turn", bgCompletedLine("t1"), "t1", true, false},
		{"turn id not yet known", bgCompletedLine("t1"), "", true, false},
		{"not a command", `{"method":"item/completed","params":{"turnId":"t1","item":{"type":"agentMessage","text":"x"}}}`, "", false, false},
	}
	for _, c := range cases {
		text, ok := backgroundCompletion(env(c.line), c.cur, c.active)
		if ok != c.want {
			t.Errorf("%s: ok=%v, want %v", c.name, ok, c.want)
		}
		if ok && (!strings.HasPrefix(text, "<task-notification>") || !strings.Contains(text, "BGDONE") || !strings.Contains(text, "code 0")) {
			t.Errorf("%s: text = %q", c.name, text)
		}
	}
}

// A background command completing after its turn ended starts a
// task_notification turn carrying exit code + output.
func TestCodexEngine_BackgroundCompletionWhileIdle_StartsNotificationTurn(t *testing.T) {
	sink := &testSink{}
	_, f := startTestCodexEngine(t, sink, EngineSpec{})
	paramsCh := make(chan json.RawMessage, 1)
	f.setOverride("turn/start", func(f *fakeAppServer, env rpcEnvelope) {
		paramsCh <- env.Params
		f.replyResult(*env.ID, `{"turn":{"id":"t-cb"}}`)
	})

	f.feed(bgCompletedLine("t-old"))

	var p struct {
		Input []struct {
			Text string `json:"text"`
		} `json:"input"`
	}
	if err := json.Unmarshal(mustRecvParams(t, paramsCh), &p); err != nil || len(p.Input) != 1 {
		t.Fatalf("turn/start params: %v %+v", err, p)
	}
	if !strings.Contains(p.Input[0].Text, "<task-notification>") || !strings.Contains(p.Input[0].Text, "BGDONE") {
		t.Errorf("callback text = %q", p.Input[0].Text)
	}
	if n := countCategory(sink, model.MsgCategoryTaskNotification); n != 1 {
		t.Errorf("task_notification rows = %d, want 1", n)
	}
}

func TestCodexEngine_Start_SendsBackgroundDeveloperInstructions(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	paramsCh := make(chan json.RawMessage, 1)
	f := newFakeAppServer(t)
	f.install(t)
	f.setOverride("thread/start", func(f *fakeAppServer, env rpcEnvelope) {
		paramsCh <- env.Params
		f.replyResult(*env.ID, `{"thread":{"id":"T1"}}`)
	})
	eng := newCodexEngine(&testSink{})
	if err := eng.Start(context.Background(), EngineSpec{SessionID: "s1", WorkDir: t.TempDir()}); err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(eng.Stop)
	var p struct {
		DeveloperInstructions string `json:"developerInstructions"`
	}
	_ = json.Unmarshal(mustRecvParams(t, paramsCh), &p)
	if p.DeveloperInstructions != codexBackgroundGuidance {
		t.Errorf("developerInstructions = %q", p.DeveloperInstructions)
	}
}
