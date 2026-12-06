package shutdown

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestBlockedUIStillCleansBeforeTerminating(t *testing.T) {
	blocked := make(chan struct{})
	defer close(blocked)
	var cleaned atomic.Bool
	exited := make(chan int, 1)
	c := New(func() { <-blocked }, func() { cleaned.Store(true) }, func(code int) {
		if !cleaned.Load() {
			t.Error("exit before cleanup")
		}
		exited <- code
	}, 20*time.Millisecond)
	c.Request()
	c.Request()
	select {
	case code := <-exited:
		if code != 0 {
			t.Fatal(code)
		}
	case <-time.After(time.Second):
		t.Fatal("zombie process was not terminated")
	}
}

func TestNormalExitDoesNotForceTerminateAndCleansOnce(t *testing.T) {
	var cleanups atomic.Int32
	c := New(func() {}, func() { cleanups.Add(1) }, func(int) { t.Error("normal exit forced") }, time.Hour)
	c.Request()
	c.Complete()
	c.Complete()
	if cleanups.Load() != 1 {
		t.Fatal(cleanups.Load())
	}
}
