package collect

import "sync"

// failures remembers the failure last logged for each source, so a source that
// stays down is logged when it starts failing, when the reason changes, and
// when it recovers, not on every refresh. Without this, one host that is gone
// writes the same warning every 30 seconds, 2,880 lines a day.
type failures struct {
	mu   sync.Mutex
	last map[string]string
}

// logFailure logs err for key unless the failure last logged for key has the
// same reason. Reasons are compared in describe's short form, because a raw
// error carries ports and addresses that change on every attempt.
func (c *Collector) logFailure(key, msg string, err error, args ...any) {
	reason := describe(err)
	c.failures.mu.Lock()
	if c.failures.last == nil {
		c.failures.last = map[string]string{}
	}
	prev, seen := c.failures.last[key]
	c.failures.last[key] = reason
	c.failures.mu.Unlock()
	if seen && prev == reason {
		return
	}
	c.log.Warn(msg, append(args, "error", err)...)
}

// logRecovery logs msg and args when key works again, if a failure was logged
// for it. The key itself is not logged: for a link it holds the URL.
func (c *Collector) logRecovery(key, msg string, args ...any) {
	c.failures.mu.Lock()
	_, seen := c.failures.last[key]
	delete(c.failures.last, key)
	c.failures.mu.Unlock()
	if seen {
		c.log.Info(msg, args...)
	}
}
