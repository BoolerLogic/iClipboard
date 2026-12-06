package server

import "context"

type deviceKey struct{}

func withDevice(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, deviceKey{}, id)
}
func deviceFrom(ctx context.Context) string { id, _ := ctx.Value(deviceKey{}).(string); return id }
