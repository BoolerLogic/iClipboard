//go:build !windows

package notifications

import (
	"context"
	"fyne.io/fyne/v2"
)

type systemSender struct{ app fyne.App }

func NewSystemSender(app fyne.App, _ string, _ []byte) Sender { return &systemSender{app} }
func (s *systemSender) Send(ctx context.Context, title, body string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	done := make(chan struct{})
	fyne.Do(func() {
		defer close(done)
		if ctx.Err() == nil {
			s.app.SendNotification(fyne.NewNotification(title, body))
		}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
