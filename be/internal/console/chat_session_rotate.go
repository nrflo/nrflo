package console

import "be/internal/spawner"

// retireEngine marks e as being swapped out, so the pump draining e skips
// session teardown when e's event channel closes.
func (c *chatSession) retireEngine(e spawner.ConsoleEngine) {
	c.mu.Lock()
	c.retired = e
	c.mu.Unlock()
}

// engineRetired reports whether a pump draining e must not tear the session
// down: e was retired by a rotation or is no longer the session's engine.
func (c *chatSession) engineRetired(e spawner.ConsoleEngine) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return e == c.retired || e != c.engine
}
