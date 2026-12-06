package service

import (
	"iclipboard/internal/notifications"
	"testing"
)

func TestNotificationModesDoNotDuplicateEndpointTransfers(t *testing.T) {
	for _, tc := range []struct {
		mode string
		want int
	}{{"off", 0}, {"transfers", 2}, {"requests", 2}} {
		m := &Manager{}
		m.ConfigureNotifications(tc.mode)
		var events []notifications.Event
		m.SetNotificationHandler(func(e notifications.Event) { events = append(events, e) })
		for _, action := range []string{"clipboard.receive", "request", "clipboard.restore"} {
			m.emit(notifications.Event{Action: action})
		}
		if len(events) != tc.want {
			t.Fatal(tc.mode, len(events))
		}
	}
}
