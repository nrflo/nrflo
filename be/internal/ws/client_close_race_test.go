package ws

import (
	"testing"

	"be/internal/clock"
)

// TestClient_TrySendAfterClose verifies the close-safe send primitive: once a
// client is closed, trySend drops the message (returns false) instead of
// panicking on a closed channel, and closeSend is idempotent.
func TestClient_TrySendAfterClose(t *testing.T) {
	hub := NewHub(clock.Real())
	c, _ := NewTestClient(hub, "t1")

	if !c.trySend([]byte("before")) {
		t.Fatal("trySend before close = false, want true")
	}
	c.closeSend()
	if c.trySend([]byte("after")) {
		t.Error("trySend after close = true, want false (must drop, not panic)")
	}
	c.closeSend() // idempotent — must not double-close panic
	if c.trySend([]byte("after2")) {
		t.Error("trySend after double close = true, want false")
	}
}
