// Package notifications queues metadata-only desktop notifications independently of HTTP handlers.
package notifications

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

type Event struct {
	Action   string
	Kind     string
	Method   string
	Path     string
	Status   int
	FileName string
}

type Sender interface {
	Send(context.Context, string, string) error
}
type Message func(Event, int) (string, string)

type Dispatcher struct {
	queue   chan Event
	dropped atomic.Int64
	ctx     context.Context
	cancel  context.CancelFunc
	once    sync.Once
	sender  Sender
	message Message
	result  func(Event, error)
}

func New(sender Sender, message Message, result func(Event, error)) *Dispatcher {
	ctx, cancel := context.WithCancel(context.Background())
	d := &Dispatcher{queue: make(chan Event, 32), ctx: ctx, cancel: cancel, sender: sender, message: message, result: result}
	go d.run()
	return d
}

// Publish never delays a transfer while the OS handles a notification.
func (d *Dispatcher) Publish(event Event) {
	if d.ctx.Err() != nil {
		return
	}
	select {
	case d.queue <- event:
	default:
		d.dropped.Add(1)
	}
}
func (d *Dispatcher) Close() { d.once.Do(d.cancel) }

func (d *Dispatcher) run() {
	for {
		var last Event
		select {
		case <-d.ctx.Done():
			return
		case last = <-d.queue:
		}
		count := 1
		timer := time.NewTimer(300 * time.Millisecond)
	collecting:
		for {
			select {
			case <-d.ctx.Done():
				timer.Stop()
				return
			case event := <-d.queue:
				last = event
				count++
			case <-timer.C:
				break collecting
			}
		}
		count += int(d.dropped.Swap(0))
		title, body := d.message(last, count)
		ctx, cancel := context.WithTimeout(d.ctx, 8*time.Second)
		err := d.sender.Send(ctx, title, body)
		cancel()
		if d.result != nil && d.ctx.Err() == nil {
			d.result(last, err)
		}
		// Limit popup frequency; subsequent events are grouped, never transferred to OS unboundedly.
		timer = time.NewTimer(700 * time.Millisecond)
		select {
		case <-d.ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
