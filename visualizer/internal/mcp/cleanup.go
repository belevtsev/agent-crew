package mcp

import (
	"sync"

	"github.com/belevtsev/agent-crew/visualizer/internal/office"
)

// cleanupCheck keeps the last answer about the hourly job for a connection.
type cleanupCheck struct {
	mu      sync.Mutex
	running bool
	changes int
	result  office.CleanupCheck
}

// checkCleanup asks in the background, because the user manager can be slow.
func (c *connection) checkCleanup() {
	check := &c.cleanup
	check.mu.Lock()
	defer check.mu.Unlock()
	if check.running {
		return
	}
	check.running = true
	changes := check.changes
	go func() {
		result := c.options.Office.CheckCleanup(c.ctx)
		check.mu.Lock()
		defer check.mu.Unlock()
		check.running = false
		// No answer does not disprove an earlier failure.
		if changes == check.changes && result != office.CheckUnknown {
			check.result = result
		}
	}()
}

func (c *cleanupCheck) last() office.CleanupCheck {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.result == "" {
		return office.CheckUnknown
	}
	return c.result
}

// reset forgets the answer after the switch changed.
func (c *cleanupCheck) reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.changes++
	c.result = ""
}
