package ontology

import (
	"sync"
	"time"
)

// debouncer coalesces rapid triggers into a single function call after
// the specified interval of inactivity. Mirrors the pattern in
// internal/config/watcher.go.
type debouncer struct {
	mu       sync.Mutex
	interval time.Duration
	timer    *time.Timer
	fn       func()
}

// newDebouncer creates a debouncer that calls fn after interval of inactivity.
func newDebouncer(interval time.Duration, fn func()) *debouncer {
	return &debouncer{
		interval: interval,
		fn:       fn,
	}
}

// trigger resets the debounce timer. If no further triggers arrive within
// the interval, fn is called.
func (d *debouncer) trigger() {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.timer != nil {
		d.timer.Stop()
	}
	d.timer = time.AfterFunc(d.interval, d.fn)
}
