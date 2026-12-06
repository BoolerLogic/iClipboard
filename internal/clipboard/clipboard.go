package clipboard

import (
	"context"
	"errors"
	"sync"

	native "golang.design/x/clipboard"
	"iclipboard/internal/content"
)

var ErrEmpty = errors.New("clipboard is empty or contains an unsupported format")
var ErrSensitive = errors.New("clipboard content is marked sensitive by its owner")

type Backend interface {
	Read(context.Context) (content.Item, error)
	Write(context.Context, content.Item) error
}

type Desktop struct{ mu sync.Mutex }

func New() (*Desktop, error) {
	if err := native.Init(); err != nil {
		return nil, err
	}
	return &Desktop{}, nil
}

func (d *Desktop) Read(ctx context.Context) (content.Item, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	sensitive, err := native.Sensitive(ctx)
	if err != nil && !errors.Is(err, native.ErrUnsupported) {
		return content.Item{}, err
	}
	if sensitive {
		return content.Item{}, ErrSensitive
	}
	data, err := native.Read(ctx, native.FmtImage)
	if err == nil {
		return content.Item{Kind: "image", MIME: "image/png", Data: data}, nil
	}
	if !errors.Is(err, native.ErrNoData) && !errors.Is(err, native.ErrUnsupported) {
		return content.Item{}, err
	}
	data, err = native.Read(ctx, native.FmtText)
	if errors.Is(err, native.ErrNoData) {
		return content.Item{}, ErrEmpty
	}
	if err != nil {
		return content.Item{}, err
	}
	return content.Item{Kind: "text", MIME: "text/plain; charset=utf-8", Data: data}, nil
}

func (d *Desktop) Write(ctx context.Context, item content.Item) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	f := native.FmtText
	if item.Kind == "image" {
		f = native.FmtImage
	}
	_, err := native.Write(ctx, f, item.Data)
	return err
}
