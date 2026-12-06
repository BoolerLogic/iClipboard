package service

import "iclipboard/internal/notifications"

func (m *Manager) ConfigureNotifications(mode string) { m.notifyMode.Store(mode) }
func (m *Manager) SetNotificationHandler(handler func(notifications.Event)) {
	m.notifyMu.Lock()
	defer m.notifyMu.Unlock()
	m.notify = handler
}
func (m *Manager) emit(event notifications.Event) {
	mode, _ := m.notifyMode.Load().(string)
	if mode == "off" {
		return
	}
	if mode == "requests" {
		if event.Action != "request" && event.Action != "clipboard.restore" {
			return
		}
	} else if event.Action == "request" {
		return
	}
	m.notifyMu.RLock()
	handler := m.notify
	m.notifyMu.RUnlock()
	if handler != nil {
		handler(event)
	}
}
