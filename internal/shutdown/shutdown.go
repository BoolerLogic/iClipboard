// Package shutdown coordinates UI exit with service cleanup and a bounded fallback.
package shutdown

import (
	"sync"
	"time"
)

type Coordinator struct {
	requestOnce sync.Once
	stopOnce    sync.Once
	cleanupOnce sync.Once
	stopped     chan struct{}
	quitUI      func()
	cleanup     func()
	terminate   func(int)
	timeout     time.Duration
}

func New(quitUI, cleanup func(), terminate func(int), timeout time.Duration) *Coordinator {
	return &Coordinator{stopped: make(chan struct{}), quitUI: quitUI, cleanup: cleanup, terminate: terminate, timeout: timeout}
}

// Request returns immediately so neither a button nor a tray callback can block
// its event loop. If the graphics backend stalls, cleanup precedes self-exit.
func (c *Coordinator) Request() {
	c.requestOnce.Do(func() {
		go c.quitUI()
		go func() {
			timer := time.NewTimer(c.timeout)
			defer timer.Stop()
			select {
			case <-c.stopped:
				return
			case <-timer.C:
				c.Complete()
				c.terminate(0)
			}
		}()
	})
}

// Complete is called after the app's Run loop returns, including ordinary OS exit.
func (c *Coordinator) Complete() {
	c.stopOnce.Do(func() { close(c.stopped) })
	c.cleanupOnce.Do(c.cleanup)
}
