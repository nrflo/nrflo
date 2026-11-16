package console

import (
	"context"
	"sync"
	"testing"
	"time"
)

// fakeRefineryLifecycle records Start/Stop/Flush calls so tests can assert
// ChatService's wiring without a real refinery.Manager.
type fakeRefineryLifecycle struct {
	mu      sync.Mutex
	started []string // sessionID
	stopped []string // sessionID
	flushed []string // sessionID
	touched []string // sessionID

	// onFlush, when set, is invoked outside the lock on every Flush call so a
	// test can simulate "the flush folded a digest" (e.g. upserting into
	// refinery_digests) without a real sidecar.
	onFlush func(sessionID string)
	// onFold mirrors onFlush for ForceConsoleFold.
	onFold func(sessionID string)
	folded []string // sessionID
	stopCh chan struct{}
}

func (f *fakeRefineryLifecycle) stopSignal() chan struct{} {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.stopCh == nil {
		f.stopCh = make(chan struct{}, 8)
	}
	return f.stopCh
}

// waitForStop blocks until the close path's background Stop has fired.
func (f *fakeRefineryLifecycle) waitForStop(t *testing.T) {
	t.Helper()
	select {
	case <-f.stopSignal():
	case <-time.After(2 * time.Second):
		t.Fatal("refinery Stop never fired")
	}
}

func (f *fakeRefineryLifecycle) Start(sessionID, projectID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.started = append(f.started, sessionID)
}

func (f *fakeRefineryLifecycle) Stop(sessionID string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stopped = append(f.stopped, sessionID)
	if f.stopCh == nil {
		f.stopCh = make(chan struct{}, 8)
	}
	f.stopCh <- struct{}{}
	for _, sid := range f.started {
		if sid == sessionID {
			return true
		}
	}
	return false
}

func (f *fakeRefineryLifecycle) Flush(ctx context.Context, sessionID string) {
	f.mu.Lock()
	f.flushed = append(f.flushed, sessionID)
	f.mu.Unlock()
	if f.onFlush != nil {
		f.onFlush(sessionID)
	}
}

func (f *fakeRefineryLifecycle) ForceConsoleFold(ctx context.Context, sessionID, projectID string) {
	f.mu.Lock()
	f.folded = append(f.folded, sessionID)
	f.mu.Unlock()
	if f.onFold != nil {
		f.onFold(sessionID)
	}
}

func (f *fakeRefineryLifecycle) Touch(sessionID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.touched = append(f.touched, sessionID)
}

func (f *fakeRefineryLifecycle) touchCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.touched)
}

func (f *fakeRefineryLifecycle) startCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.started)
}

func (f *fakeRefineryLifecycle) stopCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.stopped)
}

func (f *fakeRefineryLifecycle) flushCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.flushed)
}

// newChatTestServiceWithRefinery mirrors newChatTestService but wires a
// caller-supplied RefineryLifecycle (nil-able) into ChatDeps, so lifecycle
