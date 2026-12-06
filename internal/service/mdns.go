package service

import (
	"context"
	"iclipboard/internal/config"
	"iclipboard/internal/discovery"
	"net/http"
	"time"
)

// Refresh wildcard DNS records after network changes without restarting HTTP.
func (m *Manager) watchMDNS(ctx context.Context, server *http.Server, c config.Config) {
	signature, err := discovery.NetworkSignature(c)
	if err != nil {
		signature = err.Error()
	}
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			next, err := discovery.NetworkSignature(c)
			if err != nil {
				next = err.Error()
			}
			if next == signature {
				continue
			}
			signature = next
			m.mu.Lock()
			if m.server != server || ctx.Err() != nil {
				m.mu.Unlock()
				return
			}
			if m.mdns != nil {
				m.mdns.Shutdown()
				m.mdns = nil
			}
			m.mdns, err = discovery.Advertise(c)
			m.state.Warning = ""
			if err != nil {
				m.state.Warning = err.Error()
			}
			m.mu.Unlock()
		}
	}
}
