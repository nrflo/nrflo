package ws

import (
	"encoding/json"
	"testing"
	"time"

	"be/internal/clock"
)

func startHub(t *testing.T) *Hub {
	t.Helper()
	hub := NewHub(clock.Real())
	go hub.Run()
	t.Cleanup(hub.Stop)
	return hub
}

func recvMsg(t *testing.T, ch chan []byte) []byte {
	t.Helper()
	select {
	case m, ok := <-ch:
		if !ok {
			t.Fatal("channel closed, expected message")
		}
		return m
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for message")
	}
	return nil
}

func TestSubscribeQueuesOnlyAck(t *testing.T) {
	hub := startHub(t)
	client, ch := NewTestClient(hub, "c1")
	hub.Register(client)

	hub.Subscribe(client, "proj-1", "t-1")
	client.sendAck("subscribed", "proj-1", "t-1")

	var ack map[string]string
	if err := json.Unmarshal(recvMsg(t, ch), &ack); err != nil {
		t.Fatalf("unmarshal ack: %v", err)
	}
	if ack["type"] != "ack" || ack["action"] != "subscribed" {
		t.Errorf("ack = %v, want type=ack action=subscribed", ack)
	}
	select {
	case m := <-ch:
		t.Errorf("unexpected extra message after ack: %s", m)
	default:
	}
}

func TestBroadcastJSONHasNoProtocolKeys(t *testing.T) {
	hub := startHub(t)
	client, ch := NewTestClient(hub, "c1")
	hub.Register(client)
	hub.Subscribe(client, "proj-1", "t-1")

	hub.Broadcast(NewEvent(EventMessagesUpdated, "proj-1", "t-1", "wf", map[string]interface{}{"k": "v"}))

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(recvMsg(t, ch), &raw); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	for _, k := range []string{"sequence", "protocol_version", "entity"} {
		if _, ok := raw[k]; ok {
			t.Errorf("broadcast JSON contains removed key %q", k)
		}
	}
	if _, ok := raw["type"]; !ok {
		t.Error("broadcast JSON missing type")
	}
}

func TestBroadcastCaseInsensitiveRouting(t *testing.T) {
	hub := startHub(t)
	tests := []struct {
		name       string
		subP, subT string
		evP, evT   string
	}{
		{"upper subscription", "PROJ-1", "TICKET-1", "proj-1", "ticket-1"},
		{"upper event", "proj-1", "ticket-1", "PROJ-1", "Ticket-1"},
		{"project-wide mixed", "Proj-1", "", "pROJ-1", "t-9"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, ch := NewTestClient(hub, tc.name)
			hub.Register(client)
			hub.Subscribe(client, tc.subP, tc.subT)
			hub.Broadcast(NewEvent(EventMessagesUpdated, tc.evP, tc.evT, "wf", nil))
			recvMsg(t, ch)
		})
	}
}

func TestBroadcastOverflowClosesOnlySlowClient(t *testing.T) {
	hub := startHub(t)
	slow, slowCh := NewTestClient(hub, "slow")
	fast, fastCh := NewTestClient(hub, "fast")
	hub.Register(slow)
	hub.Register(fast)
	hub.Subscribe(slow, "proj-1", "t-1")
	hub.Subscribe(fast, "proj-1", "t-1")

	for i := 0; i < cap(slowCh); i++ {
		slowCh <- []byte("filler")
	}

	hub.Broadcast(NewEvent(EventMessagesUpdated, "proj-1", "t-1", "wf", nil))

	// fast receives the event, proving the broadcast was processed.
	recvMsg(t, fastCh)

	closed := false
	deadline := time.After(2 * time.Second)
	for !closed {
		select {
		case _, ok := <-slowCh:
			if !ok {
				closed = true
			}
		case <-deadline:
			t.Fatal("slow client's channel was not closed after overflow")
		}
	}

	hub.Broadcast(NewEvent(EventMessagesUpdated, "proj-1", "t-1", "wf", nil))
	recvMsg(t, fastCh)
}
