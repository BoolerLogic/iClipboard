package notifications

import (
	"context"
	"testing"
	"time"
)

type testSender struct{ sent chan string }

func (s testSender) Send(_ context.Context, title, body string) error { s.sent <- body; return nil }
func TestBurstIsGroupedAndDoesNotBlockPublish(t *testing.T) {
	sender := testSender{sent: make(chan string, 1)}
	d := New(sender, func(e Event, count int) (string, string) {
		if count < 2 {
			t.Error("burst not grouped")
		}
		return "iClipboard", e.Path
	}, nil)
	defer d.Close()
	for range 100 {
		d.Publish(Event{Action: "request", Path: "/v1/health"})
	}
	select {
	case body := <-sender.sent:
		if body != "/v1/health" {
			t.Fatal(body)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("notification not sent")
	}
}
